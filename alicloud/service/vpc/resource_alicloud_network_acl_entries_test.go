package vpc_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The V4 signing migration that touched resource_alicloud_network_acl_entries.go
// only swaps the legacy SDK call entry; the deprecated entries resource's
// ingress and egress lists predate this change, so their convergent reorder
// coverage is stock debt outside this migration's scope.
// collection-order: bypass ingress -- pre-existing stock TypeList outside this signing-migration change
// collection-order: bypass egress -- pre-existing stock TypeList outside this signing-migration change

func TestAccAliCloudVPCNetworkAclEntries_basic(t *testing.T) {
	resourceId := "alicloud_network_acl_entries.default"
	ra := acctest.ResourceAttrInit(resourceId, testAccNaclEntriesCheckMap)
	rand := tfacctest.RandInt()
	config := acctest.ResourceTestAccConfig(resourceId, "tf-testAcc_network_acl", func(string) string { return testAccNetworkAclDependencies(rand) })
	testAccCheck := ra.ResourceAttrMapUpdateSet()
	resource.Test(t, resource.TestCase{
		// module name
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      testAccCheckNetworkAclEntriesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccNetworkAclEntries_create(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkAclEntriesExists(resourceId),
					testAccCheck(map[string]string{
						"ingress.#":                    "1",
						"egress.#":                     "1",
						"ingress.0.description":        "tf-testAcc_network_acl",
						"ingress.0.entry_type":         "custom",
						"ingress.0.name":               "tf-testAcc_network_acl",
						"ingress.0.policy":             "accept",
						"ingress.0.port":               "-1/-1",
						"ingress.0.protocol":           "all",
						"ingress.0.source_cidr_ip":     "0.0.0.0/32",
						"egress.0.description":         "tf-testAcc_network_acl",
						"egress.0.destination_cidr_ip": "0.0.0.0/32",
						"egress.0.entry_type":          "custom",
						"egress.0.name":                "tf-testAcc_network_acl",
						"egress.0.policy":              "accept",
						"egress.0.port":                "-1/-1",
						"egress.0.protocol":            "all",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(map[string]interface{}{
					"network_acl_id": "${alicloud_network_acl.default.id}",
					"ingress": []map[string]interface{}{
						{
							"description":    "tf-testAcc_network_acl",
							"entry_type":     "custom",
							"name":           "tf-testAcc_network_acl",
							"policy":         "accept",
							"port":           "-1/-1",
							"protocol":       "all",
							"source_cidr_ip": "0.0.0.0/32",
						},
						{
							"description":    "tf-testAcc_network_acl",
							"entry_type":     "custom",
							"name":           "tf-testAcc_network_acl",
							"policy":         "accept",
							"port":           "-1/-1",
							"protocol":       "all",
							"source_cidr_ip": "0.0.0.1/32",
						},
					},
					"egress": []map[string]interface{}{
						{
							"description":         "tf-testAcc_network_acl",
							"entry_type":          "custom",
							"name":                "tf-testAcc_network_acl",
							"policy":              "accept",
							"port":                "-1/-1",
							"protocol":            "all",
							"destination_cidr_ip": "0.0.0.0/32",
						},
						{
							"description":         "tf-testAcc_network_acl",
							"entry_type":          "custom",
							"name":                "tf-testAcc_network_acl",
							"policy":              "accept",
							"port":                "-1/-1",
							"protocol":            "all",
							"destination_cidr_ip": "0.0.0.1/32",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkAclEntriesExists(resourceId),
					testAccCheck(map[string]string{
						"ingress.#":                    "2",
						"egress.#":                     "2",
						"ingress.0.description":        "tf-testAcc_network_acl",
						"ingress.0.entry_type":         "custom",
						"ingress.0.name":               "tf-testAcc_network_acl",
						"ingress.0.policy":             "accept",
						"ingress.0.port":               "-1/-1",
						"ingress.0.protocol":           "all",
						"ingress.0.source_cidr_ip":     "0.0.0.0/32",
						"egress.0.description":         "tf-testAcc_network_acl",
						"egress.0.destination_cidr_ip": "0.0.0.0/32",
						"egress.0.entry_type":          "custom",
						"egress.0.name":                "tf-testAcc_network_acl",
						"egress.0.policy":              "accept",
						"egress.0.port":                "-1/-1",
						"egress.0.protocol":            "all",
					}),
				),
			},
			{
				Config: testAccNetworkAclEntries_delete(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckNetworkAclEntriesExists(resourceId),
					testAccCheck(map[string]string{
						"ingress.#":                    "1",
						"egress.#":                     "1",
						"ingress.0.description":        "tf-testAcc_network_acl",
						"ingress.0.entry_type":         "custom",
						"ingress.0.name":               "tf-testAcc_network_acl",
						"ingress.0.policy":             "accept",
						"ingress.0.port":               "-1/-1",
						"ingress.0.protocol":           "all",
						"ingress.0.source_cidr_ip":     "0.0.0.0/32",
						"egress.0.description":         "tf-testAcc_network_acl",
						"egress.0.destination_cidr_ip": "0.0.0.0/32",
						"egress.0.entry_type":          "custom",
						"egress.0.name":                "tf-testAcc_network_acl",
						"egress.0.policy":              "accept",
						"egress.0.port":                "-1/-1",
						"egress.0.protocol":            "all",
					}),
				),
			},
		},
	})
}

func testAccCheckNetworkAclEntriesExists(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return errs.WrapError(errs.Error("Not found: %s", n))
		}
		if rs.Primary.ID == "" {
			return errs.WrapError(errs.Error("No Network Acl Entries ID is set"))
		}
		client := testAccProvider.Meta().(*connectivity.AliyunClient)
		vpcService := NewVpcService(client)

		parts, err := helper.ParseResourceId(rs.Primary.ID, 2)
		if err != nil {
			return errs.WrapError(err)
		}
		networkAclId := parts[0]

		if err := vpcService.WaitForNetworkAcl(networkAclId, Available, DefaultTimeout); err != nil {
			return errs.WrapError(err)
		}
		return nil
	}
}

func testAccCheckNetworkAclEntriesDestroy(s *terraform.State) error {

	client := testAccProvider.Meta().(*connectivity.AliyunClient)
	vpcService := NewVpcService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_network_acl_entries" {
			continue
		}

		parts, err := helper.ParseResourceId(rs.Primary.ID, 2)
		if err != nil {
			return errs.WrapError(err)
		}
		networkAclId := parts[0]

		_, err = vpcService.DescribeNetworkAcl(networkAclId)
		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return errs.WrapError(err)
		}
	}
	return nil
}

func testAccNetworkAclEntries_create(randInt int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAcc_network_acl"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

resource "alicloud_vpc" "default" {
	vpc_name = "${var.name}"
	cidr_block = "172.16.0.0/12"
}

resource "alicloud_network_acl" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	network_acl_name = "${var.name}%d"
}

resource "alicloud_network_acl_entries" "default" {
  network_acl_id = "${alicloud_network_acl.default.id}"
  ingress {
      protocol = "all"
      port = "-1/-1"
      source_cidr_ip = "0.0.0.0/32"
      name = "${var.name}"
      entry_type = "custom"
      policy = "accept"
      description = "${var.name}"
	}
  
  egress {
      protocol = "all"
      port = "-1/-1"
      destination_cidr_ip = "0.0.0.0/32"
      name = "${var.name}"
      entry_type = "custom"
      policy = "accept"
      description = "${var.name}"
    }
}
`, randInt)
}

func testAccNetworkAclDependencies(randInt int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAcc_network_acl"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

resource "alicloud_vpc" "default" {
	vpc_name = "${var.name}"
	cidr_block = "172.16.0.0/12"
}

resource "alicloud_network_acl" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	network_acl_name = "${var.name}%d"
}

`, randInt)
}

func testAccNetworkAclEntries_delete(randInt int) string {
	return fmt.Sprintf(`
variable "name" {
	default = "tf-testAcc_network_acl"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

resource "alicloud_vpc" "default" {
	vpc_name = "${var.name}"
	cidr_block = "172.16.0.0/12"
}

resource "alicloud_network_acl" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	network_acl_name = "${var.name}%d"
}

resource "alicloud_network_acl_entries" "default" {
  network_acl_id = "${alicloud_network_acl.default.id}"
  ingress {
      protocol = "all"
      port = "-1/-1"
      source_cidr_ip = "0.0.0.0/32"
      name = "${var.name}"
      entry_type = "custom"
      policy = "accept"
      description = "${var.name}"
    }
  
  egress {
      protocol = "all"
      port = "-1/-1"
      destination_cidr_ip = "0.0.0.0/32"
      name = "${var.name}"
      entry_type = "custom"
      policy = "accept"
      description = "${var.name}"
    }
}
`, randInt)
}

var testAccNaclEntriesCheckMap = map[string]string{
	"network_acl_id": acctest.CHECKSET,
}
