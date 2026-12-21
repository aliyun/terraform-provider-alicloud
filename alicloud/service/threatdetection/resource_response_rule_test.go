package threatdetection_test

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	tFacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type threatDetectionResponseRulePlanLogger struct {
	t       *testing.T
	address string
}

func (l threatDetectionResponseRulePlanLogger) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, change := range req.Plan.ResourceChanges {
		if change.Address != l.address {
			continue
		}
		raw, err := json.Marshal(change)
		if err != nil {
			resp.Error = fmt.Errorf("encoding the recreation plan for %s: %w", l.address, err)
			return
		}
		l.t.Logf("external deletion recreation plan resource_change: %s", raw)
		return
	}
	resp.Error = fmt.Errorf("recreation plan does not contain %s", l.address)
}

func TestAccAliCloudThreatDetectionResponseRule_basic0(t *testing.T) {
	resourceId := "alicloud_threat_detection_response_rule.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionresponserule%d", acctest.DefaultRegionToTest, rand)
	// The rule created by the first step, then removed outside Terraform so the
	// next plan must observe the absence and recreate it.
	var deletedRuleID string
	var recreatedRuleID string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionResponseRuleDestroy,
		Steps: []resource.TestStep{
			{
				// Minimal legal configuration: only the required arguments.
				Config: testAccAliCloudThreatDetectionResponseRuleBasic(name, "event", 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_name", name),
					resource.TestCheckResourceAttr(resourceId, "response_rule_priority", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_trigger_type", "event"),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "doPlaybook"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.left_value", "threat_level"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.operator", "equals"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.right_value", "suspicious"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "doPlaybook"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.playbook_uuid", "system_aliyun_waf_whole_process_book"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.dispose_param.0.period", "7d"),
					resource.TestCheckResourceAttrSet(resourceId, "response_rule_type"),
					func(s *terraform.State) error {
						deletedRuleID = s.RootModule().Resources[resourceId].Primary.ID
						return nil
					},
				),
			},
			{
				// Keep the same configuration, delete the rule outside Terraform and
				// verify the refreshed plan reports that the rule must be created
				// again instead of staying empty.
				PreConfig: func() {
					if deletedRuleID == "" {
						t.Fatal("the first step did not record a rule ID to delete externally")
					}
					if err := threatDetectionResponseRuleDeleteExternally(deletedRuleID); err != nil {
						t.Fatalf("deleting the rule outside Terraform: %v", err)
					}
				},
				Config:             testAccAliCloudThreatDetectionResponseRuleBasic(name, "event", 1),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						threatDetectionResponseRulePlanLogger{t: t, address: resourceId},
						plancheck.ExpectResourceAction(resourceId, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				// Applying the retained configuration recreates the externally deleted
				// rule under a new id.
				Config: testAccAliCloudThreatDetectionResponseRuleBasic(name, "event", 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_name", name),
					func(s *terraform.State) error {
						recreatedRuleID = s.RootModule().Resources[resourceId].Primary.ID
						if recreatedRuleID == "" {
							return fmt.Errorf("the recreated rule has no id")
						}
						if recreatedRuleID == deletedRuleID {
							return fmt.Errorf("the recreated rule kept the externally deleted id %s", deletedRuleID)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The service accepts changeThreatLevel for alert triggers.
				Config: testAccAliCloudThreatDetectionResponseRuleAlertThreatLevel(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_trigger_type", "alert"),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.threat_level", "serious"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The service also accepts alertWhitelist for event triggers.
				Config: testAccAliCloudThreatDetectionResponseRuleEventAlertWhitelist(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_trigger_type", "event"),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "alertWhitelist"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "alertWhitelist"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// In-place update: the name, priority, trigger type and condition
				// value change, and the optional remark is added.
				Config: testAccAliCloudThreatDetectionResponseRuleBasicUpdate(name, "alert", 5),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_name", name+"-update"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_priority", "5"),
					resource.TestCheckResourceAttr(resourceId, "response_trigger_type", "alert"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.right_value", "serious"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-update"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A second legal action type with its own action configuration. The
				// remark is omitted here: the previously configured remark must be
				// kept instead of being cleared by the configuration update.
				Config: testAccAliCloudThreatDetectionResponseRuleActionTypeChange(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_trigger_type", "event"),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.threat_level", "serious"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-update"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Setting the remark explicitly again updates it from the retained
				// value without touching the other attributes.
				Config: testAccAliCloudThreatDetectionResponseRuleActionTypeChangeExplicitRemark(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-explicit"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// An explicit empty remark clears the stored remark, and the
				// condition operator, condition value and action threat level are
				// updated in the same apply.
				Config: testAccAliCloudThreatDetectionResponseRuleEmptyRemark(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.operator", "notEquals"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.right_value", "suspicious"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.threat_level", "suspicious"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A condition group nested deeper than two levels is carried through
				// nested_groups and converges after import without a plan diff.
				Config: testAccAliCloudThreatDetectionResponseRuleNestedGroups(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.logic", "AND"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.#", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.logic", "OR"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.nested_groups", `[{"conditions":[{"left":{"value":"product_code"},"operator":"equals","right":{"value":"alibaba_cloud_sas"}}],"logic":"AND"}]`),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.threat_level", "suspicious"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", ""),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:      testAccAliCloudThreatDetectionResponseRuleEmptyNestedGroups(name),
				ExpectError: regexp.MustCompile(`nested_groups must not be empty`),
			},
			{
				Config:      testAccAliCloudThreatDetectionResponseRuleEmptyRightValue(name),
				ExpectError: regexp.MustCompile(`right_value must not be set`),
			},
			{
				Config: testAccAliCloudThreatDetectionResponseRuleNestedGroups(name),
				Check:  testAccCheckThreatDetectionResponseRuleExists(resourceId),
			},
		},
	})
}

// complete0 covers the update-only status and the optional remark at creation,
// exercises multiple condition groups and multiple actions, and updates the
// status and remark so both optional attributes are exercised in both
// directions.
func TestAccAliCloudThreatDetectionResponseRule_complete0(t *testing.T) {
	resourceId := "alicloud_threat_detection_response_rule.default"
	rand := tFacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc%sthreatdetectionresponserulec%d", acctest.DefaultRegionToTest, rand)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckThreatDetectionResponseRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAliCloudThreatDetectionResponseRuleComplete(name, "suspicious", "7d", 100, name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_status", "100"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.logic", "AND"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.logic", "AND"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.right_value", "suspicious"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.logic", "OR"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.conditions.0.left_value", "product_code"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.conditions.0.right_value", "alibaba_cloud_sas"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "doPlaybook"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.entity_type", "template-ip"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.dispose_param.0.period", "7d"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.priority", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.1.action_type", "changeEventStatus"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.1.event_status", "10"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.1.priority", "2"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A legal configuration keeps the rule enabled: changing the
				// configuration updates the condition value, the disposal period and
				// the remark while the status stays 100.
				Config: testAccAliCloudThreatDetectionResponseRuleComplete(name, "serious", "14d", 100, name+"-remark2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_status", "100"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-remark2"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.right_value", "serious"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.dispose_param.0.period", "14d"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Update the remaining nested attributes: root and group logic,
				// condition field/operator, playbook fields, action priority and
				// event status, and remove the optional dispose_param block; add a
				// third ordered action.
				Config: testAccAliCloudThreatDetectionResponseRuleCompleteVariant(name),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_status", "100"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-remark2"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.logic", "OR"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.logic", "OR"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.#", "2"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.left_value", "product_code"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.operator", "inSet"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.0.right_value", "alibaba_cloud_sas,alibaba_cloud_waf"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.1.left_value", "alert_level"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.1.operator", "notEquals"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.0.conditions.1.right_value", "1"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.logic", "AND"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.conditions.0.left_value", "incident_type"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.conditions.0.operator", "equals"),
					resource.TestCheckResourceAttr(resourceId, "response_execution_condition.0.groups.1.conditions.0.right_value", "net-attack"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.#", "3"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.action_type", "doPlaybook"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.playbook_name", "notify alert"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.playbook_uuid", "system_aliyun_alert_notify_process_book"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.entity_type", "template-alert"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.priority", "3"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.dispose_param.#", "0"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.1.action_type", "changeEventStatus"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.1.event_status", "20"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.1.priority", "4"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.2.action_type", "changeThreatLevel"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.2.threat_level", "suspicious"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.2.priority", "5"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A configuration change that omits response_rule_status must keep
				// the previously enabled status instead of silently disabling the
				// rule (the attribute is Optional+Computed).
				Config: testAccAliCloudThreatDetectionResponseRuleCompleteNoStatus(name, "serious", "30d", name+"-remark2b"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_status", "100"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-remark2b"),
					resource.TestCheckResourceAttr(resourceId, "response_action_config.0.dispose_param.0.period", "30d"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAliCloudThreatDetectionResponseRuleComplete(name, "serious", "14d", 0, name+"-remark3"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_status", "0"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-remark3"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Enabling the rule again covers the 0 -> 100 update direction and
				// keeps the updated remark.
				Config: testAccAliCloudThreatDetectionResponseRuleComplete(name, "serious", "14d", 100, name+"-remark4"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckThreatDetectionResponseRuleExists(resourceId),
					resource.TestCheckResourceAttr(resourceId, "response_rule_status", "100"),
					resource.TestCheckResourceAttr(resourceId, "response_rule_remark", name+"-remark4"),
				),
			},
			{
				ResourceName:      resourceId,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccAliCloudThreatDetectionResponseRuleBasic(name, triggerType string, priority int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = %d
  response_trigger_type  = "%s"
  response_action_type   = "doPlaybook"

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
`, name, priority, triggerType)
}

func testAccAliCloudThreatDetectionResponseRuleBasicUpdate(name, triggerType string, priority int) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = %d
  response_trigger_type  = "%s"
  response_action_type   = "doPlaybook"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "serious"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "block waf IP"
    playbook_uuid = "system_aliyun_waf_whole_process_book"
    dispose_param {
      period = "14d"
    }
  }

  response_rule_remark = "${var.name}-update"
}
`, name, priority, triggerType)
}

func testAccAliCloudThreatDetectionResponseRuleAlertThreatLevel(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = 1
  response_trigger_type  = "alert"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    groups {
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "suspicious"
      }
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "serious"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleEventAlertWhitelist(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = 1
  response_trigger_type  = "event"
  response_action_type   = "alertWhitelist"

  response_execution_condition {
    groups {
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "suspicious"
      }
    }
  }

  response_action_config {
    action_type = "alertWhitelist"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleActionTypeChange(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = 5
  response_trigger_type  = "event"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "serious"
      }
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "serious"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleActionTypeChangeExplicitRemark(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = 5
  response_trigger_type  = "event"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "serious"
      }
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "serious"
  }

  response_rule_remark = "${var.name}-explicit"
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleEmptyRemark(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = 5
  response_trigger_type  = "event"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "notEquals"
        right_value = "suspicious"
      }
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "suspicious"
  }

  response_rule_remark = ""
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleNestedGroups(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = 5
  response_trigger_type  = "event"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    logic = "AND"
    groups {
      logic         = "OR"
      nested_groups = "[{\"conditions\":[{\"left\":{\"value\":\"product_code\"},\"operator\":\"equals\",\"right\":{\"value\":\"alibaba_cloud_sas\"}}],\"logic\":\"AND\"}]"
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "suspicious"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleEmptyNestedGroups(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = 5
  response_trigger_type  = "event"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    groups {
      nested_groups = ""
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "suspicious"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleEmptyRightValue(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = "${var.name}-update"
  response_rule_priority = 5
  response_trigger_type  = "event"
  response_action_type   = "changeThreatLevel"

  response_execution_condition {
    groups {
      conditions {
        left_value  = "threat_level"
        operator    = "isEmpty"
        right_value = ""
      }
    }
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "suspicious"
  }
}
`, name)
}

func testAccAliCloudThreatDetectionResponseRuleCompleteVariant(name string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = 3
  response_trigger_type  = "event"
  response_action_type   = "doPlaybook"
  response_rule_status   = 100
  response_rule_remark   = "%s-remark2"

  response_execution_condition {
    logic = "OR"
    groups {
      logic = "OR"
      conditions {
        left_value  = "product_code"
        operator    = "inSet"
        right_value = "alibaba_cloud_sas,alibaba_cloud_waf"
      }
      conditions {
        left_value  = "alert_level"
        operator    = "notEquals"
        right_value = "1"
      }
    }
    groups {
      logic = "AND"
      conditions {
        left_value  = "incident_type"
        operator    = "equals"
        right_value = "net-attack"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "notify alert"
    playbook_uuid = "system_aliyun_alert_notify_process_book"
    entity_type   = "template-alert"
    priority      = 3
  }

  response_action_config {
    action_type  = "changeEventStatus"
    event_status = 20
    priority     = 4
  }

  response_action_config {
    action_type  = "changeThreatLevel"
    threat_level = "suspicious"
    priority     = 5
  }
}
`, name, name)
}

func testAccAliCloudThreatDetectionResponseRuleComplete(name, threatLevel, period string, status int, remark string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = 3
  response_trigger_type  = "event"
  response_action_type   = "doPlaybook"
  response_rule_status   = %d
  response_rule_remark   = "%s"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "%s"
      }
      conditions {
        left_value  = "alert_status"
        operator    = "notEquals"
        right_value = "3"
      }
    }
    groups {
      logic = "OR"
      conditions {
        left_value  = "product_code"
        operator    = "equals"
        right_value = "alibaba_cloud_sas"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "block waf IP"
    playbook_uuid = "system_aliyun_waf_whole_process_book"
    entity_type   = "template-ip"
    dispose_param {
      period = "%s"
    }
    priority = 1
  }

  response_action_config {
    action_type  = "changeEventStatus"
    event_status = 10
    priority     = 2
  }
}
`, name, status, remark, threatLevel, period)
}

// testAccAliCloudThreatDetectionResponseRuleCompleteNoStatus omits the
// update-only status so an in-place configuration change exercises the
// Optional+Computed path that must keep the previously enabled status.
func testAccAliCloudThreatDetectionResponseRuleCompleteNoStatus(name, threatLevel, period, remark string) string {
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = 3
  response_trigger_type  = "event"
  response_action_type   = "doPlaybook"
  response_rule_remark   = "%s"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "%s"
      }
      conditions {
        left_value  = "alert_status"
        operator    = "notEquals"
        right_value = "3"
      }
    }
    groups {
      logic = "OR"
      conditions {
        left_value  = "product_code"
        operator    = "equals"
        right_value = "alibaba_cloud_sas"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "block waf IP"
    playbook_uuid = "system_aliyun_waf_whole_process_book"
    entity_type   = "template-ip"
    dispose_param {
      period = "%s"
    }
    priority = 1
  }

  response_action_config {
    action_type  = "changeEventStatus"
    event_status = 10
    priority     = 2
  }
}
`, name, remark, threatLevel, period)
}

func testAccCheckThreatDetectionResponseRuleExists(resourceId string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceId]
		if !ok {
			return fmt.Errorf("not found: %s", resourceId)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no response rule ID is set")
		}
		found, err := threatDetectionResponseRuleLookup(rs.Primary.ID)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("response rule %s does not exist", rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckThreatDetectionResponseRuleDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_threat_detection_response_rule" {
			continue
		}
		found, err := threatDetectionResponseRuleLookup(rs.Primary.ID)
		if err != nil {
			return err
		}
		if found {
			return fmt.Errorf("response rule %s still exists", rs.Primary.ID)
		}
	}
	return nil
}

// threatDetectionResponseRuleDeleteExternally removes the rule through the
// cloud API, outside Terraform, and waits until the listing proves it absent.
func threatDetectionResponseRuleDeleteExternally(id string) error {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	if _, err := client.RpcPostWithContext(context.Background(), "cloud-siem", "2024-12-12", "DeleteResponseRule", nil, map[string]interface{}{
		"Lang":           "zh",
		"ResponseRuleId": id,
	}); err != nil {
		return fmt.Errorf("calling DeleteResponseRule for %s: %w", id, err)
	}
	for attempt := 0; attempt < 30; attempt++ {
		found, err := threatDetectionResponseRuleLookup(id)
		if err != nil {
			return err
		}
		if !found {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("response rule %s is still listed after the external delete", id)
}

// threatDetectionResponseRuleLookup pages ListResponseRules, which has no id
// filter, until the target id is found or the listing is proven complete. A
// short or empty page whose TotalCount is still ahead is not taken as the end,
// so the check cannot pass on a truncated listing.
func threatDetectionResponseRuleLookup(id string) (bool, error) {
	client := acctest.Provider.Meta().(*tfclient.AliyunClient)
	seen := 0
	for page := 1; page <= 200; page++ {
		request := map[string]interface{}{
			"Lang":       "zh",
			"PageNumber": page,
			"PageSize":   50,
		}
		response, err := client.RpcPostWithContext(context.Background(), "cloud-siem", "2024-12-12", "ListResponseRules", nil, request)
		if err != nil {
			return false, err
		}
		rules, _ := response["ResponseRules"].([]interface{})
		for _, raw := range rules {
			if item, ok := raw.(map[string]interface{}); ok {
				if itemID, _ := item["ResponseRuleId"].(string); itemID == id {
					return true, nil
				}
			}
		}
		seen += len(rules)
		total, hasTotal := threatDetectionResponseRuleTotalCount(response)
		if len(rules) == 0 {
			if hasTotal && total > seen {
				return false, fmt.Errorf("response rule listing reported %d entries but returned an empty page after %d entries", total, seen)
			}
			return false, nil
		}
		if hasTotal && total > 0 && seen >= total && len(rules) < 50 {
			return false, nil
		}
		if !hasTotal && len(rules) < 50 {
			return false, nil
		}
	}
	return false, fmt.Errorf("response rule listing did not complete within 200 pages (%d entries scanned)", seen)
}

func threatDetectionResponseRuleTotalCount(response map[string]interface{}) (int, bool) {
	raw, ok := response["TotalCount"]
	if !ok || raw == nil {
		return 0, false
	}
	if text, isString := raw.(string); isString && text == "" {
		return 0, false
	}
	total, err := convert.FormatInt(raw)
	if err != nil || total < 0 {
		return 0, false
	}
	return total, true
}
