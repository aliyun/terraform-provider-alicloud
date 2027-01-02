package apig_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfstate "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	tfjsonpath "github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config",
					// renew_period/renewal_period_unit/renewal_status are backfilled from BSS
					// QueryAvailableInstances; the Subscription instance is not yet visible
					// there at apply time, so only the imported state carries them.
					"renew_period", "renewal_period_unit", "renewal_status"},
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

// Test Apig Gateway. Manual zone selection without the resource-level vswitch block must keep the API read-back vswitch in state and not plan replacement.
func TestAccAliCloudApigGateway_manualZonesNoReplace(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudApigGatewayManualZonesMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapiggwmanual%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudApigGatewayManualZonesDependence)
	workingDir := t.TempDir()
	gatewayId := ""
	gatewayStateDetached := false
	importFailureCleanupExpected := false
	importFailureCleanupVerified := false
	deleteDetachedGateway := func() error {
		if !gatewayStateDetached || gatewayId == "" {
			return nil
		}
		gatewayResource := apig.ResourceGateway()
		gatewayData := gatewayResource.Data(nil)
		gatewayData.SetId(gatewayId)
		if err := gatewayData.Set("payment_type", "PayAsYouGo"); err != nil {
			return fmt.Errorf("set payment_type for APIG Gateway %s cleanup: %w", gatewayId, err)
		}
		if err := gatewayResource.Delete(gatewayData, acctest.Provider.Meta()); err != nil {
			return fmt.Errorf("delete APIG Gateway %s before dependency destroy: %w", gatewayId, err)
		}
		gatewayStateDetached = false
		return nil
	}
	t.Cleanup(func() {
		if err := deleteDetachedGateway(); err != nil {
			t.Errorf("%s", err)
		}
	})
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		WorkingDir:        workingDir,
		ErrorCheck: func(err error) error {
			if err == nil {
				return nil
			}
			cleanupErr := deleteDetachedGateway()
			if !importFailureCleanupExpected {
				if cleanupErr != nil {
					return fmt.Errorf("%w; delete detached APIG Gateway %s failed: %s", err, gatewayId, cleanupErr)
				}
				return err
			}
			importFailureCleanupExpected = false
			if cleanupErr != nil {
				return fmt.Errorf("delete detached APIG Gateway %s after import failure: %s; original error: %s", gatewayId, cleanupErr, err)
			}
			if _, describeErr := apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient)).DescribeApigGateway(gatewayId); describeErr == nil {
				return fmt.Errorf("detached APIG Gateway %s still exists after cleanup; original error: %s", gatewayId, err)
			} else if !errs.NotFoundError(describeErr) {
				return fmt.Errorf("describe detached APIG Gateway %s after cleanup: %s; original error: %s", gatewayId, describeErr, err)
			}
			if !strings.Contains(err.Error(), "Cannot import non-existent remote object") {
				return fmt.Errorf("unexpected error for import failure probe of APIG Gateway %s: %s", gatewayId, err)
			}
			importFailureCleanupVerified = true
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name": name,
					"spec":         "apigw.small.x1",
					"payment_type": "PayAsYouGo",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${alicloud_vpc.default.id}",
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
					"zones": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.j.id}",
							"zone_id":    "cn-hangzhou-j",
						},
						{
							"vswitch_id": "${alicloud_vswitch.k.id}",
							"zone_id":    "cn-hangzhou-k",
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":                name,
						"spec":                        "apigw.small.x1",
						"payment_type":                "PayAsYouGo",
						"zone_config.0.select_option": "Manual",
						"zones.#":                     "2",
						"vswitch.#":                   "1",
						"vswitch.0.vswitch_id":        acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch.#":            "1",
						"vswitch.0.vswitch_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				ResourceName: resourceId,
				ImportState:  true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					gatewayState, ok := state.RootModule().Resources[resourceId]
					if !ok || gatewayState.Primary == nil || gatewayState.Primary.ID == "" {
						return "", fmt.Errorf("APIG Gateway %s is missing from the pre-import state", resourceId)
					}
					gatewayId = gatewayState.Primary.ID
					if err := testAccRemoveApigGatewayFromState(workingDir); err != nil {
						return "", err
					}
					gatewayStateDetached = true
					return gatewayId, nil
				},
				ImportStateCheck: func([]*terraform.InstanceState) error {
					gatewayStateDetached = false
					return nil
				},
				ImportStateVerify:       true,
				ImportStatePersist:      true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config:             testAccConfig(map[string]interface{}{}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zones": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.k.id}",
							"zone_id":    "cn-hangzhou-k",
						},
						{
							"vswitch_id": "${alicloud_vswitch.j.id}",
							"zone_id":    "cn-hangzhou-j",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zones": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.j.id}",
							"zone_id":    "cn-hangzhou-j",
						},
						{
							"vswitch_id": "${alicloud_vswitch.k.id}",
							"zone_id":    "cn-hangzhou-k",
						},
					},
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.extra.id}",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
			},
			{
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(state *terraform.State) (string, error) {
					gatewayState, ok := state.RootModule().Resources[resourceId]
					if !ok || gatewayState.Primary == nil || gatewayState.Primary.ID == "" {
						return "", fmt.Errorf("APIG Gateway %s is missing from the pre-import state", resourceId)
					}
					gatewayId = gatewayState.Primary.ID
					if err := testAccRemoveApigGatewayFromState(workingDir); err != nil {
						return "", err
					}
					gatewayStateDetached = true
					importFailureCleanupExpected = true
					return gatewayId + "-cleanup-probe-missing", nil
				},
			},
		},
	})
	if !importFailureCleanupVerified {
		t.Fatal("detached APIG Gateway cleanup was not exercised by the import failure probe")
	}
}

var AliCloudApigGatewayManualZonesMap = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudApigGatewayManualZonesDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
    vpc_name   = var.name
    cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "j" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.1.0/24"
    zone_id      = "cn-hangzhou-j"
    vswitch_name = "${var.name}-j"
}

resource "alicloud_vswitch" "k" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.2.0/24"
    zone_id      = "cn-hangzhou-k"
    vswitch_name = "${var.name}-k"
}

resource "alicloud_vswitch" "extra" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.3.0/24"
    zone_id      = "cn-hangzhou-j"
    vswitch_name = "${var.name}-extra"
}
`, name)
}

func testAccRemoveApigGatewayFromState(workingDir string) error {
	statePaths, err := filepath.Glob(filepath.Join(workingDir, "work*", "terraform.tfstate"))
	if err != nil {
		return fmt.Errorf("locate APIG Gateway test state: %w", err)
	}
	if len(statePaths) != 1 {
		return fmt.Errorf("expected one APIG Gateway test state, got %d", len(statePaths))
	}
	statePath := statePaths[0]
	stateBytes, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("read APIG Gateway test state: %w", err)
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return fmt.Errorf("decode APIG Gateway test state: %w", err)
	}
	var resources []json.RawMessage
	if err := json.Unmarshal(state["resources"], &resources); err != nil {
		return fmt.Errorf("decode APIG Gateway test state resources: %w", err)
	}
	remaining := make([]json.RawMessage, 0, len(resources))
	removed := 0
	for _, rawResource := range resources {
		var resource struct {
			Mode string `json:"mode"`
			Type string `json:"type"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rawResource, &resource); err != nil {
			return fmt.Errorf("decode APIG Gateway test state resource: %w", err)
		}
		if resource.Mode == "managed" && resource.Type == "alicloud_apig_gateway" && resource.Name == "default" {
			removed++
			continue
		}
		remaining = append(remaining, rawResource)
	}
	if removed != 1 {
		return fmt.Errorf("expected one alicloud_apig_gateway.default state entry, got %d", removed)
	}
	state["resources"], err = json.Marshal(remaining)
	if err != nil {
		return fmt.Errorf("encode APIG Gateway test state resources: %w", err)
	}
	updatedState, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode APIG Gateway test state: %w", err)
	}
	return os.WriteFile(statePath, updatedState, 0600)
}

// Test Apig Gateway. Auto zone selection with an explicit vswitch must keep read-back values and allow unrelated in-place updates.
func TestAccAliCloudApigGateway_autoVswitchNoReplace(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudApigGatewayAutoVswitchMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapiggwauto%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudApigGatewayAutoVswitchDependence)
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
					"payment_type": "PayAsYouGo",
					"vpc": []map[string]interface{}{
						{
							"vpc_id": "${alicloud_vpc.default.id}",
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
							"vswitch_id": "${alicloud_vswitch.k.id}",
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":                name,
						"spec":                        "apigw.small.x1",
						"payment_type":                "PayAsYouGo",
						"zone_config.0.select_option": "Auto",
						"vswitch.#":                   "1",
						"vswitch.0.name":              acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vswitch.0.vswitch_id", "alicloud_vswitch.k", "id"),
					resource.TestCheckResourceAttrPair(resourceId, "vpc.0.vpc_id", "alicloud_vpc.default", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config:   testAccConfig(map[string]interface{}{}),
				PlanOnly: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch": acctest.REMOVEKEY,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vswitch.#": "1",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vswitch.0.vswitch_id", "alicloud_vswitch.k", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name": name + "_update",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name": name + "_update",
						"vswitch.#":    "1",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vswitch.0.vswitch_id", "alicloud_vswitch.k", "id"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${alicloud_vswitch.j.id}",
						},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name": name + "_update",
						"vswitch.#":    "1",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "vswitch.0.vswitch_id", "alicloud_vswitch.j", "id"),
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

var AliCloudApigGatewayAutoVswitchMap = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudApigGatewayAutoVswitchDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
    vpc_name   = var.name
    cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "j" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.1.0/24"
    zone_id      = "cn-hangzhou-j"
    vswitch_name = "${var.name}-j"
}

resource "alicloud_vswitch" "k" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.2.0/24"
    zone_id      = "cn-hangzhou-k"
    vswitch_name = "${var.name}-k"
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

// collection-order: bypass zones -- ForceNew TypeList (zones.ForceNew=true at resource_alicloud_apig_gateway.go:326); any member reorder forces replacement, so memberOrder convergence is impossible by schema contract. ACC TestAccAliCloudApigGateway_memberOrder step2 confirmed -/+ destroy and create replacement (zones reorder reassigns the server-coupled primary vswitch whose vswitch_id is also ForceNew, forcing full replacement). Per-property adjudication, not a uniform historical bypass.
// collection-order: bypass zones -- stock schema is not modified by this change; cn-hangzhou exposes only two APIG zones (ListZones, 2026-10-20) and the gateway-level vSwitch always follows the first zone, so a reorder apply cannot keep every non-target attribute unchanged
// Test Apig Gateway. zones TypeList reorder convergence coverage.
func TestAccAliCloudApigGateway_zoneOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigGatewayMap10903)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigGatewayBasicDependence10903)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName: resourceId,
		// tags is Optional-only and only populated by Read, while Create ends with an Update call,
		// so the post-apply state legitimately lacks tags.% and the ID-only refresh would add it.
		IDRefreshIgnore:          []string{"tags"},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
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
						"zones.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"zones": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.k.ids.0}",
							"zone_id":    "${data.alicloud_vswitches.k.zone_id}",
						},
						{
							"vswitch_id": "${data.alicloud_vswitches.j.ids.0}",
							"zone_id":    "${data.alicloud_vswitches.j.zone_id}",
						},
					},
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vswitch": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.k.ids.0}",
						},
					},
					"zones": []map[string]interface{}{
						{
							"vswitch_id": "${data.alicloud_vswitches.k.ids.0}",
							"zone_id":    "${data.alicloud_vswitches.k.zone_id}",
						},
						{
							"vswitch_id": "${data.alicloud_vswitches.j.ids.0}",
							"zone_id":    "${data.alicloud_vswitches.j.zone_id}",
						},
					},
				}),
				ExpectNonEmptyPlan: false,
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

// Case 自动续费_renewal: covers Subscription auto-renew fields via BssOpenApi SetRenewal/QueryAvailableInstances.
func TestAccAliCloudApigGateway_basicRenewal(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudGatewayMapRenewal)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sapiggateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudGatewayBasicDependenceRenewal)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName: resourceId,
		// tags is Optional-only and only populated by Read, while Create ends with an Update call,
		// so the post-apply state legitimately lacks tags.% and the ID-only refresh would add it.
		IDRefreshIgnore:          []string{"tags"},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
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
					"payment_type":        "Subscription",
					"resource_group_id":   "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"renewal_status":      "AutoRenewal",
					"renew_period":        1,
					"renewal_period_unit": "M",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":        name,
						"spec":                "apigw.small.x1",
						"payment_type":        "Subscription",
						"resource_group_id":   acctest.CHECKSET,
						"renewal_status":      "AutoRenewal",
						"renew_period":        "1",
						"renewal_period_unit": "M",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renew_period": 2,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status":      "AutoRenewal",
						"renew_period":        "2",
						"renewal_period_unit": "M",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renew_period":        1,
					"renewal_period_unit": "Y",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status":      "AutoRenewal",
						"renew_period":        "1",
						"renewal_period_unit": "Y",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				// Switching renewal_status away from AutoRenewal must drop the
				// period attributes from the configuration in the same change:
				// carrying them is rejected by the plan guard, while removing them keeps the next plan empty.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "ManualRenewal",
					"renew_period":        acctest.REMOVEKEY,
					"renewal_period_unit": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "ManualRenewal",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "AutoRenewal",
					"renew_period":        1,
					"renewal_period_unit": "Y",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status":      "AutoRenewal",
						"renew_period":        "1",
						"renewal_period_unit": "Y",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
			},
			{
				// Removing the renewal configuration must not be read as "stop renewing".
				// The attributes are Optional+Computed, so the values last read from BSS stay
				// in state and no SetRenewal request is sent, which leaves the plan empty.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      acctest.REMOVEKEY,
					"renew_period":        acctest.REMOVEKEY,
					"renewal_period_unit": acctest.REMOVEKEY,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status":      "AutoRenewal",
						"renew_period":        "1",
						"renewal_period_unit": "Y",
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

// TestAccAliCloudApigGateway_renewalPeriodWithoutAutoRenewal covers the
// auto-renewal period contract. BssOpenApi can accept a SetRenewal that carries
// a new period while renewal_status stays ManualRenewal or NotRenewal, but
// QueryAvailableInstances keeps reporting the last AutoRenewal period. The
// provider therefore rejects a configuration that still carries the period
// pair while the status is not AutoRenewal — whether the period is first set,
// changed, or merely left in place across a status switch — so that one apply
// always leaves an empty plan for the same configuration, and a write that
// changes nothing is never sent.
//
// The case needs a prepaid gateway and Delete only detaches it, so the runner
// must refund the instance the same day. This case leaves it behind on purpose.
func TestAccAliCloudApigGateway_renewalPeriodWithoutAutoRenewal(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudGatewayMapRenewal)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc%sapiggatewayrenewalperiod%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudGatewayBasicDependenceRenewal)
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:            resourceId,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"log_config", "network_access_config", "zone_config"},
		}
	}
	periodChangeRejected := regexp.MustCompile(`can only be set or changed when renewal_status is AutoRenewal`)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName: resourceId,
		// tags is Optional-only and only populated by Read, while Create ends with an Update call,
		// so the post-apply state legitimately lacks tags.% and the ID-only refresh would add it.
		IDRefreshIgnore:          []string{"tags"},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             nil,
		Steps: []resource.TestStep{
			{
				// A create with a period pair and a status other than AutoRenewal is
				// rejected at plan time, before any gateway is created.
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
					"payment_type":        "Subscription",
					"resource_group_id":   "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"renewal_status":      "ManualRenewal",
					"renew_period":        1,
					"renewal_period_unit": "M",
				}),
				ExpectError: periodChangeRejected,
			},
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
					"payment_type":        "Subscription",
					"resource_group_id":   "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"renewal_status":      "AutoRenewal",
					"renew_period":        1,
					"renewal_period_unit": "M",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":        name,
						"spec":                "apigw.small.x1",
						"payment_type":        "Subscription",
						"renewal_status":      "AutoRenewal",
						"renew_period":        "1",
						"renewal_period_unit": "M",
					}),
				),
			},
			importStep(),
			{
				// Switching away from AutoRenewal while the period pair is still
				// configured is rejected at plan time: whether BssOpenApi retains
				// or clears the stored duration on the switch, a carried period
				// would otherwise leave the next plan of an unchanged
				// configuration non-empty or fail it outright.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "ManualRenewal",
					"renew_period":        1,
					"renewal_period_unit": "M",
				}),
				ExpectError: periodChangeRejected,
			},
			{
				// The switch is accepted when the period pair leaves the
				// configuration in the same change. The state period is not
				// asserted because BssOpenApi may clear or keep the duration,
				// and both outcomes must converge.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "ManualRenewal",
					"renew_period":        acctest.REMOVEKEY,
					"renewal_period_unit": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "ManualRenewal",
					}),
				),
			},
			{
				// The contract: one apply after the switch, the next plan of
				// the same configuration must be empty. The period attributes are
				// Optional+Computed and absent from the configuration, so a
				// duration BssOpenApi cleared (0) or retained (1 M) cannot
				// produce a diff either way.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "ManualRenewal",
					"renew_period":        acctest.REMOVEKEY,
					"renewal_period_unit": acctest.REMOVEKEY,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "ManualRenewal",
					}),
				),
			},
			importStep(),
			{
				// A period set again while the status is not AutoRenewal is
				// rejected before any SetRenewal request: BssOpenApi would
				// ignore the period.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "ManualRenewal",
					"renew_period":        2,
					"renewal_period_unit": "M",
				}),
				ExpectError: periodChangeRejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "ManualRenewal",
					"renew_period":        1,
					"renewal_period_unit": "Y",
				}),
				ExpectError: periodChangeRejected,
			},
			{
				// NotRenewal follows the same rule: the period must leave the
				// configuration in the same change.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "NotRenewal",
					"renew_period":        1,
					"renewal_period_unit": "M",
				}),
				ExpectError: periodChangeRejected,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "NotRenewal",
					"renew_period":        acctest.REMOVEKEY,
					"renewal_period_unit": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "NotRenewal",
					}),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      "NotRenewal",
					"renew_period":        2,
					"renewal_period_unit": "M",
				}),
				ExpectError: periodChangeRejected,
			},
			{
				// Removing the renewal configuration must not be read as "stop renewing".
				// The attributes are Optional+Computed, so the last values read from BSS stay
				// in state, no SetRenewal request is sent, and the plan stays empty.
				Config: testAccConfig(map[string]interface{}{
					"renewal_status":      acctest.REMOVEKEY,
					"renew_period":        acctest.REMOVEKEY,
					"renewal_period_unit": acctest.REMOVEKEY,
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"renewal_status": "NotRenewal",
					}),
				),
			},
			importStep(),
		},
	})
}

var AlicloudGatewayMapRenewal = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudGatewayBasicDependenceRenewal(name string) string {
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

// TestAccAliCloudApigGateway_renewalRequiresSubscription pins the user-visible
// behaviour of the renewal attributes on a non-prepaid gateway: the configuration
// must be rejected at plan time, before the gateway is created, instead of being
// applied while nothing in the cloud changes.
func TestAccAliCloudApigGateway_renewalRequiresSubscription(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "alicloud_apig_gateway" "default" {
  gateway_name = "tf-testAcc-apig-gateway-renewal-guard"
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"

  vpc {
    vpc_id = "vpc-bp1apiggatewayrenewalguard"
  }

  vswitch {
    vswitch_id = "vsw-bp1apiggatewayrenewalguard"
  }

  zone_config {
    select_option = "Auto"
  }

  renewal_status      = "AutoRenewal"
  renew_period        = 1
  renewal_period_unit = "M"
}
`,
				ExpectError: regexp.MustCompile(`can only be set when payment_type is Subscription`),
			},
		},
	})
}

// TestAccAliCloudApigGateway_renewalUnknownPaymentTypeRejectedBeforeCreate runs
// the real Terraform CLI plan/apply protocol. payment_type comes from
// terraform_data, whose output is unknown during the initial plan and becomes the
// configured value only when Terraform resolves it for apply. The first step
// proves the unknown plan is accepted; the second step pins the unknown value and
// expects the renewal guard to reject the resolved non-Subscription value before
// any gateway API request. No cloud resource is created by this test.
func TestAccAliCloudApigGateway_renewalUnknownPaymentTypeRejectedBeforeCreate(t *testing.T) {
	gatewayConfig := `
resource "terraform_data" "payment_type" {
  input = "PayAsYouGo"
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = "tf-testAcc-apig-gateway-renewal-unknown"
  spec         = "apigw.small.x1"

  payment_type = terraform_data.payment_type.output

  vpc {
    vpc_id = "vpc-bp1apiggatewayrenewalunknown"
  }

  vswitch {
    vswitch_id = "vsw-bp1apiggatewayrenewalunknown"
  }

  zone_config {
    select_option = "Auto"
  }

  renewal_status      = "AutoRenewal"
  renew_period        = 1
  renewal_period_unit = "M"
}
`
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// The plan must succeed: payment_type is unknown, so neither
				// CustomizeDiff nor the plan-time guards may reject the config.
				Config:             gatewayConfig,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				// Terraform resolves payment_type for apply after the initial plan.
				// The plan check pins the unknown value so the step cannot pass
				// through a known value, and the renewal guard rejects the resolved
				// value before any gateway API request is built. Terraform rejects at
				// the apply-time plan, so the create path is not reached here.
				Config: gatewayConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectUnknownValue("alicloud_apig_gateway.default", tfjsonpath.New("payment_type")),
					},
				},
				ExpectError: regexp.MustCompile(`can only be set when payment_type is Subscription, but payment_type is "PayAsYouGo"`),
			},
		},
	})
}

// Unit tests for the renewal attributes. They stay in this file and package per
// the product-package test organization rule; the helpers that are not reachable
// through the public resource factory, Read/Update lifecycle or the exported
// Service method are exposed to this package through export_test.go.

func TestUnitAliCloudGatewayRenewalInstanceResponse(t *testing.T) {
	if _, _, _, _, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", nil); err == nil {
		t.Fatal("expected an error for an empty BssOpenApi response")
	} else if errs.NotFoundError(err) {
		t.Fatalf("expected an empty response not to be reported as NotFound, got %v", err)
	}

	emptyResponse := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{}}}
	if _, entries, _, found, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", emptyResponse); err != nil {
		t.Fatalf("unexpected error for an empty BssOpenApi InstanceList: %v", err)
	} else if found || len(entries) != 0 {
		t.Fatalf("expected an empty page without a target match, got found=%v entries=%v", found, entries)
	}

	// A Data object without the InstanceList key is a malformed page, not a
	// complete empty walk: the billing view cannot be confirmed, so the page
	// must fail (retryable) instead of ending the walk as an absence.
	missingKeyResponse := map[string]interface{}{"Data": map[string]interface{}{}}
	if _, _, _, _, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", missingKeyResponse); err == nil {
		t.Fatal("expected an error for a Data object missing the InstanceList key")
	} else if errs.NotFoundError(err) {
		t.Fatalf("expected a missing InstanceList key not to be reported as NotFound, got %v", err)
	}

	// The same applies when the key carries a null value, which is
	// indistinguishable from a missing key through a wildcard jsonpath.
	nullKeyResponse := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": nil}}
	if _, _, _, _, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", nullKeyResponse); err == nil {
		t.Fatal("expected an error for a null InstanceList value")
	} else if errs.NotFoundError(err) {
		t.Fatalf("expected a null InstanceList value not to be reported as NotFound, got %v", err)
	}

	entry := map[string]interface{}{"InstanceID": "gw-renewal", "RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "M"}
	response := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{entry}}}
	instance, _, _, found, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found || !reflect.DeepEqual(instance, entry) {
		t.Fatalf("expected %v, got found=%v instance=%v", entry, found, instance)
	}
}

func TestUnitAliCloudGatewayRenewalInstanceSelection(t *testing.T) {
	other := map[string]interface{}{"InstanceID": "gw-other", "RenewStatus": "ManualRenewal", "RenewalDuration": "1", "RenewalDurationUnit": "Y"}
	target := map[string]interface{}{"InstanceID": "gw-renewal", "RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "M"}

	unordered := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{other, target}}}
	instance, _, _, found, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", unordered)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found || !reflect.DeepEqual(instance, target) {
		t.Fatalf("expected the entry of gw-renewal to be selected regardless of order, got found=%v instance=%v", found, instance)
	}

	missing := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{other}}}
	if _, entries, _, found, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", missing); err != nil {
		t.Fatalf("unexpected error for a well-formed page without the gateway: %v", err)
	} else if found || len(entries) != 1 {
		t.Fatalf("expected the page to be searched without a match, got found=%v entries=%v", found, entries)
	}

	unexpected := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{"gw-renewal"}}}
	if _, _, _, _, err := apig.GatewayRenewalInstancePageForTest("gw-renewal", unexpected); err == nil {
		t.Fatal("expected an error for an unexpected instance entry")
	}
}

func TestUnitAliCloudGatewayReadRenewalStateProtection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
	}))
	t.Cleanup(server.Close)
	service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
	readRenewalState := func(d *schema.ResourceData, response map[string]interface{}, responseErr error) error {
		instance, queryErr := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, "gw-renewal", 50*time.Millisecond, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			return response, responseErr
		})
		return apig.SetGatewayRenewalStateForTest(d, instance, queryErr)
	}
	newResourceData := func(t *testing.T) *schema.ResourceData {
		return schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"payment_type":        "Subscription",
			"renewal_status":      "AutoRenewal",
			"renew_period":        2,
			"renewal_period_unit": "M",
		})
	}
	assertStateKept := func(t *testing.T, d *schema.ResourceData) {
		t.Helper()
		if got := d.Get("renewal_status").(string); got != "AutoRenewal" {
			t.Fatalf("renewal_status must survive a failed BssOpenApi query, got %q", got)
		}
		if got := d.Get("renew_period").(int); got != 2 {
			t.Fatalf("renew_period must survive a failed BssOpenApi query, got %d", got)
		}
		if got := d.Get("renewal_period_unit").(string); got != "M" {
			t.Fatalf("renewal_period_unit must survive a failed BssOpenApi query, got %q", got)
		}
	}

	requestErr := errors.New("SignatureDoesNotMatch")
	cases := []struct {
		name     string
		response map[string]interface{}
		err      error
	}{
		{name: "request-error", response: nil, err: requestErr},
		{name: "empty-response", response: nil, err: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := newResourceData(t)
			err := readRenewalState(d, c.response, c.err)
			if err == nil {
				t.Fatal("expected the failed BssOpenApi query to be reported")
			}
			if errs.NotFoundError(err) {
				t.Fatalf("expected the failure not to be reported as NotFound, got %v", err)
			}
			if c.err != nil && !strings.Contains(err.Error(), c.err.Error()) {
				t.Fatalf("expected the original error to be preserved, got %v", err)
			}
			assertStateKept(t, d)
		})
	}

	// A budget spent while the billing record of the gateway is not visible is an
	// attribute-level absence (ErrGatewayRenewalInstanceAbsent): the read keeps the
	// renewal values already in state instead of failing wholesale.
	t.Run("absent-instance-list-keeps-known-values", func(t *testing.T) {
		d := newResourceData(t)
		response := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{}}}
		if err := readRenewalState(d, response, nil); err != nil {
			t.Fatalf("expected the absent billing record to be an attribute-level absence, got %v", err)
		}
		assertStateKept(t, d)
	})

	t.Run("successful-query-refreshes-state", func(t *testing.T) {
		d := newResourceData(t)
		response := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{
			map[string]interface{}{"InstanceID": "gw-renewal", "RenewStatus": "ManualRenewal", "RenewalDuration": 1, "RenewalDurationUnit": "Y"},
		}}}
		if err := readRenewalState(d, response, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := d.Get("renewal_status").(string); got != "ManualRenewal" {
			t.Fatalf("expected renewal_status to be refreshed, got %q", got)
		}
		if got := d.Get("renew_period").(int); got != 1 {
			t.Fatalf("expected renew_period to be refreshed, got %d", got)
		}
		if got := d.Get("renewal_period_unit").(string); got != "Y" {
			t.Fatalf("expected renewal_period_unit to be refreshed, got %q", got)
		}
	})

	// QueryAvailableInstances documents RenewalDuration as the auto-renewal cycle
	// and still reports it for a ManualRenewal instance that keeps one, so a
	// missing duration means BSS no longer has a renewal period: the state is
	// cleared (0/"") instead of silently retaining a period the configuration must
	// not keep while auto renewal is off (the period guard rejects it).
	t.Run("non-auto-renewal-without-duration-clears-known-period", func(t *testing.T) {
		for _, duration := range []interface{}{nil, 0, "", "0"} {
			d := newResourceData(t)
			response := map[string]interface{}{"Data": map[string]interface{}{"InstanceList": []interface{}{
				map[string]interface{}{"InstanceID": "gw-renewal", "RenewStatus": "NotRenewal", "RenewalDuration": duration, "RenewalDurationUnit": "M"},
			}}}
			if err := readRenewalState(d, response, nil); err != nil {
				t.Fatalf("unexpected error for duration %v: %v", duration, err)
			}
			if got := d.Get("renewal_status").(string); got != "NotRenewal" {
				t.Fatalf("expected renewal_status to be refreshed, got %q", got)
			}
			if got := d.Get("renew_period").(int); got != 0 {
				t.Fatalf("expected renew_period to be cleared when the duration is %v, got %d", duration, got)
			}
			if got := d.Get("renewal_period_unit").(string); got != "" {
				t.Fatalf("expected renewal_period_unit to be cleared when the duration is %v, got %q", duration, got)
			}
		}
	})
}

func TestUnitAliCloudGatewayRenewalConverged(t *testing.T) {
	autoRenewal := map[string]interface{}{"RenewalStatus": "AutoRenewal", "RenewalPeriod": "2", "RenewalPeriodUnit": "M"}

	renewalRaw := map[string]interface{}{"RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "M"}
	if !apig.GatewayRenewalConvergedForTest(renewalRaw, autoRenewal) {
		t.Fatal("expected matching AutoRenewal settings to be converged")
	}

	staleRaw := map[string]interface{}{"RenewStatus": "AutoRenewal", "RenewalDuration": "1", "RenewalDurationUnit": "M"}
	if apig.GatewayRenewalConvergedForTest(staleRaw, autoRenewal) {
		t.Fatal("expected a stale renewal duration not to be converged")
	}

	staleUnitRaw := map[string]interface{}{"RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "Y"}
	if apig.GatewayRenewalConvergedForTest(staleUnitRaw, autoRenewal) {
		t.Fatal("expected a stale renewal duration unit not to be converged")
	}

	if apig.GatewayRenewalConvergedForTest(staleRaw, map[string]interface{}{"RenewalStatus": "ManualRenewal"}) {
		t.Fatal("expected a stale renewal status not to be converged")
	}

	manualRenewal := map[string]interface{}{"RenewalStatus": "ManualRenewal", "RenewalPeriod": "2", "RenewalPeriodUnit": "M"}
	manualRaw := map[string]interface{}{"RenewStatus": "ManualRenewal", "RenewalDuration": "1", "RenewalDurationUnit": "Y"}
	if !apig.GatewayRenewalConvergedForTest(manualRaw, manualRenewal) {
		t.Fatal("expected renewal duration and unit not to be compared for ManualRenewal")
	}

	if !apig.GatewayRenewalConvergedForTest(map[string]interface{}{"RenewStatus": "Any"}, map[string]interface{}{}) {
		t.Fatal("expected convergence to be skipped when no renewal status is requested")
	}
}

func TestUnitAliCloudGatewayWaitRenewalConvergence(t *testing.T) {
	autoRenewal := map[string]interface{}{"RenewalStatus": "AutoRenewal", "RenewalPeriod": "2", "RenewalPeriodUnit": "M"}
	values := []map[string]interface{}{
		{"RenewStatus": "AutoRenewal", "RenewalDuration": "1", "RenewalDurationUnit": "M"},
		{"RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "M"},
	}
	calls := 0
	waits := 0
	err := apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", autoRenewal, time.Minute, func() {
		waits++
	}, func() (map[string]interface{}, error) {
		renewalRaw := values[calls]
		calls++
		return renewalRaw, nil
	})
	if err != nil {
		t.Fatalf("expected the stale value to converge on the second query, got %v", err)
	}
	if calls != 2 || waits != 1 {
		t.Fatalf("expected 2 queries and 1 wait, got %d queries and %d waits", calls, waits)
	}

	calls = 0
	waits = 0
	err = apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", autoRenewal, 0, func() {
		waits++
	}, func() (map[string]interface{}, error) {
		renewalRaw := values[0]
		calls++
		return renewalRaw, nil
	})
	if err == nil {
		t.Fatal("expected a timeout error when the renewal settings never converge")
	}
	if !strings.Contains(err.Error(), "converge") || !strings.Contains(err.Error(), "gw-renewal") {
		t.Fatalf("expected a clear convergence timeout error, got %v", err)
	}
	if calls != 1 || waits != 0 {
		t.Fatalf("expected 1 query and no wait before the timeout, got %d queries and %d waits", calls, waits)
	}

	queryErr := errors.New("BssOpenApi is unavailable")
	err = apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", autoRenewal, 100*time.Millisecond, func() {}, func() (map[string]interface{}, error) {
		return nil, queryErr
	})
	if !errors.Is(err, queryErr) {
		t.Fatalf("expected the last query error to be reported on timeout, got %v", err)
	}
	if !strings.Contains(err.Error(), "converge") || !strings.Contains(err.Error(), "gw-renewal") || !strings.Contains(err.Error(), "expected ") || !strings.Contains(err.Error(), "RenewalStatus:AutoRenewal") {
		t.Fatalf("expected the timeout error to carry the gateway and expected renewal settings, got %v", err)
	}
}

func TestUnitAliCloudGatewayWaitRenewalConvergenceExpiredBudgetCancelsQuery(t *testing.T) {
	calls := 0
	err := apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", map[string]interface{}{"RenewalStatus": "AutoRenewal"}, 0, func() {}, func() (map[string]interface{}, error) {
		calls++
		return nil, context.DeadlineExceeded
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context deadline exceeded, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected one immediately cancelled query, got %d", calls)
	}
}

// TestUnitAliCloudGatewayWaitRenewalConvergenceFinalError checks the wait itself:
// a lookup error the retry policy already gave up on is returned immediately
// instead of being replayed until the Update budget expires, and the original
// error is preserved instead of becoming a timeout.
func TestUnitAliCloudGatewayWaitRenewalConvergenceFinalError(t *testing.T) {
	autoRenewal := map[string]interface{}{"RenewalStatus": "AutoRenewal", "RenewalPeriod": "2", "RenewalPeriodUnit": "M"}
	finalErr := errs.WrapErrorf(newGatewayForbiddenError(), errs.DefaultErrorMsg, "gw-renewal", "QueryAvailableInstances", errs.AlibabaCloudSdkGoERROR)

	calls := 0
	waits := 0
	start := time.Now()
	err := apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", autoRenewal, time.Minute, func() {
		waits++
	}, func() (map[string]interface{}, error) {
		calls++
		return nil, finalErr
	})

	if err == nil {
		t.Fatal("expected the final query error to be returned instead of a converged renewal")
	}
	if !strings.Contains(err.Error(), "Forbidden.RAM") {
		t.Fatalf("expected the original BssOpenApi error to be preserved, got %v", err)
	}
	if strings.Contains(err.Error(), "timeout waiting") {
		t.Fatalf("expected a final query error not to be reported as a convergence timeout, got %v", err)
	}
	if calls != 1 || waits != 0 {
		t.Fatalf("expected a single query and no wait for a final error, got %d queries and %d waits", calls, waits)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("expected the final error to return without waiting for the Update budget, took %s", elapsed)
	}
}

// TestUnitAliCloudGatewayWaitRenewalConvergenceTransientError keeps the other
// side of the rule: a lookup that does not see the instance yet is still retried
// before the wait converges.
func TestUnitAliCloudGatewayWaitRenewalConvergenceTransientError(t *testing.T) {
	autoRenewal := map[string]interface{}{"RenewalStatus": "AutoRenewal", "RenewalPeriod": "2", "RenewalPeriodUnit": "M"}

	calls := 0
	waits := 0
	err := apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", autoRenewal, time.Minute, func() {
		waits++
	}, func() (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("apig gateway gw-renewal is not visible in the BssOpenApi QueryAvailableInstances response yet")
		}
		return map[string]interface{}{"RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "M"}, nil
	})
	if err != nil {
		t.Fatalf("expected the transient lookup error to be retried until convergence, got %v", err)
	}
	if calls != 2 || waits != 1 {
		t.Fatalf("expected 2 queries and 1 wait, got %d queries and %d waits", calls, waits)
	}
}

// TestUnitAliCloudGatewayWaitRenewalConvergenceClassification pins which lookup
// errors end the wait and which keep it going, so neither side can regress silently.
func TestUnitAliCloudGatewayWaitRenewalConvergenceClassification(t *testing.T) {
	autoRenewal := map[string]interface{}{"RenewalStatus": "AutoRenewal", "RenewalPeriod": "2", "RenewalPeriodUnit": "M"}
	wrap := func(cause error) error {
		return errs.WrapErrorf(cause, errs.DefaultErrorMsg, "gw-renewal", "QueryAvailableInstances", errs.AlibabaCloudSdkGoERROR)
	}
	cases := []struct {
		name      string
		err       error
		wantFinal bool
	}{
		{"not applicable after the endpoint switch", wrap(newGatewayNotApplicableError()), true},
		{"permission denied", wrap(newGatewayForbiddenError()), true},
		{"HTTP 200 invalid parameter business error", wrap(newGatewayInvalidParameterBusinessError()), true},
		{"HTTP 400 BSS SystemBusy business error", wrap(newGatewaySystemBusyError()), false},
		{"service unavailable", wrap(newGatewayServiceUnavailableError()), false},
		{"HTTP 404 billed instance reported absent", wrap(newGatewayInstanceMissingError()), false},
		{"HTTP 200 invalid parameter without unreleased resources", wrap(newGatewayInstanceMissingInvalidParameterError()), false},
		{"instance not visible yet", errors.New("apig gateway gw-renewal is not visible in the BssOpenApi QueryAvailableInstances response yet"), false},
		{"signed RPC redirect rejected by the transport", wrap(newGatewayRpcRejectedError()), true},
		{"undecodable response body answered with HTTP 404", wrap(newGatewayUnreadableResponseError(404)), true},
		{"undecodable response body answered with HTTP 500", wrap(newGatewayUnreadableResponseError(500)), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			waits := 0
			// A short budget keeps the retry cases bounded while still proving
			// that they wait instead of returning on the first error.
			err := apig.WaitForGatewayRenewalConvergenceForTest("gw-renewal", autoRenewal, 100*time.Millisecond, func() {
				waits++
				time.Sleep(10 * time.Millisecond)
			}, func() (map[string]interface{}, error) {
				calls++
				return nil, c.err
			})
			if err == nil {
				t.Fatal("expected the failing lookup to be reported")
			}
			if c.wantFinal {
				if calls != 1 || waits != 0 {
					t.Fatalf("expected a final error to stop after one query and no wait, got %d queries and %d waits", calls, waits)
				}
				if strings.Contains(err.Error(), "timeout waiting") {
					t.Fatalf("expected a final error not to be reported as a convergence timeout, got %v", err)
				}
				return
			}
			if calls < 2 || waits < 1 {
				t.Fatalf("expected a transient error to be retried before the budget expired, got %d queries and %d waits", calls, waits)
			}
			if !strings.Contains(err.Error(), "timeout waiting") {
				t.Fatalf("expected the transient error to end as a convergence timeout, got %v", err)
			}
		})
	}
}

// TestUnitAliCloudGatewayRenewalAttributesInConfigGuards checks that an
// unexpected cty shape returns no configured attributes instead of panicking
// inside GetAttr.
func TestUnitAliCloudGatewayRenewalAttributesInConfigGuards(t *testing.T) {
	cases := []struct {
		name   string
		config cty.Value
	}{
		{"string value", cty.StringVal("renewal_status")},
		{"list value", cty.ListVal([]cty.Value{cty.StringVal("AutoRenewal")})},
		{"object without the renewal attributes", cty.ObjectVal(map[string]cty.Value{"gateway_name": cty.StringVal("gw")})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := apig.GatewayRenewalAttributesInConfigForTest(c.config); len(got) != 0 {
				t.Fatalf("expected no configured renewal attributes for %s, got %v", c.name, got)
			}
		})
	}

	full := cty.ObjectVal(map[string]cty.Value{
		"renewal_status":      cty.StringVal("AutoRenewal"),
		"renew_period":        cty.NumberIntVal(2),
		"renewal_period_unit": cty.StringVal("M"),
	})
	if got := apig.GatewayRenewalAttributesInConfigForTest(full); len(got) != 3 {
		t.Fatalf("expected the three configured renewal attributes to be reported, got %v", got)
	}
}

func TestUnitAliCloudGatewaySetRenewalSkipsDescribeWithoutChanges(t *testing.T) {
	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{})
	d.SetId("gw-unit-no-renewal-change")
	if d.HasChange("renewal_status") || d.HasChange("renew_period") || d.HasChange("renewal_period_unit") {
		t.Fatal("expected empty state and empty configuration to produce no renewal diff")
	}

	var client *tfclient.AliyunClient
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(time.Minute), time.Time{},
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			t.Fatal("SetRenewal must not be called without a renewal change")
			return nil, nil
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			t.Fatal("the convergence query must not be called without a renewal change")
			return nil, nil
		})
	if err != nil {
		t.Fatalf("expected a no-change renewal update to return without API calls, got %v", err)
	}
}

// TestUnitAliCloudGatewaySetRenewalStopsOnFinalQueryError drives the whole write
// flow: after a successful SetRenewal a final lookup error must end the update
// immediately, without another query and without waiting for the Update deadline.
func TestUnitAliCloudGatewaySetRenewalStopsOnFinalQueryError(t *testing.T) {
	const gatewayID = "gw-unit-final-query-error"
	var mutex sync.Mutex
	setRenewalCalls := 0
	queryCalls := 0
	queryEndpoints := make([]string, 0, 2)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        2,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	start := time.Now()
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(time.Minute), time.Time{},
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			mutex.Lock()
			setRenewalCalls++
			mutex.Unlock()
			return map[string]interface{}{"Success": true, "Code": "Success"}, nil
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			return apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, id, 5*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
				mutex.Lock()
				queryCalls++
				queryEndpoints = append(queryEndpoints, endpoint)
				mutex.Unlock()
				return nil, newGatewayForbiddenError()
			})
		})
	elapsed := time.Since(start)

	mutex.Lock()
	defer mutex.Unlock()
	if err == nil {
		t.Fatal("expected the final lookup error to fail the renewal update")
	}
	if !strings.Contains(err.Error(), "Forbidden.RAM") {
		t.Fatalf("expected the final lookup error to be preserved, got %v", err)
	}
	if strings.Contains(err.Error(), "timeout waiting") {
		t.Fatalf("expected the final lookup error not to be reported as a convergence timeout, got %v", err)
	}
	if setRenewalCalls != 1 {
		t.Fatalf("expected exactly one SetRenewal request before the failed lookup, got %d", setRenewalCalls)
	}
	if queryCalls != 1 {
		t.Fatalf("expected the final lookup error to end the wait after one query, got %d queries (%v)", queryCalls, queryEndpoints)
	}
	if len(queryEndpoints) != 1 || queryEndpoints[0] != "" {
		t.Fatalf("expected a single default-endpoint lookup, got %v", queryEndpoints)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("expected the final lookup error to return without waiting for the Update budget, took %s", elapsed)
	}
}

// TestUnitAliCloudGatewaySetRenewalRetriesInstanceMissing pins the write-path
// retry for a BssOpenApi answer that reports the billed instance as absent: the
// billing record of a gateway that exists already is not necessarily visible to
// BssOpenApi yet, so both the SetRenewal write and the confirming lookup must
// retry that answer within the update budget instead of failing the renewal.
func TestUnitAliCloudGatewaySetRenewalRetriesInstanceMissing(t *testing.T) {
	const gatewayID = "gw-unit-instance-missing"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        1,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	var mutex sync.Mutex
	setRenewalCalls := 0
	queryCalls := 0
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(time.Minute), time.Now().Add(apig.GatewayRenewalCreateTailWindow),
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			mutex.Lock()
			setRenewalCalls++
			call := setRenewalCalls
			mutex.Unlock()
			if call == 1 {
				return nil, newGatewayInstanceMissingError()
			}
			return map[string]interface{}{"Success": true, "Code": "Success"}, nil
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			return apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, id, 10*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
				mutex.Lock()
				queryCalls++
				call := queryCalls
				mutex.Unlock()
				if call == 1 {
					return nil, newGatewayInstanceMissingInvalidParameterError()
				}
				return map[string]interface{}{"Data": map[string]interface{}{"TotalCount": 1, "InstanceList": []interface{}{
					map[string]interface{}{"InstanceID": gatewayID, "RenewStatus": "AutoRenewal", "RenewalDuration": 1, "RenewalDurationUnit": "M"},
				}}}, nil
			})
		})
	if err != nil {
		t.Fatalf("expected the missing-instance answers to be retried until convergence, got %v", err)
	}
	mutex.Lock()
	defer mutex.Unlock()
	if setRenewalCalls != 2 {
		t.Fatalf("expected the SetRenewal write to be retried once, got %d calls", setRenewalCalls)
	}
	if queryCalls != 2 {
		t.Fatalf("expected the confirming lookup to be retried once, got %d calls", queryCalls)
	}
}

// TestUnitAliCloudGatewaySetRenewalRetriesInstanceStatus pins the write-path
// retry for the SetRenewal instance-state refusal: a create
// tail can reach the renewal write while the billed instance is still
// Creating/Releasing, and BssOpenApi answers that state with HTTP 400
// ResourceStatusError. The write policy must replay the call within the update
// budget — the same waiting strategy the missing-billing-record answers already
// use — so the apply does not fail right after the gateway was created.
func TestUnitAliCloudGatewaySetRenewalRetriesInstanceStatus(t *testing.T) {
	const gatewayID = "gw-unit-instance-status"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        1,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	setRenewalCalls := 0
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(time.Minute), time.Now().Add(apig.GatewayRenewalCreateTailWindow),
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			setRenewalCalls++
			if setRenewalCalls == 1 {
				return nil, newGatewayInstanceStatusError()
			}
			return map[string]interface{}{"Success": true, "Code": "Success"}, nil
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			return map[string]interface{}{"InstanceID": gatewayID, "RenewStatus": "AutoRenewal", "RenewalDuration": 1, "RenewalDurationUnit": "M"}, nil
		})
	if err != nil {
		t.Fatalf("expected the instance-state refusal to be retried until the write succeeds, got %v", err)
	}
	if setRenewalCalls != 2 {
		t.Fatalf("expected the SetRenewal write to be retried once, got %d calls", setRenewalCalls)
	}
}

// TestUnitAliCloudGatewaySetRenewalTerminalRefusalFailsFastOnPlainUpdate pins
// the write policy on a plain update: a persistent contract-terminal
// refusal (ResourceStatusError) must fail the write on the first answer with
// the business code preserved, instead of replaying the same request until the
// whole update budget is spent and reporting a bare context deadline.
func TestUnitAliCloudGatewaySetRenewalTerminalRefusalFailsFastOnPlainUpdate(t *testing.T) {
	const gatewayID = "gw-unit-terminal-refusal"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        1,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	setRenewalCalls := 0
	start := time.Now()
	// A zero terminalRetryUntil is what a plain update passes: no create-tail
	// billing-visibility window.
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(time.Minute), time.Time{},
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			setRenewalCalls++
			return nil, newGatewayInstanceStatusError()
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			t.Fatal("the convergence query must not run after a failed write")
			return nil, nil
		})
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected the terminal refusal to fail the write")
	}
	if !strings.Contains(err.Error(), "ResourceStatusError") {
		t.Fatalf("expected the business code ResourceStatusError to be preserved, got %v", err)
	}
	if strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected the business error instead of a deadline report, got %v", err)
	}
	if setRenewalCalls != 1 {
		t.Fatalf("expected the terminal refusal to fail the write after one call, got %d calls", setRenewalCalls)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("expected the terminal refusal to fail fast, took %s", elapsed)
	}
}

// TestUnitAliCloudGatewaySetRenewalBudgetExhaustionSurfacesBusinessError pins
// retry exhaustion: when the create-tail window keeps replaying a
// terminal refusal until the operation deadline cuts the retry loop, the final
// error must surface the last SetRenewal business error instead of the bare
// context deadline that hid it before.
func TestUnitAliCloudGatewaySetRenewalBudgetExhaustionSurfacesBusinessError(t *testing.T) {
	const gatewayID = "gw-unit-budget-exhaustion"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        1,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	setRenewalCalls := 0
	// A create-tail window that outlives a tight operation deadline: the retry
	// loop is cut by the deadline while the refusal is still replayable.
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(500*time.Millisecond), time.Now().Add(apig.GatewayRenewalCreateTailWindow),
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			setRenewalCalls++
			return nil, newGatewayInstanceStatusError()
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			t.Fatal("the convergence query must not run after a failed write")
			return nil, nil
		})

	if err == nil {
		t.Fatal("expected the exhausted budget to fail the write")
	}
	if setRenewalCalls < 1 {
		t.Fatalf("expected at least one SetRenewal attempt, got %d calls", setRenewalCalls)
	}
	if !strings.Contains(err.Error(), "ResourceStatusError") {
		t.Fatalf("expected the last SetRenewal business error to surface instead of the deadline, got %v", err)
	}
	if strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("expected the business error to replace the deadline report, got %v", err)
	}
}

// TestUnitAliCloudGatewayRenewalLookupDegradesViewUnavailable pins the mapping
// of the lookup: a permission-class failure of the billing view is reported as
// ErrGatewayRenewalViewUnavailable so the read path fails with a classified
// view-level failure, while the original transport error stays reachable
// through the provider error wrappers for diagnosis.
func TestUnitAliCloudGatewayRenewalLookupDegradesViewUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)
	service := apig.NewService(client)

	_, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, "gw-unit-view-unavailable", 5*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		return nil, newGatewayForbiddenError()
	})
	if err == nil {
		t.Fatal("expected the permission failure to be reported")
	}
	if !errors.Is(err, apig.ErrGatewayRenewalViewUnavailable) {
		t.Fatalf("expected the view-unavailable sentinel, got %T %v", err, err)
	}
	var complexErr *errs.ComplexError
	if !errors.As(apig.GatewayRenewalErrorCauseForTest(err), &complexErr) {
		t.Fatalf("expected the provider error wrapper to stay reachable, got %T %v", err, err)
	}
	var sdkErr *tea.SDKError
	if !errors.As(apig.GatewayRenewalErrorCauseForTest(complexErr), &sdkErr) {
		t.Fatalf("expected the original SDK error to stay reachable, got %T %v", err, err)
	}
	if tea.StringValue(sdkErr.Code) != "Forbidden.RAM" || tea.IntValue(sdkErr.StatusCode) != 403 {
		t.Fatalf("unexpected underlying error: %v", sdkErr)
	}
}

// TestUnitAliCloudGatewayRenewalLookupDegradesViewRefusals pins the view-level
// refusals the classifier maps to the view-unavailable sentinel: the
// CRM-declared refusal codes NotAuthorized and InvalidOwner arrive as business
// errors without a transport 401/403, and a final
// NotApplicable — the billing view is not applicable to this caller after the
// endpoint failover has run — is the same endpoint/account-level shape. Unrelated business codes stay failed lookups.
func TestUnitAliCloudGatewayRenewalLookupDegradesViewRefusals(t *testing.T) {
	for _, c := range []struct {
		name          string
		sdkCode       string
		statusCode    int
		expectedFinal bool
	}{
		{"NotAuthorized business refusal", "NotAuthorized", 400, true},
		{"InvalidOwner business refusal", "InvalidOwner", 200, true},
		{"NotApplicable endpoint-level refusal", "NotApplicable", 400, true},
		{"NotApplicable business refusal", "NotApplicable", 200, true},
		{"unrelated business code stays a failed lookup", "InvalidParameter", 200, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
			}))
			t.Cleanup(server.Close)
			client := newGatewayRenewalUnitTestClient(t, server)
			service := apig.NewService(client)

			refusal := &tea.SDKError{
				Code:       tea.String(c.sdkCode),
				Message:    tea.String("The caller may not view the billing record."),
				Data:       tea.String(""),
				StatusCode: tea.Int(c.statusCode),
			}
			_, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, "gw-unit-crm-refusal", 5*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
				return nil, refusal
			})
			if err == nil {
				t.Fatal("expected the refusal to be reported")
			}
			if got := errors.Is(err, apig.ErrGatewayRenewalViewUnavailable); got != c.expectedFinal {
				t.Fatalf("expected view-unavailable=%v for code %q (status %d), got %v (err %v)", c.expectedFinal, c.sdkCode, c.statusCode, got, err)
			}
		})
	}
}

// TestUnitAliCloudGatewayUpdateRejectsPeriodWithoutAutoRenewalBeforeWrites pins
// the update-path ordering of the period-status guard: a
// period change while renewal_status is not AutoRenewal must be rejected before
// the gateway_name / resource_group_id / log_config writes are sent, so a
// rejected apply does not leave unrelated remote changes behind.
func TestUnitAliCloudGatewayUpdateRejectsPeriodWithoutAutoRenewalBeforeWrites(t *testing.T) {
	const gatewayID = "gw-unit-period-before-writes"
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "ManualRenewal",
		"renew_period":        3,
		"renewal_period_unit": "M",
		"gateway_name":        "gw-unit-period-before-writes",
	})
	d.SetId(gatewayID)

	err := apig.ResourceGatewayUpdateForTest(d, client)
	if err == nil {
		t.Fatal("expected the period-without-AutoRenewal combination to be rejected")
	}
	if !strings.Contains(err.Error(), "renew_period and renewal_period_unit can only be set or changed when renewal_status is AutoRenewal") {
		t.Fatalf("expected the period-status guard error, got %v", err)
	}
	if calls != 0 {
		t.Fatalf("expected the rejection to happen before any write API call, got %d calls", calls)
	}
}

// TestUnitAliCloudGatewaySetRenewalHonorsUpdateDeadline proves that the renewal
// write and its nested lookup share one cancellation boundary instead of each
// receiving a fresh timeout budget.
func TestUnitAliCloudGatewaySetRenewalHonorsUpdateDeadline(t *testing.T) {
	const gatewayID = "gw-unit-update-deadline"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)
	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renew_period": 1, "renewal_period_unit": "M",
	})
	d.SetId(gatewayID)
	deadline := time.Now().Add(50 * time.Millisecond)
	queryCalls := 0
	start := time.Now()
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, deadline, time.Time{},
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			if actual, ok := ctx.Deadline(); !ok || !actual.Equal(deadline) {
				t.Errorf("expected the Update deadline %v, got %v", deadline, actual)
			}
			return map[string]interface{}{"Success": true, "Code": "Success"}, nil
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			return apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, id, time.Until(deadline), func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
				queryCalls++
				<-ctx.Done()
				return nil, ctx.Err()
			})
		})
	if err == nil || !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
		t.Fatalf("expected context deadline exceeded, got %v", err)
	}
	if queryCalls != 1 {
		t.Fatalf("expected one cancelled nested query, got %d", queryCalls)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("expected the shared deadline to stop the call chain promptly, took %s", elapsed)
	}
}

func TestUnitAliCloudGatewayUpdateRemainingBudgetCoversTagsAndFinalRead(t *testing.T) {
	t.Run("tags do not restart the update retry budget", func(t *testing.T) {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
		}))
		t.Cleanup(server.Close)
		service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"tags": map[string]interface{}{"Created": "TF"},
		})
		d.SetId("gw-unit-tags-deadline")
		err := service.SetResourceTags(d, "gateway", time.Now().Add(-time.Second))
		if err == nil {
			t.Fatal("expected the expired Update budget to stop tags")
		}
		if calls > 1 {
			t.Fatalf("expected at most one immediately stopped tags request, got %d", calls)
		}
	})

	t.Run("tag addition cannot restart after removal consumes the budget", func(t *testing.T) {
		methods := make([]string, 0, 2)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			methods = append(methods, r.Method)
			time.Sleep(80 * time.Millisecond)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
		}))
		t.Cleanup(server.Close)
		service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
		resource := apig.ResourceGateway()
		state := &tfstate.InstanceState{Attributes: map[string]string{
			"tags.%": "1", "tags.Old": "old",
		}}
		diff := &tfstate.InstanceDiff{Attributes: map[string]*tfstate.ResourceAttrDiff{
			"tags.%":   {Old: "1", New: "1"},
			"tags.Old": {Old: "old", New: ""},
			"tags.New": {Old: "", New: "new"},
		}}
		d, err := schema.InternalMap(resource.Schema).Data(state, diff)
		if err != nil {
			t.Fatalf("build two-stage tags data: %v", err)
		}
		d.SetId("gw-unit-tags-two-stage-deadline")
		oldTags, newTags := d.GetChange("tags")
		t.Logf("tag change before SetResourceTags: old=%v new=%v", oldTags, newTags)
		start := time.Now()
		err = service.SetResourceTags(d, "gateway", start.Add(100*time.Millisecond))
		if err == nil {
			t.Fatal("expected the shared deadline to expire during tag addition")
		}
		if len(methods) != 2 || methods[0] != http.MethodDelete || methods[1] != http.MethodPost {
			t.Fatalf("expected delete followed by post, got %v", methods)
		}
		if elapsed := time.Since(start); elapsed < 90*time.Millisecond || elapsed > 500*time.Millisecond {
			t.Fatalf("expected the second stage to stop at the shared deadline, took %s", elapsed)
		}
	})

	t.Run("final describe does not restart the read retry budget", func(t *testing.T) {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"chargeType":"PREPAY"}}`))
		}))
		t.Cleanup(server.Close)
		client := newGatewayRenewalUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"payment_type": "Subscription",
		})
		d.SetId("gw-unit-final-read-deadline")
		err := apig.ResourceGatewayReadWithDeadlineForTest(d, client, time.Now().Add(-time.Second))
		if err == nil {
			t.Fatal("expected the expired Update budget to stop the final Describe")
		}
		if errs.NotFoundError(err) {
			t.Fatalf("expected a timeout instead of NotFound, got %v", err)
		}
		if d.Id() != "gw-unit-final-read-deadline" {
			t.Fatalf("expected the gateway ID to be retained after a timeout, got %q", d.Id())
		}
		if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
			t.Fatalf("expected the deadline cause in the final Describe error, got %v", err)
		}
		if calls > 1 {
			t.Fatalf("expected at most one immediately stopped Describe request, got %d", calls)
		}
	})

	t.Run("final read feature query does not restart a private budget", func(t *testing.T) {
		describeCalls := 0
		featureCalls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(r.URL.Path, "gateway-features") {
				featureCalls++
				// The feature answer is slow enough to outlive the read budget: a
				// query bounded by the shared deadline must abandon it, while a
				// private 1-minute window would simply wait for the answer.
				time.Sleep(2 * time.Second)
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
				return
			}
			describeCalls++
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"chargeType":"POSTPAY"}}`))
		}))
		t.Cleanup(server.Close)
		client := newGatewayRenewalUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"payment_type": "PayAsYouGo",
		})
		d.SetId("gw-unit-final-read-feature-budget")
		start := time.Now()
		err := apig.ResourceGatewayReadWithDeadlineForTest(d, client, start.Add(300*time.Millisecond))
		if err == nil {
			t.Fatal("expected the feature query to fail within the final read budget")
		}
		if errs.NotFoundError(err) {
			t.Fatalf("expected a budget failure instead of NotFound, got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("expected the final read feature query to stop at its deadline instead of a private window, took %s", elapsed)
		}
		if !strings.Contains(err.Error(), context.DeadlineExceeded.Error()) {
			t.Fatalf("expected the deadline cause in the feature query error, got %v", err)
		}
		if describeCalls == 0 {
			t.Fatal("expected the read to describe the gateway before the feature query")
		}
		if featureCalls == 0 {
			t.Fatal("expected the feature query to be issued before the budget expired")
		}
	})

	t.Run("final read renewal absence does not starve the feature query", func(t *testing.T) {
		describeCalls := 0
		featureCalls := 0
		bssCalls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(r.URL.Path, "gateway-features") {
				featureCalls++
				// The feature answer is immediate: with a bounded renewal
				// lookup it must always get its reserved slice of the read
				// budget, while an unbounded renewal retry loop would exhaust
				// the shared deadline first and starve this query.
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
				return
			}
			if strings.Contains(r.URL.Path, "/gateways/") {
				describeCalls++
				_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
				return
			}
			// BssOpenApi keeps reporting a completed, empty result set: the
			// renewal lookup retries the absence until its own bounded budget
			// is exhausted and then reports the attribute-level absence.
			bssCalls++
			_, _ = w.Write([]byte(`{"Data":{"InstanceList":[]}}`))
		}))
		t.Cleanup(server.Close)
		client := newGatewayRenewalUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"payment_type":        "Subscription",
			"renewal_status":      "AutoRenewal",
			"renew_period":        2,
			"renewal_period_unit": "M",
		})
		d.SetId("gw-unit-final-read-renewal-reserve")
		start := time.Now()
		// A 3s read budget: the renewal lookup is bounded to the remaining
		// budget minus the feature reserve (~1.5s) and capped at the standalone
		// one-minute window, so the feature query keeps the reserved tail.
		err := apig.ResourceGatewayReadWithDeadlineForTest(d, client, start.Add(3*time.Second))
		if err != nil {
			t.Fatalf("expected the final read to survive an absent billing record, got %v", err)
		}
		if got := d.Get("renew_period").(int); got != 2 {
			t.Fatalf("expected the known renewal period to be kept, got %d", got)
		}
		if got := d.Get("renewal_period_unit").(string); got != "M" {
			t.Fatalf("expected the known renewal period unit to be kept, got %q", got)
		}
		if got := d.Get("renewal_status").(string); got != "AutoRenewal" {
			t.Fatalf("expected the known renewal status to be kept, got %q", got)
		}
		if describeCalls == 0 {
			t.Fatal("expected the read to describe the gateway first")
		}
		if bssCalls == 0 {
			t.Fatal("expected the renewal lookup to query BssOpenApi")
		}
		if featureCalls == 0 {
			t.Fatal("expected the feature query to run after the bounded renewal lookup instead of being starved")
		}
		if elapsed := time.Since(start); elapsed >= 3*time.Second {
			t.Fatalf("expected the bounded renewal lookup to leave budget for the feature query, took %s", elapsed)
		}
	})
}

// TestUnitAliCloudGatewayUpdateFinalReadReserve pins the budget
// rule: the update budget is split into an explicit write phase and a final-read
// reserve, so convergence waits cannot consume the whole timeout and leave the
// state-refreshing read with nothing. The reserve never exceeds half of the
// timeout so a small timeout keeps the majority of the budget for the writes.
func TestUnitAliCloudGatewayUpdateFinalReadReserve(t *testing.T) {
	cases := []struct {
		name     string
		update   time.Duration
		expected time.Duration
	}{
		{name: "default timeout reserves one minute", update: 5 * time.Minute, expected: 1 * time.Minute},
		{name: "large timeout keeps the one minute cap", update: 10 * time.Minute, expected: 1 * time.Minute},
		{name: "sub-two-minute timeout is halved", update: 90 * time.Second, expected: 45 * time.Second},
		{name: "one minute timeout is halved", update: 1 * time.Minute, expected: 30 * time.Second},
		{name: "millisecond budgets are halved", update: 200 * time.Millisecond, expected: 100 * time.Millisecond},
		{name: "zero timeout reserves nothing", update: 0, expected: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := apig.GatewayUpdateFinalReadReserveForTest(c.update); got != c.expected {
				t.Fatalf("expected a %s reserve for a %s timeout, got %s", c.expected, c.update, got)
			}
		})
	}
}

// TestUnitAliCloudGatewayFinalReadSubQueryBudget pins the re-test rule:
// inside a deadline-bounded read, the BssOpenApi renewal lookup only gets a
// bounded share of the remaining budget, so its retry loop over a
// completed-but-empty walk cannot monopolize the shared deadline and starve
// the feature query that follows. The feature query keeps a reserve capped at
// half of what is left, and the renewal lookup is additionally capped at the
// one-minute window the standalone refresh uses.
func TestUnitAliCloudGatewayFinalReadSubQueryBudget(t *testing.T) {
	reserveCases := []struct {
		name      string
		remaining time.Duration
		expected  time.Duration
	}{
		{name: "large remaining keeps the thirty second cap", remaining: 5 * time.Minute, expected: 30 * time.Second},
		{name: "ninety seconds remaining keeps the thirty second cap", remaining: 90 * time.Second, expected: 30 * time.Second},
		{name: "forty second remaining is halved", remaining: 40 * time.Second, expected: 20 * time.Second},
		{name: "millisecond budgets are halved", remaining: 200 * time.Millisecond, expected: 100 * time.Millisecond},
		{name: "zero remaining reserves nothing", remaining: 0, expected: 0},
	}
	for _, c := range reserveCases {
		t.Run(c.name, func(t *testing.T) {
			if got := apig.GatewayReadFeatureQueryReserveForTest(c.remaining); got != c.expected {
				t.Fatalf("expected a %s feature reserve for %s remaining, got %s", c.expected, c.remaining, got)
			}
		})
	}

	lookupCases := []struct {
		name      string
		remaining time.Duration
		expected  time.Duration
	}{
		{name: "large remaining is capped at the standalone minute", remaining: 5 * time.Minute, expected: 1 * time.Minute},
		{name: "ninety seconds leaves one minute for the lookup", remaining: 90 * time.Second, expected: 1 * time.Minute},
		{name: "seventy seconds leaves forty seconds", remaining: 70 * time.Second, expected: 40 * time.Second},
		{name: "small remaining is halved", remaining: 200 * time.Millisecond, expected: 100 * time.Millisecond},
		{name: "zero remaining gets nothing", remaining: 0, expected: 0},
		{name: "negative remaining gets nothing", remaining: -time.Second, expected: 0},
	}
	for _, c := range lookupCases {
		t.Run(c.name, func(t *testing.T) {
			if got := apig.GatewayReadRenewalLookupBudgetForTest(c.remaining); got != c.expected {
				t.Fatalf("expected a %s renewal lookup budget for %s remaining, got %s", c.expected, c.remaining, got)
			}
		})
	}
}

func TestUnitAliCloudGatewayDescribeDeletedGatewayIsNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":"Conflict.GatewayIsDeleted","success":false,"message":"deleted"}`))
	}))
	t.Cleanup(server.Close)
	service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
	_, err := service.DescribeApigGateway("gw-unit-deleted")
	if !errs.NotFoundError(err) {
		t.Fatalf("expected the deleted gateway to retain NotFound semantics, got %v", err)
	}
}

func TestUnitAliCloudGatewayDescribeGenericNotFoundDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"not found"}`))
	}))
	t.Cleanup(server.Close)
	service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
	_, err := service.DescribeApigGatewayWithDeadline("gw-unit-generic-not-found", time.Now().Add(time.Second))
	t.Logf("generic not-found error type=%T value=%v", err, err)
	if !errs.NotFoundError(err) {
		t.Fatalf("expected generic 404 to retain NotFound semantics ahead of the deadline, got %v", err)
	}
}

func TestUnitAliCloudGatewayDescribeRetriesServiceUnavailableWithNotFoundText(t *testing.T) {
	for _, testCase := range []struct {
		name    string
		message string
	}{
		{name: "lowercase", message: "upstream dependency not found"},
		{name: "uppercase", message: "upstream dependency NotFound"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				if calls <= 3 {
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = fmt.Fprintf(w, `{"code":"ServiceUnavailable","success":false,"message":%q}`, testCase.message)
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"chargeType":"PREPAY"}}`))
			}))
			t.Cleanup(server.Close)
			service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
			object, err := service.DescribeApigGatewayWithDeadline("gw-unit-retry-not-found-text", time.Now().Add(20*time.Second))
			if err != nil {
				t.Fatalf("expected the retryable 500 to escape the transport retry budget and be retried by the Provider, got %v", err)
			}
			if calls != 4 {
				t.Fatalf("expected three transport attempts followed by one Provider retry, got %d calls", calls)
			}
			if object["chargeType"] != "PREPAY" {
				t.Fatalf("expected the successful response after retry, got %v", object)
			}
		})
	}
}

func TestUnitAliCloudGatewayDescribeGatewayNotFoundCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":"NotFound.GatewayNotFound","success":false,"message":"gateway absent"}`))
	}))
	t.Cleanup(server.Close)
	service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))
	_, err := service.DescribeApigGateway("gw-unit-explicit-not-found")
	if !errs.NotFoundError(err) {
		t.Fatalf("expected the explicit gateway code to retain NotFound semantics, got %v", err)
	}
}

func TestUnitAliCloudGatewayDescribeNonEntityErrorsRetainReadID(t *testing.T) {
	for _, testCase := range []struct {
		name       string
		statusCode int
		code       string
		message    string
	}{
		{name: "generic conflict", statusCode: http.StatusConflict, code: "Conflict", message: "gateway is busy"},
		{name: "empty code", statusCode: http.StatusConflict, code: "", message: "gateway is busy"},
		{name: "generic not-found prefix", statusCode: http.StatusBadRequest, code: "NotFound", message: "gateway lookup failed"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(testCase.statusCode)
				_, _ = fmt.Fprintf(w, `{"code":%q,"success":false,"message":%q}`, testCase.code, testCase.message)
			}))
			t.Cleanup(server.Close)
			client := newGatewayRenewalUnitTestClient(t, server)
			service := apig.NewService(client)
			d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
				"payment_type": "Subscription",
			})
			d.SetId("gw-unit-non-entity-error")
			err := apig.ResourceGatewayReadWithDeadlineForTest(d, client, time.Now().Add(2*time.Second))
			if err == nil {
				t.Fatal("expected the non-entity error to be returned")
			}
			if errs.NotFoundError(err) {
				t.Fatalf("expected the non-entity error not to become NotFound, got %v", err)
			}
			if d.Id() != "gw-unit-non-entity-error" {
				t.Fatalf("expected Read to retain the gateway ID, got %q", d.Id())
			}
			_, _, err = service.ApigGatewayStateRefreshFunc(d.Id(), "status", nil)()
			if err == nil || errs.NotFoundError(err) {
				t.Fatalf("expected StateRefresh to preserve the non-entity error, got %v", err)
			}
			if calls != 2 {
				t.Fatalf("expected one Read request and one StateRefresh request without retries, got %d", calls)
			}
		})
	}
}

// TestUnitAliCloudGatewaySetRenewalStopsAfterFallbackNotApplicable covers both
// BssOpenApi endpoints answering NotApplicable after a successful SetRenewal.
// The one remaining international attempt must be the last one; the error is
// returned instead of restarting the fallback until the Update deadline.
func TestUnitAliCloudGatewaySetRenewalStopsAfterFallbackNotApplicable(t *testing.T) {
	const gatewayID = "gw-unit-fallback-final"
	var mutex sync.Mutex
	queryEndpoints := make([]string, 0, 4)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        2,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	start := time.Now()
	err := apig.SetGatewayRenewalWithCallsForTest(d, client, time.Now().Add(time.Minute), time.Time{},
		func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			return map[string]interface{}{"Success": true, "Code": "Success"}, nil
		},
		func(service *apig.Service, id string) (map[string]interface{}, error) {
			return apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, id, 5*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
				mutex.Lock()
				queryEndpoints = append(queryEndpoints, endpoint)
				mutex.Unlock()
				return nil, newGatewayNotApplicableError()
			})
		})
	elapsed := time.Since(start)

	mutex.Lock()
	defer mutex.Unlock()
	if err == nil {
		t.Fatal("expected the terminal NotApplicable error to fail the renewal update")
	}
	if !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
		t.Fatalf("expected the NotApplicable error to be preserved, got %v", err)
	}
	if len(queryEndpoints) != 2 {
		t.Fatalf("expected the domestic and one international lookup only, got %d (%v)", len(queryEndpoints), queryEndpoints)
	}
	if queryEndpoints[0] != "" || queryEndpoints[1] != config.BssOpenAPIEndpointInternational {
		t.Fatalf("expected the lookups to be the default endpoint followed by one international attempt, got %v", queryEndpoints)
	}
	if elapsed > 10*time.Second {
		t.Fatalf("expected the terminal fallback error to return instead of restarting until the deadline, took %s", elapsed)
	}
}

// TestUnitAliCloudGatewayRenewalPeriodStatusGuard pins the presence rule the
// prepaid scenario requires: whether BssOpenApi
// retains or clears the last AutoRenewal duration while the status is
// ManualRenewal or NotRenewal, a period still present in the configuration
// during or after the switch is rejected at plan time, so the next plan of an
// unchanged configuration is always empty; the apply-time backstop keeps
// rejecting periods that are newly written in the same update.
func TestUnitAliCloudGatewayRenewalPeriodStatusGuard(t *testing.T) {
	cases := []struct {
		name        string
		status      string
		period      bool
		unit        bool
		expectError bool
	}{
		{"AutoRenewal with a period", "AutoRenewal", true, false, false},
		{"AutoRenewal with a unit", "AutoRenewal", false, true, false},
		{"AutoRenewal without a period", "AutoRenewal", false, false, false},
		{"ManualRenewal without a period", "ManualRenewal", false, false, false},
		{"ManualRenewal with a period", "ManualRenewal", true, false, true},
		{"ManualRenewal with a unit", "ManualRenewal", false, true, true},
		{"NotRenewal with a period", "NotRenewal", true, false, true},
		{"NotRenewal with a unit", "NotRenewal", false, true, true},
		{"NotRenewal without a period", "NotRenewal", false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := apig.CheckGatewayRenewalPeriodStatusForTest(c.status, c.period, c.unit)
			if c.expectError {
				if err == nil {
					t.Fatal("expected the carried period to be rejected")
				}
				if !strings.Contains(err.Error(), "can only be set or changed when renewal_status is AutoRenewal") {
					t.Fatalf("expected the error to name the AutoRenewal requirement, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("expected the configuration to be accepted, got %v", err)
			}
		})
	}
}

// TestUnitAliCloudGatewaySetRenewalRejectsPeriodWithoutAutoRenewal covers the
// apply-time guard, which is also the path a create takes after the gateway
// exists: a new period on a ManualRenewal gateway must be rejected before any
// SetRenewal request.
func TestUnitAliCloudGatewaySetRenewalRejectsPeriodWithoutAutoRenewal(t *testing.T) {
	const gatewayID = "gw-unit-period-without-auto-renewal"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "ManualRenewal",
		"renew_period":        2,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	err := apig.SetGatewayRenewalWithPostForTest(d, client, time.Now().Add(time.Minute), time.Time{}, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		t.Errorf("the period guard must reject the write before SetRenewal, got request %v", request)
		return nil, nil
	})
	if err == nil {
		t.Fatal("expected a new period on a ManualRenewal gateway to be rejected")
	}
	if !strings.Contains(err.Error(), "can only be set or changed when renewal_status is AutoRenewal") {
		t.Fatalf("expected the error to name the AutoRenewal requirement, got %v", err)
	}
}

// TestUnitAliCloudGatewaySetRenewalRejectsPeriodChangeWithUnresolvedStatus pins
// the rule: when the apply resolves renewal_status to an
// empty string while the renewal period changes, the request would omit the
// CRM-required RenewalStatus parameter, so the guard must fail the update with
// an explicit error before SetRenewal is sent, exactly like the create path.
func TestUnitAliCloudGatewaySetRenewalRejectsPeriodChangeWithUnresolvedStatus(t *testing.T) {
	const gatewayID = "gw-unit-period-without-resolved-status"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type": "Subscription",
		"renew_period": 2,
	})
	d.SetId(gatewayID)

	err := apig.SetGatewayRenewalWithPostForTest(d, client, time.Now().Add(time.Minute), time.Time{}, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		t.Errorf("the period guard must reject the write before SetRenewal, got request %v", request)
		return nil, nil
	})
	if err == nil {
		t.Fatal("expected a period change with an unresolved renewal status to be rejected")
	}
	if !strings.Contains(err.Error(), "can only be set or changed when renewal_status is AutoRenewal") {
		t.Fatalf("expected the error to name the AutoRenewal requirement, got %v", err)
	}
}

// TestUnitApigGatewayFeatureHelpersHonorSharedUpdateBudget pins the
// rule: the gateway feature helpers driven by Update must
// fail fast once the shared update deadline is exhausted instead of running a
// private 1-minute budget on a background context, and no request may be sent.
func TestUnitApigGatewayFeatureHelpersHonorSharedUpdateBudget(t *testing.T) {
	const gatewayID = "gw-unit-feature-budget"

	var mutex sync.Mutex
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requests++
		mutex.Unlock()
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)
	service := apig.NewService(client)
	expired := time.Now().Add(-time.Second)

	if _, err := service.DescribeApigGatewayFeatureWithDeadline(gatewayID, "log-request-response", expired); err == nil {
		t.Fatal("expected the feature read to fail fast on an exhausted budget")
	}
	if err := service.UpdateApigGatewayFeatureWithDeadline(gatewayID, "log-request-response", "{}", expired); err == nil {
		t.Fatal("expected the feature write to fail fast on an exhausted budget")
	}

	mutex.Lock()
	defer mutex.Unlock()
	if requests != 0 {
		t.Fatalf("expected no request once the budget is exhausted, got %d", requests)
	}
}

// TestUnitAliCloudGatewayPublicReadRenewalStateProtection drives the public
// resource Read with an isolated APIG/BSS client fixture. It guards the original
// regression: an already known renewal configuration must survive a BSS failure
// instead of being cleared by the read path — a view-level BSS failure fails the
// Read, but the renewal values already in state stay untouched on that failure.
func TestUnitAliCloudGatewayPublicReadRenewalStateProtection(t *testing.T) {
	type scenario struct {
		name       string
		id         string
		bssStatus  int
		bssBody    string
		expectErr  bool
		wantPeriod int
		wantUnit   string
		wantStatus string
	}
	scenarios := []scenario{
		{
			// A BSS transport 403 is a permission-class failure of the billing
			// view: replaying it never converges and it says nothing about
			// whether the record exists, so the Read fails with it instead of
			// reporting a successful refresh behind unrefreshed renewal state.
			name:       "bss-request-error",
			id:         "gw-unit-request-error",
			bssStatus:  http.StatusForbidden,
			bssBody:    `{"Code":"SignatureDoesNotMatch","Message":"The request signature we calculated does not match the signature you provided."}`,
			expectErr:  true,
			wantPeriod: 2,
			wantUnit:   "M",
			wantStatus: "AutoRenewal",
		},
		{
			// When the billing view is unavailable, the billing
			// view answers 403 Forbidden.NoPermission while the gateway describe
			// is healthy. The Read fails with the view-level failure so the
			// caller learns the renewal settings could not be refreshed; the
			// known renewal values stay in state.
			name:       "bss-403-forbidden-no-permission",
			id:         "gw-unit-403-no-permission",
			bssStatus:  http.StatusForbidden,
			bssBody:    `{"Code":"Forbidden.NoPermission","Message":"no permission to access bss"}`,
			expectErr:  true,
			wantPeriod: 2,
			wantUnit:   "M",
			wantStatus: "AutoRenewal",
		},
		{
			// The permission refusal can also arrive as an HTTP 200 business
			// response; it fails the Read the same way.
			name:       "bss-200-forbidden-business-code",
			id:         "gw-unit-200-forbidden",
			bssStatus:  http.StatusOK,
			bssBody:    `{"Code":"Forbidden.RAM","Success":false,"Message":"denied"}`,
			expectErr:  true,
			wantPeriod: 2,
			wantUnit:   "M",
			wantStatus: "AutoRenewal",
		},
		{
			// A 200 response without the Data.InstanceList key cannot confirm
			// the billing view, so it is a query failure rather than a
			// completed empty walk: the Read reports the error and keeps the
			// known renewal values.
			name:       "bss-empty-response",
			id:         "gw-unit-empty-response",
			bssStatus:  http.StatusOK,
			bssBody:    `{}`,
			expectErr:  true,
			wantPeriod: 2,
			wantUnit:   "M",
			wantStatus: "AutoRenewal",
		},
		{
			// A budget spent without the billing record being visible is an
			// attribute-level absence: the Read keeps the known renewal values.
			name:       "bss-empty-instance-list",
			id:         "gw-unit-empty-list",
			bssStatus:  http.StatusOK,
			bssBody:    `{"Data":{"InstanceList":[]}}`,
			expectErr:  false,
			wantPeriod: 2,
			wantUnit:   "M",
			wantStatus: "AutoRenewal",
		},
		{
			name:       "bss-success-control",
			id:         "gw-unit-success",
			bssStatus:  http.StatusOK,
			bssBody:    "",
			wantPeriod: 3,
			wantUnit:   "Y",
			wantStatus: "AutoRenewal",
		},
	}

	byID := make(map[string]scenario, len(scenarios))
	for _, sc := range scenarios {
		byID[sc.id] = sc
	}
	// The isolated fixture records every request so a failure shows whether the
	// public Read reached APIG and BSS instead of only reporting a missing call.
	var callsMutex sync.Mutex
	apigCalls := 0
	var bssCalls []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "/gateways/") {
			callsMutex.Lock()
			apigCalls++
			callsMutex.Unlock()
			// Keep the gateway Subscription so the public Read refreshes the renewal settings.
			_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
			return
		}
		rawBody, _ := io.ReadAll(r.Body)
		_ = r.ParseForm()
		instanceIDs := r.Form.Get("InstanceIDs")
		if instanceIDs == "" {
			instanceIDs = r.URL.Query().Get("InstanceIDs")
		}
		if instanceIDs == "" {
			// The form value may arrive in the body depending on the signing path.
			params, _ := url.ParseQuery(string(rawBody))
			instanceIDs = params.Get("InstanceIDs")
		}
		if instanceIDs == "" {
			for _, pair := range strings.Split(r.URL.RawQuery+"&"+string(rawBody), "&") {
				if strings.Contains(pair, "InstanceIDs=") {
					instanceIDs = pair[strings.Index(pair, "InstanceIDs=")+len("InstanceIDs="):]
					break
				}
			}
		}
		callsMutex.Lock()
		bssCalls = append(bssCalls, fmt.Sprintf("%s %s rawQuery=%q body=%q ids=%q", r.Method, r.URL.Path, r.URL.RawQuery, string(rawBody), instanceIDs))
		callsMutex.Unlock()
		sc, ok := byID[instanceIDs]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"Code":"InvalidInstanceIDs"}`))
			return
		}
		body := sc.bssBody
		if body == "" {
			body = fmt.Sprintf(`{"Data":{"InstanceList":[{"InstanceID":"%s","RenewStatus":"AutoRenewal","RenewalDuration":3,"RenewalDurationUnit":"Y"}]}}`, instanceIDs)
		}
		w.WriteHeader(sc.bssStatus)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)
	res := apig.ResourceGateway()

	// The fixture must actually intercept the client: a silently unused endpoint
	// would send the test to the real API instead of the isolated server.
	probeResponse, probeErr := client.RoaGet("APIG", "2024-03-27", "/v1/gateways/fixture-probe", nil, nil, nil)
	callsMutex.Lock()
	probeCalls := apigCalls
	callsMutex.Unlock()
	if probeErr != nil || probeCalls != 1 {
		t.Fatalf("the isolated APIG fixture must intercept the client, got response=%v err=%v apigCalls=%d", probeResponse, probeErr, probeCalls)
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
				"gateway_name":        "tf-testacc-apig-gateway",
				"payment_type":        "Subscription",
				"renewal_status":      "AutoRenewal",
				"renew_period":        2,
				"renewal_period_unit": "M",
			})
			d.SetId(sc.id)

			readErr := res.Read(d, client)

			callsMutex.Lock()
			apigCount := apigCalls
			bssSummary := strings.Join(bssCalls, "; ")
			callsMutex.Unlock()

			if sc.expectErr {
				if readErr == nil {
					t.Fatalf("expected the public Read to fail when BssOpenApi fails for %s (id after read=%q, apig calls=%d, bss calls=%s)", sc.id, d.Id(), apigCount, bssSummary)
				}
				if errs.NotFoundError(readErr) {
					t.Fatalf("expected the BssOpenApi failure not to be reported as NotFound, got %v", readErr)
				}
				if !strings.Contains(readErr.Error(), "QueryAvailableInstances") {
					t.Fatalf("expected the original BssOpenApi error to be preserved, got %v (apig calls=%d, bss calls=%s)", readErr, apigCount, bssSummary)
				}
				if got := d.Get("renew_period").(int); got != sc.wantPeriod {
					t.Fatalf("expected the known renewal period %d to be kept, got %d", sc.wantPeriod, got)
				}
				if got := d.Get("renewal_period_unit").(string); got != sc.wantUnit {
					t.Fatalf("expected the known renewal period unit %q to be kept, got %q", sc.wantUnit, got)
				}
				if got := d.Get("renewal_status").(string); got != sc.wantStatus {
					t.Fatalf("expected the known renewal status %q to be kept, got %q", sc.wantStatus, got)
				}
				return
			}

			if readErr != nil {
				t.Fatalf("expected the public Read to succeed for %s, got %v (id after read=%q, apig calls=%d, bss calls=%s)", sc.id, readErr, d.Id(), apigCount, bssSummary)
			}
			if got := d.Get("renew_period").(int); got != sc.wantPeriod {
				t.Fatalf("expected the renewal period to be refreshed to %d, got %d", sc.wantPeriod, got)
			}
			if got := d.Get("renewal_period_unit").(string); got != sc.wantUnit {
				t.Fatalf("expected the renewal period unit to be refreshed to %q, got %q", sc.wantUnit, got)
			}
			if got := d.Get("renewal_status").(string); got != sc.wantStatus {
				t.Fatalf("expected the renewal status to be refreshed to %q, got %q", sc.wantStatus, got)
			}
		})
	}

	callsMutex.Lock()
	defer callsMutex.Unlock()
	if len(bssCalls) == 0 {
		t.Fatalf("expected the public Read to call BssOpenApi at least once, observed none")
	}
}

// TestUnitAliCloudGatewayRenewalInstancePagination covers the unfiltered
// defense path of the BssOpenApi collection query: the entry is matched by
// InstanceID, so every reported page must be walked before concluding that the
// gateway is not visible yet.
func TestUnitAliCloudGatewayRenewalInstancePagination(t *testing.T) {
	pageSize := apig.GatewayRenewalPageSizeForTest
	type pageSpec struct {
		totalCount int
		instances  []interface{}
	}
	var mutex sync.Mutex
	pagesByID := make(map[string]map[int]pageSpec)
	// attemptsByID keeps one page sequence per walk attempt, so assertions stay
	// independent of how many times the retry loop re-walks the list.
	attemptsByID := make(map[string][][]int)
	malformedIDs := make(map[string]bool)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := r.ParseForm(); err != nil {
			t.Errorf("unexpected BssOpenApi request: %v", err)
			return
		}
		id := r.Form.Get("InstanceIDs")
		page, _ := strconv.Atoi(r.Form.Get("PageNum"))

		mutex.Lock()
		if page == 1 || len(attemptsByID[id]) == 0 {
			attemptsByID[id] = append(attemptsByID[id], []int{})
		}
		last := len(attemptsByID[id]) - 1
		attemptsByID[id][last] = append(attemptsByID[id][last], page)
		malformed := malformedIDs[id]
		spec := pagesByID[id][page]
		mutex.Unlock()

		if malformed {
			_, _ = w.Write([]byte(`{"Data":{"InstanceList":"not-a-list"}}`))
			return
		}
		instances := spec.instances
		if instances == nil {
			instances = []interface{}{}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"Success": true,
			"Data": map[string]interface{}{
				"TotalCount":   spec.totalCount,
				"InstanceList": instances,
			},
		})
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)
	service := apig.NewService(client)

	firstAttempt := func(t *testing.T, id string) []int {
		t.Helper()
		mutex.Lock()
		defer mutex.Unlock()
		if len(attemptsByID[id]) == 0 {
			return nil
		}
		return append([]int(nil), attemptsByID[id][0]...)
	}

	t.Run("target on a later page is found", func(t *testing.T) {
		id := "gw-page-target"
		mutex.Lock()
		pagesByID[id] = map[int]pageSpec{
			1: {totalCount: pageSize + 1, instances: []interface{}{map[string]interface{}{"InstanceID": "gw-other-page1"}}},
			2: {totalCount: pageSize + 1, instances: []interface{}{map[string]interface{}{"InstanceID": id, "RenewStatus": "AutoRenewal"}}},
		}
		mutex.Unlock()

		instance, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 30*time.Second)
		if err != nil {
			t.Fatalf("expected the paged lookup to find the target, got %v", err)
		}
		if fmt.Sprint(instance["InstanceID"]) != id {
			t.Fatalf("expected instance %q, got %v", id, instance["InstanceID"])
		}
		if requested := firstAttempt(t, id); len(requested) != 2 || requested[0] != 1 || requested[1] != 2 {
			t.Fatalf("expected PageNum 1 then 2 exactly once, got %v", requested)
		}
	})

	t.Run("target missing from every page is retried", func(t *testing.T) {
		id := "gw-page-missing"
		mutex.Lock()
		pagesByID[id] = map[int]pageSpec{
			1: {totalCount: pageSize + 1, instances: []interface{}{map[string]interface{}{"InstanceID": "gw-other-p1"}}},
			2: {totalCount: pageSize + 1, instances: []interface{}{map[string]interface{}{"InstanceID": "gw-other-p2"}}},
		}
		mutex.Unlock()

		if _, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 3*time.Second); err == nil {
			t.Fatal("expected an error when the target is missing from every page")
		} else if errs.NotFoundError(err) {
			t.Fatalf("expected the paged miss not to be reported as NotFound, got %v", err)
		}

		requested := firstAttempt(t, id)
		seen := map[int]bool{}
		for _, page := range requested {
			seen[page] = true
		}
		if !seen[1] || !seen[2] {
			t.Fatalf("expected the walk to request every reported page, got %v", requested)
		}
	})

	t.Run("malformed page response fails without paging", func(t *testing.T) {
		id := "gw-page-malformed"
		mutex.Lock()
		malformedIDs[id] = true
		mutex.Unlock()

		if _, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 3*time.Second); err == nil {
			t.Fatal("expected an error for a malformed InstanceList")
		} else if errs.NotFoundError(err) {
			t.Fatalf("expected the malformed response not to be reported as NotFound, got %v", err)
		}
		requested := firstAttempt(t, id)
		for _, page := range requested {
			if page != 1 {
				t.Fatalf("expected a malformed first page to stop the walk, got %v", requested)
			}
		}
	})

	t.Run("target past the fifty page mark is still found", func(t *testing.T) {
		id := "gw-page-deep-target"
		const lastPage = 51
		mutex.Lock()
		pages := make(map[int]pageSpec, lastPage)
		for page := 1; page <= lastPage; page++ {
			entry := map[string]interface{}{"InstanceID": fmt.Sprintf("gw-other-%d", page)}
			if page == lastPage {
				entry = map[string]interface{}{"InstanceID": id, "RenewStatus": "ManualRenewal"}
			}
			pages[page] = pageSpec{totalCount: lastPage, instances: []interface{}{entry}}
		}
		pagesByID[id] = pages
		mutex.Unlock()

		instance, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 30*time.Second)
		if err != nil {
			t.Fatalf("expected the deep lookup to find the target, got %v", err)
		}
		if fmt.Sprint(instance["InstanceID"]) != id {
			t.Fatalf("expected instance %q, got %v", id, instance["InstanceID"])
		}
		requested := firstAttempt(t, id)
		if len(requested) != lastPage {
			t.Fatalf("expected the walk to reach page %d, got %v", lastPage, requested)
		}
		for index, page := range requested {
			if page != index+1 {
				t.Fatalf("expected a contiguous walk up to page %d, got %v", lastPage, requested)
			}
		}
	})

	t.Run("walk stops when the reported total is reached", func(t *testing.T) {
		id := "gw-page-total-boundary"
		fullPage := make([]interface{}, 0, pageSize)
		for index := 0; index < pageSize; index++ {
			fullPage = append(fullPage, map[string]interface{}{"InstanceID": fmt.Sprintf("gw-other-full-%d", index)})
		}
		mutex.Lock()
		pagesByID[id] = map[int]pageSpec{
			1: {totalCount: pageSize + 1, instances: fullPage},
			2: {totalCount: pageSize + 1, instances: []interface{}{map[string]interface{}{"InstanceID": "gw-other-b2"}}},
		}
		mutex.Unlock()

		if _, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 2*time.Second); err == nil {
			t.Fatal("expected an error when the target is missing from the reported result set")
		}
		if requested := firstAttempt(t, id); len(requested) != 2 || requested[0] != 1 || requested[1] != 2 {
			t.Fatalf("expected the walk to stop at the reported total after pages 1 and 2, got %v", requested)
		}
	})

	t.Run("stale small TotalCount does not cut the walk short", func(t *testing.T) {
		id := "gw-page-stale-total"
		mutex.Lock()
		pagesByID[id] = map[int]pageSpec{
			1: {totalCount: 1, instances: []interface{}{map[string]interface{}{"InstanceID": "gw-other-s1"}}},
			2: {totalCount: 1, instances: []interface{}{map[string]interface{}{"InstanceID": id, "RenewStatus": "ManualRenewal"}}},
		}
		mutex.Unlock()

		instance, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 30*time.Second)
		if err != nil {
			t.Fatalf("expected a stale TotalCount not to hide the target, got %v", err)
		}
		if fmt.Sprint(instance["InstanceID"]) != id {
			t.Fatalf("expected instance %q, got %v", id, instance["InstanceID"])
		}
		if requested := firstAttempt(t, id); len(requested) != 2 || requested[0] != 1 || requested[1] != 2 {
			t.Fatalf("expected the walk to continue past the stale total, got %v", requested)
		}
	})

	t.Run("walk stops on an empty page when TotalCount is absent", func(t *testing.T) {
		id := "gw-page-empty-boundary"
		mutex.Lock()
		pagesByID[id] = map[int]pageSpec{
			1: {totalCount: 0, instances: []interface{}{map[string]interface{}{"InstanceID": "gw-other-e1"}}},
		}
		mutex.Unlock()

		if _, err := service.DescribeGatewayQueryAvailableInstancesByID(id, 2*time.Second); err == nil {
			t.Fatal("expected an error when the target is missing from the reported result set")
		}
		if requested := firstAttempt(t, id); len(requested) != 2 || requested[0] != 1 || requested[1] != 2 {
			t.Fatalf("expected the walk to end on the empty second page, got %v", requested)
		}
	})

	// A budget that cuts the walk mid-pagination is an incomplete traversal, not
	// an absence of the billing record: the lookup must fail so the renewal
	// values in state are never reported as refreshed on a partial view.
	t.Run("budget cut mid-walk fails as an incomplete traversal", func(t *testing.T) {
		const id = "gw-page-budget-cut"
		other := make([]interface{}, 0, pageSize)
		for index := 0; index < pageSize; index++ {
			other = append(other, map[string]interface{}{"InstanceID": fmt.Sprintf("gw-other-cut-%d", index)})
		}
		fullPage := map[string]interface{}{
			"Success": true,
			"Data": map[string]interface{}{
				"TotalCount":   pageSize * 100,
				"InstanceList": other,
			},
		}

		pages := 0
		start := time.Now()
		_, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, id, 120*time.Millisecond, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
			pages++
			time.Sleep(30 * time.Millisecond)
			return fullPage, nil
		})
		if err == nil {
			t.Fatal("expected the budget cut mid-walk to fail the lookup")
		}
		if errors.Is(err, apig.ErrGatewayRenewalInstanceAbsent) {
			t.Fatalf("expected an incomplete traversal not to be reported as an absence, got %v", err)
		}
		if errs.NotFoundError(err) {
			t.Fatalf("expected the incomplete traversal not to be reported as NotFound, got %v", err)
		}
		if pages < 2 {
			t.Fatalf("expected the walk to be cut after several pages, got %d page(s)", pages)
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("expected the budget cut to stop the walk promptly, took %s", elapsed)
		}
	})

	t.Run("zero or negative budget fails without claiming absence", func(t *testing.T) {
		const id = "gw-page-zero-budget"
		for _, budget := range []time.Duration{0, -time.Second} {
			calls := 0
			_, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, id, budget, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
				calls++
				return nil, nil
			})
			if err == nil {
				t.Fatalf("expected a budget of %s to fail the lookup", budget)
			}
			if errors.Is(err, apig.ErrGatewayRenewalInstanceAbsent) {
				t.Fatalf("expected a budget of %s not to be reported as an absence, got %v", budget, err)
			}
			if errs.NotFoundError(err) {
				t.Fatalf("expected a budget of %s not to be reported as NotFound, got %v", budget, err)
			}
			if !strings.Contains(err.Error(), "no read budget left") {
				t.Fatalf("expected the exhausted budget to be named in the error, got %v", err)
			}
			if calls != 0 {
				t.Fatalf("expected no request for a budget of %s, got %d call(s)", budget, calls)
			}
		}
	})
}

// TestUnitAliCloudGatewayRenewalTotalCountParsing pins both numeric forms
// produced by the supported response decoders: json.Number and float64.
func TestUnitAliCloudGatewayRenewalTotalCountParsing(t *testing.T) {
	cases := []struct {
		name     string
		set      bool
		raw      interface{}
		expected int
	}{
		{name: "json.Number from a UseNumber decoder", set: true, raw: json.Number("301"), expected: 301},
		{name: "float64", set: true, raw: float64(12), expected: 12},
		{name: "int", set: true, raw: 7, expected: 7},
		{name: "numeric string", set: true, raw: " 42 ", expected: 42},
		{name: "malformed string", set: true, raw: "many", expected: 0},
		{name: "missing value", set: false, expected: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := map[string]interface{}{}
			if c.set {
				data["TotalCount"] = c.raw
			}
			response := map[string]interface{}{"Data": data}
			if got := apig.GatewayRenewalTotalCountForTest(response); got != c.expected {
				t.Fatalf("expected TotalCount %d, got %d", c.expected, got)
			}
		})
	}
}

func TestUnitAliCloudGatewayRenewalPaymentTypeGuard(t *testing.T) {
	renewalConfig := func(renewPeriod, renewalPeriodUnit, renewalStatus cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"renew_period":        renewPeriod,
			"renewal_period_unit": renewalPeriodUnit,
			"renewal_status":      renewalStatus,
		})
	}
	noRenewalConfig := renewalConfig(cty.NullVal(cty.Number), cty.NullVal(cty.String), cty.NullVal(cty.String))

	// State carries the renewal values of every Subscription gateway because Read
	// populates them, so only what the configuration sets may be rejected. The raw
	// config is the only source that distinguishes the two.
	configCases := []struct {
		name      string
		rawConfig cty.Value
		want      []string
	}{
		{name: "absent raw config", rawConfig: cty.NilVal},
		{name: "null raw config", rawConfig: cty.NullVal(cty.String)},
		{name: "renewal values only in state", rawConfig: noRenewalConfig},
		{name: "renew_period configured", rawConfig: renewalConfig(cty.NumberIntVal(1), cty.NullVal(cty.String), cty.NullVal(cty.String)), want: []string{"renew_period"}},
		{name: "renew_period zero configured", rawConfig: renewalConfig(cty.NumberIntVal(0), cty.NullVal(cty.String), cty.NullVal(cty.String)), want: []string{"renew_period"}},
		{name: "renewal_period_unit configured", rawConfig: renewalConfig(cty.NullVal(cty.Number), cty.StringVal("M"), cty.NullVal(cty.String)), want: []string{"renewal_period_unit"}},
		{name: "renewal_status configured", rawConfig: renewalConfig(cty.NullVal(cty.Number), cty.NullVal(cty.String), cty.StringVal("AutoRenewal")), want: []string{"renewal_status"}},
		{name: "every renewal attribute configured", rawConfig: renewalConfig(cty.NumberIntVal(2), cty.StringVal("M"), cty.StringVal("AutoRenewal")), want: []string{"renew_period", "renewal_period_unit", "renewal_status"}},
		{name: "unknown value is not counted as configured", rawConfig: renewalConfig(cty.UnknownVal(cty.Number), cty.NullVal(cty.String), cty.NullVal(cty.String))},
	}
	for _, c := range configCases {
		t.Run("config presence: "+c.name, func(t *testing.T) {
			got := apig.GatewayRenewalAttributesInConfigForTest(c.rawConfig)
			if len(got) != len(c.want) {
				t.Fatalf("expected the configured renewal attributes %v, got %v", c.want, got)
			}
			for index := range got {
				if got[index] != c.want[index] {
					t.Fatalf("expected the configured renewal attributes %v, got %v", c.want, got)
				}
			}
		})
	}

	guardCases := []struct {
		name        string
		paymentType string
		configured  []string
		wantErr     string
	}{
		{name: "subscription accepts every renewal attribute", paymentType: "Subscription", configured: []string{"renew_period", "renewal_period_unit", "renewal_status"}},
		{name: "pay-as-you-go without renewal attributes", paymentType: "PayAsYouGo"},
		{name: "pay-as-you-go with renewal_status", paymentType: "PayAsYouGo", configured: []string{"renewal_status"}, wantErr: `renewal_status can only be set when payment_type is Subscription, but payment_type is "PayAsYouGo"`},
		{name: "pay-as-you-go with renew_period", paymentType: "PayAsYouGo", configured: []string{"renew_period"}, wantErr: `renew_period can only be set when payment_type is Subscription, but payment_type is "PayAsYouGo"`},
		{name: "pay-as-you-go with renewal_period_unit", paymentType: "PayAsYouGo", configured: []string{"renewal_period_unit"}, wantErr: `renewal_period_unit can only be set when payment_type is Subscription, but payment_type is "PayAsYouGo"`},
		{name: "pay-as-you-go with every renewal attribute", paymentType: "PayAsYouGo", configured: []string{"renew_period", "renewal_period_unit", "renewal_status"}, wantErr: `renew_period, renewal_period_unit, renewal_status can only be set when payment_type is Subscription, but payment_type is "PayAsYouGo"`},
	}
	for _, c := range guardCases {
		t.Run(c.name, func(t *testing.T) {
			err := apig.CheckGatewayRenewalPaymentTypeForTest(c.paymentType, c.configured)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected the rejection %q, got no error", c.wantErr)
			}
			if err.Error() != c.wantErr {
				t.Fatalf("expected the rejection %q, got %q", c.wantErr, err.Error())
			}
		})
	}
}

// TestUnitAliCloudGatewayRenewalRejectedBeforeWrite drives the public Update
// with a nil client: reaching any API would panic, so a returned error proves the
// non-Subscription rejection happens before the first call instead of after a
// partial apply.
func TestUnitAliCloudGatewayRenewalRejectedBeforeWrite(t *testing.T) {
	res := apig.ResourceGateway()
	cases := []struct {
		name   string
		config map[string]interface{}
	}{
		{name: "renewal_status", config: map[string]interface{}{"renewal_status": "AutoRenewal"}},
		{name: "renew_period", config: map[string]interface{}{"renew_period": 1}},
		{name: "renewal_period_unit", config: map[string]interface{}{"renewal_period_unit": "M"}},
		{name: "every renewal attribute", config: map[string]interface{}{"renewal_status": "AutoRenewal", "renew_period": 1, "renewal_period_unit": "M"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := map[string]interface{}{
				"gateway_name": "tf-testacc-apig-gateway",
				"payment_type": "PayAsYouGo",
			}
			for key, value := range c.config {
				raw[key] = value
			}
			d := schema.TestResourceDataRaw(t, res.Schema, raw)
			d.SetId("gw-unit-pay-as-you-go")

			var updateErr error
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("expected the renewal rejection before any API call, but the update reached the client: %v", recovered)
					}
				}()
				updateErr = res.Update(d, nil)
			}()
			if updateErr == nil {
				t.Fatal("expected an explicit error for a non-Subscription renewal configuration instead of a silent no-op")
			}
			if !strings.Contains(updateErr.Error(), "can only be set when payment_type is Subscription") {
				t.Fatalf("expected the error to name the Subscription requirement, got %v", updateErr)
			}
		})
	}
}

// TestUnitAliCloudGatewayRenewalRejectedBeforeCreate pins the ordering between
// every renewal guard and the gateway create API. Apply resolves values that were
// unknown during plan, so each invalid combination must be rejected before POST
// /v1/gateways rather than leaving an untracked or charged gateway behind.
func TestUnitAliCloudGatewayRenewalRejectedBeforeCreate(t *testing.T) {
	cases := []struct {
		name    string
		raw     map[string]interface{}
		wantErr string
	}{
		{
			name: "non-subscription renewal resolved before create",
			raw: map[string]interface{}{
				"payment_type": "PayAsYouGo", "renewal_status": "AutoRenewal",
			},
			wantErr: "can only be set when payment_type is Subscription",
		},
		{
			name: "manual status with a resolved period change",
			raw: map[string]interface{}{
				"payment_type": "Subscription", "renewal_status": "ManualRenewal", "renew_period": 2, "renewal_period_unit": "Y",
			},
			wantErr: "can only be set or changed when renewal_status is AutoRenewal",
		},
		{
			name: "not-renewal status with a resolved unit change",
			raw: map[string]interface{}{
				"payment_type": "Subscription", "renewal_status": "NotRenewal", "renew_period": 1, "renewal_period_unit": "M",
			},
			wantErr: "can only be set or changed when renewal_status is AutoRenewal",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var mutex sync.Mutex
			createCalls := make([]string, 0, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/v1/gateways") {
					mutex.Lock()
					createCalls = append(createCalls, r.Method+" "+r.URL.Path)
					mutex.Unlock()
					_, _ = w.Write([]byte(`{"data":{"gatewayId":"gw-unit-create"}}`))
					return
				}
				_, _ = w.Write([]byte(`{"data":{"status":"Running"}}`))
			}))
			t.Cleanup(server.Close)
			client := newGatewayRenewalUnitTestClient(t, server)
			raw := map[string]interface{}{"gateway_name": "tf-testacc-apig-gateway"}
			for key, value := range c.raw {
				raw[key] = value
			}
			d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, raw)

			createErr := apig.ResourceGateway().Create(d, client)

			mutex.Lock()
			observed := append([]string(nil), createCalls...)
			mutex.Unlock()
			if len(observed) != 0 {
				t.Fatalf("expected rejection before the create API, got calls %v", observed)
			}
			if createErr == nil || !strings.Contains(createErr.Error(), c.wantErr) {
				t.Fatalf("expected %q, got %v", c.wantErr, createErr)
			}
		})
	}
}

// TestUnitAliCloudGatewayRenewalUnknownResolvedBeforeCreate builds a real
// unknown plan and resolves RawPlan and ResourceData before Create. RawConfig
// still carries the unknown marker, which catches a create guard that discards
// unknown values instead of reading the values apply resolved.
func TestUnitAliCloudGatewayRenewalUnknownResolvedBeforeCreate(t *testing.T) {
	cases := []struct {
		name          string
		paymentType   string
		renewalStatus string
		wantErr       string
	}{
		{name: "non-subscription renewal", paymentType: "PayAsYouGo", renewalStatus: "AutoRenewal", wantErr: "can only be set when payment_type is Subscription"},
		{name: "manual status with a period change", paymentType: "Subscription", renewalStatus: "ManualRenewal", wantErr: "can only be set or changed when renewal_status is AutoRenewal"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			createCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/v1/gateways") {
					createCalls++
				}
				_, _ = w.Write([]byte(`{"data":{"gatewayId":"gw-unit-unknown","status":"Running"}}`))
			}))
			t.Cleanup(server.Close)
			client := newGatewayRenewalUnitTestClient(t, server)
			unknownConfig := cty.ObjectVal(map[string]cty.Value{
				"gateway_name":   cty.StringVal("tf-testacc-apig-gateway"),
				"payment_type":   cty.StringVal(c.paymentType),
				"renewal_status": cty.UnknownVal(cty.String),
				"renew_period":   cty.UnknownVal(cty.Number),
			})
			resolvedPlan := cty.ObjectVal(map[string]cty.Value{
				"gateway_name":        cty.StringVal("tf-testacc-apig-gateway"),
				"payment_type":        cty.StringVal(c.paymentType),
				"renewal_status":      cty.StringVal(c.renewalStatus),
				"renew_period":        cty.NumberIntVal(2),
				"renewal_period_unit": cty.StringVal("Y"),
			})
			resource := apig.ResourceGateway()
			diff, err := resource.Diff(context.Background(), nil, &tfstate.ResourceConfig{CtyValue: unknownConfig}, client)
			if err != nil {
				t.Fatalf("build unknown plan: %v", err)
			}
			diff.RawConfig = unknownConfig
			diff.RawPlan = resolvedPlan
			d, err := schema.InternalMap(resource.Schema).Data(nil, diff)
			if err != nil {
				t.Fatalf("build resolved create data: %v", err)
			}
			if err := d.Set("gateway_name", "tf-testacc-apig-gateway"); err != nil {
				t.Fatalf("resolve gateway_name for Create: %v", err)
			}
			if err := d.Set("payment_type", c.paymentType); err != nil {
				t.Fatalf("resolve payment_type for Create: %v", err)
			}
			if err := d.Set("renewal_status", c.renewalStatus); err != nil {
				t.Fatalf("resolve renewal_status for Create: %v", err)
			}
			if err := d.Set("renew_period", 2); err != nil {
				t.Fatalf("resolve renew_period for Create: %v", err)
			}
			if err := d.Set("renewal_period_unit", "Y"); err != nil {
				t.Fatalf("resolve renewal_period_unit for Create: %v", err)
			}

			createErr := resource.Create(d, client)

			if createCalls != 0 {
				t.Fatalf("expected no gateway create request, got %d", createCalls)
			}
			if createErr == nil || !strings.Contains(createErr.Error(), c.wantErr) {
				t.Fatalf("expected %q, got %v", c.wantErr, createErr)
			}
		})
	}
}

// TestUnitAliCloudGatewaySetRenewalRequest captures the serialized BssOpenApi
// SetRenewal request through the public Update, so the renewal attributes are
// proven to reach the wire under the documented parameter names and not only to
// exist in the request map.
func TestUnitAliCloudGatewaySetRenewalRequest(t *testing.T) {
	const gatewayID = "gw-unit-set-renewal"
	var mutex sync.Mutex
	setRenewalRequests := make([]map[string]string, 0, 1)
	apigWriteCalls := make([]string, 0, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "/gateways/") {
			if r.Method != http.MethodGet {
				mutex.Lock()
				apigWriteCalls = append(apigWriteCalls, r.Method+" "+r.URL.Path)
				mutex.Unlock()
			}
			_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("unexpected BssOpenApi request: %v", err)
			return
		}
		if r.Form.Get("Action") == "SetRenewal" || r.Form.Get("RenewalStatus") != "" {
			captured := make(map[string]string)
			for _, key := range []string{"InstanceIDs", "RenewalStatus", "RenewalPeriod", "RenewalPeriodUnit", "ProductCode", "SubscriptionType"} {
				captured[key] = r.Form.Get(key)
			}
			mutex.Lock()
			setRenewalRequests = append(setRenewalRequests, captured)
			mutex.Unlock()
			_, _ = w.Write([]byte(`{"Success":true,"Code":"Success"}`))
			return
		}
		// QueryAvailableInstances reports the requested settings so the convergence
		// wait finishes on its first poll.
		_, _ = w.Write([]byte(`{"Success":true,"Data":{"TotalCount":1,"InstanceList":[{"InstanceID":"` + gatewayID + `","RenewStatus":"AutoRenewal","RenewalDuration":2,"RenewalDurationUnit":"M"}]}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	res := apig.ResourceGateway()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        2,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	if err := res.Update(d, client); err != nil {
		t.Fatalf("expected the Subscription renewal update to succeed, got %v", err)
	}

	mutex.Lock()
	defer mutex.Unlock()
	if len(setRenewalRequests) != 1 {
		t.Fatalf("expected exactly one SetRenewal request, got %d (%v)", len(setRenewalRequests), setRenewalRequests)
	}
	expected := map[string]string{
		"InstanceIDs":       gatewayID,
		"RenewalStatus":     "AutoRenewal",
		"RenewalPeriod":     "2",
		"RenewalPeriodUnit": "M",
		"ProductCode":       "apigateway",
		"SubscriptionType":  "Subscription",
	}
	for key, value := range expected {
		if got := setRenewalRequests[0][key]; got != value {
			t.Fatalf("expected the serialized SetRenewal %s to be %q, got %q (request=%v)", key, value, got, setRenewalRequests[0])
		}
	}
	if len(apigWriteCalls) != 0 {
		t.Fatalf("expected the renewal path not to issue APIG write calls, got %v", apigWriteCalls)
	}
}

// TestUnitAliCloudGatewayRenewalPayAsYouGoGuard keeps the explicit rejection
// and the untouched gateway apart: the same PayAsYouGo gateway is accepted when no
// renewal attribute changes and fails without a write when one does.
func TestUnitAliCloudGatewayRenewalPayAsYouGoGuard(t *testing.T) {
	var mutex sync.Mutex
	apigWriteCalls := make([]string, 0, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			mutex.Lock()
			apigWriteCalls = append(apigWriteCalls, r.Method+" "+r.URL.Path)
			mutex.Unlock()
		}
		_, _ = w.Write([]byte(`{"data":{"chargeType":"POSTPAY"}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	t.Run("a renewal change is rejected without a write", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"gateway_name":        "tf-testacc-apig-gateway",
			"payment_type":        "PayAsYouGo",
			"renewal_status":      "AutoRenewal",
			"renew_period":        1,
			"renewal_period_unit": "M",
		})
		d.SetId("gw-unit-pay-as-you-go")

		err := apig.SetGatewayRenewalForTest(d, client, time.Now().Add(time.Minute))
		if err == nil {
			t.Fatal("expected an explicit error for a renewal change on a PayAsYouGo gateway instead of a silent no-op")
		}
		if !strings.Contains(err.Error(), "can only be managed for Subscription gateways") {
			t.Fatalf("expected the error to name the Subscription requirement, got %v", err)
		}
		mutex.Lock()
		defer mutex.Unlock()
		if len(apigWriteCalls) != 0 {
			t.Fatalf("expected the rejection to happen before any write API, got %v", apigWriteCalls)
		}
	})

	t.Run("a gateway without a renewal change is left alone", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"gateway_name": "tf-testacc-apig-gateway",
			"payment_type": "PayAsYouGo",
		})
		d.SetId("gw-unit-pay-as-you-go-plain")

		if err := apig.SetGatewayRenewalForTest(d, client, time.Now().Add(time.Minute)); err != nil {
			t.Fatalf("expected a PayAsYouGo gateway without renewal attributes to be accepted, got %v", err)
		}
	})
}

// TestUnitAliCloudGatewayAutoRenewalCompanionPlanGuard pins the plan-time
// companion requirement: AutoRenewal without the period pair is rejected once the
// values are known, ManualRenewal/NotRenewal need no period, and an unknown value is
// deferred to the create and update guards that run on the apply values.
func TestUnitAliCloudGatewayAutoRenewalCompanionPlanGuard(t *testing.T) {
	config := func(renewPeriod, renewalPeriodUnit, renewalStatus cty.Value) cty.Value {
		return cty.ObjectVal(map[string]cty.Value{
			"renew_period":        renewPeriod,
			"renewal_period_unit": renewalPeriodUnit,
			"renewal_status":      renewalStatus,
		})
	}
	cases := []struct {
		name      string
		rawConfig cty.Value
		wantErr   string
	}{
		{name: "absent raw config", rawConfig: cty.NilVal},
		{name: "no renewal status", rawConfig: config(cty.NullVal(cty.Number), cty.NullVal(cty.String), cty.NullVal(cty.String))},
		{name: "auto renewal with the period pair", rawConfig: config(cty.NumberIntVal(1), cty.StringVal("M"), cty.StringVal("AutoRenewal"))},
		{name: "auto renewal without renew_period", rawConfig: config(cty.NullVal(cty.Number), cty.StringVal("M"), cty.StringVal("AutoRenewal")), wantErr: "attribute 'renew_period' is required when 'renewal_status' is AutoRenewal"},
		{name: "auto renewal without renewal_period_unit", rawConfig: config(cty.NumberIntVal(2), cty.NullVal(cty.String), cty.StringVal("AutoRenewal")), wantErr: "attribute 'renewal_period_unit' is required when 'renewal_status' is AutoRenewal"},
		{name: "manual renewal without a period", rawConfig: config(cty.NullVal(cty.Number), cty.NullVal(cty.String), cty.StringVal("ManualRenewal"))},
		{name: "not renewal without a period", rawConfig: config(cty.NullVal(cty.Number), cty.NullVal(cty.String), cty.StringVal("NotRenewal"))},
		{name: "unknown period is deferred", rawConfig: config(cty.UnknownVal(cty.Number), cty.StringVal("M"), cty.StringVal("AutoRenewal"))},
		{name: "unknown status is deferred", rawConfig: config(cty.NumberIntVal(1), cty.StringVal("M"), cty.UnknownVal(cty.String))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := apig.CheckGatewayRenewalCompanionInRawForTest(c.rawConfig)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no plan-time rejection, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected the plan-time rejection %q, got no error", c.wantErr)
			}
			if err.Error() != c.wantErr {
				t.Fatalf("expected the plan-time rejection %q, got %q", c.wantErr, err.Error())
			}
		})
	}
}

// TestUnitAliCloudGatewayAutoRenewalCompanionRejectedBeforeCreate drives the
// public Create for the apply-known case that the plan guard cannot reject: an
// AutoRenewal Subscription configuration missing one companion field must fail
// before POST /v1/gateways, otherwise the failed apply leaves a paid gateway that
// Terraform never records.
func TestUnitAliCloudGatewayAutoRenewalCompanionRejectedBeforeCreate(t *testing.T) {
	var mutex sync.Mutex
	createCalls := make([]string, 0, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/v1/gateways") {
			mutex.Lock()
			createCalls = append(createCalls, r.Method+" "+r.URL.Path)
			mutex.Unlock()
			_, _ = w.Write([]byte(`{"data":{"gatewayId":"gw-unit-companion"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"status":"Running"}}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	cases := []struct {
		name   string
		config map[string]interface{}
		want   string
	}{
		{
			name:   "missing renew_period",
			config: map[string]interface{}{"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renewal_period_unit": "M"},
			want:   "attribute 'renew_period' is required",
		},
		{
			name:   "missing renewal_period_unit",
			config: map[string]interface{}{"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renew_period": 1},
			want:   "attribute 'renewal_period_unit' is required",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := map[string]interface{}{"gateway_name": "tf-testacc-apig-gateway"}
			for key, value := range c.config {
				raw[key] = value
			}
			d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, raw)

			createErr := apig.ResourceGateway().Create(d, client)

			if createErr == nil {
				t.Fatal("expected an explicit companion-attribute error instead of a created gateway")
			}
			if !strings.Contains(createErr.Error(), c.want) {
				t.Fatalf("expected the error to contain %q, got %v", c.want, createErr)
			}
			mutex.Lock()
			observed := append([]string(nil), createCalls...)
			mutex.Unlock()
			if len(observed) != 0 {
				t.Fatalf("expected the companion rejection before the create API, but the gateway create was issued: %v", observed)
			}
		})
	}
}

// TestUnitAliCloudGatewayAutoRenewalCompanionRejectedBeforeUpdate drives the
// public Update with a nil client: reaching any API would panic, so the returned
// error proves the companion rejection happens before the first write of an update
// that changes a renewal attribute.
func TestUnitAliCloudGatewayAutoRenewalCompanionRejectedBeforeUpdate(t *testing.T) {
	cases := []struct {
		name   string
		config map[string]interface{}
		want   string
	}{
		{
			name:   "missing renew_period",
			config: map[string]interface{}{"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renewal_period_unit": "M"},
			want:   "attribute 'renew_period' is required",
		},
		{
			name:   "missing renewal_period_unit",
			config: map[string]interface{}{"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renew_period": 1},
			want:   "attribute 'renewal_period_unit' is required",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			raw := map[string]interface{}{"gateway_name": "tf-testacc-apig-gateway"}
			for key, value := range c.config {
				raw[key] = value
			}
			d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, raw)
			d.SetId("gw-unit-companion-update")

			var updateErr error
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						t.Fatalf("expected the companion rejection before any API call, but the update reached the client: %v", recovered)
					}
				}()
				updateErr = apig.ResourceGateway().Update(d, nil)
			}()
			if updateErr == nil {
				t.Fatal("expected an explicit companion-attribute error instead of a partial update")
			}
			if !strings.Contains(updateErr.Error(), c.want) {
				t.Fatalf("expected the error to contain %q, got %v", c.want, updateErr)
			}
		})
	}
}

// TestUnitAliCloudGatewaySetRenewalInternationalFallback drives the SetRenewal
// retry policy with a BssOpenApi call that answers NotApplicable on every endpoint.
// The domestic attempt may switch to the international endpoint once; the second
// NotApplicable is final, so exactly two requests are issued instead of replaying
// against the same endpoint until the update budget is gone.
func TestUnitAliCloudGatewaySetRenewalInternationalFallback(t *testing.T) {
	const gatewayID = "gw-unit-set-renewal-intl"
	var mutex sync.Mutex
	endpoints := make([]string, 0, 2)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "/gateways/") {
			_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
			return
		}
		t.Errorf("the injected SetRenewal call must not reach the fixture, got %s %s", r.Method, r.URL.Path)
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"payment_type":        "Subscription",
		"renewal_status":      "AutoRenewal",
		"renew_period":        1,
		"renewal_period_unit": "M",
	})
	d.SetId(gatewayID)

	err := apig.SetGatewayRenewalWithPostForTest(d, client, time.Now().Add(time.Minute), time.Time{}, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		mutex.Lock()
		endpoints = append(endpoints, endpoint)
		mutex.Unlock()
		return nil, newGatewayNotApplicableError()
	})

	mutex.Lock()
	observed := append([]string(nil), endpoints...)
	mutex.Unlock()
	if len(observed) != 2 {
		t.Fatalf("expected exactly two SetRenewal requests, the domestic one and one international attempt, got %d (%v)", len(observed), observed)
	}
	if observed[0] != "" {
		t.Fatalf("expected the first SetRenewal request to use the default endpoint, got %q", observed[0])
	}
	if observed[1] != config.BssOpenAPIEndpointInternational {
		t.Fatalf("expected the second SetRenewal request to use the international endpoint, got %q", observed[1])
	}
	if err == nil {
		t.Fatal("expected the NotApplicable error to be returned instead of a converged renewal")
	}
	if !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
		t.Fatalf("expected the NotApplicable error to be preserved, got %v", err)
	}
}

func TestUnitAliCloudGatewayBssTransportErrorSemantics(t *testing.T) {
	t.Run("HTTP 200 business error is an immediate SDK error", func(t *testing.T) {
		setCalls := 0
		queryCalls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasPrefix(r.URL.Path, "/v1/gateways/") {
				_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse Bss form: %v", err)
				return
			}
			switch r.Form.Get("Action") {
			case "SetRenewal":
				setCalls++
				_, _ = w.Write([]byte(`{"Code":"Forbidden.RAM","Success":false,"Message":"denied accessKeyId=unit-secret"}`))
			case "QueryAvailableInstances":
				queryCalls++
				_, _ = w.Write([]byte(`{"Code":"Success","Success":true,"Data":{"TotalCount":1,"InstanceList":[{"InstanceID":"gw-unit-business-error"}]}}`))
			}
		}))
		t.Cleanup(server.Close)
		client := newGatewayRenewalUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renew_period": 1, "renewal_period_unit": "M",
		})
		d.SetId("gw-unit-business-error")
		err := apig.SetGatewayRenewalForTest(d, client, time.Now().Add(time.Second))
		var sdkErr *tea.SDKError
		if !errors.As(apig.GatewayRenewalErrorCauseForTest(err), &sdkErr) {
			t.Fatalf("expected an SDK business error, got %T %v", err, err)
		}
		if tea.StringValue(sdkErr.Code) != "Forbidden.RAM" || tea.IntValue(sdkErr.StatusCode) != 200 {
			t.Fatalf("unexpected business error: %v", sdkErr)
		}
		if strings.Contains(err.Error(), "unit-secret") {
			t.Fatalf("expected the business message to be redacted, got %v", err)
		}
		if setCalls != 1 || queryCalls != 0 {
			t.Fatalf("expected one rejected SetRenewal and no convergence query, got %d and %d", setCalls, queryCalls)
		}
	})

	t.Run("HTTP 200 query business error stops convergence", func(t *testing.T) {
		setCalls := 0
		queryCalls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasPrefix(r.URL.Path, "/v1/gateways/") {
				_, _ = w.Write([]byte(`{"data":{"chargeType":"PREPAY"}}`))
				return
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse Bss form: %v", err)
				return
			}
			switch r.Form.Get("Action") {
			case "SetRenewal":
				setCalls++
				_, _ = w.Write([]byte(`{"Code":"Success","Success":true}`))
			case "QueryAvailableInstances":
				queryCalls++
				_, _ = w.Write([]byte(`{"Code":"Forbidden.RAM","Success":false,"Message":"denied"}`))
			}
		}))
		t.Cleanup(server.Close)
		client := newGatewayRenewalUnitTestClient(t, server)
		d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
			"payment_type": "Subscription", "renewal_status": "AutoRenewal", "renew_period": 1, "renewal_period_unit": "M",
		})
		d.SetId("gw-unit-query-business-error")
		err := apig.SetGatewayRenewalForTest(d, client, time.Now().Add(time.Second))
		var complexErr *errs.ComplexError
		if !errors.As(apig.GatewayRenewalErrorCauseForTest(err), &complexErr) {
			t.Fatalf("expected the wrapped query business error, got %T %v", err, err)
		}
		var sdkErr *tea.SDKError
		if !errors.As(apig.GatewayRenewalErrorCauseForTest(complexErr), &sdkErr) {
			t.Fatalf("expected the query SDK business error, got %T %v", err, err)
		}
		if tea.StringValue(sdkErr.Code) != "Forbidden.RAM" || tea.IntValue(sdkErr.StatusCode) != 200 {
			t.Fatalf("unexpected query business error: %v", sdkErr)
		}
		if strings.Contains(err.Error(), "timeout waiting") {
			t.Fatalf("expected the terminal query error instead of a convergence timeout, got %v", err)
		}
		if setCalls != 1 || queryCalls != 1 {
			t.Fatalf("expected one SetRenewal and one terminal query, got %d and %d", setCalls, queryCalls)
		}
	})

	t.Run("undecodable 5xx is retried", func(t *testing.T) {
		queryCalls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			queryCalls++
			if queryCalls == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte("upstream unavailable"))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Code":"Success","Success":true,"Data":{"TotalCount":1,"InstanceList":[{"InstanceID":"gw-unit-retry-5xx"}]}}`))
		}))
		t.Cleanup(server.Close)
		client := newGatewayRenewalUnitTestClient(t, server)
		service := apig.NewService(client)
		object, err := service.DescribeGatewayQueryAvailableInstancesByID("gw-unit-retry-5xx", 5*time.Second)
		if err != nil {
			t.Fatalf("expected the transient 5xx to be retried, got %v", err)
		}
		if queryCalls != 2 {
			t.Fatalf("expected two queries, got %d", queryCalls)
		}
		if object["InstanceID"] != "gw-unit-retry-5xx" {
			t.Fatalf("unexpected instance: %v", object)
		}
	})
}

// TestUnitAliCloudGatewayRenewalQueryRetriesSystemBusy pins the request-side
// classification of the CRM-marked transient busy code: the SDK error arrives
// with HTTP 400, so only the explicit code branch keeps the lookup retrying
// within its budget instead of failing on the first answer.
func TestUnitAliCloudGatewayRenewalQueryRetriesSystemBusy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
	}))
	t.Cleanup(server.Close)
	service := apig.NewService(newGatewayRenewalUnitTestClient(t, server))

	calls := 0
	object, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, "gw-unit-system-busy", 10*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return nil, newGatewaySystemBusyError()
		}
		return map[string]interface{}{"Data": map[string]interface{}{"TotalCount": 1, "InstanceList": []interface{}{
			map[string]interface{}{"InstanceID": "gw-unit-system-busy", "RenewStatus": "AutoRenewal", "RenewalDuration": "2", "RenewalDurationUnit": "M"},
		}}}, nil
	})
	if err != nil {
		t.Fatalf("expected the SystemBusy answer to be retried, got %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected two queries, got %d", calls)
	}
	if object["RenewStatus"] != "AutoRenewal" {
		t.Fatalf("unexpected instance: %v", object)
	}
}

// TestUnitAliCloudGatewayQueryAvailableInstancesInternationalFallback proves the
// same rule on the read path: when both endpoints answer NotApplicable the lookup
// issues exactly two requests and returns the original error instead of retrying the
// international endpoint until the budget is consumed.
func TestUnitAliCloudGatewayQueryAvailableInstancesInternationalFallback(t *testing.T) {
	var mutex sync.Mutex
	endpoints := make([]string, 0, 2)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the injected QueryAvailableInstances call must not reach the fixture, got %s %s", r.Method, r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClient(t, server)
	service := apig.NewService(client)

	_, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, "gw-unit-query-intl", 5*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		mutex.Lock()
		endpoints = append(endpoints, endpoint)
		mutex.Unlock()
		return nil, newGatewayNotApplicableError()
	})

	mutex.Lock()
	observed := append([]string(nil), endpoints...)
	mutex.Unlock()
	if len(observed) != 2 {
		t.Fatalf("expected exactly two QueryAvailableInstances requests, the domestic one and one international attempt, got %d (%v)", len(observed), observed)
	}
	if observed[0] != "" {
		t.Fatalf("expected the first QueryAvailableInstances request to use the default endpoint, got %q", observed[0])
	}
	if observed[1] != config.BssOpenAPIEndpointInternational {
		t.Fatalf("expected the second QueryAvailableInstances request to use the international endpoint, got %q", observed[1])
	}
	if err == nil {
		t.Fatal("expected the NotApplicable error to be returned instead of an instance")
	}
	if !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
		t.Fatalf("expected the NotApplicable error to be preserved, got %v", err)
	}
}

// TestUnitAliCloudGatewayQueryAvailableInstancesInternationalAccountNotSwitched
// covers the other side of the fallback: an international account has no second
// endpoint to try, so a NotApplicable is returned after a single request.
func TestUnitAliCloudGatewayQueryAvailableInstancesInternationalAccountNotSwitched(t *testing.T) {
	var mutex sync.Mutex
	endpoints := make([]string, 0, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the injected QueryAvailableInstances call must not reach the fixture, got %s %s", r.Method, r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	client := newGatewayRenewalUnitTestClientWithAccountType(t, server, "International")
	service := apig.NewService(client)

	_, err := apig.DescribeGatewayQueryAvailableInstancesByIDWithPostForTest(service, "gw-unit-query-intl-account", 5*time.Second, func(ctx context.Context, endpoint string, request map[string]interface{}) (map[string]interface{}, error) {
		mutex.Lock()
		endpoints = append(endpoints, endpoint)
		mutex.Unlock()
		return nil, newGatewayNotApplicableError()
	})

	mutex.Lock()
	observed := append([]string(nil), endpoints...)
	mutex.Unlock()
	if len(observed) != 1 {
		t.Fatalf("expected a single QueryAvailableInstances request for an international account, got %d (%v)", len(observed), observed)
	}
	if observed[0] != "" {
		t.Fatalf("expected the international account request to stay on the default endpoint, got %q", observed[0])
	}
	if err == nil {
		t.Fatal("expected the NotApplicable error to be returned instead of an instance")
	}
	if !errs.IsExpectedErrors(err, []string{"NotApplicable"}) {
		t.Fatalf("expected the NotApplicable error to be preserved, got %v", err)
	}
}

func newGatewayNotApplicableError() error {
	return &tea.SDKError{
		Code:       tea.String("NotApplicable"),
		Message:    tea.String("The specified product is not applicable for this account."),
		Data:       tea.String(""),
		StatusCode: tea.Int(400),
	}
}

// newGatewayForbiddenError stands in for a terminal BssOpenApi answer such as a
// missing RAM permission or an invalid parameter: the retry policy gives up on it
// immediately, so the convergence wait must not replay it.
func newGatewayForbiddenError() error {
	return &tea.SDKError{
		Code:       tea.String("Forbidden.RAM"),
		Message:    tea.String("User is not authorized to operate on the specified resource."),
		Data:       tea.String(""),
		StatusCode: tea.Int(403),
	}
}

// newGatewayServiceUnavailableError stands in for a transient BssOpenApi answer:
// retrying is the point of the wait, so the convergence must not classify it as
// final.
func newGatewayServiceUnavailableError() error {
	return &tea.SDKError{
		Code:       tea.String("ServiceUnavailable"),
		Message:    tea.String("The request has failed due to a temporary failure of the server."),
		Data:       tea.String(""),
		StatusCode: tea.Int(503),
	}
}

// newGatewayInvalidParameterBusinessError matches the HTTP 200 SDKError shape
// produced by the BssOpenApi transport for a terminal parameter rejection.
func newGatewayInvalidParameterBusinessError() error {
	return &tea.SDKError{
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("The specified parameter is invalid."),
		Data:       tea.String(""),
		StatusCode: tea.Int(200),
	}
}

// newGatewaySystemBusyError matches the BssOpenApi shape of the CRM-marked
// transient busy code: the SDK error arrives with HTTP 400, so neither the
// shared transport-status classes nor the transport 4xx terminal check
// classifies it as retryable on its own; the renewal policies add the busy
// codes as RetryClassCustom instead.
func newGatewaySystemBusyError() error {
	return &tea.SDKError{
		Code:       tea.String("SystemBusyError"),
		Message:    tea.String("The server is busy; please try again later."),
		Data:       tea.String(""),
		StatusCode: tea.Int(400),
	}
}

// newGatewayInstanceMissingError stands in for a BssOpenApi answer that reports
// the billed instance as absent: the billing record of a gateway that exists
// already can take a while to become visible, so the answer must be retried
// within the caller's budget instead of failing the renewal operation.
func newGatewayInstanceMissingError() error {
	return &tea.SDKError{
		Code:       tea.String("NotFound.GatewayNotFound"),
		Message:    tea.String("The specified instance is not found."),
		Data:       tea.String(""),
		StatusCode: tea.Int(404),
	}
}

// newGatewayInstanceMissingInvalidParameterError matches the BssOpenApi answer
// that spells the missing billing record out under the InvalidParameter code
// ("The InstanceIDs you provided do not have unreleased resources.", a sibling
// of the observed "without unreleased resources."): a plain InvalidParameter
// is a request defect, so only this wording counts as a retried instance
// absence.
func newGatewayInstanceMissingInvalidParameterError() error {
	return &tea.SDKError{
		Code:       tea.String("InvalidParameter"),
		Message:    tea.String("The InstanceIDs you provided do not have unreleased resources."),
		Data:       tea.String(""),
		StatusCode: tea.Int(200),
	}
}

// newGatewayRpcRejectedError matches the shared client's answer for a signed RPC
// that was explicitly rejected (for example a 3xx redirect the signed request
// must not follow): ErrRpcRejectedResponse is wrapped with the transport status.
// The rejection is permanent, so the convergence wait must stop on it instead of
// replaying the query until the write budget is spent.
func newGatewayRpcRejectedError() error {
	return fmt.Errorf("%w: status 302: the request was redirected", tfclient.ErrRpcRejectedResponse)
}

// newGatewayUnreadableResponseError stands in for a response whose body could
// not be decoded: an undecodable 4xx is an explicit rejection that ends the
// wait, while the 5xx variant stays retryable inside the domain policy.
func newGatewayUnreadableResponseError(statusCode int) error {
	return &tfclient.UnreadableResponseError{StatusCode: statusCode}
}

// newGatewayInstanceStatusError matches the BssOpenApi answer of SetRenewal
// while the billed instance is still in an initial state (Creating/Releasing):
// HTTP 400 ResourceStatusError is a waiting condition for the write, not a
// terminal failure.
func newGatewayInstanceStatusError() error {
	return &tea.SDKError{
		Code:       tea.String("ResourceStatusError"),
		Message:    tea.String("The instance is in a state that does not support the operation."),
		Data:       tea.String(""),
		StatusCode: tea.Int(400),
	}
}

func newGatewayRenewalUnitTestClient(t *testing.T, server *httptest.Server) *tfclient.AliyunClient {
	return newGatewayRenewalUnitTestClientWithAccountType(t, server, "test")
}

func newGatewayRenewalUnitTestClientWithAccountType(t *testing.T, server *httptest.Server, accountType string) *tfclient.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := new(sync.Map)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: accountType, Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	endpoints.Store("apig", endpoint)
	endpoints.Store("bssopenapi", endpoint)
	return client
}

// TestUnitAliCloudGatewayLogConfigPhaseBindsSharedWriteDeadline pins the
// rule: the log_config write phase must run on the
// writeDeadline the update reserved instead of restarting a private
// full-timeout window, so a slow feature PUT fails the phase at the shared
// budget instead of letting the later renewal/tag writes and the final read
// proceed on an already expired deadline.
func TestUnitAliCloudGatewayLogConfigPhaseBindsSharedWriteDeadline(t *testing.T) {
	const gatewayID = "gw-unit-log-config-budget"
	putCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/gateways/" + gatewayID + "/gateway-features":
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[{"definition":{"name":"log-config"},"value":"{\"enable\":false}"}]}}`))
		case "PUT /v1/gateways/" + gatewayID + "/gateway-features/log-config":
			putCalls++
			time.Sleep(300 * time.Millisecond)
			_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
		}
	}))
	t.Cleanup(server.Close)
	client := newGatewayRenewalUnitTestClient(t, server)

	d := schema.TestResourceDataRaw(t, apig.ResourceGateway().Schema, map[string]interface{}{
		"log_config": []interface{}{
			map[string]interface{}{
				"sls": []interface{}{
					map[string]interface{}{"enable": true, "project_name": "unit-project"},
				},
			},
		},
	})
	d.SetId(gatewayID)

	start := time.Now()
	writeDeadline := start.Add(80 * time.Millisecond)
	err := apig.UpdateGatewayLogConfigForTest(d, apig.NewService(client), writeDeadline)
	if err == nil {
		t.Fatal("expected the log_config phase to fail at the shared write deadline")
	}
	if putCalls > 1 {
		t.Fatalf("expected at most one feature PUT attempt, got %d", putCalls)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("expected the phase to stop at the shared budget instead of a private window, took %s", elapsed)
	}
}

// TestUnitApigRetryCallSkipsWriteWhenBudgetExhausted pins the retry
// budget rule: the shared retry entry the update write loops (SetResourceTags
// RoaDelete/RoaPost, gateway rename and move-resource-group) route through
// must not issue the write request when the shared writeDeadline is already
// exhausted, because RetryContext can race its expired timer with the first
// attempt and the SDK transports do not carry the context to cancel an issued
// request.
func TestUnitApigRetryCallSkipsWriteWhenBudgetExhausted(t *testing.T) {
	deadline := time.Now().Add(50 * time.Millisecond)

	// A healthy budget still issues the write exactly once, so the guard does
	// not block the normal path.
	calls := 0
	healthyCtx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	_, err := apig.ApigRetryCallForTest(healthyCtx, deadline, func() (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{"code": "Ok"}, nil
	})
	if err != nil {
		t.Fatalf("expected the healthy-budget write to succeed, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected exactly one issued write on a healthy budget, got %d", calls)
	}

	// An exhausted deadline skips the write before it is sent.
	calls = 0
	_, err = apig.ApigRetryCallForTest(context.Background(), deadline.Add(-time.Minute), func() (map[string]interface{}, error) {
		calls++
		return nil, nil
	})
	if err == nil {
		t.Fatal("expected the exhausted-budget write to fail instead of being issued")
	}
	if calls != 0 {
		t.Fatalf("expected no issued write after deadline exhaustion, got %d", calls)
	}

	// A cancelled context skips the write even when the deadline has not
	// passed yet.
	calls = 0
	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = apig.ApigRetryCallForTest(cancelledCtx, deadline, func() (map[string]interface{}, error) {
		calls++
		return nil, nil
	})
	if err == nil {
		t.Fatal("expected the cancelled-context write to fail instead of being issued")
	}
	if calls != 0 {
		t.Fatalf("expected no issued write on a cancelled context, got %d", calls)
	}
}

// TestAccAliCloudApigGateway_networkAccessEndpointSecurityGroup covers the
// multi-tenant PrivateLink endpoint security group: a private entry without
// endpoint_security_group_id is rejected by the service without leaving a
// gateway in state; a dual entry with a user-managed security group is created,
// imported and updated in place to the public entry (no security group sent)
// and back to a dual entry with another security group.
func TestAccAliCloudApigGateway_networkAccessEndpointSecurityGroup(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudApigGatewayNetworkAccessMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeApigGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sapignetwork%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudApigGatewayNetworkAccessDependence)

	var gatewayId string
	workingDir := t.TempDir()
	gatewayStateDetached := false
	deleteDetachedGateway := func() error {
		if !gatewayStateDetached || gatewayId == "" {
			return nil
		}
		gatewayResource := apig.ResourceGateway()
		gatewayData := gatewayResource.Data(nil)
		gatewayData.SetId(gatewayId)
		if err := gatewayData.Set("payment_type", "PayAsYouGo"); err != nil {
			return fmt.Errorf("set payment_type for APIG Gateway %s cleanup: %w", gatewayId, err)
		}
		if err := gatewayResource.Delete(gatewayData, acctest.Provider.Meta()); err != nil {
			return fmt.Errorf("delete APIG Gateway %s before dependency destroy: %w", gatewayId, err)
		}
		gatewayStateDetached = false
		return nil
	}
	t.Cleanup(func() {
		if err := deleteDetachedGateway(); err != nil {
			t.Errorf("%s", err)
		}
	})
	checkGatewayNotReplaced := func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", resourceId)
		}
		if gatewayId == "" {
			gatewayId = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != gatewayId {
			return fmt.Errorf("gateway was replaced: id changed from %s to %s", gatewayId, rs.Primary.ID)
		}
		return nil
	}
	checkNetworkAccess := func(wantType, wantSecurityGroupAttr string, expectOperation bool) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[resourceId]
			if !ok {
				return fmt.Errorf("resource %s not found in state", resourceId)
			}
			service := apig.NewService(acctest.Provider.Meta().(*tfclient.AliyunClient))
			object, err := service.DescribeApigGateway(rs.Primary.ID)
			if err != nil {
				return fmt.Errorf("DescribeApigGateway(%s): %s", rs.Primary.ID, err)
			}
			networkAccessConfig, _ := object["networkAccessConfig"].(map[string]interface{})
			effectiveType, _ := networkAccessConfig["type"].(string)
			if expectOperation {
				operation, _ := object["networkAccessOperation"].(map[string]interface{})
				if operation == nil {
					return fmt.Errorf("GetGateway reported no networkAccessOperation for gateway %s", rs.Primary.ID)
				}
				if status := fmt.Sprint(operation["status"]); status != "Succeeded" {
					return fmt.Errorf("networkAccessOperation.status = %q, want Succeeded", status)
				}
				effectiveType, _ = operation["effectiveNetworkAccessType"].(string)
				if effectiveType == "" {
					effectiveType, _ = networkAccessConfig["type"].(string)
				}
			}
			if effectiveType != wantType {
				return fmt.Errorf("effective network access type = %q, want %q", effectiveType, wantType)
			}
			if wantSecurityGroupAttr == "" {
				return nil
			}
			securityGroup, ok := s.RootModule().Resources[wantSecurityGroupAttr]
			if !ok {
				return fmt.Errorf("resource %s not found in state", wantSecurityGroupAttr)
			}
			if got, _ := networkAccessConfig["endpointSecurityGroupId"].(string); got != securityGroup.Primary.ID {
				return fmt.Errorf("networkAccessConfig.endpointSecurityGroupId = %q, want %q", got, securityGroup.Primary.ID)
			}
			return nil
		}
	}
	importStep := func() resource.TestStep {
		return resource.TestStep{
			ResourceName:            resourceId,
			ImportState:             true,
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"zone_config"},
			ImportStatePersist:      true,
			ImportStateIdFunc: func(state *terraform.State) (string, error) {
				gatewayState, ok := state.RootModule().Resources[resourceId]
				if !ok || gatewayState.Primary == nil || gatewayState.Primary.ID == "" {
					return "", fmt.Errorf("APIG Gateway %s is missing from the pre-import state", resourceId)
				}
				gatewayId = gatewayState.Primary.ID
				if err := testAccRemoveApigGatewayFromState(workingDir); err != nil {
					return "", err
				}
				gatewayStateDetached = true
				return gatewayId, nil
			},
			ImportStateCheck: func([]*terraform.InstanceState) error {
				gatewayStateDetached = false
				return nil
			},
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		WorkingDir:               workingDir,
		ErrorCheck: func(err error) error {
			if err == nil {
				return nil
			}
			if cleanupErr := deleteDetachedGateway(); cleanupErr != nil {
				return fmt.Errorf("%w; delete detached APIG Gateway %s failed: %s", err, gatewayId, cleanupErr)
			}
			return err
		},
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"gateway_name":    name,
					"gateway_edition": "MultiTenantServerless",
					"gateway_type":    "AI",
					"spec":            "aigw.serverless.v2.enterprise",
					"payment_type":    "PayAsYouGo",
					"vpc": []map[string]interface{}{
						{"vpc_id": "${alicloud_vpc.default.id}"},
					},
					"zone_config": []map[string]interface{}{
						{"select_option": "Manual"},
					},
					"zones": []map[string]interface{}{
						{"vswitch_id": "${alicloud_vswitch.j.id}", "zone_id": "cn-hangzhou-j"},
						{"vswitch_id": "${alicloud_vswitch.k.id}", "zone_id": "cn-hangzhou-k"},
					},
					"network_access_config": []map[string]interface{}{
						{"type": "Intranet"},
					},
				}),
				ExpectError: regexp.MustCompile(`(?i)(endpointSecurityGroupId|endpoint security group)`),
			},
			{
				// The rejected create must leave no gateway in state: the valid
				// configuration still starts from a create plan.
				Config: testAccConfig(map[string]interface{}{
					"network_access_config": []map[string]interface{}{
						{"type": "InternetAndIntranet", "endpoint_security_group_id": "${alicloud_security_group.default.id}"},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"gateway_name":                 name,
						"gateway_edition":              "MultiTenantServerless",
						"gateway_type":                 "AI",
						"network_access_config.#":      "1",
						"network_access_config.0.type": "InternetAndIntranet",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "network_access_config.0.endpoint_security_group_id", "alicloud_security_group.default", "id"),
					checkGatewayNotReplaced,
					checkNetworkAccess("InternetAndIntranet", "alicloud_security_group.default", false),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"network_access_config": []map[string]interface{}{
						{"type": "Internet", "endpoint_security_group_id": ""},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_access_config.0.type": "Internet",
					}),
					resource.TestCheckResourceAttr(resourceId, "network_access_config.0.endpoint_security_group_id", ""),
					checkGatewayNotReplaced,
					checkNetworkAccess("Internet", "", true),
				),
			},
			importStep(),
			{
				Config: testAccConfig(map[string]interface{}{
					"network_access_config": []map[string]interface{}{
						{"type": "InternetAndIntranet", "endpoint_security_group_id": "${alicloud_security_group.second.id}"},
					},
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"network_access_config.0.type": "InternetAndIntranet",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "network_access_config.0.endpoint_security_group_id", "alicloud_security_group.second", "id"),
					checkGatewayNotReplaced,
					checkNetworkAccess("InternetAndIntranet", "alicloud_security_group.second", true),
				),
			},
			importStep(),
		},
	})
}

var AliCloudApigGatewayNetworkAccessMap = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AliCloudApigGatewayNetworkAccessDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
    vpc_name   = "${var.name}-vpc"
    cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "j" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.1.0/24"
    zone_id      = "cn-hangzhou-j"
    vswitch_name = "${var.name}-j"
}

resource "alicloud_vswitch" "k" {
    vpc_id       = alicloud_vpc.default.id
    cidr_block   = "192.168.2.0/24"
    zone_id      = "cn-hangzhou-k"
    vswitch_name = "${var.name}-k"
}

resource "alicloud_security_group" "default" {
    security_group_name = "${var.name}-sg1"
    vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_security_group" "second" {
    security_group_name = "${var.name}-sg2"
    vpc_id              = alicloud_vpc.default.id
}
`, name)
}

const unitApigNetworkGatewayId = "gw-unit-network"

func newUnitApigNetworkGatewayData(t *testing.T, oldType, oldSecurityGroupId, newType, newSecurityGroupId string) *schema.ResourceData {
	t.Helper()
	resource := apig.ResourceGateway()
	state := &tfstate.InstanceState{ID: unitApigNetworkGatewayId, Attributes: map[string]string{
		"gateway_name":                 "unit-gateway",
		"payment_type":                 "PayAsYouGo",
		"status":                       "Running",
		"network_access_config.#":      "1",
		"network_access_config.0.type": oldType,
		"network_access_config.0.endpoint_security_group_id": oldSecurityGroupId,
	}}
	diff := &tfstate.InstanceDiff{Attributes: map[string]*tfstate.ResourceAttrDiff{
		"network_access_config.#":                            {Old: "1", New: "1"},
		"network_access_config.0.type":                       {Old: oldType, New: newType},
		"network_access_config.0.endpoint_security_group_id": {Old: oldSecurityGroupId, New: newSecurityGroupId},
	}}
	d, err := schema.InternalMap(resource.Schema).Data(state, diff)
	if err != nil {
		t.Fatalf("build network access resource data: %s", err)
	}
	d.SetId(unitApigNetworkGatewayId)
	return d
}

// TestUnitApigGatewayNetworkAccessUpdate covers the UpdateNetworkAccess update
// path: the request carries the mapped query values, polling waits for the
// asynchronous operation summary to succeed, a terminal Failed status surfaces
// the service error code, a failed operation is retried with its operation id,
// a disabled mutation or an unsupported security group change is rejected
// before any write, and a gateway that reports no network access state fails
// with an explicit error instead of reporting success.
func TestUnitApigGatewayNetworkAccessUpdate(t *testing.T) {
	t.Run("polls processing until succeeded", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"networkAccessOperation":{"operationId":"op-new","status":"Processing","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"Internet"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				switch read {
				case 1:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"}}}`))
				case 2:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessOperation":{"operationId":"op-new","status":"Processing","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"Internet"}}}`))
				default:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessOperation":{"operationId":"op-new","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
				}
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		query := postQuery
		mu.Unlock()
		if got := query.Get("networkAccessType"); got != "private&pubnet" {
			t.Fatalf("networkAccessType = %q, want private&pubnet", got)
		}
		if got := query.Get("endpointSecurityGroupId"); got != "sg-unit-new" {
			t.Fatalf("endpointSecurityGroupId = %q, want sg-unit-new", got)
		}
		if _, ok := query["expectedOperationId"]; ok {
			t.Fatalf("expectedOperationId must not be sent for a fresh change, got %v", query["expectedOperationId"])
		}
		if got := d.Get("network_access_config.0.type").(string); got != "InternetAndIntranet" {
			t.Fatalf("network_access_config.0.type = %q, want InternetAndIntranet", got)
		}
		if got := d.Get("network_access_config.0.endpoint_security_group_id").(string); got != "sg-unit-new" {
			t.Fatalf("network_access_config.0.endpoint_security_group_id = %q, want sg-unit-new", got)
		}
	})

	t.Run("failed operation surfaces last error", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"networkAccessOperation":{"operationId":"op-new","status":"Processing"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessOperation":{"operationId":"op-new","status":"Failed","retryable":true,"lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "NetworkAccessNotConverged") || !strings.Contains(err.Error(), "entry switch not converged") {
			t.Fatalf("Update() error = %v, want the service error code and message", err)
		}
	})

	t.Run("absent mutation capability is rejected before the write", func(t *testing.T) {
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost {
				writes++
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"Professional"}}`))
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Intranet", "", "InternetAndIntranet", "")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "networkAccessMutationEnabled is absent or false") {
			t.Fatalf("Update() error = %v, want the absent mutation capability error", err)
		}
		if writes != 0 {
			t.Fatalf("expected no network access write when the mutation capability is absent, got %d", writes)
		}
	})

	t.Run("disabled mutation is rejected before the write", func(t *testing.T) {
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost {
				writes++
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":false}}`))
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "networkAccessMutationEnabled is absent or false") {
			t.Fatalf("Update() error = %v, want the disabled mutation error", err)
		}
		if writes != 0 {
			t.Fatalf("expected no network access write when mutation is disabled, got %d", writes)
		}
	})

	t.Run("security group change without adding a private entry is rejected", func(t *testing.T) {
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodPost {
				writes++
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-old"}}}`))
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "InternetAndIntranet", "sg-unit-old", "InternetAndIntranet", "sg-unit-new")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "endpoint_security_group_id only takes effect when adding a private entry") {
			t.Fatalf("Update() error = %v, want the security group change rejection", err)
		}
		if writes != 0 {
			t.Fatalf("expected no network access write for an unsupported security group change, got %d", writes)
		}
	})

	t.Run("failed operation is retried with its operation id", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"networkAccessOperation":{"operationId":"op-retry","status":"Processing"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				switch read {
				case 1:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"},"networkAccessOperation":{"operationId":"op-fail","status":"Failed","retryable":true,"targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"Internet","endpointSecurityGroupId":"sg-unit-new","lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
				case 2:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessOperation":{"operationId":"op-retry","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
				default:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessOperation":{"operationId":"op-retry","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
				}
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		query := postQuery
		mu.Unlock()
		if got := query.Get("expectedOperationId"); got != "op-fail" {
			t.Fatalf("expectedOperationId = %q, want op-fail", got)
		}
		if got := query.Get("networkAccessType"); got != "private&pubnet" {
			t.Fatalf("networkAccessType = %q, want private&pubnet", got)
		}
		if got := query.Get("endpointSecurityGroupId"); got != "sg-unit-new" {
			t.Fatalf("endpointSecurityGroupId = %q, want sg-unit-new", got)
		}
	})

	t.Run("ordinary gateway without an operation summary confirms through the persisted config", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"Serverless","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"Serverless","networkAccessConfig":{"type":"Intranet"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "Intranet", "")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		query := postQuery
		mu.Unlock()
		if got := query.Get("networkAccessType"); got != "privatenet" {
			t.Fatalf("networkAccessType = %q, want privatenet", got)
		}
		if _, ok := query["endpointSecurityGroupId"]; ok {
			t.Fatalf("endpointSecurityGroupId must not be sent when unset, got %v", query["endpointSecurityGroupId"])
		}
		if got := d.Get("network_access_config.0.type").(string); got != "Intranet" {
			t.Fatalf("network_access_config.0.type = %q, want Intranet", got)
		}
	})

	t.Run("multi-tenant gateway does not confirm from the persisted target before the operation summary", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				switch read {
				case 1:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"}}}`))
				case 2:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessConfig":{"type":"Intranet"}}}`))
				default:
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessConfig":{"type":"Intranet"},"networkAccessOperation":{"operationId":"op-late-fail","status":"Failed","retryable":false,"targetNetworkAccessType":"Intranet","effectiveNetworkAccessType":"Internet","lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
				}
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "Intranet", "")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "NetworkAccessNotConverged") {
			t.Fatalf("Update() error = %v, want the late failed operation error", err)
		}
	})

	t.Run("existing processing operation continues waiting without a new submission", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessConfig":{"type":"Internet"},"networkAccessOperation":{"operationId":"op-running","status":"Processing","targetNetworkAccessType":"Intranet","effectiveNetworkAccessType":"Internet"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessOperation":{"operationId":"op-running","status":"Succeeded","targetNetworkAccessType":"Intranet","effectiveNetworkAccessType":"Intranet"},"networkAccessConfig":{"type":"Intranet"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "Intranet", "")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		mu.Unlock()
		if writeCount != 0 {
			t.Fatalf("expected no new network access submission for a matching processing operation, got %d", writeCount)
		}
		if got := d.Get("network_access_config.0.type").(string); got != "Intranet" {
			t.Fatalf("network_access_config.0.type = %q, want Intranet", got)
		}
	})

	t.Run("disabled mutation still resumes a retryable failed operation", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		writes := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"networkAccessOperation":{"operationId":"op-retry","status":"Processing","targetNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":false,"networkAccessConfig":{"type":"Internet"},"networkAccessOperation":{"operationId":"op-fail","status":"Failed","retryable":true,"targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"Internet","endpointSecurityGroupId":"sg-unit-new","lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessOperation":{"operationId":"op-retry","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		query := postQuery
		mu.Unlock()
		if writeCount != 1 {
			t.Fatalf("expected the retryable failed operation to be retried once, got %d", writeCount)
		}
		if got := query.Get("expectedOperationId"); got != "op-fail" {
			t.Fatalf("expectedOperationId = %q, want op-fail", got)
		}
		if got := query.Get("endpointSecurityGroupId"); got != "sg-unit-new" {
			t.Fatalf("endpointSecurityGroupId = %q, want sg-unit-new", got)
		}
	})

	t.Run("enabled mutation returns the original error for a non-retryable failed operation", func(t *testing.T) {
		var mu sync.Mutex
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"},"networkAccessOperation":{"operationId":"op-fail","status":"Failed","retryable":false,"targetNetworkAccessType":"Intranet","effectiveNetworkAccessType":"Internet","lastErrorCode":"NetworkAccessForbidden","lastErrorMessage":"entry switch is not allowed"}}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "Intranet", "")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "NetworkAccessForbidden") || !strings.Contains(err.Error(), "entry switch is not allowed") {
			t.Fatalf("Update() error = %v, want the original service error", err)
		}
		mu.Lock()
		writeCount := writes
		mu.Unlock()
		if writeCount != 0 {
			t.Fatalf("expected no network access write for a non-retryable failed operation, got %d", writeCount)
		}
	})

	t.Run("explicit security group with an unresolvable type is rejected", func(t *testing.T) {
		requests := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"InternalError","message":"unexpected request"}`))
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "", "", "", "sg-unit-new")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "network_access_config.type cannot be resolved") {
			t.Fatalf("Update() error = %v, want the unresolvable type error", err)
		}
		if requests != 0 {
			t.Fatalf("expected no request when the type cannot be resolved, got %d", requests)
		}
	})

	t.Run("gateway without reported network access state fails explicitly", func(t *testing.T) {
		var mu sync.Mutex
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":true}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Intranet", "", "InternetAndIntranet", "")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "cannot be confirmed") {
			t.Fatalf("Update() error = %v, want the unconfirmed network access change error", err)
		}
		mu.Lock()
		query := postQuery
		mu.Unlock()
		if got := query.Get("networkAccessType"); got != "private&pubnet" {
			t.Fatalf("networkAccessType = %q, want private&pubnet", got)
		}
		if _, ok := query["endpointSecurityGroupId"]; ok {
			t.Fatalf("endpointSecurityGroupId must not be sent when no private entry is added, got %v", query["endpointSecurityGroupId"])
		}
	})

	t.Run("multi-tenant gateway without an operation summary or config fails explicitly", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":true}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "Intranet", "")
		err := apig.ResourceGateway().Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "cannot be confirmed") {
			t.Fatalf("Update() error = %v, want the unconfirmed network access change error", err)
		}
	})

	t.Run("retried failed operation without a response summary matches the resumed operation", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		writes := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Internet"},"networkAccessOperation":{"operationId":"op-fail","status":"Failed","retryable":true,"targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"Internet","endpointSecurityGroupId":"sg-unit-new","lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessOperation":{"operationId":"op-resumed","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		query := postQuery
		mu.Unlock()
		if writeCount != 1 {
			t.Fatalf("expected the retryable failed operation to be retried once, got %d", writeCount)
		}
		if got := query.Get("expectedOperationId"); got != "op-fail" {
			t.Fatalf("expectedOperationId = %q, want op-fail", got)
		}
		if got := query.Get("networkAccessType"); got != "private&pubnet" {
			t.Fatalf("networkAccessType = %q, want private&pubnet", got)
		}
		if got := query.Get("endpointSecurityGroupId"); got != "sg-unit-new" {
			t.Fatalf("endpointSecurityGroupId = %q, want sg-unit-new", got)
		}
		if got := d.Get("network_access_config.0.type").(string); got != "InternetAndIntranet" {
			t.Fatalf("network_access_config.0.type = %q, want InternetAndIntranet", got)
		}
	})

	t.Run("empty security group does not adopt a failed operation with another security group", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		writes := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"Intranet"},"networkAccessOperation":{"operationId":"op-old","status":"Failed","retryable":true,"targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"Intranet","endpointSecurityGroupId":"sg-other","lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessOperation":{"operationId":"op-new","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet"},"networkAccessConfig":{"type":"InternetAndIntranet"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Intranet", "", "InternetAndIntranet", "")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		query := postQuery
		mu.Unlock()
		if writeCount != 1 {
			t.Fatalf("expected a new network access submission, got %d", writeCount)
		}
		if _, ok := query["expectedOperationId"]; ok {
			t.Fatalf("expectedOperationId must not be sent for an operation with another security group, got %v", query["expectedOperationId"])
		}
		if got := query.Get("networkAccessType"); got != "private&pubnet" {
			t.Fatalf("networkAccessType = %q, want private&pubnet", got)
		}
		if _, ok := query["endpointSecurityGroupId"]; ok {
			t.Fatalf("endpointSecurityGroupId must not be sent when no security group is requested, got %v", query["endpointSecurityGroupId"])
		}
	})

	t.Run("existing private entry recognizes its converged operation without a new submission", func(t *testing.T) {
		var mu sync.Mutex
		reads := 0
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				mu.Unlock()
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"InternalError","message":"unexpected write"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				reads++
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":false,"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessOperation":{"operationId":"op-done","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		mu.Unlock()
		if writeCount != 0 {
			t.Fatalf("expected no submission for an already converged private entry, got %d", writeCount)
		}
		if got := d.Get("network_access_config.0.type").(string); got != "InternetAndIntranet" {
			t.Fatalf("network_access_config.0.type = %q, want InternetAndIntranet", got)
		}
		if got := d.Get("network_access_config.0.endpoint_security_group_id").(string); got != "sg-unit-new" {
			t.Fatalf("network_access_config.0.endpoint_security_group_id = %q, want sg-unit-new", got)
		}
	})

	t.Run("existing private entry retries its failed operation with the fixed security group", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		writes := 0
		var postQuery url.Values
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				postQuery = r.URL.Query()
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":false,"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessOperation":{"operationId":"op-fail","status":"Failed","retryable":true,"targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new","lastErrorCode":"NetworkAccessNotConverged","lastErrorMessage":"entry switch not converged"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessOperation":{"operationId":"op-resumed","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		query := postQuery
		mu.Unlock()
		if writeCount != 1 {
			t.Fatalf("expected the retryable failed operation to be retried once, got %d", writeCount)
		}
		if got := query.Get("expectedOperationId"); got != "op-fail" {
			t.Fatalf("expectedOperationId = %q, want op-fail", got)
		}
		if got := query.Get("endpointSecurityGroupId"); got != "sg-unit-new" {
			t.Fatalf("endpointSecurityGroupId = %q, want sg-unit-new", got)
		}
		if got := query.Get("networkAccessType"); got != "private&pubnet" {
			t.Fatalf("networkAccessType = %q, want private&pubnet", got)
		}
	})

	t.Run("existing private entry waits for its processing operation", func(t *testing.T) {
		var mu sync.Mutex
		gatewayReads := 0
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/network-type":
				mu.Lock()
				writes++
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
				mu.Lock()
				gatewayReads++
				read := gatewayReads
				mu.Unlock()
				if read == 1 {
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessMutationEnabled":false,"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessOperation":{"operationId":"op-running","status":"Processing","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
					return
				}
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","gatewayEdition":"MultiTenantServerless","networkAccessOperation":{"operationId":"op-running","status":"Succeeded","targetNetworkAccessType":"InternetAndIntranet","effectiveNetworkAccessType":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"},"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-new"}}}`))
			case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
			default:
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		d := newUnitApigNetworkGatewayData(t, "Internet", "", "InternetAndIntranet", "sg-unit-new")
		if err := apig.ResourceGateway().Update(d, client); err != nil {
			t.Fatalf("Update() error = %s", err)
		}
		mu.Lock()
		writeCount := writes
		mu.Unlock()
		if writeCount != 0 {
			t.Fatalf("expected no new submission for a matching processing operation, got %d", writeCount)
		}
		if got := d.Get("network_access_config.0.type").(string); got != "InternetAndIntranet" {
			t.Fatalf("network_access_config.0.type = %q, want InternetAndIntranet", got)
		}
	})

	t.Run("security group replacement is rejected before other updates", func(t *testing.T) {
		var mu sync.Mutex
		reads := 0
		writes := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId {
				mu.Lock()
				reads++
				mu.Unlock()
				_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","status":"Running","networkAccessMutationEnabled":true,"networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-old"}}}`))
				return
			}
			mu.Lock()
			writes++
			mu.Unlock()
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"InternalError","message":"unexpected write"}`))
		}))
		t.Cleanup(server.Close)
		client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
		resource := apig.ResourceGateway()
		state := &tfstate.InstanceState{ID: unitApigNetworkGatewayId, Attributes: map[string]string{
			"gateway_name":                 "unit-gateway",
			"payment_type":                 "PayAsYouGo",
			"status":                       "Running",
			"network_access_config.#":      "1",
			"network_access_config.0.type": "InternetAndIntranet",
			"network_access_config.0.endpoint_security_group_id": "sg-unit-old",
		}}
		diff := &tfstate.InstanceDiff{Attributes: map[string]*tfstate.ResourceAttrDiff{
			"gateway_name":                                       {Old: "unit-gateway", New: "unit-gateway-renamed"},
			"network_access_config.#":                            {Old: "1", New: "1"},
			"network_access_config.0.type":                       {Old: "InternetAndIntranet", New: "InternetAndIntranet"},
			"network_access_config.0.endpoint_security_group_id": {Old: "sg-unit-old", New: "sg-unit-new"},
		}}
		d, err := schema.InternalMap(resource.Schema).Data(state, diff)
		if err != nil {
			t.Fatalf("build network access resource data: %s", err)
		}
		d.SetId(unitApigNetworkGatewayId)
		err = resource.Update(d, client)
		if err == nil || !strings.Contains(err.Error(), "endpoint_security_group_id only takes effect when adding a private entry") {
			t.Fatalf("Update() error = %v, want the security group change rejection", err)
		}
		mu.Lock()
		readCount, writeCount := reads, writes
		mu.Unlock()
		if readCount == 0 {
			t.Fatal("expected the rejection to read the current gateway before failing")
		}
		if writeCount != 0 {
			t.Fatalf("expected no write before the security group change rejection, got %d", writeCount)
		}
	})
}

// TestUnitApigGatewayReadNetworkAccessConfig checks the Read backfill: the
// persisted private entry is written into state, an omitted networkAccessConfig
// is the public Internet entry without a security group on multi-tenant
// gateways while other editions keep their configured block, and a failed
// operation reports the effective type without the unconfirmed target security
// group.
func TestUnitApigGatewayReadNetworkAccessConfig(t *testing.T) {
	for _, tc := range []struct {
		name        string
		gatewayBody string
		stateAttrs  map[string]string
		wantType    string
		wantGroup   string
	}{
		{
			name:        "private entry is backfilled",
			gatewayBody: `{"code":"Ok","message":"success","data":{"gatewayId":"` + unitApigGatewayId + `","name":"unit-gateway","status":"Running","networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-read"}}}`,
			wantType:    "InternetAndIntranet",
			wantGroup:   "sg-unit-read",
		},
		{
			name:        "omitted config is the public entry on multi-tenant gateways",
			gatewayBody: `{"code":"Ok","message":"success","data":{"gatewayId":"` + unitApigGatewayId + `","name":"unit-gateway","status":"Running","gatewayEdition":"MultiTenantServerless"}}`,
			wantType:    "Internet",
		},
		{
			name:        "failed operation reports the effective type without the target security group",
			gatewayBody: `{"code":"Ok","message":"success","data":{"gatewayId":"` + unitApigGatewayId + `","name":"unit-gateway","status":"Running","networkAccessConfig":{"type":"InternetAndIntranet","endpointSecurityGroupId":"sg-unit-target"},"networkAccessOperation":{"operationId":"op-failed","status":"Failed","effectiveNetworkAccessType":"Internet"}}}`,
			wantType:    "Internet",
		},
		{
			name:        "failed operation keeps the bound security group of an effective private entry",
			gatewayBody: `{"code":"Ok","message":"success","data":{"gatewayId":"` + unitApigGatewayId + `","name":"unit-gateway","status":"Running","networkAccessConfig":{"type":"Internet","endpointSecurityGroupId":"sg-unit-target"},"privateLink":{"endpointSecurityGroupId":"sg-unit-bound"},"networkAccessOperation":{"operationId":"op-failed","status":"Failed","effectiveNetworkAccessType":"Intranet"}}}`,
			wantType:    "Intranet",
			wantGroup:   "sg-unit-bound",
		},
		{
			name:        "omitted config on other editions keeps the configured block",
			gatewayBody: `{"code":"Ok","message":"success","data":{"gatewayId":"` + unitApigGatewayId + `","name":"unit-gateway","status":"Running","gatewayEdition":"Professional"}}`,
			stateAttrs: map[string]string{
				"network_access_config.#":      "1",
				"network_access_config.0.type": "Intranet",
			},
			wantType: "Intranet",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/v1/gateways/" + unitApigGatewayId:
					_, _ = w.Write([]byte(tc.gatewayBody))
				case "/v1/gateways/" + unitApigGatewayId + "/gateway-features":
					_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
				}
			}))
			t.Cleanup(server.Close)
			client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
			d := newUnitApigGatewayState(t, tc.stateAttrs)
			if err := resourceGatewayReadForUnitTest(d, client); err != nil {
				t.Fatalf("resourceGatewayRead() error = %s", err)
			}
			if got := d.Get("network_access_config.#").(int); got != 1 {
				t.Fatalf("network_access_config.# = %d, want 1", got)
			}
			if got := d.Get("network_access_config.0.type").(string); got != tc.wantType {
				t.Fatalf("network_access_config.0.type = %q, want %q", got, tc.wantType)
			}
			if got := d.Get("network_access_config.0.endpoint_security_group_id").(string); got != tc.wantGroup {
				t.Fatalf("network_access_config.0.endpoint_security_group_id = %q, want %q", got, tc.wantGroup)
			}
		})
	}
}

func TestUnitApigGatewayNetworkAccessFailedUpdateKeepsPreviousState(t *testing.T) {
	resource := apig.ResourceGateway()
	state := &tfstate.InstanceState{
		ID: unitApigNetworkGatewayId,
		Attributes: map[string]string{
			"gateway_name":                 "unit-gateway",
			"gateway_edition":              "Professional",
			"payment_type":                 "PayAsYouGo",
			"status":                       "Running",
			"network_access_config.#":      "1",
			"network_access_config.0.type": "Internet",
			"network_access_config.0.endpoint_security_group_id": "",
		},
	}
	diff := &tfstate.InstanceDiff{Attributes: map[string]*tfstate.ResourceAttrDiff{
		"network_access_config.#":                            {Old: "1", New: "1"},
		"network_access_config.0.type":                       {Old: "Internet", New: "Intranet"},
		"network_access_config.0.endpoint_security_group_id": {Old: "", New: "sg-unit-new"},
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId:
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"gatewayId":"` + unitApigNetworkGatewayId + `","name":"unit-gateway","status":"Running","gatewayEdition":"Professional","chargeType":"POSTPAY"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/gateways/"+unitApigNetworkGatewayId+"/gateway-features":
			_, _ = w.Write([]byte(`{"code":"Ok","data":{"items":[]}}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	client := newUnitApigGatewayClientWithEndpoint(t, strings.TrimPrefix(server.URL, "http://"))
	newState, diags := resource.Apply(context.Background(), state, diff, client)
	if !diags.HasError() {
		t.Fatalf("Apply() expected an error for the non-reporting gateway update, got none")
	}
	if got := newState.Attributes["network_access_config.0.type"]; got != "Internet" {
		t.Fatalf("state network_access_config.0.type after the failed update = %q, want Internet", got)
	}
	if got := newState.Attributes["network_access_config.0.endpoint_security_group_id"]; got != "" {
		t.Fatalf("state network_access_config.0.endpoint_security_group_id after the failed update = %q, want empty", got)
	}
	readData := resource.Data(newState)
	if err := resourceGatewayReadForUnitTest(readData, client); err != nil {
		t.Fatalf("Read() error = %s", err)
	}
	if got := readData.Get("network_access_config.0.type").(string); got != "Internet" {
		t.Fatalf("network_access_config.0.type after Read = %q, want Internet", got)
	}
	config := tfstate.NewResourceConfigRaw(map[string]interface{}{
		"gateway_name":    "unit-gateway",
		"gateway_edition": "Professional",
		"payment_type":    "PayAsYouGo",
		"zone_config":     []interface{}{map[string]interface{}{"select_option": "Auto"}},
		"network_access_config": []interface{}{map[string]interface{}{
			"type":                       "Intranet",
			"endpoint_security_group_id": "sg-unit-new",
		}},
	})
	nextDiff, err := resource.Diff(context.Background(), readData.State(), config, nil)
	if err != nil {
		t.Fatalf("Diff() error = %s", err)
	}
	if nextDiff == nil || nextDiff.Empty() {
		t.Fatalf("Diff() after the failed update is empty; the requested change would be lost")
	}
	if change := nextDiff.Attributes["network_access_config.0.type"]; change == nil || change.New != "Intranet" {
		t.Fatalf("Diff() network_access_config.0.type = %#v, want the planned Intranet change", change)
	}
}

func TestUnitApigGatewayNetworkAccessPlanValidation(t *testing.T) {
	for _, tc := range []struct {
		name             string
		rawType          cty.Value
		rawSecurityGroup cty.Value
		wantErr          string
	}{
		{
			name:             "private rejects an explicit empty security group",
			rawType:          cty.StringVal("Intranet"),
			rawSecurityGroup: cty.StringVal(""),
			wantErr:          "cannot be set to an empty string",
		},
		{
			name:             "Internet rejects an explicit security group",
			rawType:          cty.StringVal("Internet"),
			rawSecurityGroup: cty.StringVal("sg-unit-new"),
			wantErr:          "cannot be set when network_access_config.type is Internet",
		},
		{
			name:             "security group rejects an unresolvable type",
			rawType:          cty.NullVal(cty.String),
			rawSecurityGroup: cty.StringVal("sg-unit-new"),
			wantErr:          "cannot be resolved",
		},
		{
			name:             "unknown type defers the security group validation",
			rawType:          cty.UnknownVal(cty.String),
			rawSecurityGroup: cty.StringVal("sg-unit-new"),
		},
		{
			name:             "private allows an explicit security group",
			rawType:          cty.StringVal("Intranet"),
			rawSecurityGroup: cty.StringVal("sg-unit-new"),
		},
		{
			name:             "Internet allows an explicit empty security group",
			rawType:          cty.StringVal("Internet"),
			rawSecurityGroup: cty.StringVal(""),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &tfstate.InstanceState{
				ID: unitApigGatewayId,
				Attributes: map[string]string{
					"payment_type":                "PayAsYouGo",
					"zone_config.#":               "1",
					"zone_config.0.select_option": "Auto",
				},
				RawConfig: cty.ObjectVal(map[string]cty.Value{
					"network_access_config": cty.ListVal([]cty.Value{
						cty.ObjectVal(map[string]cty.Value{
							"type":                       tc.rawType,
							"endpoint_security_group_id": tc.rawSecurityGroup,
						}),
					}),
				}),
			}
			block := map[string]interface{}{}
			if tc.rawType.IsKnown() && !tc.rawType.IsNull() {
				block["type"] = tc.rawType.AsString()
			}
			if !tc.rawSecurityGroup.IsNull() {
				block["endpoint_security_group_id"] = tc.rawSecurityGroup.AsString()
			}
			config := tfstate.NewResourceConfigRaw(map[string]interface{}{
				"payment_type":          "PayAsYouGo",
				"zone_config":           []interface{}{map[string]interface{}{"select_option": "Auto"}},
				"network_access_config": []interface{}{block},
			})
			_, err := apig.ResourceGateway().Diff(context.Background(), state, config, nil)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Diff() error = %s, want no plan error", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Diff() error = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestUnitApigGatewayNetworkAccessUnchangedConfigSkipsPlanValidation(t *testing.T) {
	state := &tfstate.InstanceState{
		ID: unitApigGatewayId,
		Attributes: map[string]string{
			"gateway_name":                 "unit-gateway",
			"payment_type":                 "PayAsYouGo",
			"zone_config.#":                "1",
			"zone_config.0.select_option":  "Auto",
			"network_access_config.#":      "1",
			"network_access_config.0.type": "Intranet",
			"network_access_config.0.endpoint_security_group_id": "",
		},
		RawConfig: cty.ObjectVal(map[string]cty.Value{
			"network_access_config": cty.ListVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"type":                       cty.StringVal("Intranet"),
					"endpoint_security_group_id": cty.StringVal(""),
				}),
			}),
		}),
		RawState: cty.ObjectVal(map[string]cty.Value{
			"network_access_config": cty.ListVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"type":                       cty.StringVal("Intranet"),
					"endpoint_security_group_id": cty.StringVal(""),
				}),
			}),
		}),
		RawPlan: cty.ObjectVal(map[string]cty.Value{
			"network_access_config": cty.ListVal([]cty.Value{
				cty.ObjectVal(map[string]cty.Value{
					"type":                       cty.StringVal("Intranet"),
					"endpoint_security_group_id": cty.StringVal(""),
				}),
			}),
		}),
	}
	config := tfstate.NewResourceConfigRaw(map[string]interface{}{
		"gateway_name": "unit-gateway-renamed",
		"payment_type": "PayAsYouGo",
		"zone_config":  []interface{}{map[string]interface{}{"select_option": "Auto"}},
		"network_access_config": []interface{}{map[string]interface{}{
			"type":                       "Intranet",
			"endpoint_security_group_id": "",
		}},
	})
	diff, err := apig.ResourceGateway().Diff(context.Background(), state, config, nil)
	if err != nil {
		t.Fatalf("Diff() error = %s, want no plan error for an unchanged network access block", err)
	}
	if diff == nil || diff.Attributes["gateway_name"] == nil {
		t.Fatal("expected the unrelated gateway_name change to remain in the plan")
	}
}
