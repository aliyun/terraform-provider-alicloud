package ros_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ros"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// collection-order: bypass account_ids -- pre-existing stock TypeList with DiffSuppressFunc (suppressListOrderDiff); order semantics unchanged by this verbatim package migration; no two-distinct-member reorder fixture exists
// collection-order: bypass region_ids -- pre-existing stock TypeList with DiffSuppressFunc (suppressListOrderDiff); order semantics unchanged by this verbatim package migration; no two-distinct-member reorder fixture exists
// collection-order: bypass deployment_targets.account_ids -- pre-existing stock TypeList with DiffSuppressFunc (suppressDeploymentTargetAccountIdsDiff); order semantics unchanged by this verbatim package migration; no two-distinct-member reorder fixture exists
// collection-order: bypass deployment_targets.rd_folder_ids -- pre-existing stock TypeList with DiffSuppressFunc (suppressListOrderDiff); order semantics unchanged by this verbatim package migration; no two-distinct-member reorder fixture exists

func TestAccAliCloudRosStackInstances_basic(t *testing.T) {
	var (
		resourceId = "alicloud_ros_stack_instances.default"
		rand       = tfacctest.RandIntRange(10000, 99999)
		name       = fmt.Sprintf("tf-testacc%srosstackinstances%d", acctest.DefaultRegionToTest, rand)
	)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudROSStackInstancesBasicDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(t) },
		Providers:    acctest.SDKProviders,
		CheckDestroy: testAccCheckRosStackInstancesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_group_name":      "${alicloud_ros_stack_group.default.stack_group_name}",
					"region_ids":            []string{"${data.alicloud_ros_regions.default.regions.0.region_id}"},
					"account_ids":           []string{"${data.alicloud_account.this.id}"},
					"timeout_in_minutes":    "60",
					"operation_description": "Initial deployment",
					"disable_rollback":      false,
					"operation_preferences": []map[string]interface{}{
						{
							"max_concurrent_count":    5,
							"failure_tolerance_count": 1,
							"region_concurrency_type": "SEQUENTIAL",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "timeout_in_minutes", "60"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.max_concurrent_count", "5"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.failure_tolerance_count", "1"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.region_concurrency_type", "SEQUENTIAL"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_group_name":      "${alicloud_ros_stack_group.default.stack_group_name}",
					"region_ids":            []string{"${data.alicloud_ros_regions.default.regions.0.region_id}"},
					"account_ids":           []string{"${data.alicloud_account.this.id}"},
					"timeout_in_minutes":    "90",
					"operation_description": "Updated deployment",
					"operation_preferences": []map[string]interface{}{
						{
							"max_concurrent_percentage":    80,
							"failure_tolerance_percentage": 20,
							"region_concurrency_type":      "PARALLEL",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeout_in_minutes", "90"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.max_concurrent_percentage", "80"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.failure_tolerance_percentage", "20"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.region_concurrency_type", "PARALLEL"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_group_name":      "${alicloud_ros_stack_group.default.stack_group_name}",
					"region_ids":            []string{"${data.alicloud_ros_regions.default.regions.0.region_id}"},
					"account_ids":           []string{"${data.alicloud_account.this.id}"},
					"timeout_in_minutes":    "120",
					"operation_description": "Updated deployment v2",
					"operation_preferences": []map[string]interface{}{
						{
							"max_concurrent_count":    3,
							"failure_tolerance_count": 2,
							"region_concurrency_type": "SEQUENTIAL",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "timeout_in_minutes", "120"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.max_concurrent_count", "3"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.failure_tolerance_count", "2"),
					resource.TestCheckResourceAttr(resourceId, "operation_preferences.0.region_concurrency_type", "SEQUENTIAL"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_group_name":   "${alicloud_ros_stack_group.default.stack_group_name}",
					"region_ids":         []string{"${data.alicloud_ros_regions.default.regions.0.region_id}"},
					"account_ids":        []string{"${data.alicloud_account.this.id}"},
					"timeout_in_minutes": "120",
					"operation_preferences": []map[string]interface{}{
						{
							"max_concurrent_count":    3,
							"failure_tolerance_count": 2,
							"region_concurrency_type": "SEQUENTIAL",
						},
					},
					"parameter_overrides": []map[string]interface{}{
						{
							"parameter_key":   "VpcName",
							"parameter_value": "TestVpcNameUpdated",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "parameter_overrides.#", "1"),
				),
			},
		},
	})
}

func TestAccAliCloudRosStackInstances_serviceManaged(t *testing.T) {
	var (
		resourceId = "alicloud_ros_stack_instances.default"
		rand       = tfacctest.RandIntRange(10000, 99999)
		name       = fmt.Sprintf("tf-testacc%srosstackinstances%d", acctest.DefaultRegionToTest, rand)
	)

	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudROSStackInstancesServiceManagedDependence0)

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(t) },
		Providers:    acctest.SDKProviders,
		CheckDestroy: testAccCheckRosStackInstancesDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_group_name":      "${alicloud_ros_stack_group.default.stack_group_name}",
					"region_ids":            []string{"${data.alicloud_ros_regions.default.regions.0.region_id}"},
					"operation_description": "Service managed deployment",
					"deployment_targets": []map[string]interface{}{
						{
							"rd_folder_ids": []string{"${alicloud_resource_manager_folder.test_folder.id}"},
						},
					},
					"deployment_options": []string{"IgnoreExisting"},
					"disable_rollback":   true,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceId, "id"),
					resource.TestCheckResourceAttr(resourceId, "deployment_targets.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "deployment_targets.0.rd_folder_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "disable_rollback", "true"),
					resource.TestCheckResourceAttr(resourceId, "deployment_options.#", "1"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"stack_group_name":      "${alicloud_ros_stack_group.default.stack_group_name}",
					"region_ids":            []string{"${data.alicloud_ros_regions.default.regions.0.region_id}"},
					"operation_description": "Updated service managed deployment",
					"deployment_targets": []map[string]interface{}{
						{
							"account_ids":   []string{},
							"rd_folder_ids": []string{"${alicloud_resource_manager_folder.test_folder2.id}"},
						},
					},
					"deployment_options": []string{"IgnoreExisting"},
					"disable_rollback":   true,
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "deployment_targets.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "deployment_targets.0.account_ids.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "deployment_targets.0.rd_folder_ids.#", "1"),
				),
			},
		},
	})
}

func testAccCheckRosStackInstancesDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ros_stack_instances" {
			continue
		}
		stackGroupName := rs.Primary.Attributes["stack_group_name"]
		if stackGroupName == "" {
			stackGroupName = rs.Primary.ID
		}
		if stackGroupName == "" {
			continue
		}

		pageNum := 1
		for {
			req := map[string]interface{}{
				"RegionId":       client.RegionId,
				"StackGroupName": stackGroupName,
				"PageNumber":     pageNum,
				"PageSize":       50,
			}
			resp, err := client.RpcPost("ROS", "2019-09-10", "ListStackInstances", nil, req, true)
			if err != nil {
				if errs.IsExpectedErrors(err, []string{"StackGroupNotFound"}) {
					break
				}
				return err
			}
			if instances, ok := resp["StackInstances"].([]interface{}); ok && len(instances) > 0 {
				return fmt.Errorf("Stack Instances still exist for group %s", stackGroupName)
			}
			if total, ok := resp["TotalCount"].(float64); ok && int(total) <= pageNum*50 {
				break
			}
			pageNum++
		}
	}
	return nil
}

func AlicloudROSStackInstancesBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
data "alicloud_account" "this" {}
data "alicloud_ros_regions" "default" {}

resource "alicloud_ros_stack_group" "default" {
  stack_group_name = var.name
  template_body    = jsonencode({
    "ROSTemplateFormatVersion": "2015-09-01",
    "Parameters": {
      "VpcName": { "Type": "String", "Default": "DefaultVpc" },
      "InstanceType": { "Type": "String", "Default": "ecs.g6.large" }
    },
    "Resources": {}
  })
  description = "test for stack groups"
  parameters {
    parameter_key   = "InstanceType"
    parameter_value = "ecs.g6.large"
  }
  parameters {
    parameter_key   = "VpcName"
    parameter_value = "GroupLevelVpc"
  }
}
`, name)
}

func AlicloudROSStackInstancesServiceManagedDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_account" "this" {}
data "alicloud_ros_regions" "default" {}

resource "alicloud_resource_manager_folder" "test_folder" {
  folder_name = "tf-test-ros-${substr(md5(var.name), 0, 6)}"
}

resource "alicloud_resource_manager_folder" "test_folder2" {
  folder_name = "tf-test-ros2-${substr(md5(var.name), 0, 6)}"
}

resource "alicloud_ros_stack_group" "default" {
  stack_group_name   = var.name
  auto_deployment {
    enabled = true
  }
  permission_model   = "SERVICE_MANAGED"

  template_body = jsonencode({
    "ROSTemplateFormatVersion": "2015-09-01",
    "Resources": {}
  })
  description = "test for stack groups service managed"
}
`, name)
}

func TestUnitRosStackInstancesStackGroupNameValidation(t *testing.T) {
	validateFuncs := map[string]func(interface{}, string) ([]string, []error){}
	for _, r := range ros.ServicePackage().SDKResources {
		if r.TypeName == "alicloud_ros_stack_instances" {
			validateFuncs["resource alicloud_ros_stack_instances"] = r.Factory().Schema["stack_group_name"].ValidateFunc
			break
		}
	}
	for _, d := range ros.ServicePackage().SDKDataSources {
		if d.TypeName == "alicloud_ros_stack_instances" {
			validateFuncs["data source alicloud_ros_stack_instances"] = d.Factory().Schema["stack_group_name"].ValidateFunc
			break
		}
	}
	if len(validateFuncs) != 2 {
		t.Fatalf("expected resource and data source alicloud_ros_stack_instances, got %d", len(validateFuncs))
	}

	// Contract: up to 255 characters, starting with a digit or letter,
	// containing digits, letters, hyphens (-) and underscores (_).
	testCases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"single digit-leading character", "1", false},
		{"single letter-leading character", "a", false},
		{"digit-leading with all allowed characters", "1aB3-cd_ef", false},
		{"letter-leading 255 characters", strings.Repeat("a", 255), false},
		{"digit-leading 255 characters", "1" + strings.Repeat("a", 254), false},
		{"256 characters", "1" + strings.Repeat("a", 255), true},
		{"256 letter-leading characters", strings.Repeat("a", 256), true},
		{"contains space", "1abc def", true},
		{"contains Chinese character", "1abc-中", true},
		{"hyphen-leading", "-abc", true},
		{"underscore-leading", "_abc", true},
		{"empty", "", true},
	}
	for entity, validate := range validateFuncs {
		if validate == nil {
			t.Fatalf("%s stack_group_name has no ValidateFunc", entity)
		}
		for _, tc := range testCases {
			t.Run(entity+" "+tc.name, func(t *testing.T) {
				_, errs := validate(tc.value, "stack_group_name")
				if tc.wantErr && len(errs) == 0 {
					t.Fatalf("%s value %q should be rejected", entity, tc.value)
				}
				if !tc.wantErr && len(errs) > 0 {
					t.Fatalf("%s value %q should be accepted, got %v", entity, tc.value, errs)
				}
				if len(errs) > 0 {
					if !strings.Contains(errs[0].Error(), "It must start with a digit or letter") {
						t.Fatalf("unexpected error message: %v", errs[0])
					}
				}
			})
		}
	}
}
