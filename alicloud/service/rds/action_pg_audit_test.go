package rds_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccAliCloudRdsPgAuditAction_basic(t *testing.T) {
	name := "tf-testacc-pgaudit-" + sdkacctest.RandString(8)
	password := "Tf0!" + sdkacctest.RandString(16)
	var originalLog string
	steps := make([]resource.TestStep, 0, 5)
	for i, enabled := range []bool{true, true, false, false, true} {
		steps = append(steps, resource.TestStep{
			Config: testAccRdsPgAuditActionConfig(name, password, i, enabled, true),
			Check:  testAccCheckRdsPgAuditAction(enabled, &originalLog),
		})
	}
	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.PreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps:                    steps,
	})
}

func TestAccAliCloudRdsPgAuditAction_missingPreload(t *testing.T) {
	name := "tf-testacc-pgaudit-" + sdkacctest.RandString(8)
	password := "Tf0!" + sdkacctest.RandString(16)
	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.PreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{{
			Config:      testAccRdsPgAuditActionConfig(name, password, 0, true, false),
			ExpectError: regexp.MustCompile(`(?s)pgAudit\s+prerequisite\s+not\s+satisfied:.*shared_preload_libraries.*pgaudit`),
		}},
	})
}

func testAccRdsPgAuditActionConfig(name, password string, step int, enabled, preloaded bool) string {
	account := "null"
	if enabled {
		account = "alicloud_rds_account.audit.account_name"
	}
	preloadConfig := ""
	otherActionConfig := ""
	auditDependency := "  depends_on = [alicloud_db_database.app]"
	if preloaded {
		preloadConfig = `
  parameters {
    name  = "shared_preload_libraries"
    value = "'pg_stat_statements,auth_delay,auto_explain,pgaudit'"
  }
  force_restart = true`
		otherActionConfig = `
action "alicloud_rds_pg_audit" "other" {
  config {
    db_instance_id = alicloud_db_instance.audit.id
    db_name        = alicloud_db_database.other.data_base_name
    enabled        = true
    account_name   = alicloud_rds_account.audit.account_name
  }
}

resource "terraform_data" "other" {
  depends_on = [alicloud_db_database.app, alicloud_db_database.other]
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_rds_pg_audit.other]
    }
  }
}
`
		auditDependency = "  depends_on = [terraform_data.other]"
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
%[6]s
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

resource "alicloud_db_database" "other" {
  instance_id       = alicloud_db_instance.audit.id
  data_base_name    = "otherdb"
  character_set     = "UTF8"
  account_name      = alicloud_rds_account.audit.account_name
  account_privilege = "DBOwner"
}

%[7]s
action "alicloud_rds_pg_audit" "audit" {
  config {
    db_instance_id = alicloud_db_instance.audit.id
    db_name        = alicloud_db_database.app.data_base_name
    enabled        = %[4]t
    account_name   = %[5]s

    timeouts {
      invoke = "30m"
    }
  }
}

resource "terraform_data" "audit" {
  triggers_replace = %[3]d
%[8]s
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_rds_pg_audit.audit]
    }
  }
}
`, name, password, step, enabled, account, preloadConfig, otherActionConfig, auditDependency)
}

func testAccCheckRdsPgAuditAction(enabled bool, originalLog *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		instance, ok := state.RootModule().Resources["alicloud_db_instance.audit"]
		if !ok {
			return fmt.Errorf("instance is missing from state")
		}
		client := acctest.Provider.Meta().(*connectivity.AliyunClient)
		for _, database := range []string{"appdb", "otherdb"} {
			response, err := client.RpcPost("rds", "2014-08-15", "DescribePostgresExtensions", map[string]interface{}{}, map[string]interface{}{
				"DBInstanceId": instance.Primary.ID,
				"DBName":       database,
			}, true)
			if err != nil {
				return err
			}
			extensions, ok := response["InstalledExtensions"].([]interface{})
			if !ok {
				return fmt.Errorf("missing InstalledExtensions: %v", response)
			}
			installed := false
			for _, item := range extensions {
				extension, ok := item.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid extension entry: %v", item)
				}
				if extension["Name"] == "pgaudit" {
					installed = true
				}
			}
			want := enabled || database == "otherdb"
			if installed != want {
				return fmt.Errorf("database %s: installed=%t, expected %t", database, installed, want)
			}
		}
		response, err := client.RpcPost("rds", "2014-08-15", "DescribeDBInstanceAttribute", map[string]interface{}{}, map[string]interface{}{"DBInstanceId": instance.Primary.ID}, true)
		if err != nil {
			return err
		}
		items, ok := response["Items"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing instance Items")
		}
		instances, ok := items["DBInstanceAttribute"].([]interface{})
		if !ok || len(instances) != 1 {
			return fmt.Errorf("missing DBInstanceAttribute")
		}
		attributes, ok := instances[0].(map[string]interface{})
		if !ok || attributes["DBInstanceStatus"] != "Running" {
			return fmt.Errorf("instance is not Running after action completion: %v", instances[0])
		}
		response, err = client.RpcPost("rds", "2014-08-15", "DescribeParameters", map[string]interface{}{}, map[string]interface{}{"DBInstanceId": instance.Primary.ID}, true)
		if err != nil {
			return err
		}
		running, ok := response["RunningParameters"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing RunningParameters")
		}
		parameters, ok := running["DBInstanceParameter"].([]interface{})
		if !ok {
			return fmt.Errorf("missing DBInstanceParameter")
		}
		logFound := false
		preloadFound := false
		for _, raw := range parameters {
			parameter, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid instance parameter entry: %v", raw)
			}
			name := parameter["ParameterName"]
			if name != "pgaudit.log" && name != "shared_preload_libraries" {
				continue
			}
			value, ok := parameter["ParameterValue"].(string)
			if !ok {
				return fmt.Errorf("invalid value for instance parameter %v", name)
			}
			switch name {
			case "pgaudit.log":
				logFound = true
				if *originalLog == "" {
					if value != "none" {
						return fmt.Errorf("action must not enable audit classes: pgaudit.log=%q", value)
					}
					*originalLog = value
				} else if value != *originalLog {
					return fmt.Errorf("action must not modify pgaudit.log: %q -> %q", *originalLog, value)
				}
			case "shared_preload_libraries":
				preloadFound = true
				loaded := false
				for _, library := range strings.Split(strings.Trim(value, "'\""), ",") {
					if strings.TrimSpace(library) == "pgaudit" {
						loaded = true
					}
				}
				if !loaded {
					return fmt.Errorf("pgaudit is missing from shared_preload_libraries: %q", value)
				}
			}
		}
		if !logFound {
			return fmt.Errorf("running parameter pgaudit.log not found")
		}
		if !preloadFound {
			return fmt.Errorf("running parameter shared_preload_libraries not found")
		}
		return nil
	}
}
