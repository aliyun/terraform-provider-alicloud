package ecs_test

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	ecs "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	plancheck "github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The white-box TestUnitAlicloudECSCommand (which calls unexported
// resourceEcsCommand Create/Read/Delete and helper.String) has been
// split into resource_alicloud_ecs_command_unit_test.go (package ecs); only the
// external acceptance tests remain here.

func TestAccAliCloudECSCommand_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_command.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsCommandMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsCommand")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudEcsCommand%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudEcsCommandBasicDependenceWithResourceGroup)
	var commandId string
	var commandIdBeforeReplace string
	captureCommandId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		commandIdBeforeReplace = rs.Primary.ID
		return nil
	}
	checkCommandReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if commandIdBeforeReplace == "" {
			return fmt.Errorf("previous command ID was not captured")
		}
		if rs.Primary.ID == commandIdBeforeReplace {
			return fmt.Errorf("command ID %q did not change after working_dir replacement", rs.Primary.ID)
		}
		ecsService := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		if _, err := ecsService.DescribeEcsCommand(commandIdBeforeReplace); err == nil {
			return fmt.Errorf("replaced command %q still exists", commandIdBeforeReplace)
		} else if !errs.NotFoundError(err) {
			return fmt.Errorf("describe replaced command %q: %w", commandIdBeforeReplace, err)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"command_content": "bHMK",
					"description":     "For Terraform Test",
					"name":            name,
					"type":            "RunShellScript",
					"working_dir":     "/root",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"command_content":   "bHMK",
						"content_encoding":  "Base64",
						"description":       "For Terraform Test",
						"name":              name,
						"resource_group_id": CHECKSET,
						"type":              "RunShellScript",
						"working_dir":       "/root",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.account_default", "ids.0"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						commandId = value
						return nil
					}),
					captureCommandId,
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${alicloud_resource_manager_resource_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != commandId {
							return fmt.Errorf("command id changed during initial resource group assignment: %s -> %s", commandId, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${alicloud_resource_manager_resource_group.default2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default2", "id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != commandId {
							return fmt.Errorf("command id changed during resource group move: %s -> %s", commandId, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"working_dir": "/tmp",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"command_content": "bHMK",
						"description":     "For Terraform Test",
						"name":            name,
						"type":            "RunShellScript",
						"working_dir":     "/tmp",
					}),
					checkCommandReplaced,
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"working_dir": REMOVEKEY,
				}),
				Check: testAccCheck(map[string]string{
					"working_dir": "/tmp",
				}),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"working_dir": "",
				}),
				Check: testAccCheck(map[string]string{
					"working_dir": "/tmp",
				}),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected "resource_group_id" to not be an empty string`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_encoding":  "PlainText",
					"resource_group_id": "${alicloud_resource_manager_resource_group.default2.id}",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected content_encoding to be one of \["Base64"\], got PlainText`),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"content_encoding":  "Base64",
					"resource_group_id": "${alicloud_resource_manager_resource_group.default2.id}",
				}),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSCommand_basic1(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_command.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsCommandMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsCommand")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudEcsCommand%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudEcsCommandBasicDependenceWithResourceGroup)
	var commandId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"command_content":   "ZWNobyBoZWxsbyx7e25hbWV9fQ==",
					"content_encoding":  "Base64",
					"description":       "For Terraform Test",
					"enable_parameter":  "true",
					"name":              name,
					"resource_group_id": "${alicloud_resource_manager_resource_group.default.id}",
					"type":              "RunShellScript",
					"working_dir":       "/root",
					"timeout":           "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"command_content":   "ZWNobyBoZWxsbyx7e25hbWV9fQ==",
						"content_encoding":  "Base64",
						"description":       "For Terraform Test",
						"enable_parameter":  "true",
						"name":              name,
						"resource_group_id": CHECKSET,
						"type":              "RunShellScript",
						"working_dir":       "/root",
						"timeout":           "60",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						commandId = value
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"content_encoding": REMOVEKEY,
				}),
				Check: testAccCheck(map[string]string{
					"content_encoding": "Base64",
				}),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${alicloud_resource_manager_resource_group.default2.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default2", "id"),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != commandId {
							return fmt.Errorf("command id changed during resource group reconfiguration after removal: %s -> %s", commandId, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudECSCommand_workingDirOmitted(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_command.default"
	invocationResourceId := "alicloud_ecs_invocation.default"
	ra := resourceAttrInit(resourceId, AlicloudEcsCommandMap)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsCommand")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sAlicloudEcsCommand%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudEcsCommandWorkingDirOmittedDependence)
	var commandId, workingDir, invocationId string
	captureState := func(s *terraform.State) error {
		commandState, ok := s.RootModule().Resources[resourceId]
		if !ok || commandState.Primary == nil || commandState.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if commandState.Primary.Attributes["working_dir"] == "" {
			return fmt.Errorf("working_dir was not populated from the service default")
		}
		invocationState, ok := s.RootModule().Resources[invocationResourceId]
		if !ok || invocationState.Primary == nil || invocationState.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", invocationResourceId)
		}
		commandId = commandState.Primary.ID
		workingDir = commandState.Primary.Attributes["working_dir"]
		invocationId = invocationState.Primary.ID
		return nil
	}
	checkRepeatedPlanStable := func(s *terraform.State) error {
		commandState, ok := s.RootModule().Resources[resourceId]
		if !ok || commandState.Primary == nil {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if commandState.Primary.ID != commandId {
			return fmt.Errorf("command ID changed from %q to %q on repeated plan", commandId, commandState.Primary.ID)
		}
		if commandState.Primary.Attributes["working_dir"] != workingDir {
			return fmt.Errorf("working_dir changed from %q to %q on repeated plan", workingDir, commandState.Primary.Attributes["working_dir"])
		}
		invocationState, ok := s.RootModule().Resources[invocationResourceId]
		if !ok || invocationState.Primary == nil {
			return fmt.Errorf("resource %s not found in state", invocationResourceId)
		}
		if invocationState.Primary.ID != invocationId {
			return fmt.Errorf("invocation ID changed from %q to %q on repeated plan", invocationId, invocationState.Primary.ID)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			rac.checkResourceDestroy(),
			func(s *terraform.State) error {
				var invocationIds []string
				for _, rs := range s.RootModule().Resources {
					if rs.Type == "alicloud_ecs_invocation" && rs.Primary != nil && rs.Primary.ID != "" {
						invocationIds = append(invocationIds, rs.Primary.ID)
					}
				}
				if len(invocationIds) == 0 {
					return nil
				}
				ecsService := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
				for _, id := range invocationIds {
					err := resource.Retry(2*time.Minute, func() *resource.RetryError {
						object, err := ecsService.DescribeEcsInvocation(id)
						if err != nil {
							if errs.NotFoundError(err) {
								return nil
							}
							return resource.NonRetryableError(fmt.Errorf("describe invocation %s after destroy: %w", id, err))
						}
						status := fmt.Sprint(object["InvocationStatus"])
						switch status {
						case "Stopped", "Success", "Failed", "PartialFailed":
							return nil
						case "Stopping", "Pending", "Scheduled", "Running":
							return resource.RetryableError(fmt.Errorf("invocation %s is not stopped yet: status=%q", id, status))
						default:
							return resource.NonRetryableError(fmt.Errorf("invocation %s has unexpected status %q after destroy", id, status))
						}
					})
					if err != nil {
						return err
					}
				}
				return nil
			},
		),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"command_content": "bHMK",
					"description":     "For Terraform Test",
					"name":            name,
					"type":            "RunShellScript",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"command_content": "bHMK",
						"description":     "For Terraform Test",
						"name":            name,
						"type":            "RunShellScript",
						"working_dir":     CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(invocationResourceId, "command_id", resourceId, "id"),
					resource.TestCheckResourceAttr(invocationResourceId, "instance_id.#", "1"),
					captureState,
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction(invocationResourceId, plancheck.ResourceActionNoop),
					},
				},
				Config: testAccConfig(nil),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"working_dir": CHECKSET,
					}),
					checkRepeatedPlanStable,
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

var AlicloudEcsCommandMap = map[string]string{
	"enable_parameter": "false",
}

func AlicloudEcsCommandBasicDependence(name string) string {
	return ""
}

func AlicloudEcsCommandBasicDependenceWithResourceGroup(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "account_default" {
  name_regex = "^default$"
  status     = "OK"
}

resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = "rg${substr(var.name, length(var.name) - 6, 6)}"
  display_name        = "rg${substr(var.name, length(var.name) - 6, 6)}"
}

resource "alicloud_resource_manager_resource_group" "default2" {
  resource_group_name = "rg2${substr(var.name, length(var.name) - 6, 6)}"
  display_name        = "rg2${substr(var.name, length(var.name) - 6, 6)}"
}
`, name)
}

func AlicloudEcsCommandWorkingDirOmittedDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%[1]s"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "default" {
  name_regex  = "^ubuntu_2[0-9]_[0-9]+_x64_20G_alibase"
  most_recent = true
  owners      = "system"
}

data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  instance_type_family = "ecs.u1"
  image_id             = data.alicloud_images.default.images.0.id
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  security_groups            = alicloud_security_group.default.*.id
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  availability_zone          = data.alicloud_instance_types.default.instance_types.0.availability_zones.0
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_essd"
  vswitch_id                 = alicloud_vswitch.default.id
  instance_name              = var.name
}

resource "alicloud_ecs_invocation" "default" {
  command_id  = alicloud_ecs_command.default.id
  instance_id = [alicloud_instance.default.id]
}
`, name)
}
