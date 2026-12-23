// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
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

	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfstate "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Apig Service. >>> Resource test cases, automatically generated.
// Case test-service-vip 8886
func TestAccAliCloudApigService_basic8886(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigServiceMap8886)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigServiceBasicDependence8886)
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
					"addresses": []string{
						"${var.address}"},
					"service_name":            name,
					"source_type":             "VIP",
					"gateway_id":              "${alicloud_apig_gateway.defaultFsRKYn.id}",
					"namespace":               "default",
					"express_type":            "Standard",
					"protocol":                "HTTP",
					"healthy_panic_threshold": "50",
					"health_check_config": []map[string]interface{}{
						{
							"enable":              "true",
							"protocol":            "HTTP",
							"http_path":           "/health",
							"http_host":           "www.example.com",
							"healthy_threshold":   "2",
							"unhealthy_threshold": "2",
							"timeout":             "5",
							"interval":            "10",
							"expected_statuses":   []string{"200"},
						},
					},
					"outlier_detection_config": []map[string]interface{}{
						{
							"enable":                           "true",
							"base_ejection_time":               "30",
							"interval":                         "30",
							"failure_percentage_threshold":     "80",
							"failure_percentage_minimum_hosts": "1",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#":                "1",
						"service_name":               name,
						"source_type":                "VIP",
						"gateway_id":                 acctest.CHECKSET,
						"namespace":                  "default",
						"protocol":                   "HTTP",
						"healthy_panic_threshold":    "50",
						"ports.#":                    "1",
						"health_check_config.#":      "1",
						"outlier_detection_config.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addresses": []string{
						"${var.address_1}"},
					"healthy_panic_threshold": "60",
					"health_check_config": []map[string]interface{}{
						{
							"enable":              "true",
							"protocol":            "HTTP",
							"http_path":           "/healthz",
							"http_host":           "api.example.com",
							"healthy_threshold":   "3",
							"unhealthy_threshold": "3",
							"timeout":             "8",
							"interval":            "15",
							"expected_statuses":   []string{"200", "204"},
						},
					},
					"outlier_detection_config": []map[string]interface{}{
						{
							"enable":                           "true",
							"base_ejection_time":               "60",
							"interval":                         "60",
							"failure_percentage_threshold":     "90",
							"failure_percentage_minimum_hosts": "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#":             "1",
						"healthy_panic_threshold": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addresses": []string{
						"${var.address}", "${var.address_1}", "${var.address_2}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"enable":              "false",
							"protocol":            "TCP",
							"http_path":           "/healthz",
							"http_host":           "api.example.com",
							"healthy_threshold":   "3",
							"unhealthy_threshold": "3",
							"timeout":             "8",
							"interval":            "15",
							"expected_statuses":   []string{"200", "204"},
						},
					},
					"outlier_detection_config": []map[string]interface{}{
						{
							"enable":                           "false",
							"base_ejection_time":               "60",
							"interval":                         "60",
							"failure_percentage_threshold":     "90",
							"failure_percentage_minimum_hosts": "2",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.0.enable":      "false",
						"health_check_config.0.protocol":    "TCP",
						"outlier_detection_config.0.enable": "false",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"protocol", "update_timestamp",
					"unhealthy_endpoints", "outlier_endpoints",
				},
			},
		},
	})
}

var AlicloudApigServiceMap8886 = map[string]string{
	"update_timestamp":      acctest.CHECKSET,
	"create_timestamp":      acctest.CHECKSET,
	"unhealthy_endpoints.#": acctest.CHECKSET,
	"health_status":         acctest.CHECKSET,
	"outlier_endpoints.#":   acctest.CHECKSET,
	"runtime_detail_status": acctest.CHECKSET,
}

func AlicloudApigServiceBasicDependence8886(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "address" {
  default = "127.0.0.1:8080"
}

variable "address_1" {
  default = "127.0.0.1:7891"
}

variable "address_2" {
  default = "127.0.0.1:7890"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "defaultFsRKYn" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  payment_type = "PayAsYouGo"
  gateway_name = "zhenyuantest"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = false
    }
  }
}


`, name)
}

// Case 资源组接入_DNS 9199
func TestAccAliCloudApigService_basic9199(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigServiceMap9199)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigServiceBasicDependence9199WithDataSource)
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
					"addresses": []string{
						"${var.address}"},
					"service_name":      name,
					"source_type":       "DNS",
					"gateway_id":        "${alicloud_apig_gateway.defaultgateway.id}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"dns_servers": []string{
						"100.100.2.136:53"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#":       "1",
						"service_name":      name,
						"source_type":       "DNS",
						"gateway_id":        acctest.CHECKSET,
						"resource_group_id": acctest.CHECKSET,
						"dns_servers.#":     "1",
					}),
					checkApigServiceUseSocks5ProxySemantics(t, resourceId, "data.alicloud_apig_services.default"),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addresses": []string{
						"${var.address1}", "${var.address}", "${var.address2}"},
					"dns_servers": []string{
						"100.100.2.136:53", "100.100.2.138:53"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#":   "3",
						"dns_servers.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addresses": []string{
						"${var.address2}", "${var.address1}"},
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#":       "2",
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
		},
	})
}

var AlicloudApigServiceMap9199 = map[string]string{
	"update_timestamp":      acctest.CHECKSET,
	"create_timestamp":      acctest.CHECKSET,
	"unhealthy_endpoints.#": acctest.CHECKSET,
	"health_status":         acctest.CHECKSET,
	"outlier_endpoints.#":   acctest.CHECKSET,
	"runtime_detail_status": acctest.CHECKSET,
}

func AlicloudApigServiceBasicDependence9199(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "address" {
  default = "httpbin.org:8080"
}

variable "address2" {
  default = "taobao.com:80"
}

variable "address1" {
  default = "baidu.com:80"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "defaultgateway" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  payment_type = "PayAsYouGo"
  gateway_name = "zhenyuantest"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = false
    }
  }
}


`, name)
}

// Case test-service-fc 10174
func TestAccAliCloudApigService_basic10174(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigServiceMap10174)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigServiceBasicDependence10174WithDataSource)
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
					"service_name": "${alicloud_fcv3_function.defaultfc3.function_name}",
					"source_type":  "FC3",
					"gateway_id":   "${alicloud_apig_gateway.defaultgateway.id}",
					"qualifier":    "LATEST",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"service_name": name,
						"source_type":  "FC3",
						"gateway_id":   acctest.CHECKSET,
						"qualifier":    "LATEST",
					}),
					checkApigServiceUseSocks5ProxySemantics(t, resourceId, "data.alicloud_apig_services.default"),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
		},
	})
}

var AlicloudApigServiceMap10174 = map[string]string{
	"update_timestamp":      acctest.CHECKSET,
	"create_timestamp":      acctest.CHECKSET,
	"unhealthy_endpoints.#": acctest.CHECKSET,
	"health_status":         acctest.CHECKSET,
	"outlier_endpoints.#":   acctest.CHECKSET,
	"runtime_detail_status": acctest.CHECKSET,
}

func AlicloudApigServiceBasicDependence10174(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "defaultgateway" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  payment_type = "PayAsYouGo"
  gateway_name = "zhenyuantest"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_fcv3_function" "defaultfc3" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}


`, name)
}

// Convergent member-order coverage for service.addresses and
// service.health_check_config.expected_statuses (VIP source).
func TestAccAliCloudApigService_memberOrder_vip(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigServiceMapMemberOrderVip)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigServiceBasicDependence8886)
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
					"addresses": []string{
						"${var.address}",
						"${var.address_1}",
					},
					"service_name": name,
					"source_type":  "VIP",
					"gateway_id":   "${alicloud_apig_gateway.defaultFsRKYn.id}",
					"protocol":     "HTTP",
					"health_check_config": []map[string]interface{}{
						{
							"enable":              "true",
							"protocol":            "HTTP",
							"http_path":           "/health",
							"http_host":           "www.example.com",
							"healthy_threshold":   "2",
							"unhealthy_threshold": "2",
							"timeout":             "5",
							"interval":            "10",
							"expected_statuses":   []string{"200", "204"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addresses": []string{
						"${var.address_1}",
						"${var.address}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"addresses.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"health_check_config": []map[string]interface{}{
						{
							"enable":              "true",
							"protocol":            "HTTP",
							"http_path":           "/health",
							"http_host":           "www.example.com",
							"healthy_threshold":   "2",
							"unhealthy_threshold": "2",
							"timeout":             "5",
							"interval":            "10",
							"expected_statuses":   []string{"204", "200"},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"health_check_config.0.expected_statuses.#": "2",
					}),
				),
			},
		},
	})
}

// Convergent member-order coverage for service.dns_servers (DNS source).
func TestAccAliCloudApigService_memberOrder_dns(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_service.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigServiceMapMemberOrderDns)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigServiceBasicDependence9199)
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
					"addresses": []string{
						"${var.address}",
						"${var.address1}",
					},
					"service_name":      name,
					"source_type":       "DNS",
					"gateway_id":        "${alicloud_apig_gateway.defaultgateway.id}",
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"dns_servers": []string{
						"100.100.2.136:53",
						"100.100.2.138:53",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dns_servers.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"dns_servers": []string{
						"100.100.2.138:53",
						"100.100.2.136:53",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"dns_servers.#": "2",
					}),
				),
			},
		},
	})
}

var AlicloudApigServiceMapMemberOrderVip = map[string]string{}

var AlicloudApigServiceMapMemberOrderDns = map[string]string{}

func TestAccAliCloudApigService_useSocks5Proxy(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_service.default"
	ra := acctest.ResourceAttrInit(resourceId, map[string]string{})
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigService")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigServiceBasicDependence8886)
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
					"addresses":    []string{"${var.address}"},
					"service_name": name,
					"source_type":  "VIP",
					"gateway_id":   "${alicloud_apig_gateway.defaultFsRKYn.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"use_socks5_proxy": "false",
						"addresses.#":      "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"use_socks5_proxy": true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"use_socks5_proxy": "true",
						"addresses.#":      "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"use_socks5_proxy": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"use_socks5_proxy": "true",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"addresses": []string{"${var.address_1}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"use_socks5_proxy": "true",
						"addresses.#":      "1",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"use_socks5_proxy": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"use_socks5_proxy": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"protocol", "update_timestamp", "unhealthy_endpoints", "outlier_endpoints"},
			},
		},
	})
}

func TestUnitAliCloudApigServiceUseSocks5ProxySchema(t *testing.T) {
	field, ok := apig.ResourceService().Schema["use_socks5_proxy"]
	if !ok {
		t.Fatal("alicloud_apig_service schema is missing use_socks5_proxy")
	}
	if field.Type != schema.TypeBool || !field.Optional || !field.Computed || field.ForceNew {
		t.Fatalf("unexpected use_socks5_proxy schema: type=%v optional=%v computed=%v forceNew=%v", field.Type, field.Optional, field.Computed, field.ForceNew)
	}
}

func newUnitApigServiceClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	t.Setenv("no_proxy", endpoint)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build unit credential: %s", err)
	}
	endpoints := new(sync.Map)
	cfg := &config.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: endpoints, SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	c, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return c
}

func unitApigServiceUseSocks5ProxyRaw(value *bool) cty.Value {
	if value == nil {
		return cty.NullVal(cty.Bool)
	}
	return cty.BoolVal(*value)
}

func unitApigServiceBoolPtr(v bool) *bool {
	return &v
}

func unitApigServiceRawConfig(rt *schema.Resource, values map[string]cty.Value) cty.Value {
	implied := rt.CoreConfigSchema().ImpliedType()
	attrs := make(map[string]cty.Value, len(implied.AttributeTypes()))
	for name, attrType := range implied.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	for name, value := range values {
		attrs[name] = value
	}
	return cty.ObjectVal(attrs)
}

func TestUnitAliCloudApigServiceUseSocks5ProxyCreateRequests(t *testing.T) {
	testCases := []struct {
		name        string
		raw         *bool
		wantPresent bool
		wantValue   bool
	}{
		{name: "unset config omits useSocks5Proxy", raw: nil, wantPresent: false},
		{name: "explicit false sends useSocks5Proxy false", raw: unitApigServiceBoolPtr(false), wantPresent: true, wantValue: false},
		{name: "explicit true sends useSocks5Proxy true", raw: unitApigServiceBoolPtr(true), wantPresent: true, wantValue: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var captured map[string]interface{}
			putCount := 0
			handler := func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/v1/services":
					if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success","data":{"serviceIds":["svc-unit-1"]}}`))
				case r.Method == http.MethodPut && r.URL.Path == "/v1/services/svc-unit-1":
					putCount++
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
				case r.Method == http.MethodGet && r.URL.Path == "/v1/services/svc-unit-1":
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success","data":{"serviceId":"svc-unit-1","sourceType":"VIP","name":"unit-svc","useSocks5Proxy":false}}`))
				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
				}
			}
			c := newUnitApigServiceClient(t, handler)
			rt := apig.ResourceService()
			configAttrs := map[string]interface{}{
				"service_name": "unit-svc",
				"source_type":  "VIP",
				"gateway_id":   "gw-unit",
				"addresses":    []interface{}{"127.0.0.1:8080"},
				"protocol":     "HTTP",
			}
			rawValues := map[string]cty.Value{
				"service_name":     cty.StringVal("unit-svc"),
				"source_type":      cty.StringVal("VIP"),
				"gateway_id":       cty.StringVal("gw-unit"),
				"addresses":        cty.ListVal([]cty.Value{cty.StringVal("127.0.0.1:8080")}),
				"protocol":         cty.StringVal("HTTP"),
				"use_socks5_proxy": unitApigServiceUseSocks5ProxyRaw(tc.raw),
			}
			if tc.raw != nil {
				configAttrs["use_socks5_proxy"] = *tc.raw
			}
			state := &tfstate.InstanceState{
				Attributes: map[string]string{},
				RawConfig:  unitApigServiceRawConfig(rt, rawValues),
			}
			diff, err := rt.Diff(context.Background(), state, tfstate.NewResourceConfigRaw(configAttrs), nil)
			if err != nil {
				t.Fatalf("ResourceService().Diff() error = %s", err)
			}
			nextState, diags := rt.Apply(context.Background(), state, diff, c)
			if diags.HasError() {
				t.Fatalf("ResourceService().Apply() diagnostics = %v", diags)
			}
			if nextState == nil {
				t.Fatal("ResourceService().Apply() returned nil state")
			}
			if putCount != 0 {
				t.Fatalf("Create must not issue UpdateService, got %d PUT requests", putCount)
			}
			configs, ok := captured["serviceConfigs"].([]interface{})
			if !ok || len(configs) != 1 {
				t.Fatalf("captured serviceConfigs = %#v", captured["serviceConfigs"])
			}
			item, ok := configs[0].(map[string]interface{})
			if !ok {
				t.Fatalf("captured serviceConfigs[0] = %#v", configs[0])
			}
			value, present := item["useSocks5Proxy"]
			if present != tc.wantPresent {
				t.Fatalf("serviceConfigs[0].useSocks5Proxy present = %v, want %v (item=%#v)", present, tc.wantPresent, item)
			}
			if tc.wantPresent && value.(bool) != tc.wantValue {
				t.Fatalf("serviceConfigs[0].useSocks5Proxy = %v, want %v", value, tc.wantValue)
			}
		})
	}
}

func TestUnitAliCloudApigServiceUseSocks5ProxyUpdateRequests(t *testing.T) {
	testCases := []struct {
		name        string
		initial     string
		raw         *bool
		newAddress  string
		wantPut     bool
		wantPresent bool
		wantValue   bool
	}{
		{
			name:        "explicit change true to false sends false",
			initial:     "true",
			raw:         unitApigServiceBoolPtr(false),
			newAddress:  "127.0.0.1:8080",
			wantPut:     true,
			wantPresent: true,
			wantValue:   false,
		},
		{
			name:        "explicit change false to true sends true",
			initial:     "false",
			raw:         unitApigServiceBoolPtr(true),
			newAddress:  "127.0.0.1:8080",
			wantPut:     true,
			wantPresent: true,
			wantValue:   true,
		},
		{
			name:        "removed config while updating addresses omits useSocks5Proxy",
			initial:     "true",
			raw:         nil,
			newAddress:  "127.0.0.1:7891",
			wantPut:     true,
			wantPresent: false,
		},
		{
			name:        "removed config only makes no update",
			initial:     "true",
			raw:         nil,
			newAddress:  "127.0.0.1:8080",
			wantPut:     false,
			wantPresent: false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var putBody map[string]interface{}
			putCount := 0
			handler := func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPut && r.URL.Path == "/v1/services/svc-unit-1":
					if err := json.NewDecoder(r.Body).Decode(&putBody); err != nil {
						http.Error(w, err.Error(), http.StatusBadRequest)
						return
					}
					putCount++
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success"}`))
				case r.Method == http.MethodGet && r.URL.Path == "/v1/services/svc-unit-1":
					useSocks5Proxy := tc.initial
					if tc.wantPut && tc.wantPresent {
						useSocks5Proxy = fmt.Sprint(tc.wantValue)
					}
					_, _ = w.Write([]byte(fmt.Sprintf(`{"code":"Ok","message":"success","data":{"serviceId":"svc-unit-1","sourceType":"VIP","name":"unit-svc","useSocks5Proxy":%s}}`, useSocks5Proxy)))
				default:
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
				}
			}
			c := newUnitApigServiceClient(t, handler)
			rt := apig.ResourceService()
			configAttrs := map[string]interface{}{
				"service_name":            "unit-svc",
				"source_type":             "VIP",
				"gateway_id":              "gw-unit",
				"addresses":               []interface{}{tc.newAddress},
				"resource_group_id":       "rg-unit",
				"protocol":                "HTTP",
				"healthy_panic_threshold": 50,
			}
			rawValues := map[string]cty.Value{
				"service_name":            cty.StringVal("unit-svc"),
				"source_type":             cty.StringVal("VIP"),
				"gateway_id":              cty.StringVal("gw-unit"),
				"addresses":               cty.ListVal([]cty.Value{cty.StringVal(tc.newAddress)}),
				"resource_group_id":       cty.StringVal("rg-unit"),
				"protocol":                cty.StringVal("HTTP"),
				"healthy_panic_threshold": cty.NumberIntVal(50),
				"use_socks5_proxy":        unitApigServiceUseSocks5ProxyRaw(tc.raw),
			}
			if tc.raw != nil {
				configAttrs["use_socks5_proxy"] = *tc.raw
			}
			state := &tfstate.InstanceState{
				ID: "svc-unit-1",
				Attributes: map[string]string{
					"service_name":               "unit-svc",
					"source_type":                "VIP",
					"gateway_id":                 "gw-unit",
					"addresses.#":                "1",
					"addresses.0":                "127.0.0.1:8080",
					"resource_group_id":          "rg-unit",
					"protocol":                   "HTTP",
					"healthy_panic_threshold":    "50",
					"health_check_config.#":      "0",
					"outlier_detection_config.#": "0",
					"use_socks5_proxy":           tc.initial,
				},
				RawConfig: unitApigServiceRawConfig(rt, rawValues),
			}
			diff, err := rt.Diff(context.Background(), state, tfstate.NewResourceConfigRaw(configAttrs), nil)
			if err != nil {
				t.Fatalf("ResourceService().Diff() error = %s", err)
			}
			nextState, diags := rt.Apply(context.Background(), state, diff, c)
			if diags.HasError() {
				t.Fatalf("ResourceService().Apply() diagnostics = %v", diags)
			}
			if nextState == nil {
				t.Fatal("ResourceService().Apply() returned nil state")
			}
			if tc.wantPut {
				if putCount != 1 {
					t.Fatalf("PUT count = %d, want 1", putCount)
				}
				value, present := putBody["useSocks5Proxy"]
				if present != tc.wantPresent {
					t.Fatalf("PUT useSocks5Proxy present = %v, want %v (body=%#v)", present, tc.wantPresent, putBody)
				}
				if tc.wantPresent && value.(bool) != tc.wantValue {
					t.Fatalf("PUT useSocks5Proxy = %v, want %v", value, tc.wantValue)
				}
				if tc.raw == nil && tc.newAddress != "127.0.0.1:8080" {
					addresses, ok := putBody["addresses"].([]interface{})
					if !ok || len(addresses) != 1 || addresses[0] != tc.newAddress {
						t.Fatalf("PUT addresses = %#v, want [%s]", putBody["addresses"], tc.newAddress)
					}
				}
			} else if putCount != 0 {
				t.Fatalf("PUT count = %d, want 0 for removal without other changes", putCount)
			}
		})
	}
}

func AlicloudApigServiceBasicDependence9199WithDataSource(name string) string {
	return AlicloudApigServiceBasicDependence9199(name) + `
data "alicloud_apig_services" "default" {
  ids = [alicloud_apig_service.default.id]
}
`
}

func AlicloudApigServiceBasicDependence10174WithDataSource(name string) string {
	return AlicloudApigServiceBasicDependence10174(name) + `
data "alicloud_apig_services" "default" {
  ids = [alicloud_apig_service.default.id]
}
`
}

// checkApigServiceUseSocks5ProxySemantics verifies that the resource and data
// source states follow the API response for useSocks5Proxy: an explicit
// boolean value is recorded as returned and an omitted or null value is
// recorded as false. The observed sourceType and whether the Describe response
// returned useSocks5Proxy (and its value) are logged for cross-type evidence.
func checkApigServiceUseSocks5ProxySemantics(t *testing.T, resourceAddr, dataSourceAddr string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceAddr]
		if !ok {
			return fmt.Errorf("can't find resource %s", resourceAddr)
		}
		raw, err := apig.NewService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeApigService(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("DescribeApigService(%s): %s", rs.Primary.ID, err)
		}
		want := false
		if v, present := raw["useSocks5Proxy"]; present && v != nil {
			b, isBool := v.(bool)
			if !isBool {
				return fmt.Errorf("DescribeApigService useSocks5Proxy = %#v, want bool", v)
			}
			want = b
			t.Logf("DescribeApigService sourceType=%v useSocks5Proxy present=%v value=%v", raw["sourceType"], true, want)
		} else {
			t.Logf("DescribeApigService sourceType=%v useSocks5Proxy omitted or null; provider records false", raw["sourceType"])
		}
		wantValue := fmt.Sprint(want)
		if err := resource.TestCheckResourceAttr(resourceAddr, "use_socks5_proxy", wantValue)(s); err != nil {
			return err
		}
		if dataSourceAddr == "" {
			return nil
		}
		if err := resource.TestCheckResourceAttr(dataSourceAddr, "services.#", "1")(s); err != nil {
			return err
		}
		return resource.TestCheckResourceAttr(dataSourceAddr, "services.0.use_socks5_proxy", wantValue)(s)
	}
}

func TestUnitAliCloudApigServiceUseSocks5ProxyReadResponses(t *testing.T) {
	testCases := []struct {
		name         string
		responseData string
		want         bool
	}{
		{
			name:         "omitted field records false",
			responseData: `{"serviceId":"svc-unit-1","sourceType":"DNS","name":"unit-svc","addresses":["127.0.0.1:8080"]}`,
			want:         false,
		},
		{
			name:         "null field records false",
			responseData: `{"serviceId":"svc-unit-1","sourceType":"DNS","name":"unit-svc","addresses":["127.0.0.1:8080"],"useSocks5Proxy":null}`,
			want:         false,
		},
		{
			name:         "explicit false records false",
			responseData: `{"serviceId":"svc-unit-1","sourceType":"DNS","name":"unit-svc","addresses":["127.0.0.1:8080"],"useSocks5Proxy":false}`,
			want:         false,
		},
		{
			name:         "explicit true records true",
			responseData: `{"serviceId":"svc-unit-1","sourceType":"DNS","name":"unit-svc","addresses":["127.0.0.1:8080"],"useSocks5Proxy":true}`,
			want:         true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler := func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodGet && r.URL.Path == "/v1/services/svc-unit-1" {
					_, _ = w.Write([]byte(`{"code":"Ok","message":"success","data":` + tc.responseData + `}`))
					return
				}
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"code":"NotFound","message":"unexpected path"}`))
			}
			c := newUnitApigServiceClient(t, handler)
			rt := apig.ResourceService()
			d := schema.TestResourceDataRaw(t, rt.Schema, map[string]interface{}{
				"service_name": "unit-svc",
				"source_type":  "DNS",
				"gateway_id":   "gw-unit",
				"addresses":    []interface{}{"127.0.0.1:8080"},
			})
			d.SetId("svc-unit-1")
			if err := rt.Read(d, c); err != nil {
				t.Fatalf("ResourceService().Read() error = %s", err)
			}
			// Read must explicitly write the resolved value: an omitted or null
			// response must not leave the attribute absent from state.
			attrs := d.State().Attributes
			got, ok := attrs["use_socks5_proxy"]
			if !ok || got != fmt.Sprint(tc.want) {
				t.Fatalf("state use_socks5_proxy = %q (present=%v), want %q; attributes=%#v", got, ok, fmt.Sprint(tc.want), attrs)
			}
		})
	}
}

// Test Apig Service. <<< Resource test cases, automatically generated.
