package apigateway_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/apigateway"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Test ApiGateway AccessControlList. >>> Resource test cases, automatically generated.
// Case ipv4测试用例 6378
func TestAccAliCloudApiGatewayAccessControlList_basic6378(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_api_gateway_access_control_list.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApiGatewayAccessControlListMap6378)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apigateway.NewApiGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApiGatewayAccessControlList")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccapigatewayacl%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApiGatewayAccessControlListBasicDependence6378)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"access_control_list_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_control_list_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_control_list_name": name + "r",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_control_list_name": name + "r",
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
					"acl_entrys": []map[string]interface{}{
						{
							"acl_entry_ip":      "128.0.0.1/32",
							"acl_entry_comment": "test comment",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_entrys.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_entrys": []map[string]interface{}{
						{
							"acl_entry_ip":      "163.235.23.45/32",
							"acl_entry_comment": "test",
						},
						{
							"acl_entry_ip":      "128.0.0.1/32",
							"acl_entry_comment": "modify comment",
						},
						{
							"acl_entry_ip":      "123.45.34.23/32",
							"acl_entry_comment": "tetete",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_entrys.#": "3",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"acl_entrys": acctest.REMOVEKEY,
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"acl_entrys.#": "0",
			//		}),
			//	),
			//},
			{
				Config: testAccConfig(map[string]interface{}{
					"access_control_list_name": name + "u",
					"acl_entrys": []map[string]interface{}{
						{
							"acl_entry_ip":      "128.0.0.1/32",
							"acl_entry_comment": "test comment",
						},
					},
					"address_ip_version": "ipv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_control_list_name": name + "u",
						"acl_entrys.#":             "1",
						"address_ip_version":       "ipv4",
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

var AlicloudApiGatewayAccessControlListMap6378 = map[string]string{}

func AlicloudApiGatewayAccessControlListBasicDependence6378(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_api_gateway_instance" "defaultxywS8c" {
  instance_name = var.name
  instance_spec = "api.s1.small"
  https_policy  = "HTTPS2_TLS1_0"
  zone_id       = "cn-hangzhou-MAZ6"
  payment_type  = "PayAsYouGo"
}


`, name)
}

// Case ipv6测试用例 6402
func TestAccAliCloudApiGatewayAccessControlList_basic6402(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_api_gateway_access_control_list.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApiGatewayAccessControlListMap6402)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apigateway.NewApiGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApiGatewayAccessControlList")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccapigatewayacl%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApiGatewayAccessControlListBasicDependence6402)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"access_control_list_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_control_list_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"address_ip_version":       "ipv6",
					"access_control_list_name": name + "u",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_ip_version":       "ipv6",
						"access_control_list_name": name + "u",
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

var AlicloudApiGatewayAccessControlListMap6402 = map[string]string{}

func AlicloudApiGatewayAccessControlListBasicDependence6402(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_api_gateway_instance" "defaultVKfqBN" {
  instance_name = var.name
  instance_spec = "api.s1.small"
  https_policy  = "HTTPS2_TLS1_0"
  zone_id       = "cn-hangzhou-MAZ6"
  payment_type  = "PayAsYouGo"
}


`, name)
}

// Case ipv4测试用例 6378  twin
func TestAccAliCloudApiGatewayAccessControlList_basic6378_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_api_gateway_access_control_list.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApiGatewayAccessControlListMap6378)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apigateway.NewApiGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApiGatewayAccessControlList")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccapigatewayacl%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApiGatewayAccessControlListBasicDependence6378)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"access_control_list_name": name,
					"acl_entrys": []map[string]interface{}{
						{
							"acl_entry_ip":      "128.0.0.1/32",
							"acl_entry_comment": "test comment",
						},
					},
					"address_ip_version": "ipv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_control_list_name": name,
						"acl_entrys.#":             "1",
						"address_ip_version":       "ipv4",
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

// Case ipv6测试用例 6402  twin
func TestAccAliCloudApiGatewayAccessControlList_basic6402_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_api_gateway_access_control_list.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApiGatewayAccessControlListMap6402)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apigateway.NewApiGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApiGatewayAccessControlList")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccapigatewayacl%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApiGatewayAccessControlListBasicDependence6402)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_ip_version":       "ipv6",
					"access_control_list_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_ip_version":       "ipv6",
						"access_control_list_name": name,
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

// Case ipv4测试用例 6378  raw
func TestAccAliCloudApiGatewayAccessControlList_basic6378_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_api_gateway_access_control_list.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApiGatewayAccessControlListMap6378)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apigateway.NewApiGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApiGatewayAccessControlList")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccapigatewayacl%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApiGatewayAccessControlListBasicDependence6378)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"access_control_list_name": name,
					"acl_entrys": []map[string]interface{}{
						{
							"acl_entry_ip":      "128.0.0.1/32",
							"acl_entry_comment": "test comment",
						},
					},
					"address_ip_version": "ipv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"access_control_list_name": name,
						"acl_entrys.#":             "1",
						"address_ip_version":       "ipv4",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"acl_entrys": []map[string]interface{}{
						{
							"acl_entry_ip":      "163.235.23.45/32",
							"acl_entry_comment": "test",
						},
						{
							"acl_entry_ip":      "128.0.0.1/32",
							"acl_entry_comment": "modify comment",
						},
						{
							"acl_entry_ip":      "123.45.34.23/32",
							"acl_entry_comment": "tetete",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"acl_entrys.#": "3",
					}),
				),
			},
			//{
			//	Config: testAccConfig(map[string]interface{}{
			//		"acl_entrys": acctest.REMOVEKEY,
			//	}),
			//	Check: resource.ComposeTestCheckFunc(
			//		testAccCheck(map[string]string{
			//			"acl_entrys.#": "0",
			//		}),
			//	),
			//},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// Case ipv6测试用例 6402  raw
func TestAccAliCloudApiGatewayAccessControlList_basic6402_raw(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_api_gateway_access_control_list.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApiGatewayAccessControlListMap6402)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apigateway.NewApiGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApiGatewayAccessControlList")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf_testaccapigatewayacl%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApiGatewayAccessControlListBasicDependence6402)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"address_ip_version":       "ipv6",
					"access_control_list_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"address_ip_version":       "ipv6",
						"access_control_list_name": name,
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

// Test ApiGateway AccessControlList. <<< Resource test cases, automatically generated.
