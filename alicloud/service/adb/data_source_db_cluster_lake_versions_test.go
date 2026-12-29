// Package adb_test.
package adb_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestAccAliCloudAdbDbClusterLakeVersionsDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	acctest.CheckoutSupportedRegions(t, true, config.ADBDBClusterLakeVersionSupportRegions)
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_adb_db_cluster_lake_version.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_adb_db_cluster_lake_version.default.id}_fake"]`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids":    `["${alicloud_adb_db_cluster_lake_version.default.id}"]`,
			"status": `"${alicloud_adb_db_cluster_lake_version.default.status}"`,
		}),
		FakeConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids":    `["${alicloud_adb_db_cluster_lake_version.default.id}_fake"]`,
			"status": `"Deleting"`,
		}),
	}
	resourceGroupIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_adb_db_cluster_lake_version.default.id}"]`,
			"resource_group_id": `"${alicloud_adb_db_cluster_lake_version.default.resource_group_id}"`,
		}),
		FakeConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_adb_db_cluster_lake_version.default.id}_fake"]`,
			"resource_group_id": `"${alicloud_adb_db_cluster_lake_version.default.resource_group_id}_fake"`,
		}),
	}
	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_adb_db_cluster_lake_version.default.id}"]`,
			"status":            `"${alicloud_adb_db_cluster_lake_version.default.status}"`,
			"resource_group_id": `"${alicloud_adb_db_cluster_lake_version.default.resource_group_id}"`,
		}),
		FakeConfig: testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_adb_db_cluster_lake_version.default.id}_fake"]`,
			"status":            `"Deleting"`,
			"resource_group_id": `"${alicloud_adb_db_cluster_lake_version.default.resource_group_id}_fake"`,
		}),
	}
	var existAlicloudAdbDbClusterLakeVersionsDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                         "1",
			"versions.#":                    "1",
			"versions.0.id":                 acctest.CHECKSET,
			"versions.0.db_cluster_id":      acctest.CHECKSET,
			"versions.0.commodity_code":     acctest.CHECKSET,
			"versions.0.connection_string":  acctest.CHECKSET,
			"versions.0.expire_time":        "",
			"versions.0.compute_resource":   "16ACU",
			"versions.0.db_cluster_version": "5.0",
			"versions.0.payment_type":       "PayAsYouGo",
			"versions.0.storage_resource":   "0ACU",
			"versions.0.status":             acctest.CHECKSET,
			"versions.0.vswitch_id":         acctest.CHECKSET,
			"versions.0.vpc_id":             acctest.CHECKSET,
			"versions.0.zone_id":            acctest.CHECKSET,
			"versions.0.resource_group_id":  acctest.CHECKSET,
			"versions.0.engine_version":     acctest.CHECKSET,
			"versions.0.engine":             acctest.CHECKSET,
			"versions.0.create_time":        acctest.CHECKSET,
			"versions.0.expired":            "false",
			"versions.0.lock_mode":          acctest.CHECKSET,
			"versions.0.lock_reason":        "",
			"versions.0.port":               acctest.CHECKSET,
		}
	}
	var fakeAlicloudAdbDbClusterLakeVersionsDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#": "0",
		}
	}
	var alicloudAdbDbClusterLakeVersionsCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_adb_db_cluster_lake_versions.default",
		ExistMapFunc: existAlicloudAdbDbClusterLakeVersionsDataSourceNameMapFunc,
		FakeMapFunc:  fakeAlicloudAdbDbClusterLakeVersionsDataSourceNameMapFunc,
	}

	preCheck := func() {
		acctest.PreCheck(t)
	}
	alicloudAdbDbClusterLakeVersionsCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, idsConf, statusConf, resourceGroupIdConf, allConf)
}
func testAccCheckAlicloudAdbDbClusterLakeVersionsDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

variable "name" {	
	default = "tf-testAccDBClusterLakeVersion-%d"
}

data "alicloud_resource_manager_resource_groups" "default" {}

data "alicloud_adb_zones" "default" {
}

# Same rationale as AliCloudAdbDbClusterLakeVersionBasicDependence0 in
# resource_db_cluster_lake_version_test.go: the shared ACC accounts do not
# always carry the conventional "default-NODELETING" VPC (e.g. ap-southeast-1
# on the domestic slot-2 account has none), which left
# data.alicloud_vpcs.default.ids an empty list and failed the plan before any
# cloud call. Create a test-exclusive network instead.
resource "alicloud_vpc" "default" {
	vpc_name   = var.name
	cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
	vpc_id     = alicloud_vpc.default.id
	cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
	zone_id    = data.alicloud_adb_zones.default.ids.0
}

resource "alicloud_adb_db_cluster_lake_version" "default" {
	compute_resource = "16ACU"
	db_cluster_version = "5.0"
	payment_type = "PayAsYouGo"
	storage_resource = "0ACU"
	vswitch_id = alicloud_vswitch.default.id
	vpc_id = alicloud_vpc.default.id
	zone_id = data.alicloud_adb_zones.default.ids.0
	routing_controller_node_size = "4"
	routing_controller_node_count_paid = 2
}

data "alicloud_adb_db_cluster_lake_versions" "default" {
	enable_details = true
	%s
}
`, rand, strings.Join(pairs, " \n "))
	return config
}
