package ecs_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	plancheck "github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudECSActivation_basic0(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.EcsActivationsSupportRegions)
	resourceId := "alicloud_ecs_activation.default"
	activationIdBeforeDisable := ""
	captureActivationIdBeforeDisable := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		activationIdBeforeDisable = rs.Primary.ID
		return nil
	}
	checkActivationIdAfterDisable := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if activationIdBeforeDisable == "" {
			return fmt.Errorf("activation ID was not captured before disable")
		}
		if rs.Primary.ID != activationIdBeforeDisable {
			return fmt.Errorf("activation ID changed from %q to %q during in-place disable", activationIdBeforeDisable, rs.Primary.ID)
		}
		return nil
	}
	ra := resourceAttrInit(resourceId, AlicloudECSActivationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsActivation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsactivation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSActivationWithResourceGroupDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":         "${var.name}",
					"instance_count":        "10",
					"description":           "${var.name}",
					"time_to_live_in_hours": "4",
					"ip_address_range":      "0.0.0.0/0",
					"resource_group_id":     "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"disabled":              "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":         name,
						"instance_count":        "10",
						"description":           name,
						"time_to_live_in_hours": "4",
						"ip_address_range":      "0.0.0.0/0",
						"resource_group_id":     CHECKSET,
						"activation_code":       CHECKSET,
						"disabled":              "false",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.0"),
					captureActivationIdBeforeDisable,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"disabled": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
					checkActivationIdAfterDisable,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
			{
				// Removing the disabled configuration keeps the previously applied
				// value because the API cannot enable a disabled activation code.
				Config: testAccConfig(map[string]interface{}{
					"disabled": REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled": "true",
					}),
				),
			},
			{
				// An in-place true->false change is rejected during apply because
				// the API has no enable operation; replacement plans recreate the
				// activation and are covered by TestAccAliCloudECSActivation_replace.
				Config: testAccConfig(map[string]interface{}{
					"disabled": "false",
				}),
				ExpectError: regexp.MustCompile("cannot be changed from `true` to `false`"),
			},
			{
				// Import verification compares the persisted state from the
				// rejected apply against the API without refreshing it first: if
				// the failed update had written disabled=false into state, the
				// imported disabled=true would not match.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
		},
	})
}

var AlicloudECSActivationMap0 = map[string]string{}

func AlicloudECSActivationBasicDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
`, name)
}

func AlicloudECSActivationWithResourceGroupDependence0(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}
`, name)
}

func TestAccAliCloudECSActivation_completeCreateDisabled(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.EcsActivationsSupportRegions)
	resourceId := "alicloud_ecs_activation.default"
	ra := resourceAttrInit(resourceId, AlicloudECSActivationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsActivation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsactivation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSActivationWithResourceGroupDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"instance_name":         "${var.name}",
					"instance_count":        "10",
					"description":           "${var.name}",
					"time_to_live_in_hours": "4",
					"ip_address_range":      "0.0.0.0/0",
					"resource_group_id":     "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"disabled":              "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_name":         name,
						"instance_count":        "10",
						"description":           name,
						"time_to_live_in_hours": "4",
						"ip_address_range":      "0.0.0.0/0",
						"resource_group_id":     CHECKSET,
						"activation_code":       CHECKSET,
						"disabled":              "true",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "data.alicloud_resource_manager_resource_groups.default", "ids.0"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
		},
	})
}

func TestAccAliCloudECSActivation_replace(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.EcsActivationsSupportRegions)
	resourceId := "alicloud_ecs_activation.default"
	ra := resourceAttrInit(resourceId, AlicloudECSActivationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsActivation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsactivation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSActivationWithResourceGroupDependence0)
	activationIdBeforeReplace := ""
	captureActivationId := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		activationIdBeforeReplace = rs.Primary.ID
		return nil
	}
	checkActivationReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if activationIdBeforeReplace == "" {
			return fmt.Errorf("previous activation ID was not captured")
		}
		if rs.Primary.ID == activationIdBeforeReplace {
			return fmt.Errorf("activation ID %q did not change after replacement", rs.Primary.ID)
		}
		ecsService := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		if _, err := ecsService.DescribeEcsActivation(activationIdBeforeReplace); err == nil {
			return fmt.Errorf("replaced activation %q still exists", activationIdBeforeReplace)
		} else if !errs.NotFoundError(err) {
			return fmt.Errorf("describe replaced activation %q: %w", activationIdBeforeReplace, err)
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
					"instance_name":         "${var.name}",
					"instance_count":        "10",
					"description":           "${var.name}",
					"time_to_live_in_hours": "4",
					"ip_address_range":      "0.0.0.0/0",
					"disabled":              "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"disabled":        "true",
						"activation_code": CHECKSET,
					}),
					captureActivationId,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
			{
				// A ForceNew description change combined with disabled=false must
				// be planned as a replacement and create a new enabled activation
				// instead of being rejected as an in-place true->false update.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"description": name + "-replaced",
					"disabled":    "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":     name + "-replaced",
						"disabled":        "false",
						"activation_code": CHECKSET,
					}),
					checkActivationReplaced,
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
		},
	})
}

func TestAccAliCloudECSActivation_basic1(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, config.EcsActivationsSupportRegions)
	resourceId := "alicloud_ecs_activation.default"
	ra := resourceAttrInit(resourceId, AlicloudECSActivationMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsActivation")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsactivation%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSActivationBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"instance_count":        CHECKSET,
						"time_to_live_in_hours": CHECKSET,
						"activation_code":       CHECKSET,
						"disabled":              "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"activation_code"},
			},
		},
	})
}
