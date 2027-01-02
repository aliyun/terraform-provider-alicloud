package cloudfirewall_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/credentials-go/credentials"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	helper "github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	cloudfirewall "github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudfirewall"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdktf "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	resource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test CloudFirewall NatFirewall. >>> Resource test cases, automatically generated.
// Case 云防火墙资源测试-v1 6822
func TestAccAliCloudCloudFirewallNatFirewall_basic6822(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{"cn-hangzhou"})
	resourceId := "alicloud_cloud_firewall_nat_firewall.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallNatFirewallMap6822)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallNatFirewall")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallnatfirewall%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudFirewallNatFirewallBasicDependence6822)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AlicloudCloudFirewallNatFirewallBasicDependence6822(name),
				Check: func(_ *terraform.State) error {
					// Cloud Firewall syncs a new NAT gateway's EIP and SNAT entries within 1-2 minutes.
					time.Sleep(3 * time.Minute)
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status":         "normal",
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_switch": "close",
					"vswitch_cidr":    "172.16.5.0/24",
					"vswitch_id":      "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"region_no":              acctest.DefaultRegionToTest,
						"vpc_id":                 acctest.CHECKSET,
						"proxy_name":             "YQC-防火墙测试",
						"nat_gateway_id":         acctest.CHECKSET,
						"nat_route_entry_list.#": "1",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "closed",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "closed",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "normal",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_switch": "close",
					"vswitch_cidr":    "172.16.5.0/24",
					"status":          "closed",
					"vswitch_id":      "${alicloud_vswitch.defaultp4O7qi.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"region_no":              acctest.DefaultRegionToTest,
						"vswitch_auto":           "true",
						"strict_mode":            "0",
						"vpc_id":                 acctest.CHECKSET,
						"proxy_name":             "YQC-防火墙测试",
						"lang":                   "zh",
						"nat_gateway_id":         acctest.CHECKSET,
						"nat_route_entry_list.#": "1",
						"firewall_switch":        "close",
						"vswitch_cidr":           "172.16.5.0/24",
						"status":                 "closed",
						"vswitch_id":             acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
		},
	})
}

var AlicloudCloudFirewallNatFirewallMap6822 = map[string]string{
	"status": acctest.CHECKSET,
}

func AlicloudCloudFirewallNatFirewallBasicDependence6822(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "nat_firewall_primary_zone" {
  type    = string
  default = "unused-primary"
}

variable "nat_firewall_standby_zone" {
  type    = string
  default = "unused-standby"
}

variable "nat_firewall_default_mode" {
  type    = string
  default = "unused-mode"
}

data "alicloud_regions" "current" {
  current = true
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultikZ0gD" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultp4O7qi" {
  vpc_id       = alicloud_vpc.defaultikZ0gD.id
  cidr_block   = "172.16.6.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_nat_gateway" "default2iRZpC" {
  eip_bind_mode    = "MULTI_BINDED"
  vpc_id           = alicloud_vpc.defaultikZ0gD.id
  nat_gateway_name = var.name
  payment_type     = "PayAsYouGo"
  vswitch_id       = alicloud_vswitch.defaultp4O7qi.id
  nat_type         = "Enhanced"
  network_type = "internet"
}

resource "alicloud_eip_address" "defaultyiRwgs" {
  address_name = var.name
}

resource "alicloud_eip_association" "defaults2MTuO" {
  instance_id   = alicloud_nat_gateway.default2iRZpC.id
  allocation_id = alicloud_eip_address.defaultyiRwgs.id
  mode          = "NAT"
  instance_type = "Nat"
}

resource "alicloud_snat_entry" "defaultAKE43g" {
  snat_ip           = alicloud_eip_address.defaultyiRwgs.ip_address
  snat_table_id     = alicloud_nat_gateway.default2iRZpC.snat_table_ids
  source_vswitch_id = alicloud_vswitch.defaultp4O7qi.id
}


`, name)
}

// AlicloudCloudFirewallNatFirewallNatRouteOrderDependence6822 extends the 6822
// dependence with a second VPC route table bound to a second vSwitch. The NAT
// firewall route list maps the same default route of every route table the NAT
// gateway serves, so a multi-member nat_route_entry_list needs two route tables.
func AlicloudCloudFirewallNatFirewallNatRouteOrderDependence6822(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

data "alicloud_regions" "current" {
  current = true
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultikZ0gD" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultp4O7qi" {
  vpc_id       = alicloud_vpc.defaultikZ0gD.id
  cidr_block   = "172.16.6.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "second" {
  vpc_id       = alicloud_vpc.defaultikZ0gD.id
  cidr_block   = "172.16.7.0/24"
  vswitch_name = "${var.name}-second"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_route_table" "second" {
  vpc_id           = alicloud_vpc.defaultikZ0gD.id
  route_table_name = "${var.name}-second"
  description      = "${var.name}-second"
}

resource "alicloud_route_table_attachment" "second" {
  vswitch_id     = alicloud_vswitch.second.id
  route_table_id = alicloud_route_table.second.id
}

resource "alicloud_route_entry" "second_default" {
  route_table_id   = alicloud_route_table.second.id
  destination_cidrblock = "0.0.0.0/0"
  nexthop_type     = "NatGateway"
  nexthop_id       = alicloud_nat_gateway.default2iRZpC.id

  # Cloud Firewall rewrites the next hop while it owns this route.
  lifecycle {
    ignore_changes = [nexthop_id, nexthop_type]
  }
}

resource "alicloud_nat_gateway" "default2iRZpC" {
  eip_bind_mode    = "MULTI_BINDED"
  vpc_id           = alicloud_vpc.defaultikZ0gD.id
  nat_gateway_name = var.name
  payment_type     = "PayAsYouGo"
  vswitch_id       = alicloud_vswitch.defaultp4O7qi.id
  nat_type         = "Enhanced"
  network_type = "internet"
}

resource "alicloud_eip_address" "defaultyiRwgs" {
  address_name = var.name
}

resource "alicloud_eip_association" "defaults2MTuO" {
  instance_id   = alicloud_nat_gateway.default2iRZpC.id
  allocation_id = alicloud_eip_address.defaultyiRwgs.id
  mode          = "NAT"
  instance_type = "Nat"
}

resource "alicloud_snat_entry" "defaultAKE43g" {
  snat_ip           = alicloud_eip_address.defaultyiRwgs.ip_address
  snat_table_id     = alicloud_nat_gateway.default2iRZpC.snat_table_ids
  source_vswitch_id = alicloud_vswitch.defaultp4O7qi.id
}


`, name)
}

// Case 云防火墙资源测试-v1 6822  twin
func TestAccAliCloudCloudFirewallNatFirewall_basic6822_twin(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{"cn-hangzhou"})
	resourceId := "alicloud_cloud_firewall_nat_firewall.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallNatFirewallMap6822)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallNatFirewall")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallnatfirewall%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudFirewallNatFirewallBasicDependence6822)
	var primaryZone, standbyZone, previousProxyId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			//acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shenzhen"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AlicloudCloudFirewallNatFirewallBasicDependence6822(name),
				Check: func(_ *terraform.State) error {
					// Cloud Firewall syncs a new NAT gateway's EIP and SNAT entries within 1-2 minutes.
					time.Sleep(3 * time.Minute)
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_switch": "close",
					"vswitch_cidr":    "172.16.5.0/24",
					"status":          "closed",
					"vswitch_id":      "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
				Check: func(state *terraform.State) error {
					_, zones, err := prepareNatFirewallServiceState(t, state)
					if err != nil {
						return err
					}
					if len(zones) < 2 {
						return fmt.Errorf("DescribeNatFirewallList returned %d service zones; the test requires the account NAT traffic-pool two-zone combination", len(zones))
					}
					primaryZone, standbyZone = zones[0], zones[1]
					previousProxyId = state.RootModule().Resources["alicloud_cloud_firewall_nat_firewall.default"].Primary.ID
					return nil
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_service_mode":  "PrimaryStandby",
					"firewall_service_zones": []string{"${var.nat_firewall_primary_zone}", "${var.nat_firewall_standby_zone}"},
					"fw_vswitch_zone_id":     "${data.alicloud_zones.default.zones.0.id}",
					"firewall_switch":        "close",
					"vswitch_cidr":           "172.16.5.0/24",
					"status":                 "closed",
					"vswitch_id":             "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionReplace),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"region_no":                acctest.DefaultRegionToTest,
						"firewall_service_mode":    "PrimaryStandby",
						"firewall_service_zones.#": "2",
						"vswitch_auto":             "true",
						"strict_mode":              "0",
						"vpc_id":                   acctest.CHECKSET,
						"proxy_name":               "YQC-防火墙测试",
						"lang":                     "zh",
						"nat_gateway_id":           acctest.CHECKSET,
						"nat_route_entry_list.#":   "1",
						"firewall_switch":          "close",
						"vswitch_cidr":             "172.16.5.0/24",
						"status":                   "closed",
						"vswitch_id":               acctest.CHECKSET,
					}),
					checkNatFirewallZoneOrder(resourceId, &primaryZone, &standbyZone, 2),
					checkNatFirewallProxyReplaced(resourceId, &previousProxyId),
					func(state *terraform.State) error {
						previousProxyId = state.RootModule().Resources[resourceId].Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"firewall_service_zones": []string{"${var.nat_firewall_standby_zone}", "${var.nat_firewall_primary_zone}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					checkNatFirewallZoneOrder(resourceId, &standbyZone, &primaryZone, 2),
					checkNatFirewallProxyReplaced(resourceId, &previousProxyId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"firewall_switch": acctest.REMOVEKEY,
					"lang":            acctest.REMOVEKEY,
					"vswitch_id":      acctest.REMOVEKEY,
					"vswitch_auto":    acctest.REMOVEKEY,
					"vswitch_cidr":    acctest.REMOVEKEY,
				}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// Case 云防火墙资源测试-v1 6822  raw
func TestAccAliCloudCloudFirewallNatFirewall_basic6822_raw(t *testing.T) {
	var previousProxyId string
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{"cn-hangzhou"})
	resourceId := "alicloud_cloud_firewall_nat_firewall.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallNatFirewallMap6822)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallNatFirewall")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallnatfirewall%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudFirewallNatFirewallBasicDependence6822)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			//acctest.PreCheckWithRegions(t, true, []config.Region{"cn-shenzhen"})
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AlicloudCloudFirewallNatFirewallBasicDependence6822(name),
				Check: func(_ *terraform.State) error {
					// Cloud Firewall syncs a new NAT gateway's EIP and SNAT entries within 1-2 minutes.
					time.Sleep(3 * time.Minute)
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_switch": "close",
					"vswitch_cidr":    "172.16.5.0/24",
					"status":          "closed",
					"vswitch_id":      "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"region_no":              acctest.CHECKSET,
						"vswitch_auto":           "true",
						"strict_mode":            "0",
						"vpc_id":                 acctest.CHECKSET,
						"proxy_name":             "YQC-防火墙测试",
						"lang":                   "zh",
						"nat_gateway_id":         acctest.CHECKSET,
						"nat_route_entry_list.#": "1",
						"firewall_switch":        "close",
						"vswitch_cidr":           "172.16.5.0/24",
						"status":                 "closed",
						"vswitch_id":             acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "normal",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "normal",
					}),
					func(state *terraform.State) error {
						previousProxyId = state.RootModule().Resources[resourceId].Primary.ID
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"fw_vswitch_zone_id": "${data.alicloud_zones.default.zones.0.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"fw_vswitch_zone_id": acctest.CHECKSET,
					}),
					checkNatFirewallProxyReplaced(resourceId, &previousProxyId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
		},
	})
}

func TestAccAliCloudCloudFirewallNatFirewall_serviceModes(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{"cn-hangzhou"})
	resourceId := "alicloud_cloud_firewall_nat_firewall.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallNatFirewallMap6822)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallNatFirewall")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallnatfirewall%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudFirewallNatFirewallBasicDependence6822)
	var primaryZone, previousProxyId, defaultServiceMode string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AlicloudCloudFirewallNatFirewallBasicDependence6822(name),
				Check: func(_ *terraform.State) error {
					// Cloud Firewall syncs a new NAT gateway's EIP and SNAT entries within 1-2 minutes.
					time.Sleep(3 * time.Minute)
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_switch": "close",
					"vswitch_cidr":    "172.16.5.0/24",
					"status":          "closed",
					"vswitch_id":      "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
				Check: func(state *terraform.State) error {
					mode, zones, err := prepareNatFirewallServiceState(t, state)
					if err != nil {
						return err
					}
					if len(zones) < 2 {
						return fmt.Errorf("DescribeNatFirewallList returned %d service zones; the test requires the account NAT traffic-pool two-zone combination", len(zones))
					}
					defaultServiceMode = mode
					primaryZone = zones[0]
					previousProxyId = state.RootModule().Resources["alicloud_cloud_firewall_nat_firewall.default"].Primary.ID
					return nil
				},
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
					"firewall_service_mode": "${var.nat_firewall_default_mode}",
					"firewall_switch":       "close",
					"vswitch_cidr":          "172.16.5.0/24",
					"status":                "closed",
					"vswitch_id":            "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "closed",
					}),
					func(state *terraform.State) error {
						attributes := state.RootModule().Resources[resourceId].Primary.Attributes
						if attributes["firewall_service_mode"] != defaultServiceMode {
							return fmt.Errorf("firewall_service_mode = %q, want %q", attributes["firewall_service_mode"], defaultServiceMode)
						}
						currentId := state.RootModule().Resources[resourceId].Primary.ID
						if previousProxyId == "" || currentId != previousProxyId {
							return fmt.Errorf("explicit default mode no-op changed proxy %q to %q", previousProxyId, currentId)
						}
						previousProxyId = currentId
						return nil
					},
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"firewall_service_mode":  "PrimaryStandby",
					"firewall_service_zones": []string{"${var.nat_firewall_primary_zone}"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"firewall_service_mode": "PrimaryStandby",
					}),
					checkNatFirewallZoneOrder(resourceId, &primaryZone, nil, 2),
					checkNatFirewallProxyReplaced(resourceId, &previousProxyId),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"firewall_switch": acctest.REMOVEKEY,
					"lang":            acctest.REMOVEKEY,
					"vswitch_id":      acctest.REMOVEKEY,
					"vswitch_auto":    acctest.REMOVEKEY,
					"vswitch_cidr":    acctest.REMOVEKEY,
				}),
				ResourceName:       resourceId,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithID,
				ExpectNonEmptyPlan: true,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config:      testAccConfig(map[string]interface{}{"firewall_service_mode": "InvalidMode"}),
				ExpectError: regexp.MustCompile(`expected firewall_service_mode to be one of \[PrimaryStandby MultiPrimary\], got InvalidMode`),
			},
			{
				Config: testAccConfig(map[string]interface{}{"firewall_service_mode": "PrimaryStandby"}),
			},
		},
	})
}

// Test CloudFirewall NatFirewall. <<< Resource test cases, automatically generated.

// TestAccAliCloudCloudFirewallNatFirewallNatRouteEntryListOrder verifies that
// reordering the multi-member nat_route_entry_list (a plain TypeList of nested
// resources with no DiffSuppressFunc) converges to an empty post-apply plan.
func TestAccAliCloudCloudFirewallNatFirewallNatRouteEntryListOrder(t *testing.T) {
	var v map[string]interface{}
	acctest.CheckoutSupportedRegions(t, true, []config.Region{"cn-hangzhou"})
	resourceId := "alicloud_cloud_firewall_nat_firewall.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudCloudFirewallNatFirewallMap6822)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCloudFirewallNatFirewall")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%scloudfirewallnatfirewall%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudCloudFirewallNatFirewallNatRouteOrderDependence6822)
	var secondRouteTableId string
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy: func(state *terraform.State) error {
			if err := rac.CheckResourceDestroy()(state); err != nil {
				return err
			}
			return checkNatFirewallDefaultRouteAbsent(acctest.Provider.Meta().(*client.AliyunClient), secondRouteTableId)
		},
		Steps: []resource.TestStep{
			{
				Config: AlicloudCloudFirewallNatFirewallNatRouteOrderDependence6822(name),
				Check: func(state *terraform.State) error {
					// Cloud Firewall syncs a new NAT gateway's EIP and SNAT entries within 1-2 minutes.
					time.Sleep(3 * time.Minute)
					secondRouteTableId = state.RootModule().Resources["alicloud_route_table.second"].Primary.ID
					return nil
				},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"region_no":      "${data.alicloud_regions.current.ids.0}",
					"vswitch_auto":   "true",
					"strict_mode":    "0",
					"vpc_id":         "${alicloud_vpc.defaultikZ0gD.id}",
					"proxy_name":     "YQC-防火墙测试",
					"lang":           "zh",
					"nat_gateway_id": "${alicloud_nat_gateway.default2iRZpC.id}",
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
						{
							"nexthop_id":       "${alicloud_route_entry.second_default.nexthop_id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_route_table.second.id}",
						},
					},
					"firewall_switch": "close",
					"vswitch_cidr":    "172.16.5.0/24",
					"status":          "closed",
					"vswitch_id":      "${alicloud_snat_entry.defaultAKE43g.source_vswitch_id}",
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_route_entry_list": []map[string]interface{}{
						{
							"nexthop_id":       "${alicloud_route_entry.second_default.nexthop_id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_route_table.second.id}",
						},
						{
							"nexthop_id":       "${alicloud_nat_gateway.default2iRZpC.id}",
							"destination_cidr": "0.0.0.0/0",
							"nexthop_type":     "NatGateway",
							"route_table_id":   "${alicloud_vpc.defaultikZ0gD.route_table_id}",
						},
					},
				}),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"firewall_switch", "fw_vswitch_zone_id", "lang", "vswitch_id", "vswitch_auto", "vswitch_cidr"},
			},
			{
				// Terraform destroys the firewall before the route and its remaining dependencies.
				Config: AlicloudCloudFirewallNatFirewallNatRouteOrderDependence6822(name),
			},
		},
	})
}

const natFirewallDefaultRouteCidr = "0.0.0.0/0"

func natFirewallDefaultRouteEntry(client *client.AliyunClient, routeTableId string) (*vpc.RouteEntry, error) {
	request := vpc.CreateDescribeRouteEntryListRequest()
	request.RegionId = client.RegionId
	request.RouteTableId = routeTableId
	raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
		return vpcClient.DescribeRouteEntryList(request)
	})
	if err != nil {
		return nil, err
	}
	response := raw.(*vpc.DescribeRouteEntryListResponse)
	for i := range response.RouteEntrys.RouteEntry {
		entry := response.RouteEntrys.RouteEntry[i]
		if entry.DestinationCidrBlock == natFirewallDefaultRouteCidr {
			return &entry, nil
		}
	}
	return nil, nil
}

func checkNatFirewallDefaultRouteAbsent(client *client.AliyunClient, routeTableId string) error {
	if routeTableId == "" {
		return fmt.Errorf("second route table ID was not captured")
	}
	entry, err := natFirewallDefaultRouteEntry(client, routeTableId)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidRouteTable.NotFound", "InvalidRouteTableId.NotFound"}) {
			return nil
		}
		return fmt.Errorf("read second route table after destroy: %w", err)
	}
	if entry != nil {
		return fmt.Errorf("default route in route table %s still exists after destroy", routeTableId)
	}
	return nil
}

func prepareNatFirewallServiceState(t *testing.T, state *terraform.State) (string, []string, error) {
	t.Helper()
	resourceState := state.RootModule().Resources["alicloud_cloud_firewall_nat_firewall.default"]
	if resourceState == nil || resourceState.Primary == nil || resourceState.Primary.ID == "" {
		return "", nil, fmt.Errorf("default NAT firewall ID was not captured")
	}
	object, err := cloudfirewall.NewService(acctest.Provider.Meta().(*client.AliyunClient)).DescribeCloudFirewallNatFirewall(resourceState.Primary.ID)
	if err != nil {
		return "", nil, err
	}
	zones, err := natFirewallServiceZonesFromObject(object)
	if err != nil {
		return "", nil, err
	}
	mode, err := natFirewallServiceModeFromObject(object)
	if err != nil {
		return "", nil, err
	}
	t.Setenv("TF_VAR_nat_firewall_primary_zone", zones[0])
	if len(zones) > 1 {
		t.Setenv("TF_VAR_nat_firewall_standby_zone", zones[1])
	}
	t.Setenv("TF_VAR_nat_firewall_default_mode", mode)
	return mode, zones, nil
}

func natFirewallServiceModeFromObject(object map[string]interface{}) (string, error) {
	mode, _ := object["FirewallServiceMode"].(string)
	if mode != "PrimaryStandby" && mode != "MultiPrimary" {
		return "", fmt.Errorf("DescribeNatFirewallList returned unexpected FirewallServiceMode %q", object["FirewallServiceMode"])
	}
	return mode, nil
}

func natFirewallServiceZonesFromObject(object map[string]interface{}) ([]string, error) {
	rawZones, ok := object["FirewallServiceZones"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeNatFirewallList returned invalid FirewallServiceZones type %T", object["FirewallServiceZones"])
	}
	zones := make([]string, 0, len(rawZones))
	for _, raw := range rawZones {
		zone, _ := raw.(string)
		if zone == "" {
			return nil, fmt.Errorf("DescribeNatFirewallList returned an empty zone ID")
		}
		zones = append(zones, zone)
	}
	if len(zones) == 0 {
		return nil, fmt.Errorf("DescribeNatFirewallList returned no service-assigned zone")
	}
	return zones, nil
}

func checkNatFirewallZoneOrder(resourceId string, primary, standby *string, count int) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		attributes := state.RootModule().Resources[resourceId].Primary.Attributes
		if got := attributes["firewall_service_zones.#"]; got != fmt.Sprint(count) {
			return fmt.Errorf("firewall_service_zones.# = %s, want %d", got, count)
		}
		if primary != nil && attributes["firewall_service_zones.0"] != *primary {
			return fmt.Errorf("primary zone = %q, want %q", attributes["firewall_service_zones.0"], *primary)
		}
		if standby != nil && attributes["firewall_service_zones.1"] != *standby {
			return fmt.Errorf("standby zone = %q, want %q", attributes["firewall_service_zones.1"], *standby)
		}
		return nil
	}
}

func checkNatFirewallProxyReplaced(resourceId string, previousId *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		currentId := state.RootModule().Resources[resourceId].Primary.ID
		if *previousId == "" {
			return fmt.Errorf("previous proxy ID was not captured")
		}
		if currentId == *previousId {
			return fmt.Errorf("proxy %s was not replaced", currentId)
		}
		return nil
	}
}

func TestUnitCloudFirewallNatFirewallZoneCombination(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
		wantErr  string
	}{
		{
			name: "ordered pair",
			response: map[string]interface{}{
				"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
			},
		},
		{
			name:     "empty pool",
			response: map[string]interface{}{"FirewallServiceZones": []interface{}{}},
			wantErr:  "no service-assigned zone",
		},
		{
			name: "missing zone ID",
			response: map[string]interface{}{
				"FirewallServiceZones": []interface{}{"cn-hangzhou-j", ""},
			},
			wantErr: "empty zone ID",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			zones, err := natFirewallServiceZonesFromObject(tc.response)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(zones) != 2 || zones[0] != "cn-hangzhou-j" || zones[1] != "cn-hangzhou-k" {
				t.Fatalf("zones = %v, want ordered j/k pair", zones)
			}
		})
	}
}

func TestUnitCloudFirewallNatFirewallSchema(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	for _, name := range []string{"firewall_service_mode", "firewall_service_zones"} {
		field, ok := r.Schema[name]
		if !ok {
			t.Fatalf("%s is missing from the schema", name)
		}
		if !field.ForceNew {
			t.Fatalf("%s must be ForceNew because SwitchSecurityProxy does not accept it", name)
		}
	}
	for _, name := range []string{"firewall_service_mode", "firewall_service_zones", "fw_vswitch_zone_id"} {
		if !r.Schema[name].Computed {
			t.Fatalf("%s must be Optional+Computed", name)
		}
	}
	if r.Schema["fw_vswitch_zone_id"].ForceNew {
		t.Fatal("fw_vswitch_zone_id must use conditional replacement so import adoption does not force recreation")
	}
	if r.Schema["fw_vswitch_zone_id"].DiffSuppressFunc != nil {
		t.Fatal("fw_vswitch_zone_id must not suppress managed configuration changes")
	}
	if got := r.Schema["firewall_service_zones"].Type; got != schema.TypeList {
		t.Fatalf("firewall_service_zones Type = %v, want TypeList to keep the service zone order", got)
	}
	if got := r.Schema["firewall_service_zones"].MinItems; got != 0 {
		t.Fatalf("firewall_service_zones MinItems = %d, want no local minimum", got)
	}
	if got := r.Schema["firewall_service_zones"].MaxItems; got != 100 {
		t.Fatalf("firewall_service_zones MaxItems = %d, want the API limit 100", got)
	}
	if r.CustomizeDiff == nil {
		t.Fatal("import marker and single-zone convergence must be handled in CustomizeDiff")
	}

	validate := r.Schema["firewall_service_mode"].ValidateFunc
	if validate == nil {
		t.Fatal("firewall_service_mode must validate its enum values")
	}
	for _, value := range []string{"PrimaryStandby", "MultiPrimary"} {
		if _, errs := validate(value, "firewall_service_mode"); len(errs) != 0 {
			t.Fatalf("%s must be accepted: %v", value, errs)
		}
	}
	if _, errs := validate("Unknown", "firewall_service_mode"); len(errs) == 0 {
		t.Fatal("Unknown must be rejected")
	}
}

func natFirewallUnitConfig() map[string]interface{} {
	return map[string]interface{}{
		"nat_gateway_id": "ngw-test",
		"proxy_name":     "proxy-test",
		"region_no":      "cn-hangzhou",
		"vpc_id":         "vpc-test",
		"status":         "closed",
		"nat_route_entry_list": []interface{}{
			map[string]interface{}{
				"nexthop_id":       "ngw-test",
				"destination_cidr": "0.0.0.0/0",
				"nexthop_type":     "NatGateway",
				"route_table_id":   "rtb-test",
			},
		},
		"firewall_service_mode":  "PrimaryStandby",
		"firewall_service_zones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
	}
}

func natFirewallRawConfigValue(t *testing.T, r *schema.Resource, config map[string]interface{}) cty.Value {
	t.Helper()
	return natFirewallRawTypedValue(t, r.CoreConfigSchema().ImpliedType(), config)
}

func natFirewallRawTypedValue(t *testing.T, typ cty.Type, value interface{}) cty.Value {
	t.Helper()
	switch {
	case typ.IsObjectType():
		configured, ok := value.(map[string]interface{})
		if !ok {
			t.Fatalf("expected object for %s, got %T", typ.FriendlyName(), value)
		}
		attributes := make(map[string]cty.Value, len(typ.AttributeTypes()))
		for name, attributeType := range typ.AttributeTypes() {
			attributeValue, present := configured[name]
			if !present {
				attributes[name] = cty.NullVal(attributeType)
				continue
			}
			attributes[name] = natFirewallRawTypedValue(t, attributeType, attributeValue)
		}
		return cty.ObjectVal(attributes)
	case typ.IsListType() || typ.IsSetType():
		items, ok := value.([]interface{})
		if !ok {
			t.Fatalf("expected collection for %s, got %T", typ.FriendlyName(), value)
		}
		elements := make([]cty.Value, 0, len(items))
		for _, item := range items {
			elements = append(elements, natFirewallRawTypedValue(t, typ.ElementType(), item))
		}
		if typ.IsSetType() {
			if len(elements) == 0 {
				return cty.SetValEmpty(typ.ElementType())
			}
			return cty.SetVal(elements)
		}
		if len(elements) == 0 {
			return cty.ListValEmpty(typ.ElementType())
		}
		return cty.ListVal(elements)
	case typ.Equals(cty.String):
		stringValue, ok := value.(string)
		if !ok {
			t.Fatalf("expected string for %s, got %T", typ.FriendlyName(), value)
		}
		return cty.StringVal(stringValue)
	case typ.Equals(cty.Bool):
		boolValue, ok := value.(bool)
		if !ok {
			t.Fatalf("expected bool for %s, got %T", typ.FriendlyName(), value)
		}
		return cty.BoolVal(boolValue)
	case typ.Equals(cty.Number):
		intValue, ok := value.(int)
		if !ok {
			t.Fatalf("expected int for %s, got %T", typ.FriendlyName(), value)
		}
		return cty.NumberIntVal(int64(intValue))
	default:
		t.Fatalf("unsupported raw config type %s", typ.FriendlyName())
		return cty.NilVal
	}
}

func natFirewallUnitResourceConfig(t *testing.T, r *schema.Resource, config map[string]interface{}) (cty.Value, *sdktf.ResourceConfig) {
	t.Helper()
	raw := natFirewallRawConfigValue(t, r, config)
	return raw, sdktf.NewResourceConfigShimmed(raw, r.CoreConfigSchema())
}

func natFirewallUnitState(t *testing.T, r *schema.Resource, config map[string]interface{}, id string) *sdktf.InstanceState {
	t.Helper()
	data := schema.TestResourceDataRaw(t, r.Schema, config)
	data.SetId(id)
	return data.State()
}

func natFirewallUnitPlanState(t *testing.T, r *schema.Resource, config map[string]interface{}, prior *sdktf.InstanceState) *sdktf.InstanceState {
	t.Helper()
	raw := natFirewallRawConfigValue(t, r, config)
	if prior == nil {
		return &sdktf.InstanceState{RawConfig: raw, Attributes: map[string]string{}}
	}
	return &sdktf.InstanceState{
		ID:           prior.ID,
		Attributes:   prior.Attributes,
		Ephemeral:    prior.Ephemeral,
		Meta:         prior.Meta,
		Identity:     prior.Identity,
		ProviderMeta: prior.ProviderMeta,
		RawConfig:    raw,
		RawState:     prior.RawState,
		RawPlan:      prior.RawPlan,
		Tainted:      prior.Tainted,
	}
}

func TestUnitCloudFirewallNatFirewallServiceModeZonesDiff(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mode    string
		zones   []interface{}
		omit    bool
		wantErr string
	}{
		{name: "primary standby pair", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"}},
		{name: "primary standby single zone", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-j"}},
		{name: "omitted service arguments", omit: true},
		{name: "multi primary omitted", mode: "MultiPrimary", omit: true},
		{name: "multi primary with zones is forwarded to the service", mode: "MultiPrimary", zones: []interface{}{"cn-hangzhou-j"}},
		{name: "three zones allowed by the API contract", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-j", "cn-hangzhou-k", "cn-hangzhou-i"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallNatFirewall()
			config := natFirewallUnitConfig()
			if tc.mode == "" {
				delete(config, "firewall_service_mode")
			} else {
				config["firewall_service_mode"] = tc.mode
			}
			if tc.omit {
				delete(config, "firewall_service_zones")
			} else {
				config["firewall_service_zones"] = tc.zones
			}
			_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
			var err error
			if validationDiags := r.Validate(resourceConfig); validationDiags.HasError() {
				err = fmt.Errorf("configuration validation failed: %v", validationDiags)
			} else {
				_, err = r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
			}
			if tc.wantErr == "" && err != nil {
				t.Fatalf("unexpected diff error: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("diff error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}

	t.Run("existing computed zones may remain omitted", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		state := natFirewallUnitState(t, r, natFirewallUnitConfig(), "proxy-test")
		config := natFirewallUnitConfig()
		delete(config, "firewall_service_zones")
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		if validationDiags := r.Validate(resourceConfig); validationDiags.HasError() {
			t.Fatalf("unexpected validation error: %v", validationDiags)
		}
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("computed zones must converge without configuration: %#v", diff.Attributes)
		}
	})

	t.Run("replacement with omitted zones lets the service choose", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		state := natFirewallUnitState(t, r, natFirewallUnitConfig(), "proxy-test")
		config := natFirewallUnitConfig()
		delete(config, "firewall_service_zones")
		config["proxy_name"] = "proxy-replacement"
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		if validationDiags := r.Validate(resourceConfig); validationDiags.HasError() {
			t.Fatalf("unexpected validation error: %v", validationDiags)
		}
		diff, err := r.SimpleDiff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("replacement without zones must still replace: %#v", diff)
		}
	})
}

func TestUnitCloudFirewallNatFirewallServiceZonesTransitions(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	oldConfig := natFirewallUnitConfig()
	state := natFirewallUnitState(t, r, oldConfig, "proxy-test")
	for _, tc := range []struct {
		name        string
		mode        string
		zones       []interface{}
		omit        bool
		wantEmpty   bool
		wantReplace bool
	}{
		{name: "service assigned standby converges", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-j"}, wantEmpty: true},
		{name: "reordered zones replace", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}, wantReplace: true},
		{name: "single zone switch replaces", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-k"}, wantReplace: true},
		{name: "primary change replaces", mode: "PrimaryStandby", zones: []interface{}{"cn-hangzhou-i"}, wantReplace: true},
		{name: "multi primary transition replaces", mode: "MultiPrimary", omit: true, wantReplace: true},
		{name: "multi primary with single zone transition replaces", mode: "MultiPrimary", zones: []interface{}{"cn-hangzhou-j"}, wantReplace: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := natFirewallUnitConfig()
			if tc.mode == "" {
				delete(config, "firewall_service_mode")
			} else {
				config["firewall_service_mode"] = tc.mode
			}
			if tc.omit {
				delete(config, "firewall_service_zones")
			} else {
				config["firewall_service_zones"] = tc.zones
			}
			_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
			diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantEmpty && diff != nil && !diff.Empty() {
				t.Fatalf("unexpected diff: %#v", diff.Attributes)
			}
			if tc.wantReplace && (diff == nil || !diff.RequiresNew()) {
				t.Fatalf("diff does not require replacement: %#v", diff)
			}
		})
	}
}

func TestUnitCloudFirewallNatFirewallServiceZonesEdgeTransitions(t *testing.T) {
	t.Run("two zone reduction to primary keeps recorded zones", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		state := natFirewallUnitState(t, r, natFirewallUnitConfig(), "proxy-test")
		config := natFirewallUnitConfig()
		config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("reducing to the configured primary must keep the recorded zones: %#v", diff.Attributes)
		}
	})

	t.Run("single zone while replacing marks zones computed", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		state := natFirewallUnitState(t, r, natFirewallUnitConfig(), "proxy-test")
		config := natFirewallUnitConfig()
		config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
		config["proxy_name"] = "proxy-replacement"
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("replacement must require replacement: %#v", diff)
		}
		if attr := diff.Attributes["firewall_service_zones.#"]; attr == nil || !attr.NewComputed {
			t.Fatalf("replacement with a single configured zone must plan unknown zones: %#v", diff.Attributes)
		}
	})

	t.Run("empty zone list keeps recorded zones", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		state := natFirewallUnitState(t, r, natFirewallUnitConfig(), "proxy-test")
		config := natFirewallUnitConfig()
		config["firewall_service_zones"] = []interface{}{}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("empty zone list must keep the recorded zones: %#v", diff.Attributes)
		}
	})

	t.Run("new resource with empty zone list plans computed zones", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		config := natFirewallUnitConfig()
		config["firewall_service_zones"] = []interface{}{}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil {
			t.Fatal("empty zone list create must produce a diff")
		}
		if attr := diff.Attributes["firewall_service_zones.#"]; attr == nil || !attr.NewComputed {
			t.Fatalf("empty zone list create must plan unknown zones: %#v", diff.Attributes)
		}
	})

	t.Run("single zone read-back converges", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		stateConfig["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, stateConfig)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, stateConfig, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("single zone read-back must converge: %#v", diff.Attributes)
		}
	})

	t.Run("single zone matching first of three converges", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		stateConfig["firewall_service_zones"] = []interface{}{"cn-hangzhou-j", "cn-hangzhou-k", "cn-hangzhou-i"}
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		config := natFirewallUnitConfig()
		config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("single zone matching the recorded first zone must converge: %#v", diff.Attributes)
		}
	})

	t.Run("multi primary single zone keeps recorded list", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		stateConfig["firewall_service_mode"] = "MultiPrimary"
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		config := natFirewallUnitConfig()
		config["firewall_service_mode"] = "MultiPrimary"
		config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff != nil && !diff.Empty() {
			t.Fatalf("multi primary single zone matching recorded first zone must converge: %#v", diff.Attributes)
		}
	})

	t.Run("multi primary single zone with different first replaces", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		stateConfig["firewall_service_mode"] = "MultiPrimary"
		stateConfig["firewall_service_zones"] = []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		config := natFirewallUnitConfig()
		config["firewall_service_mode"] = "MultiPrimary"
		config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("multi primary single zone with a new first zone must replace: %#v", diff)
		}
	})

	t.Run("whole unknown zone list plans replacement", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		delete(stateConfig, "firewall_service_mode")
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		base := natFirewallUnitConfig()
		delete(base, "firewall_service_mode")
		raw := natFirewallRawConfigValue(t, r, base)
		values := raw.AsValueMap()
		values["firewall_service_zones"] = cty.UnknownVal(cty.List(cty.String))
		unknownRaw := cty.ObjectVal(values)
		planState := natFirewallUnitPlanState(t, r, base, state)
		planState.RawConfig = unknownRaw
		resourceConfig := sdktf.NewResourceConfigShimmed(unknownRaw, r.CoreConfigSchema())
		diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("whole unknown zone list must replace: %#v", diff)
		}
		if attr := diff.Attributes["firewall_service_zones.#"]; attr == nil || !attr.NewComputed {
			t.Fatalf("whole unknown zone list must plan computed zones: %#v", diff.Attributes)
		}
		if attr := diff.Attributes["firewall_service_mode"]; attr == nil || !attr.NewComputed {
			t.Fatalf("omitted mode with unknown zone list must be computed: %#v", diff.Attributes)
		}
	})

	t.Run("partially unknown zone list plans mode computed", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		delete(stateConfig, "firewall_service_mode")
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		base := natFirewallUnitConfig()
		delete(base, "firewall_service_mode")
		raw := natFirewallRawConfigValue(t, r, base)
		values := raw.AsValueMap()
		values["firewall_service_zones"] = cty.ListVal([]cty.Value{cty.UnknownVal(cty.String), cty.StringVal("cn-hangzhou-k")})
		unknownRaw := cty.ObjectVal(values)
		planState := natFirewallUnitPlanState(t, r, base, state)
		planState.RawConfig = unknownRaw
		resourceConfig := sdktf.NewResourceConfigShimmed(unknownRaw, r.CoreConfigSchema())
		diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("partially unknown zone list must replace: %#v", diff)
		}
		if attr := diff.Attributes["firewall_service_mode"]; attr == nil || !attr.NewComputed {
			t.Fatalf("omitted mode with partially unknown zone list must be computed: %#v", diff.Attributes)
		}
	})

	t.Run("zone growth with omitted mode plans mode computed", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		stateConfig := natFirewallUnitConfig()
		delete(stateConfig, "firewall_service_mode")
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		config := natFirewallUnitConfig()
		delete(config, "firewall_service_mode")
		config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j", "cn-hangzhou-k", "cn-hangzhou-i"}
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("zone growth must replace: %#v", diff)
		}
		if attr := diff.Attributes["firewall_service_mode"]; attr == nil || !attr.NewComputed {
			t.Fatalf("omitted mode on zone-triggered replacement must be computed: %#v", diff.Attributes)
		}
	})
}

func TestUnitCloudFirewallNatFirewallEmptyRecordedZonesConverge(t *testing.T) {
	newEmptyState := func(t *testing.T, r *schema.Resource) *sdktf.InstanceState {
		t.Helper()
		stateConfig := natFirewallUnitConfig()
		stateConfig["firewall_service_zones"] = []interface{}{}
		state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
		state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
		return state
	}

	for _, tc := range []struct {
		name   string
		mutate func(map[string]interface{})
	}{
		{name: "omitted zones", mutate: func(config map[string]interface{}) {
			delete(config, "firewall_service_zones")
		}},
		{name: "omitted zones and mode", mutate: func(config map[string]interface{}) {
			delete(config, "firewall_service_zones")
			delete(config, "firewall_service_mode")
		}},
		{name: "empty zone list", mutate: func(config map[string]interface{}) {
			config["firewall_service_zones"] = []interface{}{}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := cloudfirewall.ResourceCloudFirewallNatFirewall()
			state := newEmptyState(t, r)
			config := natFirewallUnitConfig()
			tc.mutate(config)
			_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
			diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
			if err != nil {
				t.Fatal(err)
			}
			if diff != nil && !diff.Empty() {
				t.Fatalf("empty recorded zones must converge without a diff: %#v", diff.Attributes)
			}
			if diff != nil && diff.RequiresNew() {
				t.Fatalf("empty recorded zones must not require replacement: %#v", diff.Attributes)
			}
		})
	}

	t.Run("empty recorded zones still replace on force new change", func(t *testing.T) {
		r := cloudfirewall.ResourceCloudFirewallNatFirewall()
		state := newEmptyState(t, r)
		config := natFirewallUnitConfig()
		delete(config, "firewall_service_zones")
		config["proxy_name"] = "proxy-replacement"
		_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
		diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff == nil || !diff.RequiresNew() {
			t.Fatalf("replacement on another force-new field must still replace: %#v", diff)
		}
	})
}

func TestUnitCloudFirewallNatFirewallFwVswitchZoneIdManagedDiff(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	oldConfig := natFirewallUnitConfig()
	state := natFirewallUnitState(t, r, oldConfig, "proxy-test")
	state.RawState = natFirewallRawConfigValue(t, r, oldConfig)
	config := natFirewallUnitConfig()
	config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("managed null to configured must replace, got %#v", diff)
	}

	managedEmptyRaw := natFirewallUnitConfig()
	managedEmptyRaw["fw_vswitch_zone_id"] = ""
	state = natFirewallUnitState(t, r, managedEmptyRaw, "proxy-test")
	state.RawState = natFirewallRawConfigValue(t, r, managedEmptyRaw)
	diff, err = r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("managed old-empty to configured must replace, got %#v", diff)
	}

	oldConfig["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	state = natFirewallUnitState(t, r, oldConfig, "proxy-test")
	state.RawState = natFirewallRawConfigValue(t, r, oldConfig)
	config["fw_vswitch_zone_id"] = "cn-hangzhou-h"
	_, resourceConfig = natFirewallUnitResourceConfig(t, r, config)
	diff, err = r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("managed non-empty change must replace, got %#v", diff)
	}

	importedRaw := natFirewallUnitConfig()
	importedRaw["fw_vswitch_zone_id"] = "__alicloud_imported_fw_vswitch_zone_id__"
	state = natFirewallUnitState(t, r, importedRaw, "proxy-imported")
	state.RawState = natFirewallRawConfigValue(t, r, importedRaw)
	config = natFirewallUnitConfig()
	config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	_, resourceConfig = natFirewallUnitResourceConfig(t, r, config)
	diff, err = r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("imported marker to configured must not replace, got %#v", diff.Attributes)
	}
	if diff == nil || diff.Attributes["fw_vswitch_zone_id"] == nil || diff.Attributes["fw_vswitch_zone_id"].New != "cn-hangzhou-i" {
		t.Fatalf("imported configuration was not adopted into planned state: %#v", diff)
	}
}

func newNatFirewallUnitClient(t *testing.T, handler http.HandlerFunc) *client.AliyunClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse RPC form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("unit-test-key").SetAccessKeySecret("unit-test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	endpoints := &sync.Map{}
	endpoints.Store("cloudfw", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("NO_PROXY", "127.0.0.1,localhost")
	client, err := client.NewClient(&config.Config{
		AccessKey: "unit-test-key", SecretKey: "unit-test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "ResourceOwner", Protocol: "HTTP", SkipRegionValidation: true,
		Endpoints: endpoints, SignVersion: &sync.Map{}, ClientReadTimeout: 5000, ClientConnectTimeout: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func writeNatFirewallUnitJSON(t *testing.T, w http.ResponseWriter, status int, body map[string]interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Errorf("write RPC response: %v", err)
	}
}

func assertNatFirewallCreateWire(t *testing.T, form map[string][]string, mode string, zones []string, fwZone string) {
	t.Helper()
	if form == nil || len(form["Action"]) != 1 || form["Action"][0] != "CreateSecurityProxy" {
		t.Fatalf("CreateSecurityProxy was not captured: %#v", form)
	}
	if mode == "" {
		if _, ok := form["FirewallServiceMode"]; ok {
			t.Fatalf("FirewallServiceMode must be absent: %#v", form["FirewallServiceMode"])
		}
	} else if got := form["FirewallServiceMode"]; len(got) != 1 || got[0] != mode {
		t.Fatalf("FirewallServiceMode = %v, want %q", got, mode)
	}
	if len(zones) == 0 {
		for key := range form {
			if strings.HasPrefix(key, "FirewallServiceZones.") {
				t.Fatalf("unexpected serialized zones key %s=%v", key, form[key])
			}
		}
	}
	for index, zone := range zones {
		key := fmt.Sprintf("FirewallServiceZones.%d", index+1)
		if got := form[key]; len(got) != 1 || got[0] != zone {
			t.Fatalf("%s = %v, want %q", key, got, zone)
		}
	}
	if fwZone == "" {
		if _, ok := form["FwVswitchZoneId"]; ok {
			t.Fatalf("FwVswitchZoneId must be absent: %#v", form["FwVswitchZoneId"])
		}
	} else if got := form["FwVswitchZoneId"]; len(got) != 1 || got[0] != fwZone {
		t.Fatalf("FwVswitchZoneId = %v, want %q", got, fwZone)
	}
}

func applyNatFirewallCreateThroughFixture(t *testing.T, config map[string]interface{}) map[string][]string {
	t.Helper()
	var createForm map[string][]string
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "CreateSecurityProxy" {
			t.Errorf("unexpected RPC action %s", r.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
			return
		}
		createForm = r.Form
		writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{
			"Code": "SyntheticStop", "Message": "stop after request capture",
		})
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	raw, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("public Diff failed: %v", err)
	}
	diff.RawConfig = raw
	if _, diags := r.Apply(context.Background(), nil, diff, client); !diags.HasError() {
		t.Fatal("synthetic create rejection must be surfaced")
	}
	return createForm
}

func TestUnitCloudFirewallNatFirewallImportedMarkerClearsWhenUnset(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	importedRaw := natFirewallUnitConfig()
	importedRaw["fw_vswitch_zone_id"] = "__alicloud_imported_fw_vswitch_zone_id__"
	state := natFirewallUnitState(t, r, importedRaw, "proxy-imported")
	state.RawState = natFirewallRawConfigValue(t, r, importedRaw)

	clearedConfig := natFirewallUnitConfig()
	delete(clearedConfig, "fw_vswitch_zone_id")
	clearedParsed, clearedResourceConfig := natFirewallUnitResourceConfig(t, r, clearedConfig)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, clearedConfig, state), clearedResourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil {
		t.Fatal("import marker must be cleared in the first plan")
	}
	if diff.RequiresNew() {
		t.Fatalf("clearing the import marker must not replace: %#v", diff.Attributes)
	}
	if attr := diff.Attributes["fw_vswitch_zone_id"]; attr == nil || !attr.NewComputed {
		t.Fatalf("cleared fw_vswitch_zone_id diff = %#v, want a computed clear", attr)
	}

	createCalls := 0
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "CreateSecurityProxy":
			createCalls++
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedCreate"})
		case "DescribeNatFirewallList":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"NatFirewallList": []interface{}{map[string]interface{}{
					"ProxyId": "proxy-imported", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				}},
			})
		default:
			t.Errorf("unexpected RPC action %s", req.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})
	diff.RawConfig = clearedParsed
	applied, diags := r.Apply(context.Background(), state, diff, client)
	if diags.HasError() {
		t.Fatalf("clearing apply failed: %v", diags)
	}
	if createCalls != 0 {
		t.Fatalf("clearing the import marker must not create a resource, got %d create calls", createCalls)
	}
	if applied == nil || applied.Attributes["fw_vswitch_zone_id"] != "" {
		t.Fatalf("cleared state fw_vswitch_zone_id = %#v, want empty", applied)
	}

	followUp, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, clearedConfig, applied), clearedResourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if followUp != nil && !followUp.Empty() {
		t.Fatalf("cleared import marker plan is not empty: %#v", followUp.Attributes)
	}

	var createForm map[string][]string
	replaceClient := newNatFirewallUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Form.Get("Action") != "CreateSecurityProxy" {
			t.Errorf("unexpected RPC action %s", req.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
			return
		}
		createForm = req.Form
		writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "SyntheticStop", "Message": "stop after request capture"})
	})
	laterConfig := natFirewallUnitConfig()
	laterConfig["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	laterRaw, laterResourceConfig := natFirewallUnitResourceConfig(t, r, laterConfig)
	replaceDiff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, laterConfig, applied), laterResourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if replaceDiff == nil || !replaceDiff.RequiresNew() {
		t.Fatalf("adding fw_vswitch_zone_id after clearing the import marker must replace: %#v", replaceDiff)
	}
	replaceDiff.RawConfig = laterRaw
	createState := &sdktf.InstanceState{Attributes: applied.Attributes, RawState: applied.RawState}
	if _, diags := r.Apply(context.Background(), createState, replaceDiff, replaceClient); !diags.HasError() {
		t.Fatal("synthetic create rejection must be surfaced")
	}
	assertNatFirewallCreateWire(t, createForm, "PrimaryStandby", []string{"cn-hangzhou-j", "cn-hangzhou-k"}, "cn-hangzhou-i")
}

func natFirewallCreateMockClient(t *testing.T, createForm *map[string][]string) *client.AliyunClient {
	t.Helper()
	return newNatFirewallUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "CreateSecurityProxy":
			if createForm != nil {
				*createForm = req.Form
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"ProxyId": "proxy-test"})
		case "SwitchSecurityProxy":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{})
		case "DescribeNatFirewallList":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"NatFirewallList": []interface{}{map[string]interface{}{
					"ProxyId": "proxy-test", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				}},
			})
		default:
			t.Errorf("unexpected RPC action %s", req.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})
}

func TestUnitCloudFirewallNatFirewallFwVswitchZoneIdUnknownConfigReplaces(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	config := natFirewallUnitConfig()
	state := natFirewallUnitState(t, r, config, "proxy-managed")
	state.RawState = natFirewallRawConfigValue(t, r, config)
	knownConfig := natFirewallUnitConfig()
	knownConfig["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	knownRaw := natFirewallRawConfigValue(t, r, knownConfig)
	values := knownRaw.AsValueMap()
	values["fw_vswitch_zone_id"] = cty.UnknownVal(cty.String)
	unknownRaw := cty.ObjectVal(values)
	planState := natFirewallUnitPlanState(t, r, config, state)
	planState.RawConfig = unknownRaw
	planState.RawPlan = unknownRaw
	resourceConfig := sdktf.NewResourceConfigShimmed(unknownRaw, r.CoreConfigSchema())
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("unknown configured fw_vswitch_zone_id must require replacement: %#v", diff)
	}
	attr := diff.Attributes["fw_vswitch_zone_id"]
	if attr == nil || !attr.RequiresNew || !attr.NewComputed {
		t.Fatalf("fw_vswitch_zone_id diff = %#v, want a computed replacement", attr)
	}

	var createForm map[string][]string
	diff.RawConfig = knownRaw
	createState := &sdktf.InstanceState{Attributes: state.Attributes, RawState: state.RawState}
	applied, diags := r.Apply(context.Background(), createState, diff, natFirewallCreateMockClient(t, &createForm))
	if diags.HasError() {
		t.Fatalf("replacement create failed: %v", diags)
	}
	if applied == nil || applied.Attributes["fw_vswitch_zone_id"] != "cn-hangzhou-i" {
		t.Fatalf("replaced state fw_vswitch_zone_id = %#v, want the resolved value", applied)
	}
	if got := createForm["FwVswitchZoneId"]; len(got) != 1 || got[0] != "cn-hangzhou-i" {
		t.Fatalf("CreateSecurityProxy FwVswitchZoneId = %v, want cn-hangzhou-i", got)
	}
	applied.RawState = knownRaw
	_, resolvedConfig := natFirewallUnitResourceConfig(t, r, knownConfig)
	followUp, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, knownConfig, applied), resolvedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if followUp != nil && !followUp.Empty() {
		t.Fatalf("replacement follow-up plan is not empty: %#v", followUp.Attributes)
	}
}

func TestUnitCloudFirewallNatFirewallPendingFwZoneMarkerReplaces(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	pending := natFirewallUnitConfig()
	pending["fw_vswitch_zone_id"] = "__alicloud_pending_fw_vswitch_zone_id__"
	state := natFirewallUnitState(t, r, pending, "proxy-created")
	state.RawState = natFirewallRawConfigValue(t, r, pending)
	config := natFirewallUnitConfig()
	config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("configured value over a deferred marker must replace: %#v", diff)
	}
}

func TestUnitCloudFirewallNatFirewallIgnoredPendingFwZoneConverges(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	pending := natFirewallUnitConfig()
	pending["fw_vswitch_zone_id"] = "__alicloud_pending_fw_vswitch_zone_id__"
	state := natFirewallUnitState(t, r, pending, "proxy-created")
	state.RawState = natFirewallRawConfigValue(t, r, pending)
	config := natFirewallUnitConfig()
	config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	knownRaw := natFirewallRawConfigValue(t, r, config)
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, pending)
	planState := natFirewallUnitPlanState(t, r, pending, state)
	planState.RawConfig = knownRaw
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil {
		t.Fatalf("ignored pending fw_vswitch_zone_id must not fail plan: %v", err)
	}
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("ignored pending fw_vswitch_zone_id must not require replacement: %#v", diff)
	}
}

func TestUnitCloudFirewallNatFirewallIgnoredFwZoneReplacementKeepsAppliedValue(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	stateConfig := natFirewallUnitConfig()
	stateConfig["fw_vswitch_zone_id"] = "cn-hangzhou-h"
	state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
	state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
	configured := natFirewallUnitConfig()
	configured["fw_vswitch_zone_id"] = "cn-hangzhou-j"
	configured["proxy_name"] = "proxy-replacement"
	knownRaw := natFirewallRawConfigValue(t, r, configured)
	proposed := natFirewallUnitConfig()
	proposed["fw_vswitch_zone_id"] = "cn-hangzhou-h"
	proposed["proxy_name"] = "proxy-replacement"
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, proposed)
	planState := natFirewallUnitPlanState(t, r, proposed, state)
	planState.RawConfig = knownRaw
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("proxy_name replacement must require replacement: %#v", diff)
	}
	var createForm map[string][]string
	diff.RawConfig = knownRaw
	createState := &sdktf.InstanceState{Attributes: state.Attributes, RawState: state.RawState}
	applied, diags := r.Apply(context.Background(), createState, diff, natFirewallCreateMockClient(t, &createForm))
	if diags.HasError() {
		t.Fatalf("ignored fw_vswitch_zone_id replacement failed: %v", diags)
	}
	if got := createForm["FwVswitchZoneId"]; len(got) != 1 || got[0] != "cn-hangzhou-h" {
		t.Fatalf("CreateSecurityProxy FwVswitchZoneId = %v, want applied ignored value cn-hangzhou-h", got)
	}
	if applied == nil || applied.Attributes["fw_vswitch_zone_id"] != "cn-hangzhou-h" {
		t.Fatalf("applied fw_vswitch_zone_id = %#v, want the planned applied value cn-hangzhou-h", applied)
	}
}

func TestUnitCloudFirewallNatFirewallIgnoredFwZoneFromEmptyStateStaysEmpty(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	stateConfig := natFirewallUnitConfig()
	stateConfig["fw_vswitch_zone_id"] = ""
	state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
	state.RawState = natFirewallRawConfigValue(t, r, stateConfig)
	configured := natFirewallUnitConfig()
	configured["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	configured["proxy_name"] = "proxy-replacement"
	knownRaw := natFirewallRawConfigValue(t, r, configured)
	proposed := natFirewallUnitConfig()
	proposed["fw_vswitch_zone_id"] = ""
	proposed["proxy_name"] = "proxy-replacement"
	proposedRaw := natFirewallRawConfigValue(t, r, proposed)
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, proposed)
	planState := natFirewallUnitPlanState(t, r, proposed, state)
	planState.RawConfig = knownRaw
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("proxy_name replacement must require replacement: %#v", diff)
	}
	var createForm map[string][]string
	diff.RawConfig = knownRaw
	diff.RawPlan = proposedRaw
	createState := &sdktf.InstanceState{Attributes: state.Attributes, RawState: state.RawState, RawPlan: proposedRaw}
	applied, diags := r.Apply(context.Background(), createState, diff, natFirewallCreateMockClient(t, &createForm))
	if diags.HasError() {
		t.Fatalf("ignored fw_vswitch_zone_id from empty state failed: %v", diags)
	}
	if got := createForm["FwVswitchZoneId"]; len(got) != 0 {
		t.Fatalf("CreateSecurityProxy FwVswitchZoneId = %v, want omitted for ignored value", got)
	}
	if applied == nil || applied.Attributes["fw_vswitch_zone_id"] != "" {
		t.Fatalf("applied fw_vswitch_zone_id = %#v, want empty planned value", applied)
	}
}

func TestUnitCloudFirewallNatFirewallIgnoredServiceParamsReplacementKeepsPlannedValues(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	stateConfig := natFirewallUnitConfig()
	stateConfig["firewall_service_mode"] = "MultiPrimary"
	stateConfig["firewall_service_zones"] = []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}
	state := natFirewallUnitState(t, r, stateConfig, "proxy-test")
	state.RawState = natFirewallRawConfigValue(t, r, stateConfig)

	configured := natFirewallUnitConfig()
	configured["firewall_service_mode"] = "PrimaryStandby"
	configured["firewall_service_zones"] = []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"}
	configured["proxy_name"] = "proxy-replacement"
	knownRaw := natFirewallRawConfigValue(t, r, configured)

	proposed := natFirewallUnitConfig()
	proposed["firewall_service_mode"] = "MultiPrimary"
	proposed["firewall_service_zones"] = []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"}
	proposed["proxy_name"] = "proxy-replacement"
	proposedRaw := natFirewallRawConfigValue(t, r, proposed)
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, proposed)
	planState := natFirewallUnitPlanState(t, r, proposed, state)
	planState.RawConfig = knownRaw
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff == nil || !diff.RequiresNew() {
		t.Fatalf("proxy_name replacement must require replacement: %#v", diff)
	}
	var createForm map[string][]string
	diff.RawConfig = knownRaw
	diff.RawPlan = proposedRaw
	createState := &sdktf.InstanceState{Attributes: state.Attributes, RawState: state.RawState, RawPlan: proposedRaw}
	applied, diags := r.Apply(context.Background(), createState, diff, newNatFirewallUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "CreateSecurityProxy":
			createForm = req.Form
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"ProxyId": "proxy-test"})
		case "SwitchSecurityProxy":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{})
		case "DescribeNatFirewallList":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"NatFirewallList": []interface{}{map[string]interface{}{
					"ProxyId": "proxy-test", "ProxyName": "proxy-replacement", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "MultiPrimary",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-k", "cn-hangzhou-j"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				}},
			})
		default:
			t.Errorf("unexpected RPC action %s", req.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	}))
	if diags.HasError() {
		t.Fatalf("ignored service params replacement failed: %v", diags)
	}
	assertNatFirewallCreateWire(t, createForm, "MultiPrimary", []string{"cn-hangzhou-k", "cn-hangzhou-j"}, "")
	if applied == nil || applied.Attributes["firewall_service_mode"] != "MultiPrimary" {
		t.Fatalf("applied firewall_service_mode = %#v, want the planned applied value MultiPrimary", applied)
	}
	if applied.Attributes["firewall_service_zones.#"] != "2" ||
		applied.Attributes["firewall_service_zones.0"] != "cn-hangzhou-k" ||
		applied.Attributes["firewall_service_zones.1"] != "cn-hangzhou-j" {
		t.Fatalf("applied firewall_service_zones = %#v, want the planned applied order", applied.Attributes)
	}
}

func TestUnitCloudFirewallNatFirewallSingleZoneUnknownPlanCreateSendsConfiguredZone(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	configured := natFirewallUnitConfig()
	configured["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
	knownRaw := natFirewallRawConfigValue(t, r, configured)
	values := knownRaw.AsValueMap()
	values["firewall_service_zones"] = cty.UnknownVal(cty.List(cty.String))
	unknownPlan := cty.ObjectVal(values)
	planState := natFirewallUnitPlanState(t, r, configured, nil)
	planState.RawConfig = knownRaw
	planState.RawPlan = unknownPlan
	resourceConfig := sdktf.NewResourceConfigShimmed(unknownPlan, r.CoreConfigSchema())
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("plan failed: %v", err)
	}
	var createForm map[string][]string
	diff.RawConfig = knownRaw
	diff.RawPlan = unknownPlan
	createState := &sdktf.InstanceState{Attributes: map[string]string{}, RawPlan: unknownPlan}
	if _, diags := r.Apply(context.Background(), createState, diff, natFirewallCreateMockClient(t, &createForm)); diags.HasError() {
		t.Fatalf("single-zone create with unknown planned zones failed: %v", diags)
	}
	assertNatFirewallCreateWire(t, createForm, "PrimaryStandby", []string{"cn-hangzhou-j"}, "")
}

func TestUnitCloudFirewallNatFirewallUnknownFwZoneCreateRecordsState(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	knownConfig := natFirewallUnitConfig()
	knownConfig["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	knownRaw := natFirewallRawConfigValue(t, r, knownConfig)
	values := knownRaw.AsValueMap()
	values["fw_vswitch_zone_id"] = cty.UnknownVal(cty.String)
	unknownRaw := cty.ObjectVal(values)
	planState := natFirewallUnitPlanState(t, r, natFirewallUnitConfig(), nil)
	planState.RawConfig = unknownRaw
	planState.RawPlan = unknownRaw
	resourceConfig := sdktf.NewResourceConfigShimmed(unknownRaw, r.CoreConfigSchema())
	diff, err := r.Diff(context.Background(), planState, resourceConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("plan failed: %v", err)
	}
	var createForm map[string][]string
	diff.RawConfig = knownRaw
	state, diags := r.Apply(context.Background(), nil, diff, natFirewallCreateMockClient(t, &createForm))
	if diags.HasError() {
		t.Fatalf("create failed: %v", diags)
	}
	if state == nil || state.Attributes["fw_vswitch_zone_id"] != "cn-hangzhou-i" {
		t.Fatalf("created state fw_vswitch_zone_id = %#v, want the resolved value", state)
	}
	if got := createForm["FwVswitchZoneId"]; len(got) != 1 || got[0] != "cn-hangzhou-i" {
		t.Fatalf("CreateSecurityProxy FwVswitchZoneId = %v, want cn-hangzhou-i", got)
	}
	state.RawState = knownRaw
	_, resolvedConfig := natFirewallUnitResourceConfig(t, r, knownConfig)
	followUp, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, knownConfig, state), resolvedConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if followUp != nil && !followUp.Empty() {
		t.Fatalf("create follow-up plan is not empty: %#v", followUp.Attributes)
	}
}

func TestUnitCloudFirewallNatFirewallCreateServiceParams(t *testing.T) {
	config := natFirewallUnitConfig()
	config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	form := applyNatFirewallCreateThroughFixture(t, config)
	assertNatFirewallCreateWire(t, form, "PrimaryStandby", []string{"cn-hangzhou-j", "cn-hangzhou-k"}, "cn-hangzhou-i")
}

func TestUnitCloudFirewallNatFirewallCreateServiceParamsOmitted(t *testing.T) {
	t.Run("all service parameters omitted", func(t *testing.T) {
		config := natFirewallUnitConfig()
		delete(config, "firewall_service_mode")
		delete(config, "firewall_service_zones")
		form := applyNatFirewallCreateThroughFixture(t, config)
		assertNatFirewallCreateWire(t, form, "", nil, "")
	})
	t.Run("only independent vSwitch zone configured", func(t *testing.T) {
		config := natFirewallUnitConfig()
		delete(config, "firewall_service_mode")
		delete(config, "firewall_service_zones")
		config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
		form := applyNatFirewallCreateThroughFixture(t, config)
		assertNatFirewallCreateWire(t, form, "", nil, "cn-hangzhou-i")
	})
}

func TestUnitCloudFirewallNatFirewallCreateRetriesUnboundNatEip(t *testing.T) {
	createCalls := 0
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "CreateSecurityProxy":
			createCalls++
			if createCalls == 1 {
				writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{
					"Code": "ErrorNatEipNotBind", "Message": "NAT gateway does not bind NAT EIP", "RequestId": "unit-test",
				})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"ProxyId": "proxy-test"})
		case "SwitchSecurityProxy":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{})
		case "DescribeNatFirewallList":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"NatFirewallList": []interface{}{map[string]interface{}{
					"ProxyId": "proxy-test", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				}},
			})
		default:
			t.Errorf("unexpected RPC action %s", req.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	config := natFirewallUnitConfig()
	raw, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("public Diff failed: %v", err)
	}
	diff.RawConfig = raw
	applied, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("create must retry the NAT EIP sync rejection: %v", diags)
	}
	if createCalls != 2 {
		t.Fatalf("CreateSecurityProxy calls = %d, want 2 attempts after ErrorNatEipNotBind", createCalls)
	}
	if applied == nil || applied.ID != "proxy-test" {
		t.Fatalf("applied state = %#v, want proxy-test", applied)
	}
}

func TestUnitCloudFirewallNatFirewallCreateLegacyBusinessCodeFailsFast(t *testing.T) {
	for _, code := range []string{"-360809", "-360157", "-360839"} {
		t.Run(code, func(t *testing.T) {
			createCalls := 0
			client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") != "CreateSecurityProxy" {
					t.Errorf("unexpected RPC action %s", r.Form.Get("Action"))
				}
				createCalls++
				writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{
					"Code": code, "Message": "synthetic legacy business error", "RequestId": "unit-test",
				})
			})
			r := cloudfirewall.ResourceCloudFirewallNatFirewall()
			config := natFirewallUnitConfig()
			raw, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
			diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
			if err != nil || diff == nil {
				t.Fatalf("public Diff failed: %v", err)
			}
			diff.RawConfig = raw
			_, diags := r.Apply(context.Background(), nil, diff, client)
			if !diags.HasError() {
				t.Fatal("legacy business error code must fail the non-idempotent create")
			}
			if createCalls != 1 {
				t.Fatalf("CreateSecurityProxy calls = %d, want a single attempt for non-idempotent create", createCalls)
			}
			if !strings.Contains(fmt.Sprint(diags), code) {
				t.Fatalf("diagnostics = %v, want the legacy error code %s", diags, code)
			}
		})
	}
}

func TestUnitCloudFirewallNatFirewallCreateDoesNotRetryPrefixCodes(t *testing.T) {
	for _, code := range []string{"-3608", "ErrorNat"} {
		t.Run(code, func(t *testing.T) {
			createCalls := 0
			client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Form.Get("Action") != "CreateSecurityProxy" {
					t.Errorf("unexpected RPC action %s", r.Form.Get("Action"))
				}
				createCalls++
				writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{
					"Code": code, "Message": "synthetic prefix code", "RequestId": "unit-test",
				})
			})
			r := cloudfirewall.ResourceCloudFirewallNatFirewall()
			config := natFirewallUnitConfig()
			raw, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
			diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
			if err != nil || diff == nil {
				t.Fatalf("public Diff failed: %v", err)
			}
			diff.RawConfig = raw
			_, diags := r.Apply(context.Background(), nil, diff, client)
			if !diags.HasError() {
				t.Fatal("prefix error code must fail the non-idempotent create")
			}
			if createCalls != 1 {
				t.Fatalf("CreateSecurityProxy calls = %d, want a single exact-code matched attempt", createCalls)
			}
			if !strings.Contains(fmt.Sprint(diags), code) {
				t.Fatalf("diagnostics = %v, want the prefix error code %s", diags, code)
			}
		})
	}
}

func TestUnitCloudFirewallNatFirewallCreateRetriesNatGatewayNotFound(t *testing.T) {
	createCalls := 0
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, req *http.Request) {
		switch req.Form.Get("Action") {
		case "CreateSecurityProxy":
			createCalls++
			if createCalls == 1 {
				writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{
					"Code": "-360838", "Message": "The NAT gateway was not found", "RequestId": "unit-test",
				})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"ProxyId": "proxy-test"})
		case "SwitchSecurityProxy":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{})
		case "DescribeNatFirewallList":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"NatFirewallList": []interface{}{map[string]interface{}{
					"ProxyId": "proxy-test", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				}},
			})
		default:
			t.Errorf("unexpected RPC action %s", req.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	config := natFirewallUnitConfig()
	raw, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("public Diff failed: %v", err)
	}
	diff.RawConfig = raw
	applied, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("create must retry the transient NAT gateway lookup rejection: %v", diags)
	}
	if createCalls != 2 {
		t.Fatalf("CreateSecurityProxy calls = %d, want 2 attempts after -360838", createCalls)
	}
	if applied == nil || applied.ID != "proxy-test" {
		t.Fatalf("applied state = %#v, want proxy-test", applied)
	}
}

func TestUnitCloudFirewallNatFirewallSingleZoneCreateConverges(t *testing.T) {
	var createForm map[string][]string
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Form.Get("Action") {
		case "CreateSecurityProxy":
			createForm = r.Form
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"ProxyId": "proxy-test"})
		case "SwitchSecurityProxy":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{})
		case "DescribeNatFirewallList":
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount": 1,
				"NatFirewallList": []interface{}{map[string]interface{}{
					"ProxyId": "proxy-test", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				}},
			})
		default:
			t.Errorf("unexpected RPC action %s", r.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
		}
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	config := natFirewallUnitConfig()
	config["firewall_service_zones"] = []interface{}{"cn-hangzhou-j"}
	delete(config, "status")
	raw, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, nil), resourceConfig, nil)
	if err != nil || diff == nil {
		t.Fatalf("single-zone public Diff failed: %v", err)
	}
	diff.RawConfig = raw
	state, diags := r.Apply(context.Background(), nil, diff, client)
	if diags.HasError() {
		t.Fatalf("single-zone public Apply failed: %v", diags)
	}
	if state == nil || state.Attributes["firewall_service_zones.#"] != "2" || state.Attributes["firewall_service_zones.0"] != "cn-hangzhou-j" || state.Attributes["firewall_service_zones.1"] != "cn-hangzhou-k" {
		t.Fatalf("single-zone read-back state = %#v", state)
	}
	assertNatFirewallCreateWire(t, createForm, "PrimaryStandby", []string{"cn-hangzhou-j"}, "")
	if _, ok := createForm["FirewallServiceZones.2"]; ok {
		t.Fatalf("Create must not serialize the service-assigned standby: %v", createForm["FirewallServiceZones.2"])
	}

	_, followUpConfig := natFirewallUnitResourceConfig(t, r, config)
	followUpDiff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), followUpConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if followUpDiff != nil && !followUpDiff.Empty() {
		t.Fatalf("single-zone follow-up plan is not empty: %#v", followUpDiff.Attributes)
	}

	oldConfig := natFirewallUnitConfig()
	oldConfig["firewall_service_mode"] = "MultiPrimary"
	delete(oldConfig, "firewall_service_zones")
	oldState := natFirewallUnitState(t, r, oldConfig, "proxy-old")
	_, replacementConfig := natFirewallUnitResourceConfig(t, r, config)
	replacementDiff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, oldState), replacementConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if replacementDiff == nil || !replacementDiff.RequiresNew() {
		t.Fatalf("single-zone replacement must require replacement: %#v", replacementDiff)
	}
}

func natFirewallProtocolObject(t *testing.T, typ tftypes.Object, attrs map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	for name := range attrs {
		if _, ok := typ.AttributeTypes[name]; !ok {
			t.Fatalf("%q is not an attribute of %s", name, typ)
		}
	}
	full := make(map[string]tftypes.Value, len(typ.AttributeTypes))
	for name, attrType := range typ.AttributeTypes {
		if value, ok := attrs[name]; ok {
			full[name] = value
		} else {
			full[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tftypes.NewValue(typ, full)
}

func natFirewallProtocolDynamic(t *testing.T, typ tftypes.Type, value tftypes.Value) *tfprotov5.DynamicValue {
	t.Helper()
	dynamic, err := tfprotov5.NewDynamicValue(typ, value)
	if err != nil {
		t.Fatalf("encode %s: %v", typ, err)
	}
	return &dynamic
}

func natFirewallProtocolAttrs(t *testing.T, typ tftypes.Type, value *tfprotov5.DynamicValue) map[string]tftypes.Value {
	t.Helper()
	if value == nil {
		t.Fatal("protocol response carried no value")
	}
	decoded, err := value.Unmarshal(typ)
	if err != nil {
		t.Fatalf("decode %s: %v", typ, err)
	}
	attrs := map[string]tftypes.Value{}
	if err := decoded.As(&attrs); err != nil {
		t.Fatalf("read %s attributes: %v", typ, err)
	}
	return attrs
}

func TestUnitCloudFirewallNatFirewallImportAndManagedProtocolDiff(t *testing.T) {
	const typeName = "alicloud_cloud_firewall_nat_firewall"
	resource := cloudfirewall.ResourceCloudFirewallNatFirewall()
	provider := &schema.Provider{ResourcesMap: map[string]*schema.Resource{typeName: resource}}
	provider.SetMeta(&client.AliyunClient{})
	server := provider.GRPCProvider()
	ctx := context.Background()
	schemaResponse, err := server.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	objectType, ok := schemaResponse.ResourceSchemas[typeName].ValueType().(tftypes.Object)
	if !ok {
		t.Fatalf("resource schema type = %T, want tftypes.Object", schemaResponse.ResourceSchemas[typeName].ValueType())
	}
	stringValue := func(value string) tftypes.Value { return tftypes.NewValue(tftypes.String, value) }
	zoneList := tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{stringValue("cn-hangzhou-j"), stringValue("cn-hangzhou-k")})
	routeType := objectType.AttributeTypes["nat_route_entry_list"].(tftypes.List).ElementType
	route := tftypes.NewValue(routeType, map[string]tftypes.Value{
		"nexthop_id":       stringValue("ngw-test"),
		"destination_cidr": stringValue("0.0.0.0/0"),
		"nexthop_type":     stringValue("NatGateway"),
		"route_table_id":   stringValue("rtb-test"),
	})
	attrs := func(fwZone string) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"id":                     stringValue("proxy-test"),
			"nat_gateway_id":         stringValue("ngw-test"),
			"nat_route_entry_list":   tftypes.NewValue(objectType.AttributeTypes["nat_route_entry_list"], []tftypes.Value{route}),
			"proxy_name":             stringValue("proxy-test"),
			"region_no":              stringValue("cn-hangzhou"),
			"vpc_id":                 stringValue("vpc-test"),
			"status":                 stringValue("closed"),
			"firewall_service_mode":  stringValue("PrimaryStandby"),
			"firewall_service_zones": zoneList,
			"fw_vswitch_zone_id":     stringValue(fwZone),
		}
	}
	plan := func(prior, config tftypes.Value) *tfprotov5.PlanResourceChangeResponse {
		t.Helper()
		response, err := server.PlanResourceChange(ctx, &tfprotov5.PlanResourceChangeRequest{
			TypeName:         typeName,
			PriorState:       natFirewallProtocolDynamic(t, objectType, prior),
			ProposedNewState: natFirewallProtocolDynamic(t, objectType, config),
			Config:           natFirewallProtocolDynamic(t, objectType, config),
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, diagnostic := range response.Diagnostics {
			if diagnostic.Severity == tfprotov5.DiagnosticSeverityError {
				t.Fatalf("PlanResourceChange: %s: %s", diagnostic.Summary, diagnostic.Detail)
			}
		}
		return response
	}

	managedResponse := plan(
		natFirewallProtocolObject(t, objectType, attrs("")),
		natFirewallProtocolObject(t, objectType, attrs("cn-hangzhou-i")),
	)
	if len(managedResponse.RequiresReplace) == 0 {
		t.Fatal("managed null to configured did not require replacement")
	}

	importedResponse := plan(
		natFirewallProtocolObject(t, objectType, attrs("__alicloud_imported_fw_vswitch_zone_id__")),
		natFirewallProtocolObject(t, objectType, attrs("cn-hangzhou-i")),
	)
	if len(importedResponse.RequiresReplace) != 0 {
		t.Fatalf("imported configuration required replacement: %v", importedResponse.RequiresReplace)
	}
	plannedAttrs := natFirewallProtocolAttrs(t, objectType, importedResponse.PlannedState)
	var adoptedZone string
	if err := plannedAttrs["fw_vswitch_zone_id"].As(&adoptedZone); err != nil || adoptedZone != "cn-hangzhou-i" {
		t.Fatalf("planned imported fw_vswitch_zone_id = %q, err=%v", adoptedZone, err)
	}

	changedResponse := plan(
		natFirewallProtocolObject(t, objectType, attrs("cn-hangzhou-i")),
		natFirewallProtocolObject(t, objectType, attrs("cn-hangzhou-h")),
	)
	if len(changedResponse.RequiresReplace) == 0 {
		t.Fatal("adopted configuration change did not require replacement")
	}

	omittedZone := attrs("")
	delete(omittedZone, "fw_vswitch_zone_id")
	clearedResponse := plan(
		natFirewallProtocolObject(t, objectType, attrs("__alicloud_imported_fw_vswitch_zone_id__")),
		natFirewallProtocolObject(t, objectType, omittedZone),
	)
	if len(clearedResponse.RequiresReplace) != 0 {
		t.Fatalf("clearing the import marker required replacement: %v", clearedResponse.RequiresReplace)
	}
	clearedAttrs := natFirewallProtocolAttrs(t, objectType, clearedResponse.PlannedState)
	if clearedAttrs["fw_vswitch_zone_id"].IsKnown() && !clearedAttrs["fw_vswitch_zone_id"].IsNull() {
		var clearedZone string
		if err := clearedAttrs["fw_vswitch_zone_id"].As(&clearedZone); err != nil || clearedZone == "__alicloud_imported_fw_vswitch_zone_id__" {
			t.Fatalf("cleared imported fw_vswitch_zone_id = %q, err=%v, must not keep the import marker", clearedZone, err)
		}
	}
}

func TestUnitCloudFirewallNatFirewallReadIdentityWire(t *testing.T) {
	var queriedIds []string
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "DescribeNatFirewallList" {
			t.Errorf("unexpected RPC action %s", r.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
			return
		}
		queriedIds = append(queriedIds, r.Form.Get("ProxyId"))
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
			"TotalCount": 2,
			"NatFirewallList": []interface{}{
				map[string]interface{}{
					"ProxyId": "proxy-a", "ProxyName": "A", "NatGatewayId": "ngw-a", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-a", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
				},
				map[string]interface{}{
					"ProxyId": "proxy-b", "ProxyName": "B", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
					"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
					"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
					"NatRouteEntryList": []interface{}{map[string]interface{}{
						"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
					}},
				},
			},
		})
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	state, diags := r.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "proxy-b"}, client)
	if diags.HasError() {
		t.Fatalf("read target B failed: %v", diags)
	}
	if state.ID != "proxy-b" || state.Attributes["proxy_name"] != "B" || state.Attributes["nat_gateway_id"] != "ngw-test" {
		t.Fatalf("read bound the wrong object: ID=%q attributes=%#v", state.ID, state.Attributes)
	}
	state, diags = r.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "proxy-c"}, client)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "inconclusive DescribeNatFirewallList pagination") {
		t.Fatalf("read target behind repeated pages = %v, want an explicit inconclusive pagination error", diags)
	}
	if state == nil || state.ID != "proxy-c" {
		t.Fatalf("inconclusive pagination must keep the resource ID, got %#v", state)
	}
	if len(queriedIds) != 3 || queriedIds[0] != "proxy-b" || queriedIds[1] != "proxy-c" || queriedIds[2] != "proxy-c" {
		t.Fatalf("serialized ProxyId queries = %v, want [proxy-b proxy-c proxy-c] (page1 then repeated page stop)", queriedIds)
	}

	var pageNumbers []string
	pagedClient := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Form.Get("PageSize"); got != "50" {
			t.Errorf("PageSize = %q, want 50", got)
		}
		if got := r.Form.Get("PageNumber"); got != "" {
			t.Errorf("PageNumber must be absent from the declared PageNo request, got %q", got)
		}
		pageNumbers = append(pageNumbers, r.Form.Get("PageNo"))
		if r.Form.Get("PageNo") == "1" {
			items := make([]interface{}, helper.PageSizeLarge)
			for i := range items {
				items[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-a-%d", i)}
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": items})
			return
		}
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
			"TotalCount": 51,
			"NatFirewallList": []interface{}{map[string]interface{}{
				"ProxyId": "proxy-b", "ProxyName": "B", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
				"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
				"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
			}},
		})
	})
	state, diags = r.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "proxy-b"}, pagedClient)
	if diags.HasError() {
		t.Fatalf("read target on second page failed: %v", diags)
	}
	if state.ID != "proxy-b" || state.Attributes["proxy_name"] != "B" {
		t.Fatalf("second-page target was not selected: %#v", state)
	}
	if len(pageNumbers) != 2 || pageNumbers[0] != "1" || pageNumbers[1] != "2" {
		t.Fatalf("Describe PageNo sequence = %v, want [1 2]", pageNumbers)
	}

	pageNumbers = nil
	state, diags = r.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "proxy-c"}, pagedClient)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "inconclusive DescribeNatFirewallList pagination") {
		t.Fatalf("read target behind repeated pages = %v, want an explicit inconclusive pagination error", diags)
	}
	if state == nil || state.ID != "proxy-c" {
		t.Fatalf("inconclusive pagination must keep the resource ID, got %#v", state)
	}
	if len(pageNumbers) != 3 || pageNumbers[0] != "1" || pageNumbers[1] != "2" || pageNumbers[2] != "3" {
		t.Fatalf("exhausted Describe PageNo sequence = %v, want [1 2 3] ending on the repeated page", pageNumbers)
	}

	pageNumbers = nil
	repeatedClient := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		pageNumbers = append(pageNumbers, r.Form.Get("PageNo"))
		items := make([]interface{}, helper.PageSizeLarge)
		for i := range items {
			items[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-a-%d", i)}
		}
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": items})
	})
	state, diags = r.RefreshWithoutUpgrade(context.Background(), &sdktf.InstanceState{ID: "proxy-b"}, repeatedClient)
	if !diags.HasError() || !strings.Contains(fmt.Sprint(diags), "inconclusive DescribeNatFirewallList pagination") {
		t.Fatalf("repeated clamped page = %v, want an explicit inconclusive pagination error", diags)
	}
	if state == nil || state.ID != "proxy-b" {
		t.Fatalf("repeated page must keep the resource ID, got %#v", state)
	}
	if len(pageNumbers) != 2 || pageNumbers[0] != "1" || pageNumbers[1] != "2" {
		t.Fatalf("repeated Describe PageNo sequence = %v, want [1 2]", pageNumbers)
	}
}

func TestUnitCloudFirewallNatFirewallPaginationConsistency(t *testing.T) {
	otherItem := map[string]interface{}{"ProxyId": "proxy-a"}
	fullPage := make([]interface{}, helper.PageSizeLarge)
	for i := range fullPage {
		fullPage[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-a-%d", i)}
	}

	for _, tc := range []struct {
		name         string
		response     map[string]interface{}
		wantRequests int
		wantNotFound bool
	}{
		{name: "empty filtered page with unfiltered total", response: map[string]interface{}{"TotalCount": 1, "NatFirewallList": []interface{}{}}, wantRequests: 1, wantNotFound: true},
		{name: "short page before total repeats", response: map[string]interface{}{"TotalCount": 2, "NatFirewallList": []interface{}{otherItem}}, wantRequests: 2},
		{name: "scanned exceeds total repeats", response: map[string]interface{}{"TotalCount": 0, "NatFirewallList": []interface{}{otherItem}}, wantRequests: 2},
		{name: "repeated page", response: map[string]interface{}{"TotalCount": 100, "NatFirewallList": fullPage}, wantRequests: 2},
		{name: "invalid total count repeats", response: map[string]interface{}{"TotalCount": "invalid", "NatFirewallList": []interface{}{otherItem}}, wantRequests: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				writeNatFirewallUnitJSON(t, w, http.StatusOK, tc.response)
			})
			_, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewall("proxy-b")
			if tc.wantNotFound {
				if err == nil || !errs.NotFoundError(err) {
					t.Fatalf("describe error = %v, want NotFound after normal exhaustion", err)
				}
			} else if err == nil || errs.NotFoundError(err) || !strings.Contains(err.Error(), "inconclusive DescribeNatFirewallList pagination") {
				t.Fatalf("describe error = %v, want an inconclusive pagination error instead of NotFound", err)
			}
			if requests != tc.wantRequests {
				t.Fatalf("Describe calls = %d, want %d before termination", requests, tc.wantRequests)
			}
		})
	}

	t.Run("empty second page confirms absence", func(t *testing.T) {
		var pageNumbers []string
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			pageNumbers = append(pageNumbers, r.Form.Get("PageNo"))
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 2, "NatFirewallList": []interface{}{otherItem}})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 2, "NatFirewallList": []interface{}{}})
		})
		_, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewall("proxy-b")
		if err == nil || !errs.NotFoundError(err) {
			t.Fatalf("describe error = %v, want NotFound after the empty page", err)
		}
		if len(pageNumbers) != 2 || pageNumbers[0] != "1" || pageNumbers[1] != "2" {
			t.Fatalf("Describe PageNo sequence = %v, want [1 2]", pageNumbers)
		}
	})

	t.Run("short first page continues to target on later page", func(t *testing.T) {
		var pageNumbers []string
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			pageNumbers = append(pageNumbers, r.Form.Get("PageNo"))
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": []interface{}{otherItem}})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 100, "NatFirewallList": []interface{}{
				map[string]interface{}{"ProxyId": "proxy-b", "ProxyName": "B"},
			}})
		})
		object, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewall("proxy-b")
		if err != nil {
			t.Fatalf("short-page continuation failed to find target: %v", err)
		}
		if fmt.Sprint(object["ProxyId"]) != "proxy-b" {
			t.Fatalf("selected object = %#v, want proxy-b", object)
		}
		if len(pageNumbers) != 2 || pageNumbers[0] != "1" || pageNumbers[1] != "2" {
			t.Fatalf("Describe PageNo sequence = %v, want [1 2]", pageNumbers)
		}
	})

	t.Run("malformed element type remains an error", func(t *testing.T) {
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"NatFirewallList": []interface{}{"not-an-object"}})
		})
		_, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewall("proxy-b")
		if err == nil || errs.NotFoundError(err) || !strings.Contains(err.Error(), "unexpected NatFirewallList element type") {
			t.Fatalf("malformed element error = %v, want a non-NotFound response error", err)
		}
	})
}

func TestUnitCloudFirewallNatFirewallReadPaginationRetryBudget(t *testing.T) {
	firstPageItems := func() []interface{} {
		items := make([]interface{}, helper.PageSizeLarge)
		for i := range items {
			items[i] = map[string]interface{}{"ProxyId": fmt.Sprintf("proxy-a-%d", i)}
		}
		return items
	}

	t.Run("second page retry succeeds within shared budget", func(t *testing.T) {
		var pageNumbers []string
		secondPageAttempts := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			pageNumbers = append(pageNumbers, r.Form.Get("PageNo"))
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": firstPageItems()})
				return
			}
			secondPageAttempts++
			if secondPageAttempts == 1 {
				writeNatFirewallUnitJSON(t, w, http.StatusTooManyRequests, map[string]interface{}{"Code": "Throttling", "Message": "synthetic retry"})
				return
			}
			writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
				"TotalCount":      51,
				"NatFirewallList": []interface{}{map[string]interface{}{"ProxyId": "proxy-b"}},
			})
		})
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		object, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewallContext(ctx, "proxy-b", 15*time.Second)
		if err != nil {
			t.Fatalf("second-page retry failed: %v", err)
		}
		if fmt.Sprint(object["ProxyId"]) != "proxy-b" {
			t.Fatalf("second-page retry selected the wrong object: %#v", object)
		}
		if len(pageNumbers) != 3 || pageNumbers[0] != "1" || pageNumbers[1] != "2" || pageNumbers[2] != "2" {
			t.Fatalf("paged retry sequence = %v, want [1 2 2]", pageNumbers)
		}
	})

	t.Run("later page cannot reset shared budget", func(t *testing.T) {
		secondPageAttempts := 0
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Form.Get("PageNo") == "1" {
				time.Sleep(4 * time.Second)
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": firstPageItems()})
				return
			}
			secondPageAttempts++
			if secondPageAttempts > 1 {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
					"TotalCount":      51,
					"NatFirewallList": []interface{}{map[string]interface{}{"ProxyId": "proxy-b"}},
				})
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
				writeNatFirewallUnitJSON(t, w, http.StatusTooManyRequests, map[string]interface{}{"Code": "Throttling", "Message": "budget reset would allow another attempt"})
			}
		})
		_, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewallContext(context.Background(), "proxy-b", 6*time.Second)
		if err == nil || !strings.Contains(err.Error(), "deadline exceeded") {
			t.Fatalf("later-page retry error = %v, want the original shared deadline", err)
		}
		if secondPageAttempts != 1 {
			t.Fatalf("later-page attempts = %d, want the shared budget to stop another attempt", secondPageAttempts)
		}
	})

	t.Run("shared budget aborts an in-flight page request", func(t *testing.T) {
		pageRequestStarted := make(chan struct{})
		client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Form.Get("PageNo") == "1" {
				writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{"TotalCount": 51, "NatFirewallList": firstPageItems()})
				return
			}
			close(pageRequestStarted)
			<-r.Context().Done()
		})
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			<-pageRequestStarted
			cancel()
		}()
		started := time.Now()
		_, err := cloudfirewall.NewService(client).DescribeCloudFirewallNatFirewallContext(ctx, "proxy-b", time.Minute)
		if err == nil || !strings.Contains(err.Error(), "context canceled") {
			t.Fatalf("in-flight page request error = %v, want context cancellation", err)
		}
		if elapsed := time.Since(started); elapsed >= 10*time.Second {
			t.Fatalf("in-flight page request did not stop after cancellation: %s", elapsed)
		}
	})
}

func TestUnitCloudFirewallNatFirewallFwVswitchZoneIdImportDiff(t *testing.T) {
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
			"TotalCount": 1,
			"NatFirewallList": []interface{}{map[string]interface{}{
				"ProxyId": "proxy-test", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
				"VpcId": "vpc-test", "ProxyStatus": "closed", "FirewallServiceMode": "PrimaryStandby",
				"FirewallServiceZones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
				"NatRouteEntryList": []interface{}{map[string]interface{}{
					"NextHopId": "ngw-test", "DestinationCidr": "0.0.0.0/0", "NextHopType": "NatGateway", "RouteTableId": "rtb-test",
				}},
			}},
		})
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{})
	data.SetId("proxy-test")
	results, err := r.Importer.StateContext(context.Background(), data, client)
	if err != nil || len(results) != 1 {
		t.Fatalf("public importer failed: %v", err)
	}
	state, diags := r.RefreshWithoutUpgrade(context.Background(), results[0].State(), client)
	if diags.HasError() {
		t.Fatalf("import refresh failed: %v", diags)
	}
	if got := state.Attributes["fw_vswitch_zone_id"]; got != "__alicloud_imported_fw_vswitch_zone_id__" {
		t.Fatalf("import marker = %q, want the create-only import sentinel", got)
	}
	importedRaw := natFirewallUnitConfig()
	importedRaw["fw_vswitch_zone_id"] = "__alicloud_imported_fw_vswitch_zone_id__"
	state.RawState = natFirewallRawConfigValue(t, r, importedRaw)
	config := natFirewallUnitConfig()
	config["fw_vswitch_zone_id"] = "cn-hangzhou-i"
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("imported configuration must not replace, got %#v", diff)
	}
	if diff == nil || diff.Attributes["fw_vswitch_zone_id"] == nil || diff.Attributes["fw_vswitch_zone_id"].New != "cn-hangzhou-i" {
		t.Fatalf("imported configuration was not adopted: %#v", diff)
	}

	delete(config, "firewall_service_zones")
	_, resourceConfig = natFirewallUnitResourceConfig(t, r, config)
	diff, err = r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatalf("imported service-assigned zones must remain optional: %v", err)
	}
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("omitting imported service-assigned zones must not replace: %#v", diff)
	}
}

func TestUnitCloudFirewallNatFirewallMultiPrimaryImportConverges(t *testing.T) {
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	config := natFirewallUnitConfig()
	config["firewall_service_mode"] = "MultiPrimary"
	config["fw_vswitch_zone_id"] = "__alicloud_imported_fw_vswitch_zone_id__"
	state := natFirewallUnitState(t, r, config, "proxy-imported")
	state.RawState = natFirewallRawConfigValue(t, r, config)
	_, resourceConfig := natFirewallUnitResourceConfig(t, r, config)
	if diags := r.Validate(resourceConfig); diags.HasError() {
		t.Fatalf("MultiPrimary import generated config failed schema validation: %v", diags)
	}
	diff, err := r.Diff(context.Background(), natFirewallUnitPlanState(t, r, config, state), resourceConfig, nil)
	if err != nil {
		t.Fatalf("MultiPrimary import with read-back zones and import marker failed: %v", err)
	}
	if diff != nil && diff.RequiresNew() {
		t.Fatalf("MultiPrimary import must not replace: %#v", diff)
	}
}

func TestUnitCloudFirewallNatFirewallReadPreservesOmittedServiceFields(t *testing.T) {
	client := newNatFirewallUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Form.Get("Action") != "DescribeNatFirewallList" {
			t.Errorf("unexpected RPC action %s", r.Form.Get("Action"))
			writeNatFirewallUnitJSON(t, w, http.StatusBadRequest, map[string]interface{}{"Code": "UnexpectedAction"})
			return
		}
		writeNatFirewallUnitJSON(t, w, http.StatusOK, map[string]interface{}{
			"TotalCount": 1,
			"NatFirewallList": []interface{}{map[string]interface{}{
				"ProxyId": "proxy-f03", "ProxyName": "proxy-test", "NatGatewayId": "ngw-test", "RegionId": "cn-hangzhou",
				"VpcId": "vpc-test", "ProxyStatus": "normal", "StrictMode": 1,
			}},
		})
	})
	r := cloudfirewall.ResourceCloudFirewallNatFirewall()
	data := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"nat_gateway_id":         "ngw-test",
		"region_no":              "cn-hangzhou",
		"vpc_id":                 "vpc-test",
		"proxy_name":             "proxy-test",
		"strict_mode":            1,
		"firewall_service_mode":  "PrimaryStandby",
		"firewall_service_zones": []interface{}{"cn-hangzhou-j", "cn-hangzhou-k"},
		"nat_route_entry_list": []interface{}{map[string]interface{}{
			"nexthop_type": "NatGateway", "route_table_id": "rtb-test", "nexthop_id": "ngw-test", "destination_cidr": "0.0.0.0/0",
		}},
	})
	data.SetId("proxy-f03")
	state, diags := r.RefreshWithoutUpgrade(context.Background(), data.State(), client)
	if diags.HasError() {
		t.Fatalf("refresh failed: %v", diags)
	}
	if got := state.Attributes["firewall_service_mode"]; got != "PrimaryStandby" {
		t.Fatalf("firewall_service_mode = %q, want preserved PrimaryStandby", got)
	}
	if got := state.Attributes["firewall_service_zones.#"]; got != "2" {
		t.Fatalf("firewall_service_zones.# = %q, want preserved 2 zones", got)
	}
	if got := state.Attributes["nat_route_entry_list.#"]; got != "1" {
		t.Fatalf("nat_route_entry_list.# = %q, want preserved 1 route", got)
	}
}
