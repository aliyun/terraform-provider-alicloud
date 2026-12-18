// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package apig_test

import (
	"fmt"
	"regexp"
	"testing"

	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	apig "github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test Apig Policy. >>> Resource test cases, automatically generated.
// Case policy_crud_test_0 13010
func TestAccAliCloudApigPolicy_basic13010(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMap13010)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence13010)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route.route_id}"},
					"policy_config":        "{\\\"unit\\\":\\\"Second\\\",\\\"limit\\\":100,\\\"responseStatusCode\\\":429}",
					"environment_id":       "${alicloud_apig_gateway.policy_gateway.environments.0.environment_id}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"environment_id":        acctest.CHECKSET,
						"policy_class_name":     "RateLimit",
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayRoute",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"unit\\\":\\\"Minute\\\",\\\"limit\\\":1000,\\\"responseStatusCode\\\":429}",
					"policy_name":   name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_config": acctest.CHECKSET,
						"policy_name":   name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_resource_ids", "attach_resource_type", "environment_id", "gateway_id"},
			},
		},
	})
}

var AlicloudApigPolicyMap13010 = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

func AlicloudApigPolicyBasicDependence13010(name string) string {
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

resource "alicloud_apig_gateway" "policy_gateway" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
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

resource "alicloud_apig_service" "policy_svc" {
  service_name = "${var.name}svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.policy_gateway.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "policy_api" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "policy test httpapi"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "policy_route" {
  route_name  = "${var.name}route"
  http_api_id = alicloud_apig_http_api.policy_api.id
  environment_info {
    environment_id = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/policy-path"
    }
  }
  backend {
    scene = "SingleService"
    services {
      port       = 8080
      protocol   = "HTTP"
      service_id = alicloud_apig_service.policy_svc.id
    }
  }
}


`, name)
}

// Case test-policy-service 9256
func TestAccAliCloudApigPolicy_basic9256(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMap9256)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence9256)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
					"environment_id":       "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
						"environment_id":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"bbbb\\\",\\\"enable\\\":false}",
					"policy_name":   name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_config": acctest.CHECKSET,
						"policy_name":   name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_resource_ids", "attach_resource_type", "environment_id", "gateway_id"},
			},
		},
	})
}

var AlicloudApigPolicyMap9256 = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

func AlicloudApigPolicyBasicDependence9256(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultvpc" {
        cidr_block = "192.168.0.0/16"
        vpc_name = "zhenyuan-test"
}

resource "alicloud_vswitch" "defaultvswitch" {
        vpc_id = "${alicloud_vpc.defaultvpc.id}"
        zone_id = "cn-hangzhou-b"
        cidr_block = "192.168.15.0/24"
        vswitch_name = "zhenyuan-test"
}

resource "alicloud_apig_gateway" "defaultgateway" {
            network_access_config  {
                type = "Intranet"
        }
            vswitch  {
                vswitch_id = "${alicloud_vswitch.defaultvswitch.id}"
        }
            zone_config  {
                select_option = "Auto"
        }
            vpc  {
                vpc_id = "${alicloud_vpc.defaultvpc.id}"
        }
        payment_type = "PayAsYouGo"
        gateway_name = "test"
        spec = "apigw.small.x1"
}


resource "alicloud_apig_service" "defaultservice" {
                        addresses = [            "httpbin.org:8080"         ]
            service_name = "zhenyuan-test-1787970491"
        source_type = "DNS"
        gateway_id = "${alicloud_apig_gateway.defaultgateway.id}"
}


`, name)
}

// Case test-policy-service 7105
func TestAccAliCloudApigPolicy_basic7105(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMap7105)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependence7105)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_service.defaultservice.id}"},
					"policy_config":        "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"aaaa\\\",\\\"enable\\\":true}",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.defaultgateway.id}",
					"attach_resource_type": "GatewayService",
					"policy_class_name":    "ServiceTls",
					"environment_id":       "${alicloud_apig_gateway.defaultgateway.environments.0.environment_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "1",
						"policy_config":         acctest.CHECKSET,
						"policy_name":           name,
						"gateway_id":            acctest.CHECKSET,
						"attach_resource_type":  "GatewayService",
						"policy_class_name":     "ServiceTls",
						"environment_id":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"policy_config": "{\\\"mode\\\":\\\"SIMPLE\\\",\\\"sni\\\":\\\"bbbb\\\",\\\"enable\\\":false}",
					"policy_name":   name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"policy_config": acctest.CHECKSET,
						"policy_name":   name + "_update",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"attach_resource_ids", "attach_resource_type", "environment_id", "gateway_id"},
			},
		},
	})
}

var AlicloudApigPolicyMap7105 = map[string]string{
	"policy_class_id": acctest.CHECKSET,
}

func AlicloudApigPolicyBasicDependence7105(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "defaultvpc" {
        cidr_block = "192.168.0.0/16"
        vpc_name = "zhenyuan-test"
}

resource "alicloud_vswitch" "defaultvswitch" {
        vpc_id = "${alicloud_vpc.defaultvpc.id}"
        zone_id = "cn-hangzhou-b"
        cidr_block = "192.168.15.0/24"
        vswitch_name = "zhenyuan-test"
}

resource "alicloud_apig_gateway" "defaultgateway" {
            network_access_config  {
                type = "Intranet"
        }
            vswitch  {
                vswitch_id = "${alicloud_vswitch.defaultvswitch.id}"
        }
            zone_config  {
                select_option = "Auto"
        }
            vpc  {
                vpc_id = "${alicloud_vpc.defaultvpc.id}"
        }
        payment_type = "PayAsYouGo"
        gateway_name = "test"
        spec = "apigw.small.x1"
}


resource "alicloud_apig_service" "defaultservice" {
                        addresses = [            "httpbin.org:8080"         ]
            service_name = "zhenyuan-test-1787970497"
        source_type = "DNS"
        gateway_id = "${alicloud_apig_gateway.defaultgateway.id}"
}


`, name)
}

// Convergent member-order coverage for policy.attach_resource_ids.
// Each step reorders exactly one TypeList over the same resource; the
// post-apply plan must stay empty.
func TestAccAliCloudApigPolicy_memberOrder(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_apig_policy.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudApigPolicyMapMemberOrder)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return apig.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeApigPolicy")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudApigPolicyBasicDependenceMemberOrder)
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
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route_1.route_id}",
						"${alicloud_apig_route.policy_route_2.route_id}",
					},
					"policy_config":        "{\\\"unit\\\":\\\"Second\\\",\\\"limit\\\":100,\\\"responseStatusCode\\\":429}",
					"environment_id":       "${alicloud_apig_gateway.policy_gateway.environments.0.environment_id}",
					"policy_class_name":    "RateLimit",
					"policy_name":          name,
					"gateway_id":           "${alicloud_apig_gateway.policy_gateway.id}",
					"attach_resource_type": "GatewayRoute",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "2",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"attach_resource_ids": []string{
						"${alicloud_apig_route.policy_route_2.route_id}",
						"${alicloud_apig_route.policy_route_1.route_id}",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"attach_resource_ids.#": "2",
					}),
				),
			},
		},
	})
}

var AlicloudApigPolicyMapMemberOrder = map[string]string{}

func AlicloudApigPolicyBasicDependenceMemberOrder(name string) string {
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

resource "alicloud_apig_gateway" "policy_gateway" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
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

resource "alicloud_apig_service" "policy_svc" {
  service_name = "${var.name}svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.policy_gateway.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "policy_api" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "policy member-order httpapi"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "policy_route_1" {
  route_name  = "${var.name}route1"
  http_api_id = alicloud_apig_http_api.policy_api.id
  environment_info {
    environment_id = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/p1"
    }
  }
  backend {
    scene = "SingleService"
    services {
      port       = 8080
      protocol   = "HTTP"
      service_id = alicloud_apig_service.policy_svc.id
    }
  }
}

resource "alicloud_apig_route" "policy_route_2" {
  route_name  = "${var.name}route2"
  http_api_id = alicloud_apig_http_api.policy_api.id
  environment_info {
    environment_id = alicloud_apig_gateway.policy_gateway.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/p2"
    }
  }
  backend {
    scene = "SingleService"
    services {
      port       = 8080
      protocol   = "HTTP"
      service_id = alicloud_apig_service.policy_svc.id
    }
  }
}

`, name)
}

// Standalone policy coverage: the policy is created without the attach
// fields (v2 CreatePolicy), mounted by alicloud_apig_policy_attachment
// resources, updated in place through the v2 UpdatePolicy API, and imported
// back with a plan-clean state. Dropping one attachment must leave the
// policy and the other attachment untouched, and importing either resource
// must not adopt the mounts the other one manages.
func TestAccAliCloudApigPolicyStandalone(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccapig%d", rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		IDRefreshName:            "alicloud_apig_policy.default",
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckApigStandalonePolicyDestroy,
		Steps: []resource.TestStep{
			// A standalone policy cannot be created without a name: the v2
			// CreatePolicy body requires name, so the plan must reject the
			// configuration instead of letting apply send a request the
			// service answers with 400.
			{
				Config: testAccApigStandalonePolicyNoNameConfig(),
				ExpectError: regexp.MustCompile(
					`'policy_name' is required when 'attach_resource_type' and 'attach_resource_ids' are omitted`),
			},
			{
				Config: testAccApigStandalonePolicyConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "id"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_class_name", "RateLimit"),
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "policy_class_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.first", "id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.second", "id"),
				),
			},
			// Update the policy in place through the v2 UpdatePolicy API while
			// dropping the second attachment: the policy and the first
			// attachment must survive untouched.
			{
				Config: testAccApigStandalonePolicyUpdateConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_apig_policy.default", "policy_name", name+"policy_update"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy.default", "policy_class_id"),
					resource.TestCheckResourceAttrSet("alicloud_apig_policy_attachment.first", "id"),
					resource.TestCheckResourceAttrPair("alicloud_apig_policy_attachment.first", "policy_id", "alicloud_apig_policy.default", "id"),
				),
			},
			// The name cannot be removed from an existing standalone policy
			// either: the v2 UpdatePolicy body requires name, so removing it
			// is rejected at plan time instead of sending an empty name.
			{
				Config: testAccApigStandalonePolicyUpdateNoNameConfig(name),
				ExpectError: regexp.MustCompile(
					`'policy_name' is required when 'attach_resource_type' and 'attach_resource_ids' are omitted`),
			},
			// Importing the policy must verify against the full config: the
			// state carries only what GetPolicy returns, so the import never
			// adopts the mounts the attachments manage.
			{
				ResourceName:      "alicloud_apig_policy.default",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "alicloud_apig_policy_attachment.first",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckApigStandalonePolicyDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	service := apig.NewService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_policy" {
			continue
		}

		if _, err := service.DescribeApigPolicy(rs.Primary.ID); err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return fmt.Errorf("CheckDestroy (DescribeApigPolicy %s): %s", rs.Primary.ID, err)
		}
		return fmt.Errorf("policy %s still exists", rs.Primary.ID)
	}
	return nil
}

// testAccApigStandalonePolicyChain builds the dependency chain without the
// policy and its attachments: gateway (provides the environment) and two
// HTTP APIs the policy gets mounted on.
func testAccApigStandalonePolicyChain(name string) string {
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

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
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

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "standalone policy test http api"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_http_api" "second" {
  http_api_name = "${var.name}api2"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "standalone policy test second http api"
  base_path     = "/${var.name}2"
}

`, name)
}

// testAccApigStandalonePolicyConfig creates the policy without the attach
// fields and mounts it on both HTTP APIs through two attachments.
func testAccApigStandalonePolicyConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
}

resource "alicloud_apig_policy_attachment" "first" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}

resource "alicloud_apig_policy_attachment" "second" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.second.id
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
}

// testAccApigStandalonePolicyUpdateConfig updates the policy name and config
// in place and keeps only the first attachment.
func testAccApigStandalonePolicyUpdateConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy_update"
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Minute\",\"limit\":1000,\"responseStatusCode\":429}"
}

resource "alicloud_apig_policy_attachment" "first" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
}

// testAccApigStandalonePolicyNoNameConfig is a standalone policy without
// policy_name: the plan must reject it, because the v2 CreatePolicy body
// requires name and apply must not send a nameless request.
func testAccApigStandalonePolicyNoNameConfig() string {
	return `
resource "alicloud_apig_policy" "default" {
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Second\",\"limit\":100,\"responseStatusCode\":429}"
}
`
}

// testAccApigStandalonePolicyUpdateNoNameConfig is the update config without
// policy_name: the v2 UpdatePolicy body requires name, so removing the name
// from an existing standalone policy must be rejected at plan time instead of
// sending an empty name.
func testAccApigStandalonePolicyUpdateNoNameConfig(name string) string {
	return fmt.Sprintf(`
%s
resource "alicloud_apig_policy" "default" {
  policy_class_name = "RateLimit"
  policy_config     = "{\"unit\":\"Minute\",\"limit\":1000,\"responseStatusCode\":429}"
}

resource "alicloud_apig_policy_attachment" "first" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}
`, testAccApigStandalonePolicyChain(name))
}

// Test Apig Policy. <<< Resource test cases, automatically generated.
