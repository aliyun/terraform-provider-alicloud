package apig_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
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
	firstProject, secondProject := name+"-first", name+"-second"
	const firstRef = "${alicloud_log_project.first.project_name}"
	const secondRef = "${alicloud_log_project.second.project_name}"
	var gatewayId string
	gatewayCheck := func(s *terraform.State) error {
		rs := s.RootModule().Resources[resourceId]
		if rs == nil || rs.Primary == nil || rs.Primary.ID == "" {
			return fmt.Errorf("APIG gateway ID is empty")
		}
		if gatewayId != "" && rs.Primary.ID != gatewayId {
			return fmt.Errorf("APIG gateway was replaced: got %q, want %q", rs.Primary.ID, gatewayId)
		}
		gatewayId = rs.Primary.ID
		return nil
	}
	logCheck := func(enable bool, project string) resource.TestCheckFunc {
		return testAccCheck(map[string]string{
			"log_config.#":                    "1",
			"log_config.0.sls.#":              "1",
			"log_config.0.sls.0.enable":       fmt.Sprint(enable),
			"log_config.0.sls.0.project_name": project,
		})
	}
	logBlock := func(enable bool, project ...string) []map[string]interface{} {
		sls := map[string]interface{}{"enable": fmt.Sprint(enable)}
		if len(project) > 0 {
			sls["project_name"] = project[0]
		}
		return []map[string]interface{}{{"sls": []map[string]interface{}{sls}}}
	}
	logConfig := func(enable bool, project ...string) string {
		return testAccConfig(map[string]interface{}{"log_config": logBlock(enable, project...)})
	}
	cloudClient := func() *tfclient.AliyunClient { return acctest.Provider.Meta().(*tfclient.AliyunClient) }
	dashboard := func(project string) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			return checkApigGatewayLogDashboard(cloudClient(), gatewayId, project, project == "")
		}
	}
	logstore := func(project string) resource.TestCheckFunc {
		return func(_ *terraform.State) error {
			return checkSlsProjectHasLogstore(cloudClient(), project, apigAccessLogstore)
		}
	}
	importGateway := resource.TestStep{
		ResourceName:            resourceId,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"network_access_config", "zone_config"},
	}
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
					"log_config":        logBlock(true, firstRef),
					"payment_type":      "PayAsYouGo",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					gatewayCheck,
					logCheck(true, firstProject),
					dashboard(firstProject),
					logstore(firstProject),
					func(_ *terraform.State) error {
						return checkApigGatewayRequestResponseUntouched(cloudClient(), gatewayId, firstProject)
					},
				),
			},
			importGateway,
			{
				PreConfig: func() {
					if gatewayId == "" {
						t.Fatal("APIG gateway ID is empty before out-of-band disable")
					}
					client := cloudClient()
					if err := apig.NewService(client).UpdateApigGatewayFeature(gatewayId, "log-config", `{"enable":false}`); err != nil {
						t.Fatalf("disable gateway logging outside Terraform: %s", err)
					}
					if err := checkApigGatewayLogDashboard(client, gatewayId, "", true); err != nil {
						t.Fatal(err)
					}
				},
				Config:             logConfig(true, firstRef),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate)},
				},
			},
			{
				Config: logConfig(true, firstRef),
				Check:  resource.ComposeTestCheckFunc(gatewayCheck, logCheck(true, firstProject), dashboard(firstProject)),
			},
			{
				Config: logConfig(true, secondRef),
				Check:  resource.ComposeTestCheckFunc(gatewayCheck, logCheck(true, secondProject), dashboard(secondProject), logstore(secondProject)),
			},
			importGateway,
			{
				// Omitting project_name preserves the custom project while disabling delivery.
				Config: logConfig(false),
				Check: resource.ComposeTestCheckFunc(gatewayCheck, logCheck(false, secondProject), dashboard(""), func(_ *terraform.State) error {
					_, err := checkApigGatewayLogFeature(cloudClient(), gatewayId, false, false, secondProject)
					return err
				}),
			},
			{
				Config: logConfig(true),
				Check: resource.ComposeTestCheckFunc(gatewayCheck, logCheck(true, secondProject), dashboard(secondProject), func(_ *terraform.State) error {
					_, err := checkApigGatewayLogFeature(cloudClient(), gatewayId, true, false, secondProject)
					return err
				}),
			},
			{
				// Explicit empty switches delivery to the service's default project.
				Config: logConfig(true, ""),
				Check: resource.ComposeTestCheckFunc(gatewayCheck, logCheck(true, ""), func(_ *terraform.State) error {
					client := cloudClient()
					project, err := checkApigGatewayLogFeature(client, gatewayId, true, true, "")
					if err != nil {
						return err
					}
					return checkApigGatewayLogDashboard(client, gatewayId, project, false)
				}),
			},
			{
				Config: logConfig(true, secondRef),
				Check: resource.ComposeTestCheckFunc(gatewayCheck, logCheck(true, secondProject), dashboard(secondProject), func(_ *terraform.State) error {
					_, err := checkApigGatewayLogFeature(cloudClient(), gatewayId, true, false, secondProject)
					return err
				}),
			},
			{
				Config: testAccConfig(map[string]interface{}{"log_config": acctest.REMOVEKEY}),
				Check: resource.ComposeTestCheckFunc(
					gatewayCheck,
					testAccCheck(map[string]string{
						"log_config.#":                    "0",
						"log_config.0.sls.#":              acctest.REMOVEKEY,
						"log_config.0.sls.0.enable":       acctest.REMOVEKEY,
						"log_config.0.sls.0.project_name": acctest.REMOVEKEY,
					}),
					dashboard(""),
					func(_ *terraform.State) error {
						_, err := checkApigGatewayLogFeature(cloudClient(), gatewayId, false, false, "")
						return err
					},
				),
			},
			importGateway,
		},
	})
}

const apigAccessLogstore = "apig-access-log"

// pollApigGatewayLogCheck retries stale observations and transient API failures only.
// A nonempty pending reason means the observation was valid but has not converged.
func pollApigGatewayLogCheck(label string, check func(context.Context) (pending string, err error)) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		pending, err := check(ctx)
		if err != nil {
			if helper.ClassifyRetryError(err, nil) == helper.RetryClassNonRetryable {
				return fmt.Errorf("%s: %w", label, err)
			}
			pending = err.Error()
		}
		if pending == "" {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s did not converge: %s", label, pending)
		case <-ticker.C:
		}
	}
}

func checkApigGatewayLogDashboard(client *tfclient.AliyunClient, gatewayId, expectedProject string, expectDisabled bool) error {
	const notEnabled = "CloudProductInactive.LogDeliveryNotEnabled"
	action := fmt.Sprintf("/v1/gateways/%s/dashboards", gatewayId)
	query := map[string]*string{"name": helper.StringPointer("LOG"), "source": helper.StringPointer("SLS")}
	return pollApigGatewayLogCheck("APIG log dashboard for "+gatewayId, func(_ context.Context) (string, error) {
		response, err := client.RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		if err != nil {
			if strings.Contains(err.Error(), notEnabled) {
				if expectDisabled {
					return "", nil
				}
				return notEnabled, nil
			}
			return "", err
		}
		data, _ := response["data"].(map[string]interface{})
		rawURL, _ := data["url"].(string)
		if rawURL == "" {
			return "dashboard URL is missing", nil
		}
		if expectDisabled {
			return "dashboard is still available; expected " + notEnabled, nil
		}
		dashboardURL, err := url.Parse(rawURL)
		if err != nil {
			return "", fmt.Errorf("parse dashboard URL: %w", err)
		}
		wantPath := "/lognext/project/" + expectedProject + "/logsearch/" + apigAccessLogstore
		if dashboardURL.Path != wantPath && !strings.HasPrefix(dashboardURL.Path, wantPath+"/") {
			return fmt.Sprintf("dashboard path = %q, want %q", dashboardURL.Path, wantPath), nil
		}
		return "", nil
	})
}

func checkSlsProjectHasLogstore(client *tfclient.AliyunClient, project, logstore string) error {
	return pollApigGatewayLogCheck("SLS logstore in "+project, func(ctx context.Context) (string, error) {
		result, err := client.WithLogClientContext(ctx, func(slsClient *sls.Client) (interface{}, error) {
			return slsClient.ListLogStore(project)
		})
		if err != nil {
			var apiErr *sls.Error
			if errors.As(err, &apiErr) && (apiErr.HTTPCode == 429 || apiErr.HTTPCode >= 500 || apiErr.Code == "ProjectNotExist") {
				return err.Error(), nil
			}
			return "", err
		}
		for _, name := range result.([]string) {
			if name == logstore {
				return "", nil
			}
		}
		return logstore + " is not listed", nil
	})
}

func checkApigGatewayRequestResponseUntouched(client *tfclient.AliyunClient, gatewayId, forbiddenProject string) error {
	service := apig.NewService(client)
	return pollApigGatewayLogCheck("APIG request/response feature for "+gatewayId, func(_ context.Context) (string, error) {
		feature, err := service.DescribeApigGatewayFeature(gatewayId, "log-request-response")
		if err != nil {
			return "", err
		}
		if project, found := feature["projectName"]; found {
			return "", fmt.Errorf("log-request-response unexpectedly contains projectName=%v; binding %q must only touch log-config", project, forbiddenProject)
		}
		return "", nil
	})
}

func checkApigGatewayLogFeature(client *tfclient.AliyunClient, gatewayId string, enable, useDefault bool, expectedProject string) (string, error) {
	service := apig.NewService(client)
	var actualProject string
	err := pollApigGatewayLogCheck("APIG log-config for "+gatewayId, func(_ context.Context) (string, error) {
		feature, err := service.DescribeApigGatewayFeature(gatewayId, "log-config")
		if err != nil {
			return "", err
		}
		rawProject, hasProject := feature["projectName"]
		project, _ := rawProject.(string)
		projectMatches := (expectedProject == "" && !hasProject) || (expectedProject != "" && project == expectedProject)
		if useDefault {
			projectMatches = strings.HasPrefix(project, "aliyun-product-data-") && project != "aliyun-product-data-"
		}
		defaultMatches := feature["useDefaultProject"] == useDefault || (!enable && feature["useDefaultProject"] == nil)
		if feature["enable"] != enable || !projectMatches || !defaultMatches {
			return fmt.Sprintf("feature = %v, want enable=%t, useDefaultProject=%t, project=%q", feature, enable, useDefault, expectedProject), nil
		}
		actualProject = project
		return "", nil
	})
	return actualProject, err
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
		wantErrField string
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
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":false}"}]}}`,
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
			name:         "default project is normalized to empty",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"useDefaultProject\":true,\"projectName\":\"aliyun-product-data-unit-test\"}"}]}}`,
			stateAttrs:   staleLogConfigState,
			wantCount:    1,
			wantEnable:   true,
		},
		{
			name:         "feature useDefaultProject has wrong type",
			featuresBody: `{"code":"Ok","data":{"items":[{"definition":{"name":"` + unitApigGatewayLogFeature + `"},"value":"{\"enable\":true,\"useDefaultProject\":\"true\",\"projectName\":\"unit-project\"}"}]}}`,
			stateAttrs:   staleLogConfigState,
			wantErr:      true,
			wantErrField: "useDefaultProject",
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
				if err == nil || !strings.Contains(err.Error(), tc.wantErrField) {
					t.Fatalf("resourceGatewayRead() error = %v, want error (field %q)", err, tc.wantErrField)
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

func TestUnitApigGatewayReadIgnoresRequestResponseFeature(t *testing.T) {
	client := newUnitApigGatewayClient(t, `{"code":"Ok","data":{"items":[{"definition":{"name":"log-request-response"},"value":"{\"enable\":true,\"projectName\":\"legacy-project\"}"}]}}`)
	d := newUnitApigGatewayState(t, staleLogConfigState)
	if err := resourceGatewayReadForUnitTest(d, client); err != nil {
		t.Fatalf("resourceGatewayRead() error = %s", err)
	}
	if got := d.Get("log_config.#").(int); got != 0 {
		t.Fatalf("log_config.# = %d, want 0 when only log-request-response is present", got)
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
	const (
		onA             = `{"enable":true,"projectName":"project-a"}`
		onB             = `{"enable":true,"projectName":"project-b"}`
		offA            = `{"enable":false,"projectName":"project-a"}`
		closed          = `{"enable":false}`
		onDefault       = `{"enable":true}`
		defaultResponse = `{"enable":true,"useDefaultProject":true,"projectName":"aliyun-product-data-unit-test","logStoreName":"apig-access-log","gatewayId":"gw-unit-test"}`
	)
	for _, tc := range []struct {
		name                string
		initial             string
		oldProject          string
		oldEnabled          bool
		configured          bool
		enable              bool
		project             string
		omitProject         bool
		wantPuts            []string
		disableIntermediate string
		finalResponse       string
		wantErr             string
	}{
		{name: "unconfigured"},
		{name: "first custom", initial: closed, configured: true, enable: true, project: "project-a", wantPuts: []string{onA}},
		{name: "same custom skips write", initial: onA, configured: true, enable: true, project: "project-a"},
		{name: "default to custom", initial: defaultResponse, oldEnabled: true, configured: true, enable: true, project: "project-b", wantPuts: []string{closed, onB}},
		{name: "custom A to B", initial: onA, oldProject: "project-a", oldEnabled: true, configured: true, enable: true, project: "project-b", wantPuts: []string{closed, onB}},
		{name: "rebind waits past empty object missing enable", initial: onA, oldProject: "project-a", oldEnabled: true, configured: true, enable: true, project: "project-b", wantPuts: []string{closed, onB}, disableIntermediate: `{}`},
		{name: "custom to default", initial: onA, oldProject: "project-a", oldEnabled: true, configured: true, enable: true, wantPuts: []string{closed, onDefault}, finalResponse: defaultResponse},
		{name: "removed block disables and clears", initial: onA, oldProject: "project-a", oldEnabled: true, wantPuts: []string{closed}},
		{name: "disabled retains explicit project", initial: onA, oldProject: "project-a", oldEnabled: true, configured: true, project: "project-a", wantPuts: []string{offA}},
		{name: "disabled clears explicit empty project", initial: offA, oldProject: "project-a", configured: true, wantPuts: []string{closed}},
		{name: "omitted project is retained when disabling", initial: onA, oldProject: "project-a", oldEnabled: true, configured: true, omitProject: true, wantPuts: []string{offA}},
		{name: "omitted project is retained when enabling", initial: offA, oldProject: "project-a", configured: true, enable: true, omitProject: true, wantPuts: []string{onA}},
		{name: "type error during convergence", initial: offA, oldProject: "project-a", configured: true, wantPuts: []string{closed}, finalResponse: `{"enable":false,"useDefaultProject":"false"}`, wantErr: "useDefaultProject"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gatewayPath := "/v1/gateways/" + unitApigGatewayId
			featuresPath := gatewayPath + "/gateway-features"
			var mu sync.Mutex
			value, pending := tc.initial, ""
			putCount, readsAfterPut, readsBeforePut := 0, 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && r.URL.Path == gatewayPath:
					if putCount > 0 && pending != "" {
						t.Error("gateway refresh started before the last feature write converged")
					}
					_, _ = w.Write([]byte(unitApigGatewayBody))
				case r.Method == http.MethodGet && r.URL.Path == featuresPath:
					if putCount == 0 {
						readsBeforePut++
					} else {
						readsAfterPut++
						if putCount == 1 && tc.disableIntermediate != "" && readsAfterPut == 1 {
							value = tc.disableIntermediate
						} else if readsAfterPut > 1 && pending != "" {
							// Leave the first read stale, so a single read cannot count as convergence.
							value, pending = pending, ""
						}
					}
					if value == "" {
						_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
						return
					}
					_, _ = fmt.Fprintf(w, `{"code":"Ok","data":{"items":[{"definition":{"name":%q},"value":%q}]}}`, unitApigGatewayLogFeature, value)
				case r.Method == http.MethodPut && r.URL.Path == featuresPath+"/"+unitApigGatewayLogFeature:
					putCount++
					if readsBeforePut == 0 || pending != "" || (putCount == 2 && value != closed) {
						t.Errorf("feature PUT %d sent before reading current or closed state (current=%s, pending=%s)", putCount, value, pending)
					}
					var body struct {
						Value string `json:"value"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode feature PUT %d: %s", putCount, err)
						http.Error(w, "invalid body", http.StatusBadRequest)
						return
					}
					var got, want map[string]json.RawMessage
					if putCount > len(tc.wantPuts) || json.Unmarshal([]byte(body.Value), &got) != nil ||
						json.Unmarshal([]byte(tc.wantPuts[putCount-1]), &want) != nil || !reflect.DeepEqual(got, want) {
						t.Errorf("unexpected feature PUT %d: %s (want sequence %v)", putCount, body.Value, tc.wantPuts)
						http.Error(w, "unexpected feature write", http.StatusBadRequest)
						return
					}
					pending, readsAfterPut = body.Value, 0
					if putCount == len(tc.wantPuts) && tc.finalResponse != "" {
						pending = tc.finalResponse
					}
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					http.Error(w, "unexpected request", http.StatusNotFound)
				}
			}))
			t.Cleanup(server.Close)
			client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))

			logAttrs := func(configured, enable bool, project string) map[string]string {
				attrs := map[string]string{"log_config.#": "0"}
				if configured {
					attrs["log_config.#"] = "1"
					attrs["log_config.0.sls.#"] = "1"
					attrs["log_config.0.sls.0.enable"] = fmt.Sprint(enable)
					attrs["log_config.0.sls.0.project_name"] = project
				}
				return attrs
			}
			state := &tfstate.InstanceState{ID: unitApigGatewayId, Attributes: logAttrs(tc.oldEnabled || tc.oldProject != "", tc.oldEnabled, tc.oldProject)}
			diff := &tfstate.InstanceDiff{Attributes: map[string]*tfstate.ResourceAttrDiff{}}
			for key, value := range logAttrs(tc.configured, tc.enable, tc.project) {
				diff.Attributes[key] = &tfstate.ResourceAttrDiff{Old: state.Attributes[key], New: value}
			}
			if tc.configured {
				rawProject := cty.StringVal(tc.project)
				if tc.omitProject {
					// Even if the legacy diff exposes an empty string, raw config distinguishes omission.
					rawProject = cty.NullVal(cty.String)
				}
				diff.RawConfig = cty.ObjectVal(map[string]cty.Value{
					"log_config": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
						"sls": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{
							"enable": cty.BoolVal(tc.enable), "project_name": rawProject,
						})}),
					})}),
				})
			}

			nextState, diagnostics := apig.ResourceGateway().Apply(context.Background(), state, diff, client)
			mu.Lock()
			defer mu.Unlock()
			if putCount != len(tc.wantPuts) {
				t.Errorf("feature PUT count = %d, want %d", putCount, len(tc.wantPuts))
			}
			if tc.wantErr != "" {
				if !diagnostics.HasError() || !strings.Contains(fmt.Sprint(diagnostics), tc.wantErr) {
					t.Fatalf("Resource.Apply() diagnostics = %v, want convergence error for %s", diagnostics, tc.wantErr)
				}
				return
			}
			if diagnostics.HasError() || nextState == nil {
				t.Fatalf("Resource.Apply() state = %v, diagnostics = %v", nextState, diagnostics)
			}
			if got := nextState.Attributes["log_config.0.sls.0.project_name"]; tc.omitProject && got != tc.oldProject {
				t.Errorf("state project after omission = %q, want %q", got, tc.oldProject)
			}
		})
	}
}

// The gateway Read back-fills the vswitch block from the API response even when
// the configuration never sends one (zone_config.select_option = "Manual").
// Without Computed, that back-fill makes every subsequent plan remove the block,
// and because the block is ForceNew the gateway is replaced again and again.
func TestUnitApigGatewayVSwitchBlockComputed(t *testing.T) {
	vswitch, ok := apig.ResourceGateway().Schema["vswitch"]
	if !ok {
		t.Fatal("alicloud_apig_gateway schema is missing the vswitch block")
	}
	if !vswitch.Optional {
		t.Error("vswitch block must stay Optional")
	}
	if !vswitch.Computed {
		t.Error("vswitch block must be Computed: Read back-fills it from the API, so a Manual-mode gateway would otherwise be force-replaced on every plan")
	}
	if !vswitch.ForceNew {
		t.Error("vswitch block must stay ForceNew: the gateway API has no topology update, so a real vswitch change has to replace the gateway")
	}

	zones, ok := apig.ResourceGateway().Schema["zones"]
	if !ok {
		t.Fatal("alicloud_apig_gateway schema is missing the zones block")
	}
	if !zones.Optional || !zones.Computed || !zones.ForceNew {
		t.Errorf("zones block = Optional:%t Computed:%t ForceNew:%t, want the sibling Optional+Computed+ForceNew shape", zones.Optional, zones.Computed, zones.ForceNew)
	}
}
