package cen_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAlicloudCenTransitRoutersDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id": `"${alicloud_cen_instance.default.id}"`,
			"ids":    `["${alicloud_cen_transit_router.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id": `"${alicloud_cen_instance.default.id}"`,
			"ids":    `["${alicloud_cen_transit_router.default.id}_fake"]`,
		}),
	}
	transitRouteridConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":            `"${alicloud_cen_instance.default.id}"`,
			"transit_router_id": `"${alicloud_cen_transit_router.default.transit_router_id}"`,
		}),
		FakeConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":            `"${alicloud_cen_instance.default.id}"`,
			"transit_router_id": `"${alicloud_cen_transit_router.default.transit_router_id}_fake"`,
		}),
	}
	transitRouteridsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":             `"${alicloud_cen_instance.default.id}"`,
			"transit_router_ids": `["${alicloud_cen_transit_router.default.transit_router_id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":             `"${alicloud_cen_instance.default.id}"`,
			"transit_router_ids": `["${alicloud_cen_transit_router.default.transit_router_id}_fake"]`,
		}),
	}
	nameRegexConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":     `"${alicloud_cen_instance.default.id}"`,
			"name_regex": `"${alicloud_cen_transit_router.default.transit_router_name}"`,
		}),
		FakeConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":     `"${alicloud_cen_instance.default.id}"`,
			"name_regex": `"${alicloud_cen_transit_router.default.transit_router_name}_fake"`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":            `"${alicloud_cen_instance.default.id}"`,
			"transit_router_id": `"${alicloud_cen_transit_router.default.transit_router_id}"`,
			"status":            `"Active"`,
		}),
		FakeConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":            `"${alicloud_cen_instance.default.id}"`,
			"transit_router_id": `"${alicloud_cen_transit_router.default.transit_router_id}"`,
			"status":            `"Creating"`,
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":             `"${alicloud_cen_instance.default.id}"`,
			"ids":                `["${alicloud_cen_transit_router.default.id}"]`,
			"transit_router_id":  `"${alicloud_cen_transit_router.default.transit_router_id}"`,
			"transit_router_ids": `["${alicloud_cen_transit_router.default.transit_router_id}"]`,
			"name_regex":         `"${alicloud_cen_transit_router.default.transit_router_name}"`,
			"status":             `"Active"`,
		}),
		FakeConfig: testAccCheckAlicloudCenTransitRoutersDataSourceName(rand, map[string]string{
			"cen_id":             `"${alicloud_cen_instance.default.id}"`,
			"transit_router_id":  `"${alicloud_cen_transit_router.default.transit_router_id}"`,
			"ids":                `["${alicloud_cen_transit_router.default.id}_fake"]`,
			"transit_router_ids": `["${alicloud_cen_transit_router.default.transit_router_id}_fake"]`,
			"name_regex":         `"${alicloud_cen_transit_router.default.transit_router_name}_fake"`,
			"status":             `"Creating"`,
		}),
	}
	var existAlicloudCenTransitRoutersDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                               "1",
			"names.#":                             "1",
			"transit_routers.#":                   "1",
			"transit_routers.0.cen_id":            acctest.CHECKSET,
			"transit_routers.0.id":                acctest.CHECKSET,
			"transit_routers.0.transit_router_id": acctest.CHECKSET,
			"transit_routers.0.transit_router_description": "desd",
			"transit_routers.0.ali_uid":                    acctest.CHECKSET,
			"transit_routers.0.status":                     acctest.CHECKSET,
			"transit_routers.0.region_id":                  acctest.CHECKSET,
			"transit_routers.0.type":                       acctest.CHECKSET,
			"transit_routers.0.xgw_vip":                    "",
			"transit_routers.0.transit_router_name":        acctest.CHECKSET,
		}
	}
	var fakeAlicloudCenTransitRoutersDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":   "0",
			"names.#": "0",
		}
	}
	var alicloudCenTransitRoutersCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_cen_transit_routers.default",
		ExistMapFunc: existAlicloudCenTransitRoutersDataSourceNameMapFunc,
		FakeMapFunc:  fakeAlicloudCenTransitRoutersDataSourceNameMapFunc,
	}
	preCheck := func() {
		acctest.PreCheckWithRegions(t, true, connectivity.CenTRSupportRegions)
	}
	alicloudCenTransitRoutersCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, idsConf, transitRouteridConf, transitRouteridsConf, nameRegexConf, statusConf, allConf)
}
func testAccCheckAlicloudCenTransitRoutersDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

	variable "name" {	
		default = "tf-testAccDataTransitRouter-%d"
	}

	resource "alicloud_cen_instance" "default" {
		cen_instance_name = var.name
	}

	resource "alicloud_cen_transit_router" "default" {
		cen_id = alicloud_cen_instance.default.id
		transit_router_description = "desd"
		transit_router_name = var.name
	}

	data "alicloud_cen_transit_routers" "default" {
		%s
	}
	`, rand, strings.Join(pairs, " \n "))
	return config
}
