package threatdetection_test

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccAliCloudThreatDetectionResponseRules_datasource(t *testing.T) {
	dataSourceId := "data.alicloud_threat_detection_response_rules.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionresponserules%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionResponseRuleDestroy,
		Steps: []resource.TestStep{
			{
				// A matching query by id and name regex returns only the requested
				// rule; a query whose provider-side regex rejects the id-filtered rule
				// returns no match.
				Config: testAccAliCloudThreatDetectionResponseRulesDataSourceConfig(name, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.#", "1"),
					resource.TestCheckResourceAttr(dataSourceId, "names.0", name+"-a"),
					resource.TestCheckResourceAttrPair(dataSourceId, "rules.0.response_rule_id", "alicloud_threat_detection_response_rule.a", "id"),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.response_rule_type", "custom"),
					resource.TestCheckResourceAttr(dataSourceId, "rules.0.response_rule_name", name+"-a"),
				),
			},
			{
				Config: testAccAliCloudThreatDetectionResponseRulesDataSourceConfig(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceId, "rules.#", "0"),
					resource.TestCheckResourceAttr(dataSourceId, "ids.#", "0"),
				),
			},
			{
				// Three candidate rules with different types, statuses, action types
				// and trigger types are queried with one server-side filter each so a
				// single filter cannot be satisfied by the other rules' attributes.
				Config: testAccAliCloudThreatDetectionResponseRulesDataSourceFilterConfig(name),
				Check: resource.ComposeTestCheckFunc(
					// Type filter: custom returns the three rules; preset excludes them.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_type_custom", "rules.#", "3"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_type_custom", "ids.#", "3"),
					threatDetectionResponseRulesNamesEqual("data.alicloud_threat_detection_response_rules.by_type_custom", name+"-a", name+"-b", name+"-c"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_type_preset", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_type_preset", "ids.#", "0"),

					// Status filter: 100 selects A and C, 0 selects B.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_status_enabled", "rules.#", "2"),
					threatDetectionResponseRulesNamesEqual("data.alicloud_threat_detection_response_rules.by_status_enabled", name+"-a", name+"-c"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_status_enabled", "rules.0.response_rule_status", "100"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_status_disabled", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_status_disabled", "names.0", name+"-b"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_status_disabled", "rules.0.response_rule_status", "0"),

					// Action type filter: each candidate has a different action type.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_playbook", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_playbook", "names.0", name+"-a"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_playbook", "rules.0.response_action_type", "doPlaybook"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_whitelist", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_whitelist", "names.0", name+"-b"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_whitelist", "rules.0.response_action_type", "alertWhitelist"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_status", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_status", "names.0", name+"-c"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_action_status", "rules.0.response_action_type", "changeEventStatus"),

					// Name filter and total_count: the exact unique name returns only
					// rule A (total_count is the API row count before provider-side
					// filters), and the same name with a mismatching status matches none.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name", "names.0", name+"-a"),
					resource.TestCheckResourceAttrPair("data.alicloud_threat_detection_response_rules.by_name", "ids.0", "alicloud_threat_detection_response_rule.a", "id"),
					resource.TestCheckResourceAttrPair("data.alicloud_threat_detection_response_rules.by_name", "rules.0.response_rule_id", "alicloud_threat_detection_response_rule.a", "id"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name", "total_count", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name_mismatch", "rules.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name_mismatch", "ids.#", "0"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_name_mismatch", "total_count", "0"),

					// Trigger type filter: each candidate has a different trigger type.
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_event", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_event", "names.0", name+"-a"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_event", "rules.0.response_trigger_type", "event"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_event_update", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_event_update", "names.0", name+"-c"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_event_update", "rules.0.response_trigger_type", "event_update"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_alert", "rules.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_alert", "names.0", name+"-b"),
					resource.TestCheckResourceAttr("data.alicloud_threat_detection_response_rules.by_trigger_alert", "rules.0.response_trigger_type", "alert"),
				),
			},
		},
	})
}

func testAccAliCloudThreatDetectionResponseRulesDataSourceConfig(name string, match bool) string {
	nameRegex := "a-name-that-never-matches-this-rule"
	if match {
		nameRegex = name + "-a"
	}
	return testAccAliCloudThreatDetectionResponseRules(name, dataSourceConfigText) + fmt.Sprintf(`
data "alicloud_threat_detection_response_rules" "default" {
  ids        = [alicloud_threat_detection_response_rule.a.id]
  name_regex = "%s"
}
`, nameRegex)
}

func testAccAliCloudThreatDetectionResponseRulesDataSourceFilterConfig(name string) string {
	return testAccAliCloudThreatDetectionResponseRules(name, filterConfigText)
}

const dataSourceConfigText = `
resource "alicloud_threat_detection_response_rule" "a" {
  response_rule_name     = "${var.name}-a"
  response_rule_priority = 1
  response_trigger_type  = "event"
  response_action_type   = "doPlaybook"
  response_rule_status   = 100

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "suspicious"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "block waf IP"
    playbook_uuid = "system_aliyun_waf_whole_process_book"
    dispose_param {
      period = "7d"
    }
  }
}

resource "alicloud_threat_detection_response_rule" "b" {
  response_rule_name     = "${var.name}-b"
  response_rule_priority = 1
  response_trigger_type  = "alert"
  response_action_type   = "alertWhitelist"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "alert_level"
        operator    = "inSet"
        right_value = "4,5"
      }
    }
  }

  response_action_config {
    action_type = "alertWhitelist"
  }
}

resource "alicloud_threat_detection_response_rule" "c" {
  response_rule_name     = "${var.name}-c"
  response_rule_priority = 1
  response_trigger_type  = "event_update"
  response_action_type   = "changeEventStatus"
  response_rule_status   = 100

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "product_code"
        operator    = "equals"
        right_value = "alibaba_cloud_sas"
      }
    }
  }

  response_action_config {
    action_type  = "changeEventStatus"
    event_status = 10
  }
}
`

const filterConfigText = dataSourceConfigText + `
data "alicloud_threat_detection_response_rules" "by_type_custom" {
  response_rule_type = "custom"
  name_regex         = "^${var.name}-"
  depends_on         = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_type_preset" {
  response_rule_type = "preset"
  name_regex         = "^${var.name}-"
  depends_on         = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_status_enabled" {
  response_rule_status = 100
  name_regex           = "^${var.name}-"
  depends_on           = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_status_disabled" {
  response_rule_status = 0
  name_regex           = "^${var.name}-"
  depends_on           = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_action_playbook" {
  response_action_type = "doPlaybook"
  name_regex           = "^${var.name}-"
  depends_on           = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_action_whitelist" {
  response_action_type = "alertWhitelist"
  name_regex           = "^${var.name}-"
  depends_on           = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_action_status" {
  response_action_type = "changeEventStatus"
  name_regex           = "^${var.name}-"
  depends_on           = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_name" {
  response_rule_name = "${var.name}-a"
  depends_on         = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_name_mismatch" {
  response_rule_name   = "${var.name}-a"
  response_rule_status = 0
  depends_on           = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_trigger_event" {
  response_trigger_type = "event"
  name_regex            = "^${var.name}-"
  depends_on            = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_trigger_event_update" {
  response_trigger_type = "event_update"
  name_regex            = "^${var.name}-"
  depends_on            = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}

data "alicloud_threat_detection_response_rules" "by_trigger_alert" {
  response_trigger_type = "alert"
  name_regex            = "^${var.name}-"
  depends_on            = [alicloud_threat_detection_response_rule.a, alicloud_threat_detection_response_rule.b, alicloud_threat_detection_response_rule.c]
}
`

func testAccAliCloudThreatDetectionResponseRules(name, body string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}
`, name) + body
}

func threatDetectionResponseRulesNamesEqual(dataSourceId string, want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[dataSourceId]
		if !ok {
			return fmt.Errorf("not found: %s", dataSourceId)
		}
		got := make([]string, 0)
		for key, value := range rs.Primary.Attributes {
			if strings.HasPrefix(key, "names.") && key != "names.#" {
				got = append(got, value)
			}
		}
		sort.Strings(got)
		expected := append([]string(nil), want...)
		sort.Strings(expected)
		if !reflect.DeepEqual(got, expected) {
			return fmt.Errorf("%s names = %v, want %v", dataSourceId, got, expected)
		}
		return nil
	}
}
