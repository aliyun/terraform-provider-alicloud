// Hand-written ACC test for alicloud_vpc_route_target_group.
// The generator stub set Computed-only nested fields (enable_status /
// health_check_status) in the HCL config, which is invalid; this file
// rewrites the test body to a valid, fully-covered hand-written test.
package vpc_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccAliCloudVpcRouteTargetGroup_basic covers the full lifecycle of the
// RouteTargetGroup resource: create (Active-Standby, 2 GWLB endpoint members
// with weight 100/0), update (name/description), resource group
// move, tags add/update/remove, and import.
//
// Coverage (every Optional/Required field appears in at least one Step Config):
//   - config_mode (Required, ForceNew)
//   - vpc_id (Required, ForceNew)
//   - route_target_member_list (Required) + nested member_id/member_type/weight
//   - route_target_group_name (Optional, updatable)
//   - route_target_group_description (Optional, updatable)
//   - resource_group_id (Optional+Computed, via MoveResourceGroup)
//   - tags (Optional, via SetResourceTags)
//   - ip_version (Optional+Computed, explicit IPv4; default and DualStack
//     update are covered by TestAccAliCloudVpcRouteTargetGroup_dualStack)
//
// Computed fields asserted: status, resource_group_id.
// member_list count asserted (TypeSet order is non-deterministic).
func TestAccAliCloudVpcRouteTargetGroup_basic(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_target_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteTargetGroupMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteTargetGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-rtg%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpcRouteTargetGroupBasicDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			testAccPreCheckWithRegions(t, true, []config.Region{"ap-northeast-1"})
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 1: create with every Optional/Required field set.
			// Active-Standby requires exactly 2 members (weight 100 active + 0
			// standby) in different AZs. ip_version is sent explicitly as IPv4;
			// the DualStack value is covered by the dedicated dual-stack test.
			{
				Config: testAccConfig(map[string]interface{}{
					"depends_on":                     []string{"alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneA", "alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneB"},
					"config_mode":                    "Active-Standby",
					"vpc_id":                         "${alicloud_vpc.defaultVpc.id}",
					"route_target_group_name":        name,
					"route_target_group_description": "tf-test-route-target-group-desc",
					"resource_group_id":              "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
					"ip_version":                     "IPv4",
					"route_target_member_list": []map[string]interface{}{
						{
							"member_id":   "${alicloud_privatelink_vpc_endpoint.getVpcEndpointA.id}",
							"member_type": "GatewayLoadBalancerEndpoint",
							"weight":      100,
						},
						{
							"member_id":   "${alicloud_privatelink_vpc_endpoint.getVpcEndpointB.id}",
							"member_type": "GatewayLoadBalancerEndpoint",
							"weight":      0,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_mode":                    "Active-Standby",
						"vpc_id":                         acctest.CHECKSET,
						"route_target_group_name":        name,
						"route_target_group_description": "tf-test-route-target-group-desc",
						"resource_group_id":              acctest.CHECKSET,
						"ip_version":                     "IPv4",
						"route_target_member_list.#":     "2",
						"status":                         acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 2: update name + description (the supported UpdateRouteTargetGroup
			// path). Weight is immutable and the API forbids updating an enabled
			// member, so the member list is inherited unchanged from Step 1 and the
			// provider only sends RouteTargetMemberList when it actually changed.
			// Switching active/standby (a weight swap) is a separate
			// SwitchActiveRouteTarget operation, not covered by this update path.
			{
				Config: testAccConfig(map[string]interface{}{
					"route_target_group_name":        name + "-update",
					"route_target_group_description": "tf-test-desc-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"route_target_group_name":        name + "-update",
						"route_target_group_description": "tf-test-desc-update",
						"route_target_member_list.#":     "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 3: move resource group (MoveResourceGroup).
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 4: move resource group back.
			{
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 5: tags add (SetResourceTags).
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 6: tags update.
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
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 7: tags remove.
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
			// Step 8: import by route_target_group_id, including the server-returned ip_version.
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// AlicloudVpcRouteTargetGroupMap asserts the top-level Computed fields that
// are expected to be populated on every step once the resource exists.
//
// create_time is documented in the GetRouteTargetGroup response but the backend
// does not currently return it (consistent across all Gets in the ACC run); the
// schema keeps it Computed and the Read maps CreateTime per the API contract, so
// it will populate once the backend honors its documented response. It is not
// asserted here because asserting an unreturned backend field would test a
// backend gap rather than provider behavior.
var AlicloudVpcRouteTargetGroupMap = map[string]string{
	"status": acctest.CHECKSET,
}

// TestAccAliCloudVpcRouteTargetGroup_dualStack covers the server-default IPv4
// read-back, updates to DualStack and back to IPv4, configuration removal with
// the remote value retained, unrelated updates, and import after every step.
// The fixture creates the IPv6-capable GWLB chain required by DualStack groups.
func TestAccAliCloudVpcRouteTargetGroup_dualStack(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_target_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteTargetGroupMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteTargetGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-rtg-ds%d", rand)
	routeTargetGroupID := ""
	captureRouteTargetGroupID := resource.TestCheckResourceAttrWith(resourceId, "id", func(value string) error {
		routeTargetGroupID = value
		return nil
	})
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRouteTargetGroupDualStackDependence)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			testAccPreCheckWithRegions(t, true, []config.Region{"ap-northeast-1"})
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactory,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			// Step 1: create without ip_version and verify the server-default IPv4 read-back.
			{
				Config: testAccConfig(map[string]interface{}{
					"depends_on":  []string{"alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsA", "alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsB"},
					"config_mode": "Active-Standby",
					"vpc_id":      "${alicloud_vpc.defaultVpc.id}",
					"route_target_member_list": []map[string]interface{}{
						{
							"member_id":   "${alicloud_privatelink_vpc_endpoint.getVpcEndpointDsA.id}",
							"member_type": "GatewayLoadBalancerEndpoint",
							"weight":      100,
						},
						{
							"member_id":   "${alicloud_privatelink_vpc_endpoint.getVpcEndpointDsB.id}",
							"member_type": "GatewayLoadBalancerEndpoint",
							"weight":      0,
						},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"config_mode":                "Active-Standby",
						"ip_version":                 "IPv4",
						"route_target_member_list.#": "2",
						"status":                     acctest.CHECKSET,
					}),
				),
			},
			// Import after creation.
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 2: update ip_version to DualStack (UpdateRouteTargetGroup
			// with the IpVersion parameter).
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version": "DualStack",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version":                 "DualStack",
						"route_target_member_list.#": "2",
					}),
					captureRouteTargetGroupID,
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Change IpVersion out-of-band and require the refresh to expose a non-empty plan.
			{
				PreConfig: func() {
					testAccVpcRouteTargetGroupSetIpVersion(t, routeTargetGroupID, "IPv4")
				},
				Config: testAccConfig(map[string]interface{}{
					"ip_version": "DualStack",
				}),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version": "DualStack",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version": "DualStack",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 3: remove the optional+computed argument and retain the server value.
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version": acctest.REMOVEKEY,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version":                 "DualStack",
						"route_target_member_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 4: update another attribute while ip_version is omitted from
			// the configuration. The retained DualStack value must stay in state
			// and the update must not send IpVersion (no diff on ip_version).
			{
				Config: testAccConfig(map[string]interface{}{
					"route_target_group_description": "tf-test-desc-retain",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version":                     "DualStack",
						"route_target_group_description": "tf-test-desc-retain",
						"route_target_member_list.#":     "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Step 5: update ip_version back to IPv4.
			{
				Config: testAccConfig(map[string]interface{}{
					"ip_version": "IPv4",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"ip_version":                 "IPv4",
						"route_target_member_list.#": "2",
					}),
				),
			},
			// Import after the final update.
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccAliCloudVpcRouteTargetGroup_lateCreateRecovery(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_route_target_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpcRouteTargetGroupMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return NewVpcServiceV2(testAccProvider.Meta().(*client.AliyunClient))
	}, "DescribeVpcRouteTargetGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testAcc-rtg-late%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudRouteTargetGroupDualStackDependence)
	lateConfig := map[string]interface{}{
		"depends_on":  []string{"alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsA", "alicloud_privatelink_vpc_endpoint_zone.getVpcEndpointZoneDsB"},
		"config_mode": "Active-Standby",
		"vpc_id":      "${alicloud_vpc.defaultVpc.id}",
		"timeouts":    []map[string]interface{}{{"create": "1ms"}},
		"route_target_member_list": []map[string]interface{}{
			{
				"member_id":   "${alicloud_privatelink_vpc_endpoint.getVpcEndpointDsA.id}",
				"member_type": "GatewayLoadBalancerEndpoint",
				"weight":      100,
			},
			{
				"member_id":   "${alicloud_privatelink_vpc_endpoint.getVpcEndpointDsB.id}",
				"member_type": "GatewayLoadBalancerEndpoint",
				"weight":      0,
			},
		},
	}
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
				Config: testAccConfig(lateConfig),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"id":                         acctest.CHECKSET,
						"ip_version":                 "IPv4",
						"route_target_member_list.#": "2",
					}),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:   testAccConfig(lateConfig),
				PlanOnly: true,
			},
		},
	})
}

func testAccVpcRouteTargetGroupSetIpVersion(t *testing.T, id, ipVersion string) {
	t.Helper()
	if id == "" || id == "<nil>" {
		t.Fatalf("route target group ID is empty before out-of-band update")
	}
	client := testAccProvider.Meta().(*client.AliyunClient)
	action := "UpdateRouteTargetGroup"
	request := map[string]interface{}{
		"RegionId":           client.RegionId,
		"ClientToken":        helper.BuildClientToken(action),
		"RouteTargetGroupId": id,
		"IpVersion":          ipVersion,
	}
	_, err := helper.RetryWithPolicy(context.Background(), 2*time.Minute, helper.DefaultWritePolicy().WithExtraCodes("IncorrectStatus.Ipv6Address", "IncorrectStatus.RouteEntry", "IncorrectStatus.RouteTargetGroup"), func() (map[string]interface{}, error) {
		return client.RpcPost("Vpc", "2016-04-28", action, nil, request, false)
	})
	if err != nil {
		t.Fatalf("failed to change %s out-of-band to %s: %v", id, ipVersion, err)
	}
	stateConf := helper.BuildStateConf([]string{"Pending"}, []string{"Ready"}, 2*time.Minute, 5*time.Second, func() (interface{}, string, error) {
		response, err := client.RpcPost("Vpc", "2016-04-28", "GetRouteTargetGroup", nil, map[string]interface{}{
			"RegionId":           client.RegionId,
			"RouteTargetGroupId": id,
		}, false)
		if err != nil {
			return nil, "Pending", err
		}
		if fmt.Sprint(response["IpVersion"]) != ipVersion {
			return nil, "Pending", nil
		}
		return response, "Ready", nil
	})
	if _, err := stateConf.WaitForState(); err != nil {
		t.Fatalf("out-of-band %s did not converge to %s: %v", id, ipVersion, err)
	}
}

// AlicloudRouteTargetGroupDualStackDependence mirrors
// AlicloudVpcRouteTargetGroupBasicDependence with IPv6 enabled on the VPC and
// vSwitches (distinct ipv6_cidr_block_mask slots) and DualStack GWLB load
// balancers, endpoint services and GatewayLoadBalancer endpoints (see
// TestAccAliCloudVpcRouteTargetGroup_dualStack).
func AlicloudRouteTargetGroupDualStackDependence(name string) string {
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
`, name)
}

// AlicloudVpcRouteTargetGroupBasicDependence builds the precondition fixture for
// Active-Standby: one VPC with two vswitches in two different AZs, two GWLB
// load balancers (one per AZ), each backing a GWLB-type PrivateLink endpoint
// service (service_resource_type=gwlb + an endpoint_service_resource that
// attaches the GWLB), and two GatewayLoadBalancer endpoints — one per chain —
// used as the two route-target members. The two members land in two different
// availability zones, satisfying Active-Standby's two-different-AZ rule.
// Each endpoint additionally carries an alicloud_privatelink_vpc_endpoint_zone
// attaching it to its AZ's vswitch: the RouteTargetGroup backend looks up the
// member endpoint by zone, so the endpoint must have a non-empty zone or
// CreateRouteTargetGroup returns ResourceNotFound.GatewayLoadBalancerEndpoint.
// The route_target_group depends_on both endpoint zones so they exist before
// Create is called.
//
// Region is ap-northeast-1 (a GWLB-supported international region); eu-central-1 has no GWLB
// and produced Mismatch.EndpointType because the endpoint services were not
// GWLB-backed. Each endpoint depends_on its endpoint_service_resource so the
// GWLB is attached to the service before the endpoint is created.
func AlicloudVpcRouteTargetGroupBasicDependence(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "defaultVpc" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "vswitchA" {
  vpc_id     = alicloud_vpc.defaultVpc.id
  zone_id    = data.alicloud_zones.default.zones.0.id
  cidr_block = "192.168.0.0/24"
}

resource "alicloud_vswitch" "vswitchB" {
  vpc_id     = alicloud_vpc.defaultVpc.id
  zone_id    = data.alicloud_zones.default.zones.1.id
  cidr_block = "192.168.1.0/24"
}

# Chain A (zone 1): GWLB load balancer + GWLB-type endpoint service +
# service-resource attachment + GatewayLoadBalancer endpoint.
resource "alicloud_gwlb_load_balancer" "gwlbA" {
  load_balancer_name  = "${var.name}-gwlb-a"
  address_ip_version  = "Ipv4"
  vpc_id              = alicloud_vpc.defaultVpc.id
  zone_mappings {
    vswitch_id = alicloud_vswitch.vswitchA.id
    zone_id    = data.alicloud_zones.default.zones.0.id
  }
}

resource "alicloud_privatelink_vpc_endpoint_service" "getVpcEndpointServiceA" {
  auto_accept_connection = true
  service_description     = "${var.name}-eps-a"
  service_resource_type   = "gwlb"
}

resource "alicloud_privatelink_vpc_endpoint_service_resource" "getVpcEndpointServiceResourceA" {
  resource_id   = alicloud_gwlb_load_balancer.gwlbA.id
  resource_type = "gwlb"
  service_id    = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceA.id
  zone_id       = data.alicloud_zones.default.zones.0.id
  dry_run       = "false"
}

resource "alicloud_privatelink_vpc_endpoint" "getVpcEndpointA" {
  service_id        = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceA.id
  vpc_endpoint_name = "${var.name}-ep-a"
  vpc_id            = alicloud_vpc.defaultVpc.id
  service_name      = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceA.vpc_endpoint_service_name
  endpoint_type     = "GatewayLoadBalancer"

  depends_on = [alicloud_privatelink_vpc_endpoint_service_resource.getVpcEndpointServiceResourceA]
}

# Zone A: attach zone 1 to the GWLB endpoint. The RouteTargetGroup backend
# looks up the member endpoint by zone, so the endpoint must carry a
# non-empty zone (added via VpcEndpointZone) or CreateRouteTargetGroup
# returns ResourceNotFound.GatewayLoadBalancerEndpoint.
resource "alicloud_privatelink_vpc_endpoint_zone" "getVpcEndpointZoneA" {
  endpoint_id = alicloud_privatelink_vpc_endpoint.getVpcEndpointA.id
  vswitch_id  = alicloud_vswitch.vswitchA.id
}

# Chain B (zone 2): identical structure in a different AZ so the two
# route-target members satisfy Active-Standby's two-different-AZ rule.
resource "alicloud_gwlb_load_balancer" "gwlbB" {
  load_balancer_name  = "${var.name}-gwlb-b"
  address_ip_version  = "Ipv4"
  vpc_id              = alicloud_vpc.defaultVpc.id
  zone_mappings {
    vswitch_id = alicloud_vswitch.vswitchB.id
    zone_id    = data.alicloud_zones.default.zones.1.id
  }
}

resource "alicloud_privatelink_vpc_endpoint_service" "getVpcEndpointServiceB" {
  auto_accept_connection = true
  service_description     = "${var.name}-eps-b"
  service_resource_type   = "gwlb"
}

resource "alicloud_privatelink_vpc_endpoint_service_resource" "getVpcEndpointServiceResourceB" {
  resource_id   = alicloud_gwlb_load_balancer.gwlbB.id
  resource_type = "gwlb"
  service_id    = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceB.id
  zone_id       = data.alicloud_zones.default.zones.1.id
  dry_run       = "false"
}

resource "alicloud_privatelink_vpc_endpoint" "getVpcEndpointB" {
  service_id        = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceB.id
  vpc_endpoint_name = "${var.name}-ep-b"
  vpc_id            = alicloud_vpc.defaultVpc.id
  service_name      = alicloud_privatelink_vpc_endpoint_service.getVpcEndpointServiceB.vpc_endpoint_service_name
  endpoint_type     = "GatewayLoadBalancer"

  depends_on = [alicloud_privatelink_vpc_endpoint_service_resource.getVpcEndpointServiceResourceB]
}

# Zone B: attach zone 2 to the second GWLB endpoint (different zone from
# member A, satisfying active-standby's two-different-AZ rule at the
# endpoint-zone level too).
resource "alicloud_privatelink_vpc_endpoint_zone" "getVpcEndpointZoneB" {
  endpoint_id = alicloud_privatelink_vpc_endpoint.getVpcEndpointB.id
  vswitch_id  = alicloud_vswitch.vswitchB.id
}
`, name)
}
