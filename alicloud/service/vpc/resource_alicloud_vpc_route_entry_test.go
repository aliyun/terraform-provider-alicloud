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
			testAccPreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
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

resource "alicloud_vpc" "defaultVpc" {
  vpc_name   = "TFRouteEntry1"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "defaultVswitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  zone_id      = "cn-hangzhou-i"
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
