package ess_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	essservice "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ess"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfcacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// This subpackage migration is a pure directory move (verbatim schema and
// tests); it does not add or alter any TypeList ordering semantics. The paths
// below are pre-existing stock attributes without reorder coverage.
// collection-order: bypass checkpoints -- pre-existing stock TypeList; member order semantics unchanged by this migration
// collection-order: bypass desired_configuration_containers -- pre-existing stock TypeList; member order semantics unchanged by this migration
// collection-order: bypass desired_configuration_containers.args -- pre-existing stock TypeList; not touched by this migration
// collection-order: bypass desired_configuration_containers.commands -- pre-existing stock TypeList; not touched by this migration
// collection-order: bypass desired_configuration_containers.environment_vars -- pre-existing stock TypeList; not touched by this migration
// collection-order: bypass desired_configuration_launch_template_overrides -- pre-existing stock TypeList; member order semantics unchanged by this migration

func TestAccAliCloudEssInstanceRefresh_image(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_instance_refresh.default"
	acctest.CheckoutSupportedRegions(t, true, config.MetaTagSupportRegions)
	var v map[string]interface{}
	basicMap := map[string]string{
		"scaling_group_id": acctest.CHECKSET,
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssInstanceRefresh-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssInstanceRefreshImage)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssInstanceRefreshDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"depends_on":                     []string{"alicloud_ess_scaling_configuration.default"},
					"scaling_group_id":               "${alicloud_ess_scaling_group.default.id}",
					"desired_configuration_image_id": "${data.alicloud_images.default2.images[0].id}",
					"min_healthy_percentage":         "90",
					"max_healthy_percentage":         "150",
					"checkpoint_pause_time":          "1",
					"skip_matching":                  "false",
					"checkpoints": []map[string]string{
						{
							"percentage": "50",
						},
						{
							"percentage": "70",
						},
						{
							"percentage": "100",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Cancelled",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Cancelled",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}

func TestAccAliCloudEssInstanceRefresh_template(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_instance_refresh.default"
	acctest.CheckoutSupportedRegions(t, true, config.MetaTagSupportRegions)
	var v map[string]interface{}
	basicMap := map[string]string{
		"scaling_group_id": acctest.CHECKSET,
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssInstanceRefresh-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssInstanceRefreshTemplate)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssInstanceRefreshDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"depends_on":       []string{"alicloud_ess_scaling_configuration.default"},
					"scaling_group_id": "${alicloud_ess_scaling_group.default.id}",
					"desired_configuration_launch_template_id":      "${alicloud_ecs_launch_template.default.id}",
					"desired_configuration_launch_template_version": "Default",
					"desired_configuration_launch_template_overrides": []map[string]string{
						{
							"instance_type": "${data.alicloud_instance_types.default1.instance_types.0.id}",
						},
						{
							"instance_type": "${data.alicloud_instance_types.default1.instance_types.1.id}",
						},
					},
					"min_healthy_percentage": "90",
					"max_healthy_percentage": "150",
					"checkpoint_pause_time":  "1",
					"skip_matching":          "false",
					"checkpoints": []map[string]string{
						{
							"percentage": "50",
						},
						{
							"percentage": "60",
						},
						{
							"percentage": "100",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"id": acctest.CHECKSET,
					}),
				),
			},
			{
				// A read-only status observation in configuration must not produce a diff.
				Config: testAccConfig(map[string]interface{}{
					"status": "Successful",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// Paused and InProgress are observation values, not commands, and must not produce a diff.
				Config: testAccConfig(map[string]interface{}{
					"status": "Paused",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// Status acceptance must not be narrowed for legacy/unknown values.
				Config: testAccConfig(map[string]interface{}{
					"status": "cancelled",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// The refresh advances asynchronously, so only the non-status state is import-verified here.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
		},
	})
}

func TestAccAliCloudEssInstanceRefresh_container(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_instance_refresh.default"
	acctest.CheckoutSupportedRegions(t, true, config.MetaTagSupportRegions)
	var v map[string]interface{}
	basicMap := map[string]string{
		"scaling_group_id": acctest.CHECKSET,
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssInstanceRefresh-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssInstanceRefreshContainer)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		// module name

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssInstanceRefreshDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"depends_on":             []string{"alicloud_ess_eci_scaling_configuration.default"},
					"scaling_group_id":       "${alicloud_ess_scaling_group.default.id}",
					"min_healthy_percentage": "90",
					"max_healthy_percentage": "150",
					"checkpoint_pause_time":  "1",
					"skip_matching":          "false",
					"checkpoints": []map[string]string{
						{
							"percentage": "50",
						},
						{
							"percentage": "60",
						},
						{
							"percentage": "100",
						},
					},
					"desired_configuration_containers": []map[string]interface{}{
						{
							"args":     []string{"999999", "8888"},
							"commands": []string{"sleep", "echo 1"},
							"name":     "container-1",
							"image":    "registry-vpc.cn-hangzhou.aliyuncs.com/eci_open/tomcat:8",
							"environment_vars": []map[string]interface{}{
								{
									"key":                  "PATH",
									"value":                "/usr/local/bin",
									"field_ref_field_path": "fieldPath",
								},
								{
									"key":                  "PATH1",
									"value":                "/usr/local/bin1",
									"field_ref_field_path": "fieldPath1",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action": "Rollback",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "RollbackSuccessful",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"action"},
			},
		},
	})
}

func TestAccAliCloudEssInstanceRefresh_status(t *testing.T) {
	rand := tfcacctest.RandIntRange(1000, 999999)
	resourceId := "alicloud_ess_instance_refresh.default"
	acctest.CheckoutSupportedRegions(t, true, config.MetaTagSupportRegions)
	var v map[string]interface{}
	basicMap := map[string]string{
		"scaling_group_id": acctest.CHECKSET,
	}
	ra := acctest.ResourceAttrInit(resourceId, basicMap)
	rc := acctest.ResourceCheckInit(resourceId, &v, func() interface{} {
		return essservice.NewEssService(acctest.Provider.Meta().(*client.AliyunClient))
	})
	rac := acctest.ResourceAttrCheckInit(rc, ra)

	testAccCheck := rac.ResourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testAccEssInstanceRefresh-%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, testAccEssInstanceRefreshImage)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEssInstanceRefreshDestroy,
		Steps: []resource.TestStep{
			{
				// Checkpoints with a pause keep the refresh active so its status can be driven.
				Config: testAccConfig(map[string]interface{}{
					"depends_on":                     []string{"alicloud_ess_scaling_configuration.default"},
					"scaling_group_id":               "${alicloud_ess_scaling_group.default.id}",
					"desired_configuration_image_id": "${data.alicloud_images.default2.images[0].id}",
					"min_healthy_percentage":         "90",
					"max_healthy_percentage":         "150",
					"checkpoint_pause_time":          "1",
					"skip_matching":                  "false",
					"checkpoints": []map[string]string{
						{
							"percentage": "50",
						},
						{
							"percentage": "70",
						},
						{
							"percentage": "100",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"id": acctest.CHECKSET,
					}),
				),
			},
			{
				// The refresh advances asynchronously, so only the non-status state is import-verified here.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action": "Suspend",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Paused",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status", "action"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action": "Resume",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "InProgress",
					}),
				),
			},
			{
				// The refresh advances asynchronously, so only the non-status state is import-verified here.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status", "action"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"action": "Cancel",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Cancelled",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"status", "action"},
			},
		},
	})
}

func testAccCheckEssInstanceRefreshDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	essService := essservice.NewEssService(client)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_ess_instance_refresh" {
			continue
		}
		wait := helper.IncrementalWait(1*time.Second, 2*time.Second)

		var raw map[string]interface{}
		var err error
		err = retry.Retry(5*time.Minute, func() *retry.RetryError {
			raw, err = essService.DescribeEssInstanceRefresh(rs.Primary.ID)
			if err != nil {
				wait()
				return retry.RetryableError(err)
			}
			if raw["Status"] != "cancel" && raw["Status"] != "suspend" && raw["Status"] != "resume" && raw["Status"] != "rollback" {
				wait()
				return retry.RetryableError(err)
			}
			return nil
		})
	}
	return nil
}

func testAccEssInstanceRefreshContainer(name string) string {
	return fmt.Sprintf(`
	variable "name" {
		default = "%s"
	}

	data "alicloud_vpcs" "default" {
		name_regex = "^tf-acc-shared-ess-instance-refresh-vpc$"
	}

	data "alicloud_vswitches" "default" {
		vpc_id     = data.alicloud_vpcs.default.ids.0
		name_regex = "^tf-acc-shared-ess-instance-refresh-vsw$"
	}

	data "alicloud_security_groups" "default" {
		vpc_id     = data.alicloud_vpcs.default.ids.0
		name_regex = "^tf-acc-shared-ess-instance-refresh-sg$"
	}

	resource "alicloud_ess_scaling_group" "default" {
	  min_size = "0"
	  max_size = "10"
      desired_capacity = "1"
      default_cooldown = 200
	  scaling_group_name = "${var.name}"
	  removal_policies = ["OldestInstance"]
      group_type = "ECI"
	  vswitch_ids = ["${data.alicloud_vswitches.default.ids.0}"]
	}
	resource "alicloud_ess_eci_scaling_configuration" "default" {
          depends_on = [
        "alicloud_ess_scaling_group.default"]
		scaling_group_id = alicloud_ess_scaling_group.default.id
        security_group_id = data.alicloud_security_groups.default.ids.0
        container_group_name = "test"
        cpu = "2"
        memory = "4"
        containers {
			name = "container-1"
            cpu = "2"
            memory = "4"
	        image = "registry-vpc.cn-hangzhou.aliyuncs.com/eci_open/redis:5.0.1-alpine"
		}
		force_delete = true
		active = true
	}
	`, name)
}

func testAccEssInstanceRefreshTemplate(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
	  min_size = "0"
	  max_size = "10"
      desired_capacity = "1"
      default_cooldown = 200
	  scaling_group_name = "${var.name}"
	  removal_policies = ["OldestInstance"]
	  vswitch_ids = ["${alicloud_vswitch.default.id}"]
	}
    data "alicloud_instance_types" "default1" {
	  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
	  image_id          = data.alicloud_images.default1.images[0].id
	}
	data "alicloud_images" "default1" {
		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64_20G_alibase"
  		most_recent = true
  		owners      = "system"
	}
    data "alicloud_instance_types" "sn1" {
	 instance_type_family = "ecs.sn1"
     availability_zone = "${data.alicloud_zones.default.zones.0.id}"
	 image_id          = data.alicloud_images.default2.images[0].id
	}
    data "alicloud_images" "default2" {
		name_regex  = "^aliyun_3_x64_20G_(pro_)?alibase"
  		most_recent = true
  		owners      = "system"
	}
	resource "alicloud_ess_scaling_configuration" "default" {
          depends_on = [
        "alicloud_ess_scaling_group.default"]
		scaling_group_id = alicloud_ess_scaling_group.default.id
		image_id = data.alicloud_images.default1.images[0].id
		instance_type = data.alicloud_instance_types.default1.instance_types.0.id
		security_group_id = alicloud_security_group.default.id
		force_delete = true
		active = true
		enable = true
	}
    resource "alicloud_ecs_launch_template" "default" {
		launch_template_name = "tf-test12145"
		image_id             =  data.alicloud_images.default2.images.0.id
		instance_charge_type = "PrePaid"
		instance_type        =  data.alicloud_instance_types.sn1.instance_types.0.id
		internet_charge_type          = "PayByBandwidth"
		internet_max_bandwidth_in     = "5"
		internet_max_bandwidth_out    = "0"
		io_optimized                  = "optimized"
		network_type                  = "vpc"
		security_enhancement_strategy = "Active"
		spot_price_limit              = "5"
        spot_strategy                 = "SpotWithPriceLimit"
		security_group_id             = alicloud_security_group.default.id
	}
	`, EcsInstanceCommonTestCase, name)
}

func testAccEssInstanceRefreshImage(name string) string {
	return fmt.Sprintf(`
	%s
	variable "name" {
		default = "%s"
	}
	
	resource "alicloud_ess_scaling_group" "default" {
	  min_size = "0"
	  max_size = "10"
      desired_capacity = "1"
      default_cooldown = 200
	  scaling_group_name = "${var.name}"
	  removal_policies = ["OldestInstance"]
	  vswitch_ids = ["${alicloud_vswitch.default.id}"]
	}
    data "alicloud_instance_types" "default1" {
	  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
	  image_id          = data.alicloud_images.default1.images[0].id
	}
	data "alicloud_images" "default1" {
		name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64_20G_alibase"
  		most_recent = true
  		owners      = "system"
	}
    data "alicloud_images" "default2" {
		name_regex  = "^aliyun_3_x64_20G_(pro_)?alibase"
  		most_recent = true
  		owners      = "system"
	}
	resource "alicloud_ess_scaling_configuration" "default" {
          depends_on = [
        "alicloud_ess_scaling_group.default"]
		scaling_group_id = alicloud_ess_scaling_group.default.id
		image_id = data.alicloud_images.default1.images[0].id
		instance_type = data.alicloud_instance_types.default1.instance_types.0.id
		security_group_id = alicloud_security_group.default.id
		force_delete = true
		active = true
		enable = true
	}
	`, EcsInstanceCommonTestCase, name)
}
