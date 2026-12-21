package threatdetection_test

import (
	"fmt"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAliCloudThreatDetectionDetectionRulesDataSource(t *testing.T) {
	t.Setenv("DEBUG", "terraform")
	rand := tfacctest.RandIntRange(1, 9999)
	name := fmt.Sprintf("tfacc%d", rand)
	resourceId := "data.alicloud_threat_detection_detection_rules.by_name"
	idsResourceId := "data.alicloud_threat_detection_detection_rules.by_ids"
	statusResourceId := "data.alicloud_threat_detection_detection_rules.by_status"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
		},
		CheckDestroy:             testAccCheckDetectionRuleDestroy,
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccDetectionRulesDataSource(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(resourceId, "rules.0.id", "alicloud_threat_detection_detection_rule.default", "id"),
					resource.TestCheckResourceAttr(resourceId, "rules.0.detection_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "rules.0.detection_rule_template_id", "apt_shell_execution"),
					resource.TestCheckResourceAttr(idsResourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(idsResourceId, "ids.#", "1"),
					resource.TestCheckResourceAttrPair(idsResourceId, "rules.0.id", "alicloud_threat_detection_detection_rule.default", "id"),
					resource.TestCheckResourceAttr(statusResourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(statusResourceId, "ids.#", "1"),
				),
			},
			{
				Config: testAccDetectionRulesDataSourceNoMatch(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceId, "rules.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "ids.#", "0"),
					resource.TestCheckResourceAttr(idsResourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(idsResourceId, "ids.#", "1"),
				),
			},
			{
				Config: testAccDetectionRulesDataSourceFilters(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_alert_type", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_alert_level", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_not_level", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_expression", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_not_expression", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_type", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_not_type", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_status", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_not_status", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_tactic", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_attck", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_incident", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_log_category", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_log_schema", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_ids_multi", "rules.#", "2"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_detection_rules.by_ids_multi", "ids.#", "2"),
				),
			},
		},
	})
}

func testAccDetectionRulesDataSource(name string) string {
	return testAccDetectionRuleBasic(name) + fmt.Sprintf(`
data "alicloud_threat_detection_detection_rules" "by_name" {
  detection_rule_name = %q
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_ids" {
  ids        = [alicloud_threat_detection_detection_rule.default.id]
  depends_on = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_status" {
  detection_rule_name   = %q
  detection_rule_status = "disabled"
  depends_on            = [alicloud_threat_detection_detection_rule.default]
}
`, name, name)
}

func testAccDetectionRulesDataSourceNoMatch(name string) string {
	return testAccDetectionRuleBasic(name) + fmt.Sprintf(`
data "alicloud_threat_detection_detection_rules" "by_name" {
  detection_rule_name = "%s-no-match"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_ids" {
  ids        = [alicloud_threat_detection_detection_rule.default.id]
  depends_on = [alicloud_threat_detection_detection_rule.default]
}
`, name)
}

// testAccDetectionRulesDataSourceFilters exercises every filter
// the data source forwards to ListDetectionRules. Each query is bounded by the
// unique rule name so concurrent rules in the shared test account cannot change
// the expected counts; the multi-ID query uses two rules created in this step.
func testAccDetectionRulesDataSourceFilters(name string) string {
	secondName := name + "-second"
	return testAccDetectionRuleBasic(name) + fmt.Sprintf(`
resource "alicloud_threat_detection_detection_rule" "second" {
  detection_rule_name             = %q
  detection_rule_template_id      = "apt_shell_execution"
  detection_rule_template_version = "v1.0.0"
  detection_rule_status           = "disabled"
  alert_type                      = "WebShell"
  alert_level                     = "4"
  alert_threshold_period          = "5m"
  alert_threshold_count           = 10
  alert_threshold_group           = "[\"alert_type\",\"ip\"]"
}

data "alicloud_threat_detection_detection_rules" "by_alert_type" {
  detection_rule_name = %q
  alert_type          = "WebShell"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_alert_level" {
  detection_rule_name = %q
  alert_level         = "4"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_not_level" {
  detection_rule_name = %q
  alert_level         = "5"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_expression" {
  detection_rule_name       = %q
  detection_expression_type = "sql"
  depends_on                = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_not_expression" {
  detection_rule_name       = %q
  detection_expression_type = "playbook"
  depends_on                = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_type" {
  detection_rule_name = %q
  detection_rule_type = "custom"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_not_type" {
  detection_rule_name = %q
  detection_rule_type = "preset"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_status" {
  detection_rule_name   = %q
  detection_rule_status = "disabled"
  depends_on            = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_not_status" {
  detection_rule_name   = %q
  detection_rule_status = "enabled"
  depends_on            = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_tactic" {
  detection_rule_name = %q
  alert_tactic_id     = "TA0000"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_attck" {
  detection_rule_name = %q
  alert_att_ck        = "NoSuchAttCk"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_incident" {
  detection_rule_name         = %q
  incident_aggregation_type   = "none"
  depends_on                  = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_log_category" {
  detection_rule_name = %q
  log_category_id     = "NoSuchLogCategory"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_log_schema" {
  detection_rule_name = %q
  log_schema_id       = "NoSuchLogSchema"
  depends_on          = [alicloud_threat_detection_detection_rule.default]
}

data "alicloud_threat_detection_detection_rules" "by_ids_multi" {
  ids = [
    alicloud_threat_detection_detection_rule.default.id,
    alicloud_threat_detection_detection_rule.second.id,
  ]
  depends_on = [
    alicloud_threat_detection_detection_rule.default,
    alicloud_threat_detection_detection_rule.second,
  ]
}
`, secondName, name, name, name, name, name, name, name, name, name, name, name, name, name, name)
}
