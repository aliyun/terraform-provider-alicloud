package ros_test

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ros"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudROSStackInstance_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_stack_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudROSStackInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosStackInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srosstackinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudROSStackInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_instance_account_id": "${data.alicloud_account.this.id}",
					"stack_group_name":          "${alicloud_ros_stack_group.default.stack_group_name}",
					"stack_instance_region_id":  "${data.alicloud_ros_regions.default.regions.0.region_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_instance_account_id": acctest.CHECKSET,
						"stack_group_name":          acctest.CHECKSET,
						"stack_instance_region_id":  acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"parameter_overrides": []map[string]interface{}{
						{
							"parameter_value": "VpcName",
							"parameter_key":   "VpcName",
						},
						{
							"parameter_value": "InstanceType",
							"parameter_key":   "InstanceType",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"parameter_overrides.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"timeout_in_minutes": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"operation_preferences": `{\"FailureToleranceCount\": 1,\"MaxConcurrentCount\": 2}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"operation_description": "tf-acctest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"operation_description": "tf-acctest",
					}),
				),
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				// status is transient: UpdateStackInstances is asynchronous, so
				// the state captured right after the update in the previous
				// step may still show OUTDATED while the import re-read
				// already sees CURRENT.
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeout_in_minutes", "retain_stacks", "operation_description", "operation_preferences", "status"},
			},
		},
	})
}

func TestAccAliCloudROSStackInstance_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ros_stack_instance.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudROSStackInstanceMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ros.NewRosService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeRosStackInstance")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%srosstackinstance%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudROSStackInstanceBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_instance_account_id": "${data.alicloud_account.this.id}",
					"stack_group_name":          "${alicloud_ros_stack_group.default.stack_group_name}",
					"stack_instance_region_id":  "${data.alicloud_ros_regions.default.regions.0.region_id}",
					"parameter_overrides": []map[string]interface{}{
						{
							"parameter_value": "VpcName",
							"parameter_key":   "VpcName",
						},
						{
							"parameter_value": "InstanceType",
							"parameter_key":   "InstanceType",
						},
					},
					"timeout_in_minutes":    "60",
					"operation_preferences": `{\"FailureToleranceCount\": 1,\"MaxConcurrentCount\": 2}`,
					"operation_description": asciiDescription256,
					"retain_stacks":         "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"stack_instance_account_id": acctest.CHECKSET,
						"stack_group_name":          acctest.CHECKSET,
						"stack_instance_region_id":  acctest.CHECKSET,
						"parameter_overrides.#":     "2",
						"operation_description":     asciiDescription256,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeout_in_minutes", "retain_stacks", "operation_description", "operation_preferences"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"operation_description": "",
				}),
				ExpectError: regexp.MustCompile(`expected length of operation_description to be in the range \(1 - 256\)`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"operation_description": asciiDescription256 + "a",
				}),
				ExpectError: regexp.MustCompile(`expected length of operation_description to be in the range \(1 - 256\)`),
			},
			// End on a valid configuration so the post-test destroy is not
			// blocked by a rejected config.
			{
				Config: testAccConfig(map[string]interface{}{
					"operation_description": "tf-acctest",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"operation_description": "tf-acctest",
					}),
				),
			},
		},
	})
}

var AlicloudROSStackInstanceMap0 = map[string]string{
	"parameter_overrides.#":     acctest.CHECKSET,
	"stack_instance_account_id": acctest.CHECKSET,
	"stack_group_name":          acctest.CHECKSET,
	"status":                    acctest.CHECKSET,
	"stack_instance_region_id":  acctest.CHECKSET,
}

// asciiDescription256 is a 256-character string used to test the upper
// length boundary of operation_description.
var asciiDescription256 = strings.Repeat("tf-acctest", 25) + "tf-acc"

func AlicloudROSStackInstanceBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}

variable "account_id" {
  default = "%s"
}

data "alicloud_account" "this" {
}

data "alicloud_ros_regions" "default" {}

resource "alicloud_ros_stack_group" "default" {
  stack_group_name=   var.name
  template_body=   "{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}"
  description = "test for stack groups"
  parameters {
	parameter_key =   "VpcName"
	parameter_value = "VpcName"
  }
  parameters {
	parameter_key =   "InstanceType"
	parameter_value = "InstanceType"
  }
}
`, name, os.Getenv("ALICLOUD_ACCOUNT_ID"))
}
