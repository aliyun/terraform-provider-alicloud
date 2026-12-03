package ros_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const testAccRosTemplateEstimateCostOutputFile = "./tf-testAcc-ros-template-estimate-cost-output.json"

// testAccRosTemplateEstimateCostEipTemplate is the shared inquiry template: an
// EIP whose Bandwidth is a template parameter. All ALIYUN::VPC::EIP properties
// are optional and an EIP is billed, so it reliably shows up in the inquiry
// results while the stack itself creates nothing.
func testAccRosTemplateEstimateCostEipTemplate() string {
	return `jsonencode({
  ROSTemplateFormatVersion = "2015-09-01"
  Parameters = {
    Bandwidth = { Type = "Number", Default = 5 }
  }
  Resources = {
    Eip = {
      Type = "ALIYUN::VPC::EIP"
      Properties = { Bandwidth = { Ref = "Bandwidth" } }
    }
  }
})`
}

// TestAccAlicloudRosTemplateEstimateCostDataSource_rosTemplate walks the ROS
// template inquiry path: a template body with parameters, a client token and
// an output file first, then the same template referenced by template ID and
// version, and finally a stack reconfiguration inquiry, which does not change
// the price of a stack without resources and returns an empty result list.
func TestAccAlicloudRosTemplateEstimateCostDataSource_rosTemplate(t *testing.T) {
	resourceId := "data.alicloud_ros_template_estimate_cost.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%srosestimate%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.CheckoutSupportedRegions(t, true, connectivity.ROSSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					os.Remove(testAccRosTemplateEstimateCostOutputFile)
				},
				Config: fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_ros_template_estimate_cost" "default" {
  template_body = %s
  parameters {
    parameter_key   = "Bandwidth"
    parameter_value = "10"
  }
  client_token = "tf-testAcc-ros-estimate-%d"
  output_file  = "%s"
}
`, name, testAccRosTemplateEstimateCostEipTemplate(), rand, testAccRosTemplateEstimateCostOutputFile),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "parameters.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resources.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.logical_id", "Eip"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.type", "ALIYUN::VPC::EIP"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.success", "true"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.result.inquiry_type", "Buy"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.result.order.currency", "CNY"),
					resource.TestCheckResourceAttrSet(resourceId, "resources.0.result.order.original_amount"),
					resource.TestCheckResourceAttrSet(resourceId, "resources.0.result.order.trade_amount"),
					resource.TestCheckResourceAttr(resourceId, "output_file", testAccRosTemplateEstimateCostOutputFile),
					testAccCheckRosTemplateEstimateCostOutputFile(),
				),
			},
			{
				Config: fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ros_template" "default" {
  template_name = var.name
  template_body = %s
}

data "alicloud_ros_templates" "default" {
  ids = [alicloud_ros_template.default.id]
}

data "alicloud_ros_template_estimate_cost" "default" {
  template_id      = alicloud_ros_template.default.id
  template_version = data.alicloud_ros_templates.default.templates.0.template_version
  parameters {
    parameter_key   = "Bandwidth"
    parameter_value = "5"
  }
}
`, name, testAccRosTemplateEstimateCostEipTemplate()),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resources.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.logical_id", "Eip"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.result.inquiry_type", "Buy"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.result.order.currency", "CNY"),
				),
			},
			{
				Config: fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_ros_stack" "default" {
  stack_name = var.name
  // A stack policy keeps the refresh of alicloud_ros_stack stable: without
  // it, GetStackPolicy returns an empty object that drifts from the config.
  // The stack template stays parameterless for the same reason: template
  // parameter defaults are echoed into the state as stack parameters.
  stack_policy_body = jsonencode({
    Statement = [{
      Action    = "Update:Delete"
      Resource  = "*"
      Effect    = "Allow"
      Principal = "*"
    }]
  })
  template_body = jsonencode({ ROSTemplateFormatVersion = "2015-09-01" })
}

data "alicloud_ros_template_estimate_cost" "default" {
  stack_id = alicloud_ros_stack.default.id
  template_body = jsonencode({
    ROSTemplateFormatVersion = "2015-09-01"
    Parameters = { Bandwidth = { Type = "Number", Default = 5 } }
  })
  parameters {
    parameter_key   = "Bandwidth"
    parameter_value = "10"
  }
}
`, name),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					// A reconfiguration that does not change the price of a
					// stack without resources returns an empty list.
					resource.TestCheckResourceAttr(resourceId, "resources.#", "0"),
				),
			},
		},
	})
}

// TestAccAlicloudRosTemplateEstimateCostDataSource_terraformTemplate estimates
// a Terraform template wrapped in the Aliyun::Terraform-v1.2 transform.
func TestAccAlicloudRosTemplateEstimateCostDataSource_terraformTemplate(t *testing.T) {
	resourceId := "data.alicloud_ros_template_estimate_cost.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	mainTf := fmt.Sprintf(`provider "alicloud" {
  region = "%s"
}

resource "alicloud_eip" "default" {
  bandwidth = 5
}
`, acctest.DefaultRegionToTest)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.CheckoutSupportedRegions(t, true, connectivity.ROSSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
variable "name" {
  default = "tf-testAcc%srosestimatetf%d"
}

data "alicloud_ros_template_estimate_cost" "default" {
  template_body = jsonencode({
    ROSTemplateFormatVersion = "2015-09-01"
    Transform                = "Aliyun::Terraform-v1.2"
    Workspace                = { "main.tf" = %q }
  })
}
`, acctest.DefaultRegionToTest, rand, mainTf),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					resource.TestCheckResourceAttr(resourceId, "resources.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.logical_id", "default"),
					resource.TestCheckResourceAttrSet(resourceId, "resources.0.type"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.success", "true"),
					resource.TestCheckResourceAttr(resourceId, "resources.0.result.order.currency", "CNY"),
				),
			},
		},
	})
}

// TestAccAlicloudRosTemplateEstimateCostDataSource_templateScratch estimates
// the cost of replicating a VPC and VSwitch created by the test through an
// ArchitectureReplication template scratch. ResourceImport scratches are not
// supported by the inquiry API. The scratch inquiry takes more than ten
// seconds server-side, and the replicated resources are free, so they do not
// appear in the inquiry results and the result list is empty.
func TestAccAlicloudRosTemplateEstimateCostDataSource_templateScratch(t *testing.T) {
	resourceId := "data.alicloud_ros_template_estimate_cost.default"
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%srosestimatescratch%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.CheckoutSupportedRegions(t, true, connectivity.ROSSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  vswitch_name = var.name
  cidr_block   = "172.16.16.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_ros_template_scratch" "default" {
  description           = var.name
  template_scratch_type = "ArchitectureReplication"
  execution_mode        = "Async"
  logical_id_strategy   = "LongTypePrefixAndIndexSuffix"
  source_resources {
    resource_id   = alicloud_vpc.default.id
    resource_type = "ALIYUN::ECS::VPC"
  }
  source_resources {
    resource_id   = alicloud_vswitch.default.id
    resource_type = "ALIYUN::ECS::VSwitch"
  }
  preference_parameters {
    parameter_key   = "DeletionPolicy"
    parameter_value = "Retain"
  }
  // The API returns InstanceDataReplicationOption with its default value for
  // ArchitectureReplication scratches; declaring it keeps the refresh plan
  // empty.
  preference_parameters {
    parameter_key   = "InstanceDataReplicationOption"
    parameter_value = "WaitForAvailable"
  }
}

data "alicloud_ros_template_estimate_cost" "default" {
  template_scratch_id        = alicloud_ros_template_scratch.default.id
  template_scratch_region_id = "%s"
}
`, name, acctest.DefaultRegionToTest),
				Check: resource.ComposeTestCheckFunc(
					acctest.CheckAlicloudDataSourceID(resourceId),
					// The replicated VPC and VSwitch are free, and free
					// resources do not appear in the inquiry results.
					resource.TestCheckResourceAttr(resourceId, "resources.#", "0"),
				),
			},
		},
	})
}

// testAccCheckRosTemplateEstimateCostOutputFile verifies that the exported
// inquiry matches the state: the plain JSON written by output_file keeps the
// logical resource IDs of the resources list.
func testAccCheckRosTemplateEstimateCostOutputFile() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		content, err := os.ReadFile(testAccRosTemplateEstimateCostOutputFile)
		if err != nil {
			return fmt.Errorf("reading output file %s: %s", testAccRosTemplateEstimateCostOutputFile, err)
		}
		var resources []map[string]interface{}
		if err := json.Unmarshal(content, &resources); err != nil {
			return fmt.Errorf("parsing output file %s: %s", testAccRosTemplateEstimateCostOutputFile, err)
		}
		if len(resources) != 1 {
			return fmt.Errorf("expected 1 inquiry result in output file %s, got %d", testAccRosTemplateEstimateCostOutputFile, len(resources))
		}
		if logicalId, _ := resources[0]["LogicalId"].(string); logicalId != "Eip" {
			return fmt.Errorf("expected the Eip inquiry result in output file %s, got %v", testAccRosTemplateEstimateCostOutputFile, resources[0]["LogicalId"])
		}
		return nil
	}
}
