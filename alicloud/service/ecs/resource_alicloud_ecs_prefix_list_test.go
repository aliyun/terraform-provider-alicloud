package ecs_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	ecs "github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudECSPrefixList_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_prefix_list.default"
	ra := resourceAttrInit(resourceId, AlicloudECSPrefixListMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsPrefixList")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testaccrecsprefixlist")
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSPrefixListBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"max_entries": "3",
					"entry": []map[string]interface{}{
						{
							"description": name,
							"cidr":        "192.168.0.0/24",
						},
					},
					"description":      name,
					"prefix_list_name": name,
					"address_family":   "IPv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_entries":      "3",
						"entry.#":          "1",
						"description":      name,
						"prefix_list_name": name,
						"address_family":   "IPv4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entry": []map[string]interface{}{
						{
							"description": name,
							"cidr":        "192.168.0.0/24",
						},
						{
							"description": name + "update",
							"cidr":        "10.0.0.0/8",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entry.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"entry": []map[string]interface{}{
						{
							"description": name,
							"cidr":        "192.168.0.0/24",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"entry.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"prefix_list_name": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"prefix_list_name": name + "update",
					}),
				),
			},

			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":      name + "updateall",
					"prefix_list_name": name + "updateall",
					"entry": []map[string]interface{}{
						{
							"description": name,
							"cidr":        "192.168.0.0/24",
						},
						{
							"description": name + "update",
							"cidr":        "10.0.0.0/8",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":      name + "updateall",
						"prefix_list_name": name + "updateall",
						"entry.#":          "2",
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

var AlicloudECSPrefixListMap0 = map[string]string{}

func AlicloudECSPrefixListBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}
`, name)
}

func TestAccAliCloudECSPrefixList_resourceGroupId(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_prefix_list.default"
	groupDataSourceId := "data.alicloud_resource_manager_resource_groups.default"
	ra := resourceAttrInit(resourceId, AlicloudECSPrefixListMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsPrefixList")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testaccrecsprefixlistrg")
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSPrefixListResourceGroupIdDependence)
	var firstId, secondId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"max_entries": "3",
					"entry": []map[string]interface{}{
						{
							"description": name,
							"cidr":        "192.168.0.0/24",
						},
					},
					"description":       name,
					"prefix_list_name":  name,
					"address_family":    "IPv4",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_entries":       "3",
						"entry.#":           "1",
						"description":       name,
						"prefix_list_name":  name,
						"address_family":    "IPv4",
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", groupDataSourceId, "ids.0"),
					testAccCheckPrefixListResourceGroupId(resourceId, groupDataSourceId, "0"),
					testAccCheckPrefixListIdCaptured(resourceId, &firstId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", groupDataSourceId, "ids.1"),
					testAccCheckPrefixListReplaced(resourceId, &firstId),
					testAccCheckPrefixListIdCaptured(resourceId, &secondId),
					testAccCheckPrefixListResourceGroupId(resourceId, groupDataSourceId, "1"),
					testAccCheckPrefixListDestroyed(&firstId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", groupDataSourceId, "ids.0"),
					testAccCheckPrefixListReplaced(resourceId, &secondId),
					testAccCheckPrefixListResourceGroupId(resourceId, groupDataSourceId, "0"),
					testAccCheckPrefixListDestroyed(&secondId),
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

func AlicloudECSPrefixListResourceGroupIdDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}
`, name)
}

func TestAccAliCloudECSPrefixList_defaultResourceGroupId(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_prefix_list.default"
	ra := resourceAttrInit(resourceId, AlicloudECSPrefixListMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsPrefixList")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	name := fmt.Sprintf("tf-testaccrecsprefixlistdrg")
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AlicloudECSPrefixListBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"max_entries": "3",
					"entry": []map[string]interface{}{
						{
							"description": name,
							"cidr":        "192.168.0.0/24",
						},
					},
					"description":      name,
					"prefix_list_name": name,
					"address_family":   "IPv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_entries":      "3",
						"entry.#":          "1",
						"description":      name,
						"prefix_list_name": name,
						"address_family":   "IPv4",
					}),
					testAccCheckPrefixListResourceGroupIdEmpty(resourceId),
					testAccCheckPrefixListDefaultResourceGroup(resourceId),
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

func testAccCheckPrefixListIdCaptured(resourceId string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource %s has an empty ID", resourceId)
		}
		*target = rs.Primary.ID
		return nil
	}
}

func testAccCheckPrefixListReplaced(resourceId string, previousId *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if previousId == nil || *previousId == "" {
			return fmt.Errorf("previous prefix list ID was not captured")
		}
		if rs.Primary.ID == *previousId {
			return fmt.Errorf("%s was not replaced: ID is still %s", resourceId, *previousId)
		}
		return nil
	}
}

func testAccCheckPrefixListDestroyed(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if id == nil || *id == "" {
			return fmt.Errorf("previous prefix list ID was not captured")
		}
		service := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		return retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			if _, err := service.DescribeEcsPrefixList(*id); err != nil {
				if errs.NotFoundError(err) {
					return nil
				}
				return retry.NonRetryableError(err)
			}
			return retry.RetryableError(fmt.Errorf("replaced prefix list %s still exists", *id))
		})
	}
}

func testAccCheckPrefixListResourceGroupId(resourceId, groupDataSourceId, index string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		dataSource, ok := s.RootModule().Resources[groupDataSourceId]
		if !ok {
			return fmt.Errorf("data source %s not found in state", groupDataSourceId)
		}
		expected := dataSource.Primary.Attributes["ids."+index]
		if expected == "" {
			return fmt.Errorf("data source %s has no ids.%s", groupDataSourceId, index)
		}
		service := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		return retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			actual, err := service.DescribeEcsPrefixListResourceGroupId(rs.Primary.ID, time.Minute)
			if err != nil {
				if errs.NotFoundError(err) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			if actual != expected {
				return retry.RetryableError(fmt.Errorf("ECS reports resource group %q for %s, expected %q", actual, rs.Primary.ID, expected))
			}
			return nil
		})
	}
}

func testAccCheckPrefixListResourceGroupIdEmpty(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if got := rs.Primary.Attributes["resource_group_id"]; got != "" {
			return fmt.Errorf("expected empty resource_group_id in state for the default resource group, got %q", got)
		}
		return nil
	}
}

func testAccCheckPrefixListDefaultResourceGroup(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		service := ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
		return retry.RetryContext(context.Background(), 2*time.Minute, func() *retry.RetryError {
			actual, err := service.DescribeEcsPrefixListResourceGroupId(rs.Primary.ID, time.Minute)
			if err != nil {
				if errs.NotFoundError(err) {
					return retry.RetryableError(err)
				}
				return retry.NonRetryableError(err)
			}
			if actual != "" {
				return retry.NonRetryableError(fmt.Errorf("expected the default resource group to report no ResourceGroupId, got %q", actual))
			}
			return nil
		})
	}
}
