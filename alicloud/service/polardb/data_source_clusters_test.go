package polardb_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	polarDBClustersDataSourceId = "data.alicloud_polardb_clusters.default"
	polarDBClusterFixtureId     = "alicloud_polardb_cluster.default"
)

func TestAccAlicloudPolarDBClustersDataSource(t *testing.T) {
	rand := tfacctest.RandInt()

	steps := []resource.TestStep{
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
			}),
			Check: polarDBClustersExistChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"^test1234"`,
			}),
			Check: polarDBClustersEmptyChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"status":            `"Running"`,
			}),
			Check: polarDBClustersExistChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"status":            `"Creating"`,
			}),
			Check: polarDBClustersEmptyChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"db_type":           `"${alicloud_polardb_cluster.default.db_type}"`,
			}),
			Check: polarDBClustersExistChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"db_type":           `"Oracle"`,
			}),
			Check: polarDBClustersEmptyChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"tags": `{
						"key1" = "value1"
						"key2" = "value2"
					}`,
			}),
			Check: polarDBClustersExistChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"tags": `{
						"key1" = "value1_fake"
						"key2" = "value2_fake"
					}`,
			}),
			Check: polarDBClustersEmptyChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"status":            `"Running"`,
				"db_type":           `"${alicloud_polardb_cluster.default.db_type}"`,
				"tags": `{
						"key1" = "value1"
						"key2" = "value2"
					}`,
			}),
			Check: polarDBClustersExistChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"description_regex": `"${alicloud_polardb_cluster.default.description}"`,
				"status":            `"Creating"`,
				"db_type":           `"Oracle"`,
				"tags": `{
						"key1" = "value1_fake"
						"key2" = "value2_fake"
					}`,
			}),
			Check: polarDBClustersEmptyChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"ids": `["${alicloud_polardb_cluster.default.id}"]`,
			}),
			Check: polarDBClustersExistChecks(),
		},
		{
			Config: testAccCheckAlicloudPolarClusterDataSourceConfig(rand, map[string]string{
				"ids": `["pc-data-source-unit-test-missing"]`,
			}),
			Check: polarDBClustersEmptyChecks(),
		},
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProviderFactories: acctest.SDKProviderFactories,
		Steps:             steps,
	})
}

// polarDBClustersExistChecks asserts the filtered query returns exactly the
// fixture cluster and proves that identity by comparing against the managed
// cluster instead of a presence-only marker.
func polarDBClustersExistChecks() resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.#", "1"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "ids.#", "1"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "descriptions.#", "1"),
		resource.TestCheckResourceAttrPair(polarDBClustersDataSourceId, "clusters.0.id", polarDBClusterFixtureId, "id"),
		resource.TestCheckResourceAttrPair(polarDBClustersDataSourceId, "ids.0", polarDBClusterFixtureId, "id"),
		resource.TestCheckResourceAttrPair(polarDBClustersDataSourceId, "clusters.0.description", polarDBClusterFixtureId, "description"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.charge_type", "PostPaid"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.network_type", "VPC"),
		resource.TestCheckResourceAttrSet(polarDBClustersDataSourceId, "clusters.0.region_id"),
		resource.TestCheckResourceAttrSet(polarDBClustersDataSourceId, "clusters.0.zone_id"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.expired", "false"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.status", "Running"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.engine", "POLARDB"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.db_type", "MySQL"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.db_version", "8.0"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.lock_mode", "Unlock"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.delete_lock", "0"),
		resource.TestCheckResourceAttrSet(polarDBClustersDataSourceId, "clusters.0.create_time"),
		resource.TestCheckResourceAttrSet(polarDBClustersDataSourceId, "clusters.0.vpc_id"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.db_node_number", "2"),
		resource.TestCheckResourceAttrPair(polarDBClustersDataSourceId, "clusters.0.db_node_class", polarDBClusterFixtureId, "db_node_class"),
		resource.TestCheckResourceAttrSet(polarDBClustersDataSourceId, "clusters.0.storage_used"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.db_nodes.#", "2"),
		resource.TestCheckResourceAttrSet(polarDBClustersDataSourceId, "clusters.0.connection_string"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.0.port", "3306"),
	)
}

// polarDBClustersEmptyChecks asserts the collection is really empty. The
// explicit "0" counts fail when a filter is ignored, which a CHECKSET marker
// cannot detect because the count string "0" is still a set value.
func polarDBClustersEmptyChecks() resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "clusters.#", "0"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "ids.#", "0"),
		resource.TestCheckResourceAttr(polarDBClustersDataSourceId, "descriptions.#", "0"),
		resource.TestCheckNoResourceAttr(polarDBClustersDataSourceId, "clusters.0.id"),
	)
}

func testAccCheckAlicloudPolarClusterDataSourceConfig(rand int, attrMap map[string]string) string {
	var pairs []string
	for k, v := range attrMap {
		pairs = append(pairs, k+" = "+v)
	}
	config := fmt.Sprintf(`
	%s
	variable "name" {
		default = "tf-testAccPolarDBConfig_%d"
	}

	data "alicloud_polardb_node_classes" "this" {
		db_type    = "MySQL"
		db_version = "8.0"
		pay_type   = "PostPaid"
		zone_id    = local.zone_id
		category   = "Normal"
	}

	locals {
		node_classes = data.alicloud_polardb_node_classes.this.classes.0.supported_engines.0.available_resources
		# Prefer the general-purpose x4 family so the fixture does not depend on a
		# particular node class being orderable in the selected zone.
		x4_node_classes = [
			for item in local.node_classes : item.db_node_class
			if can(regex("^polar\\.mysql\\.x4\\.", item.db_node_class))
		]
	}

	resource "alicloud_polardb_cluster" "default" {
		db_type = "MySQL"
		db_version = "8.0"
		pay_type = "PostPaid"
		db_node_class = try(local.x4_node_classes[0], local.node_classes[0].db_node_class)
		vswitch_id = local.vswitch_id
		description = "${var.name}"
		tags = {
			"key1" = "value1"
			"key2" = "value2"
		}
		security_ips = ["127.0.0.1", "10.168.1.12", "100.69.7.112"]
	}
	data "alicloud_polardb_clusters" "default" {
	  %s
	}
`, PolarDBCommonTestCase, rand, strings.Join(pairs, "\n  "))
	return config
}
