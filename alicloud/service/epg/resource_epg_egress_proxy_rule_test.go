package epg_test

import (
	stderrors "errors"
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const egressProxyRuleResourceId = "alicloud_epg_egress_proxy_rule.default"

var egressProxyRuleCreateTimeRegexp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$`)

const egressProxyRuleGroupTestId = "alicloud_epg_egress_proxy_rule_group.default"

func egressProxyRuleConditionCheck(key, operator string, values ...string) knownvalue.Check {
	valueChecks := make([]knownvalue.Check, 0, len(values))
	for _, value := range values {
		valueChecks = append(valueChecks, knownvalue.StringExact(value))
	}
	return knownvalue.ObjectExact(map[string]knownvalue.Check{
		"condition_key":      knownvalue.StringExact(key),
		"condition_operator": knownvalue.StringExact(operator),
		"condition_values":   knownvalue.SetExact(valueChecks),
	})
}

func TestAccAliCloudEpgEgressProxyRule_basic0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-rule-%d", tfacctest.RandIntRange(10000, 99999))
	updatedName := fmt.Sprintf("tf-testacc-epg-rule-u-%d", tfacctest.RandIntRange(10000, 99999))
	var ruleId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyRuleBasic(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("phase"), knownvalue.StringExact("PreDns")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("description"), knownvalue.Null()),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:SourceIp", "IpAddress", "10.0.0.0/8"),
					})),
				},
				Check: testAccEpgEgressProxyRuleCaptureId(&ruleId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Change action, priority and the value of the same condition
				// key and operator, and add the description.
				Config: testAccEpgEgressProxyRuleUpdated(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rule")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Deny")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:SourceIp", "IpAddress", "192.168.0.0/16"),
					})),
				},
				Check: testAccEpgEgressProxyRuleIdUnchanged(&ruleId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Replace the condition key and operator, rename the rule and
				// omit the description from the configuration: the existing
				// description must be kept.
				Config: testAccEpgEgressProxyRuleConditionReplaced(name, updatedName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rule")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:DestinationDomain", "StringEquals", "example.com"),
					})),
				},
				Check: testAccEpgEgressProxyRuleIdUnchanged(&ruleId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyRule_complete0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-rule-full-%d", tfacctest.RandIntRange(10000, 99999))
	updatedName := fmt.Sprintf("tf-testacc-epg-rule-full-u-%d", tfacctest.RandIntRange(10000, 99999))
	var currentId string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyRuleComplete(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rule-complete")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("phase"), knownvalue.StringExact("PreRequest")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:Http:Method", "StringEquals", "GET"),
						egressProxyRuleConditionCheck("request:DestinationDomain", "StringPrefixMatch", "api.example.com", "www.example.com"),
					})),
				},
				Check: testAccEpgEgressProxyRuleCaptureId(&currentId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Reordering condition values must not produce a diff: the
				// condition values are an unordered set.
				Config: testAccEpgEgressProxyRuleCompleteReordered(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:Http:Method", "StringEquals", "GET"),
						egressProxyRuleConditionCheck("request:DestinationDomain", "StringPrefixMatch", "www.example.com", "api.example.com"),
					})),
				},
				Check: testAccEpgEgressProxyRuleIdUnchanged(&currentId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				Config: testAccEpgEgressProxyRuleCompleteUpdated(updatedName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("description"), knownvalue.StringExact("出口代理规则更新描述")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("phase"), knownvalue.StringExact("PreRequest")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Deny")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:DestinationDomain", "StringPrefixMatch", "www.example.com"),
					})),
				},
				Check: testAccEpgEgressProxyRuleIdUnchanged(&currentId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{
				// Changing the phase forces a replacement; the new rule must
				// get a new ID while keeping the configured attributes.
				Config: testAccEpgEgressProxyRuleReplaced(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("phase"), knownvalue.StringExact("PreDns")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Allow")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(30)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:SourceIp", "IpAddress", "192.168.0.0/24"),
					})),
				},
				Check: testAccEpgEgressProxyRuleIdReplaced(&currentId),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       testAccEpgEgressProxyRuleImportId,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

func TestAccAliCloudEpgEgressProxyRule_importUpdate0(t *testing.T) {
	name := fmt.Sprintf("tf-testacc-epg-rule-imp-%d", tfacctest.RandIntRange(10000, 99999))
	var (
		groupID string
		ruleID  string
	)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(),
		CheckDestroy:             testAccCheckEpgEgressProxyRuleDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccEpgEgressProxyRuleBase(name),
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources[egressProxyRuleGroupTestId]
					if !ok || rs.Primary.ID == "" {
						return fmt.Errorf("rule group %s was not created", egressProxyRuleGroupTestId)
					}
					groupID = rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() {
					var cleanup func()
					ruleID, cleanup = testAccEpgEgressProxyRuleCreateExisting(t, groupID, name)
					t.Cleanup(cleanup)
				},
				Config:            testAccEpgEgressProxyRuleBasic(name),
				ResourceName:      egressProxyRuleResourceId,
				ImportState:       true,
				ImportStateVerify: false,
				// Import is the first state for this rule, so persist it and let
				// the following step apply the first change from imported state.
				ImportStatePersist: true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					if groupID == "" || ruleID == "" {
						return "", fmt.Errorf("pre-existing rule identity was not captured")
					}
					return groupID + ":" + ruleID, nil
				},
			},
			{
				// First change after import must update the imported rule in place.
				Config: testAccEpgEgressProxyRuleUpdated(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("create_time"), knownvalue.StringRegexp(egressProxyRuleCreateTimeRegexp)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("egress_proxy_rule_name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("description"), knownvalue.StringExact("tf-testacc-epg-rule")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("action"), knownvalue.StringExact("Deny")),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("priority"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(egressProxyRuleResourceId, tfjsonpath.New("conditions"), knownvalue.SetExact([]knownvalue.Check{
						egressProxyRuleConditionCheck("request:SourceIp", "IpAddress", "192.168.0.0/16"),
					})),
				},
				Check: testAccEpgEgressProxyRuleIdUnchanged(&ruleID),
			},
			{
				ResourceName:            egressProxyRuleResourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					if groupID == "" || ruleID == "" {
						return "", fmt.Errorf("updated rule identity was not captured")
					}
					return groupID + ":" + ruleID, nil
				},
			},
		},
	})
}

func testAccEpgEgressProxyRuleCreateExisting(t *testing.T, groupID, name string) (string, func()) {
	t.Helper()
	cli := acctest.Provider.Meta().(*client.AliyunClient)
	request := map[string]interface{}{
		"EgressProxyRuleGroupId": groupID,
		"EgressProxyRules": map[string]interface{}{
			"PreDns": []map[string]interface{}{{
				"EgressProxyRuleName": name,
				"Priority":            1,
				"Action":              "Allow",
				"Conditions": []map[string]interface{}{{
					"ConditionKey":      "request:SourceIp",
					"ConditionOperator": "IpAddress",
					"ConditionValues":   []string{"10.0.0.0/8"},
				}},
			}},
		},
		"ClientToken": helper.BuildClientToken("CreateEgressProxyRules"),
	}
	if _, err := cli.RpcPost("EPG", "2026-07-15", "CreateEgressProxyRules", nil, request, false); err != nil {
		t.Fatalf("creating the pre-existing rule failed: %v", err)
	}
	var id string
	for attempt := 0; attempt < 20 && id == ""; attempt++ {
		object, err := cli.RpcPost("EPG", "2026-07-15", "GetEgressProxyRuleGroupAttribute", nil, map[string]interface{}{
			"EgressProxyRuleGroupId": groupID,
		}, false)
		if err == nil {
			id = testAccEpgEgressProxyRuleFindId(object, name)
		}
		if id == "" {
			time.Sleep(3 * time.Second)
		}
	}
	if id == "" {
		t.Fatalf("the pre-existing rule %q was not found in rule group %s", name, groupID)
	}
	cleanup := func() {
		var (
			ruleGone, groupGone                   bool
			lastRuleDeleteErr, lastGroupDeleteErr error
			lastGetErr                            error
		)
		for attempt := 0; attempt < 20 && !(ruleGone && groupGone); attempt++ {
			if !ruleGone {
				if _, err := cli.RpcPost("EPG", "2026-07-15", "DeleteEgressProxyRules", nil, map[string]interface{}{
					"EgressProxyRuleGroupId": groupID,
					"EgressProxyRuleIds":     []string{id},
					"ClientToken":            helper.BuildClientToken("DeleteEgressProxyRules"),
				}, false); err != nil && !testAccEpgEgressProxyRuleHasCode(err, "ResourceNotFound.EgressProxyRule") && !testAccEpgEgressProxyRuleHasCode(err, "ResourceNotFound.EgressProxyRuleGroup") {
					lastRuleDeleteErr = err
				}
			}
			object, err := cli.RpcPost("EPG", "2026-07-15", "GetEgressProxyRuleGroupAttribute", nil, map[string]interface{}{
				"EgressProxyRuleGroupId": groupID,
			}, false)
			if err != nil {
				if testAccEpgEgressProxyRuleHasCode(err, "ResourceNotFound.EgressProxyRuleGroup") {
					groupGone, ruleGone = true, true
					break
				}
				lastGetErr = err
			} else {
				ruleGone = testAccEpgEgressProxyRuleFindId(object, name) == ""
				if ruleGone && !groupGone {
					if _, err := cli.RpcPost("EPG", "2026-07-15", "DeleteEgressProxyRuleGroup", nil, map[string]interface{}{
						"EgressProxyRuleGroupId": groupID,
						"ClientToken":            helper.BuildClientToken("DeleteEgressProxyRuleGroup"),
					}, false); err != nil && !testAccEpgEgressProxyRuleHasCode(err, "ResourceNotFound.EgressProxyRuleGroup") {
						lastGroupDeleteErr = err
					}
				}
			}
			if !(ruleGone && groupGone) {
				time.Sleep(3 * time.Second)
			}
		}
		if !ruleGone || !groupGone {
			t.Errorf("failed to verify cleanup of rule %s in group %s: ruleGone=%v groupGone=%v ruleDeleteErr=%v groupDeleteErr=%v getErr=%v", id, groupID, ruleGone, groupGone, lastRuleDeleteErr, lastGroupDeleteErr, lastGetErr)
		}
	}
	return id, cleanup
}

func testAccEpgEgressProxyRuleErrorCode(err error) string {
	for err != nil {
		var complexErr *errs.ComplexError
		if stderrors.As(err, &complexErr) {
			if complexErr.Cause == nil {
				return ""
			}
			err = complexErr.Cause
			continue
		}
		var teaErr *tea.SDKError
		if stderrors.As(err, &teaErr) {
			return tea.StringValue(teaErr.Code)
		}
		var serverErr *sdkerrors.ServerError
		if stderrors.As(err, &serverErr) {
			return serverErr.ErrorCode()
		}
		return ""
	}
	return ""
}

func testAccEpgEgressProxyRuleHasCode(err error, code string) bool {
	return code != "" && testAccEpgEgressProxyRuleErrorCode(err) == code
}

func TestUnitEgressProxyRuleCleanupMatchesExactErrorCode(t *testing.T) {
	const code = "ResourceNotFound.EgressProxyRuleGroup"
	wrap := func(err error) error {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, "EPG", "GetEgressProxyRuleGroupAttribute", errs.AlibabaCloudSdkGoERROR)
	}
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "exact_tea_sdk_error",
			err: wrap(&tea.SDKError{
				Code:    tea.String(code),
				Message: tea.String("rule group absent"),
			}),
			want: true,
		},
		{
			name: "exact_sdk_server_error",
			err:  wrap(sdkerrors.NewServerError(404, `{"Code":"ResourceNotFound.EgressProxyRuleGroup","Message":"rule group absent"}`, "")),
			want: true,
		},
		{
			name: "near_miss_code",
			err: wrap(&tea.SDKError{
				Code:    tea.String(code + ".Stale"),
				Message: tea.String("rule group absent"),
			}),
			want: false,
		},
		{
			name: "other_code_with_target_text_in_message",
			err: wrap(&tea.SDKError{
				Code:    tea.String("AccessDenied"),
				Message: tea.String("permission denied while reading " + code),
			}),
			want: false,
		},
		{
			name: "unstructured_error_with_target_text",
			err:  wrap(fmt.Errorf("permission denied while reading %s", code)),
			want: false,
		},
		{
			name: "nil_error",
			err:  nil,
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := testAccEpgEgressProxyRuleHasCode(tc.err, code); got != tc.want {
				t.Fatalf("testAccEpgEgressProxyRuleHasCode() = %v, want %v for %v", got, tc.want, tc.err)
			}
		})
	}
}

func testAccEpgEgressProxyRuleFindId(object map[string]interface{}, name string) string {
	rules, ok := object["EgressProxyRules"].(map[string]interface{})
	if !ok {
		return ""
	}
	for _, phase := range []string{"PreDns", "PreRequest", "PostResponse"} {
		items, ok := rules[phase].([]interface{})
		if !ok {
			continue
		}
		for _, item := range items {
			rule, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if ruleName, _ := rule["EgressProxyRuleName"].(string); ruleName == name {
				if id, _ := rule["EgressProxyRuleId"].(string); id != "" {
					return id
				}
			}
		}
	}
	return ""
}

func testAccEpgEgressProxyRuleBase(name string) string {
	return fmt.Sprintf(`
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "%s"
}

resource "alicloud_epg_egress_proxy_rule_group" "default" {
  egress_proxy_rule_group_name = var.name
}
`, name)
}

func testAccEpgEgressProxyRuleBasic(name string) string {
	return testAccEpgEgressProxyRuleBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  priority                   = 1
  phase                      = "PreDns"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:SourceIp"
      condition_operator = "IpAddress"
      condition_values   = ["10.0.0.0/8"]
    }
  ]
}
`
}

func testAccEpgEgressProxyRuleUpdated(name string) string {
	return testAccEpgEgressProxyRuleBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  description                = "tf-testacc-epg-rule"
  priority                   = 2
  phase                      = "PreDns"
  action                     = "Deny"
  conditions = [
    {
      condition_key      = "request:SourceIp"
      condition_operator = "IpAddress"
      condition_values   = ["192.168.0.0/16"]
    }
  ]
}
`
}

func testAccEpgEgressProxyRuleConditionReplaced(groupName, ruleName string) string {
	return testAccEpgEgressProxyRuleBase(groupName) + fmt.Sprintf(`
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = "%s"
  priority                   = 2
  phase                      = "PreDns"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringEquals"
      condition_values   = ["example.com"]
    }
  ]
}
`, ruleName)
}

func testAccEpgEgressProxyRuleComplete(name string) string {
	return testAccEpgEgressProxyRuleBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  description                = "tf-testacc-epg-rule-complete"
  priority                   = 10
  phase                      = "PreRequest"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:Http:Method"
      condition_operator = "StringEquals"
      condition_values   = ["GET"]
    },
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringPrefixMatch"
      condition_values   = ["api.example.com", "www.example.com"]
    }
  ]
}
`
}

func testAccEpgEgressProxyRuleCompleteReordered(name string) string {
	return testAccEpgEgressProxyRuleBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  description                = "tf-testacc-epg-rule-complete"
  priority                   = 10
  phase                      = "PreRequest"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:Http:Method"
      condition_operator = "StringEquals"
      condition_values   = ["GET"]
    },
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringPrefixMatch"
      condition_values   = ["www.example.com", "api.example.com"]
    }
  ]
}
`
}

func testAccEpgEgressProxyRuleCompleteUpdated(name string) string {
	return testAccEpgEgressProxyRuleBase(name) + fmt.Sprintf(`
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = "%s"
  description                = "出口代理规则更新描述"
  priority                   = 20
  phase                      = "PreRequest"
  action                     = "Deny"
  conditions = [
    {
      condition_key      = "request:DestinationDomain"
      condition_operator = "StringPrefixMatch"
      condition_values   = ["www.example.com"]
    }
  ]
}
`, name)
}

func testAccEpgEgressProxyRuleReplaced(name string) string {
	return testAccEpgEgressProxyRuleBase(name) + `
resource "alicloud_epg_egress_proxy_rule" "default" {
  egress_proxy_rule_group_id = alicloud_epg_egress_proxy_rule_group.default.id
  egress_proxy_rule_name     = var.name
  description                = "出口代理规则更新描述"
  priority                   = 30
  phase                      = "PreDns"
  action                     = "Allow"
  conditions = [
    {
      condition_key      = "request:SourceIp"
      condition_operator = "IpAddress"
      condition_values   = ["192.168.0.0/24"]
    }
  ]
}
`
}

func testAccEpgEgressProxyRuleCaptureId(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyRuleResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyRuleResourceId)
		}
		ruleId := rs.Primary.Attributes["egress_proxy_rule_id"]
		if ruleId == "" {
			return fmt.Errorf("created rule has an empty egress_proxy_rule_id")
		}
		*id = ruleId
		return nil
	}
}

func testAccEpgEgressProxyRuleIdUnchanged(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyRuleResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyRuleResourceId)
		}
		if *id == "" {
			return fmt.Errorf("original rule id was not captured")
		}
		if got := rs.Primary.Attributes["egress_proxy_rule_id"]; got != *id {
			return fmt.Errorf("updating the rule replaced it: id %s became %s", *id, got)
		}
		return nil
	}
}

func testAccEpgEgressProxyRuleIdReplaced(id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[egressProxyRuleResourceId]
		if !ok {
			return fmt.Errorf("resource %s not found in state", egressProxyRuleResourceId)
		}
		if *id == "" {
			return fmt.Errorf("original rule id was not captured")
		}
		currentId := rs.Primary.Attributes["egress_proxy_rule_id"]
		if currentId == "" || currentId == *id {
			return fmt.Errorf("changing the phase did not replace the rule: original id %s, current id %s", *id, currentId)
		}
		*id = currentId
		return nil
	}
}

func testAccEpgEgressProxyRuleImportId(s *terraform.State) (string, error) {
	ruleRs, ok := s.RootModule().Resources[egressProxyRuleResourceId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", egressProxyRuleResourceId)
	}
	groupRs, ok := s.RootModule().Resources[egressProxyRuleGroupTestId]
	if !ok {
		return "", fmt.Errorf("resource %s not found in state", egressProxyRuleGroupTestId)
	}
	return groupRs.Primary.Attributes["egress_proxy_rule_group_id"] + ":" + ruleRs.Primary.Attributes["egress_proxy_rule_id"], nil
}

func testAccCheckEpgEgressProxyRuleDestroy(s *terraform.State) error {
	client := acctest.Provider.Meta().(*client.AliyunClient)
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "alicloud_epg_egress_proxy_rule" {
			continue
		}
		groupId := rs.Primary.Attributes["egress_proxy_rule_group_id"]
		if groupId == "" {
			continue
		}
		request := map[string]interface{}{"EgressProxyRuleGroupId": groupId}
		_, err := client.RpcPost("EPG", "2026-07-15", "GetEgressProxyRuleGroupAttribute", nil, request, false)
		if err == nil {
			return fmt.Errorf("the egress proxy rule %s could not be verified as deleted because the rule group %s still exists", rs.Primary.ID, groupId)
		}
		if !testAccEpgEgressProxyRuleHasCode(err, "ResourceNotFound.EgressProxyRuleGroup") {
			return fmt.Errorf("checking the delete of the egress proxy rule %s: %v", rs.Primary.ID, err)
		}
	}
	return nil
}
