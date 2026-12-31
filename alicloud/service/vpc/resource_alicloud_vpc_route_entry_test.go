package vpc_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// collection-order: bypass next_hops -- pre-existing attribute not modified by this change (only nexthop_type enum and IPv6 destination ID parsing changed)
// collection-order: bypass route_publish_targets -- pre-existing attribute; simultaneous ECR reorder targets are not constructible because each target must be VPC-associated and the second association returns ResourceAlreadyExist.VpcId
// Test Vpc RouteEntry. >>> Resource test cases, automatically generated.
// Case RouteEntry单跳预发 10324
func TestAccAliCloudVpcRouteEntry_basic10324(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_entry.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteEntryMap10324)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteEntry")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccvpc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcRouteEntryBasicDependence10324)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.DomesticSite)
			testAccPreCheckWithRegions(t, true, []config.Region{"ap-northeast-1"})
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"nexthop_type":           "Ipv4Gateway",
					"route_table_id":         "${alicloud_vpc.defaultVpc.route_table_id}",
					"route_entry_name":       name,
					"nexthop_id":             "${alicloud_vpc_ipv4_gateway.defaultIpv4Gateway.id}",
					"destination_cidr_block": "1.1.1.1/32",
					"depends_on":             []string{"alicloud_vpc_ipv4_gateway.defaultIpv4Gateway"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nexthop_type":           "Ipv4Gateway",
						"route_table_id":         acctest.CHECKSET,
						"route_entry_name":       name,
						"nexthop_id":             acctest.CHECKSET,
						"destination_cidr_block": "1.1.1.1/32",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nexthop_type":     "HaVip",
					"route_entry_name": name + "_update",
					"nexthop_id":       "${alicloud_havip.defaultHavip.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nexthop_type":     "HaVip",
						"route_entry_name": name + "_update",
						"nexthop_id":       acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name + "_update",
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

var AlicloudVpcRouteEntryMap10324 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudVpcRouteEntryBasicDependence10324(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  vpc_name   = "TFRouteEntry1"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "defaultVswitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = data.alicloud_zones.default.zones.0.id
  cidr_block   = "192.168.0.0/24"
  vswitch_name = "TFRouteEntry1"
}

resource "alicloud_vpc_ipv4_gateway" "defaultIpv4Gateway" {
  ipv4_gateway_name = "TFRouteEntry"
  vpc_id            = alicloud_vpc.defaultVpc.id
  enabled           = true
}

resource "alicloud_havip" "defaultHavip" {
  vswitch_id  = alicloud_vswitch.defaultVswitch.id
  ha_vip_name = "TFRouteEntry1"
}


`, name)
}

func TestAccAliCloudVPCVpcRouteEntry_basic1(t *testing.T) {
	t.Skip("Skipping: depends on hardcoded router interface IDs (ri-bp13h9zi93400onfxmnmc) that may not exist")
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_entry.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteEntryMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteEntry")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccvpc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcRouteEntryBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"route_table_id": "vtb-bp11pzfej88uvbu2cb9gr",
					"description":    "1.1.1.1/32",
					"next_hops": []map[string]interface{}{
						{
							"nexthop_type": "RouterInterface",
							"nexthop_id":   "ri-bp13h9zi93400onfxmnmc",
							"weight":       "100",
						},
						{
							"nexthop_type": "RouterInterface",
							"nexthop_id":   "ri-bp1q6pci7f128etm4rzg9",
							"weight":       "100",
						},
					},
					"route_entry_name":       name,
					"destination_cidr_block": "10.1.1.2/32",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_table_id":         acctest.CHECKSET,
						"description":            "1.1.1.1/32",
						"next_hops.#":            "2",
						"route_entry_name":       name,
						"destination_cidr_block": "10.1.1.2/32",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_publish_targets": []map[string]interface{}{
						{
							"target_type":        "ECR",
							"target_instance_id": "ecr-jvp19bb8mrhdnc7fep",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_publish_targets.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_publish_targets": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_publish_targets.#": "0",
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

func TestAccAliCloudVPCVpcRouteEntry_basic2(t *testing.T) {
	t.Skip("Skipping: depends on hardcoded route table (vtb-bp11pzfej88uvbu2cb9gr) and IPv4 gateway (ipv4gw-bp1wvf0vp9zyr1ziel0nw) IDs")
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_entry.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteEntryMap1)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteEntry")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccvpc%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcRouteEntryBasicDependence1)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccPreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"nexthop_type":           "Ipv4Gateway",
					"route_table_id":         "vtb-bp11pzfej88uvbu2cb9gr",
					"route_entry_name":       name,
					"nexthop_id":             "ipv4gw-bp1wvf0vp9zyr1ziel0nw",
					"destination_cidr_block": "1.1.1.1/32",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nexthop_type":           "Ipv4Gateway",
						"route_table_id":         acctest.CHECKSET,
						"route_entry_name":       name,
						"nexthop_id":             acctest.CHECKSET,
						"destination_cidr_block": "1.1.1.1/32",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_publish_targets": []map[string]interface{}{
						{
							"target_type":        "ECR",
							"target_instance_id": "ecr-jvp19bb8mrhdnc7fep",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_publish_targets.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_publish_targets": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_publish_targets.#": "0",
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

var AlicloudVpcRouteEntryMap1 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudVpcRouteEntryBasicDependence1(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

`, name)
}

func TestAccAliCloudVpcRouteEntry_routeTargetGroup(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_entry.default"
	routeTargetGroupId := "alicloud_vpc_route_target_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteEntryMap10324)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteEntry")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-rtg-re%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcRouteEntryRouteTargetGroupDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			testAccPreCheckWithRegions(t, true, []config.Region{"ap-northeast-1"})
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"nexthop_type":           "RouteTargetGroup",
					"route_table_id":         "${alicloud_vpc.defaultVpc.route_table_id}",
					"route_entry_name":       name,
					"nexthop_id":             "${alicloud_vpc_route_target_group.default.id}",
					"destination_cidr_block": "2001:db8:ff00::/64",
					"depends_on": []string{
						"alicloud_vpc_route_target_group.default",
						"alicloud_express_connect_router_vpc_association.default",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nexthop_type":           "RouteTargetGroup",
						"route_table_id":         acctest.CHECKSET,
						"route_entry_name":       name,
						"destination_cidr_block": "2001:db8:ff00::/64",
						"status":                 "Available",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "nexthop_id", routeTargetGroupId, "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_entry_name": name + "-update",
					"description":      name + "-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_entry_name": name + "-update",
						"description":      name + "-update",
						"status":           "Available",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "nexthop_id", routeTargetGroupId, "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_publish_targets": []map[string]interface{}{
						{
							"target_type":        "ECR",
							"target_instance_id": "${alicloud_express_connect_router_express_connect_router.default.id}",
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_publish_targets.#": "1",
						"status":                  "Available",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "route_publish_targets.0.target_instance_id", "alicloud_express_connect_router_express_connect_router.default", "id"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"route_publish_targets": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_publish_targets.#": "0",
						"status":                  "Available",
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

// AlicloudVpcRouteEntryRouteTargetGroupDependence stacks a DualStack route
// target group (two gateway load balancer endpoint members) on a dual-stack
// VPC fixture; the route entry under test points at this group. The VPC and
// vSwitches have IPv6 enabled (distinct ipv6_cidr_block_mask slots) and the
// GWLB load balancers, endpoint services and GatewayLoadBalancer endpoints are
// DualStack so the members support IPv6 (account-level whitelist required for
// GWLB DualStack in the region). Region: ap-northeast-1.
func AlicloudVpcRouteEntryRouteTargetGroupDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}


data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  vpc_name    = var.name
  cidr_block  = "192.168.0.0/16"
  enable_ipv6 = true
}

resource "alicloud_vswitch" "vswitchA" {
  vpc_id               = alicloud_vpc.defaultVpc.id
  zone_id              = data.alicloud_zones.default.zones.0.id
  cidr_block           = "192.168.0.0/24"
  enable_ipv6          = true
  ipv6_cidr_block_mask = 1
}

resource "alicloud_vswitch" "vswitchB" {
  vpc_id               = alicloud_vpc.defaultVpc.id
  zone_id              = data.alicloud_zones.default.zones.1.id
  cidr_block           = "192.168.1.0/24"
  enable_ipv6          = true
  ipv6_cidr_block_mask = 2
}

# Chain A (zone 1): DualStack GWLB + GWLB-type endpoint service +
# service-resource attachment + GatewayLoadBalancer endpoint.
resource "alicloud_gwlb_load_balancer" "gwlbA" {
  load_balancer_name  = "${var.name}-gwlb-a"
  address_ip_version  = "DualStack"
  vpc_id              = alicloud_vpc.defaultVpc.id
  zone_mappings {
    vswitch_id = alicloud_vswitch.vswitchA.id
    zone_id    = data.alicloud_zones.default.zones.0.id
  }
}

resource "alicloud_privatelink_vpc_endpoint_service" "getVpcEndpointServiceA" {
  address_ip_version     = "DualStack"
  auto_accept_connection = true
  service_description    = "${var.name}-eps-a"
  service_resource_type  = "gwlb"
}

resource "alicloud_privatelink_vpc_endpoint_service_resource" "getVpcEndpointServiceResourceA" {
  resource_id   = alicloud_gwlb_load_balancer.gwlbA.id
  resource_type = "gwlb"
  service_id    = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceA.id
  zone_id       = data.alicloud_zones.default.zones.0.id
  dry_run       = "false"
}

resource "alicloud_privatelink_vpc_endpoint" "getVpcEndpointDsA" {
  address_ip_version = "DualStack"
  service_id         = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceA.id
  vpc_endpoint_name  = "${var.name}-ep-a"
  vpc_id             = alicloud_vpc.defaultVpc.id
  service_name       = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceA.vpc_endpoint_service_name
  endpoint_type      = "GatewayLoadBalancer"

  depends_on = [alicloud_privatelink_vpc_endpoint_service_resource.getVpcEndpointServiceResourceA]
}

resource "alicloud_privatelink_vpc_endpoint_zone" "getVpcEndpointZoneDsA" {
  endpoint_id = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsA.id
  vswitch_id  = alicloud_vswitch.vswitchA.id
}

# Chain B (zone 2): identical structure in a different AZ.
resource "alicloud_gwlb_load_balancer" "gwlbB" {
  load_balancer_name  = "${var.name}-gwlb-b"
  address_ip_version  = "DualStack"
  vpc_id              = alicloud_vpc.defaultVpc.id
  zone_mappings {
    vswitch_id = alicloud_vswitch.vswitchB.id
    zone_id    = data.alicloud_zones.default.zones.1.id
  }
}

resource "alicloud_privatelink_vpc_endpoint_service" "getVpcEndpointServiceB" {
  address_ip_version     = "DualStack"
  auto_accept_connection = true
  service_description    = "${var.name}-eps-b"
  service_resource_type  = "gwlb"
}

resource "alicloud_privatelink_vpc_endpoint_service_resource" "getVpcEndpointServiceResourceB" {
  resource_id   = alicloud_gwlb_load_balancer.gwlbB.id
  resource_type = "gwlb"
  service_id    = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceB.id
  zone_id       = data.alicloud_zones.default.zones.1.id
  dry_run       = "false"
}

resource "alicloud_privatelink_vpc_endpoint" "getVpcEndpointDsB" {
  address_ip_version = "DualStack"
  service_id         = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceB.id
  vpc_endpoint_name  = "${var.name}-ep-b"
  vpc_id             = alicloud_vpc.defaultVpc.id
  service_name       = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceB.vpc_endpoint_service_name
  endpoint_type      = "GatewayLoadBalancer"

  depends_on = [alicloud_privatelink_vpc_endpoint_service_resource.getVpcEndpointServiceResourceB]
}

resource "alicloud_privatelink_vpc_endpoint_zone" "getVpcEndpointZoneDsB" {
  endpoint_id = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsB.id
  vswitch_id  = alicloud_vswitch.vswitchB.id
}

resource "alicloud_express_connect_router_express_connect_router" "default" {
  alibaba_side_asn = 65123
  ecr_name         = "${var.name}-ecr"
}

resource "alicloud_express_connect_router_vpc_association" "default" {
  association_region_id = "ap-northeast-1"
  ecr_id                = alicloud_express_connect_router_express_connect_router.default.id
  vpc_id                = alicloud_vpc.defaultVpc.id
}

resource "alicloud_vpc_route_target_group" "default" {
  route_target_group_name        = var.name
  route_target_group_description = "tf-test-route-entry-rtg-desc"
  vpc_id                         = alicloud_vpc.defaultVpc.id
  config_mode                    = "Active-Standby"
  ip_version                     = "DualStack"
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsA.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 100
  }
  route_target_member_list {
    member_id   = alicloud_privatelink_vpc_endpoint.getVpcEndpointDsB.id
    member_type = "GatewayLoadBalancerEndpoint"
    weight      = 0
  }

  depends_on = [alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsA, alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsB]
}
`, name)
}
