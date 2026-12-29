// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package apig_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	credentials "github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Apig Route. >>> Resource test cases, automatically generated.
// Case resource_Route_arr 12909
func TestAccAliCloudApigRoute_basic12909(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap12909)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence12909)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"services": []map[string]interface{}{
								{
									"port":       "8080",
									"protocol":   "HTTP",
									"weight":     "70",
									"service_id": "${alicloud_apig_service.route_svc_arr_1.id}",
									"version":    "",
								},
								{
									"port":       "8081",
									"protocol":   "HTTP",
									"weight":     "30",
									"service_id": "${alicloud_apig_service.route_svc_arr_2.id}",
									"version":    "",
								},
							},
							"scene": "MultiServiceByRatio",
						},
					},
					"description": "array route description",
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_arr.id}",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_arr.environments.0.environment_id}",
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/arr-path",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "h1",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "h2",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "q1",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "q2",
								},
							},
							"methods": []string{
								"GET", "POST", "PUT"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "array route description",
						"route_name":  name,
						"http_api_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "arr updated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "arr updated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/arr-updated",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v3",
									"name":  "h3",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v3",
									"name":  "q3",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"services": []map[string]interface{}{
								{
									"weight":     "100",
									"service_id": "${alicloud_apig_service.route_svc_arr_3.id}",
								},
							},
							"scene": "SingleService",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap12909 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence12909(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_arr" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_service" "route_svc_arr_1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_arr_2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_arr_3" {
  service_name = "${var.name}svc3"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "route_httpapi_arr" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "array test httpapi"
  base_path     = "/${var.name}"
}


`, name)
}

// Case resource_Route_test 12910
func TestAccAliCloudApigRoute_basic12910(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap12910)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence12910)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "Mock",
						},
					},
					"description": "test route description",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_pre.environments.0.environment_id}",
						},
					},
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_pre.id}",
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/test-path",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test route description",
						"route_name":  name,
						"http_api_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "updated route description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "updated route description",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/updated-path",
								},
							},
							"methods": []string{
								"GET", "POST"},
							"ignore_uri_case": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap12910 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence12910(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_pre" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = format("%%sgw", var.name)
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_domain" "route_domain_pre" {
  domain_name = format("%%s.example.com", var.name)
  force_https = false
  protocol    = "HTTP"
}

resource "alicloud_apig_http_api" "route_httpapi_pre" {
  http_api_name = format("%%sapi", var.name)
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "test description for cspec route"
  base_path     = format("/%%s", var.name)
}


`, name)
}

// Case resource_Route_svc 12911
func TestAccAliCloudApigRoute_basic12911(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap12911)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence12911)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"services": []map[string]interface{}{
								{
									"port":       "80",
									"protocol":   "HTTP",
									"weight":     "100",
									"service_id": "${alicloud_apig_service.route_svc_svc_1.id}",
								},
							},
							"scene": "SingleService",
						},
					},
					"description": "svc route description",
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_svc.id}",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_svc.environments.0.environment_id}",
						},
					},
					"domain_ids": []string{
						"${alicloud_apig_domain.route_domain_svc.id}"},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/svc-path",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "custom-val",
									"name":  "x-custom",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "active",
									"name":  "filter",
								},
							},
							"methods": []string{
								"GET", "POST"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":  "svc route description",
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "svc updated description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "svc updated description",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.route_svc_svc_2.id}",
								},
							},
							"scene": "SingleService",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/svc-updated",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "updated",
									"name":  "x-updated",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "1",
									"name":  "page",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap12911 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence12911(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_svc" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_domain" "route_domain_svc" {
  domain_name = "${var.name}.example.com"
  force_https = false
  protocol    = "HTTP"
}

resource "alicloud_apig_service" "route_svc_svc_1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_svc.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_svc_2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_svc.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "route_httpapi_svc" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "svc test httpapi"
  base_path     = "/${var.name}"
}


`, name)
}

// Case resource_Route_alt2 12912
func TestAccAliCloudApigRoute_basic12912(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap12912)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence12912)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "Mock",
						},
					},
					"description": "alt2 route description",
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_alt2.id}",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_alt2.environments.0.environment_id}",
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/alt2-path",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "test",
									"name":  "x-test",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "test",
									"name":  "q",
								},
							},
							"methods": []string{
								"GET", "POST"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "alt2 route description",
						"route_name":  name,
						"http_api_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "alt2 updated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "alt2 updated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/alt2-updated",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap12912 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence12912(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_alt2" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = format("%%sgw", var.name)
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_http_api" "route_httpapi_alt2" {
  http_api_name = format("%%sapi", var.name)
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "alt2 test httpapi"
  base_path     = format("/%%s", var.name)
}


`, name)
}

// Case resource_Route_arr2 12913
func TestAccAliCloudApigRoute_basic12913(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap12913)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence12913)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"services": []map[string]interface{}{
								{
									"port":       "80",
									"protocol":   "HTTP",
									"weight":     "100",
									"service_id": "${alicloud_apig_service.route_svc_arr2_1.id}",
								},
							},
							"scene": "SingleService",
						},
					},
					"description": "array2 route description",
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_arr2.id}",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_arr2.environments.0.environment_id}",
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/arr2-path",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "h1",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "h2",
								},
								{
									"type":  "Regex",
									"value": "v3",
									"name":  "h3",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "q1",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "q2",
								},
								{
									"type":  "Regex",
									"value": "v3",
									"name":  "q3",
								},
							},
							"methods": []string{
								"GET", "POST", "PUT", "DELETE"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "array2 route description",
						"route_name":  name,
						"http_api_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "arr2 updated",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "arr2 updated",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/arr2-updated",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v-new",
									"name":  "h-new",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v-new",
									"name":  "q-new",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "true",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"services": []map[string]interface{}{
								{
									"weight":     "50",
									"service_id": "${alicloud_apig_service.route_svc_arr2_2.id}",
								},
								{
									"weight":     "50",
									"service_id": "${alicloud_apig_service.route_svc_arr2_3.id}",
								},
							},
							"scene": "MultiServiceByRatio",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap12913 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence12913(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_arr2" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_service" "route_svc_arr2_1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr2.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_arr2_2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr2.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_arr2_3" {
  service_name = "${var.name}svc3"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr2.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "route_httpapi_arr2" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "array2 test httpapi"
  base_path     = "/${var.name}"
}


`, name)
}

// Case resource_Route_alt3 12914
func TestAccAliCloudApigRoute_basic12914(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap12914)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence12914)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "Mock",
						},
					},
					"description": "alt3 route description",
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_alt3.id}",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_alt3.environments.0.environment_id}",
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/alt3-path",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "alt3 route description",
						"route_name":  name,
						"http_api_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap12914 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence12914(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_alt3" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = format("%%sgw", var.name)
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_http_api" "route_httpapi_alt3" {
  http_api_name = format("%%sapi", var.name)
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "alt3 test httpapi"
  base_path     = format("/%%s", var.name)
}


`, name)
}

// Case test-route-singleservice 8931
func TestAccAliCloudApigRoute_basic8931(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap8931)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence8931)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "SingleService",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
								},
							},
						},
					},
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
						},
					},
					"route_name": name,
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/",
								},
							},
							"methods": []string{
								"GET"},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "k1",
									"value": "v1",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "p1",
									"value": "v1",
								},
							},
						},
					},
					"http_api_id": "${alicloud_apig_http_api.defaultapi.id}",
					"domain_ids": []string{
						"${alicloud_apig_domain.defaultdomain.id}"},
					"description": "test-route",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
						"description":  "test-route",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "true",
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v1",
								},
							},
							"methods": []string{
								"POST", "GET", "PUT"},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "k1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "k2",
									"value": "v2",
								},
								{
									"type":  "Exact",
									"name":  "k3",
									"value": "v3",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "p1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "p2",
									"value": "v2",
								},
								{
									"type":  "Exact",
									"name":  "p3",
									"value": "v3",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
									"weight":     "20",
								},
								{
									"service_id": "${alicloud_apig_service.defaultservice2.id}",
									"weight":     "80",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "true",
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/v1",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "k1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "k2",
									"value": "v2",
								},
							},
							"methods": []string{
								"GET", "POST"},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "p1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "p2",
									"value": "v2",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "SingleService",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v2",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap8931 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence8931(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "protocol" {
  default = "HTTP"
}

variable "dns_address" {
  default = "httpbin.org:80"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "defaultgateway" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
}

resource "alicloud_apig_domain" "defaultdomain" {
  domain_name = "${var.name}.example.com"
  protocol    = "HTTP"
}

resource "alicloud_apig_service" "defaultservice1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_service" "defaultservice2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_http_api" "defaultapi" {
  http_api_name = "${var.name}api"
  type          = "Http"
  description   = "test api"
  protocols     = ["${var.protocol}"]
}


`, name)
}

// Case test-route-multiservice 8980
func TestAccAliCloudApigRoute_basic8980(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap8980)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence8980)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
									"weight":     "20",
									"port":       "80",
									"protocol":   "HTTP",
								},
								{
									"weight":     "80",
									"service_id": "${alicloud_apig_service.defaultservice2.id}",
								},
							},
						},
					},
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
						},
					},
					"route_name": name,
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/",
								},
							},
							"methods": []string{
								"GET"},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "k1",
									"value": "v1",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "p1",
									"value": "v1",
								},
							},
							"ignore_uri_case": "false",
						},
					},
					"http_api_id": "${alicloud_apig_http_api.defaultapi.id}",
					"domain_ids": []string{
						"${alicloud_apig_domain.defaultdomain.id}"},
					"description": "test-route",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
						"description":  "test-route",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
									"weight":     "50",
								},
								{
									"service_id": "${alicloud_apig_service.defaultservice2.id}",
									"weight":     "20",
								},
								{
									"service_id": "${alicloud_apig_service.defaultservice3.id}",
									"weight":     "30",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "true",
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v1",
								},
							},
							"methods": []string{
								"POST", "GET", "PUT"},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "k1",
									"value": "v1",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "p1",
									"value": "v1",
								},
							},
						},
					},
					"description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "SingleService",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v2",
								},
							},
							"ignore_uri_case": "false",
							"methods":         []string{},
						},
					},
					"description": "test-route",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test-route",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap8980 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence8980(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "protocol" {
  default = "HTTP"
}

variable "dns_address" {
  default = "httpbin.org:80"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "defaultgateway" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
}

resource "alicloud_apig_domain" "defaultdomain" {
  domain_name = "${var.name}.example.com"
  protocol    = "HTTP"
}

resource "alicloud_apig_service" "defaultservice1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_service" "defaultservice2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_service" "defaultservice3" {
  service_name = "${var.name}svc3"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_http_api" "defaultapi" {
  http_api_name = "${var.name}api"
  type          = "Http"
  description   = "test api"
  protocols     = ["${var.protocol}"]
}


`, name)
}

// Case test-route-updatedomain 8981
func TestAccAliCloudApigRoute_basic8981(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap8981)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence8981)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
									"weight":     "20",
									"port":       "80",
									"protocol":   "HTTP",
								},
								{
									"weight":     "80",
									"service_id": "${alicloud_apig_service.defaultservice2.id}",
								},
							},
						},
					},
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
						},
					},
					"route_name": name,
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/",
								},
							},
							"methods": []string{
								"GET"},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "k1",
									"value": "v1",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "p1",
									"value": "v1",
								},
							},
							"ignore_uri_case": "false",
						},
					},
					"http_api_id": "${alicloud_apig_http_api.defaultapi.id}",
					"domain_ids": []string{
						"${alicloud_apig_domain.defaultdomain.id}"},
					"description": "test-route",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
						"description":  "test-route",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
									"weight":     "50",
								},
								{
									"service_id": "${alicloud_apig_service.defaultservice2.id}",
									"weight":     "20",
								},
								{
									"service_id": "${alicloud_apig_service.defaultservice3.id}",
									"weight":     "30",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "true",
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v1",
								},
							},
							"methods": []string{
								"POST", "GET", "PUT"},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "k1",
									"value": "v1",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "p1",
									"value": "v1",
								},
							},
						},
					},
					"description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "test",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "SingleService",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "false",
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap8981 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence8981(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "protocol" {
  default = "HTTP"
}

variable "dns_address" {
  default = "httpbin.org:80"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "defaultgateway" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
}

resource "alicloud_apig_domain" "defaultdomain" {
  domain_name = "${var.name}a.example.com"
  protocol    = "HTTP"
}

resource "alicloud_apig_domain" "defaultdomain2" {
  domain_name = "${var.name}b.example.com"
  protocol    = "HTTP"
}

resource "alicloud_apig_domain" "defaultdomain3" {
  domain_name = "${var.name}c.example.com"
  protocol    = "HTTP"
}

resource "alicloud_apig_service" "defaultservice1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_service" "defaultservice2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_service" "defaultservice3" {
  service_name = "${var.name}svc3"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_http_api" "defaultapi" {
  http_api_name = "${var.name}api"
  type          = "Http"
  description   = "test api"
  protocols     = ["${var.protocol}"]
}


`, name)
}

// Case test-route-singleservice_副本1732859242408 9263
func TestAccAliCloudApigRoute_basic9263(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMap9263)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependence9263)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "SingleService",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
								},
							},
						},
					},
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
						},
					},
					"route_name": name,
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/",
								},
							},
							"methods": []string{
								"GET"},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "k1",
									"value": "v1",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "p1",
									"value": "v1",
								},
							},
						},
					},
					"http_api_id": "${alicloud_apig_http_api.defaultapi.id}",
					"domain_ids": []string{
						"${alicloud_apig_domain.defaultdomain.id}"},
					"description": "test-route",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
						"description":  "test-route",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "true",
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v1",
								},
							},
							"methods": []string{
								"POST", "GET", "PUT"},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "k1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "k2",
									"value": "v2",
								},
								{
									"type":  "Exact",
									"name":  "k3",
									"value": "v3",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"name":  "p1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "p2",
									"value": "v2",
								},
								{
									"type":  "Exact",
									"name":  "p3",
									"value": "v3",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
									"weight":     "20",
								},
								{
									"service_id": "${alicloud_apig_service.defaultservice2.id}",
									"weight":     "80",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"ignore_uri_case": "true",
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/v1",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "k1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "k2",
									"value": "v2",
								},
							},
							"methods": []string{
								"GET", "POST"},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"name":  "p1",
									"value": "v1",
								},
								{
									"type":  "Exact",
									"name":  "p2",
									"value": "v2",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "SingleService",
							"services": []map[string]interface{}{
								{
									"service_id": "${alicloud_apig_service.defaultservice1.id}",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "/v2",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMap9263 = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependence9263(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "protocol" {
  default = "HTTP"
}

variable "dns_address" {
  default = "httpbin.org:80"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "defaultgateway" {
  network_access_config {
    type = "Intranet"
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
}

resource "alicloud_apig_domain" "defaultdomain" {
  domain_name = "${var.name}.example.com"
  protocol    = "HTTP"
}

resource "alicloud_apig_service" "defaultservice1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_service" "defaultservice2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.defaultgateway.id
  addresses    = ["${var.dns_address}"]
}

resource "alicloud_apig_http_api" "defaultapi" {
  http_api_name = "${var.name}api"
  type          = "Http"
  description   = "test api"
  protocols     = ["${var.protocol}"]
}


`, name)
}

// Test Apig Route domain_ids attribute (scene=Mock, does not depend on apig_service).
func TestAccAliCloudApigRoute_domainIds(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMapDomainIds)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependenceDomainIds)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{"scene": "Mock"},
					},
					"description": "domain_ids coverage",
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_dids.id}",
					"environment_info": []map[string]interface{}{
						{"environment_id": "${alicloud_apig_gateway.route_gateway_dids.environments.0.environment_id}"},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{"type": "Prefix", "value": "/dids"},
							},
							"methods":         []string{"GET"},
							"ignore_uri_case": "false",
						},
					},
					"domain_ids": []string{
						"${alicloud_apig_domain.route_domain_dids_a.id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":  "domain_ids coverage",
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"domain_ids": []string{
						"${alicloud_apig_domain.route_domain_dids_a.id}",
						"${alicloud_apig_domain.route_domain_dids_b.id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"domain_ids.#": "2",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids"},
			},
		},
	})
}

var AlicloudApigRouteMapDomainIds = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

func AlicloudApigRouteBasicDependenceDomainIds(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_dids" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = format("%%sgw", var.name)
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_domain" "route_domain_dids_a" {
  domain_name = format("%%sa.example.com", var.name)
  force_https = false
  protocol    = "HTTP"
}

resource "alicloud_apig_domain" "route_domain_dids_b" {
  domain_name = format("%%sb.example.com", var.name)
  force_https = false
  protocol    = "HTTP"
}

resource "alicloud_apig_http_api" "route_httpapi_dids" {
  http_api_name = format("%%sapi", var.name)
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "dids test httpapi"
  base_path     = format("/%%s", var.name)
}


`, name)
}

// Convergent member-order coverage for route.backend.services,
// route.match.headers, route.match.query_params, route.match.methods and
// route.domain_ids. Each step reorders exactly one TypeList over the same
// resource; the post-apply plan must stay empty.
func TestAccAliCloudApigRoute_memberOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMapMemberOrder)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependenceMemberOrder)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"route_name":  name,
					"description": "member order route",
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_arr.id}",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_arr.environments.0.environment_id}",
						},
					},
					"domain_ids": []string{
						"${alicloud_apig_domain.route_domain_mo_1.id}",
						"${alicloud_apig_domain.route_domain_mo_2.id}",
					},
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"port":       "8080",
									"protocol":   "HTTP",
									"weight":     "70",
									"service_id": "${alicloud_apig_service.route_svc_arr_1.id}",
								},
								{
									"port":       "8081",
									"protocol":   "HTTP",
									"weight":     "30",
									"service_id": "${alicloud_apig_service.route_svc_arr_2.id}",
								},
							},
						},
					},
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/mo",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "x-a",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "x-b",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "q-a",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "q-b",
								},
							},
							"methods":         []string{"GET", "POST"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backend.0.services.#":   "2",
						"match.0.headers.#":      "2",
						"match.0.query_params.#": "2",
						"match.0.methods.#":      "2",
						"domain_ids.#":           "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "MultiServiceByRatio",
							"services": []map[string]interface{}{
								{
									"port":       "8081",
									"protocol":   "HTTP",
									"weight":     "30",
									"service_id": "${alicloud_apig_service.route_svc_arr_2.id}",
								},
								{
									"port":       "8080",
									"protocol":   "HTTP",
									"weight":     "70",
									"service_id": "${alicloud_apig_service.route_svc_arr_1.id}",
								},
							},
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"backend.0.services.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/mo",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "x-b",
								},
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "x-a",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "q-a",
								},
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "q-b",
								},
							},
							"methods":         []string{"GET", "POST"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"match.0.headers.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/mo",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "x-b",
								},
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "x-a",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "q-b",
								},
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "q-a",
								},
							},
							"methods":         []string{"GET", "POST"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"match.0.query_params.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/mo",
								},
							},
							"headers": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "x-b",
								},
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "x-a",
								},
							},
							"query_params": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "v2",
									"name":  "q-b",
								},
								{
									"type":  "Exact",
									"value": "v1",
									"name":  "q-a",
								},
							},
							"methods":         []string{"POST", "GET"},
							"ignore_uri_case": "false",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"match.0.methods.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"domain_ids": []string{
						"${alicloud_apig_domain.route_domain_mo_2.id}",
						"${alicloud_apig_domain.route_domain_mo_1.id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"domain_ids.#": "2",
					}),
				),
			},
		},
	})
}

var AlicloudApigRouteMapMemberOrder = map[string]string{}

func AlicloudApigRouteBasicDependenceMemberOrder(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_apig_gateway" "route_gateway_arr" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_service" "route_svc_arr_1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_arr_2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "route_httpapi_arr" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "array test httpapi"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_domain" "route_domain_mo_1" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  domain_name       = "${var.name}mo1.com"
  gateway_type      = "API"
  protocol           = "HTTP"
}

resource "alicloud_apig_domain" "route_domain_mo_2" {
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  domain_name       = "${var.name}mo2.com"
  gateway_type      = "API"
  protocol           = "HTTP"
}

`, name)
}

// Test Apig Route. <<< Resource test cases, automatically generated.

// Case resource_Route_deploy
func TestAccAliCloudApigRoute_deploy(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMapDeploy)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependenceDeploy)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "Mock",
						},
					},
					"description": "deploy route description",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_pre.environments.0.environment_id}",
						},
					},
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_pre.id}",
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/deploy-path",
								},
							},
							"methods": []string{
								"GET"},
							"ignore_uri_case": "false",
						},
					},
					"deploy": true,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "deploy route description",
						"route_name":  name,
						"http_api_id": acctest.CHECKSET,
						"deploy":      "true",
						"status":      "Deployed",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids", "deploy"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "deploy route updated description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "deploy route updated description",
						"deploy":      "true",
						"status":      "Deployed",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids", "deploy"},
			},
			{
				// `deploy` is intent-only: turning it off stops Terraform from
				// publishing the route, but the route itself stays Deployed
				// because APIG has no route-level undeploy API.
				Config: testAccConfig(map[string]interface{}{
					"deploy": false,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"deploy": "false",
						"status": "Deployed",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids", "deploy"},
			},
		},
	})
}

var AlicloudApigRouteMapDeploy = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

// AlicloudApigRouteBasicDependenceDeploy provisions the HTTP API with type
// Http, because BatchDeployHttpApiRoutes rejects Rest-type HTTP APIs with
// InvalidParameter.HttpApiTypeNotSupported (observed in ACC run 42305).
func AlicloudApigRouteBasicDependenceDeploy(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_pre" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = format("%%sgw", var.name)
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_http_api" "route_httpapi_pre" {
  http_api_name = format("%%sapi", var.name)
  protocols     = ["HTTP"]
  type          = "Http"
  description   = "test description for route deploy"
  base_path     = format("/%%s", var.name)
}

`, name)
}

// Case resource_Route_deployWithDomainIds
// Covers the publish branch where `domain_ids` is explicitly configured: the
// automatic environment default sub-domain binding must be skipped, and
// publishing must still reach the Deployed state using exactly the configured
// domain. The companion `route_domain_provider` route exposes the
// environment default sub-domain id via its computed `environment_info`.
func TestAccAliCloudApigRoute_deployWithDomainIds(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_route.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigRouteMapDeployWithDomainIds)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigRoute")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigRouteBasicDependenceDeployWithDomainIds)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      routeCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"backend": []map[string]interface{}{
						{
							"scene": "Mock",
						},
					},
					"description": "deploy with domain_ids description",
					"environment_info": []map[string]interface{}{
						{
							"environment_id": "${alicloud_apig_gateway.route_gateway_pre.environments.0.environment_id}",
						},
					},
					"route_name":  name,
					"http_api_id": "${alicloud_apig_http_api.route_httpapi_pre.id}",
					"match": []map[string]interface{}{
						{
							"path": []map[string]interface{}{
								{
									"type":  "Prefix",
									"value": "/deploy-dids-path",
								},
							},
							"methods":         []string{"GET"},
							"ignore_uri_case": "false",
						},
					},
					"deploy": true,
					"domain_ids": []string{
						"${alicloud_apig_route.route_domain_provider.environment_info.0.sub_domains.0.domain_id}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":  "deploy with domain_ids description",
						"route_name":   name,
						"http_api_id":  acctest.CHECKSET,
						"domain_ids.#": "1",
						"deploy":       "true",
						"status":       "Deployed",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids", "deploy"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "deploy with domain_ids updated description",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":  "deploy with domain_ids updated description",
						"domain_ids.#": "1",
						"deploy":       "true",
						"status":       "Deployed",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"domain_ids", "deploy"},
			},
		},
	})
}

var AlicloudApigRouteMapDeployWithDomainIds = map[string]string{
	"status":           acctest.CHECKSET,
	"create_time":      acctest.CHECKSET,
	"route_id":         acctest.CHECKSET,
	"gateway_status.%": acctest.CHECKSET,
	"update_time":      acctest.CHECKSET,
}

// AlicloudApigRouteBasicDependenceDeployWithDomainIds reuses the deploy
// dependence (dedicated VPC/VSwitch + gateway + Http-type HTTP API) and adds a
// companion route without `deploy`, whose computed `environment_info` exposes
// the environment default sub-domain id referenced by the target route.
func AlicloudApigRouteBasicDependenceDeployWithDomainIds(name string) string {
	return AlicloudApigRouteBasicDependenceDeploy(name) + `
resource "alicloud_apig_route" "route_domain_provider" {
  route_name = format("%sdp", var.name)
  http_api_id = alicloud_apig_http_api.route_httpapi_pre.id
  description = "route exposing the environment default sub-domain"

  backend {
    scene = "Mock"
  }

  environment_info {
    environment_id = alicloud_apig_gateway.route_gateway_pre.environments.0.environment_id
  }

  match {
    path {
      type  = "Prefix"
      value = "/domain-provider-path"
    }
    methods         = ["GET"]
    ignore_uri_case = false
  }
}
`
}

func newRouteDestroyUnitClient(t *testing.T, routeStatus int, routeBody string, parentStatus int, parentBody string) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, body := routeStatus, routeBody
		if !strings.Contains(r.URL.Path, "/routes/") {
			status, body = parentStatus, parentBody
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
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
	aliyunClient, err := client.NewClient(cfg)
	if err != nil {
		t.Fatalf("build unit client: %s", err)
	}
	endpoints.Store("apig", endpoint)
	return aliyunClient
}

// TestUnitApigRouteCheckDestroyAcceptsOnlyClassifiedNotFound guards the ACC
// destroy check. After the whole test config is destroyed the parent
// alicloud_apig_http_api is deleted together with the route, so GetHttpApiRoute
// answers DatabaseError.RecordNotFound; the check accepts that only after the
// parent HTTP API lookup confirms it is gone. The explicit route
// NotFound.RouteNotFound passes on its own, while a non-missing 404, an
// unverified RecordNotFound or a route that still exists must fail.
func TestUnitApigRouteCheckDestroyAcceptsOnlyClassifiedNotFound(t *testing.T) {
	const routeID = "http-api-1:route-1"
	state := &terraform.State{Modules: []*terraform.ModuleState{{
		Path: []string{"root"},
		Resources: map[string]*terraform.ResourceState{
			"alicloud_apig_route.default": {
				Type:    "alicloud_apig_route",
				Primary: &terraform.InstanceState{ID: routeID},
			},
		},
	}}}
	checkDestroy := func(routeStatus int, routeBody string, parentStatus int, parentBody string) error {
		aliyunClient := newRouteDestroyUnitClient(t, routeStatus, routeBody, parentStatus, parentBody)
		return routeCheckDestroyWith(apig.NewService(aliyunClient))(state)
	}
	const (
		routeNotFoundBody = `{"code":"NotFound.RouteNotFound","message":"route not found"}`
		routeMissingBody  = `{"code":"DatabaseError.RecordNotFound","message":"Record not found."}`
		parentExistsBody  = `{"code":"Ok","data":{"httpApiId":"http-api-1"}}`
	)

	t.Run("classified route NotFound passes destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, routeNotFoundBody, http.StatusOK, parentExistsBody); err != nil {
			t.Fatalf("routeCheckDestroy() error = %v, want nil for classified NotFound", err)
		}
	})

	t.Run("parent HTTP API verified gone passes destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, routeMissingBody, http.StatusNotFound, routeMissingBody); err != nil {
			t.Fatalf("routeCheckDestroy() error = %v, want nil after the parent API is verified gone", err)
		}
	})

	t.Run("route RecordNotFound with parent API still present fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, routeMissingBody, http.StatusOK, parentExistsBody); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure when the parent API still exists")
		}
	})

	t.Run("route RecordNotFound with failed parent lookup fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, routeMissingBody, http.StatusForbidden, `{"code":"AccessDenied","message":"denied"}`); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure when the parent lookup does not confirm absence")
		}
	})

	t.Run("route RecordNotFound with parent prefix code fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, routeMissingBody, http.StatusBadRequest, `{"code":"DatabaseError","message":"database error"}`); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure when the parent lookup only matches a prefix code")
		}
	})

	t.Run("route RecordNotFound with parent Data match fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, routeMissingBody, http.StatusBadRequest, `{"code":"InvalidParameter.ApiId","message":"bad api id","data":"DatabaseError.RecordNotFound"}`); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure when the parent lookup only matches response Data")
		}
	})

	t.Run("non-missing 404 fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, `{"code":"InvalidHttpApiId","message":"invalid http api"}`, http.StatusOK, parentExistsBody); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure for a non-missing 404")
		}
	})

	t.Run("other 404 code fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusNotFound, `{"code":"InvalidParameter.RouteId","message":"bad route id"}`, http.StatusOK, parentExistsBody); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure for an unclassified 404")
		}
	})

	t.Run("existing route fails destroy check", func(t *testing.T) {
		if err := checkDestroy(http.StatusOK, `{"code":"Ok","data":{"routeId":"route-1"}}`, http.StatusOK, parentExistsBody); err == nil {
			t.Fatalf("routeCheckDestroy() error = nil, want failure while the route still exists")
		}
	})
}

func routeCheckDestroy(state *terraform.State) error {
	aliyunClient := acctest.Provider.Meta().(*client.AliyunClient)
	return routeCheckDestroyWith(apig.NewService(aliyunClient))(state)
}

func routeCheckDestroyWith(service *apig.Service) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "alicloud_apig_route" {
				continue
			}
			_, err := service.DescribeApigRoute(rs.Primary.ID)
			if err == nil {
				return fmt.Errorf("the resource alicloud_apig_route %s was not destroyed", rs.Primary.ID)
			}
			if !apig.IsRouteGone(err) {
				return err
			}
		}
		return nil
	}
}
