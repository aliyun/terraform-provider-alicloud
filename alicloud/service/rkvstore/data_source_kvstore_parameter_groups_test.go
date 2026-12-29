package rkvstore_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudKvstoreParameterGroups(t *testing.T) {
	rand := tfacctest.RandIntRange(1000000, 9999999)
	resourceName := "alicloud_kvstore_parameter_group.default"
	dataSourceName := "data.alicloud_kvstore_parameter_groups.default"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckWithRegions(t, true, config.KvStoreSupportRegions)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckKvstoreParameterGroupDestroy,
		Steps: []resource.TestStep{
			{
				// A query with the created ID, a matching name regex, matching engine filters
				// and details enabled returns exactly the created group.
				Config: testAccKvstoreParameterGroupsConfig_ids(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "ids.0", resourceName, "id"),
					resource.TestCheckResourceAttr(dataSourceName, "groups.#", "1"),
					resource.TestCheckResourceAttrPair(dataSourceName, "groups.0.parameter_group_id", resourceName, "id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "groups.0.parameter_group_name", resourceName, "parameter_group_name"),
					resource.TestCheckResourceAttrPair(dataSourceName, "groups.0.engine_version", resourceName, "engine_version"),
					resource.TestCheckResourceAttr(dataSourceName, "groups.0.category", "standard"),
					resource.TestCheckResourceAttr(dataSourceName, "groups.0.param_detail.0.param_name", "hz"),
					resource.TestCheckResourceAttr(dataSourceName, "groups.0.param_detail.0.param_value", "15"),
				),
			},
			{
				// A legal but non-matching name regex returns no groups.
				Config: testAccKvstoreParameterGroupsConfig_noMatch(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "groups.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "names.#", "0"),
				),
			},
			{
				// A non-matching engine_version filters the created 5.0 group out locally.
				Config: testAccKvstoreParameterGroupsConfig_engineVersionMismatch(rand),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "groups.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "ids.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, "names.#", "0"),
				),
			},
		},
	})
}

func testAccKvstoreParameterGroupsConfig_ids(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d"
  parameters = {
    hz = "15"
  }
}

data "alicloud_kvstore_parameter_groups" "default" {
  ids            = [alicloud_kvstore_parameter_group.default.id]
  name_regex     = "^tf_testacc_pg_%[1]d$"
  db_type        = "redis"
  engine_version = "5.0"
  enable_details = true
}
`, rand)
}

func testAccKvstoreParameterGroupsConfig_noMatch(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d"
  parameters = {
    hz = "15"
  }
}

data "alicloud_kvstore_parameter_groups" "default" {
  name_regex = "^tf_testacc_never_matches_%[1]d$"
}
`, rand)
}

func testAccKvstoreParameterGroupsConfig_engineVersionMismatch(rand int) string {
	return fmt.Sprintf(`
resource "alicloud_kvstore_parameter_group" "default" {
  engine_type          = "redis"
  engine_version       = "5.0"
  category             = "standard"
  parameter_group_name = "tf_testacc_pg_%[1]d"
  parameters = {
    hz = "15"
  }
}

data "alicloud_kvstore_parameter_groups" "default" {
  name_regex     = "^tf_testacc_pg_%[1]d$"
  db_type        = "redis"
  engine_version = "6.0"
}
`, rand)
}
