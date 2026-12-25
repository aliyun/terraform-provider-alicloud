package epg

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func testUnitRuleObject(phase string, rules ...map[string]interface{}) map[string]interface{} {
	items := make([]interface{}, 0, len(rules))
	for _, rule := range rules {
		items = append(items, rule)
	}
	return map[string]interface{}{
		"EgressProxyRuleGroupId": "eprg-test",
		"Status":                 "Available",
		"EgressProxyRules":       map[string]interface{}{phase: items},
	}
}

func testUnitRuleEntry(id, name, action string, priority int64, conditions []interface{}) map[string]interface{} {
	entry := map[string]interface{}{
		"EgressProxyRuleId":   id,
		"EgressProxyRuleName": name,
		"Priority":            float64(priority),
		"Action":              action,
	}
	if conditions != nil {
		entry["Conditions"] = conditions
	}
	return entry
}

func testUnitRuleCondition(key, operator string, values ...string) map[string]interface{} {
	rawValues := make([]interface{}, 0, len(values))
	for _, value := range values {
		rawValues = append(rawValues, value)
	}
	return map[string]interface{}{
		"ConditionKey":      key,
		"ConditionOperator": operator,
		"ConditionValues":   rawValues,
	}
}

func TestUnitEgressProxyRuleIdFromCreateRejectsDifferentRule(t *testing.T) {
	response := map[string]interface{}{
		"EgressProxyRules": map[string]interface{}{
			rulePhasePreDns: []interface{}{
				map[string]interface{}{
					"EgressProxyRuleId":   "epr-existing",
					"EgressProxyRuleName": "other-rule",
					"Priority":            float64(10),
					"Action":              "Allow",
				},
			},
		},
	}
	if got, err := egressProxyRuleIdFromCreate(response, rulePhasePreDns, 10, "rule-a", "Allow", nil, nil); err != nil || got != "" {
		t.Fatalf("Create response rule with a different name must not be claimed, got %q err=%v", got, err)
	}
	if got, err := egressProxyRuleIdFromCreate(response, rulePhasePreDns, 10, "other-rule", "Deny", nil, nil); err != nil || got != "" {
		t.Fatalf("Create response rule with a different action must not be claimed, got %q err=%v", got, err)
	}
	if got, err := egressProxyRuleIdFromCreate(response, rulePhasePreDns, 10, "other-rule", "Allow", nil, nil); err != nil || got != "epr-existing" {
		t.Fatalf("Create response rule matching name and action should be claimed, got %q err=%v", got, err)
	}
	if got, err := egressProxyRuleIdFromCreate(response, rulePhasePreDns, 10, "other-rule", "Allow", nil, map[string]struct{}{"epr-existing": {}}); err != nil || got != "" {
		t.Fatalf("Create response rule present in the pre-create baseline must not be claimed, got %q err=%v", got, err)
	}

	conditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
	}
	withDifferentConditions := map[string]interface{}{
		"EgressProxyRules": map[string]interface{}{
			rulePhasePreDns: []interface{}{
				map[string]interface{}{
					"EgressProxyRuleId":   "epr-other",
					"EgressProxyRuleName": "rule-a",
					"Priority":            float64(10),
					"Action":              "Allow",
					"Conditions": []interface{}{
						testUnitRuleCondition("request:SourceIp", "IpAddress", "192.168.0.0/16"),
					},
				},
			},
		},
	}
	if got, err := egressProxyRuleIdFromCreate(withDifferentConditions, rulePhasePreDns, 10, "rule-a", "Allow", conditions, nil); err != nil || got != "" {
		t.Fatalf("Create response rule with different visible conditions must not be claimed, got %q err=%v", got, err)
	}
	if _, err := egressProxyRuleIdFromCreate(map[string]interface{}{"EgressProxyRules": "unexpected"}, rulePhasePreDns, 10, "rule-a", "Allow", conditions, nil); err == nil {
		t.Fatal("malformed top-level EgressProxyRules must return an error")
	}
}

func TestUnitEgressProxyRuleFindMatchingIdRejectsSemanticMismatch(t *testing.T) {
	plannedConditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
	}
	plannedConditionsRaw := []interface{}{testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8")}
	twoValueConditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"192.168.0.0/16", "10.0.0.0/8"}},
	}

	tests := []struct {
		name       string
		object     map[string]interface{}
		phase      string
		priority   int64
		ruleName   string
		action     string
		conditions []map[string]interface{}
		expected   string
	}{
		{
			name: "existing rule with same name and priority but opposite action is not claimed",
			object: testUnitRuleObject("PreDns",
				testUnitRuleEntry("epr-existing", "rule-a", "Deny", 10, []interface{}{
					testUnitRuleCondition("request:SourceIp", "IpAddress", "172.16.0.0/12"),
				}),
			),
			phase:      "PreDns",
			priority:   10,
			ruleName:   "rule-a",
			action:     "Allow",
			conditions: plannedConditions,
			expected:   "",
		},
		{
			name: "existing rule with same action but different conditions is not claimed",
			object: testUnitRuleObject("PreDns",
				testUnitRuleEntry("epr-existing", "rule-a", "Allow", 10, []interface{}{
					testUnitRuleCondition("request:SourceIp", "IpAddress", "172.16.0.0/12"),
				}),
			),
			phase:      "PreDns",
			priority:   10,
			ruleName:   "rule-a",
			action:     "Allow",
			conditions: plannedConditions,
			expected:   "",
		},
		{
			name: "rule matching all non-condition attributes and conditions is claimed",
			object: testUnitRuleObject("PreDns",
				testUnitRuleEntry("epr-created", "rule-a", "Allow", 10, plannedConditionsRaw),
			),
			phase:      "PreDns",
			priority:   10,
			ruleName:   "rule-a",
			action:     "Allow",
			conditions: plannedConditions,
			expected:   "epr-created",
		},
		{
			name: "rule response without conditions cannot confirm identity and is not claimed",
			object: testUnitRuleObject("PreDns",
				testUnitRuleEntry("epr-created", "rule-a", "Allow", 10, nil),
			),
			phase:      "PreDns",
			priority:   10,
			ruleName:   "rule-a",
			action:     "Allow",
			conditions: plannedConditions,
			expected:   "",
		},
		{
			name: "condition values are compared as an unordered set",
			object: testUnitRuleObject("PreDns",
				testUnitRuleEntry("epr-created", "rule-a", "Allow", 10, []interface{}{
					testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8", "192.168.0.0/16"),
				}),
			),
			phase:      "PreDns",
			priority:   10,
			ruleName:   "rule-a",
			action:     "Allow",
			conditions: twoValueConditions,
			expected:   "epr-created",
		},
		{
			name: "ambiguous duplicate matches are not claimed",
			object: testUnitRuleObject("PreDns",
				testUnitRuleEntry("epr-one", "rule-a", "Allow", 10, plannedConditionsRaw),
				testUnitRuleEntry("epr-two", "rule-a", "Allow", 10, plannedConditionsRaw),
			),
			phase:      "PreDns",
			priority:   10,
			ruleName:   "rule-a",
			action:     "Allow",
			conditions: plannedConditions,
			expected:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := egressProxyRuleFindMatchingId(tt.object, tt.phase, tt.priority, tt.ruleName, tt.action, tt.conditions, nil, time.Time{})
			if err != nil {
				t.Fatalf("egressProxyRuleFindMatchingId() error = %v", err)
			}
			if got != tt.expected {
				t.Fatalf("egressProxyRuleFindMatchingId() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestUnitEgressProxyRuleFindMatchingIdRejectsMalformedShape(t *testing.T) {
	conditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
	}
	for name, object := range map[string]map[string]interface{}{
		"rules not an object": {"EgressProxyRules": "invalid"},
		"phase not a list":    {"EgressProxyRules": map[string]interface{}{rulePhasePreDns: map[string]interface{}{"EgressProxyRuleId": "epr-1"}}},
		"rule not an object":  {"EgressProxyRules": map[string]interface{}{rulePhasePreDns: []interface{}{"invalid"}}},
	} {
		t.Run(name, func(t *testing.T) {
			if id, err := egressProxyRuleFindMatchingId(object, rulePhasePreDns, 10, "rule-a", "Allow", conditions, nil, time.Time{}); err == nil || id != "" {
				t.Fatalf("malformed shape must return an error without claiming a rule, got id=%q err=%v", id, err)
			}
			if _, _, _, err := findProxyRule(object, "epr-1"); err == nil {
				t.Fatalf("findProxyRule must report malformed EgressProxyRules instead of absence")
			}
		})
	}
}

func TestUnitEgressProxyRuleStateFromGroupObjectMalformedShape(t *testing.T) {
	ctx := context.Background()
	prior := &egressProxyRuleModel{
		Description: types.StringNull(),
		Conditions:  types.SetNull(egressProxyRuleConditionObjectType),
	}
	state, diags := egressProxyRuleStateFromGroupObject(ctx, map[string]interface{}{
		"EgressProxyRules": map[string]interface{}{rulePhasePreDns: []interface{}{"invalid"}},
	}, prior, "epr-1")
	if !diags.HasError() {
		t.Fatal("malformed EgressProxyRules must produce an error diagnostic instead of dropping state")
	}
	if state != nil {
		t.Fatalf("malformed shape must not return a state model, got %+v", state)
	}
}

func TestUnitEgressProxyRuleFindMatchingIdRejectsStaleCreateTime(t *testing.T) {
	conditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
	}
	conditionsRaw := []interface{}{testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8")}
	start := time.Date(2026, 12, 22, 3, 0, 0, 0, time.UTC)

	staleRule := testUnitRuleEntry("epr-stale", "rule-a", "Allow", 10, conditionsRaw)
	staleRule["CreateTime"] = float64(start.Add(-10 * time.Minute).UnixMilli())
	if got, err := egressProxyRuleFindMatchingId(testUnitRuleObject("PreDns", staleRule), "PreDns", 10, "rule-a", "Allow", conditions, nil, start); err != nil || got != "" {
		t.Fatalf("pre-existing rule created before the operation must not be claimed, got %q err=%v", got, err)
	}

	withinWindowRule := testUnitRuleEntry("epr-just-before", "rule-a", "Allow", 10, conditionsRaw)
	withinWindowRule["CreateTime"] = float64(start.Add(-30 * time.Second).UnixMilli())
	if got, err := egressProxyRuleFindMatchingId(testUnitRuleObject("PreDns", withinWindowRule), "PreDns", 10, "rule-a", "Allow", conditions, nil, start); err != nil || got != "" {
		t.Fatalf("pre-existing rule created before the create call must not be claimed, got %q err=%v", got, err)
	}

	noCreateTimeRule := testUnitRuleEntry("epr-no-time", "rule-a", "Allow", 10, conditionsRaw)
	if got, err := egressProxyRuleFindMatchingId(testUnitRuleObject("PreDns", noCreateTimeRule), "PreDns", 10, "rule-a", "Allow", conditions, map[string]struct{}{"epr-no-time": {}}, start); err != nil || got != "" {
		t.Fatalf("rule without CreateTime that existed in the pre-create baseline must not be claimed, got %q err=%v", got, err)
	}
	if got, err := egressProxyRuleFindMatchingId(testUnitRuleObject("PreDns", noCreateTimeRule), "PreDns", 10, "rule-a", "Allow", conditions, nil, start); err != nil || got != "epr-no-time" {
		t.Fatalf("new rule without CreateTime and absent from baseline should match by unique semantic identity, got %q err=%v", got, err)
	}

	freshRule := testUnitRuleEntry("epr-fresh", "rule-a", "Allow", 10, conditionsRaw)
	freshRule["CreateTime"] = float64(start.Add(time.Second).UnixMilli())
	if got, err := egressProxyRuleFindMatchingId(testUnitRuleObject("PreDns", freshRule), "PreDns", 10, "rule-a", "Allow", conditions, nil, start); err != nil || got != "epr-fresh" {
		t.Fatalf("rule created during the operation should be claimed, got %q err=%v", got, err)
	}
}

func TestUnitEgressProxyRuleWriteOutcomeUncertain(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{name: "nil error", err: nil, expected: false},
		{name: "bare deadline exceeded", err: context.DeadlineExceeded, expected: true},
		{
			name:     "wrapped deadline exceeded",
			err:      errs.WrapErrorf(context.DeadlineExceeded, errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
		{
			name: "unreadable 2xx response body",
			err: errs.WrapErrorf(&client.UnreadableResponseError{
				StatusCode: 200,
				Cause:      fmt.Errorf("%w: status 200: invalid character", client.ErrUnreadableResponse),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
		{
			name:     "rejected 4xx response is an explicit rejection",
			err:      errs.WrapErrorf(fmt.Errorf("%w: status 400: bad request", client.ErrRpcRejectedResponse), errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: false,
		},
		{
			name:     "request not sent",
			err:      errs.WrapErrorf(client.ErrRpcRequestNotSent, errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: false,
		},
		{
			name:     "request not sent with expired deadline",
			err:      errs.WrapErrorf(fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.DeadlineExceeded), errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: false,
		},
		{
			name: "deterministic business rejection",
			err: errs.WrapErrorf(&tea.SDKError{
				Code:       tea.String("Conflict.Priority"),
				Message:    tea.String("priority conflict"),
				StatusCode: tea.Int(400),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: false,
		},
		{
			name: "server 500",
			err: errs.WrapErrorf(&tea.SDKError{
				Code:       tea.String("InternalError"),
				Message:    tea.String("internal error"),
				StatusCode: tea.Int(500),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "CreateEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := egressProxyRuleWriteOutcomeUncertain(tt.err); got != tt.expected {
				t.Fatalf("egressProxyRuleWriteOutcomeUncertain() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestUnitEgressProxyRuleDeleteResultDeferred(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{name: "nil error", err: nil, expected: true},
		{
			name: "rule not found",
			err: errs.WrapErrorf(&tea.SDKError{
				Code:       tea.String(ruleNotFoundCode),
				Message:    tea.String("not found"),
				StatusCode: tea.Int(404),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "DeleteEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
		{
			name: "rule group not found",
			err: errs.WrapErrorf(&tea.SDKError{
				Code:       tea.String(ruleGroupNotFoundCode),
				Message:    tea.String("not found"),
				StatusCode: tea.Int(404),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "DeleteEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
		{
			name: "server 500 is an uncertain outcome",
			err: errs.WrapErrorf(&tea.SDKError{
				Code:       tea.String("InternalError"),
				Message:    tea.String("internal error"),
				StatusCode: tea.Int(500),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "DeleteEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
		{
			name: "undecodable response is an uncertain outcome",
			err: errs.WrapErrorf(&client.UnreadableResponseError{
				StatusCode: 200,
				Cause:      fmt.Errorf("%w: status 200: invalid character", client.ErrUnreadableResponse),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "DeleteEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: true,
		},
		{
			name: "explicit business rejection must fail",
			err: errs.WrapErrorf(&tea.SDKError{
				Code:       tea.String("IllegalParam.RuleId"),
				Message:    tea.String("illegal rule id"),
				StatusCode: tea.Int(400),
			}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "DeleteEgressProxyRules", errs.AlibabaCloudSdkGoERROR),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := egressProxyRuleDeleteResultDeferred(tt.err); got != tt.expected {
				t.Fatalf("egressProxyRuleDeleteResultDeferred() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestUnitEgressProxyRuleConditionDiff(t *testing.T) {
	oldConditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
		{"ConditionKey": "request:DestinationDomain", "ConditionOperator": "StringEquals", "ConditionValues": []string{"example.com"}},
	}
	newConditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"192.168.0.0/16"}},
		{"ConditionKey": "request:DestinationDomain", "ConditionOperator": "StringEquals", "ConditionValues": []string{"example.com"}},
	}

	added, removed := egressProxyRuleConditionDiff(oldConditions, newConditions)
	if len(added) != 1 || len(removed) != 1 {
		t.Fatalf("value change for the same key and operator must remove the old condition and add the new one, got added=%d removed=%d", len(added), len(removed))
	}
	if egressProxyRuleConditionKey(added[0]) == egressProxyRuleConditionKey(removed[0]) {
		t.Fatalf("added and removed conditions must differ when only the values change")
	}
	if !egressProxyRuleConditionsEqual(oldConditions, []map[string]interface{}{
		{"ConditionKey": "request:DestinationDomain", "ConditionOperator": "StringEquals", "ConditionValues": []string{"example.com"}},
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
	}) {
		t.Fatalf("conditions comparison must be order independent")
	}
	added, removed = egressProxyRuleConditionDiff(newConditions, newConditions)
	if len(added) != 0 || len(removed) != 0 {
		t.Fatalf("identical conditions must produce no diff, got added=%d removed=%d", len(added), len(removed))
	}
}

func TestUnitEgressProxyRuleConditionsFromRule(t *testing.T) {
	rule := testUnitRuleEntry("epr-1", "rule-a", "Allow", 1, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	conditions, present, err := egressProxyRuleConditionsFromRule(rule)
	if err != nil || !present || len(conditions) != 1 {
		t.Fatalf("expected visible conditions, got present=%v len=%d err=%v", present, len(conditions), err)
	}
	if got := egressProxyRuleConditionKey(conditions[0]); got != "request:SourceIp\x00IpAddress\x0010.0.0.0/8" {
		t.Fatalf("unexpected condition identity %q", got)
	}

	ruleWithoutConditions := testUnitRuleEntry("epr-1", "rule-a", "Allow", 1, nil)
	if _, present, err := egressProxyRuleConditionsFromRule(ruleWithoutConditions); present || err != nil {
		t.Fatalf("expected missing conditions to be reported as not present without error, got present=%v err=%v", present, err)
	}

	emptyRule := testUnitRuleEntry("epr-1", "rule-a", "Allow", 1, []interface{}{})
	if conditions, present, err := egressProxyRuleConditionsFromRule(emptyRule); err != nil || !present || len(conditions) != 0 {
		t.Fatalf("expected visible empty conditions, got present=%v len=%d err=%v", present, len(conditions), err)
	}

	malformed := map[string]map[string]interface{}{
		"conditions not a list": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": "unexpected",
		},
		"condition element not an object": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": []interface{}{"invalid"},
		},
		"condition key missing": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": []interface{}{map[string]interface{}{
				"ConditionOperator": "IpAddress", "ConditionValues": []interface{}{"10.0.0.0/8"},
			}},
		},
		"condition values wrong container": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": []interface{}{map[string]interface{}{
				"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": "10.0.0.0/8",
			}},
		},
		"condition values contain non-string": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": []interface{}{map[string]interface{}{
				"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []interface{}{float64(10)},
			}},
		},
		"condition values contain empty string": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": []interface{}{map[string]interface{}{
				"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []interface{}{""},
			}},
		},
		"condition values empty list": {
			"EgressProxyRuleId": "epr-1", "EgressProxyRuleName": "rule-a", "Priority": float64(1), "Action": "Allow",
			"Conditions": []interface{}{map[string]interface{}{
				"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []interface{}{},
			}},
		},
	}
	for name, rule := range malformed {
		t.Run(name, func(t *testing.T) {
			if _, _, err := egressProxyRuleConditionsFromRule(rule); err == nil {
				t.Fatalf("malformed conditions must return an error")
			}
		})
	}
}

func TestUnitEgressProxyRuleStateFromGroupObjectConditions(t *testing.T) {
	ctx := context.Background()
	priorSet := types.SetNull(egressProxyRuleConditionObjectType)
	prior := &egressProxyRuleModel{
		Description: types.StringNull(),
		Conditions:  priorSet,
	}

	withConditions := testUnitRuleObject("PreDns",
		testUnitRuleEntry("epr-1", "rule-a", "Deny", 5, []interface{}{
			testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
		}),
	)
	state, diags := egressProxyRuleStateFromGroupObject(ctx, withConditions, prior, "epr-1")
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if state == nil {
		t.Fatalf("expected a state model")
	}
	if state.Conditions.IsNull() || len(state.Conditions.Elements()) != 1 {
		t.Fatalf("expected conditions read back from the rule group, got %v", state.Conditions)
	}
	if state.Action.ValueString() != "Deny" || state.Priority.ValueInt64() != 5 || state.Phase.ValueString() != "PreDns" {
		t.Fatalf("unexpected state mapping: action=%s priority=%d phase=%s", state.Action.ValueString(), state.Priority.ValueInt64(), state.Phase.ValueString())
	}

	withoutConditions := testUnitRuleObject("PreDns",
		testUnitRuleEntry("epr-1", "rule-a", "Allow", 1, nil),
	)
	state, diags = egressProxyRuleStateFromGroupObject(ctx, withoutConditions, prior, "epr-1")
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !state.Conditions.Equal(priorSet) {
		t.Fatalf("expected prior conditions to be kept when the response omits them, got %v", state.Conditions)
	}

	// A present but empty Conditions list is authoritative and must surface as
	// an empty set instead of keeping stale prior conditions.
	emptyConditions := testUnitRuleObject("PreDns",
		testUnitRuleEntry("epr-1", "rule-a", "Allow", 1, []interface{}{}),
	)
	state, diags = egressProxyRuleStateFromGroupObject(ctx, emptyConditions, prior, "epr-1")
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if state.Conditions.IsNull() || len(state.Conditions.Elements()) != 0 {
		t.Fatalf("expected a visible empty conditions set, got %v", state.Conditions)
	}
}

func TestUnitEgressProxyRuleExactErrorCode(t *testing.T) {
	wrapped := errs.WrapErrorf(&tea.SDKError{
		Code:       tea.String(ruleAddConditionsExistCode),
		Message:    tea.String("already exists"),
		StatusCode: tea.Int(400),
	}, errs.DefaultErrorMsg, egressProxyRuleTypeName, "UpdateEgressProxyRulesAttribute", errs.AlibabaCloudSdkGoERROR)
	if !isExactErrorCode(wrapped, ruleAddConditionsExistCode) {
		t.Fatalf("expected %s to be recognized through the wrapped error chain", ruleAddConditionsExistCode)
	}
	if isExactErrorCode(wrapped, ruleRemoveConditionsNotFoundCode) {
		t.Fatalf("different error code must not match")
	}
	if egressProxyRuleErrorCause(wrapped) == nil {
		t.Fatalf("expected cause unwrapping to reach the underlying error")
	}
}

func epgUnitRuleResourceWithClient(t *testing.T, cli *client.AliyunClient) fwresource.Resource {
	t.Helper()
	r := NewEgressProxyRuleResource()
	configurable, ok := r.(fwresource.ResourceWithConfigure)
	if !ok {
		t.Fatalf("%T does not implement resource.ResourceWithConfigure", r)
	}
	var resp fwresource.ConfigureResponse
	configurable.Configure(context.Background(), fwresource.ConfigureRequest{ProviderData: cli}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", resp.Diagnostics)
	}
	return r
}

func epgUnitRuleCreateRaw(t *testing.T, ctx context.Context, schemaResp fwresource.SchemaResponse, groupID, name, action string, priority int64) tftypes.Value {
	t.Helper()
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	condSetType, ok := objType.AttributeTypes["conditions"].(tftypes.Set)
	if !ok {
		t.Fatalf("conditions attribute type is %T, want tftypes.Set", objType.AttributeTypes["conditions"])
	}
	condObjType, ok := condSetType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("conditions element type is %T, want tftypes.Object", condSetType.ElementType)
	}
	condValuesType, ok := condObjType.AttributeTypes["condition_values"].(tftypes.Set)
	if !ok {
		t.Fatalf("condition_values attribute type is %T, want tftypes.Set", condObjType.AttributeTypes["condition_values"])
	}
	condition := tftypes.NewValue(condObjType, map[string]tftypes.Value{
		"condition_key":      tftypes.NewValue(tftypes.String, "request:SourceIp"),
		"condition_operator": tftypes.NewValue(tftypes.String, "IpAddress"),
		"condition_values": tftypes.NewValue(condValuesType, []tftypes.Value{
			tftypes.NewValue(tftypes.String, "10.0.0.0/8"),
		}),
	})
	return epgUnitObjectValue(objType, map[string]tftypes.Value{
		"id":                         tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"egress_proxy_rule_id":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"egress_proxy_rule_group_id": tftypes.NewValue(tftypes.String, groupID),
		"egress_proxy_rule_name":     tftypes.NewValue(tftypes.String, name),
		"priority":                   tftypes.NewValue(tftypes.Number, priority),
		"phase":                      tftypes.NewValue(tftypes.String, rulePhasePreDns),
		"action":                     tftypes.NewValue(tftypes.String, action),
		"conditions":                 tftypes.NewValue(condSetType, []tftypes.Value{condition}),
		"create_time":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})
}

func epgUnitRuleCallCreate(t *testing.T, ctx context.Context, r fwresource.Resource, plan tftypes.Value, schemaResp fwresource.SchemaResponse) *fwresource.CreateResponse {
	t.Helper()
	resp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: plan}}
	r.Create(ctx, fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: plan},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: plan},
	}, resp)
	return resp
}

func TestUnitEgressProxyRuleCreateDeterministicRejectionKeepsExistingRule(t *testing.T) {
	const (
		groupID  = "eprg-unit"
		ruleID   = "epr-existing"
		ruleName = "rule-unit"
	)
	existing := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	existing["CreateTime"] = float64(time.Now().Add(-time.Hour).UnixMilli())

	for _, mode := range []string{"http_400", "http_200_error_body"} {
		t.Run(mode, func(t *testing.T) {
			var (
				createCalls int32
				getCalls    int32
				deleteCalls int32
			)
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				switch r.Form.Get("Action") {
				case "CreateEgressProxyRules":
					atomic.AddInt32(&createCalls, 1)
					epgUnitRuleAssertCreateWire(t, r, groupID, ruleName)
					w.Header().Set("Content-Type", "application/json")
					if mode == "http_400" {
						w.WriteHeader(http.StatusBadRequest)
					}
					epgUnitWriteJSON(t, w, map[string]interface{}{
						"Code":    "Conflict.Priority",
						"Message": "priority already exists in this phase",
					})
				case "GetEgressProxyRuleGroupAttribute":
					atomic.AddInt32(&getCalls, 1)
					epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, existing))
				case "DeleteEgressProxyRules":
					atomic.AddInt32(&deleteCalls, 1)
					epgUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := epgUnitRuleResourceWithClient(t, cli)
			ctx := context.Background()
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
			resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("Create must fail on deterministic Conflict.Priority rejection")
			}
			if got := fmt.Sprint(resp.Diagnostics); !strings.Contains(got, "Conflict.Priority") {
				t.Fatalf("Create diagnostics = %s, want the original Conflict.Priority error", got)
			}
			var state egressProxyRuleModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("decode state: %v", diags)
			}
			if state.Id.ValueString() == ruleID || state.EgressProxyRuleId.ValueString() == ruleID {
				t.Fatalf("Create claimed the pre-existing rule %s into state", ruleID)
			}
			if got := atomic.LoadInt32(&deleteCalls); got != 0 {
				t.Fatalf("DeleteEgressProxyRules calls = %d, want 0: a rejection must not delete the existing rule", got)
			}
			if got := atomic.LoadInt32(&createCalls); got != 1 {
				t.Fatalf("CreateEgressProxyRules calls = %d, want 1", got)
			}
			if got := atomic.LoadInt32(&getCalls); got != 1 {
				t.Fatalf("GetEgressProxyRuleGroupAttribute calls = %d, want 1 (pre-create snapshot only): a deterministic rejection must not reconcile", got)
			}
			t.Logf("EPG_WIRE_EVIDENCE create_rejected_%s existing=%s createCalls=%d getCalls=%d", mode, ruleID, createCalls, getCalls)
		})
	}
}

func TestUnitEgressProxyRuleCreateUncertainDoesNotClaimExistingRule(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-existing"
		ruleName = "rule-unit"
	)
	existing := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	existing["CreateTime"] = float64(time.Now().Add(-time.Hour).UnixMilli())
	var (
		createCalls int32
		getCalls    int32
		deleteCalls int32
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			atomic.AddInt32(&createCalls, 1)
			epgUnitRuleAssertCreateWire(t, r, groupID, ruleName)
			epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{}})
		case "GetEgressProxyRuleGroupAttribute":
			atomic.AddInt32(&getCalls, 1)
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, existing))
		case "DeleteEgressProxyRules":
			atomic.AddInt32(&deleteCalls, 1)
			epgUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	if !resp.Diagnostics.HasError() {
		t.Fatalf("Create must fail when an uncertain write matches only a pre-existing rule")
	}
	var state egressProxyRuleModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if state.Id.ValueString() == ruleID || state.EgressProxyRuleId.ValueString() == ruleID {
		t.Fatalf("uncertain Create claimed the pre-existing rule %s into state", ruleID)
	}
	if got := atomic.LoadInt32(&deleteCalls); got != 0 {
		t.Fatalf("DeleteEgressProxyRules calls = %d, want 0: the existing rule must not be deleted", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 2 {
		t.Fatalf("CreateEgressProxyRules calls = %d, want 2 (original + idempotent replay)", got)
	}
	if got := atomic.LoadInt32(&getCalls); got == 0 {
		t.Fatalf("Create did not reconcile the uncertain result through GetEgressProxyRuleGroupAttribute")
	}
	t.Logf("EPG_WIRE_EVIDENCE uncertain_create_existing_not_claimed existing=%s createCalls=%d getCalls=%d", ruleID, createCalls, getCalls)
}

func TestUnitEgressProxyRuleCreateUncertainClaimsNewRule(t *testing.T) {
	const (
		groupID   = "eprg-test"
		newRuleID = "epr-created"
		ruleName  = "rule-unit"
	)
	created := testUnitRuleEntry(newRuleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	created["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
	var (
		createCalls int32
		getCalls    int32
		deleteCalls int32
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			atomic.AddInt32(&createCalls, 1)
			epgUnitRuleAssertCreateWire(t, r, groupID, ruleName)
			epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{}})
		case "GetEgressProxyRuleGroupAttribute":
			call := atomic.AddInt32(&getCalls, 1)
			if call == 1 {
				// Pre-create snapshot: the new rule does not exist yet.
				epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
				return
			}
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, created))
		case "DeleteEgressProxyRules":
			atomic.AddInt32(&deleteCalls, 1)
			epgUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	var state egressProxyRuleModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	wantID := groupID + ":" + newRuleID
	if state.Id.ValueString() != wantID || state.EgressProxyRuleId.ValueString() != newRuleID {
		t.Fatalf("state identity = (%q,%q), want (%q,%q)", state.Id.ValueString(), state.EgressProxyRuleId.ValueString(), wantID, newRuleID)
	}
	if state.EgressProxyRuleGroupId.ValueString() != groupID {
		t.Fatalf("state group id = %q, want %q", state.EgressProxyRuleGroupId.ValueString(), groupID)
	}
	if got := atomic.LoadInt32(&deleteCalls); got != 0 {
		t.Fatalf("DeleteEgressProxyRules calls = %d, want 0", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 2 {
		t.Fatalf("CreateEgressProxyRules calls = %d, want 2 (original + idempotent replay)", got)
	}
	if got := atomic.LoadInt32(&getCalls); got == 0 {
		t.Fatalf("Create did not reconcile the uncertain result through GetEgressProxyRuleGroupAttribute")
	}
	t.Logf("EPG_WIRE_EVIDENCE uncertain_create_claimed created=%s createCalls=%d getCalls=%d", newRuleID, createCalls, getCalls)
}

func epgUnitFormContains(r *http.Request, needle string) bool {
	for key, values := range r.Form {
		if strings.Contains(key, needle) {
			return true
		}
		for _, value := range values {
			if strings.Contains(value, needle) {
				return true
			}
		}
	}
	return false
}

func epgUnitRuleRawWithConditions(t *testing.T, ctx context.Context, schemaResp fwresource.SchemaResponse, groupID, name, description, action string, priority int64, values ...string) tftypes.Value {
	t.Helper()
	return epgUnitRuleRawWithTimeout(t, ctx, schemaResp, groupID, name, description, action, priority, "", "", values...)
}

func epgUnitRuleRawWithTimeout(t *testing.T, ctx context.Context, schemaResp fwresource.SchemaResponse, groupID, name, description, action string, priority int64, createTimeout, deleteTimeout string, values ...string) tftypes.Value {
	t.Helper()
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	condSetType, ok := objType.AttributeTypes["conditions"].(tftypes.Set)
	if !ok {
		t.Fatalf("conditions attribute type is %T, want tftypes.Set", objType.AttributeTypes["conditions"])
	}
	condObjType, ok := condSetType.ElementType.(tftypes.Object)
	if !ok {
		t.Fatalf("conditions element type is %T, want tftypes.Object", condSetType.ElementType)
	}
	condValuesType, ok := condObjType.AttributeTypes["condition_values"].(tftypes.Set)
	if !ok {
		t.Fatalf("condition_values attribute type is %T, want tftypes.Set", condObjType.AttributeTypes["condition_values"])
	}
	rawValues := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		rawValues = append(rawValues, tftypes.NewValue(tftypes.String, value))
	}
	condition := tftypes.NewValue(condObjType, map[string]tftypes.Value{
		"condition_key":      tftypes.NewValue(tftypes.String, "request:SourceIp"),
		"condition_operator": tftypes.NewValue(tftypes.String, "IpAddress"),
		"condition_values":   tftypes.NewValue(condValuesType, rawValues),
	})
	overrides := map[string]tftypes.Value{
		"id":                         tftypes.NewValue(tftypes.String, "epr-unit"),
		"egress_proxy_rule_id":       tftypes.NewValue(tftypes.String, "epr-unit"),
		"egress_proxy_rule_group_id": tftypes.NewValue(tftypes.String, groupID),
		"egress_proxy_rule_name":     tftypes.NewValue(tftypes.String, name),
		"description":                tftypes.NewValue(tftypes.String, description),
		"priority":                   tftypes.NewValue(tftypes.Number, priority),
		"phase":                      tftypes.NewValue(tftypes.String, rulePhasePreDns),
		"action":                     tftypes.NewValue(tftypes.String, action),
		"conditions":                 tftypes.NewValue(condSetType, []tftypes.Value{condition}),
		"create_time":                tftypes.NewValue(tftypes.String, "2026-01-01T00:00:00Z"),
	}
	if createTimeout != "" || deleteTimeout != "" {
		if timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object); ok {
			timeoutsAttrs := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
			for key, attrType := range timeoutsType.AttributeTypes {
				timeoutsAttrs[key] = tftypes.NewValue(attrType, nil)
			}
			if createTimeout != "" {
				timeoutsAttrs["create"] = tftypes.NewValue(tftypes.String, createTimeout)
			}
			if deleteTimeout != "" {
				timeoutsAttrs["delete"] = tftypes.NewValue(tftypes.String, deleteTimeout)
			}
			overrides["timeouts"] = tftypes.NewValue(timeoutsType, timeoutsAttrs)
		}
	}
	return epgUnitObjectValue(objType, overrides)
}

func TestUnitEgressProxyRuleUpdateConditionConvergence(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-unit"
		ruleName = "rule-unit"
	)
	ctx := context.Background()
	var (
		remoteValues = []string{"10.0.0.0/8"}
		targetValues = []string{"192.168.0.0/16"}
		removeCalls  int32
		addCalls     int32
		baseCalls    int32
	)
	currentRule := func() map[string]interface{} {
		entry := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, nil)
		entry["Description"] = "desc"
		entry["CreateTime"] = "2026-01-01T00:00:00Z"
		if len(remoteValues) == 0 {
			entry["Conditions"] = []interface{}{}
		} else {
			entry["Conditions"] = []interface{}{
				testUnitRuleCondition("request:SourceIp", "IpAddress", remoteValues...),
			}
		}
		return entry
	}
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "GetEgressProxyRuleGroupAttribute":
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, currentRule()))
		case "UpdateEgressProxyRulesAttribute":
			hasRemove := epgUnitFormContains(r, "RemoveConditions")
			hasAdd := epgUnitFormContains(r, "AddConditions")
			if hasRemove {
				atomic.AddInt32(&removeCalls, 1)
			}
			if hasAdd {
				if atomic.AddInt32(&addCalls, 1) == 1 {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					epgUnitWriteJSON(t, w, map[string]interface{}{
						"Code":           ruleAddConditionsExistCode,
						"Message":        "condition already exists",
						"ConditionDelta": "atomic rejection leaves the rule unchanged",
					})
					return
				}
				if hasRemove {
					remoteValues = []string{}
				}
				remoteValues = append([]string(nil), targetValues...)
			} else if hasRemove {
				remoteValues = []string{}
			} else {
				atomic.AddInt32(&baseCalls, 1)
			}
			epgUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	stateRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, "10.0.0.0/8")
	planRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, targetValues...)
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
	}
	if got := atomic.LoadInt32(&removeCalls); got != 2 {
		t.Fatalf("RemoveConditions requests = %d, want 2 (first combined update rejected atomically)", got)
	}
	if got := atomic.LoadInt32(&addCalls); got != 2 {
		t.Fatalf("AddConditions requests = %d, want 2 (first rejected with %s, readback retry succeeded)", got, ruleAddConditionsExistCode)
	}
	var state egressProxyRuleModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if len(state.Conditions.Elements()) != 1 {
		t.Fatalf("state conditions count = %d, want 1", len(state.Conditions.Elements()))
	}
	var models []egressProxyRuleConditionModel
	if diags := state.Conditions.ElementsAs(ctx, &models, false); diags.HasError() {
		t.Fatalf("decode conditions: %v", diags)
	}
	if got := models[0].ConditionValues.Elements(); len(got) != 1 {
		t.Fatalf("state condition values = %v, want one target value", got)
	}
	t.Logf("EPG_WIRE_EVIDENCE update_condition_retry baseCalls=%d removeCalls=%d addCalls=%d", baseCalls, removeCalls, addCalls)
}

func TestUnitEgressProxyRuleDeleteUncertainPath(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-unit"
		ruleName = "rule-unit"
	)
	rule := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	rule["CreateTime"] = "2026-01-01T00:00:00Z"

	for _, mode := range []string{"uncertain_500_absent", "explicit_400_error", "group_not_found"} {
		t.Run(mode, func(t *testing.T) {
			var (
				deleteCalls int32
				getCalls    int32
			)
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				switch r.Form.Get("Action") {
				case "GetEgressProxyRuleGroupAttribute":
					call := atomic.AddInt32(&getCalls, 1)
					if mode == "group_not_found" {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusNotFound)
						epgUnitWriteJSON(t, w, map[string]interface{}{
							"Code":    ruleGroupNotFoundCode,
							"Message": "rule group not found",
						})
						return
					}
					if mode == "uncertain_500_absent" && call > 1 {
						epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
						return
					}
					epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, rule))
				case "DeleteEgressProxyRules":
					atomic.AddInt32(&deleteCalls, 1)
					w.Header().Set("Content-Type", "application/json")
					if mode == "explicit_400_error" {
						w.WriteHeader(http.StatusBadRequest)
						epgUnitWriteJSON(t, w, map[string]interface{}{
							"Code":    "IllegalParam.RuleId",
							"Message": "illegal rule id",
						})
						return
					}
					w.WriteHeader(http.StatusInternalServerError)
					epgUnitWriteJSON(t, w, map[string]interface{}{"Code": "InternalError", "Message": "internal error"})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := epgUnitRuleResourceWithClient(t, cli)
			ctx := context.Background()
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			stateRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, "10.0.0.0/8")
			resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
			r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}, resp)
			switch mode {
			case "uncertain_500_absent":
				if resp.Diagnostics.HasError() {
					t.Fatalf("Delete diagnostics: %v", resp.Diagnostics)
				}
				if got := atomic.LoadInt32(&deleteCalls); got == 0 {
					t.Fatal("DeleteEgressProxyRules was not called")
				}
				if got := atomic.LoadInt32(&getCalls); got < 2 {
					t.Fatalf("Get calls = %d, want at least 2 (pre-check + existence waiter)", got)
				}
			case "explicit_400_error":
				if !resp.Diagnostics.HasError() {
					t.Fatal("Delete must fail on an explicit rejection")
				}
				if got := fmt.Sprint(resp.Diagnostics); !strings.Contains(got, "IllegalParam.RuleId") {
					t.Fatalf("Delete diagnostics = %s, want the original rejection", got)
				}
				if got := atomic.LoadInt32(&getCalls); got != 1 {
					t.Fatalf("Get calls = %d, want 1 (no existence waiter after explicit rejection)", got)
				}
				if got := atomic.LoadInt32(&deleteCalls); got != 1 {
					t.Fatalf("Delete calls = %d, want 1", got)
				}
			case "group_not_found":
				if resp.Diagnostics.HasError() {
					t.Fatalf("Delete diagnostics: %v", resp.Diagnostics)
				}
				if !resp.State.Raw.IsNull() {
					t.Fatal("Delete must remove the resource from state when the rule group no longer exists")
				}
				if got := atomic.LoadInt32(&deleteCalls); got != 0 {
					t.Fatalf("DeleteEgressProxyRules calls = %d, want 0 when the rule group is gone", got)
				}
			}
			t.Logf("EPG_WIRE_EVIDENCE delete_%s deleteCalls=%d getCalls=%d", mode, deleteCalls, getCalls)
		})
	}
}

func epgUnitRuleAssertCreateWire(t *testing.T, r *http.Request, groupID, ruleName string) {
	t.Helper()
	if got := r.Form.Get("EgressProxyRuleGroupId"); got != groupID {
		t.Errorf("Create EgressProxyRuleGroupId = %q, want %q", got, groupID)
	}
	if r.Form.Get("ClientToken") == "" {
		t.Errorf("Create request must carry a ClientToken")
	}
	if !epgUnitFormContains(r, ruleName) {
		t.Errorf("Create request does not carry the rule name %q", ruleName)
	}
	if !epgUnitFormContains(r, "request:SourceIp") {
		t.Errorf("Create request does not carry the condition key")
	}
}

func tooManyConditions(count int) []egressProxyRuleConditionModel {
	models := make([]egressProxyRuleConditionModel, 0, count)
	for i := 0; i < count; i++ {
		models = append(models, egressProxyRuleConditionModel{
			ConditionKey:      types.StringValue("request:Http:Header/X-Test-" + fmt.Sprint(i)),
			ConditionOperator: types.StringValue("StringEquals"),
			ConditionValues:   types.SetValueMust(types.StringType, []attr.Value{types.StringValue("v")}),
		})
	}
	return models
}

func TestUnitEgressProxyRuleConditionsRequestValidation(t *testing.T) {
	ctx := context.Background()
	stringSet := func(values ...string) types.Set {
		items := make([]attr.Value, 0, len(values))
		for _, value := range values {
			items = append(items, types.StringValue(value))
		}
		return types.SetValueMust(types.StringType, items)
	}
	build := func(t *testing.T, models []egressProxyRuleConditionModel) types.Set {
		t.Helper()
		set, diags := types.SetValueFrom(ctx, egressProxyRuleConditionObjectType, models)
		if diags.HasError() {
			t.Fatalf("build conditions set: %v", diags)
		}
		return set
	}
	valid := egressProxyRuleConditionModel{
		ConditionKey:      types.StringValue("request:SourceIp"),
		ConditionOperator: types.StringValue("IpAddress"),
		ConditionValues:   stringSet("10.0.0.0/8"),
	}
	cases := []struct {
		name    string
		models  []egressProxyRuleConditionModel
		wantErr bool
	}{
		{name: "valid condition", models: []egressProxyRuleConditionModel{valid}, wantErr: false},
		{name: "empty conditions", models: nil, wantErr: true},
		{
			name: "empty condition values",
			models: []egressProxyRuleConditionModel{{
				ConditionKey:      types.StringValue("request:SourceIp"),
				ConditionOperator: types.StringValue("IpAddress"),
				ConditionValues:   stringSet(),
			}},
			wantErr: true,
		},
		{
			name: "missing condition key",
			models: []egressProxyRuleConditionModel{{
				ConditionKey:      types.StringValue(""),
				ConditionOperator: types.StringValue("IpAddress"),
				ConditionValues:   stringSet("10.0.0.0/8"),
			}},
			wantErr: true,
		},
		{
			name: "duplicate key and operator",
			models: []egressProxyRuleConditionModel{valid, {
				ConditionKey:      types.StringValue("request:SourceIp"),
				ConditionOperator: types.StringValue("IpAddress"),
				ConditionValues:   stringSet("192.168.0.0/16"),
			}},
			wantErr: true,
		},
		{name: "more than 20 conditions", models: tooManyConditions(21), wantErr: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			set := build(t, tt.models)
			_, err := egressProxyRuleConditionsRequest(ctx, set)
			if (err != nil) != tt.wantErr {
				t.Fatalf("egressProxyRuleConditionsRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUnitEgressProxyRuleUpdateConditionFailures(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-unit"
		ruleName = "rule-unit"
	)
	ctx := context.Background()
	for _, mode := range []string{"remove_not_found_tolerated", "add_never_converges"} {
		t.Run(mode, func(t *testing.T) {
			remoteValues := []string{"10.0.0.0/8"}
			targetValues := []string{"192.168.0.0/16"}
			var (
				removeCalls int32
				addCalls    int32
			)
			currentRule := func() map[string]interface{} {
				entry := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, nil)
				entry["Description"] = "desc"
				entry["CreateTime"] = "2026-01-01T00:00:00Z"
				if len(remoteValues) == 0 {
					entry["Conditions"] = []interface{}{}
				} else {
					entry["Conditions"] = []interface{}{
						testUnitRuleCondition("request:SourceIp", "IpAddress", remoteValues...),
					}
				}
				return entry
			}
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				switch r.Form.Get("Action") {
				case "GetEgressProxyRuleGroupAttribute":
					epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, currentRule()))
				case "UpdateEgressProxyRulesAttribute":
					hasRemove := epgUnitFormContains(r, "RemoveConditions")
					hasAdd := epgUnitFormContains(r, "AddConditions")
					if hasRemove {
						atomic.AddInt32(&removeCalls, 1)
						if mode == "remove_not_found_tolerated" {
							remoteValues = []string{}
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(http.StatusNotFound)
							epgUnitWriteJSON(t, w, map[string]interface{}{
								"Code":    ruleRemoveConditionsNotFoundCode,
								"Message": "condition not found",
							})
							return
						}
					}
					if hasAdd {
						atomic.AddInt32(&addCalls, 1)
						if mode == "add_never_converges" {
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(http.StatusBadRequest)
							epgUnitWriteJSON(t, w, map[string]interface{}{
								"Code":    ruleAddConditionsExistCode,
								"Message": "condition already exists",
							})
							return
						}
						if hasRemove {
							remoteValues = []string{}
						}
						remoteValues = append([]string(nil), targetValues...)
					}
					epgUnitWriteJSON(t, w, map[string]interface{}{})
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := epgUnitRuleResourceWithClient(t, cli)
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			stateRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, "10.0.0.0/8")
			planRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, targetValues...)
			resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
			r.Update(ctx, fwresource.UpdateRequest{
				Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
				State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
			}, resp)
			if mode == "remove_not_found_tolerated" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("Update diagnostics: %v", resp.Diagnostics)
				}
				if got := atomic.LoadInt32(&removeCalls); got != 1 {
					t.Fatalf("RemoveConditions calls = %d, want 1", got)
				}
				t.Logf("EPG_WIRE_EVIDENCE update_remove_not_found_tolerated removeCalls=%d", removeCalls)
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatal("Update must fail when the conditions never converge")
			}
			if got := fmt.Sprint(resp.Diagnostics); !strings.Contains(got, "did not converge") {
				t.Fatalf("Update diagnostics = %s, want a non-convergence error", got)
			}
			if got := atomic.LoadInt32(&addCalls); got != 4 {
				t.Fatalf("AddConditions calls = %d, want 4 bounded rounds", got)
			}
			t.Logf("EPG_WIRE_EVIDENCE update_add_never_converges removeCalls=%d addCalls=%d", removeCalls, addCalls)
		})
	}
}

func TestUnitEgressProxyRuleFindMatchingIdExcludesPreExistingBaseline(t *testing.T) {
	start := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	conditions := []map[string]interface{}{
		{"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []string{"10.0.0.0/8"}},
	}
	conditionsRaw := []interface{}{testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8")}
	sameSecondRule := testUnitRuleEntry("epr-existing", "rule-a", "Allow", 10, conditionsRaw)
	sameSecondRule["CreateTime"] = float64(start.UnixMilli())
	object := testUnitRuleObject(rulePhasePreDns, sameSecondRule)

	if got, err := egressProxyRuleFindMatchingId(object, rulePhasePreDns, 10, "rule-a", "Allow", conditions, map[string]struct{}{"epr-existing": {}}, start); err != nil || got != "" {
		t.Fatalf("rule present in the pre-create baseline must not be claimed even in the same second, got %q err=%v", got, err)
	}
	if got, err := egressProxyRuleFindMatchingId(object, rulePhasePreDns, 10, "rule-a", "Allow", conditions, map[string]struct{}{}, start); err != nil || got != "epr-existing" {
		t.Fatalf("rule absent from the baseline and created at/after the call should match, got %q err=%v", got, err)
	}
}

func TestUnitEgressProxyRuleCreateDoesNotClaimSameSecondPreExistingRule(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-existing"
		ruleName = "rule-unit"
	)
	existing := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	var (
		createCalls int32
		getCalls    int32
		deleteCalls int32
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			atomic.AddInt32(&createCalls, 1)
		case "GetEgressProxyRuleGroupAttribute":
			atomic.AddInt32(&getCalls, 1)
			// The pre-existing rule's timestamp is never older than the create
			// call, so only the pre-create snapshot can exclude it.
			existing["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, existing))
			return
		case "DeleteEgressProxyRules":
			atomic.AddInt32(&deleteCalls, 1)
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{}})
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must not claim a pre-existing rule present in the pre-create snapshot")
	}
	var state egressProxyRuleModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if state.Id.ValueString() == ruleID || state.EgressProxyRuleId.ValueString() == ruleID {
		t.Fatalf("uncertain Create claimed the baseline rule %s into state", ruleID)
	}
	if got := atomic.LoadInt32(&deleteCalls); got != 0 {
		t.Fatalf("DeleteEgressProxyRules calls = %d, want 0", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 2 {
		t.Fatalf("CreateEgressProxyRules calls = %d, want 2 (original + idempotent replay)", got)
	}
	if got := atomic.LoadInt32(&getCalls); got < 2 {
		t.Fatalf("Get calls = %d, want at least 2 (snapshot + reconcile)", got)
	}
}

func TestUnitEgressProxyRuleCreateReconcilePropagatesErrors(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleName = "rule-unit"
	)
	for _, mode := range []string{"get_permission_denied", "malformed_rules", "malformed_conditions"} {
		t.Run(mode, func(t *testing.T) {
			var getCalls int32
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				switch r.Form.Get("Action") {
				case "CreateEgressProxyRules":
					epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{}})
				case "GetEgressProxyRuleGroupAttribute":
					call := atomic.AddInt32(&getCalls, 1)
					if call == 1 {
						epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if mode == "get_permission_denied" {
						w.WriteHeader(http.StatusForbidden)
						epgUnitWriteJSON(t, w, map[string]interface{}{"Code": "AccessDenied", "Message": "permission denied"})
						return
					}
					if mode == "malformed_conditions" {
						badRule := testUnitRuleEntry("epr-new", ruleName, "Allow", 10, nil)
						badRule["Conditions"] = "unexpected"
						epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, badRule))
						return
					}
					epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{rulePhasePreDns: map[string]interface{}{"bad": true}}})
				case "DeleteEgressProxyRules":
					t.Errorf("unexpected DeleteEgressProxyRules call")
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := epgUnitRuleResourceWithClient(t, cli)
			ctx := context.Background()
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
			resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Create must fail when reconciling cannot read or parse the rule group")
			}
			got := fmt.Sprint(resp.Diagnostics)
			if mode == "get_permission_denied" && !strings.Contains(got, "AccessDenied") {
				t.Fatalf("Create diagnostics = %s, want the AccessDenied error propagated", got)
			}
			if mode == "malformed_rules" && !strings.Contains(got, "EgressProxyRules.PreDns") {
				t.Fatalf("Create diagnostics = %s, want the malformed rules error propagated", got)
			}
			if mode == "malformed_conditions" && !strings.Contains(got, "Conditions") {
				t.Fatalf("Create diagnostics = %s, want the malformed conditions error propagated", got)
			}
		})
	}
}

func TestUnitEgressProxyRuleStateFromGroupObjectRejectsMalformedConditions(t *testing.T) {
	ctx := context.Background()
	prior := &egressProxyRuleModel{
		Description: types.StringNull(),
		Conditions:  types.SetNull(egressProxyRuleConditionObjectType),
	}
	cases := map[string]interface{}{
		"conditions not a list":   "unexpected",
		"condition not an object": []interface{}{"invalid"},
		"condition values wrong type": []interface{}{map[string]interface{}{
			"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": "10.0.0.0/8",
		}},
		"condition values contain non-string": []interface{}{map[string]interface{}{
			"ConditionKey": "request:SourceIp", "ConditionOperator": "IpAddress", "ConditionValues": []interface{}{float64(1)},
		}},
	}
	for name, rawConditions := range cases {
		t.Run(name, func(t *testing.T) {
			rule := testUnitRuleEntry("epr-1", "rule-a", "Allow", 10, nil)
			rule["Conditions"] = rawConditions
			state, diags := egressProxyRuleStateFromGroupObject(ctx, testUnitRuleObject(rulePhasePreDns, rule), prior, "epr-1")
			if !diags.HasError() {
				t.Fatal("malformed conditions must produce an error diagnostic instead of falling back to prior state")
			}
			if state != nil {
				t.Fatalf("malformed conditions must not produce a state model, got %+v", state)
			}
		})
	}
}

func TestUnitEgressProxyRuleReadAndUpdateRejectMalformedConditions(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-unit"
		ruleName = "rule-unit"
	)
	ctx := context.Background()
	rule := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, nil)
	rule["Description"] = "desc"
	rule["CreateTime"] = float64(time.Now().UnixMilli())
	rule["Conditions"] = "unexpected"
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "GetEgressProxyRuleGroupAttribute":
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, rule))
		case "UpdateEgressProxyRulesAttribute":
			epgUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	stateRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, "10.0.0.0/8")

	readResp := &fwresource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Read(ctx, fwresource.ReadRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}, readResp)
	if !readResp.Diagnostics.HasError() {
		t.Fatal("Read must fail on malformed Conditions instead of keeping prior state")
	}
	if got := fmt.Sprint(readResp.Diagnostics); !strings.Contains(got, "Conditions") {
		t.Fatalf("Read diagnostics = %s, want a Conditions parse error", got)
	}

	planRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, "10.0.0.0/8")
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
	}, updateResp)
	if !updateResp.Diagnostics.HasError() {
		t.Fatal("Update must fail on malformed Conditions instead of falling back to prior state")
	}
	if got := fmt.Sprint(updateResp.Diagnostics); !strings.Contains(got, "Conditions") {
		t.Fatalf("Update diagnostics = %s, want a Conditions parse error", got)
	}
}

func TestUnitEgressProxyRuleFindProxyRuleSelectsByIDAndDistinguishesAbsence(t *testing.T) {
	ctx := context.Background()
	conditionsRaw := []interface{}{testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8")}
	ruleA := testUnitRuleEntry("epr-a", "rule-a", "Allow", 1, conditionsRaw)
	ruleA["Description"] = "desc-a"
	ruleB := testUnitRuleEntry("epr-b", "rule-b", "Deny", 2, conditionsRaw)
	ruleB["Description"] = "desc-b"
	object := testUnitRuleObject(rulePhasePreDns, ruleA, ruleB)

	rule, phase, found, err := findProxyRule(object, "epr-b")
	if err != nil || !found || phase != rulePhasePreDns || objectString(rule, "EgressProxyRuleName") != "rule-b" {
		t.Fatalf("findProxyRule(epr-b) = found=%v phase=%q name=%q err=%v, want rule-b in PreDns", found, phase, objectString(rule, "EgressProxyRuleName"), err)
	}
	prior := &egressProxyRuleModel{Description: types.StringNull(), Conditions: types.SetNull(egressProxyRuleConditionObjectType)}
	state, diags := egressProxyRuleStateFromGroupObject(ctx, object, prior, "epr-b")
	if diags.HasError() || state == nil {
		t.Fatalf("state mapping for rule B failed: state=%v diags=%v", state, diags)
	}
	if state.EgressProxyRuleName.ValueString() != "rule-b" || state.Action.ValueString() != "Deny" || state.Priority.ValueInt64() != 2 || state.Description.ValueString() != "desc-b" {
		t.Fatalf("state mapping selected the wrong rule: %+v", state)
	}

	if _, _, found, err := findProxyRule(object, "epr-c"); err != nil || found {
		t.Fatalf("absent target rule must be reported as not found, got found=%v err=%v", found, err)
	}
	if state, diags := egressProxyRuleStateFromGroupObject(ctx, object, prior, "epr-c"); diags.HasError() || state != nil {
		t.Fatalf("absent target rule must map to nil state without error, got state=%v diags=%v", state, diags)
	}

	afterDeleteB := testUnitRuleObject(rulePhasePreDns, ruleA)
	if _, _, found, err := findProxyRule(afterDeleteB, "epr-b"); err != nil || found {
		t.Fatalf("deleted rule B must not be found, got found=%v err=%v", found, err)
	}
	if rule, _, found, err := findProxyRule(afterDeleteB, "epr-a"); err != nil || !found || objectString(rule, "EgressProxyRuleName") != "rule-a" {
		t.Fatalf("remaining rule A must stay readable after deleting B, got found=%v name=%q err=%v", found, objectString(rule, "EgressProxyRuleName"), err)
	}
}

func TestUnitEgressProxyRuleDeleteRespectsSingleDeadline(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-unit"
		ruleName = "rule-unit"
	)
	rule := testUnitRuleEntry(ruleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	rule["Description"] = "desc"
	rule["CreateTime"] = float64(time.Now().UnixMilli())
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "GetEgressProxyRuleGroupAttribute":
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, rule))
		case "DeleteEgressProxyRules":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			epgUnitWriteJSON(t, w, map[string]interface{}{"Code": "InternalError", "Message": "internal error"})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	stateRaw := epgUnitRuleRawWithTimeout(t, ctx, schemaResp, groupID, ruleName, "desc", "Allow", 10, "", "1s", "10.0.0.0/8")
	resp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	start := time.Now()
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}, resp)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Delete must report the unresolved uncertain deletion when the operation deadline is reached")
	}
	if elapsed > 8*time.Second {
		t.Fatalf("Delete waited %s for a 1s delete timeout; extra lifecycle budget is not allowed", elapsed)
	}
}

func TestUnitEgressProxyRuleCreateRespectsSingleDeadline(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleName = "rule-unit"
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{}})
		case "GetEgressProxyRuleGroupAttribute":
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
		case "DeleteEgressProxyRules":
			t.Errorf("unexpected DeleteEgressProxyRules call")
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	// Set a short create timeout through the plan's timeouts block.
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	condSetType := objType.AttributeTypes["conditions"].(tftypes.Set)
	condObjType := condSetType.ElementType.(tftypes.Object)
	condValuesType := condObjType.AttributeTypes["condition_values"].(tftypes.Set)
	condition := tftypes.NewValue(condObjType, map[string]tftypes.Value{
		"condition_key":      tftypes.NewValue(tftypes.String, "request:SourceIp"),
		"condition_operator": tftypes.NewValue(tftypes.String, "IpAddress"),
		"condition_values":   tftypes.NewValue(condValuesType, []tftypes.Value{tftypes.NewValue(tftypes.String, "10.0.0.0/8")}),
	})
	overrides := map[string]tftypes.Value{
		"id":                         tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"egress_proxy_rule_id":       tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"egress_proxy_rule_group_id": tftypes.NewValue(tftypes.String, groupID),
		"egress_proxy_rule_name":     tftypes.NewValue(tftypes.String, ruleName),
		"priority":                   tftypes.NewValue(tftypes.Number, int64(10)),
		"phase":                      tftypes.NewValue(tftypes.String, rulePhasePreDns),
		"action":                     tftypes.NewValue(tftypes.String, "Allow"),
		"conditions":                 tftypes.NewValue(condSetType, []tftypes.Value{condition}),
		"create_time":                tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	}
	if timeoutsType, ok := objType.AttributeTypes["timeouts"].(tftypes.Object); ok {
		timeoutsAttrs := make(map[string]tftypes.Value, len(timeoutsType.AttributeTypes))
		for key, attrType := range timeoutsType.AttributeTypes {
			timeoutsAttrs[key] = tftypes.NewValue(attrType, nil)
		}
		timeoutsAttrs["create"] = tftypes.NewValue(tftypes.String, "1s")
		overrides["timeouts"] = tftypes.NewValue(timeoutsType, timeoutsAttrs)
	}
	plan = epgUnitObjectValue(objType, overrides)
	start := time.Now()
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	elapsed := time.Since(start)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must report the unresolved uncertain outcome when the operation deadline is reached")
	}
	if elapsed > 8*time.Second {
		t.Fatalf("Create waited %s for a 1s create timeout; extra lifecycle budget is not allowed", elapsed)
	}
}

func TestUnitEgressProxyRuleCreateRecoversIDViaIdempotentReplay(t *testing.T) {
	const (
		groupID   = "eprg-test"
		newRuleID = "epr-replayed"
		ruleName  = "rule-unit"
	)
	created := testUnitRuleEntry(newRuleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	created["Description"] = "desc"
	created["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
	var (
		createCalls int32
		getCalls    int32
		deleteCalls int32
		tokenMu     sync.Mutex
		tokens      []string
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			call := atomic.AddInt32(&createCalls, 1)
			tokenMu.Lock()
			tokens = append(tokens, r.Form.Get("ClientToken"))
			tokenMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if call == 1 {
				// Reach the service but return an undecodable body: outcome unknown.
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{not-json"))
				return
			}
			epgUnitWriteJSON(t, w, map[string]interface{}{
				"EgressProxyRules": map[string]interface{}{
					rulePhasePreDns: []interface{}{map[string]interface{}{
						"EgressProxyRuleId":   newRuleID,
						"EgressProxyRuleName": ruleName,
						"Priority":            float64(10),
						"Action":              "Allow",
					}},
				},
			})
		case "GetEgressProxyRuleGroupAttribute":
			call := atomic.AddInt32(&getCalls, 1)
			if call == 1 {
				epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
				return
			}
			if atomic.LoadInt32(&deleteCalls) > 0 {
				epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
				return
			}
			created["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, created))
		case "DeleteEgressProxyRules":
			atomic.AddInt32(&deleteCalls, 1)
			if !epgUnitFormContains(r, newRuleID) {
				t.Errorf("DeleteEgressProxyRules request does not target the recovered rule %s", newRuleID)
			}
			epgUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	tokenMu.Lock()
	gotTokens := append([]string(nil), tokens...)
	tokenMu.Unlock()
	if len(gotTokens) != 2 || gotTokens[0] == "" || gotTokens[0] != gotTokens[1] {
		t.Fatalf("idempotent replay must reuse the same ClientToken, got %v", gotTokens)
	}
	var state egressProxyRuleModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if state.Id.ValueString() != groupID+":"+newRuleID || state.EgressProxyRuleId.ValueString() != newRuleID {
		t.Fatalf("state identity = (%q,%q), want (%q,%q)", state.Id.ValueString(), state.EgressProxyRuleId.ValueString(), groupID+":"+newRuleID, newRuleID)
	}
	if got := atomic.LoadInt32(&getCalls); got < 2 {
		t.Fatalf("Get calls = %d, want at least 2 (baseline snapshot + post-create readback)", got)
	}
	deleteResp := &fwresource.DeleteResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: resp.State.Raw}}
	r.Delete(ctx, fwresource.DeleteRequest{State: tfsdk.State{Schema: schemaResp.Schema, Raw: resp.State.Raw}}, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete diagnostics: %v", deleteResp.Diagnostics)
	}
	if got := atomic.LoadInt32(&deleteCalls); got != 1 {
		t.Fatalf("DeleteEgressProxyRules calls = %d, want 1", got)
	}
}

func TestUnitEgressProxyRuleCreateReplayDeterministicRejection(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleName = "rule-unit"
	)
	var (
		createCalls int32
		getCalls    int32
		deleteCalls int32
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			call := atomic.AddInt32(&createCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			if call == 1 {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{not-json"))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			epgUnitWriteJSON(t, w, map[string]interface{}{"Code": "Conflict.Priority", "Message": "priority conflict"})
		case "GetEgressProxyRuleGroupAttribute":
			atomic.AddInt32(&getCalls, 1)
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
		case "DeleteEgressProxyRules":
			atomic.AddInt32(&deleteCalls, 1)
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Create must fail when the idempotent replay returns a deterministic rejection")
	}
	if got := fmt.Sprint(resp.Diagnostics); !strings.Contains(got, "Conflict.Priority") {
		t.Fatalf("Create diagnostics = %s, want the deterministic replay error", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 2 {
		t.Fatalf("CreateEgressProxyRules calls = %d, want 2", got)
	}
	if got := atomic.LoadInt32(&getCalls); got != 1 {
		t.Fatalf("Get calls = %d, want 1 (pre-create snapshot only after deterministic replay rejection)", got)
	}
	if got := atomic.LoadInt32(&deleteCalls); got != 0 {
		t.Fatalf("DeleteEgressProxyRules calls = %d, want 0", got)
	}
}

func TestUnitEgressProxyRuleCreateReconcileDelayedVisibility(t *testing.T) {
	const (
		groupID   = "eprg-test"
		newRuleID = "epr-delayed"
		ruleName  = "rule-unit"
	)
	created := testUnitRuleEntry(newRuleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	created["Description"] = "desc"
	created["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
	var (
		createCalls int32
		getCalls    int32
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "CreateEgressProxyRules":
			atomic.AddInt32(&createCalls, 1)
			epgUnitWriteJSON(t, w, map[string]interface{}{"EgressProxyRules": map[string]interface{}{}})
		case "GetEgressProxyRuleGroupAttribute":
			call := atomic.AddInt32(&getCalls, 1)
			// call1: baseline snapshot; call2: first reconcile poll misses;
			// call3+: the rule becomes visible and is recovered.
			if call <= 2 {
				epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
				return
			}
			created["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, created))
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
	resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
	}
	var state egressProxyRuleModel
	if diags := resp.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("decode state: %v", diags)
	}
	if state.Id.ValueString() != groupID+":"+newRuleID || state.EgressProxyRuleId.ValueString() != newRuleID {
		t.Fatalf("state identity = (%q,%q), want (%q,%q)", state.Id.ValueString(), state.EgressProxyRuleId.ValueString(), groupID+":"+newRuleID, newRuleID)
	}
	if got := atomic.LoadInt32(&getCalls); got < 3 {
		t.Fatalf("Get calls = %d, want at least 3 (baseline + missed poll + hit poll)", got)
	}
	if got := atomic.LoadInt32(&createCalls); got != 2 {
		t.Fatalf("CreateEgressProxyRules calls = %d, want 2 (original + empty replay)", got)
	}
}

func TestUnitEgressProxyRuleCreateMalformedResponseStillRecovers(t *testing.T) {
	const (
		groupID   = "eprg-test"
		newRuleID = "epr-malformed-recovered"
		ruleName  = "rule-unit"
	)
	created := testUnitRuleEntry(newRuleID, ruleName, "Allow", 10, []interface{}{
		testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
	})
	created["Description"] = "desc"
	created["CreateTime"] = float64(time.Now().UnixMilli())
	for _, mode := range []string{"initial_malformed_replay_valid", "both_malformed_reconcile"} {
		t.Run(mode, func(t *testing.T) {
			var (
				createCalls int32
				getCalls    int32
				deleteCalls int32
			)
			cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
				epgUnitForm(t, r)
				switch r.Form.Get("Action") {
				case "CreateEgressProxyRules":
					call := atomic.AddInt32(&createCalls, 1)
					w.Header().Set("Content-Type", "application/json")
					if mode == "both_malformed_reconcile" || call == 1 {
						epgUnitWriteJSON(t, w, map[string]interface{}{
							"EgressProxyRules": map[string]interface{}{rulePhasePreDns: map[string]interface{}{"bad": true}},
						})
						return
					}
					epgUnitWriteJSON(t, w, map[string]interface{}{
						"EgressProxyRules": map[string]interface{}{
							rulePhasePreDns: []interface{}{map[string]interface{}{
								"EgressProxyRuleId":   newRuleID,
								"EgressProxyRuleName": ruleName,
								"Priority":            float64(10),
								"Action":              "Allow",
							}},
						},
					})
				case "GetEgressProxyRuleGroupAttribute":
					call := atomic.AddInt32(&getCalls, 1)
					if call == 1 {
						epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns))
						return
					}
					created["CreateTime"] = float64(time.Now().Add(time.Second).UnixMilli())
					epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, created))
				case "DeleteEgressProxyRules":
					atomic.AddInt32(&deleteCalls, 1)
				default:
					t.Errorf("unexpected action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			r := epgUnitRuleResourceWithClient(t, cli)
			ctx := context.Background()
			var schemaResp fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
			if schemaResp.Diagnostics.HasError() {
				t.Fatalf("build schema: %v", schemaResp.Diagnostics)
			}
			plan := epgUnitRuleCreateRaw(t, ctx, schemaResp, groupID, ruleName, "Allow", 10)
			resp := epgUnitRuleCallCreate(t, ctx, r, plan, schemaResp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("Create diagnostics: %v", resp.Diagnostics)
			}
			var state egressProxyRuleModel
			if diags := resp.State.Get(ctx, &state); diags.HasError() {
				t.Fatalf("decode state: %v", diags)
			}
			if state.Id.ValueString() != groupID+":"+newRuleID || state.EgressProxyRuleId.ValueString() != newRuleID {
				t.Fatalf("state identity = (%q,%q), want (%q,%q)", state.Id.ValueString(), state.EgressProxyRuleId.ValueString(), groupID+":"+newRuleID, newRuleID)
			}
			if got := atomic.LoadInt32(&createCalls); got != 2 {
				t.Fatalf("CreateEgressProxyRules calls = %d, want 2 (original + replay)", got)
			}
			if got := atomic.LoadInt32(&getCalls); got < 2 {
				t.Fatalf("Get calls = %d, want at least 2 (baseline + recovery/readback)", got)
			}
			if got := atomic.LoadInt32(&deleteCalls); got != 0 {
				t.Fatalf("DeleteEgressProxyRules calls = %d, want 0", got)
			}
		})
	}
}

func TestUnitEgressProxyRuleUpdateConvergesDescriptionDrift(t *testing.T) {
	const (
		groupID  = "eprg-test"
		ruleID   = "epr-unit"
		ruleName = "rule-unit"
	)
	var (
		mu                sync.Mutex
		remoteDescription = "new-remote"
		remotePriority    = int64(4)
		descriptionSent   bool
	)
	cli := epgUnitClient(t, func(w http.ResponseWriter, r *http.Request) {
		epgUnitForm(t, r)
		switch r.Form.Get("Action") {
		case "GetEgressProxyRuleGroupAttribute":
			mu.Lock()
			entry := testUnitRuleEntry(ruleID, ruleName, "Allow", remotePriority, []interface{}{
				testUnitRuleCondition("request:SourceIp", "IpAddress", "10.0.0.0/8"),
			})
			entry["Description"] = remoteDescription
			entry["CreateTime"] = float64(time.Now().UnixMilli())
			mu.Unlock()
			epgUnitWriteJSON(t, w, testUnitRuleObject(rulePhasePreDns, entry))
		case "UpdateEgressProxyRulesAttribute":
			mu.Lock()
			if epgUnitFormContains(r, "Description") {
				descriptionSent = true
				remoteDescription = "old"
			}
			remotePriority = 5
			mu.Unlock()
			epgUnitWriteJSON(t, w, map[string]interface{}{})
		default:
			t.Errorf("unexpected action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	r := epgUnitRuleResourceWithClient(t, cli)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("build schema: %v", schemaResp.Diagnostics)
	}
	stateRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "old", "Allow", 4, "10.0.0.0/8")
	planRaw := epgUnitRuleRawWithConditions(t, ctx, schemaResp, groupID, ruleName, "old", "Allow", 5, "10.0.0.0/8")
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
	}, resp)
	mu.Lock()
	sent := descriptionSent
	mu.Unlock()
	if resp.Diagnostics.HasError() {
		t.Fatalf("Update must converge when description drifted remotely, diagnostics: %v", resp.Diagnostics)
	}
	if !sent {
		t.Fatal("Update must send the configured Description so the wait predicate is reachable")
	}
}
