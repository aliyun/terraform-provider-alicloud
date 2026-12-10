package rds_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudRdsPostgresExtensionsDataSource_basic(t *testing.T) {
	name := "tf-testacc-pgext-data-" + sdkacctest.RandString(8)
	password := "Tf0!" + sdkacctest.RandString(16)
	dataSourceId := "data.alicloud_rds_postgres_extensions.all"
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.Hangzhou})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: testAccRdsPostgresExtensionsConfig(name, password, false, testAccRdsPostgresExtensionsDataSourceOnly),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet(dataSourceId, "id"),
				resource.TestCheckResourceAttr(dataSourceId, "db_name", "appdb"),
				testAccCheckRdsPostgresExtensionsDataSource(dataSourceId, "plpgsql"),
			),
		}},
	})
}

const testAccRdsPostgresExtensionsDataSourceOnly = `
data "alicloud_rds_postgres_extensions" "all" {
  db_instance_id = alicloud_db_instance.audit.id
  db_name        = alicloud_db_database.app.data_base_name
}
`

func testAccCheckRdsPostgresExtensionsDataSource(resourceName string, extensionNames ...string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("%s is missing from state", resourceName)
		}
		count, err := strconv.Atoi(rs.Primary.Attributes["installed_extensions.#"])
		if err != nil {
			return fmt.Errorf("%s has no valid installed_extensions list: %w", resourceName, err)
		}
		for _, extensionName := range extensionNames {
			found := false
			for i := range count {
				prefix := fmt.Sprintf("installed_extensions.%d.", i)
				if rs.Primary.Attributes[prefix+"name"] != extensionName {
					continue
				}
				found = true
				if rs.Primary.Attributes[prefix+"installed_version"] == "" || rs.Primary.Attributes[prefix+"owner"] == "" {
					return fmt.Errorf("%s is missing installed extension details: %v", extensionName, rs.Primary.Attributes)
				}
				break
			}
			if !found {
				return fmt.Errorf("installed extension %s is missing from %s", extensionName, resourceName)
			}
		}
		return nil
	}
}
