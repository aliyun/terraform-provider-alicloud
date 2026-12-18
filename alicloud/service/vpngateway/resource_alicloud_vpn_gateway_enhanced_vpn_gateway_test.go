// Package alicloud. This file is generated automatically. Please do not modify it manually, thank you!
package vpngateway_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpngateway"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Test VpnGateway EnhancedVpnGateway. >>> Resource test cases, automatically generated.
// Case EnhancedVpnGateway_副本1776853707919 12764
func TestAccAliCloudVpnGatewayEnhancedVpnGateway_basic12764(t *testing.T) {
	var v map[string]interface{}
	var originId, originCreateTime string
	resourceId := "alicloud_vpn_gateway_enhanced_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpnGatewayEnhancedVpnGatewayMap12764)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeVpnGatewayEnhancedVpnGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccvpngateway%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpnGatewayEnhancedVpnGatewayBasicDependence12764)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"ap-southeast-3"})
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":                     "Normal",
					"description":                  "default",
					"disaster_recovery_vswitch_id": "${alicloud_vswitch.default23kGFr.id}",
					"vpc_id":                       "${alicloud_vpc.defaulttYTx5F.id}",
					"vpn_gateway_name":             "default",
					"network_type":                 "public",
					"vswitch_id":                   "${alicloud_vswitch.defaultTRk7k3.id}",
					"gateway_type":                 "Enhanced.SiteToSite",
					"auto_propagate":               "false",
					"resource_group_id":            "${alicloud_resource_manager_resource_group.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":                     "Normal",
						"description":                  "default",
						"disaster_recovery_vswitch_id": acctest.CHECKSET,
						"vpc_id":                       acctest.CHECKSET,
						"vpn_gateway_name":             "default",
						"network_type":                 "public",
						"vswitch_id":                   acctest.CHECKSET,
						"gateway_type":                 "Enhanced.SiteToSite",
						"auto_propagate":               "false",
					}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.default", "id"),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[resourceId]
						originId = rs.Primary.ID
						originCreateTime = rs.Primary.Attributes["create_time"]
						return nil
					},
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description":      "new",
					"vpn_gateway_name": "new",
					"auto_propagate":   "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description":      "new",
						"vpn_gateway_name": "new",
						"auto_propagate":   "true",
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
				Config: testAccConfig(map[string]interface{}{
					"resource_group_id": "${alicloud_resource_manager_resource_group.defaultMoveTarget.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
					resource.TestCheckResourceAttrPair(resourceId, "resource_group_id", "alicloud_resource_manager_resource_group.defaultMoveTarget", "id"),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources[resourceId]
						if rs.Primary.ID != originId {
							return fmt.Errorf("instance ID changed on resource group move: %s -> %s", originId, rs.Primary.ID)
						}
						if got := rs.Primary.Attributes["create_time"]; got != originCreateTime {
							return fmt.Errorf("create_time changed on resource group move: %s -> %s", originCreateTime, got)
						}
						return nil
					},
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

var AlicloudVpnGatewayEnhancedVpnGatewayMap12764 = map[string]string{
	"status":      acctest.CHECKSET,
	"create_time": acctest.CHECKSET,
}

func AlicloudVpnGatewayEnhancedVpnGatewayBasicDependence12764(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "region" {
  default = "ap-southeast-3"
}

variable "zone2" {
  default = "ap-southeast-3a"
}

variable "zone1" {
  default = "ap-southeast-3b"
}

resource "alicloud_resource_manager_resource_group" "default" {
  resource_group_name = var.name
  display_name        = var.name
}

resource "alicloud_resource_manager_resource_group" "defaultMoveTarget" {
  resource_group_name = "${var.name}-move"
  display_name        = "${var.name}-move"
}

resource "alicloud_vpc" "defaulttYTx5F" {
  cidr_block = "192.168.0.0/16"
  is_default = false
}

resource "alicloud_vswitch" "defaultTRk7k3" {
  vpc_id     = alicloud_vpc.defaulttYTx5F.id
  zone_id    = var.zone1
  cidr_block = "192.168.10.0/24"
}

resource "alicloud_vswitch" "default23kGFr" {
  vpc_id     = alicloud_vpc.defaulttYTx5F.id
  zone_id    = var.zone2
  cidr_block = "192.168.20.0/24"
}


`, name)
}

// Test VpnGateway EnhancedVpnGateway. <<< Resource test cases, automatically generated.
