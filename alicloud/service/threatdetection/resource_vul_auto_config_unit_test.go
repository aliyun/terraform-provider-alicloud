package threatdetection

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func unitVulAutoConfigRules(t *testing.T, ruleType string, names ...string) types.List {
	t.Helper()
	elements := make([]attr.Value, 0, len(names))
	for _, name := range names {
		rule, diags := types.ObjectValue(vulAutoConfigRuleAttrTypes, map[string]attr.Value{
			"type": types.StringValue(ruleType),
			"name": types.StringValue(name),
		})
		if diags.HasError() {
			t.Fatalf("building rule object failed: %v", diags)
		}
		elements = append(elements, rule)
	}
	return types.ListValueMust(vulAutoConfigRuleObjectType, elements)
}

// TestUnitVulAutoConfigEnableOnlyUpdateAfterImport guards the enable-only
// update path after importing a configuration whose Optional+Computed fields
// have no prior state: unknown computed plan values must not be treated as
// changes, so the update calls UpdateAutoFixConfigStatus instead of the
// selection-checked upsert.
func TestUnitVulAutoConfigEnableOnlyUpdateAfterImport(t *testing.T) {
	plan := vulAutoConfigResourceModel{
		Type:            types.StringValue("once"),
		StartTime:       types.Int64Value(1000),
		PeriodUnit:      types.StringUnknown(),
		Necessity:       types.StringUnknown(),
		TargetStartTime: types.Int64Unknown(),
		AllUuid:         types.Int64Value(1),
		NeedSnapshot:    types.Int64Value(0),
		SnapshotName:    types.StringUnknown(),
		SnapshotTime:    types.Int64Unknown(),
		TargetEndTime:   types.Int64Unknown(),
		Enable:          types.Int64Value(0),
		Rules:           types.ListNull(vulAutoConfigRuleObjectType),
	}
	state := vulAutoConfigResourceModel{
		Type:            types.StringValue("once"),
		StartTime:       types.Int64Value(1000),
		PeriodUnit:      types.StringNull(),
		Necessity:       types.StringNull(),
		TargetStartTime: types.Int64Null(),
		AllUuid:         types.Int64Value(1),
		NeedSnapshot:    types.Int64Value(0),
		SnapshotName:    types.StringNull(),
		SnapshotTime:    types.Int64Null(),
		TargetEndTime:   types.Int64Null(),
		Enable:          types.Int64Value(1),
		Rules:           types.ListNull(vulAutoConfigRuleObjectType),
	}

	otherChanged, enableChanged := vulAutoConfigChanges(&plan, &state)
	if otherChanged || !enableChanged {
		t.Fatalf("enable-only update after import: otherChanged=%v enableChanged=%v, want false/true", otherChanged, enableChanged)
	}

	withChange := plan
	withChange.StartTime = types.Int64Value(2000)
	otherChanged, _ = vulAutoConfigChanges(&withChange, &state)
	if !otherChanged {
		t.Fatalf("start_time change was not detected")
	}
	if msg := vulAutoConfigSelectionError(&withChange, true); msg == "" {
		t.Fatalf("missing selection on a non-selection update was not rejected")
	}
	withRules := withChange
	withRules.Rules = unitVulAutoConfigRules(t, "cve", "CVE-2021-44228")
	if msg := vulAutoConfigSelectionError(&withRules, true); msg != "" {
		t.Fatalf("rules selection rejected: %s", msg)
	}
	withNecessity := withChange
	withNecessity.Necessity = types.StringValue("asap")
	if msg := vulAutoConfigSelectionError(&withNecessity, true); msg != "" {
		t.Fatalf("necessity selection rejected: %s", msg)
	}
}

func TestUnitVulAutoConfigRulesSerializationAndValidation(t *testing.T) {
	list := unitVulAutoConfigRules(t, "cve", "CVE-2021-44228")
	if got, want := vulAutoConfigRulesJSON(list), `[{"type":"cve","name":"CVE-2021-44228"}]`; got != want {
		t.Fatalf("rules JSON = %q, want %q", got, want)
	}
	if got := vulAutoConfigRulesJSON(types.ListNull(vulAutoConfigRuleObjectType)); got != "" {
		t.Fatalf("null rules JSON = %q, want empty", got)
	}

	validatorInstance := vulAutoConfigRulesValidator{}
	unknownResp := validator.ListResponse{}
	validatorInstance.ValidateList(context.Background(), validator.ListRequest{
		ConfigValue: types.ListValueMust(vulAutoConfigRuleObjectType, []attr.Value{
			types.ObjectUnknown(vulAutoConfigRuleAttrTypes),
		}),
		Path: path.Root("rules"),
	}, &unknownResp)
	if unknownResp.Diagnostics.HasError() {
		t.Fatalf("unknown rule element should be deferred, got %v", unknownResp.Diagnostics)
	}

	invalidResp := validator.ListResponse{}
	validatorInstance.ValidateList(context.Background(), validator.ListRequest{
		ConfigValue: unitVulAutoConfigRules(t, "cve", ""),
		Path:        path.Root("rules"),
	}, &invalidResp)
	if !invalidResp.Diagnostics.HasError() {
		t.Fatalf("empty rule name was not rejected")
	}
	whitespaceResp := validator.ListResponse{}
	validatorInstance.ValidateList(context.Background(), validator.ListRequest{
		ConfigValue: unitVulAutoConfigRules(t, "cve", " CVE-2021-44228 "),
		Path:        path.Root("rules"),
	}, &whitespaceResp)
	if !whitespaceResp.Diagnostics.HasError() {
		t.Fatalf("rule name with surrounding whitespace was not rejected")
	}
	unsupportedTypeResp := validator.ListResponse{}
	validatorInstance.ValidateList(context.Background(), validator.ListRequest{
		ConfigValue: unitVulAutoConfigRules(t, "sys", "KB5005565"),
		Path:        path.Root("rules"),
	}, &unsupportedTypeResp)
	if !unsupportedTypeResp.Diagnostics.HasError() {
		t.Fatalf("unsupported rule type was not rejected")
	}
}

func TestUnitVulAutoConfigStateClearsAbsentFields(t *testing.T) {
	prior := &vulAutoConfigResourceModel{
		Type:            types.StringValue("cron"),
		StartTime:       types.Int64Value(1000),
		PeriodUnit:      types.StringValue("week"),
		Necessity:       types.StringValue("asap,later"),
		TargetStartTime: types.Int64Value(1),
		AllUuid:         types.Int64Value(1),
		NeedSnapshot:    types.Int64Value(0),
		SnapshotName:    types.StringValue("snap"),
		SnapshotTime:    types.Int64Value(2),
		TargetEndTime:   types.Int64Value(23),
		Enable:          types.Int64Value(1),
		Rules:           unitVulAutoConfigRules(t, "cve", "CVE-2021-44228"),
		Lang:            types.StringValue("zh"),
		RegionId:        types.StringValue("cn-beijing"),
	}
	response := map[string]interface{}{
		"ConfigId":        "11b5f99f-aa5f-4f11-8b5b-e32ab3229c2c",
		"Type":            "cron",
		"StartTime":       float64(1000),
		"PeriodUnit":      "day",
		"TargetStartTime": float64(0),
		"AllUuid":         float64(1),
		"NeedSnapshot":    float64(0),
		"TargetEndTime":   float64(24),
		"Enable":          float64(1),
	}
	state := vulAutoConfigState(response, prior, nil, "fallback")
	if !state.Necessity.IsNull() {
		t.Fatalf("missing Necessity should clear state, got %q", state.Necessity.ValueString())
	}
	if !state.SnapshotName.IsNull() {
		t.Fatalf("missing SnapshotName should clear state, got %q", state.SnapshotName.ValueString())
	}
	if !state.Rules.IsNull() {
		t.Fatalf("missing Rules should clear state, got %#v", state.Rules)
	}
	response["Rules"] = []interface{}{
		map[string]interface{}{"Type": "cve", "Name": "CVE-2021-4034"},
	}
	state = vulAutoConfigState(response, prior, nil, "fallback")
	if state.Rules.IsNull() || len(state.Rules.Elements()) != 1 {
		t.Fatalf("response Rules should populate state, got %#v", state.Rules)
	}
	object, ok := state.Rules.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("state rule is not an object")
	}
	if got := object.Attributes()["name"].(types.String).ValueString(); got != "CVE-2021-4034" {
		t.Fatalf("drifted response Rules should replace prior state, got %q", got)
	}
	if state.Lang.ValueString() != "zh" {
		t.Fatalf("request-only lang should keep prior state, got %q", state.Lang.ValueString())
	}
}

func TestUnitVulAutoConfigMatchesPlanRequiresObservedFields(t *testing.T) {
	plan := &vulAutoConfigResourceModel{
		Type:         types.StringValue("cron"),
		StartTime:    types.Int64Value(1000),
		PeriodUnit:   types.StringValue("day"),
		Necessity:    types.StringValue("asap"),
		AllUuid:      types.Int64Value(1),
		NeedSnapshot: types.Int64Value(0),
		Enable:       types.Int64Value(1),
	}
	response := map[string]interface{}{
		"Type":         "cron",
		"StartTime":    float64(1000),
		"PeriodUnit":   "day",
		"AllUuid":      float64(1),
		"NeedSnapshot": float64(0),
		"Enable":       float64(1),
	}
	if vulAutoConfigMatchesPlan(response, plan) {
		t.Fatalf("missing Necessity must not match the plan")
	}
	response["Necessity"] = "asap"
	if !vulAutoConfigMatchesPlan(response, plan) {
		t.Fatalf("matching response was rejected")
	}
	delete(response, "StartTime")
	if vulAutoConfigMatchesPlan(response, plan) {
		t.Fatalf("missing StartTime must not match the plan")
	}
}

func TestUnitVulAutoConfigSelectionUnknownRules(t *testing.T) {
	plan := &vulAutoConfigResourceModel{
		Rules:     types.ListUnknown(vulAutoConfigRuleObjectType),
		Necessity: types.StringUnknown(),
	}
	if msg := vulAutoConfigSelectionError(plan, false); msg != "" {
		t.Fatalf("plan-time check should defer unknown values, got %q", msg)
	}
	if msg := vulAutoConfigSelectionError(plan, true); msg == "" {
		t.Fatalf("update check should treat unknown values as missing")
	}
	plan.Rules = unitVulAutoConfigRules(t, "cve", "CVE-2021-44228")
	if msg := vulAutoConfigSelectionError(plan, true); msg != "" {
		t.Fatalf("unknown necessity with rules must be accepted, got %q", msg)
	}
	empty := &vulAutoConfigResourceModel{
		Rules:     types.ListNull(vulAutoConfigRuleObjectType),
		Necessity: types.StringNull(),
	}
	if msg := vulAutoConfigSelectionError(empty, false); msg == "" {
		t.Fatalf("empty selection must be rejected when creating")
	}
}

func TestUnitVulAutoConfigDescribeDataRejectsMalformedEnvelopes(t *testing.T) {
	id := "11b5f99f-aa5f-4f11-8b5b-e32ab3229c2c"
	validData := map[string]interface{}{"ConfigId": id, "Type": "cron"}
	cases := []struct {
		name     string
		response map[string]interface{}
	}{
		{"nil response", nil},
		{"Success false", map[string]interface{}{"Success": false, "Code": "200", "Data": validData}},
		{"non-200 Code", map[string]interface{}{"Success": true, "Code": "500", "Data": validData}},
		{"string Data", map[string]interface{}{"Success": true, "Code": "200", "Data": id}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := vulAutoConfigDescribeData(tc.response, id); err == nil {
				t.Fatalf("expected malformed response to be rejected")
			}
		})
	}
	absenceCases := []struct {
		name     string
		response map[string]interface{}
	}{
		{"missing Data", map[string]interface{}{"Success": true, "Code": "200"}},
		{"null Data", map[string]interface{}{"Success": true, "Code": "200", "Data": nil}},
		{"Data missing ConfigId", map[string]interface{}{"Success": true, "Code": "200", "Data": map[string]interface{}{"Type": "cron"}}},
		{"Data empty ConfigId", map[string]interface{}{"Success": true, "Code": "200", "Data": map[string]interface{}{"ConfigId": "", "Type": "cron"}}},
		{"top-level ConfigId only", map[string]interface{}{"Success": true, "Code": "200", "ConfigId": id}},
	}
	for _, tc := range absenceCases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := vulAutoConfigDescribeData(tc.response, id)
			if err != nil || data != nil {
				t.Fatalf("declared absence should return nil without error, got data=%v err=%v", data, err)
			}
		})
	}
	data, err := vulAutoConfigDescribeData(map[string]interface{}{"Success": true, "Code": "200", "Data": validData}, id)
	if err != nil || data["ConfigId"] != id {
		t.Fatalf("valid response rejected: data=%v err=%v", data, err)
	}
	data, err = vulAutoConfigDescribeData(map[string]interface{}{"Code": "200", "Data": validData}, id)
	if err != nil || data["ConfigId"] != id {
		t.Fatalf("Code=200 response without Success should be readable: data=%v err=%v", data, err)
	}
}

func TestUnitVulAutoConfigDescribeDataRejectsUnsupportedResponseRules(t *testing.T) {
	id := "11b5f99f-aa5f-4f11-8b5b-e32ab3229c2c"
	response := map[string]interface{}{
		"Success": true,
		"Code":    "200",
		"Data": map[string]interface{}{
			"ConfigId": id,
			"Rules": []interface{}{
				map[string]interface{}{"Type": "sys", "Name": "KB5005565"},
			},
		},
	}
	data, err := vulAutoConfigDescribeData(response, id)
	if err == nil || data != nil {
		t.Fatalf("unsupported imported rules must fail the read boundary, got data=%v err=%v", data, err)
	}
	if !strings.Contains(err.Error(), `rules[0].type "sys"`) {
		t.Fatalf("read error does not identify the unsupported response rule: %v", err)
	}

	response["Data"].(map[string]interface{})["Rules"] = []interface{}{
		map[string]interface{}{"Type": "cve", "Name": "CVE-2021-44228"},
		map[string]interface{}{"Type": "cve", "Name": "CVE-2021-4034"},
	}
	data, err = vulAutoConfigDescribeData(response, id)
	if err != nil || data == nil {
		t.Fatalf("supported multi-rule response rejected: data=%v err=%v", data, err)
	}
}

func TestUnitVulAutoConfigImportedUnsupportedRulesCannotUpsert(t *testing.T) {
	plan := vulAutoConfigResourceModel{
		Type:         types.StringValue("cron"),
		StartTime:    types.Int64Value(2000),
		AllUuid:      types.Int64Value(1),
		NeedSnapshot: types.Int64Value(0),
		Enable:       types.Int64Value(1),
		Rules:        unitVulAutoConfigRules(t, "sys", "KB5005565"),
	}
	state := plan
	state.StartTime = types.Int64Value(1000)
	otherChanged, _ := vulAutoConfigChanges(&plan, &state)
	if !otherChanged {
		t.Fatalf("test setup must trigger the non-selection upsert path")
	}

	request, err := vulAutoConfigUpsertRequest(&plan, "config-id")
	if err == nil || request != nil {
		t.Fatalf("imported sys rules must be rejected before any request is built, got request=%v err=%v", request, err)
	}
	if !strings.Contains(err.Error(), `rules[0].type "sys"`) {
		t.Fatalf("upsert guard does not identify the imported unsupported rule: %v", err)
	}

	plan.Rules = unitVulAutoConfigRules(t, "cve", "CVE-2021-44228", "CVE-2021-4034")
	request, err = vulAutoConfigUpsertRequest(&plan, "config-id")
	if err != nil || request == nil {
		t.Fatalf("supported rules rejected: request=%v err=%v", request, err)
	}
	if got, want := request["Rules"], `[{"type":"cve","name":"CVE-2021-44228"},{"type":"cve","name":"CVE-2021-4034"}]`; got != want {
		t.Fatalf("multi-rule request Rules = %q, want %q", got, want)
	}
}

func TestUnitVulAutoConfigEnvelopeSuccessConsistency(t *testing.T) {
	cases := []struct {
		name     string
		response map[string]interface{}
		wantErr  bool
	}{
		{"Success true Code 200", map[string]interface{}{"Success": true, "Code": "200"}, false},
		{"missing Success Code 200", map[string]interface{}{"Code": "200"}, false},
		{"missing Success Code 0", map[string]interface{}{"Code": "0"}, true},
		{"Success true Code 0", map[string]interface{}{"Success": true, "Code": "0"}, true},
		{"Success true no Code", map[string]interface{}{"Success": true}, false},
		{"Success false Code 200", map[string]interface{}{"Success": false, "Code": "200"}, true},
		{"Success true Code 500", map[string]interface{}{"Success": true, "Code": "500"}, true},
		{"Success string true", map[string]interface{}{"Success": "true"}, false},
		{"Success string false", map[string]interface{}{"Success": "false"}, true},
		{"missing Success missing Code", map[string]interface{}{}, false},
		{"nil response", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := vulAutoConfigEnvelopeError("Action", tc.response)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
			}
		})
	}
	signed := map[string]interface{}{
		"Success": false,
		"Code":    "400",
		"Message": "failed https://example.invalid/?AccessKeyId=AKIDTEST&Signature=SECRETSIG&SecurityToken=TOKENVAL",
	}
	err := vulAutoConfigEnvelopeError("Action", signed)
	if err == nil {
		t.Fatalf("expected failure")
	}
	for _, secret := range []string{"SECRETSIG", "TOKENVAL"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("diagnostic leaked %s: %s", secret, err.Error())
		}
	}
}

func TestUnitVulAutoConfigNotFoundClassification(t *testing.T) {
	typed404 := tea.NewSDKError(map[string]interface{}{"statusCode": 404, "code": "NotFound", "message": "not found"})
	code404 := tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "404", "message": "not found"})
	configNotExist := tea.NewSDKError(map[string]interface{}{"statusCode": 200, "code": "configNotExist", "message": "config does not exist"})
	serverError := tea.NewSDKError(map[string]interface{}{"statusCode": 400, "code": "InvalidParameter", "message": "bad request"})
	for name, err := range map[string]error{
		"typed 404":          typed404,
		"code 404":           code404,
		"configNotExist":     configNotExist,
		"wrapped typed 404":  errs.WrapErrorf(typed404, errs.DefaultErrorMsg, "resource", "action", errs.AlibabaCloudSdkGoERROR),
		"provider not found": errs.WrapErrorf(errs.NotFoundErr("ThreatDetectionVulAutoConfig", "id"), errs.NotFoundMsg, errs.ProviderERROR),
	} {
		if !vulAutoConfigNotFound(err) {
			t.Fatalf("%s should be classified as not found", name)
		}
	}
	if vulAutoConfigNotFound(serverError) {
		t.Fatalf("non-404 server error must not be classified as not found")
	}
	if vulAutoConfigNotFound(fmt.Errorf("%w: status 404: empty body", tfclient.ErrRpcRejectedResponse)) {
		t.Fatalf("undecodable 404 must not be classified as not found")
	}
	if vulAutoConfigNotFound(nil) {
		t.Fatalf("nil error must not be classified as not found")
	}
}

func TestUnitVulAutoConfigRulesRemovedGuard(t *testing.T) {
	withRules := vulAutoConfigResourceModel{Rules: unitVulAutoConfigRules(t, "cve", "CVE-2021-44228")}
	removed := vulAutoConfigResourceModel{Rules: types.ListNull(vulAutoConfigRuleObjectType)}
	if !vulAutoConfigRulesRemoved(&removed, &withRules) {
		t.Fatalf("removing a non-null rules list must be detected")
	}
	if vulAutoConfigRulesRemoved(&withRules, &withRules) {
		t.Fatalf("unchanged rules must not be treated as removed")
	}
	unknown := vulAutoConfigResourceModel{Rules: types.ListUnknown(vulAutoConfigRuleObjectType)}
	if vulAutoConfigRulesRemoved(&unknown, &withRules) {
		t.Fatalf("unknown plan rules must not be treated as removal")
	}
}

func TestUnitVulAutoConfigRulesFromResponse(t *testing.T) {
	response := map[string]interface{}{
		"Rules": []interface{}{
			map[string]interface{}{"Type": "cve", "Name": "CVE-2021-44228", "AliasName": "ignored"},
		},
	}
	list := vulAutoConfigRulesFromResponse(response)
	if list.IsNull() || len(list.Elements()) != 1 {
		t.Fatalf("rules not parsed from response: %#v", list)
	}
	object, ok := list.Elements()[0].(types.Object)
	if !ok {
		t.Fatalf("rule element is not an object")
	}
	attrs := object.Attributes()
	if attrs["type"].(types.String).ValueString() != "cve" || attrs["name"].(types.String).ValueString() != "CVE-2021-44228" {
		t.Fatalf("unexpected parsed rule: %#v", attrs)
	}
	sysList := vulAutoConfigRulesFromResponse(map[string]interface{}{
		"Rules": []interface{}{map[string]interface{}{"Type": "sys", "Name": "KB5005565"}},
	})
	if sysList.IsNull() || len(sysList.Elements()) != 1 {
		t.Fatalf("sys rule not parsed from response: %#v", sysList)
	}
	if got := sysList.Elements()[0].(types.Object).Attributes()["type"].(types.String).ValueString(); got != "sys" {
		t.Fatalf("sys rule type not preserved by parser: %q", got)
	}
	for name, resp := range map[string]map[string]interface{}{
		"absent":     {},
		"nil":        {"Rules": nil},
		"empty list": {"Rules": []interface{}{}},
		"wrong type": {"Rules": "not-a-list"},
	} {
		if got := vulAutoConfigRulesFromResponse(resp); !got.IsNull() {
			t.Fatalf("%s rules should be null, got %#v", name, got)
		}
	}
}

func TestUnitVulAutoConfigRulesMatchPlan(t *testing.T) {
	planRules := unitVulAutoConfigRules(t, "cve", "CVE-2021-44228")
	response := map[string]interface{}{
		"Rules": []interface{}{
			map[string]interface{}{"Type": "cve", "Name": "CVE-2021-44228"},
		},
	}
	if !vulAutoConfigRulesMatchPlan(response, planRules) {
		t.Fatalf("matching rules rejected")
	}
	if vulAutoConfigRulesMatchPlan(response, unitVulAutoConfigRules(t, "sys", "KB5005565")) {
		t.Fatalf("different rules accepted")
	}
	if vulAutoConfigRulesMatchPlan(map[string]interface{}{}, planRules) {
		t.Fatalf("missing response rules accepted")
	}
	if !vulAutoConfigRulesMatchPlan(map[string]interface{}{}, types.ListNull(vulAutoConfigRuleObjectType)) {
		t.Fatalf("null plan rules should skip comparison")
	}

	multiRules := unitVulAutoConfigRules(t, "cve", "CVE-2021-44228", "CVE-2021-4034")
	multiResponse := map[string]interface{}{
		"Rules": []interface{}{
			map[string]interface{}{"Type": "cve", "Name": "CVE-2021-44228"},
			map[string]interface{}{"Type": "cve", "Name": "CVE-2021-4034"},
		},
	}
	if !vulAutoConfigRulesMatchPlan(multiResponse, multiRules) {
		t.Fatalf("matching ordered multi-rule response rejected")
	}
	multiResponse["Rules"] = []interface{}{
		map[string]interface{}{"Type": "cve", "Name": "CVE-2021-4034"},
		map[string]interface{}{"Type": "cve", "Name": "CVE-2021-44228"},
	}
	if vulAutoConfigRulesMatchPlan(multiResponse, multiRules) {
		t.Fatalf("reordered response must not match a differently ordered List plan")
	}
	if !vulAutoConfigRulesMatchPlan(multiResponse, unitVulAutoConfigRules(t, "cve", "CVE-2021-4034", "CVE-2021-44228")) {
		t.Fatalf("matching reordered multi-rule plan and response rejected")
	}
}
