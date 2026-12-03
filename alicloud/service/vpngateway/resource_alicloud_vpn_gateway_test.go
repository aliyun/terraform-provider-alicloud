package vpngateway_test

import (
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/vpngateway"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func init() {
	resource.AddTestSweepers("alicloud_vpn_gateway", &resource.Sweeper{
		Name: "alicloud_vpn_gateway",
		F:    testSweepVPNGateways,
		Dependencies: []string{
			"alicloud_ssl_vpn_server",
			"alicloud_ssl_vpn_client_cert",
		},
	})
}

func testSweepVPNGateways(region string) error {
	rawClient, err := vpngatewayTestClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	client := rawClient.(*connectivity.AliyunClient)

	prefixes := []string{
		"tf-testAcc",
		"tf_testAcc",
		"tf_test_",
		"tf-test-",
		"testAcc",
	}

	var gws []vpc.VpnGateway
	req := vpc.CreateDescribeVpnGatewaysRequest()
	req.RegionId = client.RegionId
	req.PageSize = requests.NewInteger(helper.PageSizeLarge)
	req.PageNumber = requests.NewInteger(1)
	for {
		raw, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DescribeVpnGateways(req)
		})
		if err != nil {
			log.Printf("[ERROR] Error retrieving VPN Gateways: %s", err)
		}
		resp, _ := raw.(*vpc.DescribeVpnGatewaysResponse)
		if resp == nil || len(resp.VpnGateways.VpnGateway) < 1 {
			break
		}
		gws = append(gws, resp.VpnGateways.VpnGateway...)

		if len(resp.VpnGateways.VpnGateway) < helper.PageSizeLarge {
			break
		}

		if page, err := helper.GetNextpageNumber(req.PageNumber); err != nil {
			return err
		} else {
			req.PageNumber = page
		}
	}

	sweeped := false
	for _, v := range gws {
		name := v.Name
		id := v.VpnGatewayId
		skip := true
		if !vpngatewaySweepAll() {
			for _, prefix := range prefixes {
				if strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix)) {
					skip = false
					break
				}
			}
			if skip {
				log.Printf("[INFO] Skipping VPN Gateway: %s (%s)", name, id)
				continue
			}
		}
		sweeped = true
		log.Printf("[INFO] Deleting VPN Gateway: %s (%s)", name, id)
		req := vpc.CreateDeleteVpnGatewayRequest()
		req.VpnGatewayId = id
		_, err := client.WithVpcClient(func(vpcClient *vpc.Client) (interface{}, error) {
			return vpcClient.DeleteVpnGateway(req)
		})
		if err != nil {
			log.Printf("[ERROR] Failed to delete VPN Gateway (%s (%s)): %s", name, id, err)
		}
	}
	if sweeped {
		time.Sleep(10 * time.Second)
	}
	return nil
}

func testAccCheckVpnGatewayDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*connectivity.AliyunClient)
	vpnGatewayService := vpngateway.NewVpnGatewayService(client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_vpn" {
			continue
		}

		instance, err := vpnGatewayService.DescribeVpnGateway(rs.Primary.ID)

		if err != nil {
			if errs.NotFoundError(err) {
				continue
			}
			return errs.WrapError(err)
		}

		if instance.VpnGatewayId != "" {
			return errs.WrapError(errs.Error("VPN %s still exist", instance.VpnGatewayId))
		}
	}

	return nil
}

// At present, some properties of this resource do not support modification, including: period, bandwidth, enable_ipsec,
// enable_ssl, ssl_connections etc.
func SkipTestAccAlicloudVPNGatewayBasic(t *testing.T) {
	var v vpc.DescribeVpnGatewayResponse

	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, testAccVpnGatewayCheckMap)
	serviceFunc := func() interface{} {
		return vpngateway.NewVpnGatewayService(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}
	rc := acctest.ResourceCheckInit(resourceId, &v, serviceFunc)
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(1000, 9999)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},

		// module name
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      testAccCheckVpnGatewayDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccVpnConfigBasic(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": fmt.Sprintf("tf-testAccVpnConfig%d", rand),
					}),
				),
			},
			{
				Config: testAccVpnConfig_name(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": fmt.Sprintf("tf-testAccVpnConfig%d_change", rand),
					}),
				),
			},
			{
				Config: testAccVpnConfig_description(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": fmt.Sprintf("tf-testAccVpnConfig%d_description", rand),
					}),
				),
			},
			{
				Config: testAccVpnConfig_all(rand),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name":        fmt.Sprintf("tf-testAccVpnConfig%d", rand),
						"description": fmt.Sprintf("tf-testAccVpnConfig%d", rand),
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_pay"},
			},
		},
	})

}

func testAccVpnConfigBasic(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default =  "tf-testAccVpnConfig%d"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
	vpc_id = data.alicloud_vpcs.default.ids.0
	zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "vswitch" {
  count             = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id            = data.alicloud_vpcs.default.ids.0
  cidr_block        = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id           = data.alicloud_zones.default.zones.0.id
  vswitch_name      = var.name
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_vpn_gateway" "default" {
	name = "${var.name}"
	vpc_id = data.alicloud_vpcs.default.ids.0
	bandwidth = "10"
	enable_ssl = true
	instance_charge_type = "PrePaid"
	vswitch_id = local.vswitch_id
}
`, rand)
}

func testAccVpnConfig_name(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default =  "tf-testAccVpnConfig%d"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
	vpc_id = data.alicloud_vpcs.default.ids.0
	zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "vswitch" {
  count             = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id            = data.alicloud_vpcs.default.ids.0
  cidr_block        = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id           = data.alicloud_zones.default.zones.0.id
  vswitch_name      = var.name
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_vpn_gateway" "default" {
	name = "${var.name}_change"
	vpc_id = data.alicloud_vpcs.default.ids.0
	bandwidth = "10"
	enable_ssl = true
	instance_charge_type = "PrePaid"
	vswitch_id = local.vswitch_id
}
`, rand)
}

func testAccVpnConfig_description(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default =  "tf-testAccVpnConfig%d"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
	vpc_id = data.alicloud_vpcs.default.ids.0
	zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "vswitch" {
  count             = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id            = data.alicloud_vpcs.default.ids.0
  cidr_block        = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id           = data.alicloud_zones.default.zones.0.id
  vswitch_name      = var.name
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_vpn_gateway" "default" {
	name = "${var.name}_change"
	vpc_id = data.alicloud_vpcs.default.ids.0
	bandwidth = "10"
	enable_ssl = true
	instance_charge_type = "PrePaid"
	description = "${var.name}_description"
	vswitch_id = local.vswitch_id
}
`, rand)
}

func testAccVpnConfig_all(rand int) string {
	return fmt.Sprintf(`
variable "name" {
	default =  "tf-testAccVpnConfig%d"
}

data "alicloud_zones" "default" {
	available_resource_creation= "VSwitch"
}

data "alicloud_vpcs" "default" {
	name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
	vpc_id = data.alicloud_vpcs.default.ids.0
	zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_vswitch" "vswitch" {
  count             = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id            = data.alicloud_vpcs.default.ids.0
  cidr_block        = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id           = data.alicloud_zones.default.zones.0.id
  vswitch_name      = var.name
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_vpn_gateway" "default" {
	name = "${var.name}"
	vpc_id = data.alicloud_vpcs.default.ids.0
	bandwidth = "10"
	enable_ssl = true
	instance_charge_type = "PrePaid"
	description = "${var.name}"
	vswitch_id = local.vswitch_id
}
`, rand)
}

var testAccVpnGatewayCheckMap = map[string]string{
	"vpc_id":       acctest.CHECKSET,
	"bandwidth":    "10",
	"enable_ssl":   "true",
	"enable_ipsec": "true",
	"description":  "",
	"vswitch_id":   acctest.CHECKSET,
}

func TestAccAliCloudVPNGateway_basic2(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpnGatewayMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpnGatewayBasicDependence2)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                       "${data.alicloud_vpcs.default.ids.0}",
					"name":                         name,
					"vswitch_id":                   "${data.alicloud_vswitches.default0.ids.0}",
					"disaster_recovery_vswitch_id": "${data.alicloud_vswitches.default1.ids.0}",
					"description":                  name,
					"bandwidth":                    "10",
					"enable_ssl":                   "true",
					"auto_propagate":               "true",
					"auto_pay":                     "true",
					"period":                       "1",
					"instance_charge_type":         "PrePaid",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"network_type": "public",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"name":                 name,
						"vswitch_id":           acctest.CHECKSET,
						"description":          name,
						"bandwidth":            "10",
						"enable_ssl":           "true",
						"auto_propagate":       "true",
						"period":               "1",
						"instance_charge_type": "PrePaid",
						"tags.%":               "2",
						"network_type":         "public",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "TestF-update",
						"From":    "update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_propagate": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_propagate": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_pay"},
			},
		},
	})
}

var AlicloudVpnGatewayMap3 = map[string]string{}

func AlicloudVpnGatewayBasicDependence2(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default0" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id           = data.alicloud_zones.default.zones.0.id
}

data "alicloud_vswitches" "default1" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id           = data.alicloud_zones.default.zones.1.id
}

`, name)
}

func TestAccAliCloudVPNGateway_basic3(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpnGatewayMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpnGatewayBasicDependence3)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                       "${alicloud_vswitch.default.vpc_id}",
					"name":                         name,
					"vswitch_id":                   "${alicloud_vswitch.default.id}",
					"disaster_recovery_vswitch_id": "${alicloud_vswitch.default1.id}",
					"description":                  name,
					"bandwidth":                    "200",
					"enable_ssl":                   "true",
					"auto_propagate":               "true",
					"instance_charge_type":         "PostPaid",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"network_type": "public",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":               acctest.CHECKSET,
						"name":                 name,
						"vswitch_id":           acctest.CHECKSET,
						"description":          name,
						"bandwidth":            "200",
						"enable_ssl":           "true",
						"auto_propagate":       "true",
						"instance_charge_type": "PostPaid",
						"tags.%":               "2",
						"network_type":         "public",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "TestF-update",
						"From":    "update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_propagate": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_propagate": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_pay"},
			},
		},
	})
}

func TestAccAliCloudVPNGateway_basic4(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVpnGatewayMap3)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sgateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVpnGatewayBasicDependence3)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},

		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                       "${alicloud_vswitch.default.vpc_id}",
					"name":                         name,
					"vswitch_id":                   "${alicloud_vswitch.default.id}",
					"disaster_recovery_vswitch_id": "${alicloud_vswitch.default1.id}",
					"description":                  name,
					"bandwidth":                    "200",
					"enable_ssl":                   "true",
					"auto_propagate":               "true",
					"payment_type":                 "PayAsYouGo",
					"tags": map[string]string{
						"Created": "TF",
						"For":     "Test",
					},
					"network_type": "public",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":         acctest.CHECKSET,
						"name":           name,
						"vswitch_id":     acctest.CHECKSET,
						"description":    name,
						"bandwidth":      "200",
						"enable_ssl":     "true",
						"auto_propagate": "true",
						"payment_type":   "PayAsYouGo",
						"tags.%":         "2",
						"network_type":   "public",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"tags": map[string]string{
						"Created": "TF",
						"For":     "TestF-update",
						"From":    "update",
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"tags.%": "3",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_propagate": "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_propagate": "false",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"period", "auto_pay"},
			},
		},
	})
}

func AlicloudVpnGatewayBasicDependence3(name string) string {
	return fmt.Sprintf(`
variable "name" {
	default = "%s"
}

resource "alicloud_vpc" "default" {
	cidr_block = "172.16.0.0/12"
	name = "${var.name}"
}

data "alicloud_vpn_gateway_zones" "default" {
	spec = "200M"
}

resource "alicloud_vswitch" "default" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.16.0.0/21"
	availability_zone = "${data.alicloud_vpn_gateway_zones.default.ids.0}"
	name = "${var.name}"
}

resource "alicloud_vswitch" "default1" {
	vpc_id = "${alicloud_vpc.default.id}"
	cidr_block = "172.17.0.0/22"
	availability_zone = "${data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]}"
	name = "${var.name}"
}
`, name)
}

// Test VPNGateway VPNGateway. >>> Resource test cases, automatically generated.
// Case 5658
// lintignore: AT001
func TestAccAliCloudVPNGatewayVPNGateway_basic5658(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVPNGatewayMap5658)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpngateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVPNGatewayBasicDependence5658)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                       "${alicloud_vpc.default.id}",
					"vswitch_id":                   "${local.primary_vswitch}",
					"disaster_recovery_vswitch_id": "${local.disaster_recovery_vswitch}",
					"bandwidth":                    "${var.spec}",
					"vpn_gateway_name":             name,
					"payment_type":                 "PayAsYouGo",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"bandwidth":        acctest.CHECKSET,
						"vpn_gateway_name": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":         "Normal",
					"vpn_gateway_name": name + "_update",
					"vswitch_id":       "${local.primary_vswitch}",
					"vpc_id":           "${alicloud_vpc.default.id}",
					"network_type":     "public",
					"payment_type":     "PayAsYouGo",
					"bandwidth":        "${var.spec}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":         "Normal",
						"vpn_gateway_name": name + "_update",
						"vswitch_id":       acctest.CHECKSET,
						"vpc_id":           acctest.CHECKSET,
						"network_type":     "public",
						"payment_type":     "PayAsYouGo",
						"bandwidth":        acctest.CHECKSET,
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
				ImportStateVerifyIgnore: []string{"auto_pay", "enable_ipsec", "enable_ssl", "period"},
			},
		},
	})
}

var AlicloudVPNGatewayVPNGatewayMap5658 = map[string]string{
	"payment_type": acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
}

func AlicloudVPNGatewayVPNGatewayBasicDependence5658(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

data "alicloud_resource_manager_resource_groups" "default" {
  name_regex = "default"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

locals {
  primary_vswitch          = alicloud_vswitch.default0.id
  disaster_recovery_vswitch = alicloud_vswitch.default1.id
}

`, name)
}

// Case 5485
// lintignore: AT001
func TestAccAliCloudVPNGatewayVPNGateway_basic5485(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVPNGatewayMap5485)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpngateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVPNGatewayBasicDependence5485)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckPrePaidResources(t)
			acctest.PreCheckWithRegions(t, true, connectivity.VPNSupportRegions)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":                     "NationalStandard",
					"disaster_recovery_vswitch_id": "${data.alicloud_vswitches.default1.ids.0}",
					"vpn_gateway_name":             name,
					"vswitch_id":                   "${data.alicloud_vswitches.default0.ids.0}",
					"vpc_id":                       "${data.alicloud_vpcs.default.ids.0}",
					"network_type":                 "public",
					"bandwidth":                    "${var.spec}",
					"payment_type":                 "Subscription",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":         "NationalStandard",
						"vpn_gateway_name": name,
						"vswitch_id":       acctest.CHECKSET,
						"vpc_id":           acctest.CHECKSET,
						"network_type":     "public",
						"bandwidth":        acctest.CHECKSET,
						"payment_type":     "Subscription",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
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
				ImportStateVerifyIgnore: []string{"auto_pay", "enable_ipsec", "enable_ssl", "period"},
			},
		},
	})
}

var AlicloudVPNGatewayVPNGatewayMap5485 = map[string]string{
	"payment_type": acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
}

func AlicloudVPNGatewayVPNGatewayBasicDependence5485(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "region_id" {
  default = "cn-huhehaote"
}

variable "az2" {
  default = "cn-huhehaote-a"
}

variable "az1" {
  default = "cn-huhehaote-b"
}

variable "spec" {
  default = "100"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_vpcs" "default" {
    name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default0" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_zones.default.zones.0.id
}

data "alicloud_vswitches" "default1" {
  vpc_id = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_zones.default.zones.1.id
}


`, name)
}

// Case 5632
// lintignore: AT001
func TestAccAliCloudVPNGatewayVPNGateway_basic5632(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVPNGatewayMap5632)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpngateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVPNGatewayBasicDependence5632)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":                     "Normal",
					"disaster_recovery_vswitch_id": "${local.primary_vswitch}",
					"vpn_gateway_name":             name,
					"vswitch_id":                   "${local.disaster_recovery_vswitch}",
					"vpc_id":                       "${alicloud_vpc.default.id}",
					"network_type":                 "public",
					"payment_type":                 "PayAsYouGo",
					"bandwidth":                    "${var.spec}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":         "Normal",
						"vpn_gateway_name": name,
						"vswitch_id":       acctest.CHECKSET,
						"vpc_id":           acctest.CHECKSET,
						"network_type":     "public",
						"payment_type":     "PayAsYouGo",
						"bandwidth":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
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
				ImportStateVerifyIgnore: []string{"auto_pay", "enable_ipsec", "enable_ssl", "period", "disaster_recovery_vswitch_id"},
			},
		},
	})
}

var AlicloudVPNGatewayVPNGatewayMap5632 = map[string]string{
	"payment_type": acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
}

func AlicloudVPNGatewayVPNGatewayBasicDependence5632(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

locals {
  primary_vswitch          = alicloud_vswitch.default0.id
  disaster_recovery_vswitch = alicloud_vswitch.default1.id
}

`, name)
}

// Case 3671
// lintignore: AT001
func TestAccAliCloudVPNGatewayVPNGateway_basic3671(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVPNGatewayMap3671)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpngateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVPNGatewayBasicDependence3671)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpc_id":                       "${alicloud_vpc.default.id}",
					"bandwidth":                    "${var.spec}",
					"vpn_gateway_name":             name,
					"payment_type":                 "PayAsYouGo",
					"disaster_recovery_vswitch_id": "${alicloud_vswitch.default0.id}",
					"vswitch_id":                   "${alicloud_vswitch.default1.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpc_id":           acctest.CHECKSET,
						"bandwidth":        acctest.CHECKSET,
						"vpn_gateway_name": name,
						"payment_type":     "PayAsYouGo",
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
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"auto_propagate": "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"auto_propagate": "true",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": "Xingque-Amp-test-before-update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "Xingque-Amp-test-before-update",
					}),
				),
			},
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
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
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
					"description": "Xingque-Amp-test-1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": "Xingque-Amp-test-1",
					}),
				),
			},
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
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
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
					"resource_group_id": "${data.alicloud_resource_manager_resource_groups.default.ids.1}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"resource_group_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":                     "Normal",
					"ssl_connections":              "0",
					"disaster_recovery_vswitch_id": "${alicloud_vswitch.default0.id}",
					"vpn_gateway_name":             name + "_update",
					"vswitch_id":                   "${alicloud_vswitch.default1.id}",
					"vpc_id":                       "${alicloud_vpc.default.id}",
					"network_type":                 "public",
					"payment_type":                 "PayAsYouGo",
					"description":                  "test",
					"bandwidth":                    "${var.spec}",
					"resource_group_id":            "${data.alicloud_resource_manager_resource_groups.default.ids.0}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":          "Normal",
						"ssl_connections":   "0",
						"vpn_gateway_name":  name + "_update",
						"vswitch_id":        acctest.CHECKSET,
						"vpc_id":            acctest.CHECKSET,
						"network_type":      "public",
						"payment_type":      "PayAsYouGo",
						"description":       "test",
						"bandwidth":         acctest.CHECKSET,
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
				ImportStateVerifyIgnore: []string{"auto_pay", "enable_ipsec", "enable_ssl", "period"},
			},
		},
	})
}

var AlicloudVPNGatewayVPNGatewayMap3671 = map[string]string{
	"payment_type": acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
}

func AlicloudVPNGatewayVPNGatewayBasicDependence3671(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}


`, name)
}

// Case 5489
// lintignore: AT001
func TestAccAliCloudVPNGatewayVPNGateway_basic5489(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVPNGatewayMap5489)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpngateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVPNGatewayBasicDependence5489)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":                     "Normal",
					"disaster_recovery_vswitch_id": "${local.disaster_recovery_vswitch}",
					"vpn_gateway_name":             name + "_update",
					"vswitch_id":                   "${local.primary_vswitch}",
					"vpc_id":                       "${alicloud_vpc.default.id}",
					"network_type":                 "public",
					"payment_type":                 "PayAsYouGo",
					"ssl_connections":              "5",
					"bandwidth":                    "${var.spec}",
					"enable_ssl":                   "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":         "Normal",
						"vpn_gateway_name": name + "_update",
						"vswitch_id":       acctest.CHECKSET,
						"vpc_id":           acctest.CHECKSET,
						"network_type":     "public",
						"payment_type":     "PayAsYouGo",
						"ssl_connections":  "5",
						"bandwidth":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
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
				ImportStateVerifyIgnore: []string{"auto_pay", "enable_ipsec", "enable_ssl", "period"},
			},
		},
	})
}

var AlicloudVPNGatewayVPNGatewayMap5489 = map[string]string{
	"payment_type": acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
}

func AlicloudVPNGatewayVPNGatewayBasicDependence5489(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

locals {
  primary_vswitch          = alicloud_vswitch.default0.id
  disaster_recovery_vswitch = alicloud_vswitch.default1.id
}

`, name)
}

// Case 5488
// lintignore: AT001
func TestAccAliCloudVPNGatewayVPNGateway_basic5488(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpn_gateway.default"
	ra := acctest.ResourceAttrInit(resourceId, AlicloudVPNGatewayVPNGatewayMap5488)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return vpngateway.NewVPNGatewayServiceV2(acctest.Provider.Meta().(*connectivity.AliyunClient))
	}, "DescribeVPNGatewayVPNGateway")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpngatewayvpngateway%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AlicloudVPNGatewayVPNGatewayBasicDependence5488)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithAccountSiteType(t, acctest.IntlSite)
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.APSouthEast1})
		},
		ProviderFactories: acctest.SDKProviderFactories,
		// CheckDestroy:  rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_type":                     "Normal",
					"disaster_recovery_vswitch_id": "${local.disaster_recovery_vswitch}",
					"vpn_gateway_name":             name,
					"vswitch_id":                   "${local.primary_vswitch}",
					"vpc_id":                       "${alicloud_vpc.default.id}",
					"network_type":                 "public",
					"payment_type":                 "PayAsYouGo",
					"ssl_connections":              "5",
					"bandwidth":                    "${var.spec}",
					"enable_ssl":                   "true",
					"enable_ipsec":                 "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_type":         "Normal",
						"vpn_gateway_name": name,
						"vswitch_id":       acctest.CHECKSET,
						"vpc_id":           acctest.CHECKSET,
						"network_type":     "public",
						"payment_type":     "PayAsYouGo",
						"ssl_connections":  "5",
						"bandwidth":        acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"vpn_gateway_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"vpn_gateway_name": name + "_update",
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
				ImportStateVerifyIgnore: []string{"auto_pay", "enable_ipsec", "enable_ssl", "period", "disaster_recovery_vswitch_id"},
			},
		},
	})
}

var AlicloudVPNGatewayVPNGatewayMap5488 = map[string]string{
	"payment_type": acctest.CHECKSET,
	"status":       acctest.CHECKSET,
	"create_time":  acctest.CHECKSET,
}

func AlicloudVPNGatewayVPNGatewayBasicDependence5488(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

variable "spec" {
  default = "200"
}

data "alicloud_vpn_gateway_zones" "default" {
  spec = "200M"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.1.0/24"
  zone_id      = data.alicloud_vpn_gateway_zones.default.ids[length(data.alicloud_vpn_gateway_zones.default.ids) > 1 ? 1 : 0]
  vswitch_name = var.name
}

locals {
  primary_vswitch          = alicloud_vswitch.default0.id
  disaster_recovery_vswitch = alicloud_vswitch.default1.id
}

`, name)
}

// Test VPNGateway VPNGateway. <<< Resource test cases, automatically generated.
