package natgateway_test

import (
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/alibabacloud-go/tea-rpc/client"
	util "github.com/alibabacloud-go/tea-utils/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	natgateway "github.com/aliyun/terraform-provider-alicloud/alicloud/service/natgateway"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
)

// Test NatGateway NatIp. >>> Resource test cases, automatically generated.
// Case 全生命周期_NatIp 9590
func TestAccAliCloudNatGatewayNatIp_basic9590(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_nat_ip.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayNatIpMap9590)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccnatgateway%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayNatIpBasicDependence9590)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_gateway_id": "${alicloud_nat_gateway.NATGateway.id}",
					"nat_ip_cidr":    "${alicloud_vswitch.VSwitch.cidr_block}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_gateway_id": acctest.CHECKSET,
						"nat_ip_cidr":    acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_ip_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_ip_description": "test",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip_description": "test",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func TestAccAliCloudNatGatewayNatIp_basic9590_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_nat_ip.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayNatIpMap9590)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfaccnatgateway%d", rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayNatIpBasicDependence9590)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"dry_run":            "false",
					"nat_ip_name":        name,
					"nat_gateway_id":     "${alicloud_nat_gateway.NATGateway.id}",
					"nat_ip_cidr":        "${alicloud_vswitch.VSwitch.cidr_block}",
					"nat_ip":             "172.16.0.66",
					"nat_ip_description": "tf",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip_name":        name,
						"nat_gateway_id":     acctest.CHECKSET,
						"nat_ip_cidr":        acctest.CHECKSET,
						"nat_ip":             "172.16.0.66",
						"nat_ip_description": "tf",
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AliCloudNatGatewayNatIpMap9590 = map[string]string{
	"status":    acctest.CHECKSET,
	"nat_ip_id": acctest.CHECKSET,
}

func AliCloudNatGatewayNatIpBasicDependence9590(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_vpc" "vpc" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = "tf-test-nat-ip"
}

resource "alicloud_vswitch" "VSwitch" {
  vpc_id       = alicloud_vpc.vpc.id
  zone_id      = "eu-central-1b"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = "tf-test-nat-ip-vsw"
}

resource "alicloud_nat_gateway" "NATGateway" {
  vpc_id           = alicloud_vpc.vpc.id
  nat_gateway_name = var.name
  nat_type         = "Enhanced"
  vswitch_id       = alicloud_vswitch.VSwitch.id
  network_type     = "intranet"
}


`, name)
}

// Test NatGateway NatIp. <<< Resource test cases, automatically generated.

func TestAccAliCloudNatGatewayNatIp_basic0(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_nat_ip.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayNatIpMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcnatip%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayNatIpBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_ip_cidr":    "${alicloud_vpc_nat_ip_cidr.default.nat_ip_cidr}",
					"nat_gateway_id": "${alicloud_nat_gateway.default.id}",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip_cidr":    acctest.CHECKSET,
						"nat_gateway_id": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_ip_description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip_description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_ip_name": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip_name": name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

func TestAccAliCloudNatGatewayNatIp_basic0_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_nat_ip.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayNatIpMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%svpcnatip%d", acctest.DefaultRegionToTest, rand)
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudNatGatewayNatIpBasicDependence0)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"nat_gateway_id":     "${alicloud_nat_gateway.default.id}",
					"nat_ip_cidr":        "${alicloud_vpc_nat_ip_cidr.default.nat_ip_cidr}",
					"nat_ip":             "192.168.0.36",
					"nat_ip_description": name,
					"nat_ip_name":        name,
					"dry_run":            "false",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_gateway_id":     acctest.CHECKSET,
						"nat_ip_cidr":        acctest.CHECKSET,
						"nat_ip":             "192.168.0.36",
						"nat_ip_description": name,
						"nat_ip_name":        name,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
		},
	})
}

var AliCloudNatGatewayNatIpMap0 = map[string]string{
	"nat_ip":    acctest.CHECKSET,
	"nat_ip_id": acctest.CHECKSET,
	"status":    acctest.CHECKSET,
}

func AliCloudNatGatewayNatIpBasicDependence0(name string) string {
	return fmt.Sprintf(` 
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/21"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_nat_gateway" "default" {
  vpc_id           = alicloud_vpc.default.id
  nat_gateway_name = var.name
  nat_type         = "Enhanced"
  vswitch_id       = alicloud_vswitch.default.id
  network_type     = "intranet"
}

resource "alicloud_vpc_nat_ip_cidr" "default" {
  nat_ip_cidr             = "192.168.0.0/16"
  nat_gateway_id          = alicloud_nat_gateway.default.id
  nat_ip_cidr_description = var.name
  nat_ip_cidr_name        = var.name
}
`, name)
}

func TestAccAliCloudNatGatewayNatIp_ipv4Prefix(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_nat_ip.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayNatIpIpv4PrefixMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccnatipipv4prefix%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.VpcVSwitchCidrReservationSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AliCloudNatGatewayNatIpIpv4PrefixConfig(name, "10.0.0.0/8", "10.0.0.0/20", "10.0.1.0/24", `ipv4_prefix = "10.0.1.0/28"`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_gateway_id": acctest.CHECKSET,
						"nat_ip_cidr":    acctest.CHECKSET,
						"ipv4_prefix":    "10.0.1.0/28",
						"nat_ip_id":      acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config:      AliCloudNatGatewayNatIpIpv4PrefixConfig(name, "10.0.0.0/8", "10.0.0.0/20", "10.0.1.0/24", `ipv4_prefix = "10.0.1.0/27"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must be a /28 network segment`),
			},
			{
				Config:   AliCloudNatGatewayNatIpIpv4PrefixConfig(name, "10.0.0.0/8", "10.0.0.0/20", "10.0.1.0/24", `ipv4_prefix = "10.0.1.0/28"`),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudNatGatewayNatIp_ipv4PrefixCount(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_vpc_nat_ip.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudNatGatewayNatIpIpv4PrefixCountMap)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccnatipipv4prefixcount%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, config.VpcVSwitchCidrReservationSupportRegions)
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AliCloudNatGatewayNatIpIpv4PrefixConfig(name, "10.16.0.0/12", "10.16.0.0/20", "10.16.10.0/24", `ipv4_prefix_count = 1`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_gateway_id":    acctest.CHECKSET,
						"nat_ip_cidr":       acctest.CHECKSET,
						"ipv4_prefix":       acctest.CHECKSET,
						"ipv4_prefix_count": "1",
						"nat_ip_id":         acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run", "ipv4_prefix_count"},
			},
			{
				Config:      AliCloudNatGatewayNatIpIpv4PrefixConfig(name, "10.16.0.0/12", "10.16.0.0/20", "10.16.10.0/24", `ipv4_prefix_count = 2`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`ipv4_prefix_count`),
			},
			{
				Config:   AliCloudNatGatewayNatIpIpv4PrefixConfig(name, "10.16.0.0/12", "10.16.0.0/20", "10.16.10.0/24", `ipv4_prefix_count = 1`),
				PlanOnly: true,
			},
		},
	})
}

func TestAccAliCloudNatGatewayNatIp_identity(t *testing.T) {
	var v map[string]interface{}
	targetId := "alicloud_vpc_nat_ip.target"
	otherId := "alicloud_vpc_nat_ip.other"
	ra := acctest.ResourceAttrInit(targetId, AliCloudNatGatewayNatIpMap0)
	rc := acctest.ResourceCheckInitWithDescribeMethod(targetId, &v, func() interface{} {
		return natgateway.NewNATGatewayServiceV2(acctest.Provider.Meta().(*tfclient.AliyunClient))
	}, "DescribeNatGatewayNatIp")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testaccnatipidentity%d", rand)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"eu-central-1"})
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		CheckDestroy:      rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: AliCloudNatGatewayNatIpIdentityConfig(name, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"nat_ip":    "192.168.0.36",
						"nat_ip_id": acctest.CHECKSET,
					}),
					resource.TestCheckResourceAttr(otherId, "nat_ip", "192.168.0.37"),
					resource.TestCheckResourceAttrSet(otherId, "nat_ip_id"),
				),
			},
			{
				ResourceName:            targetId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"dry_run"},
			},
			{
				Config: AliCloudNatGatewayNatIpIdentityConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(otherId, "nat_ip", "192.168.0.37"),
					resource.TestCheckResourceAttrSet(otherId, "nat_ip_id"),
				),
			},
		},
	})
}

func AliCloudNatGatewayNatIpIdentityConfig(name string, includeTarget bool) string {
	target := ""
	if includeTarget {
		target = `
resource "alicloud_vpc_nat_ip" "target" {
  nat_gateway_id     = alicloud_nat_gateway.default.id
  nat_ip_cidr        = alicloud_vpc_nat_ip_cidr.default.nat_ip_cidr
  nat_ip             = "192.168.0.36"
  nat_ip_description = "identity-test-target"
  nat_ip_name        = "tf-natip-target"
}
`
	}
	return AliCloudNatGatewayNatIpBasicDependence0(name) + `
resource "alicloud_vpc_nat_ip" "other" {
  nat_gateway_id     = alicloud_nat_gateway.default.id
  nat_ip_cidr        = alicloud_vpc_nat_ip_cidr.default.nat_ip_cidr
  nat_ip             = "192.168.0.37"
  nat_ip_description = "identity-test-other"
  nat_ip_name        = "tf-natip-other"
}
` + target
}

var AliCloudNatGatewayNatIpIpv4PrefixMap = map[string]string{
	"nat_ip_id": acctest.CHECKSET,
	"status":    acctest.CHECKSET,
}

var AliCloudNatGatewayNatIpIpv4PrefixCountMap = map[string]string{
	"nat_ip_id": acctest.CHECKSET,
	"status":    acctest.CHECKSET,
}

func AliCloudNatGatewayNatIpIpv4PrefixConfig(name, vpcCidr, vswitchCidr, reservationCidr, natIpAttribute string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "%s"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "%s"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_vpc_vswitch_cidr_reservation" "default" {
  ip_version                    = "IPv4"
  vswitch_id                    = alicloud_vswitch.default.id
  cidr_reservation_cidr         = "%s"
  cidr_reservation_type         = "Prefix"
  cidr_reservation_description  = var.name
  vswitch_cidr_reservation_name = var.name
}

resource "alicloud_nat_gateway" "default" {
  vpc_id           = alicloud_vpc.default.id
  nat_gateway_name = var.name
  nat_type         = "Enhanced"
  vswitch_id       = alicloud_vswitch.default.id
  network_type     = "intranet"
}

resource "alicloud_vpc_nat_ip" "default" {
  nat_gateway_id = alicloud_nat_gateway.default.id
  nat_ip_cidr    = alicloud_vswitch.default.cidr_block
  %s
  depends_on = [alicloud_vpc_vswitch_cidr_reservation.default]
}
`, name, vpcCidr, vswitchCidr, reservationCidr, natIpAttribute)
}

func TestUnitAliCloudNatGatewayNatIpMissingCreateId(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	tests := []struct {
		name              string
		response          map[string]interface{}
		ipv4Prefix        string
		recoveryResponse  map[string]interface{}
		wantListCalls     int
		wantResponseCount string
	}{
		{
			name:              "missing NatIps",
			response:          map[string]interface{}{"RequestId": "req-missing"},
			wantResponseCount: "not-returned",
		},
		{
			name:              "empty NatIps",
			response:          map[string]interface{}{"RequestId": "req-empty", "NatIps": []interface{}{}},
			wantResponseCount: "0",
		},
		{
			name: "mixed empty NatIps",
			response: map[string]interface{}{"RequestId": "req-mixed", "NatIps": []interface{}{
				nil,
				"not-an-object",
				map[string]interface{}{"NatIpId": ""},
				map[string]interface{}{"NatIpId": 123},
			}},
			wantResponseCount: "4",
		},
		{
			name:       "prefix recovery has no matching identity",
			response:   map[string]interface{}{"RequestId": "req-recovery", "NatIps": []interface{}{}},
			ipv4Prefix: "192.168.0.0/28",
			recoveryResponse: map[string]interface{}{"NatIps": []interface{}{
				map[string]interface{}{"NatGatewayId": "OtherGateway", "Ipv4Prefix": "192.168.0.0/28", "NatIpId": "WrongGateway"},
				map[string]interface{}{"NatGatewayId": "MockNatGatewayId", "Ipv4Prefix": "192.168.0.16/28", "NatIpId": "WrongPrefix"},
			}},
			wantListCalls:     1,
			wantResponseCount: "0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, nil)
			d.MarkNewResource()
			assert.Nil(t, d.Set("nat_gateway_id", "MockNatGatewayId"))
			assert.Nil(t, d.Set("nat_ip_cidr", "192.168.0.0/16"))
			assert.Nil(t, d.Set("ipv4_prefix_count", 1))
			if tc.ipv4Prefix != "" {
				assert.Nil(t, d.Set("ipv4_prefix", tc.ipv4Prefix))
			}
			rawClient := &tfclient.AliyunClient{}
			actions := make([]string, 0, 2)
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				actions = append(actions, action)
				if action == "CreateNatIp" {
					return tc.response, nil
				}
				if action != "ListNatIps" || tc.recoveryResponse == nil || len(actions) > 1+tc.wantListCalls {
					t.Fatalf("unexpected API call %s after %d calls", action, len(actions))
				}
				assert.False(t, autoRetry)
				assert.Equal(t, "MockNatGatewayId", request["NatGatewayId"])
				assert.Equal(t, tc.ipv4Prefix, request["Ipv4Prefix"])
				assert.Equal(t, "100", request["MaxResults"])
				assert.NotContains(t, request, "NatIpIds.1")
				return tc.recoveryResponse, nil
			})
			err := p["alicloud_vpc_nat_ip"].Create(d, rawClient)
			patches.Reset()
			if !assert.Error(t, err) {
				return
			}
			assert.Empty(t, d.Id())
			assert.Len(t, actions, 1+tc.wantListCalls)
			assert.NotContains(t, err.Error(), "%!")
			assert.Contains(t, err.Error(), "[Provider ERROR]")
			assert.Contains(t, err.Error(), "NatGatewayId=MockNatGatewayId")
			assert.Contains(t, err.Error(), "Ipv4PrefixCount=1")
			assert.Contains(t, err.Error(), "responseNatIpCount="+tc.wantResponseCount)
			assert.Contains(t, err.Error(), fmt.Sprintf("RequestId=%q", tc.response["RequestId"]))
			assert.Contains(t, err.Error(), "manually release untracked resources")
			if tc.ipv4Prefix != "" {
				assert.Contains(t, err.Error(), "ListNatIps returned no NAT IP ID matching")
				assert.Contains(t, err.Error(), "Ipv4Prefix="+tc.ipv4Prefix)
			}
		})
	}
}

func TestUnitAliCloudNatGatewayNatIpCreateIdentitySelection(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	tests := []struct {
		name             string
		response         map[string]interface{}
		ipv4Prefix       string
		recoveryResponse map[string]interface{}
		wantId           string
		wantListCalls    int
	}{
		{
			name: "top-level ID takes precedence",
			response: map[string]interface{}{
				"NatIpId": "TopLevelId",
				"NatIps":  []interface{}{map[string]interface{}{"NatIpId": "ArrayId"}},
			},
			wantId:        "TopLevelId",
			wantListCalls: 2,
		},
		{
			name: "first non-empty array ID",
			response: map[string]interface{}{"NatIps": []interface{}{
				map[string]interface{}{"NatIpId": ""},
				map[string]interface{}{"NatIpId": "FirstId"},
				map[string]interface{}{"NatIpId": "SecondId"},
			}},
			wantId:        "FirstId",
			wantListCalls: 2,
		},
		{
			name:       "recover by exact gateway and prefix",
			response:   map[string]interface{}{"RequestId": "req-recover"},
			ipv4Prefix: "192.168.0.0/28",
			recoveryResponse: map[string]interface{}{"NatIps": []interface{}{
				map[string]interface{}{"NatGatewayId": "OtherGateway", "Ipv4Prefix": "192.168.0.0/28", "NatIpId": "WrongGateway"},
				map[string]interface{}{"NatGatewayId": "MockNatGatewayId", "Ipv4Prefix": "192.168.0.16/28", "NatIpId": "WrongPrefix"},
				map[string]interface{}{"NatGatewayId": "MockNatGatewayId", "Ipv4Prefix": "192.168.0.0/28", "NatIpId": "RecoveredId", "NatIpStatus": "Available"},
			}},
			wantId:        "RecoveredId",
			wantListCalls: 3,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, nil)
			d.MarkNewResource()
			assert.Nil(t, d.Set("nat_gateway_id", "MockNatGatewayId"))
			assert.Nil(t, d.Set("nat_ip_cidr", "192.168.0.0/16"))
			if tc.ipv4Prefix != "" {
				assert.Nil(t, d.Set("ipv4_prefix", tc.ipv4Prefix))
			}
			readObject := func(id string) map[string]interface{} {
				return map[string]interface{}{
					"NatGatewayId": "MockNatGatewayId",
					"NatIpId":      id,
					"NatIpCidr":    "192.168.0.0/16",
					"NatIpStatus":  "Available",
					"Ipv4Prefix":   tc.ipv4Prefix,
				}
			}
			rawClient := &tfclient.AliyunClient{}
			listCalls := 0
			patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, action string, _ map[string]interface{}, request map[string]interface{}, autoRetry bool) (map[string]interface{}, error) {
				if action == "CreateNatIp" {
					return tc.response, nil
				}
				if action != "ListNatIps" {
					t.Fatalf("unexpected API action %s", action)
				}
				listCalls++
				if id, ok := request["NatIpIds.1"].(string); ok {
					assert.Equal(t, tc.wantId, id)
					return map[string]interface{}{"NatIps": []interface{}{readObject(id)}}, nil
				}
				assert.False(t, autoRetry)
				assert.Equal(t, "MockNatGatewayId", request["NatGatewayId"])
				assert.Equal(t, tc.ipv4Prefix, request["Ipv4Prefix"])
				assert.Equal(t, "100", request["MaxResults"])
				if tc.recoveryResponse == nil {
					t.Fatal("unexpected prefix recovery query")
				}
				return tc.recoveryResponse, nil
			})
			err := p["alicloud_vpc_nat_ip"].Create(d, rawClient)
			patches.Reset()
			assert.NoError(t, err)
			assert.Equal(t, "MockNatGatewayId:"+tc.wantId, d.Id())
			assert.Equal(t, tc.wantId, d.Get("nat_ip_id"))
			assert.Equal(t, tc.wantListCalls, listCalls)
		})
	}
}

func TestUnitAliCloudNatGatewayNatIp(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, nil)
	dCreate, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, nil)
	dCreate.MarkNewResource()
	for key, value := range map[string]interface{}{
		"nat_ip":             "nat_ip",
		"nat_ip_cidr":        "nat_ip_cidr",
		"nat_gateway_id":     "MockNatGatewayId",
		"nat_ip_description": "nat_ip_description",
		"nat_ip_name":        "nat_ip_name",
		"dry_run":            false,
	} {
		err := dCreate.Set(key, value)
		assert.Nil(t, err)
		err = d.Set(key, value)
		assert.Nil(t, err)
	}
	region := os.Getenv("ALICLOUD_REGION")
	rawClient, err := sweep.SharedClientForRegion(region)
	if err != nil {
		t.Skipf("Skipping the test case with err: %s", err)
		t.Skipped()
	}
	rawClient = rawClient.(*tfclient.AliyunClient)
	ReadMockResponse := map[string]interface{}{
		"NatIps": []interface{}{
			map[string]interface{}{
				"NatGatewayId":     "MockNatGatewayId",
				"NatIp":            "nat_ip",
				"NatIpId":          "MockNatIpId",
				"NatIpCidr":        "nat_ip_cidr",
				"NatIpDescription": "nat_ip_description",
				"NatIpStatus":      "Available",
				"NatIpName":        "nat_ip_name",
			},
		},
	}

	responseMock := map[string]func(errorCode string) (map[string]interface{}, error){
		"RetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"NotFoundError": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"NoRetryError": func(errorCode string) (map[string]interface{}, error) {
			return nil, &tea.SDKError{
				Code:       tea.String(errorCode),
				Data:       tea.String(errorCode),
				Message:    tea.String(errorCode),
				StatusCode: tea.Int(400),
			}
		},
		"CreateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			result["NatIpId"] = "MockNatIpId"
			return result, nil
		},
		"UpdateNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"DeleteNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadNormal": func(errorCode string) (map[string]interface{}, error) {
			result := ReadMockResponse
			return result, nil
		},
		"ReadListNatIpsNotFound": func(errorCode string) (map[string]interface{}, error) {
			result := map[string]interface{}{
				"NatIps": []interface{}{},
			}
			return result, nil
		},
	}
	// Create
	t.Run("CreateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := p["alicloud_vpc_nat_ip"].Create(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["Normal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Create(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("CreateNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Create(dCreate, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	t.Run("CreateNonRetryableError", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["CreateNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Create(dCreate, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})

	// Set ID for Update and Delete Method
	d.SetId(fmt.Sprint(d.Get("nat_gateway_id"), ":", "MockNatIpId"))
	// Update
	t.Run("UpdateClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})

		err := p["alicloud_vpc_nat_ip"].Update(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateVpcNatIpAbnormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"nat_ip_description", "nat_ip_name", "dry_run"} {
			switch p["alicloud_vpc_nat_ip"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Update(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("UpdateVpcNatIpNormal", func(t *testing.T) {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"nat_ip_description", "nat_ip_name", "dry_run"} {
			switch p["alicloud_vpc_nat_ip"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			case schema.TypeMap:
				diff.Attributes["tags.%"] = &terraform.ResourceAttrDiff{Old: "0", New: "2"}
				diff.Attributes["tags.For"] = &terraform.ResourceAttrDiff{Old: "", New: "Test"}
				diff.Attributes["tags.Created"] = &terraform.ResourceAttrDiff{Old: "", New: "TF"}
			}
		}
		resourceData1, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, diff)
		resourceData1.SetId(d.Id())
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["UpdateNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Update(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
	})

	// Delete
	t.Run("DeleteClientAbnormal", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewVpcClient", func(_ *tfclient.AliyunClient) (*client.Client, error) {
			return nil, &tea.SDKError{
				Code:       tea.String("loadEndpoint error"),
				Data:       tea.String("loadEndpoint error"),
				Message:    tea.String("loadEndpoint error"),
				StatusCode: tea.Int(400),
			}
		})
		err := p["alicloud_vpc_nat_ip"].Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockAbnormal", func(t *testing.T) {
		retryFlag := true
		noRetryFlag := true
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Delete(d, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
	})
	t.Run("DeleteMockNormal", func(t *testing.T) {
		retryFlag := false
		noRetryFlag := false
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			if retryFlag {
				retryFlag = false
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				noRetryFlag = false
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["DeleteNormal"]("")
		})
		patcheDescribeVpcNatIp := gomonkey.ApplyMethod(reflect.TypeOf(&natgateway.NATGatewayServiceV2{}), "DescribeNatGatewayNatIp", func(*natgateway.NATGatewayServiceV2, string) (map[string]interface{}, error) {
			return responseMock["NoRetryError"]("NoRetryError")
		})
		err := p["alicloud_vpc_nat_ip"].Delete(d, rawClient)
		patches.Reset()
		patcheDescribeVpcNatIp.Reset()
		assert.NotNil(t, err)
	})

	//Read
	t.Run("ReadListNatIpsNotFound", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			NotFoundFlag := true
			noRetryFlag := false
			if NotFoundFlag {
				return responseMock["ReadListNatIpsNotFound"]("")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NoRetryError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Read(d, rawClient)
		patcheDorequest.Reset()
		assert.Nil(t, err)
	})

	t.Run("ReadDescribeDescribeVpcNatIpAbnormal", func(t *testing.T) {
		patcheDorequest := gomonkey.ApplyMethod(reflect.TypeOf(&client.Client{}), "DoRequest", func(_ *client.Client, _ *string, _ *string, _ *string, _ *string, _ *string, _ map[string]interface{}, _ map[string]interface{}, _ *util.RuntimeOptions) (map[string]interface{}, error) {
			retryFlag := false
			noRetryFlag := true
			if retryFlag {
				return responseMock["RetryError"]("Throttling")
			} else if noRetryFlag {
				return responseMock["NoRetryError"]("NonRetryableError")
			}
			return responseMock["ReadNormal"]("")
		})
		err := p["alicloud_vpc_nat_ip"].Read(d, rawClient)
		patcheDorequest.Reset()
		assert.NotNil(t, err)
	})
}

// TestUnitAliCloudNatGatewayNatIpUpdateRetryPolicy covers the Update retry policy
// regressions hermetically: Update (ModifyNatIpAttribute) must retry the same
// transient NAT concurrency errors as Create/Delete (OperationConflict,
// IncorrectStatus.NatGateway) within the update timeout, and keep failing fast
// on terminal errors. Unlike TestUnitAliCloudNatGatewayNatIp, whose
// sweep.SharedClientForRegion guard skips the whole function without
// ALICLOUD_ACCESS_KEY, this test builds a region-only AliyunClient and serves
// every RPC from a gomonkey patch, so the assertions always run in CI.
func TestUnitAliCloudNatGatewayNatIpUpdateRetryPolicy(t *testing.T) {
	p := acctest.Provider.ResourcesMap
	d, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, nil)
	assert.Nil(t, d.Set("nat_ip", "nat_ip"))
	assert.Nil(t, d.Set("nat_ip_cidr", "nat_ip_cidr"))
	assert.Nil(t, d.Set("nat_gateway_id", "MockNatGatewayId"))
	assert.Nil(t, d.Set("nat_ip_description", "nat_ip_description"))
	assert.Nil(t, d.Set("nat_ip_name", "nat_ip_name"))
	assert.Nil(t, d.Set("dry_run", false))
	d.SetId(fmt.Sprint(d.Get("nat_gateway_id"), ":", "MockNatIpId"))
	rawClient := &tfclient.AliyunClient{RegionId: "cn-beijing"}

	updateDiff := func() *terraform.InstanceDiff {
		diff := terraform.NewInstanceDiff()
		for _, key := range []string{"nat_ip_description", "nat_ip_name", "dry_run"} {
			switch p["alicloud_vpc_nat_ip"].Schema[key].Type {
			case schema.TypeString:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: d.Get(key).(string), New: d.Get(key).(string) + "_update"}
			case schema.TypeBool:
				diff.Attributes[key] = &terraform.ResourceAttrDiff{Old: strconv.FormatBool(d.Get(key).(bool)), New: strconv.FormatBool(true)}
			}
		}
		return diff
	}
	listNatIpsResponse := map[string]interface{}{
		"NatIps": []interface{}{
			map[string]interface{}{
				"NatGatewayId":     "MockNatGatewayId",
				"NatIp":            "nat_ip",
				"NatIpId":          "MockNatIpId",
				"NatIpCidr":        "nat_ip_cidr",
				"NatIpDescription": "nat_ip_description",
				"NatIpStatus":      "Available",
				"NatIpName":        "nat_ip_name",
			},
		},
	}
	failedResponse := func(errorCode string) (map[string]interface{}, error) {
		return nil, &tea.SDKError{
			Code:       tea.String(errorCode),
			Data:       tea.String(errorCode),
			Message:    tea.String(errorCode),
			StatusCode: tea.Int(400),
		}
	}
	modifyNormalResponse := map[string]interface{}{}

	t.Run("TransientErrorRetry", func(t *testing.T) {
		resourceData1, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, updateDiff())
		resourceData1.SetId(d.Id())
		modifyCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "ModifyNatIpAttribute":
				modifyCalls++
				if modifyCalls == 1 {
					return failedResponse("OperationConflict")
				}
				if modifyCalls == 2 {
					return failedResponse("IncorrectStatus.NatGateway")
				}
				return modifyNormalResponse, nil
			case "ListNatIps":
				return listNatIpsResponse, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		err := p["alicloud_vpc_nat_ip"].Update(resourceData1, rawClient)
		patches.Reset()
		assert.Nil(t, err)
		assert.Equal(t, 3, modifyCalls)
	})

	t.Run("TerminalErrorFailFast", func(t *testing.T) {
		resourceData1, _ := schema.InternalMap(p["alicloud_vpc_nat_ip"].Schema).Data(nil, updateDiff())
		resourceData1.SetId(d.Id())
		modifyCalls := 0
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "RpcPost", func(_ *tfclient.AliyunClient, _ string, _ string, apiName string, _ map[string]interface{}, _ map[string]interface{}, _ bool) (map[string]interface{}, error) {
			switch apiName {
			case "ModifyNatIpAttribute":
				modifyCalls++
				return failedResponse("ResourceNotFound.NatIp")
			case "ListNatIps":
				return listNatIpsResponse, nil
			default:
				return nil, fmt.Errorf("unexpected api %s", apiName)
			}
		})
		err := p["alicloud_vpc_nat_ip"].Update(resourceData1, rawClient)
		patches.Reset()
		assert.NotNil(t, err)
		assert.Equal(t, 1, modifyCalls)
	})
}
