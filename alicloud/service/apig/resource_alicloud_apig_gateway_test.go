package apig_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfstate "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Apig Gateway. >>> Resource test cases, automatically generated.
// Case 资源组接入_prepay 9249
func TestAccAliCloudApigGateway_basic9249(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigGatewayMap9249)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapiggateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigGatewayBasicDependence9249)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name": name,
					"spec":         "apigw.small.x1",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${data.alicloud_vpcs.default.ids.0}",
						},
					},
					"network_access_config": []map[string]interface{}{
						{
							"type": "Intranet",
						},
					},
					"zone_config": []map[string]interface{}{
						{
							"select_option": "Auto",
						},
					},
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.default.ids.0}",
						},
					},
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable": "false",
								},
							},
						},
					},
					"payment_type":      "Subscription",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":      name,
						"spec":              "apigw.small.x1",
						"payment_type":      "Subscription",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
		},
	})
}

var AlicloudApigGatewayMap9249 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudApigGatewayBasicDependence9249(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}


`, name)
}

// Case 资源组接入_postpay 9246
func TestAccAliCloudApigGateway_basic9246(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigGatewayMap9246)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapiggateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigGatewayBasicDependence9246)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name": name,
					"spec":         "apigw.small.x1",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${data.alicloud_vpcs.default.ids.0}",
						},
					},
					"network_access_config": []map[string]interface{}{
						{
							"type": "Intranet",
						},
					},
					"zone_config": []map[string]interface{}{
						{
							"select_option": "Auto",
						},
					},
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.default.ids.0}",
						},
					},
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable": "false",
								},
							},
						},
					},
					"payment_type":      "PayAsYouGo",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":      name,
						"spec":              "apigw.small.x1",
						"payment_type":      "PayAsYouGo",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name":      name + "_update",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":      name + "_update",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
		},
	})
}

var AlicloudApigGatewayMap9246 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudApigGatewayBasicDependence9246(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}


`, name)
}

// Case aigateway_postpay 10903
func TestAccAliCloudApigGateway_basic10903(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigGatewayMap10903)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigGatewayBasicDependence10903)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name": name,
					"spec":         "aigw.small.x1",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${data.alicloud_vswitches.j.vpc_id}",
						},
					},
					"network_access_config": []map[string]interface{}{
						{
							"type": "Intranet",
						},
					},
					"zone_config": []map[string]interface{}{
						{
							"select_option": "Manual",
						},
					},
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.j.ids.0}",
						},
					},
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable": "false",
								},
							},
						},
					},
					"zones": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.j.ids.0}",
							"zone_id":    "${data.alicloud_vswitches.j.zone_id}",
						},
						{
							"vswitch_id": "${data.alicloud_vswitches.k.ids.0}",
							"zone_id":    "${data.alicloud_vswitches.k.zone_id}",
						},
					},
					"payment_type":      "PayAsYouGo",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"gateway_type":      "AI",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":      name,
						"spec":              "aigw.small.x1",
						"payment_type":      "PayAsYouGo",
						"resource_group_id": acctest.CHECKSET,
						"gateway_type":      "AI",
						"zones.#":           "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name":      name + "_update",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":      name + "_update",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF",
						"tags.For":     "Test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF-update",
						"For":     "Test-update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "2",
						"tags.Created": "TF-update",
						"tags.For":     "Test-update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%":       "0",
						"tags.Created": acctest.REMOVEKEY,
						"tags.For":     acctest.REMOVEKEY,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
		},
	})
}

var AlicloudApigGatewayMap10903 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudApigGatewayBasicDependence10903(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "k" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-hangzhou-k"
}

data "alicloud_vswitches" "j" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = "cn-hangzhou-j"
}


`, name)
}

// Test Apig Gateway. <<< Resource test cases, automatically generated.

// Test Apig Gateway. gateway_edition coverage.
func TestAccAliCloudApigGateway_basic_edition(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudApigGatewayEditionMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapiggwedition%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudApigGatewayEditionDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name":    name,
					"gateway_edition": "Professional",
					"spec":            "apigw.small.x1",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${data.alicloud_vpcs.default.ids.0}",
						},
					},
					"network_access_config": []map[string]interface{}{
						{
							"type": "Intranet",
						},
					},
					"zone_config": []map[string]interface{}{
						{
							"select_option": "Auto",
						},
					},
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.default.ids.0}",
						},
					},
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable": "false",
								},
							},
						},
					},
					"payment_type":      "PayAsYouGo",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":    name,
						"gateway_edition": "Professional",
						"spec":            "apigw.small.x1",
						"payment_type":    "PayAsYouGo",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
		},
	})
}

var AliCloudApigGatewayEditionMap = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudApigGatewayEditionDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}
`, name)
}

// collection-order: bypass zones -- ForceNew TypeList (zones.ForceNew=true at resource_alicloud_apig_gateway.go:291); any member reorder forces replacement, so memberOrder convergence is impossible by schema contract. ACC TestAccAliCloudApigGateway_memberOrder step2 confirmed -/+ destroy and create replacement (zones reorder reassigns the server-coupled primary vswitch whose vswitch_id is also ForceNew, forcing full replacement). Per-property adjudication, not a uniform historical bypass.

// Case apig gateway log config backed by an existing SLS project.
func TestAccAliCloudApigGateway_logConfigSlsProject(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudApigGatewayLogConfigSlsProjectMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapigsls%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudApigGatewayLogConfigSlsProjectDependence)
	var gatewayId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name": name,
					"spec":         "apigw.small.x1",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${data.alicloud_vpcs.default.ids.0}",
						},
					},
					"network_access_config": []map[string]interface{}{
						{
							"type": "Intranet",
						},
					},
					"zone_config": []map[string]interface{}{
						{
							"select_option": "Auto",
						},
					},
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.default.ids.0}",
						},
					},
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable":       "true",
									"project_name": "${alicloud_log_project.first.project_name}",
								},
							},
						},
					},
					"payment_type":      "PayAsYouGo",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":                    name,
						"spec":                            "apigw.small.x1",
						"payment_type":                    "PayAsYouGo",
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "true",
						"log_config.0.sls.0.project_name": name + "-first",
					}),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[resourceId]
						if !ok || rs.Primary == nil || rs.Primary.ID == "" {
							return fmt.Errorf("apig gateway ID is empty after create")
						}
						gatewayId = rs.Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
			{
				// Clear the feature outside Terraform while the state still holds the configured project.
				PreConfig: func() {
					if gatewayId == "" {
						t.Fatalf("apig gateway ID is empty before the out-of-band feature clear")
					}
					client := acctest.Provider.Meta().(*tfclient.AliyunClient)
					apigService := apig.NewService(client)
					clearedValue, err := json.Marshal(map[string]interface{}{
						"gatewayId":       gatewayId,
						"enable":          false,
						"projectName":     "",
						"nginxCompatible": false,
					})
					if err != nil {
						t.Fatalf("marshal cleared gateway feature value: %s", err)
					}
					if err := apigService.UpdateApigGatewayFeature(gatewayId, "log-config", string(clearedValue)); err != nil {
						t.Fatalf("clear gateway feature outside Terraform: %s", err)
					}
					deadline := time.Now().Add(3 * time.Minute)
					for {
						feature, err := apigService.DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							t.Fatalf("read gateway feature after the out-of-band clear: %s", err)
						}
						if feature == nil {
							break
						}
						projectName, _ := feature["projectName"].(string)
						enabled, _ := feature["enable"].(bool)
						if projectName == "" && !enabled {
							break
						}
						if time.Now().After(deadline) {
							t.Fatalf("gateway feature was not cleared outside Terraform in time")
						}
						time.Sleep(5 * time.Second)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable":       "true",
									"project_name": "${alicloud_log_project.first.project_name}",
								},
							},
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// Re-apply the original configuration; the out-of-band clear must be repaired.
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable":       "true",
									"project_name": "${alicloud_log_project.first.project_name}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "true",
						"log_config.0.sls.0.project_name": name + "-first",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
			{
				// Switch the log store to the second project.
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable":       "true",
									"project_name": "${alicloud_log_project.second.project_name}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "true",
						"log_config.0.sls.0.project_name": name + "-second",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
			{
				// Omitting project_name keeps the project configured on the gateway: the plan stays
				// empty and the remote log feature is not cleared (F-01 regression).
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable": "true",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "true",
						"log_config.0.sls.0.project_name": name + "-second",
					}),
					func(_ *terraform.State) error {
						client := acctest.Provider.Meta().(*tfclient.AliyunClient)
						feature, err := apig.NewService(client).DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							return err
						}
						if enabled, _ := feature["enable"].(bool); !enabled {
							return fmt.Errorf("gateway feature logging is disabled, want enabled")
						}
						if project, _ := feature["projectName"].(string); project != name+"-second" {
							return fmt.Errorf("gateway feature project = %q, want %q", project, name+"-second")
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
			{
				// The symmetric case for enable: omitting it preserves the enabled log feature.
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"project_name": "${alicloud_log_project.second.project_name}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "true",
						"log_config.0.sls.0.project_name": name + "-second",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
			{
				// Disable logging without clearing the selected project, while preserving an unmanaged feature key.
				PreConfig: func() {
					client := acctest.Provider.Meta().(*tfclient.AliyunClient)
					apigService := apig.NewService(client)
					feature, err := apigService.DescribeApigGatewayFeature(gatewayId, "log-config")
					if err != nil {
						t.Fatalf("read gateway feature before setting unmanaged key: %s", err)
					}
					if feature == nil {
						t.Fatalf("gateway feature is empty before setting unmanaged key")
					}
					feature["nginxCompatible"] = true
					value, err := json.Marshal(feature)
					if err != nil {
						t.Fatalf("marshal gateway feature with unmanaged key: %s", err)
					}
					if err := apigService.UpdateApigGatewayFeature(gatewayId, "log-config", string(value)); err != nil {
						t.Fatalf("set unmanaged gateway feature key: %s", err)
					}
					deadline := time.Now().Add(3 * time.Minute)
					for {
						current, err := apigService.DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							t.Fatalf("read unmanaged gateway feature key: %s", err)
						}
						compatible, _ := current["nginxCompatible"].(bool)
						if compatible {
							break
						}
						if time.Now().After(deadline) {
							t.Fatalf("unmanaged gateway feature key did not converge")
						}
						time.Sleep(5 * time.Second)
					}
				},
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable":       "false",
									"project_name": "${alicloud_log_project.second.project_name}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "false",
						"log_config.0.sls.0.project_name": name + "-second",
					}),
					func(_ *terraform.State) error {
						client := acctest.Provider.Meta().(*tfclient.AliyunClient)
						feature, err := apig.NewService(client).DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							return err
						}
						if enabled, _ := feature["enable"].(bool); enabled {
							return fmt.Errorf("gateway feature logging is enabled, want disabled")
						}
						if project, _ := feature["projectName"].(string); project != name+"-second" {
							return fmt.Errorf("gateway feature project = %q, want %q", project, name+"-second")
						}
						if compatible, _ := feature["nginxCompatible"].(bool); !compatible {
							return fmt.Errorf("unmanaged nginxCompatible was not preserved")
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
			{
				// A declared block without a project must converge: the post-apply plan stays empty
				// and the omitted project stays configured on the gateway instead of being cleared.
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable": "false",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "false",
						"log_config.0.sls.0.project_name": name + "-second",
					}),
					func(_ *terraform.State) error {
						client := acctest.Provider.Meta().(*tfclient.AliyunClient)
						feature, err := apig.NewService(client).DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							return err
						}
						if project, _ := feature["projectName"].(string); project != name+"-second" {
							return fmt.Errorf("gateway feature project = %q, want %q", project, name+"-second")
						}
						return nil
					},
				),
			},
			{
				// Import cannot rebuild a config-declared empty block (no configuration is available
				// during import), so log_config is ignored here; the Read keep-branch is covered by
				// TestUnitApigGatewayReadKeepsConfiguredLogConfig and the configured-value imports above.
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				// An explicitly empty project differs from omission: it clears only the selected project.
				Config: testAccConfig(map[string]interface{}{
					"log_config": []map[string]interface{}{
						{
							"sls": []map[string]interface{}{
								{
									"enable":       "false",
									"project_name": "",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"log_config.#":                    "1",
						"log_config.0.sls.#":              "1",
						"log_config.0.sls.0.enable":       "false",
						"log_config.0.sls.0.project_name": "",
					}),
					func(_ *terraform.State) error {
						client := acctest.Provider.Meta().(*tfclient.AliyunClient)
						feature, err := apig.NewService(client).DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							return err
						}
						if project, _ := feature["projectName"].(string); project != "" {
							return fmt.Errorf("gateway feature project = %q after explicit empty, want empty", project)
						}
						if compatible, _ := feature["nginxCompatible"].(bool); !compatible {
							return fmt.Errorf("unmanaged nginxCompatible was reset after explicit empty")
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				// Removing the block disables logging and clears the project without resetting unmanaged keys.
				Config: testAccConfig(map[string]interface{}{
					"log_config": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					// The check map accumulates across steps, so the keys asserted by the
					// earlier log_config steps must be dropped once the block is removed.
					testAccCheck(map[string]string{
						"log_config.#":                    "0",
						"log_config.0.sls.#":              acctest.REMOVEKEY,
						"log_config.0.sls.0.enable":       acctest.REMOVEKEY,
						"log_config.0.sls.0.project_name": acctest.REMOVEKEY,
					}),
					func(_ *terraform.State) error {
						client := acctest.Provider.Meta().(*tfclient.AliyunClient)
						feature, err := apig.NewService(client).DescribeApigGatewayFeature(gatewayId, "log-config")
						if err != nil {
							return err
						}
						if enabled, _ := feature["enable"].(bool); enabled {
							return fmt.Errorf("gateway feature logging is enabled after block removal")
						}
						if project, _ := feature["projectName"].(string); project != "" {
							return fmt.Errorf("gateway feature project = %q after block removal, want empty", project)
						}
						if compatible, _ := feature["nginxCompatible"].(bool); !compatible {
							return fmt.Errorf("unmanaged nginxCompatible was reset after block removal")
						}
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
			},
		},
	})
}

var AliCloudApigGatewayLogConfigSlsProjectMap = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudApigGatewayLogConfigSlsProjectDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_log_project" "first" {
  project_name = "${var.name}-first"
  description  = var.name
}

resource "alicloud_log_project" "second" {
  project_name = "${var.name}-second"
  description  = var.name
}
`, name)
}

const unitApigGatewayId = "gw-unit-test"

const unitApigGatewayLogFeature = "log-config"

const unitApigGatewayBody = `{"code":"Ok","message":"success","data":{"gatewayId":"` + unitApigGatewayId + `","name":"unit-gateway","status":"Running"}}`

func newUnitApigGatewayClient(t *testing.T, featuresBody string) *tfclient.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/gateways/" + unitApigGatewayId:
			_, _ = w.Write([]byte(unitApigGatewayBody))
		case "/v1/gateways/" + unitApigGatewayId + "/gateway-features":
			_, _ = w.Write([]byte(featuresBody))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
		}
	}))
	t.Cleanup(server.Close)

	endpoint := strings.TrimPrefix(server.URL, "http://")
	return newUnitApigGatewayClientWithEndpoint(t, endpoint)
}

func newUnitApigGatewayClientWithEndpoint(t *testing.T, endpoint string) *tfclient.AliyunClient {
	t.Helper()
	t.Setenv("NO_PROXY", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	config := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(config)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return client
}

// staleLogConfigState mirrors a refresh where the state still holds the previously configured project.
var staleLogConfigState = map[string]string{
	"log_config.#":                    "1",
	"log_config.0.sls.#":              "1",
	"log_config.0.sls.0.enable":       "true",
	"log_config.0.sls.0.project_name": "stale-project",
}

func newUnitApigGatewayState(t *testing.T, attributes map[string]string) *schema.ResourceData {
	t.Helper()
	return apig.ResourceGateway().Data(&tfstate.InstanceState{
		ID:         unitApigGatewayId,
		Attributes: attributes,
	})
}

func resourceGatewayReadForUnitTest(d *schema.ResourceData, client *tfclient.AliyunClient) error {
	return apig.ResourceGateway().Read(d, client)
}

func TestUnitApigGatewayReadNormalizesLogConfig(t *testing.T) {
	for _, tc := range []struct {
		name         string
		featuresBody string
		stateAttrs   map[string]string
		wantErr      bool
		wantCount    int
		wantEnable   bool
		wantProject  string
	}{
		{
			name:         "feature list is empty",
			featuresBody: `{"code":"Ok","data":{"items":[]}}`,
			stateAttrs:   staleLogConfigState,
			wantCount:    0,
		},
		{
			name:         "feature list items omitted",
			featuresBody: `{"code":"Ok","data":{}}`,
			stateAttrs:   staleLogConfigState,
			wantCount:    0,
		},
		{
			name:         "target feature value omitted",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"}}]}}`,
			stateAttrs:   staleLogConfigState,
			wantCount:    0,
		},
		{
			name:         "target feature value cleared",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"gatewayId\":\"` + unitApigGatewayId + `\",\"enable\":false,\"projectName\":\"\",\"nginxCompatible\":false}"}]}}`,
			stateAttrs:   staleLogConfigState,
			wantCount:    0,
		},
		{
			name:         "target feature configured",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"enable-gzip"},"value":"true"},{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			stateAttrs:   staleLogConfigState,
			wantCount:    1,
			wantEnable:   true,
			wantProject:  "unit-project",
		},
		{
			name:         "remote feature configured without prior state",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			stateAttrs:   map[string]string{},
			wantCount:    1,
			wantEnable:   true,
			wantProject:  "unit-project",
		},
		{
			name:         "feature enable has wrong type",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":\"false\",\"projectName\":\"\"}"}]}}`,
			stateAttrs:   staleLogConfigState,
			wantErr:      true,
		},
		{
			name:         "feature projectName has wrong type",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":false,\"projectName\":7}"}]}}`,
			stateAttrs:   staleLogConfigState,
			wantErr:      true,
		},
		{
			name:         "feature response items is malformed",
			featuresBody: `{"code":"Ok","data":{"items":"oops"}}`,
			stateAttrs:   staleLogConfigState,
			wantErr:      true,
		},
		{
			// A gateway that does not manage log_config keeps refreshing when the feature API
			// reports the gateway as absent.
			name:         "unmanaged gateway tolerates feature NotFound",
			featuresBody: `{"code":"NotFound.GatewayNotFound","message":"not found"}`,
			stateAttrs:   map[string]string{},
			wantCount:    0,
		},
		{
			name:         "unmanaged gateway propagates non-NotFound feature errors",
			featuresBody: `{"code":"InternalError","message":"boom"}`,
			stateAttrs:   map[string]string{},
			wantErr:      true,
		},
		{
			name:         "managed gateway propagates feature NotFound",
			featuresBody: `{"code":"NotFound.GatewayNotFound","message":"not found"}`,
			stateAttrs:   staleLogConfigState,
			wantErr:      true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newUnitApigGatewayClient(t, tc.featuresBody)
			d := newUnitApigGatewayState(t, tc.stateAttrs)
			err := resourceGatewayReadForUnitTest(d, client)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("resourceGatewayRead() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("resourceGatewayRead() error = %s", err)
			}
			if got := d.Get("log_config.#").(int); got != tc.wantCount {
				t.Fatalf("log_config.# = %d, want %d", got, tc.wantCount)
			}
			if tc.wantCount == 0 {
				return
			}
			if got := d.Get("log_config.0.sls.0.enable").(bool); got != tc.wantEnable {
				t.Fatalf("log_config.0.sls.0.enable = %t, want %t", got, tc.wantEnable)
			}
			if got := d.Get("log_config.0.sls.0.project_name").(string); got != tc.wantProject {
				t.Fatalf("log_config.0.sls.0.project_name = %q, want %q", got, tc.wantProject)
			}
		})
	}
}

// A configured block that is already disabled must keep its shape when the remote feature is
// cleared, otherwise every plan would add the block again and never converge.
func TestUnitApigGatewayReadKeepsConfiguredLogConfig(t *testing.T) {
	client := newUnitApigGatewayClient(t, `{"code":"Ok","data":{"items":[{"definition":{"name":"`+unitApigGatewayLogFeature+`"},"value":"{\"enable\":false,\"projectName\":\"\"}"}]}}`)
	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"log_config": []interface{}{
			map[string]interface{}{
				"sls": []interface{}{
					map[string]interface{}{
						"enable": false,
					},
				},
			},
		},
	})
	d.SetId(unitApigGatewayId)
	if err := resourceGatewayReadForUnitTest(d, client); err != nil {
		t.Fatalf("resourceGatewayRead() error = %s", err)
	}
	if got := d.Get("log_config.#").(int); got != 1 {
		t.Fatalf("log_config.# = %d, want 1", got)
	}
	if got := d.Get("log_config.0.sls.#").(int); got != 1 {
		t.Fatalf("log_config.0.sls.# = %d, want 1", got)
	}
	if got := d.Get("log_config.0.sls.0.enable").(bool); got {
		t.Fatalf("log_config.0.sls.0.enable = true, want false")
	}
	if got := d.Get("log_config.0.sls.0.project_name").(string); got != "" {
		t.Fatalf("log_config.0.sls.0.project_name = %q, want empty", got)
	}
}

// Access log delivery lives on the "log-config" feature. A value on "log-request-response"
// (request/response body capture) must never be read back as log_config.
func TestUnitApigGatewayReadIgnoresRequestResponseFeature(t *testing.T) {
	body := `{"code":"Ok","data":{"items":[{"definition":{"name":"log-request-response"},"value":"{\"enable\":true,\"projectName\":\"wrong-project\"}"},{"definition":{"name":"log-config"},"value":"{\"enable\":false}"}]}}`
	client := newUnitApigGatewayClient(t, body)
	d := newUnitApigGatewayState(t, map[string]string{})
	if err := resourceGatewayReadForUnitTest(d, client); err != nil {
		t.Fatalf("resourceGatewayRead() error = %s", err)
	}
	if got := d.Get("log_config.#").(int); got != 0 {
		t.Fatalf("log_config.# = %d, want 0 (log-request-response must not populate log_config)", got)
	}
}

func TestUnitApigGatewayFeatureResponseValidation(t *testing.T) {
	for _, tc := range []struct {
		name           string
		featuresBody   string
		wantErr        bool
		wantListLength int
	}{
		{
			name:           "empty items array",
			featuresBody:   `{"code":"Ok","data":{"items":[]}}`,
			wantListLength: 0,
		},
		{
			name:           "items omitted",
			featuresBody:   `{"code":"Ok","data":{}}`,
			wantListLength: 0,
		},
		{
			name:           "items null",
			featuresBody:   `{"code":"Ok","data":{"items":null}}`,
			wantListLength: 0,
		},
		{
			name:         "items is not an array",
			featuresBody: `{"code":"Ok","data":{"items":"oops"}}`,
			wantErr:      true,
		},
		{
			name:         "data is missing",
			featuresBody: `{"code":"Ok","message":"success"}`,
			wantErr:      true,
		},
		{
			name:         "data is not an object",
			featuresBody: `{"code":"Ok","data":"oops"}`,
			wantErr:      true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newUnitApigGatewayClient(t, tc.featuresBody)
			items, err := apig.NewService(client).ListApigGatewayFeatures(unitApigGatewayId)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ListApigGatewayFeatures() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("ListApigGatewayFeatures() error = %s", err)
			}
			if len(items) != tc.wantListLength {
				t.Fatalf("ListApigGatewayFeatures() length = %d, want %d", len(items), tc.wantListLength)
			}
		})
	}
}

func TestUnitApigGatewayFeatureDescribeRejectsMalformedItems(t *testing.T) {
	for _, tc := range []struct {
		name         string
		featuresBody string
		wantErr      bool
		wantNil      bool
		wantProject  string
	}{
		{
			name:         "unrelated non-object item is skipped",
			featuresBody: `{"code":"Ok","data":{"items":["oops",{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			wantProject:  "unit-project",
		},
		{
			name:         "unrelated missing definition is skipped",
			featuresBody: `{"code":"Ok","data":{"items":[{"value":"true"},{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			wantProject:  "unit-project",
		},
		{
			name:         "unrelated missing definition name is skipped",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{},"value":"true"},{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			wantProject:  "unit-project",
		},
		{
			name:         "unrelated non-string definition name is skipped",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":1},"value":"true"},{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			wantProject:  "unit-project",
		},
		{
			name:         "target feature is absent",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"enable-gzip"},"value":"true"}]}}`,
			wantNil:      true,
		},
		{
			name:         "target feature value is omitted",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"}}]}}`,
			wantNil:      true,
		},
		{
			name:         "target feature value is not json",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"not-json"}]}}`,
			wantErr:      true,
		},
		{
			name:         "target feature value is not a string",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":{}}]}}`,
			wantErr:      true,
		},
		{
			name:         "target feature has multiple json values",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{} {}"}]}}`,
			wantErr:      true,
		},
		{
			name:         "target feature value is json",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"projectName\":\"unit-project\"}"}]}}`,
			wantProject:  "unit-project",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newUnitApigGatewayClient(t, tc.featuresBody)
			feature, err := apig.NewService(client).DescribeApigGatewayFeature(unitApigGatewayId, unitApigGatewayLogFeature)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("DescribeApigGatewayFeature() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("DescribeApigGatewayFeature() error = %s", err)
			}
			if tc.wantNil {
				if feature != nil {
					t.Fatalf("DescribeApigGatewayFeature() = %v, want nil", feature)
				}
				return
			}
			if feature == nil {
				t.Fatalf("DescribeApigGatewayFeature() = nil, want parsed value")
			}
			if got := feature["projectName"]; got != tc.wantProject {
				t.Fatalf("projectName = %v, want %q", got, tc.wantProject)
			}
		})
	}
}

func TestUnitApigGatewayFeatureDescribePreservesJSONNumbers(t *testing.T) {
	client := newUnitApigGatewayClient(t, `{"code":"Ok","data":{"items":[{"definition":{"name":"`+unitApigGatewayLogFeature+`"},"value":"{\"enable\":true,\"projectName\":\"unit-project\",\"bodyMaxSize\":9007199254740993}"}]}}`)
	feature, err := apig.NewService(client).DescribeApigGatewayFeature(unitApigGatewayId, unitApigGatewayLogFeature)
	if err != nil {
		t.Fatalf("DescribeApigGatewayFeature() error = %s", err)
	}
	number, ok := feature["bodyMaxSize"].(json.Number)
	if !ok {
		t.Fatalf("bodyMaxSize type = %T, want json.Number", feature["bodyMaxSize"])
	}
	if number.String() != "9007199254740993" {
		t.Fatalf("bodyMaxSize = %s, want exact integer literal", number)
	}
	encoded, err := json.Marshal(feature)
	if err != nil {
		t.Fatalf("json.Marshal() error = %s", err)
	}
	if !strings.Contains(string(encoded), `"bodyMaxSize":9007199254740993`) {
		t.Fatalf("json.Marshal() changed the numeric literal: %s", encoded)
	}
}

func TestUnitApigGatewayProjectNameExplicitEmptyPlan(t *testing.T) {
	for _, tc := range []struct {
		name          string
		explicitEmpty bool
	}{
		{name: "explicit empty produces an update", explicitEmpty: true},
		{name: "omitted project remains unchanged", explicitEmpty: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &tfstate.InstanceState{
				ID: unitApigGatewayId,
				Attributes: map[string]string{
					"payment_type":                    "PayAsYouGo",
					"zone_config.#":                   "1",
					"zone_config.0.select_option":     "Auto",
					"log_config.#":                    "1",
					"log_config.0.sls.#":              "1",
					"log_config.0.sls.0.enable":       "false",
					"log_config.0.sls.0.project_name": "old-project",
				},
			}
			sls := map[string]interface{}{"enable": false}
			rawProjectName := cty.NullVal(cty.String)
			if tc.explicitEmpty {
				sls["project_name"] = ""
				rawProjectName = cty.StringVal("")
			}
			state.RawConfig = cty.ObjectVal(map[string]cty.Value{
				"payment_type": cty.StringVal("PayAsYouGo"),
				"zone_config": cty.ListVal([]cty.Value{
					cty.ObjectVal(map[string]cty.Value{"select_option": cty.StringVal("Auto")}),
				}),
				"log_config": cty.ListVal([]cty.Value{
					cty.ObjectVal(map[string]cty.Value{
						"sls": cty.ListVal([]cty.Value{
							cty.ObjectVal(map[string]cty.Value{
								"enable":       cty.BoolVal(false),
								"project_name": rawProjectName,
							}),
						}),
					}),
				}),
			})
			config := tfstate.NewResourceConfigRaw(map[string]interface{}{
				"payment_type": "PayAsYouGo",
				"zone_config": []interface{}{
					map[string]interface{}{"select_option": "Auto"},
				},
				"log_config": []interface{}{
					map[string]interface{}{"sls": []interface{}{sls}},
				},
			})
			diff, err := apig.ResourceGateway().Diff(context.Background(), state, config, nil)
			if err != nil {
				t.Fatalf("Resource.Diff() error = %s", err)
			}
			if !tc.explicitEmpty {
				if diff != nil {
					if change := diff.Attributes["log_config.0.sls.0.project_name"]; change != nil {
						t.Fatalf("omitted project produced a child diff: %#v", change)
					}
				}
				return
			}
			if diff == nil || diff.Empty() {
				t.Fatalf("explicit empty produced no diff")
			}
			change := diff.Attributes["log_config.0.sls.0.project_name"]
			if change == nil {
				t.Fatalf("explicit empty child diff is missing: %#v", diff.Attributes)
			}
			if change.Old != "old-project" || change.New != "" || change.NewComputed {
				t.Fatalf("explicit empty child diff = %#v, want old-project to literal empty", change)
			}
		})
	}
}

func TestUnitApigGatewayUpdateFeatureRequest(t *testing.T) {
	for _, tc := range []struct {
		name             string
		noPriorBlock     bool
		configured       bool
		enable           bool
		projectName      string
		initialFeature   map[string]interface{}
		responseAfterPut string
		wantErr          bool
		wantPuts         []string
	}{
		{
			name:           "never configured makes no feature write",
			noPriorBlock:   true,
			initialFeature: map[string]interface{}{"enable": true, "projectName": "old-project"},
		},
		{
			name:           "removed block disables delivery",
			configured:     false,
			initialFeature: map[string]interface{}{"enable": true, "projectName": "old-project", "useDefaultProject": true},
			wantPuts:       []string{`{"enable":false}`},
		},
		{
			name:           "first bind on a disabled gateway sends enable and project",
			configured:     true,
			enable:         true,
			projectName:    "new-project",
			initialFeature: map[string]interface{}{"enable": false},
			wantPuts:       []string{`{"enable":true,"projectName":"new-project"}`},
		},
		{
			name:           "same project already bound needs no rebind",
			configured:     true,
			enable:         true,
			projectName:    "new-project",
			initialFeature: map[string]interface{}{"enable": true, "projectName": "new-project", "useDefaultProject": false},
			wantPuts:       []string{`{"enable":true,"projectName":"new-project"}`},
		},
		{
			name:           "changing project on an enabled gateway disables first then rebinds",
			configured:     true,
			enable:         true,
			projectName:    "new-project",
			initialFeature: map[string]interface{}{"enable": true, "projectName": "old-project", "useDefaultProject": true},
			wantPuts:       []string{`{"enable":false}`, `{"enable":true,"projectName":"new-project"}`},
		},
		{
			name:           "gateway still delivering to default project rebinds even for the same project name",
			configured:     true,
			enable:         true,
			projectName:    "new-project",
			initialFeature: map[string]interface{}{"enable": true, "projectName": "new-project", "useDefaultProject": true},
			wantPuts:       []string{`{"enable":false}`, `{"enable":true,"projectName":"new-project"}`},
		},
		{
			name:           "disabled block without project disables once",
			configured:     true,
			enable:         false,
			projectName:    "",
			initialFeature: map[string]interface{}{"enable": true, "projectName": "old-project", "useDefaultProject": false},
			wantPuts:       []string{`{"enable":false}`},
		},
		{
			name:           "disabled block retains selected project",
			configured:     true,
			enable:         false,
			projectName:    "second-project",
			initialFeature: map[string]interface{}{"enable": true, "projectName": "old-project", "useDefaultProject": false},
			wantPuts:       []string{`{"enable":false,"projectName":"second-project"}`},
		},
		{
			name:             "wrong typed response does not converge",
			configured:       true,
			enable:           false,
			projectName:      "",
			initialFeature:   map[string]interface{}{"enable": true, "projectName": "old-project"},
			responseAfterPut: `{"gatewayId":"gw-unit-test","enable":"false","projectName":7}`,
			wantErr:          true,
			wantPuts:         []string{`{"enable":false}`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			featurePath := "/v1/gateways/" + unitApigGatewayId + "/gateway-features/" + unitApigGatewayLogFeature
			currentValue, err := json.Marshal(tc.initialFeature)
			if err != nil {
				t.Fatalf("marshal initial feature: %s", err)
			}
			var puts []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigGatewayId:
					_, _ = w.Write([]byte(unitApigGatewayBody))
				case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigGatewayId+"/gateway-features":
					if tc.noPriorBlock {
						_ = json.NewEncoder(w).Encode(map[string]interface{}{
							"code": "Ok",
							"data": map[string]interface{}{"items": []interface{}{}},
						})
						return
					}
					value := string(currentValue)
					if tc.responseAfterPut != "" && len(puts) > 0 {
						value = tc.responseAfterPut
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{
						"code": "Ok",
						"data": map[string]interface{}{
							"items": []interface{}{
								map[string]interface{}{
									"definition": map[string]interface{}{"name": unitApigGatewayLogFeature},
									"value":      value,
								},
							},
						},
					})
				case r.Method == http.MethodPut && r.URL.Path == featurePath:
					var body struct {
						Value string `json:"value"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					puts = append(puts, body.Value)
					currentValue = []byte(body.Value)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"code": "Ok", "message": "success"})
				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
				}
			}))
			t.Cleanup(server.Close)
			client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))

			attributes := map[string]string{}
			if !tc.noPriorBlock {
				attributes = map[string]string{
					"log_config.#":                    "1",
					"log_config.0.sls.#":              "1",
					"log_config.0.sls.0.enable":       "true",
					"log_config.0.sls.0.project_name": "old-project",
				}
			}
			state := &tfstate.InstanceState{
				ID:         unitApigGatewayId,
				Attributes: attributes,
			}
			diff := &tfstate.InstanceDiff{Attributes: map[string]*tfstate.ResourceAttrDiff{}}
			if tc.noPriorBlock {
				diff.Attributes["log_config.#"] = &tfstate.ResourceAttrDiff{Old: "0", New: "0"}
			} else if tc.configured {
				diff.Attributes["log_config.#"] = &tfstate.ResourceAttrDiff{Old: "1", New: "1"}
				diff.Attributes["log_config.0.sls.#"] = &tfstate.ResourceAttrDiff{Old: "1", New: "1"}
				diff.Attributes["log_config.0.sls.0.enable"] = &tfstate.ResourceAttrDiff{Old: "true", New: fmt.Sprint(tc.enable)}
				diff.Attributes["log_config.0.sls.0.project_name"] = &tfstate.ResourceAttrDiff{Old: "old-project", New: tc.projectName}
			} else {
				diff.Attributes["log_config.#"] = &tfstate.ResourceAttrDiff{Old: "1", New: "0"}
			}

			nextState, diagnostics := apig.ResourceGateway().Apply(context.Background(), state, diff, client)
			if tc.wantErr {
				if !diagnostics.HasError() {
					t.Fatalf("Resource.Apply() error = nil, want wrong-type convergence error")
				}
			} else {
				if diagnostics.HasError() {
					t.Fatalf("Resource.Apply() diagnostics = %v", diagnostics)
				}
				if nextState == nil {
					t.Fatalf("Resource.Apply() state = nil")
				}
			}
			if len(puts) != len(tc.wantPuts) {
				t.Fatalf("feature PUT bodies = %#v, want %#v", puts, tc.wantPuts)
			}
			for i, want := range tc.wantPuts {
				if puts[i] != want {
					t.Fatalf("feature PUT[%d] = %s, want %s", i, puts[i], want)
				}
			}
		})
	}
}
