package ecs_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/ecs"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudECSDeploymentSet_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_deployment_set.default"
	ra := resourceAttrInit(resourceId, AliCloudECSDeploymentSetMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsDeploymentSet")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSDeploymentSetBasicDependence0)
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
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"deployment_set_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deployment_set_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
		},
	})
}

func TestAccAliCloudECSDeploymentSet_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_deployment_set.default"
	ra := resourceAttrInit(resourceId, AliCloudECSDeploymentSetMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsDeploymentSet")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSDeploymentSetBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":                              "AvailabilityGroup",
					"deployment_set_name":                   name,
					"description":                           name,
					"on_unable_to_redeploy_failed_instance": "CancelMembershipAndStart",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":            "AvailabilityGroup",
						"deployment_set_name": name,
						"description":         name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
		},
	})
}

func TestAccAliCloudECSDeploymentSet_basic1_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_deployment_set.default"
	ra := resourceAttrInit(resourceId, AliCloudECSDeploymentSetMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsDeploymentSet")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSDeploymentSetBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":                              "AvailabilityGroup",
					"deployment_set_name":                   name,
					"description":                           name,
					"on_unable_to_redeploy_failed_instance": "CancelMembershipAndStart",
					"domain":                                "Default",
					"granularity":                           "Host",
					"group_count":                           "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":            "AvailabilityGroup",
						"domain":              "Default",
						"granularity":         "Host",
						"deployment_set_name": name,
						"description":         name,
						"group_count":         "3",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
		},
	})
}

func TestAccAliCloudECSDeploymentSet_basic2(t *testing.T) {
	var v map[string]interface{}
	var availabilityGroupId string
	var availabilityId string
	resourceId := "alicloud_ecs_deployment_set.default"
	ra := resourceAttrInit(resourceId, AliCloudECSDeploymentSetMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsDeploymentSet")
	rac := resourceAttrCheckInit(rc, ra)
	testAccCheck := rac.resourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSDeploymentSetBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "Availability",
					"deployment_set_name": name,
					"description":         name,
					"type":                "host",
					"affinity":            "3",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":            "Availability",
						"deployment_set_name": name,
						"description":         name,
						"type":                "host",
						"affinity":            "3",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						availabilityId = value
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "Availability",
					"deployment_set_name": name,
					"description":         name,
					"type":                "host",
					"affinity":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"affinity": "3",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != availabilityId {
							return fmt.Errorf("availability identity changed after affinity removal: %q -> %q", availabilityId, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "Availability",
					"deployment_set_name": name,
					"description":         name + "-updated",
					"type":                "host",
					"affinity":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "-updated",
						"affinity":    "3",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != availabilityId {
							return fmt.Errorf("availability identity changed during unrelated update: %q -> %q", availabilityId, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "Availability",
					"deployment_set_name": name,
					"description":         name + "-updated",
					"type":                "host",
					"affinity":            "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"affinity": "5",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != availabilityId {
							return fmt.Errorf("availability identity changed after setting affinity: %q -> %q", availabilityId, value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "Availability",
					"deployment_set_name": name,
					"description":         name + "-updated",
					"type":                "rack",
					"granularity":         "Rack",
					"affinity":            "5",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"type":        "rack",
						"granularity": "Rack",
						"affinity":    "5",
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value == availabilityId {
							return fmt.Errorf("availability identity did not change for type replacement: %q", value)
						}
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"type":                "host",
					"granularity":         REMOVEKEY,
					"affinity":            "3",
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("type.*can only be set when.*Availability"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            REMOVEKEY,
					"deployment_set_name": name,
					"group_count":         "3",
					"type":                REMOVEKEY,
					"affinity":            REMOVEKEY,
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("group_count.*can only be set when.*AvailabilityGroup"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"group_count":         REMOVEKEY,
					"type":                REMOVEKEY,
					"affinity":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":    "AvailabilityGroup",
						"granularity": CHECKSET,
						"type":        NOSET,
						"affinity":    NOSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            REMOVEKEY,
					"deployment_set_name": name,
					"affinity":            "3",
				}),
				ExpectError: regexp.MustCompile("affinity.*can only be set when.*Availability"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            REMOVEKEY,
					"deployment_set_name": name,
					"group_count":         REMOVEKEY,
					"type":                "host",
					"affinity":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":    "Availability",
						"type":        "host",
						"group_count": NOSET,
						"affinity":    "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: strings.Replace(testAccConfig(map[string]interface{}{
					"strategy":            "__UNKNOWN__",
					"deployment_set_name": name,
					"group_count":         REMOVEKEY,
					"type":                "host",
					"affinity":            "3",
				}), `"__UNKNOWN__"`, "uuid()", 1),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("strategy.*must be known during planning"),
			},
			{
				Config: strings.Replace(testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"group_count":         "3",
					"type":                "__UNKNOWN__",
					"affinity":            REMOVEKEY,
				}), `"__UNKNOWN__"`, "uuid()", 1),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("type.*can only be set when.*Availability"),
			},
			{
				Config: strings.Replace(testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"group_count":         "3",
					"type":                REMOVEKEY,
					"affinity":            "__UNKNOWN__",
				}), `"__UNKNOWN__"`, "tonumber(uuid())", 1),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("affinity.*can only be set when.*Availability"),
			},
			{
				Config: strings.Replace(testAccConfig(map[string]interface{}{
					"strategy":            REMOVEKEY,
					"deployment_set_name": name,
					"group_count":         "__UNKNOWN__",
					"type":                REMOVEKEY,
					"affinity":            REMOVEKEY,
				}), `"__UNKNOWN__"`, "tonumber(uuid())", 1),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("group_count.*can only be set when.*AvailabilityGroup"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"group_count":         "3",
					"type":                REMOVEKEY,
					"affinity":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":    "AvailabilityGroup",
						"group_count": "3",
						"type":        NOSET,
						"affinity":    NOSET,
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						availabilityGroupId = value
						return nil
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"on_unable_to_redeploy_failed_instance"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            REMOVEKEY,
					"deployment_set_name": name,
					"group_count":         "5",
					"type":                REMOVEKEY,
					"affinity":            REMOVEKEY,
				}),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("group_count.*can only be set when.*AvailabilityGroup"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"group_count":         "3",
					"type":                REMOVEKEY,
					"affinity":            REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"strategy":    "AvailabilityGroup",
						"group_count": "3",
						"type":        NOSET,
						"affinity":    NOSET,
					}),
					resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
						if value != availabilityGroupId {
							return fmt.Errorf("availability group identity changed after rejected plan: %q -> %q", availabilityGroupId, value)
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccAliCloudECSDeploymentSet_invalidStrategyFields(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_ecs_deployment_set.default"
	ra := resourceAttrInit(resourceId, AliCloudECSDeploymentSetMap0)
	rc := resourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return ecs.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeEcsDeploymentSet")
	rac := resourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%secsdeploymentset%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := resourceTestAccConfigFunc(resourceId, name, AliCloudECSDeploymentSetBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.checkResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"affinity":            "5",
				}),
				ExpectError: regexp.MustCompile("affinity.*can only be set when.*Availability"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            REMOVEKEY,
					"deployment_set_name": name,
					"group_count":         "5",
					"affinity":            REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("group_count.*can only be set when.*AvailabilityGroup"),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"strategy":            "AvailabilityGroup",
					"deployment_set_name": name,
					"type":                "host",
					"group_count":         REMOVEKEY,
					"affinity":            REMOVEKEY,
				}),
				ExpectError: regexp.MustCompile("type.*can only be set when.*Availability"),
			},
		},
	})
}

var AliCloudECSDeploymentSetMap0 = map[string]string{
	"strategy":    CHECKSET,
	"domain":      CHECKSET,
	"granularity": CHECKSET,
}

func AliCloudECSDeploymentSetBasicDependence0(name string) string {
	return fmt.Sprintf(` 
	variable "name" {
  		default = "%s"
	}
`, name)
}
