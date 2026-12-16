package gpdb_test

import (
	"fmt"
	"strings"
	"testing"

	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
)

func TestAccAlicloudGpdbInstancesDataSource(t *testing.T) {
	rand := tfacctest.RandInt()
	idsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_gpdb_instance.default.id}"]`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_gpdb_instance.default.id}_fake"]`,
		}),
	}
	dBInstanceCategoriesConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":                    `["${alicloud_gpdb_instance.default.id}"]`,
			"db_instance_categories": `"highavailability"`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":                    `["${alicloud_gpdb_instance.default.id}"]`,
			"db_instance_categories": `"highavailability_fake"`,
		}),
	}
	dBInstanceModesConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_gpdb_instance.default.id}"]`,
			"db_instance_modes": `"storageelastic"`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_gpdb_instance.default.id}"]`,
			"db_instance_modes": `"storageelastic_fake"`,
		}),
	}
	statusConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":    `["${alicloud_gpdb_instance.default.id}"]`,
			"status": `"Running"`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":    `["${alicloud_gpdb_instance.default.id}"]`,
			"status": `"DBInstanceClassChanging"`,
		}),
	}
	descriptionConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":         `["${alicloud_gpdb_instance.default.id}"]`,
			"description": `"${alicloud_gpdb_instance.default.description}"`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":         `["${alicloud_gpdb_instance.default.id}"]`,
			"description": `"${alicloud_gpdb_instance.default.description}_fake"`,
		}),
	}
	instanceNetworkTypeConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":                   `["${alicloud_gpdb_instance.default.id}"]`,
			"instance_network_type": `"${alicloud_gpdb_instance.default.instance_network_type}"`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":                   `["${alicloud_gpdb_instance.default.id}"]`,
			"instance_network_type": `"${alicloud_gpdb_instance.default.instance_network_type}_fake"`,
		}),
	}
	resourceGroupIdConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_gpdb_instance.default.id}"]`,
			"resource_group_id": `"${data.alicloud_resource_manager_resource_groups.default.ids.0}"`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids":               `["${alicloud_gpdb_instance.default.id}"]`,
			"resource_group_id": `"${data.alicloud_resource_manager_resource_groups.default.ids.0}_fake"`,
		}),
	}

	tagsConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_gpdb_instance.default.id}"]`,
			"tags": `{
				"Created" = "TF"
				"For" = "acceptance test"
		}`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"ids": `["${alicloud_gpdb_instance.default.id}"]`,
			"tags": `{
				"Created" = "TF-fake"
				"For" = "acceptance test fake"
			}`,
		}),
	}

	allConf := acctest.DataSourceTestAccConfig{
		ExistConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"db_instance_categories": `"highavailability"`,
			"db_instance_modes":      `"storageelastic"`,
			"description":            `"${alicloud_gpdb_instance.default.description}"`,
			"ids":                    `["${alicloud_gpdb_instance.default.id}"]`,
			"instance_network_type":  `"${alicloud_gpdb_instance.default.instance_network_type}"`,
			"resource_group_id":      `"${data.alicloud_resource_manager_resource_groups.default.ids.0}"`,
			"status":                 `"Running"`,
			"tags": `{
				"Created" = "TF"
				"For" = "acceptance test"
		}`,
		}),
		FakeConfig: testAccCheckAlicloudGpdbInstancesDataSourceName(rand, map[string]string{
			"db_instance_categories": `"highavailability_fake"`,
			"db_instance_modes":      `"storageelastic_fake"`,
			"description":            `"${alicloud_gpdb_instance.default.description}_fake"`,
			"ids":                    `["${alicloud_gpdb_instance.default.id}_fake"]`,
			"instance_network_type":  `"${alicloud_gpdb_instance.default.instance_network_type}_fake"`,
			"resource_group_id":      `"${data.alicloud_resource_manager_resource_groups.default.ids.0}_fake"`,
			"status":                 `"DBInstanceClassChanging"`,
			"tags": `{
				"Created" = "TF-fake"
				"For" = "acceptance test fake"
			}`,
		}),
	}
	var existAlicloudGpdbInstancesDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":                             "1",
			"instances.#":                       "1",
			"instances.0.status":                "Running",
			"instances.0.connection_string":     acctest.CHECKSET,
			"instances.0.cpu_cores":             acctest.CHECKSET,
			"instances.0.create_time":           acctest.CHECKSET,
			"instances.0.db_instance_category":  "HighAvailability",
			"instances.0.id":                    acctest.CHECKSET,
			"instances.0.db_instance_id":        acctest.CHECKSET,
			"instances.0.db_instance_mode":      "StorageElastic",
			"instances.0.description":           acctest.CHECKSET,
			"instances.0.engine":                "gpdb",
			"instances.0.engine_version":        "6.0",
			"instances.0.ip_whitelist.#":        "1",
			"instances.0.instance_network_type": "VPC",
			"instances.0.db_instance_net_type":  "2",
			"instances.0.instance_deploy_type":  "cluster",
			"instances.0.lock_mode":             "Unlock",
			// An unlocked instance reports LockReason "0"; the PayAsYouGo
			// fixture never expires, so ExpireTime carries the 2999 sentinel.
			"instances.0.lock_reason":         "0",
			"instances.0.expire_time":         "2999-09-08T16:00:00Z",
			"instances.0.maintain_end_time":   acctest.CHECKSET,
			"instances.0.maintain_start_time": acctest.CHECKSET,
			"instances.0.master_node_num":     "1",
			"instances.0.memory_size":         acctest.CHECKSET,
			"instances.0.payment_type":        "PayAsYouGo",
			"instances.0.seg_node_num":        acctest.CHECKSET,
			"instances.0.storage_size":        "50",
			"instances.0.storage_type":        "cloud_essd",
			"instances.0.vswitch_id":          acctest.CHECKSET,
			"instances.0.vpc_id":              acctest.CHECKSET,
			"instances.0.zone_id":             acctest.CHECKSET,
			"instances.0.region_id":           acctest.CHECKSET,
			"instances.0.availability_zone":   acctest.CHECKSET,
			"instances.0.creation_time":       acctest.CHECKSET,
			"instances.0.charge_type":         acctest.CHECKSET,
		}
	}
	var fakeAlicloudGpdbInstancesDataSourceNameMapFunc = func(rand int) map[string]string {
		return map[string]string{
			"ids.#":       "0",
			"instances.#": "0",
		}
	}
	var alicloudGpdbInstancesCheckInfo = acctest.DataSourceAttr{
		ResourceId:   "data.alicloud_gpdb_instances.default",
		ExistMapFunc: existAlicloudGpdbInstancesDataSourceNameMapFunc,
		FakeMapFunc:  fakeAlicloudGpdbInstancesDataSourceNameMapFunc,
	}

	preCheck := func() {
		acctest.PreCheck(t)
	}
	alicloudGpdbInstancesCheckInfo.DataSourceTestCheckWithPreCheck(t, rand, preCheck, idsConf, dBInstanceCategoriesConf, dBInstanceModesConf, statusConf, descriptionConf, instanceNetworkTypeConf, resourceGroupIdConf, tagsConf, allConf)
}
func testAccCheckAlicloudGpdbInstancesDataSourceName(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}

	config := fmt.Sprintf(`

variable "name" {	
	default = "tf-testAccDBInstance-%d"
}

data "alicloud_resource_manager_resource_groups" "default" {}
data "alicloud_gpdb_zones" "default" {}
data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_gpdb_zones.default.ids.0
}
resource "alicloud_vswitch" "vswitch" {
  count        = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id       = data.alicloud_vpcs.default.ids.0
  cidr_block   = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id      = data.alicloud_gpdb_zones.default.ids.0
  vswitch_name = var.name
}
locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}
resource "alicloud_gpdb_instance" "default" {
  db_instance_category  = "HighAvailability"
  db_instance_class     = "gpdb.group.segsdx1"
  db_instance_mode      = "StorageElastic"
  description           = var.name
  engine                = "gpdb"
  engine_version        = "6.0"
  zone_id               = data.alicloud_gpdb_zones.default.ids.0
  instance_network_type = "VPC"
  instance_spec         = "2C16G"
  master_node_num       = 1
  payment_type          = "PayAsYouGo"
  private_ip_address    = "1.1.1.1"
  seg_storage_type      = "cloud_essd"
  seg_node_num          = 4
  storage_size          = 50
  vpc_id                = data.alicloud_vpcs.default.ids.0
  vswitch_id            = local.vswitch_id
  ip_whitelist {
    security_ip_list = "127.0.0.1"
  }
  tags = {
    Created = "TF"
    For =     "acceptance test"
  }
}
data "alicloud_gpdb_instances" "default" {	
	enable_details = true
	%s	
}
`, rand, strings.Join(pairs, " \n "))
	return config
}
