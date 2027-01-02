package apig_test

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	acctest "github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/apig"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const apigGatewayQuotaRuleResourceId = "alicloud_apig_gateway_quota_rule.default"

var apigGatewayQuotaRulePreviousId string

func TestAccAliCloudApigGatewayQuotaRule_basic(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-quota-rule-%d", rand)

	groupA := map[string]string{
		"RuleName":         name,
		"QuotaLimit":       "1000",
		"WindowAlignment":  "calendar",
		"PeriodType":       "day",
		"PeriodMultiplier": "",
		"Timezone":         "",
		"RuleStatus":       "enabled",
		"Subject":          `subject_type = "consumer_group"` + "\n  consumer_group_ids = [alicloud_apig_consumer_group.a.id]",
	}
	groupATwo := copyMap(groupA)
	groupATwo["QuotaLimit"] = "2000"
	groupATwo["RuleName"] = name + "-renamed"
	groupATwo["RuleStatus"] = "disabled"

	groupATwoEnabled := copyMap(groupATwo)
	groupATwoEnabled["RuleStatus"] = "enabled"

	epoch := copyMap(groupA)
	epoch["WindowAlignment"] = "epoch"
	epoch["PeriodMultiplier"] = "2"

	consumer := copyMap(groupA)
	consumer["Subject"] = `subject_type = "consumer"` + "\n  consumer_ids = [alicloud_apig_consumer.default.id]"

	groupBoth := copyMap(groupA)
	groupBoth["Subject"] = `subject_type = "consumer_group"` + "\n  consumer_group_ids = [alicloud_apig_consumer_group.a.id, alicloud_apig_consumer_group.b.id]"

	groupB := copyMap(groupA)
	groupB["Subject"] = `subject_type = "consumer_group"` + "\n  consumer_group_ids = [alicloud_apig_consumer_group.b.id]"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccApigGatewayQuotaRuleCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, groupA),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(apigGatewayQuotaRuleResourceId, "id"),
					resource.TestCheckResourceAttrSet(apigGatewayQuotaRuleResourceId, "rule_id"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_name", name),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "quota_dimension", "token"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "quota_limit", "1000"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "period_type", "day"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_status", "enabled"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "subject_type", "consumer_group"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_group_ids.*", "alicloud_apig_consumer_group.a", "id"),
					resource.TestCheckResourceAttrSet(apigGatewayQuotaRuleResourceId, "current_cycle_reset_at"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "ids.#", "1"),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.rule_name", name),
					resource.TestCheckResourceAttr("data.alicloud_apig_gateway_quota_rules.default", "rules.0.quota_limit", "1000"),
					testAccApigGatewayQuotaRuleCaptureId(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, groupATwo),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_name", name+"-renamed"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "quota_limit", "2000"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_status", "disabled"),
					testAccApigGatewayQuotaRuleUnchangedId(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, groupATwoEnabled),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_status", "enabled"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_name", name+"-renamed"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "quota_limit", "2000"),
					testAccApigGatewayQuotaRuleUnchangedId(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, epoch),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "window_alignment", "epoch"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "period_multiplier", "2"),
					testAccApigGatewayQuotaRuleReplaced(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, consumer),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "subject_type", "consumer"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_ids.*", "alicloud_apig_consumer.default", "id"),
					testAccApigGatewayQuotaRuleReplaced(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, consumer),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_ids.#", "1"),
					testAccApigGatewayQuotaRuleUnbindLastSubject(),
					testAccApigGatewayQuotaRuleUnchangedId(),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, consumer),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "subject_type", "consumer"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_ids.*", "alicloud_apig_consumer.default", "id"),
					testAccApigGatewayQuotaRuleRemoteBindings("alicloud_apig_consumer.default", 1),
					testAccApigGatewayQuotaRuleUnchangedId(),
				),
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, groupA),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "subject_type", "consumer_group"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_group_ids.*", "alicloud_apig_consumer_group.a", "id"),
					testAccApigGatewayQuotaRuleReplaced(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, groupBoth),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_group_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_group_ids.*", "alicloud_apig_consumer_group.a", "id"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_group_ids.*", "alicloud_apig_consumer_group.b", "id"),
					testAccApigGatewayQuotaRuleUnchangedId(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, groupB),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_group_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(apigGatewayQuotaRuleResourceId, "consumer_group_ids.*", "alicloud_apig_consumer_group.b", "id"),
					testAccApigGatewayQuotaRuleUnchangedId(),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
		},
	})
}

func copyMap(source map[string]string) map[string]string {
	target := make(map[string]string, len(source))
	for key, value := range source {
		target[key] = value
	}
	return target
}

func testAccApigGatewayQuotaRuleCaptureId() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigGatewayQuotaRuleResourceId]
		if !ok {
			return fmt.Errorf("quota rule not found in state")
		}
		apigGatewayQuotaRulePreviousId = rs.Primary.ID
		return nil
	}
}

func testAccApigGatewayQuotaRuleUnchangedId() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigGatewayQuotaRuleResourceId]
		if !ok {
			return fmt.Errorf("quota rule not found in state")
		}
		if apigGatewayQuotaRulePreviousId != "" && rs.Primary.ID != apigGatewayQuotaRulePreviousId {
			return fmt.Errorf("quota rule was replaced by an in-place update: %s -> %s", apigGatewayQuotaRulePreviousId, rs.Primary.ID)
		}
		apigGatewayQuotaRulePreviousId = rs.Primary.ID
		return nil
	}
}

func testAccApigGatewayQuotaRuleReplaced() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigGatewayQuotaRuleResourceId]
		if !ok {
			return fmt.Errorf("quota rule not found in state")
		}
		if apigGatewayQuotaRulePreviousId == rs.Primary.ID {
			return fmt.Errorf("quota rule was not replaced when an immutable attribute changed")
		}
		apigGatewayQuotaRulePreviousId = rs.Primary.ID
		return nil
	}
}

func testAccApigGatewayQuotaRuleRemoteData(s *terraform.State) (map[string]interface{}, error) {
	rs, ok := s.RootModule().Resources[apigGatewayQuotaRuleResourceId]
	if !ok {
		return nil, fmt.Errorf("quota rule not found in state")
	}
	parts := strings.SplitN(rs.Primary.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("unexpected quota rule ID %q", rs.Primary.ID)
	}
	tfClient := acctest.Provider.Meta().(*client.AliyunClient)
	action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", parts[0], parts[1])
	response, err := tfClient.RoaGet("APIG", "2024-03-27", action, map[string]*string{
		"withSubjects":       tea.String("true"),
		"consumerPageNumber": tea.String("1"),
		"consumerPageSize":   tea.String("100"),
	}, nil, nil)
	if err != nil {
		return nil, err
	}
	data, ok := response["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("the quota rule response carried no data object: %v", response)
	}
	return data, nil
}

func testAccApigGatewayQuotaRuleRemoteSubjectCount(value interface{}) (int, bool) {
	switch v := value.(type) {
	case json.Number:
		parsed, err := v.Int64()
		if err != nil || parsed < 0 {
			return 0, false
		}
		return int(parsed), true
	case float64:
		if v < 0 || v != float64(int(v)) {
			return 0, false
		}
		return int(v), true
	case int:
		if v < 0 {
			return 0, false
		}
		return v, true
	case int64:
		if v < 0 {
			return 0, false
		}
		return int(v), true
	case string:
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 0 {
			return 0, false
		}
		return parsed, true
	}
	return 0, false
}

func testAccApigGatewayQuotaRuleUnbindLastSubject() resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[apigGatewayQuotaRuleResourceId]
		if !ok {
			return fmt.Errorf("quota rule not found in state")
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("unexpected quota rule ID %q", rs.Primary.ID)
		}
		data, err := testAccApigGatewayQuotaRuleRemoteData(s)
		if err != nil {
			return fmt.Errorf("reading the quota rule before unbinding: %v", err)
		}
		removeIds := make([]string, 0)
		subjects, _ := data["subjects"].([]interface{})
		for _, raw := range subjects {
			subject, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if id, _ := subject["id"].(string); id != "" {
				removeIds = append(removeIds, id)
			}
		}
		if len(removeIds) != 1 {
			return fmt.Errorf("expected one bound subject before unbinding, got %v", removeIds)
		}
		quotaLimit, err := strconv.ParseInt(rs.Primary.Attributes["quota_limit"], 10, 64)
		if err != nil {
			return fmt.Errorf("parsing the quota limit: %v", err)
		}
		body := map[string]interface{}{
			"ruleName":   rs.Primary.Attributes["rule_name"],
			"quotaLimit": quotaLimit,
			"removeIds":  removeIds,
		}
		action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", parts[0], parts[1])
		tfClient := acctest.Provider.Meta().(*client.AliyunClient)
		response, err := tfClient.RoaPut("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
		if err != nil {
			return fmt.Errorf("unbinding the last quota rule subject: %v", err)
		}
		if putData, ok := response["data"].(map[string]interface{}); !ok || putData["accepted"] != true {
			return fmt.Errorf("the server did not accept the unbind request: %v", response)
		}
		after, err := testAccApigGatewayQuotaRuleRemoteData(s)
		if err != nil {
			return fmt.Errorf("reading the quota rule after unbinding: %v", err)
		}
		if count, ok := testAccApigGatewayQuotaRuleRemoteSubjectCount(after["subjectCount"]); !ok || count != 0 {
			return fmt.Errorf("expected no bound subjects after unbinding, got subjectCount=%v subjects=%v", after["subjectCount"], after["subjects"])
		}
		return nil
	}
}

func testAccApigGatewayQuotaRuleRemoteBindings(subjectResource string, want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		data, err := testAccApigGatewayQuotaRuleRemoteData(s)
		if err != nil {
			return fmt.Errorf("reading the restored quota rule bindings: %v", err)
		}
		if count, ok := testAccApigGatewayQuotaRuleRemoteSubjectCount(data["subjectCount"]); !ok || count != want {
			return fmt.Errorf("expected %d remote bound subjects, got subjectCount=%v subjects=%v", want, data["subjectCount"], data["subjects"])
		}
		if want == 0 {
			return nil
		}
		subjectState, ok := s.RootModule().Resources[subjectResource]
		if !ok {
			return fmt.Errorf("%s not found in state", subjectResource)
		}
		subjects, _ := data["subjects"].([]interface{})
		for _, raw := range subjects {
			subject, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			if id, _ := subject["id"].(string); id != "" && id == subjectState.Primary.ID {
				return nil
			}
		}
		return fmt.Errorf("the restored remote bindings %v do not contain %s (%s)", data["subjects"], subjectResource, subjectState.Primary.ID)
	}
}

func testAccApigGatewayQuotaRuleConfig(name string, options map[string]string) string {
	quotaDimension := options["QuotaDimension"]
	if quotaDimension == "" {
		quotaDimension = "token"
	}
	periodMultiplier := ""
	if options["PeriodMultiplier"] != "" {
		periodMultiplier = fmt.Sprintf("\n  period_multiplier = %s", options["PeriodMultiplier"])
	}
	timezone := ""
	if options["Timezone"] != "" {
		timezone = fmt.Sprintf("\n  timezone = \"%s\"", options["Timezone"])
	}
	return fmt.Sprintf(`
variable "name" {
  default = "%s"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "aigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "AI"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }

  log_config {
    sls {
      enable = false
    }
  }
}

resource "alicloud_apig_consumer_group" "a" {
  name         = "${var.name}-a"
  gateway_type = "AI"
}

resource "alicloud_apig_consumer_group" "b" {
  name         = "${var.name}-b"
  gateway_type = "AI"
}

resource "alicloud_apig_consumer" "default" {
  name         = "${var.name}-c"
  gateway_type = "AI"

  ak_sk_identity_configs {
    generate_mode = "System"
  }

  apikey_identity_config {
    type = "Apikey"

    apikey_sources {
      source = "Default"
    }

    credentials {
      generate_mode = "System"
    }
  }
}

resource "alicloud_apig_gateway_quota_rule" "default" {
  gateway_id       = alicloud_apig_gateway.default.id
  rule_name        = "%s"
  quota_dimension  = "%s"
  quota_limit      = %s
  window_alignment = "%s"
  period_type      = "%s"%s%s
  rule_status      = "%s"
  %s
}

data "alicloud_apig_gateway_quota_rules" "default" {
  gateway_id = alicloud_apig_gateway.default.id

  depends_on = [alicloud_apig_gateway_quota_rule.default]
}
`, name, options["RuleName"], quotaDimension, options["QuotaLimit"], options["WindowAlignment"], options["PeriodType"], periodMultiplier, timezone, options["RuleStatus"], options["Subject"])
}

func testAccApigGatewayQuotaRuleCheckDestroy(s *terraform.State) error {
	tfClient := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_apig_gateway_quota_rule" {
			continue
		}
		parts := strings.SplitN(rs.Primary.ID, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("unexpected quota rule ID %q", rs.Primary.ID)
		}
		action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", parts[0], parts[1])
		response, err := tfClient.RoaGet("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
		if err == nil {
			if code, _ := response["code"].(string); code == "404" || code == "DatabaseError.RecordNotFound" || code == "NotFound.RuleNotFound" || code == "NotFound.QuotaRuleNotFound" {
				continue
			}
			return fmt.Errorf("quota rule %s still exists after destroy", rs.Primary.ID)
		}
		if !testAccApigGatewayQuotaRuleNotFound(err) {
			return fmt.Errorf("failed to confirm the removal of quota rule %s: %v", rs.Primary.ID, err)
		}
	}
	return nil
}

func testAccApigGatewayQuotaRuleNotFound(err error) bool {
	if teaErr, ok := err.(*tea.SDKError); ok {
		code := tea.StringValue(teaErr.Code)
		return tea.IntValue(teaErr.StatusCode) == 404 ||
			code == "404" ||
			code == "DatabaseError.RecordNotFound" ||
			code == "NotFound.RuleNotFound" ||
			code == "NotFound.QuotaRuleNotFound" ||
			code == "NotFound.GatewayNotFound" ||
			code == "Conflict.GatewayIsDeleted"
	}
	return false
}

func TestUnitAliCloudApigGatewayQuotaRuleIsNotFound(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"exact rule not found", &tea.SDKError{StatusCode: tea.Int(400), Code: tea.String("NotFound.RuleNotFound")}, true},
		{"exact record not found", &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("DatabaseError.RecordNotFound")}, true},
		{"plain http 404", &tea.SDKError{StatusCode: tea.Int(404), Code: tea.String("")}, true},
		{"body code 404", &tea.SDKError{StatusCode: tea.Int(200), Code: tea.String("404")}, true},
		{"generic conflict", &tea.SDKError{StatusCode: tea.Int(409), Code: tea.String("Conflict"), Message: tea.String("rule is busy")}, false},
		{"database error", &tea.SDKError{StatusCode: tea.Int(500), Code: tea.String("DatabaseError"), Message: tea.String("boom")}, false},
		{"forbidden message mentions notfound", &tea.SDKError{StatusCode: tea.Int(403), Code: tea.String("Forbidden"), Message: tea.String("NotFound rule")}, false},
		{"nil error", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := apig.GatewayQuotaRuleIsNotFoundForTest(c.err); got != c.want {
				t.Fatalf("expected %t, got %t", c.want, got)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleResponseData(t *testing.T) {
	if _, found, err := apig.GatewayQuotaRuleResponseDataForTest(map[string]interface{}{"code": "200", "message": "success"}, "gw", "qr"); err == nil || found {
		t.Fatalf("expected a missing data object to be an error, got found=%t err=%v", found, err)
	}
	if _, found, err := apig.GatewayQuotaRuleResponseDataForTest(map[string]interface{}{"code": "200", "data": map[string]interface{}{}}, "gw", "qr"); err == nil || found {
		t.Fatalf("expected an empty data object to be an error, got found=%t err=%v", found, err)
	}
	if _, found, err := apig.GatewayQuotaRuleResponseDataForTest(map[string]interface{}{"code": "NotFound.RuleNotFound", "message": ""}, "gw", "qr"); err != nil || found {
		t.Fatalf("expected the exact absence code to be reported as not found, got found=%t err=%v", found, err)
	}
	if _, _, err := apig.GatewayQuotaRuleResponseDataForTest(map[string]interface{}{"code": "DatabaseError", "message": "boom"}, "gw", "qr"); err == nil {
		t.Fatal("expected a 2xx body carrying a DatabaseError code with a message to be an error")
	}
	data, found, err := apig.GatewayQuotaRuleResponseDataForTest(map[string]interface{}{"code": "200", "data": map[string]interface{}{"ruleId": "qr-1"}}, "gw", "qr")
	if err != nil || !found || data["ruleId"] != "qr-1" {
		t.Fatalf("expected a readable data object, got found=%t err=%v data=%v", found, err, data)
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleAcceptedConflict(t *testing.T) {
	_, message := apig.GatewayQuotaRuleAcceptedForTest(map[string]interface{}{
		"data": map[string]interface{}{
			"accepted":        false,
			"conflictPreview": map[string]interface{}{"totalConflictCount": 1},
		},
	}, "gw", "AddGatewayQuotaRule")
	if message == "" {
		t.Fatal("expected a conflict diagnostic when accepted=false")
	}
	ruleId, message := apig.GatewayQuotaRuleAcceptedForTest(map[string]interface{}{
		"data": map[string]interface{}{"accepted": true, "ruleId": "qr-1"},
	}, "gw", "AddGatewayQuotaRule")
	if message != "" || ruleId != "qr-1" {
		t.Fatalf("expected the accepted rule id, got ruleId=%q message=%q", ruleId, message)
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleSubjectConflict(t *testing.T) {
	emptySet := types.SetValueMust(types.StringType, []attr.Value{})
	consumerIds := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("cs-1")})
	groupIds := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("cg-1")})
	cases := []struct {
		name      string
		subject   types.String
		consumers types.Set
		groups    types.Set
		wantAttr  string
	}{
		{"consumer with group ids", types.StringValue("consumer"), consumerIds, groupIds, "consumer_group_ids"},
		{"consumer group with consumer ids", types.StringValue("consumer_group"), consumerIds, groupIds, "consumer_ids"},
		{"defaulter consumer with consumers", types.StringValue("consumer"), consumerIds, emptySet, ""},
		{"consumer group with groups", types.StringValue("consumer_group"), emptySet, groupIds, ""},
		{"unknown subject", types.StringUnknown(), consumerIds, groupIds, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			attribute, _ := apig.GatewayQuotaRuleSubjectConflictForTest(c.subject, c.consumers, c.groups)
			if attribute != c.wantAttr {
				t.Fatalf("expected attribute %q, got %q", c.wantAttr, attribute)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRulePeriodConflict(t *testing.T) {
	cases := []struct {
		name       string
		alignment  types.String
		periodType types.String
		multiplier types.Int64
		wantAttr   string
	}{
		{"epoch requires day", types.StringValue("epoch"), types.StringValue("week"), types.Int64Value(2), "period_type"},
		{"epoch requires multiplier", types.StringValue("epoch"), types.StringValue("day"), types.Int64Null(), "period_multiplier"},
		{"epoch rejects unknown multiplier", types.StringValue("epoch"), types.StringValue("day"), types.Int64Unknown(), "period_multiplier"},
		{"epoch rejects zero", types.StringValue("epoch"), types.StringValue("day"), types.Int64Value(0), "period_multiplier"},
		{"epoch rejects overflow", types.StringValue("epoch"), types.StringValue("day"), types.Int64Value(106752), "period_multiplier"},
		{"epoch accepts valid", types.StringValue("epoch"), types.StringValue("day"), types.Int64Value(3), ""},
		{"calendar rejects multiplier", types.StringValue("calendar"), types.StringValue("day"), types.Int64Value(3), "period_multiplier"},
		{"calendar accepts absent", types.StringValue("calendar"), types.StringValue("day"), types.Int64Null(), ""},
		{"unknown alignment", types.StringUnknown(), types.StringValue("day"), types.Int64Value(3), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			attribute, _ := apig.GatewayQuotaRulePeriodConflictForTest(c.alignment, c.periodType, c.multiplier)
			if attribute != c.wantAttr {
				t.Fatalf("expected attribute %q, got %q", c.wantAttr, attribute)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleSubjectPagination(t *testing.T) {
	firstPage := map[string]interface{}{
		"subjects": []interface{}{
			map[string]interface{}{"id": "cs-1", "subjectType": "consumer"},
		},
		"subjectCount": int64(3),
	}
	if _, _, err := apig.GatewayQuotaRuleCollectSubjectsForTest(func(page int) (map[string]interface{}, error) {
		return map[string]interface{}{"subjects": []interface{}{}}, nil
	}, firstPage, "gw", "qr"); err == nil {
		t.Fatal("expected a truncated subject set to be an error")
	}
	consumers, groups, err := apig.GatewayQuotaRuleCollectSubjectsForTest(func(page int) (map[string]interface{}, error) {
		if page == 2 {
			return map[string]interface{}{"subjects": []interface{}{
				map[string]interface{}{"id": "cs-2", "subjectType": "consumer"},
			}}, nil
		}
		return map[string]interface{}{"subjects": []interface{}{
			map[string]interface{}{"id": "cg-3", "subjectType": "consumer_group"},
		}}, nil
	}, firstPage, "gw", "qr")
	if err != nil {
		t.Fatalf("expected the complete subject set, got %v", err)
	}
	if len(consumers) != 2 || len(groups) != 1 {
		t.Fatalf("expected 2 consumers and 1 group, got %v and %v", consumers, groups)
	}
}

func TestUnitAliCloudApigGatewayQuotaRulesPagination(t *testing.T) {
	if !apig.GatewayQuotaRulesHasNextPageForTest(10, 25, 10, 10, 100) {
		t.Fatal("expected another page while collected is below totalSize")
	}
	if apig.GatewayQuotaRulesHasNextPageForTest(25, 25, 10, 10, 100) {
		t.Fatal("expected the walk to stop when totalSize is collected")
	}
	if !apig.GatewayQuotaRulesHasNextPageForTest(0, 0, 10, 10, 100) {
		t.Fatal("expected a full server page to continue when totalSize is unknown")
	}
	if apig.GatewayQuotaRulesHasNextPageForTest(0, 0, 9, 10, 100) {
		t.Fatal("expected a short server page to stop when totalSize is unknown")
	}
	if apig.GatewayQuotaRulesHasNextPageForTest(0, 0, 5, 0, 100) {
		t.Fatal("expected a short requested page to stop when the server reports no page size")
	}
}

func TestUnitAliCloudApigGatewayQuotaRulesPeriodMultiplier(t *testing.T) {
	if _, ok := apig.GatewayQuotaRulesPeriodMultiplierForTest(map[string]interface{}{}); ok {
		t.Fatal("expected a missing periodMultiplier to be null")
	}
	if _, ok := apig.GatewayQuotaRulesPeriodMultiplierForTest(map[string]interface{}{"periodMultiplier": nil}); ok {
		t.Fatal("expected a null periodMultiplier to be null")
	}
	value, ok := apig.GatewayQuotaRulesPeriodMultiplierForTest(map[string]interface{}{"periodMultiplier": 3})
	if !ok || value != 3 {
		t.Fatalf("expected periodMultiplier 3, got value=%d ok=%t", value, ok)
	}
}

func TestAccAliCloudApigGatewayQuotaRule_complete(t *testing.T) {
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tf-testacc-apig-quota-complete-%d", rand)

	complete := map[string]string{
		"RuleName":         name + "-complete",
		"QuotaDimension":   "credit",
		"QuotaLimit":       "1500",
		"WindowAlignment":  "calendar",
		"PeriodType":       "week",
		"PeriodMultiplier": "",
		"Timezone":         "UTC+8",
		"RuleStatus":       "enabled",
		"Subject":          `subject_type = "consumer"` + "\n  consumer_ids = [alicloud_apig_consumer.default.id]",
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheckWithRegions(t, true, []config.Region{"cn-hangzhou"})
			acctest.PreCheck(t)
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccApigGatewayQuotaRuleCheckDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccApigGatewayQuotaRuleConfig(name, complete),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_name", name+"-complete"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "quota_limit", "1500"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "quota_dimension", "credit"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "window_alignment", "calendar"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "period_type", "week"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "timezone", "UTC+8"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "rule_status", "enabled"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "subject_type", "consumer"),
					resource.TestCheckResourceAttr(apigGatewayQuotaRuleResourceId, "consumer_ids.#", "1"),
				),
			},
			{
				ResourceName:      apigGatewayQuotaRuleResourceId,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"timeouts",
				},
			},
		},
	})
}
