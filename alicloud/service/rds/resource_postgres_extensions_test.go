package rds_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccAliCloudRdsPostgresExtensions_basic(t *testing.T) {
	name := "tf-testacc-pgext-" + sdkacctest.RandString(8)
	password := "Tf0!" + sdkacctest.RandString(16)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.Hangzhou})
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_12_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccRdsPostgresExtensionsResourceConfig(name, password, `["pgaudit"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_rds_postgres_extensions.main", "extensions.#", "1"),
					resource.TestCheckTypeSetElemAttr("alicloud_rds_postgres_extensions.main", "extensions.*", "pgaudit"),
				),
			},
			{
				ResourceName:                         "alicloud_rds_postgres_extensions.main",
				ImportState:                          true,
				ImportStateIdFunc:                    testAccRdsPostgresExtensionsImportID("alicloud_rds_postgres_extensions.main"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "db_name",
				ImportStateVerifyIgnore:              []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudRdsPostgresExtensions_update(t *testing.T) {
	name := "tf-testacc-pgext-update-" + sdkacctest.RandString(8)
	password := "Tf0!" + sdkacctest.RandString(16)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []connectivity.Region{connectivity.Hangzhou})
			acctest.PreCheck(t)
		},
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_12_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccRdsPostgresExtensionsResourceConfig(name, password, `["pgaudit"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_rds_postgres_extensions.main", "extensions.#", "1"),
					resource.TestCheckTypeSetElemAttr("alicloud_rds_postgres_extensions.main", "extensions.*", "pgaudit"),
				),
			},
			{
				Config: testAccRdsPostgresExtensionsResourceConfig(name, password, `["pgaudit", "pg_trgm"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("alicloud_rds_postgres_extensions.main", "extensions.#", "2"),
					resource.TestCheckTypeSetElemAttr("alicloud_rds_postgres_extensions.main", "extensions.*", "pgaudit"),
					resource.TestCheckTypeSetElemAttr("alicloud_rds_postgres_extensions.main", "extensions.*", "pg_trgm"),
				),
			},
		},
	})
}

func testAccRdsPostgresExtensionsConfig(name, password string, preloaded bool, extensionConfig string) string {
	preloadConfig := ""
	if preloaded {
		preloadConfig = `
  parameters {
    name  = "shared_preload_libraries"
    value = "'pg_stat_statements,auth_delay,auto_explain,pgaudit'"
  }
  force_restart = true`
	}
	return fmt.Sprintf(`
data "alicloud_db_zones" "audit" {
  engine                   = "PostgreSQL"
  engine_version           = "18.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

data "alicloud_db_instance_classes" "audit" {
  zone_id                  = data.alicloud_db_zones.audit.zones[0].id
  engine                   = "PostgreSQL"
  engine_version           = "18.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

resource "alicloud_vpc" "audit" {
  vpc_name   = %[1]q
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "audit" {
  vswitch_name = %[1]q
  vpc_id       = alicloud_vpc.audit.id
  cidr_block   = "192.168.1.0/24"
  zone_id      = data.alicloud_db_zones.audit.zones[0].id
}

// RDS PostgreSQL on ECS requires this service-linked role before CreateDBInstance.
resource "alicloud_rds_service_linked_role" "audit" {
  service_name = "AliyunServiceRoleForRdsPgsqlOnEcs"
}

resource "alicloud_db_instance" "audit" {
  engine                   = "PostgreSQL"
  engine_version           = "18.0"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "Postpaid"
  instance_type            = data.alicloud_db_instance_classes.audit.instance_classes[0].instance_class
  instance_storage         = data.alicloud_db_instance_classes.audit.instance_classes[0].storage_range[0].min
  vswitch_id               = alicloud_vswitch.audit.id
  instance_name            = %[1]q
  depends_on               = [alicloud_rds_service_linked_role.audit]
%[3]s
}

resource "alicloud_rds_account" "audit" {
  db_instance_id   = alicloud_db_instance.audit.id
  account_name     = "auditadmin"
  account_type     = "Super"
  account_password = %[2]q
}

resource "alicloud_db_database" "app" {
  instance_id       = alicloud_db_instance.audit.id
  data_base_name    = "appdb"
  character_set     = "UTF8"
  account_name      = alicloud_rds_account.audit.account_name
  account_privilege = "DBOwner"
}

%[4]s
`, name, password, preloadConfig, extensionConfig)
}

func testAccRdsPostgresExtensionsResourceConfig(name, password, extensions string) string {
	return testAccRdsPostgresExtensionsConfig(name, password, true, fmt.Sprintf(`
resource "alicloud_rds_postgres_extensions" "main" {
  db_instance_id = alicloud_db_instance.audit.id
  db_name        = alicloud_db_database.app.data_base_name
  extensions     = %s
  account_name   = alicloud_rds_account.audit.account_name

  timeouts {
    create = "30m"
    read   = "5m"
    update = "30m"
    delete = "10m"
  }
}
`, extensions))
}

func testAccRdsPostgresExtensionsImportID(resourceName string) resource.ImportStateIdFunc {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("%s is missing from state", resourceName)
		}
		instanceID := rs.Primary.Attributes["db_instance_id"]
		database := rs.Primary.Attributes["db_name"]
		if instanceID == "" || database == "" {
			return "", fmt.Errorf("%s has incomplete import identity", resourceName)
		}
		return fmt.Sprintf("%s:%s:pgaudit", instanceID, database), nil
	}
}
