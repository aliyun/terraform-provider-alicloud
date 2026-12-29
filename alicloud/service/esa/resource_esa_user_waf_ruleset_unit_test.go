package esa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	errs "github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/denverdino/aliyungo/common"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// userWafTestNullValue returns the null value of a framework attribute type.
func userWafTestNullValue(t attr.Type) attr.Value {
	switch v := t.(type) {
	case basetypes.StringType:
		return types.StringNull()
	case basetypes.Int64Type:
		return types.Int64Null()
	case basetypes.BoolType:
		return types.BoolNull()
	case basetypes.ListType:
		return types.ListNull(v.ElemType)
	case basetypes.ObjectType:
		return types.ObjectNull(v.AttrTypes)
	}
	panic("unsupported test attribute type")
}

// userWafTestObject builds an object value with every attribute present, using
// nulls for the attributes the case does not override.
func userWafTestObject(attrTypes map[string]attr.Type, overrides map[string]attr.Value) types.Object {
	values := make(map[string]attr.Value, len(attrTypes))
	for name, typ := range attrTypes {
		values[name] = userWafTestNullValue(typ)
	}
	for name, value := range overrides {
		values[name] = value
	}
	return types.ObjectValueMust(attrTypes, values)
}

func userWafTestList(t attr.Type, values ...attr.Value) types.List {
	return types.ListValueMust(t, values)
}

// userWafTestRulesFixture builds a rule that exercises every nested block of
// the rules schema.
func userWafTestRulesFixture() types.List {
	response := userWafTestObject(userWafRuleResponseAttrTypes, map[string]attr.Value{
		"id":   types.Int64Value(50000001),
		"code": types.Int64Value(403),
	})
	bypass := userWafTestObject(userWafRuleBypassAttrTypes, map[string]attr.Value{
		"skip":          types.StringValue("part"),
		"tags":          userWafTestList(types.StringType, types.StringValue("http_custom")),
		"regular_types": userWafTestList(types.StringType, types.StringValue("sqli")),
		"regular_rules": userWafTestList(types.Int64Type, types.Int64Value(100001)),
		"custom_rules":  userWafTestList(types.Int64Type, types.Int64Value(20000001)),
	})
	actions := userWafTestObject(userWafRuleActionsAttrTypes, map[string]attr.Value{
		"response": response,
		"bypass":   bypass,
	})

	criteriaLeaf := userWafTestObject(userWafRuleCriteriaLeafAttrTypes, map[string]attr.Value{
		"match_type": types.StringValue("ip.src"),
	})
	criteriaSecond := userWafTestObject(userWafRuleCriteriaSecondAttrTypes, map[string]attr.Value{
		"logic":      types.StringValue("and"),
		"match_type": types.StringValue("ip.src"),
		"criteria":   userWafTestList(types.ObjectType{AttrTypes: userWafRuleCriteriaLeafAttrTypes}, criteriaLeaf),
	})
	criteriaFirst := userWafTestObject(userWafRuleCriteriaFirstAttrTypes, map[string]attr.Value{
		"logic":      types.StringValue("and"),
		"match_type": types.StringValue("ip.src"),
		"criteria":   userWafTestList(types.ObjectType{AttrTypes: userWafRuleCriteriaSecondAttrTypes}, criteriaSecond),
	})
	characteristics := userWafTestObject(userWafRuleCharacteristicsAttrTypes, map[string]attr.Value{
		"logic":    types.StringValue("and"),
		"criteria": userWafTestList(types.ObjectType{AttrTypes: userWafRuleCriteriaFirstAttrTypes}, criteriaFirst),
	})
	responseStatus := userWafTestObject(userWafRuleResponseStatusAttrTypes, map[string]attr.Value{
		"code":  types.Int64Value(404),
		"count": types.Int64Value(10),
		"ratio": types.Int64Value(10),
	})
	threshold := userWafTestObject(userWafRuleThresholdAttrTypes, map[string]attr.Value{
		"request":                types.Int64Value(10),
		"traffic":                types.StringValue("10Gb"),
		"managed_rules_blocked":  types.Int64Value(10),
		"distinct_managed_rules": types.Int64Value(10),
		"response_status":        responseStatus,
	})
	rateLimit := userWafTestObject(userWafRuleRateLimitAttrTypes, map[string]attr.Value{
		"characteristics": characteristics,
		"threshold":       threshold,
		"interval":        types.Int64Value(10),
		"ttl":             types.Int64Value(10),
		"on_hit":          types.BoolValue(true),
	})

	period := userWafTestObject(userWafRulePeriodAttrTypes, map[string]attr.Value{
		"start": types.StringValue("2025-01-01T00:00:00Z"),
		"end":   types.StringValue("2025-01-01T01:00:00Z"),
	})
	dailyPeriod := userWafTestObject(userWafRuleDailyPeriodAttrTypes, map[string]attr.Value{
		"start": types.StringValue("00:00:00"),
		"end":   types.StringValue("01:00:00"),
	})
	weeklyPeriod := userWafTestObject(userWafRuleWeeklyPeriodAttrTypes, map[string]attr.Value{
		"days":          types.StringValue("1,3"),
		"daily_periods": userWafTestList(types.ObjectType{AttrTypes: userWafRuleDailyPeriodAttrTypes}, dailyPeriod),
	})
	timer := userWafTestObject(userWafRuleTimerAttrTypes, map[string]attr.Value{
		"scopes":         types.StringValue("periods"),
		"zone":           types.Int64Value(8),
		"periods":        userWafTestList(types.ObjectType{AttrTypes: userWafRulePeriodAttrTypes}, period),
		"weekly_periods": userWafTestList(types.ObjectType{AttrTypes: userWafRuleWeeklyPeriodAttrTypes}, weeklyPeriod),
	})

	customSign := userWafTestObject(userWafRuleCustomSignAttrTypes, map[string]attr.Value{
		"key":   types.StringValue("sign"),
		"value": types.StringValue("examplesignvalue"),
	})
	appSdk := userWafTestObject(userWafRuleAppSdkAttrTypes, map[string]attr.Value{
		"feature_abnormal":   userWafTestList(types.StringType, types.StringValue("wxbb_invalid_sign")),
		"custom_sign_status": types.StringValue("on"),
		"custom_sign":        customSign,
	})
	packageSign := userWafTestObject(userWafRuleAppPackageSignAttrTypes, map[string]attr.Value{
		"name": types.StringValue("com.example.app"),
		"sign": types.StringValue("sign"),
	})
	appPackage := userWafTestObject(userWafRuleAppPackageAttrTypes, map[string]attr.Value{
		"package_signs": userWafTestList(types.ObjectType{AttrTypes: userWafRuleAppPackageSignAttrTypes}, packageSign),
	})
	managedRule := userWafTestObject(userWafRuleManagedRuleAttrTypes, map[string]attr.Value{
		"id":     types.Int64Value(100001),
		"status": types.StringValue("on"),
		"action": types.StringValue("deny"),
	})
	managedRuleset := userWafTestObject(userWafRuleManagedRulesetsAttrTypes, map[string]attr.Value{
		"attack_type":      types.Int64Value(11),
		"number_total":     types.Int64Value(100),
		"number_enabled":   types.Int64Value(50),
		"protection_level": types.Int64Value(4),
		"action":           types.StringValue("deny"),
		"managed_rules":    userWafTestList(types.ObjectType{AttrTypes: userWafRuleManagedRuleAttrTypes}, managedRule),
	})
	securityLevel := userWafTestObject(userWafRuleSecurityLevelAttrTypes, map[string]attr.Value{
		"value": types.StringValue("high"),
	})

	rule := userWafTestObject(userWafRuleAttrTypes, map[string]attr.Value{
		"id":               types.Int64Value(20000001),
		"name":             types.StringValue("rule-name"),
		"status":           types.StringValue("on"),
		"type":             types.StringValue("http_custom"),
		"action":           types.StringValue("deny"),
		"actions":          actions,
		"managed_group_id": types.Int64Value(30000001),
		"rate_limit":       rateLimit,
		"managed_list":     types.StringValue("intelligence_crawler"),
		"timer":            timer,
		"sigchl":           userWafTestList(types.StringType, types.StringValue("sig")),
		"app_sdk":          appSdk,
		"app_package":      appPackage,
		"expression":       types.StringValue("ip.src eq 10.0.0.1"),
		"managed_rulesets": userWafTestList(types.ObjectType{AttrTypes: userWafRuleManagedRulesetsAttrTypes}, managedRuleset),
		"value":            types.StringValue("10.0.0.1"),
		"notes":            types.StringValue("example notes"),
		"security_level":   securityLevel,
	})
	return types.ListValueMust(userWafRuleObjectType, []attr.Value{rule})
}

func userWafTestJSONMap(t *testing.T, raw string) map[string]interface{} {
	t.Helper()
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("invalid JSON %q: %s", raw, err)
	}
	return decoded
}

func userWafTestJSONList(t *testing.T, raw string) []interface{} {
	t.Helper()
	var decoded []interface{}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("invalid JSON array %q: %s", raw, err)
	}
	return decoded
}

func userWafTestNested(t *testing.T, value interface{}, path ...interface{}) interface{} {
	t.Helper()
	current := value
	for _, step := range path {
		switch key := step.(type) {
		case string:
			object, ok := current.(map[string]interface{})
			if !ok {
				t.Fatalf("path %v: %T is not an object", path, current)
			}
			current = object[key]
		case int:
			list, ok := current.([]interface{})
			if !ok || key >= len(list) {
				t.Fatalf("path %v: index %d out of range", path, key)
			}
			current = list[key]
		}
	}
	return current
}

func userWafTestAssertEqual(t *testing.T, value interface{}, want interface{}) {
	t.Helper()
	switch expected := want.(type) {
	case int64:
		actual, ok := value.(float64)
		if !ok || int64(actual) != expected {
			t.Fatalf("value = %#v, want %d", value, expected)
		}
	case string:
		actual, ok := value.(string)
		if !ok || actual != expected {
			t.Fatalf("value = %#v, want %q", value, expected)
		}
	case bool:
		actual, ok := value.(bool)
		if !ok || actual != expected {
			t.Fatalf("value = %#v, want %t", value, expected)
		}
	default:
		t.Fatalf("unsupported expected type %T", want)
	}
}

func TestUnitUserWafRulesetRulesJSONEncodesNestedBlocks(t *testing.T) {
	raw, err := userWafRulesJSON(userWafTestRulesFixture())
	if err != nil {
		t.Fatalf("userWafRulesJSON: %s", err)
	}
	rules := userWafTestJSONList(t, raw)
	if len(rules) != 1 {
		t.Fatalf("rules length = %d, want 1", len(rules))
	}
	checks := []struct {
		path []interface{}
		want interface{}
	}{
		{[]interface{}{0, "Id"}, int64(20000001)},
		{[]interface{}{0, "Name"}, "rule-name"},
		{[]interface{}{0, "ManagedGroupId"}, int64(30000001)},
		{[]interface{}{0, "Actions", "Response", "Code"}, int64(403)},
		{[]interface{}{0, "Actions", "Bypass", "Skip"}, "part"},
		{[]interface{}{0, "Actions", "Bypass", "RegularRules", 0}, int64(100001)},
		{[]interface{}{0, "RateLimit", "TTL"}, int64(10)},
		{[]interface{}{0, "RateLimit", "OnHit"}, true},
		{[]interface{}{0, "RateLimit", "Characteristics", "Logic"}, "and"},
		{[]interface{}{0, "RateLimit", "Characteristics", "Criteria", 0, "Criteria", 0, "Criteria", 0, "MatchType"}, "ip.src"},
		{[]interface{}{0, "RateLimit", "Threshold", "ResponseStatus", "Ratio"}, int64(10)},
		{[]interface{}{0, "Timer", "Zone"}, int64(8)},
		{[]interface{}{0, "Timer", "Periods", 0, "Start"}, "2025-01-01T00:00:00Z"},
		{[]interface{}{0, "Timer", "WeeklyPeriods", 0, "DailyPeriods", 0, "End"}, "01:00:00"},
		{[]interface{}{0, "AppSdk", "CustomSign", "Key"}, "sign"},
		{[]interface{}{0, "AppPackage", "PackageSigns", 0, "Name"}, "com.example.app"},
		{[]interface{}{0, "ManagedRulesets", 0, "ManagedRules", 0, "Id"}, int64(100001)},
		{[]interface{}{0, "SecurityLevel", "Value"}, "high"},
		{[]interface{}{0, "Sigchl", 0}, "sig"},
	}
	for _, check := range checks {
		userWafTestAssertEqual(t, userWafTestNested(t, rules, check.path...), check.want)
	}
}

func TestUnitUserWafRulesetSharedJSONEncodesNestedMatch(t *testing.T) {
	leaf := userWafTestObject(userWafSharedMatchLeafAttrTypes, map[string]attr.Value{
		"match_type":       types.StringValue("ip.src"),
		"match_operator":   types.StringValue("eq"),
		"match_value":      types.StringValue("1.1.1.1"),
		"negate":           types.BoolValue(false),
		"convert_to_lower": types.BoolValue(true),
	})
	second := userWafTestObject(userWafSharedMatchSecondAttrTypes, map[string]attr.Value{
		"logic":            types.StringValue("and"),
		"match_type":       types.StringValue("ip.src"),
		"match_operator":   types.StringValue("eq"),
		"match_value":      types.StringValue("1.1.1.1"),
		"negate":           types.BoolValue(false),
		"convert_to_lower": types.BoolValue(true),
		"criteria":         userWafTestList(types.ObjectType{AttrTypes: userWafSharedMatchLeafAttrTypes}, leaf),
	})
	first := userWafTestObject(userWafSharedMatchFirstAttrTypes, map[string]attr.Value{
		"logic":            types.StringValue("and"),
		"match_type":       types.StringValue("ip.src"),
		"match_operator":   types.StringValue("eq"),
		"match_value":      types.StringValue("1.1.1.1"),
		"negate":           types.BoolValue(false),
		"convert_to_lower": types.BoolValue(true),
		"criteria":         userWafTestList(types.ObjectType{AttrTypes: userWafSharedMatchSecondAttrTypes}, second),
	})
	match := userWafTestObject(userWafSharedMatchAttrTypes, map[string]attr.Value{
		"logic":            types.StringValue("and"),
		"match_type":       types.StringValue("ip.src"),
		"match_operator":   types.StringValue("eq"),
		"match_value":      types.StringValue("1.1.1.1"),
		"negate":           types.BoolValue(false),
		"convert_to_lower": types.BoolValue(true),
		"criteria":         userWafTestList(types.ObjectType{AttrTypes: userWafSharedMatchFirstAttrTypes}, first),
	})
	response := userWafTestObject(userWafSharedResponseAttrTypes, map[string]attr.Value{
		"id":   types.Int64Value(50000001),
		"code": types.Int64Value(403),
	})
	actions := userWafTestObject(userWafSharedActionsAttrTypes, map[string]attr.Value{
		"response": response,
	})
	shared := userWafTestObject(userWafSharedAttrTypes, map[string]attr.Value{
		"target":        types.StringValue("web"),
		"mode":          types.StringValue("automatic"),
		"cross_site_id": types.Int64Value(10000001),
		"name":          types.StringValue("shared-name"),
		"action":        types.StringValue("deny"),
		"expression":    types.StringValue("ip.src eq 1.1.1.1"),
		"match":         match,
		"actions":       actions,
	})

	raw, err := userWafSharedJSON(shared)
	if err != nil {
		t.Fatalf("userWafSharedJSON: %s", err)
	}
	decoded := userWafTestJSONMap(t, raw)
	checks := []struct {
		path []interface{}
		want interface{}
	}{
		{[]interface{}{"Target"}, "web"},
		{[]interface{}{"CrossSiteId"}, int64(10000001)},
		{[]interface{}{"Actions", "Response", "Code"}, int64(403)},
		{[]interface{}{"Match", "Criteria", 0, "Criteria", 0, "Criteria", 0, "ConvertToLower"}, true},
		{[]interface{}{"Match", "Criteria", 0, "Criteria", 0, "Criteria", 0, "MatchType"}, "ip.src"},
	}
	for _, check := range checks {
		userWafTestAssertEqual(t, userWafTestNested(t, decoded, check.path...), check.want)
	}
}

func TestUnitUserWafRulesetJSONRejectsUnknownValues(t *testing.T) {
	rule := userWafTestObject(userWafRuleAttrTypes, map[string]attr.Value{
		"name": types.StringUnknown(),
	})
	rules := types.ListValueMust(userWafRuleObjectType, []attr.Value{rule})
	if _, err := userWafRulesJSON(rules); err == nil || !strings.Contains(err.Error(), "rules.0.name") {
		t.Fatalf("expected an unknown-value error mentioning rules.0.name, got %v", err)
	}
}

func TestUnitUserWafRulesetEmptyRulesJSON(t *testing.T) {
	raw, err := userWafRulesJSON(types.ListValueMust(userWafRuleObjectType, nil))
	if err != nil {
		t.Fatalf("userWafRulesJSON: %s", err)
	}
	if raw != "[]" {
		t.Fatalf("empty rules serialized as %q, want []", raw)
	}
}

func TestUnitUserWafRulesetCreateReconcilesOnlyOnAmbiguousErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"operation deadline", context.DeadlineExceeded, true},
		{"connection reset", syscall.ECONNRESET, true},
		// A 2xx response whose body could not be decoded leaves the outcome
		// unknown: the request reached the service and may have been applied
		// before the response was lost (F-01).
		{"unreadable 2xx body", fmt.Errorf("%w: status 200", tfclient.ErrUnreadableResponse), true},
		// Provider errors may wrap the cause in errs.ComplexError, which does
		// not implement Unwrap; the peel must still find the sentinel.
		{"unreadable 2xx body under a provider wrap", &errs.ComplexError{Cause: fmt.Errorf("%w: status 200", tfclient.ErrUnreadableResponse)}, true},
		// An undecodable 3xx/4xx body is an explicit rejection, not an unknown
		// outcome: the client classifies it as ErrRpcRejectedResponse.
		{"rejected 3xx body", fmt.Errorf("%w: status 302", tfclient.ErrRpcRejectedResponse), false},
		{"deterministic validation 400", &common.Error{ErrorResponse: common.ErrorResponse{Code: "InternalException", Message: "invalid rule expression"}, StatusCode: 400}, false},
		{"business 403", &common.Error{ErrorResponse: common.ErrorResponse{Code: "Phase.HttpCustom.NotSupport", Message: "phase not supported"}, StatusCode: 403}, false},
		{"server 500", &common.Error{ErrorResponse: common.ErrorResponse{Code: "InternalError", Message: "internal error"}, StatusCode: 500}, true},
	}
	for _, c := range cases {
		if got := isAmbiguousCreateError(c.err); got != c.want {
			t.Errorf("%s: isAmbiguousCreateError = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestUnitUserWafRulesetRulesClearOnRemoteEmpty(t *testing.T) {
	priorRules := userWafTestRulesFixture()
	for _, remote := range []interface{}{nil, "", "null", "[]", " {} "} {
		object := map[string]interface{}{"Rules": remote}
		if got := rulesStateAfterRead(object, priorRules); !got.IsNull() {
			t.Fatalf("rulesStateAfterRead(%#v) kept prior rules; a remote clear must reset the state", remote)
		}
	}
	object := map[string]interface{}{"Rules": `[{"Id":20000001}]`}
	if got := rulesStateAfterRead(object, priorRules); got.IsNull() {
		t.Fatalf("rulesStateAfterRead kept null for a non-empty remote rules payload")
	}
	if got := rulesStateAfterRead(object, types.ListNull(userWafRuleObjectType)); !got.IsNull() {
		t.Fatalf("rulesStateAfterRead adopted a normalized remote payload over a null prior")
	}
}

func TestUnitUserWafRulesetDescriptionState(t *testing.T) {
	// An unmanaged description (null prior: never configured, or imported) is
	// never adopted, so the next apply cannot clear a remote value the
	// configuration does not manage.
	if got := descriptionState("remote description", types.StringNull()); !got.IsNull() {
		t.Fatalf("descriptionState adopted a remote description over an unmanaged prior")
	}
	if got := descriptionState(nil, types.StringValue("managed")); !got.IsNull() {
		t.Fatalf("descriptionState kept a stale description after a remote clear")
	}
	if got := descriptionState("changed remotely", types.StringValue("managed")); got.ValueString() != "changed remotely" {
		t.Fatalf("descriptionState did not adopt the remote value for a managed description")
	}
	// A present empty string is the server's answer for a cleared description
	// and must be kept as "" — collapsing it to null breaks the write/read
	// inverse and fails apply with an inconsistent result (R-FW-04).
	if got := descriptionState("", types.StringValue("")); got.IsNull() || got.ValueString() != "" {
		t.Fatalf("descriptionState collapsed a managed empty description to null")
	}
	if got := descriptionState("", types.StringValue("managed")); got.IsNull() || got.ValueString() != "" {
		t.Fatalf("descriptionState did not surface a remote clear as an empty state value")
	}
}

// TestUnitUserWafRulesetMatchesPlan covers the create-attribution match: a
// ruleset read back by GetUserWafRuleset is adopted as the result of an
// ambiguous create only when its server-side fields cover everything the create
// request carried. Comparing only the expression let an unrelated same-name
// ruleset with a different status or rules be adopted (F-14), so every sent
// key is compared and every mismatch below must be rejected.
func TestUnitUserWafRulesetMatchesPlan(t *testing.T) {
	request := map[string]interface{}{
		"Expression":  `http.request.method eq "GET"`,
		"Description": "managed description",
		"Status":      "on",
		"Rules":       `[{"Name":"rule-name","Action":"deny"}]`,
	}
	echo := map[string]interface{}{
		"Expression":  `http.request.method eq "GET"`,
		"Description": "managed description",
		"Status":      "on",
		// The echo is normalized and server-augmented: extra keys such as the
		// server-assigned rule id must not fail the subset match.
		"Rules": `[{"Id":20000001,"Name":"rule-name","Action":"deny","Config":"managed"}]`,
	}
	if !userWafRulesetMatchesPlan(echo, request) {
		t.Fatalf("an echo covering every configured field was not attributed to the create")
	}
	for name, object := range map[string]map[string]interface{}{
		"different expression": {
			"Expression": `ip.src == 1.1.1.1`, "Description": "managed description", "Status": "on",
			"Rules": `[{"Name":"rule-name","Action":"deny"}]`,
		},
		"different description": {
			"Expression": `http.request.method eq "GET"`, "Description": "other", "Status": "on",
			"Rules": `[{"Name":"rule-name","Action":"deny"}]`,
		},
		"different status": {
			"Expression": `http.request.method eq "GET"`, "Description": "managed description", "Status": "off",
			"Rules": `[{"Name":"rule-name","Action":"deny"}]`,
		},
		"different rules": {
			"Expression": `http.request.method eq "GET"`, "Description": "managed description", "Status": "on",
			"Rules": `[{"Name":"rule-name","Action":"warn"}]`,
		},
		"missing rules echo": {
			"Expression": `http.request.method eq "GET"`, "Description": "managed description", "Status": "on",
		},
		"undecodable rules echo": {
			"Expression": `http.request.method eq "GET"`, "Description": "managed description", "Status": "on",
			"Rules": "not json",
		},
	} {
		if userWafRulesetMatchesPlan(object, request) {
			t.Fatalf("a ruleset with %s was adopted", name)
		}
	}
	// A request that did not carry a field does not compare it: a create that
	// omitted the description must not fail attribution over the server value.
	unset := map[string]interface{}{
		"Expression": `http.request.method eq "GET"`,
		"Status":     "on",
	}
	if !userWafRulesetMatchesPlan(map[string]interface{}{
		"Expression":  `http.request.method eq "GET"`,
		"Description": "server default",
		"Status":      "on",
	}, unset) {
		t.Fatalf("a request that did not carry the description must not compare it against the server value")
	}
	// An empty rules array is a configured value, not an omitted one: an echo
	// that still carries rules does not cover it, and an empty echo does.
	emptyRules := map[string]interface{}{"Expression": "e", "Status": "on", "Rules": "[]"}
	if userWafRulesetMatchesPlan(map[string]interface{}{"Expression": "e", "Status": "on", "Rules": `[{"Id":1}]`}, emptyRules) {
		t.Fatalf("an echo with rules was adopted for a create that sent no rules")
	}
	if !userWafRulesetMatchesPlan(map[string]interface{}{"Expression": "e", "Status": "on", "Rules": "[]"}, emptyRules) {
		t.Fatalf("an empty echo did not cover a create that sent no rules")
	}
}

// TestUnitUserWafRulesetMatchesPlanShared covers the shared-payload leg of the
// attribution match: a present echo must cover the configured fields, while an
// absent echo is tolerated because Get was observed to answer no Shared
// payload right after a successful write.
func TestUnitUserWafRulesetMatchesPlanShared(t *testing.T) {
	request := map[string]interface{}{
		"Expression": "e",
		"Status":     "on",
		"Shared":     `{"Target":"web"}`,
	}
	echo := func(shared interface{}) map[string]interface{} {
		return map[string]interface{}{"Expression": "e", "Status": "on", "Shared": shared}
	}
	if !userWafRulesetMatchesPlan(echo(`{"Target":"web","Mode":"automatic"}`), request) {
		t.Fatalf("a shared echo covering the configured fields was not attributed")
	}
	if userWafRulesetMatchesPlan(echo(`{"Target":"api"}`), request) {
		t.Fatalf("a shared echo with a different target was adopted")
	}
	for _, absent := range []interface{}{nil, "", "null", "{}"} {
		if !userWafRulesetMatchesPlan(echo(absent), request) {
			t.Fatalf("an absent shared echo (%#v) must be tolerated", absent)
		}
	}
}

// userWafTestPage builds one ListUserWafRulesets response page carrying count
// rulesets and the given TotalCount (nil omits the field, non-numeric values
// exercise the unusable form).
func userWafTestPage(count int, total interface{}) map[string]interface{} {
	items := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		items = append(items, map[string]interface{}{"Id": float64(i)})
	}
	page := map[string]interface{}{"Rulesets": items}
	if total != nil {
		page["TotalCount"] = total
	}
	return page
}

// TestUnitUserWafRulesetsPaginationAccumulatesPages exercises the follow-up
// pages of the data source's ListUserWafRulesets pagination: a full first page
// drives a second request, the short second page ends the loop, and the two
// pages accumulate into one result whose count matches the reported
// TotalCount. Exercising a real second page against the live service would
// require more than PageSizeLarge rulesets on one account, so the page fetch
// is injected (see paginateUserWafRulesets) and the test drives it with mock
// pages instead.
func TestUnitUserWafRulesetsPaginationAccumulatesPages(t *testing.T) {
	pages := map[int]map[string]interface{}{
		1: userWafTestPage(50, float64(60)),
		2: userWafTestPage(10, float64(60)),
	}
	fetched := make([]int, 0)
	items, err := paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		fetched = append(fetched, pageNumber)
		return pages[pageNumber], nil
	})
	if err != nil {
		t.Fatalf("paginateUserWafRulesets: %s", err)
	}
	if len(items) != 60 {
		t.Fatalf("accumulated %d items, want 60 (both pages)", len(items))
	}
	if len(fetched) != 2 || fetched[0] != 1 || fetched[1] != 2 {
		t.Fatalf("fetched pages %v, want [1 2] (the full first page must drive a follow-up request)", fetched)
	}
}

// TestUnitUserWafRulesetsPaginationShortPageCrossCheckLockedToTotalCount
// covers the incomplete-result guard: a server that caps the page size below
// the requested PageSize answers a short page while TotalCount still reports
// more rulesets than were accumulated, which must surface as an error instead
// of a silently truncated list.
func TestUnitUserWafRulesetsPaginationShortPageCrossCheckLockedToTotalCount(t *testing.T) {
	_, err := paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		return userWafTestPage(10, float64(60)), nil
	})
	if err == nil || !strings.Contains(err.Error(), "TotalCount 60") {
		t.Fatalf("expected an incomplete-result error mentioning TotalCount 60, got %v", err)
	}
}

// TestUnitUserWafRulesetsPaginationRejectsMissingTotalCount covers the
// incomplete-result guard: a short page without a usable TotalCount cannot
// prove it is the last page — a server capping the page size below the
// requested PageSize answers the same form — so the possibly-truncated result
// is rejected instead of returned.
func TestUnitUserWafRulesetsPaginationRejectsMissingTotalCount(t *testing.T) {
	_, err := paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		return userWafTestPage(3, nil), nil
	})
	if err == nil || !strings.Contains(err.Error(), "without a usable TotalCount") {
		t.Fatalf("expected a short-page error mentioning the missing TotalCount, got %v", err)
	}
}

// TestUnitUserWafRulesetsPaginationAcceptsStringTotalCount covers the string
// form of TotalCount: ESA list endpoints have been observed returning the
// field as a decimal string, which counts as usable so a normal last page with
// a matching total still returns the items, while a string total above the
// accumulated count still reports truncation and a non-numeric value does not
// count as usable.
func TestUnitUserWafRulesetsPaginationAcceptsStringTotalCount(t *testing.T) {
	items, err := paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		return userWafTestPage(3, "3"), nil
	})
	if err != nil {
		t.Fatalf("paginateUserWafRulesets: %s", err)
	}
	if len(items) != 3 {
		t.Fatalf("accumulated %d items, want 3", len(items))
	}
	_, err = paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		return userWafTestPage(3, "60"), nil
	})
	if err == nil || !strings.Contains(err.Error(), "TotalCount 60") {
		t.Fatalf("expected an incomplete-result error mentioning TotalCount 60, got %v", err)
	}
	_, err = paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		return userWafTestPage(3, "many"), nil
	})
	if err == nil || !strings.Contains(err.Error(), "without a usable TotalCount") {
		t.Fatalf("expected a missing-TotalCount error for a non-numeric value, got %v", err)
	}
}

// TestUnitUserWafRulesetsPaginationStopsAtMaxPages covers the runaway-loop
// guard: an endpoint that keeps answering full pages never terminates, and the
// bounded loop reports the incomplete result instead of spinning forever.
func TestUnitUserWafRulesetsPaginationStopsAtMaxPages(t *testing.T) {
	fetches := 0
	_, err := paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		fetches++
		return userWafTestPage(50, float64(5000)), nil
	})
	if err == nil || !strings.Contains(err.Error(), "pagination did not terminate") {
		t.Fatalf("expected a non-terminating pagination error, got %v", err)
	}
	if fetches != 100 {
		t.Fatalf("fetched %d pages, want 100 (userWafRulesetsMaxPages)", fetches)
	}
}

// TestUnitUserWafRulesetsPaginationAbortsOnCanceledContext covers the context
// propagation of the pagination: an already cancelled operation must not issue
// any page request, and a mid-pagination cancellation aborts instead of
// fetching the next page.
func TestUnitUserWafRulesetsPaginationAbortsOnCanceledContext(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	fetches := 0
	_, err := paginateUserWafRulesets(canceled, func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		fetches++
		return userWafTestPage(50, float64(5000)), nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if fetches != 0 {
		t.Fatalf("fetched %d pages after cancellation, want 0", fetches)
	}

	// The mid-pagination segment needs its own cancellable context: calling
	// the first segment's cancel again would not affect this round (it is
	// already cancelled), so the abort under test would never trigger and
	// the loop would keep fetching page 2.
	midCtx, midCancel := context.WithCancel(context.Background())
	midFetches := 0
	_, err = paginateUserWafRulesets(midCtx, func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		midFetches++
		// Cancel while the first (full) page has just been returned: the
		// loop must abort before requesting page 2.
		midCancel()
		return userWafTestPage(50, float64(5000)), nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on mid-pagination abort, got %v", err)
	}
	if midFetches != 1 {
		t.Fatalf("fetched %d pages before the mid-pagination abort, want 1", midFetches)
	}
}

// TestUnitUserWafRulesetsPaginationPropagatesFetchError covers the error path
// of an individual page: a failing page request surfaces as-is instead of
// being swallowed into a partial list.
func TestUnitUserWafRulesetsPaginationPropagatesFetchError(t *testing.T) {
	pageErr := errors.New("boom")
	_, err := paginateUserWafRulesets(context.Background(), func(ctx context.Context, pageNumber int) (map[string]interface{}, error) {
		return nil, pageErr
	})
	if !errors.Is(err, pageErr) {
		t.Fatalf("expected the page error to propagate, got %v", err)
	}
}

// TestUnitUserWafRulesetCreateStatus covers the create-time status value:
// Status is Optional+Computed without a schema Default, so an apply that omits
// it never carries a provider-side default into state (F-16); the create
// request still needs an explicit initial value, and the documented one is
// "on".
func TestUnitUserWafRulesetCreateStatus(t *testing.T) {
	if got := userWafCreateStatus(types.StringValue("off")); got != "off" {
		t.Fatalf("userWafCreateStatus(configured off) = %q, want off", got)
	}
	for _, omitted := range []types.String{types.StringNull(), types.StringUnknown()} {
		if got := userWafCreateStatus(omitted); got != "on" {
			t.Fatalf("userWafCreateStatus(%v) = %q, want on (the documented initial value)", omitted, got)
		}
	}
}

// userWafTestRuleWithId builds a one-rule list whose rule id is the given
// value, carrying one other attribute so the id-only replacement stays
// observable.
func userWafTestRuleWithId(id attr.Value) types.List {
	rule := userWafTestObject(userWafRuleAttrTypes, map[string]attr.Value{
		"id":   id,
		"name": types.StringValue("rule-name"),
	})
	return types.ListValueMust(userWafRuleObjectType, []attr.Value{rule})
}

func userWafTestRuleId(t *testing.T, v types.List) attr.Value {
	t.Helper()
	rule, ok := v.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("first rules element is %T, want an object", v.Elements()[0])
	}
	return rule.Attributes()["id"]
}

// TestUnitUserWafRulesetRuleIdsForWire covers the wire normalization of unset
// rule ids: the id attribute is Optional+Computed and plans as unknown when
// unset, which means "not configured — the service assigns one" (F-13), so it
// is normalized to null (and omitted from the payload) instead of failing the
// apply as a genuinely unknown value. Known and null ids pass through.
func TestUnitUserWafRulesetRuleIdsForWire(t *testing.T) {
	unknown := userWafTestRuleWithId(types.Int64Unknown())
	if got := userWafRuleIdsForWire(unknown); got.IsNull() || !userWafTestRuleId(t, got).Equal(types.Int64Null()) {
		t.Fatalf("userWafRuleIdsForWire did not normalize an unknown rule id to null")
	}
	known := userWafTestRuleWithId(types.Int64Value(20000001))
	if got := userWafRuleIdsForWire(known); !userWafTestRuleId(t, got).Equal(types.Int64Value(20000001)) {
		t.Fatalf("userWafRuleIdsForWire rewrote a known rule id")
	}
	null := userWafTestRuleWithId(types.Int64Null())
	if got := userWafRuleIdsForWire(null); !userWafTestRuleId(t, got).Equal(types.Int64Null()) {
		t.Fatalf("userWafRuleIdsForWire rewrote a null rule id")
	}
}

// TestUnitUserWafRulesetRulesJSONOmitsUnsetRuleIds covers the payload side of
// the F-13 normalization: a rules block whose ids are unset (planned unknown)
// must serialize without an Id key instead of failing the apply.
func TestUnitUserWafRulesetRulesJSONOmitsUnsetRuleIds(t *testing.T) {
	raw, err := userWafRulesJSON(userWafTestRuleWithId(types.Int64Unknown()))
	if err != nil {
		t.Fatalf("userWafRulesJSON with unset rule ids: %s", err)
	}
	rules := userWafTestJSONList(t, raw)
	if len(rules) != 1 {
		t.Fatalf("rules length = %d, want 1", len(rules))
	}
	rule, ok := rules[0].(map[string]interface{})
	if !ok {
		t.Fatalf("rule is %T, want an object", rules[0])
	}
	if _, has := rule["Id"]; has {
		t.Fatalf("an unset rule id was serialized into the payload; the service assigns one")
	}
	if rule["Name"] != "rule-name" {
		t.Fatalf("rule Name = %#v, want rule-name (only the id is normalized)", rule["Name"])
	}
}

// TestUnitUserWafRulesetRulesWithServerRuleIds covers the read-back side of
// the rule-id round-trip (F-13): null/unknown configured ids adopt the
// server-assigned id from the Get echo, a configured id is the user's choice
// and is kept, and a length mismatch or undecodable echo backfills nothing
// rather than assigning ids to the wrong rules.
func TestUnitUserWafRulesetRulesWithServerRuleIds(t *testing.T) {
	remote := `[{"Id":20000001,"Name":"rule-name"}]`
	for _, configured := range []attr.Value{types.Int64Null(), types.Int64Unknown()} {
		if got := rulesWithServerRuleIds(remote, userWafTestRuleWithId(configured)); !userWafTestRuleId(t, got).Equal(types.Int64Value(20000001)) {
			t.Fatalf("rulesWithServerRuleIds did not backfill the server id over a %s configured id", configured.String())
		}
	}
	if got := rulesWithServerRuleIds(remote, userWafTestRuleWithId(types.Int64Value(7))); !userWafTestRuleId(t, got).Equal(types.Int64Value(7)) {
		t.Fatalf("rulesWithServerRuleIds overwrote a configured rule id")
	}
	rule := userWafTestObject(userWafRuleAttrTypes, map[string]attr.Value{"id": types.Int64Null(), "name": types.StringValue("rule-name")})
	two := types.ListValueMust(userWafRuleObjectType, []attr.Value{rule, rule})
	if got := rulesWithServerRuleIds(remote, two); !got.Equal(two) {
		t.Fatalf("rulesWithServerRuleIds backfilled ids over a length mismatch")
	}
	prior := userWafTestRuleWithId(types.Int64Null())
	if got := rulesWithServerRuleIds("not json", prior); !got.Equal(prior) {
		t.Fatalf("rulesWithServerRuleIds rewrote the prior list for an undecodable echo")
	}
	if got := rulesWithServerRuleIds(remote, types.ListNull(userWafRuleObjectType)); !got.IsNull() {
		t.Fatalf("rulesWithServerRuleIds returned a list over a null prior")
	}
}

// TestUnitUserWafRulesetRulesWithCarriedStateIds covers the update side of the
// rule-id round-trip (F-13): a planned rule whose id is null takes the id the
// state recorded (which the read path backfilled from the server), a planned
// id is kept, and null operands or a length mismatch pass the plan through.
func TestUnitUserWafRulesetRulesWithCarriedStateIds(t *testing.T) {
	state := userWafTestRuleWithId(types.Int64Value(20000001))
	planNull := userWafTestRuleWithId(types.Int64Null())
	if got := rulesWithCarriedStateIds(planNull, state); !userWafTestRuleId(t, got).Equal(types.Int64Value(20000001)) {
		t.Fatalf("rulesWithCarriedStateIds did not carry the state rule id into the plan")
	}
	planOther := userWafTestRuleWithId(types.Int64Value(7))
	if got := rulesWithCarriedStateIds(planOther, state); !userWafTestRuleId(t, got).Equal(types.Int64Value(7)) {
		t.Fatalf("rulesWithCarriedStateIds overwrote a planned rule id")
	}
	if got := rulesWithCarriedStateIds(planNull, types.ListNull(userWafRuleObjectType)); !got.Equal(planNull) {
		t.Fatalf("rulesWithCarriedStateIds rewrote the plan over a null state")
	}
	if got := rulesWithCarriedStateIds(types.ListNull(userWafRuleObjectType), state); !got.IsNull() {
		t.Fatalf("rulesWithCarriedStateIds returned a list over a null plan")
	}
	rule := userWafTestObject(userWafRuleAttrTypes, map[string]attr.Value{"id": types.Int64Null(), "name": types.StringValue("rule-name")})
	two := types.ListValueMust(userWafRuleObjectType, []attr.Value{rule, rule})
	if got := rulesWithCarriedStateIds(two, state); !got.Equal(two) {
		t.Fatalf("rulesWithCarriedStateIds carried ids over a length mismatch")
	}
}
