package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	credentials "github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	clientconfig "github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitDetectionRuleDocumentedLengthValidation(t *testing.T) {
	var schemaResponse frameworkresource.SchemaResponse
	(&detectionRuleResource{}).Schema(context.Background(), frameworkresource.SchemaRequest{}, &schemaResponse)
	for _, test := range []struct {
		name string
		max  int
	}{
		{name: "detection_rule_name", max: 128},
		{name: "detection_rule_description", max: 2000},
	} {
		t.Run(test.name, func(t *testing.T) {
			attribute := schemaResponse.Schema.Attributes[test.name].(resourceschema.StringAttribute)
			for _, input := range []struct {
				value string
				want  bool
			}{
				{value: strings.Repeat("x", test.max), want: false},
				{value: strings.Repeat("x", test.max+1), want: true},
				{value: strings.Repeat("界", test.max), want: false},
				{value: strings.Repeat("界", test.max+1), want: true},
			} {
				request := validator.StringRequest{
					Path:           path.Root(test.name),
					PathExpression: path.MatchRoot(test.name),
					ConfigValue:    types.StringValue(input.value),
				}
				var response validator.StringResponse
				for _, attributeValidator := range attribute.Validators {
					attributeValidator.ValidateString(context.Background(), request, &response)
				}
				if response.Diagnostics.HasError() != input.want {
					t.Fatalf("length %d: diagnostics = %v, want error %v", len([]rune(input.value)), response.Diagnostics, input.want)
				}
			}
		})
	}
}

func TestUnitDetectionRuleAlertSchema(t *testing.T) {
	var schemaResponse frameworkresource.SchemaResponse
	(&detectionRuleResource{}).Schema(context.Background(), frameworkresource.SchemaRequest{}, &schemaResponse)
	for _, name := range []string{"alert_type", "alert_level"} {
		attribute := schemaResponse.Schema.Attributes[name].(resourceschema.StringAttribute)
		if !attribute.Optional || !attribute.Computed {
			t.Fatalf("%s Optional = %v, Computed = %v; want Optional+Computed", name, attribute.Optional, attribute.Computed)
		}
	}
	attribute := schemaResponse.Schema.Attributes["alert_threshold_group"].(resourceschema.StringAttribute)
	for _, test := range []struct {
		value types.String
		want  bool
	}{
		{value: types.StringValue(""), want: true},
		{value: types.StringValue(`["alert_type"]`), want: false},
		{value: types.StringNull(), want: false},
	} {
		request := validator.StringRequest{
			Path:           path.Root("alert_threshold_group"),
			PathExpression: path.MatchRoot("alert_threshold_group"),
			ConfigValue:    test.value,
		}
		var response validator.StringResponse
		for _, attributeValidator := range attribute.Validators {
			attributeValidator.ValidateString(context.Background(), request, &response)
		}
		if response.Diagnostics.HasError() != test.want {
			t.Fatalf("alert_threshold_group = %v: diagnostics = %v, want error %v", test.value, response.Diagnostics, test.want)
		}
	}
}

func TestUnitDetectionRuleRequestReflected(t *testing.T) {
	request := map[string]interface{}{
		"RegionId":           "cn-hangzhou",
		"Lang":               "zh",
		"DetectionRuleId":    "rule-a",
		"DetectionRuleName":  "name",
		"AlertLevel":         "3",
		"AlertTypeMapping":   "type-v2",
		"AlertLevelMapping":  "3",
		"ScheduleMaxTimeout": int64(120),
	}
	rule := map[string]interface{}{
		"DetectionRuleId":    "rule-a",
		"DetectionRuleName":  "name",
		"AlertLevel":         "3",
		"AlertTypeMapping":   "type-v2",
		"AlertLevelMapping":  "3",
		"ScheduleMaxTimeout": float64(120),
	}
	if !detectionRuleRequestReflected(rule, request) {
		t.Fatalf("expected the listed rule to reflect the update request")
	}
	stale := map[string]interface{}{
		"DetectionRuleId":    "rule-a",
		"DetectionRuleName":  "name",
		"AlertLevel":         "4",
		"AlertTypeMapping":   "type-v2",
		"AlertLevelMapping":  "4",
		"ScheduleMaxTimeout": float64(60),
	}
	if detectionRuleRequestReflected(stale, request) {
		t.Fatalf("stale object must not be reported as reflected")
	}
}

func TestUnitDetectionRuleRequestReflectedMappingClear(t *testing.T) {
	for _, key := range []string{"AlertTypeMapping", "AlertLevelMapping", "AlertAttCkMapping"} {
		request := map[string]interface{}{key: ""}
		for _, test := range []struct {
			name string
			rule map[string]interface{}
			want bool
		}{
			{name: "empty string", rule: map[string]interface{}{key: ""}, want: true},
			{name: "explicit null", rule: map[string]interface{}{key: nil}, want: true},
			{name: "absent", rule: map[string]interface{}{}, want: true},
			{name: "stale value", rule: map[string]interface{}{key: "old"}, want: false},
		} {
			t.Run(key+"/"+test.name, func(t *testing.T) {
				if got := detectionRuleRequestReflected(test.rule, request); got != test.want {
					t.Fatalf("reflected = %v, want %v", got, test.want)
				}
			})
		}
	}
}

func TestUnitDetectionRuleRequestReflectedDescriptionClear(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleDescription": ""}
	for _, test := range []struct {
		name string
		rule map[string]interface{}
		want bool
	}{
		{name: "empty string", rule: map[string]interface{}{"DetectionRuleDescription": ""}, want: true},
		{name: "explicit null", rule: map[string]interface{}{"DetectionRuleDescription": nil}, want: true},
		{name: "absent", rule: map[string]interface{}{}, want: true},
		{name: "stale value", rule: map[string]interface{}{"DetectionRuleDescription": "old"}, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := detectionRuleRequestReflected(test.rule, request); got != test.want {
				t.Fatalf("reflected = %v, want %v", got, test.want)
			}
		})
	}
}

func TestUnitDetectionRuleRequestReflectedNilSentinel(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleName": "<nil>"}
	for _, test := range []struct {
		name string
		rule map[string]interface{}
		want bool
	}{
		{name: "missing field", rule: map[string]interface{}{}, want: false},
		{name: "explicit null", rule: map[string]interface{}{"DetectionRuleName": nil}, want: false},
		{name: "literal string", rule: map[string]interface{}{"DetectionRuleName": "<nil>"}, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := detectionRuleRequestReflected(test.rule, request); got != test.want {
				t.Fatalf("reflected = %v, want %v", got, test.want)
			}
		})
	}
}

func TestUnitDetectionRuleRestoreComputedDefaults(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleName": "managed", "DetectionRuleStatus": "testing"}
	managedRequest := detectionRuleCopyRequest(request)
	template := map[string]interface{}{
		"DetectionRuleStatus":          "disabled",
		"DetectionExpressionType":      "sql",
		"AlertThresholdCount":          float64(10),
		"AlertThresholdGroup":          "[\"alert_type\",\"ip\"]",
		"ScheduleMaxRetries":           float64(3),
		"ScheduleMaxTimeout":           float64(60),
		"DetectionRuleDescription":     "must remain removed",
		"DetectionRuleTemplateId":      "template-a",
		"DetectionRuleTemplateVersion": "v1.0.0",
	}
	detectionRuleRestoreComputedDefaults(request, managedRequest, template)
	for _, target := range []map[string]interface{}{request, managedRequest} {
		for key, want := range map[string]interface{}{
			"DetectionRuleStatus":     "testing",
			"DetectionExpressionType": "sql",
			"AlertThresholdCount":     float64(10),
			"AlertThresholdGroup":     "[\"alert_type\",\"ip\"]",
		} {
			if got := target[key]; got != want {
				t.Fatalf("%s = %#v, want %#v", key, got, want)
			}
		}
		if _, ok := target["DetectionRuleDescription"]; ok {
			t.Fatalf("ordinary optional description was restored: %#v", target["DetectionRuleDescription"])
		}
		for _, key := range []string{"ScheduleMaxRetries", "ScheduleMaxTimeout"} {
			if _, ok := target[key]; ok {
				t.Fatalf("retained scheduling field %s was restored from the template: %#v", key, target[key])
			}
		}
	}
}

func TestUnitDetectionRulePreserveRetainedScheduling(t *testing.T) {
	current := map[string]interface{}{"ScheduleMaxRetries": float64(5), "ScheduleMaxTimeout": "120"}
	for _, test := range []struct {
		name    string
		retries types.Int64
		timeout types.Int64
	}{
		{name: "null plan", retries: types.Int64Null(), timeout: types.Int64Null()},
		{name: "unknown plan", retries: types.Int64Unknown(), timeout: types.Int64Unknown()},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := map[string]interface{}{}
			managedRequest := map[string]interface{}{}
			detectionRulePreserveRetainedInt64(request, managedRequest, current, "ScheduleMaxRetries", test.retries)
			detectionRulePreserveRetainedInt64(request, managedRequest, current, "ScheduleMaxTimeout", test.timeout)
			for _, target := range []map[string]interface{}{request, managedRequest} {
				if target["ScheduleMaxRetries"] != int64(5) || target["ScheduleMaxTimeout"] != int64(120) {
					t.Fatalf("retained scheduling request = %#v, want 5/120", target)
				}
			}
		})
	}
	request := map[string]interface{}{"ScheduleMaxRetries": int64(7), "ScheduleMaxTimeout": int64(180)}
	managedRequest := detectionRuleCopyRequest(request)
	detectionRulePreserveRetainedInt64(request, managedRequest, current, "ScheduleMaxRetries", types.Int64Value(7))
	detectionRulePreserveRetainedInt64(request, managedRequest, current, "ScheduleMaxTimeout", types.Int64Value(180))
	if request["ScheduleMaxRetries"] != int64(7) || request["ScheduleMaxTimeout"] != int64(180) {
		t.Fatalf("explicit scheduling values were overwritten: %#v", request)
	}
}

func TestUnitDetectionRulePreserveRetainedAlerts(t *testing.T) {
	current := map[string]interface{}{"AlertType": "WebShell", "AlertLevel": "3"}
	for _, test := range []struct {
		name       string
		alertType  types.String
		alertLevel types.String
	}{
		{name: "null plan", alertType: types.StringNull(), alertLevel: types.StringNull()},
		{name: "unknown plan", alertType: types.StringUnknown(), alertLevel: types.StringUnknown()},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := map[string]interface{}{}
			managedRequest := map[string]interface{}{}
			detectionRulePreserveRetainedString(request, managedRequest, current, "AlertType", test.alertType)
			detectionRulePreserveRetainedString(request, managedRequest, current, "AlertLevel", test.alertLevel)
			for _, target := range []map[string]interface{}{request, managedRequest} {
				if target["AlertType"] != "WebShell" || target["AlertLevel"] != "3" {
					t.Fatalf("retained alert request = %#v, want WebShell/3", target)
				}
			}
		})
	}
	request := map[string]interface{}{"AlertType": "Other", "AlertLevel": "4"}
	managedRequest := detectionRuleCopyRequest(request)
	detectionRulePreserveRetainedString(request, managedRequest, current, "AlertType", types.StringValue("Other"))
	detectionRulePreserveRetainedString(request, managedRequest, current, "AlertLevel", types.StringValue("4"))
	if request["AlertType"] != "Other" || request["AlertLevel"] != "4" {
		t.Fatalf("explicit alert values were overwritten: %#v", request)
	}
}

func TestUnitDetectionRulePreserveUpdateFields(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleName": "managed"}
	current := map[string]interface{}{
		"DetectionExpressionContent": "select * from logs",
		"LogCategoryId":              "cat-a",
		"EntityMappings":             []interface{}{map[string]interface{}{"NormalizationSchemaId": "host"}},
		"AlertName":                  "alert-name",
	}
	template := map[string]interface{}{
		"DetectionExpressionContent": "template content must not replace current",
		"ScheduleExpression":         "5m",
		"AlertDescription":           "template-description",
	}
	if err := detectionRulePreserveUpdateFields(request, current, template); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"DetectionRuleName":          "managed",
		"DetectionExpressionContent": "select * from logs",
		"LogCategoryId":              "cat-a",
		"EntityMappings":             `[{"NormalizationSchemaId":"host"}]`,
		"AlertName":                  "alert-name",
		"ScheduleExpression":         "5m",
		"AlertDescription":           "template-description",
	} {
		if got := request[key]; got != want {
			t.Fatalf("%s = %#v, want %#v", key, got, want)
		}
	}
}

func TestUnitDetectionRuleVisibilityBudget(t *testing.T) {
	if got := detectionRuleVisibilityBudget(context.Background(), 30*time.Second); got != 30*time.Second {
		t.Fatalf("fallback budget = %v, want 30s", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if got := detectionRuleVisibilityBudget(ctx, 30*time.Second); got <= 30*time.Second {
		t.Fatalf("deadline budget = %v, want the remaining operation timeout", got)
	}
}

func TestUnitDetectionRuleWaitUpdatedStaleDeadline(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleId": "rule-a", "AlertLevel": "3"}
	fetch := func(context.Context) (map[string]interface{}, error) {
		return map[string]interface{}{"DetectionRuleId": "rule-a", "AlertLevel": "4"}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	rule, err := detectionRuleWaitUpdatedWithFetch(ctx, "rule-a", request, fetch, 20*time.Millisecond, time.Millisecond)
	if err == nil || rule != nil {
		t.Fatalf("stale deadline returned rule = %v, err = %v; want nil and an error", rule, err)
	}
}

func TestUnitDetectionRuleCompensationTimeout(t *testing.T) {
	if got := detectionRuleCompensationTimeout(context.Background(), 2*time.Second); got != 2*time.Second {
		t.Fatalf("fallback compensation timeout = %v, want 2s", got)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	remaining := detectionRuleCompensationTimeout(ctx, 2*time.Second)
	cancel()
	if remaining <= 0 || remaining > time.Second {
		t.Fatalf("remaining compensation timeout = %v, want within the original operation deadline", remaining)
	}
	expired, cancelExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelExpired()
	if got := detectionRuleCompensationTimeout(expired, 2*time.Second); got >= 0 {
		t.Fatalf("expired compensation timeout = %v, want no remaining budget", got)
	}
}

func TestUnitDetectionRuleUpdateNotSentDetail(t *testing.T) {
	cause := errors.New("disable deadline exceeded")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := detectionRuleUpdateNotSentDetail(ctx, cause); !strings.Contains(got, "main UpdateDetectionRule request was not sent") {
		t.Fatalf("deadline detail = %q, want explicit main-update-not-sent evidence", got)
	}
	if got := detectionRuleUpdateNotSentDetail(context.Background(), cause); got != cause.Error() {
		t.Fatalf("ordinary failure detail = %q, want the original error", got)
	}
}

func TestUnitDetectionRuleWaitUpdatedConfirmedAbsence(t *testing.T) {
	calls := 0
	fetch := func(context.Context) (map[string]interface{}, error) {
		calls++
		return nil, nil
	}
	rule, err := detectionRuleWaitUpdatedWithFetch(context.Background(), "rule-a", map[string]interface{}{"DetectionRuleId": "rule-a"}, fetch, time.Second, time.Millisecond)
	if err == nil || rule != nil || calls != 1 || !strings.Contains(err.Error(), "confirmed absent") {
		t.Fatalf("confirmed absence returned rule = %v, calls = %d, err = %v; want one read and an immediate error", rule, calls, err)
	}
}

func TestUnitDetectionRuleWaitUpdatedComputedDefaults(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleId": "rule-a", "DetectionRuleName": "name"}
	rule := map[string]interface{}{
		"DetectionRuleId":    "rule-a",
		"DetectionRuleName":  "name",
		"ScheduleMaxRetries": float64(3),
		"ScheduleMaxTimeout": float64(60),
	}
	calls := 0
	fetch := func(context.Context) (map[string]interface{}, error) {
		calls++
		return rule, nil
	}
	got, err := detectionRuleWaitUpdatedWithFetch(context.Background(), "rule-a", request, fetch, time.Second, time.Millisecond)
	if err != nil || got == nil || calls != 1 {
		t.Fatalf("computed scheduling defaults returned rule = %v, calls = %d, err = %v; want the first response", got, calls, err)
	}
}

func TestUnitDetectionRuleComputedRemovalsReflected(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleId": "rule-a", "DetectionRuleName": "name"}
	for _, test := range []struct {
		name string
		rule map[string]interface{}
		want bool
	}{
		{name: "old computed value", rule: map[string]interface{}{"DetectionRuleStatus": "enabled"}, want: false},
		{name: "non scheduling rule type default", rule: map[string]interface{}{"DetectionRuleType": "custom"}, want: false},
		{name: "non scheduling status default", rule: map[string]interface{}{"DetectionRuleStatus": "disabled"}, want: false},
		{name: "non scheduling expression default", rule: map[string]interface{}{"DetectionExpressionType": "sql"}, want: false},
		{name: "non scheduling count default", rule: map[string]interface{}{"AlertThresholdCount": float64(10)}, want: false},
		{name: "non scheduling group default", rule: map[string]interface{}{"AlertThresholdGroup": "[\"alert_type\",\"ip\"]"}, want: false},
		{name: "old schedule retries", rule: map[string]interface{}{"ScheduleMaxRetries": float64(5)}, want: false},
		{name: "old schedule timeout", rule: map[string]interface{}{"ScheduleMaxTimeout": float64(120)}, want: false},
		{name: "default retries and old timeout", rule: map[string]interface{}{"ScheduleMaxRetries": float64(3), "ScheduleMaxTimeout": float64(120)}, want: false},
		{name: "old retries and default timeout", rule: map[string]interface{}{"ScheduleMaxRetries": float64(5), "ScheduleMaxTimeout": float64(60)}, want: false},
		{name: "computed scheduling defaults", rule: map[string]interface{}{"ScheduleMaxRetries": float64(3), "ScheduleMaxTimeout": float64(60)}, want: true},
		{name: "computed null", rule: map[string]interface{}{"DetectionRuleStatus": nil}, want: true},
		{name: "computed empty", rule: map[string]interface{}{"DetectionRuleStatus": ""}, want: true},
		{name: "computed absent", rule: map[string]interface{}{}, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := detectionRuleOptionalRemovalsReflected(test.rule, request); got != test.want {
				t.Fatalf("reflected = %v, want %v", got, test.want)
			}
		})
	}
}

func TestUnitDetectionRuleOptionalRemovalsReflected(t *testing.T) {
	request := map[string]interface{}{"DetectionRuleId": "rule-a", "DetectionRuleName": "name"}
	for _, test := range []struct {
		name  string
		key   string
		value string
	}{
		{name: "description", key: "DetectionRuleDescription", value: "old description"},
		{name: "alert type mapping", key: "AlertTypeMapping", value: "tf-testacc-type-v2"},
		{name: "alert level mapping", key: "AlertLevelMapping", value: "3"},
		{name: "alert attck mapping", key: "AlertAttCkMapping", value: "tf-testacc-attck-v2"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stale := map[string]interface{}{"DetectionRuleId": "rule-a", "DetectionRuleName": "name", test.key: test.value}
			if detectionRuleOptionalRemovalsReflected(stale, request) {
				t.Fatalf("stale %s must not be treated as cleared", test.key)
			}
		})
	}
	retainedAlerts := map[string]interface{}{
		"DetectionRuleId":   "rule-a",
		"DetectionRuleName": "name",
		"AlertType":         "WebShell",
		"AlertLevel":        "3",
	}
	if !detectionRuleOptionalRemovalsReflected(retainedAlerts, request) {
		t.Fatalf("service-retained alert fields must be accepted when they were not sent")
	}
	retainedAlerts["AlertTypeMapping"] = "stale"
	if detectionRuleOptionalRemovalsReflected(retainedAlerts, request) {
		t.Fatalf("retained alert fields must not hide a stale mapping")
	}
	for _, cleared := range []map[string]interface{}{
		{"DetectionRuleId": "rule-a", "DetectionRuleName": "name", "AlertTypeMapping": ""},
		{"DetectionRuleId": "rule-a", "DetectionRuleName": "name", "AlertTypeMapping": nil},
		{"DetectionRuleId": "rule-a", "DetectionRuleName": "name"},
	} {
		if !detectionRuleOptionalRemovalsReflected(cleared, request) {
			t.Fatalf("cleared optional value was not accepted: %#v", cleared)
		}
	}
}

func TestUnitDetectionRuleStatePreservesRequiredEmptyStrings(t *testing.T) {
	state := detectionRuleState(map[string]interface{}{
		"DetectionRuleName":            "",
		"AlertThresholdPeriod":         "",
		"DetectionRuleTemplateId":      "",
		"DetectionRuleTemplateVersion": "",
		"DetectionRuleDescription":     "",
		"AlertTypeMapping":             "",
		"AlertLevelMapping":            nil,
	})
	for name, value := range map[string]types.String{
		"DetectionRuleName":            state.DetectionRuleName,
		"AlertThresholdPeriod":         state.AlertThresholdPeriod,
		"DetectionRuleTemplateId":      state.DetectionRuleTemplateId,
		"DetectionRuleTemplateVersion": state.DetectionRuleTemplateVersion,
	} {
		if value.IsNull() || value.IsUnknown() || value.ValueString() != "" {
			t.Fatalf("%s = %v, want a known empty string", name, value)
		}
	}
	for name, value := range map[string]types.String{
		"DetectionRuleDescription": state.DetectionRuleDescription,
		"AlertTypeMapping":         state.AlertTypeMapping,
		"AlertLevelMapping":        state.AlertLevelMapping,
		"AlertAttCkMapping":        state.AlertAttCkMapping,
	} {
		if !value.IsNull() {
			t.Fatalf("optional empty %s = %v, want null", name, value)
		}
	}
}

func TestUnitDetectionRuleNullUnknown(t *testing.T) {
	model := detectionRuleResourceModel{
		AlertType:           types.StringUnknown(),
		AlertTypeMapping:    types.StringUnknown(),
		DetectionRuleStatus: types.StringUnknown(),
		ScheduleMaxRetries:  types.Int64Unknown(),
		DetectionRuleName:   types.StringValue("unchanged"),
	}
	detectionRuleNullUnknown(&model)
	for name, value := range map[string]types.String{
		"AlertType": model.AlertType, "AlertTypeMapping": model.AlertTypeMapping, "DetectionRuleStatus": model.DetectionRuleStatus,
	} {
		if !value.IsNull() {
			t.Fatalf("%s = %v, want null", name, value)
		}
	}
	if !model.ScheduleMaxRetries.IsNull() || model.DetectionRuleName.ValueString() != "unchanged" {
		t.Fatalf("unexpected model conversion: %#v", model)
	}
}

func TestUnitDetectionRuleUnknownCreateDiagnostic(t *testing.T) {
	plan := detectionRuleResourceModel{
		DetectionRuleName:            types.StringValue("same-name"),
		DetectionRuleTemplateId:      types.StringValue("apt_shell_execution"),
		DetectionRuleTemplateVersion: types.StringValue("v1.0.0"),
	}
	message := detectionRuleUnknownCreateDiagnostic(context.Canceled, plan)
	for _, expected := range []string{"no listed rule was adopted", "same-name", "apt_shell_execution", "import that exact ID"} {
		if !strings.Contains(message, expected) {
			t.Fatalf("diagnostic %q does not contain %q", message, expected)
		}
	}
}

func TestUnitDetectionRuleWaitVisibleError(t *testing.T) {
	calls := 0
	want := fmt.Errorf("AccessDenied")
	rule, diags := detectionRuleWaitVisibleWithFetch(context.Background(), "rule-a", func(context.Context) (map[string]interface{}, error) {
		calls++
		return nil, want
	}, time.Millisecond)
	if rule != nil || !diags.HasError() {
		t.Fatalf("rule = %v, diagnostics = %v; want nil and an error", rule, diags)
	}
	if calls != 1 {
		t.Fatalf("fetch calls = %d, want 1", calls)
	}
	if !strings.Contains(diags[0].Detail(), want.Error()) {
		t.Fatalf("diagnostic %q does not contain %q", diags[0].Detail(), want)
	}
}

func TestUnitDetectionRuleWaitVisibleEventually(t *testing.T) {
	calls := 0
	rule, diags := detectionRuleWaitVisibleWithFetch(context.Background(), "rule-a", func(context.Context) (map[string]interface{}, error) {
		calls++
		if calls == 1 {
			return nil, nil
		}
		return map[string]interface{}{"DetectionRuleId": "rule-a"}, nil
	}, time.Millisecond)
	if diags.HasError() || rule == nil || rule["DetectionRuleId"] != "rule-a" {
		t.Fatalf("rule = %v, diagnostics = %v; want rule-a and no error", rule, diags)
	}
	if calls != 2 {
		t.Fatalf("fetch calls = %d, want 2", calls)
	}
}

func TestUnitDetectionRulePreCancelNotSent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service := &Service{}
	response, err := service.detectionRuleCall(ctx, "cn-hangzhou", "CreateDetectionRule", detectionRuleRequestBase("cn-hangzhou"), helper.NonIdempotentWritePolicy(), time.Second)
	if response != nil {
		t.Fatalf("response = %v, want nil", response)
	}
	if !errors.Is(err, client.ErrRpcRequestNotSent) {
		t.Fatalf("error = %v, want ErrRpcRequestNotSent", err)
	}
	if detectionRuleWriteOutcomeUnknown(err) {
		t.Fatalf("pre-send cancellation must not be classified as an unknown create")
	}
}

func TestUnitDetectionRuleLifecycleWire(t *testing.T) {
	template := map[string]interface{}{
		"DetectionRuleId":              "template-a",
		"DetectionRuleTemplateId":      "template-a",
		"DetectionRuleTemplateVersion": "v1.0.0",
		"DetectionRuleType":            "custom_template",
		"DetectionRuleStatus":          "disabled",
		"DetectionExpressionType":      "sql",
		"DetectionExpressionContent":   "select * from logs",
		"AlertThresholdCount":          float64(10),
		"AlertThresholdGroup":          "[\"alert_type\",\"ip\"]",
		"ScheduleMaxRetries":           float64(3),
		"ScheduleMaxTimeout":           float64(60),
		"ScheduleBeginTime":            float64(1733269771123),
		"EntityMappings":               []interface{}{map[string]interface{}{"NormalizationSchemaId": "host"}},
	}
	var current map[string]interface{}
	forms := make([]url.Values, 0, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		forms = append(forms, r.Form)
		action := r.Form.Get("Action")
		switch action {
		case "CreateDetectionRule":
			current = detectionRuleWireRuleFromForm(template, r.Form)
			current["DetectionRuleId"] = "rule-a"
			current["DetectionRuleStatus"] = "disabled"
			current["CreateTime"] = time.Now().UnixMilli()
			detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRuleId": "rule-a"})
		case "ListDetectionRules":
			if r.Form.Get("DetectionRuleType") == "custom_template" {
				detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{template}, "TotalCount": 1})
				return
			}
			if current == nil {
				detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{}, "TotalCount": 0})
				return
			}
			visible := detectionRuleWireCopyRule(current)
			delete(visible, "DetectionExpressionContent")
			detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{visible}, "TotalCount": 1})
		case "UpdateDetectionRule":
			updatedRule := detectionRuleWireRuleFromForm(template, r.Form)
			if values, sent := r.Form["DetectionRuleDescription"]; sent && len(values) == 1 && values[0] == "" {
				delete(updatedRule, "DetectionRuleDescription")
			}
			for _, key := range []string{"AlertType", "AlertLevel"} {
				if _, sent := r.Form[key]; !sent {
					updatedRule[key] = current[key]
				}
			}
			current = updatedRule
			current["DetectionRuleId"] = "rule-a"
			current["CreateTime"] = time.Now().UnixMilli()
			detectionRuleWireWriteJSON(w, map[string]interface{}{})
		case "DeleteDetectionRule":
			if fmt.Sprint(current["DetectionRuleStatus"]) != "disabled" {
				http.Error(w, "testing/enabled rules must be disabled before deletion", http.StatusForbidden)
				return
			}
			current = nil
			detectionRuleWireWriteJSON(w, map[string]interface{}{})
		default:
			t.Errorf("unexpected Action %q", action)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return endpoint }
	t.Cleanup(func() { detectionRuleEndpoint = previousEndpoint })
	client := newDetectionRuleWireClient(t)
	ctx := context.Background()
	ruleResource := &detectionRuleResource{}
	var configureResponse frameworkresource.ConfigureResponse
	ruleResource.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: client}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResponse.Diagnostics)
	}
	var schemaResponse frameworkresource.SchemaResponse
	ruleResource.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResponse)
	initial := detectionRuleResourceModel{
		Timeouts: frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		DetectionRuleName:            types.StringValue("name"),
		DetectionRuleDescription:     types.StringValue("description"),
		DetectionRuleType:            types.StringValue("custom"),
		DetectionRuleStatus:          types.StringValue("testing"),
		DetectionExpressionType:      types.StringValue("playbook"),
		AlertType:                    types.StringValue("WebShell"),
		AlertLevel:                   types.StringValue("4"),
		AlertThresholdPeriod:         types.StringValue("5m"),
		AlertThresholdCount:          types.Int64Value(20),
		AlertThresholdGroup:          types.StringValue("[\"alert_type\"]"),
		AlertTypeMapping:             types.StringValue("type"),
		AlertLevelMapping:            types.StringValue("4"),
		AlertAttCkMapping:            types.StringValue("attack"),
		ScheduleMaxRetries:           types.Int64Value(5),
		ScheduleMaxTimeout:           types.Int64Value(120),
		DetectionRuleTemplateId:      types.StringValue("template-a"),
		DetectionRuleTemplateVersion: types.StringValue("v1.0.0"),
	}
	plan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := plan.Set(ctx, initial); diags.HasError() {
		t.Fatalf("build create plan: %v", diags)
	}
	createResponse := frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
	ruleResource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, &createResponse)
	if createResponse.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResponse.Diagnostics)
	}
	updated := initial
	updated.DetectionRuleName = types.StringValue("name-updated")
	updated.DetectionRuleDescription = types.StringNull()
	updated.DetectionRuleStatus = types.StringNull()
	updated.DetectionExpressionType = types.StringNull()
	updated.AlertType = types.StringNull()
	updated.AlertLevel = types.StringNull()
	updated.AlertThresholdPeriod = types.StringValue("10m")
	updated.AlertThresholdCount = types.Int64Null()
	updated.AlertThresholdGroup = types.StringNull()
	updated.AlertTypeMapping = types.StringNull()
	updated.AlertLevelMapping = types.StringNull()
	updated.AlertAttCkMapping = types.StringNull()
	updated.ScheduleMaxRetries = types.Int64Null()
	updated.ScheduleMaxTimeout = types.Int64Null()
	updatedPlan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := updatedPlan.Set(ctx, updated); diags.HasError() {
		t.Fatalf("build update plan: %v", diags)
	}
	updateResponse := frameworkresource.UpdateResponse{State: createResponse.State}
	ruleResource.Update(ctx, frameworkresource.UpdateRequest{Plan: updatedPlan, State: createResponse.State}, &updateResponse)
	if updateResponse.Diagnostics.HasError() {
		queries := make([]map[string]string, 0, len(forms))
		for _, form := range forms {
			queries = append(queries, map[string]string{
				"Action": form.Get("Action"), "DetectionRuleType": form.Get("DetectionRuleType"),
				"DetectionRuleId": form.Get("DetectionRuleId"), "DetectionRuleTemplateVersion": form.Get("DetectionRuleTemplateVersion"),
			})
		}
		t.Fatalf("update: %v; query identities = %v", updateResponse.Diagnostics, queries)
	}
	deleteResponse := frameworkresource.DeleteResponse{}
	ruleResource.Delete(ctx, frameworkresource.DeleteRequest{State: updateResponse.State}, &deleteResponse)
	if deleteResponse.Diagnostics.HasError() {
		t.Fatalf("delete: %v", deleteResponse.Diagnostics)
	}
	actions := make([]string, len(forms))
	for index, form := range forms {
		actions[index] = form.Get("Action")
	}
	wantActions := []string{"CreateDetectionRule", "ListDetectionRules", "ListDetectionRules", "UpdateDetectionRule", "ListDetectionRules", "ListDetectionRules", "ListDetectionRules", "UpdateDetectionRule", "ListDetectionRules", "UpdateDetectionRule", "ListDetectionRules", "UpdateDetectionRule", "ListDetectionRules", "ListDetectionRules", "UpdateDetectionRule", "ListDetectionRules", "DeleteDetectionRule", "ListDetectionRules", "ListDetectionRules"}
	if strings.Join(actions, ",") != strings.Join(wantActions, ",") {
		t.Fatalf("actions = %v, want %v", actions, wantActions)
	}
	createForm := forms[0]
	if createForm.Get("AlertThresholdCount") != "20" || createForm.Get("DetectionRuleStatus") != "disabled" || createForm.Get("DetectionRuleType") != "custom" {
		t.Fatalf("create form = %v", createForm)
	}
	if got := forms[3].Get("DetectionRuleStatus"); got != "testing" {
		t.Fatalf("post-create status = %q, want testing", got)
	}
	updateForm := forms[9]
	for key, want := range map[string]string{
		"DetectionRuleName":          "name-updated",
		"DetectionRuleType":          "custom",
		"AlertType":                  "WebShell",
		"AlertLevel":                 "4",
		"DetectionRuleStatus":        "disabled",
		"DetectionExpressionType":    "sql",
		"DetectionExpressionContent": "select * from logs",
		"AlertThresholdCount":        "10",
		"AlertThresholdGroup":        "[\"alert_type\",\"ip\"]",
		"ScheduleMaxRetries":         "5",
		"ScheduleMaxTimeout":         "120",
		"ScheduleBeginTime":          "1733269771123",
		"EntityMappings":             `[{"NormalizationSchemaId":"host"}]`,
	} {
		if got := updateForm.Get(key); got != want {
			t.Fatalf("update %s = %q, want %q; form = %v", key, got, want, updateForm)
		}
	}
	for _, key := range []string{"DetectionRuleDescription", "AlertTypeMapping", "AlertLevelMapping", "AlertAttCkMapping"} {
		if values, present := updateForm[key]; !present || len(values) != 1 || values[0] != "" {
			t.Fatalf("removed field %s was not sent as one empty value: %v", key, updateForm)
		}
	}
	var updateState detectionRuleResourceModel
	if diags := updateResponse.State.Get(ctx, &updateState); diags.HasError() {
		t.Fatalf("read update state: %v", diags)
	}
	restoreForm := forms[11]
	if got := restoreForm.Get("DetectionRuleStatus"); got != "testing" {
		t.Fatalf("restore status = %q, want testing", got)
	}
	if got := restoreForm.Get("DetectionRuleName"); got != "name-updated" {
		t.Fatalf("restore name = %q, want name-updated", got)
	}
	if _, present := restoreForm["DetectionRuleDescription"]; present {
		t.Fatalf("restore reintroduced the cleared description: %v", restoreForm)
	}
	if updateState.DetectionRuleStatus.ValueString() != "testing" {
		t.Fatalf("update status = %q, want the pre-update testing state", updateState.DetectionRuleStatus.ValueString())
	}
	if updateState.AlertType.ValueString() != "WebShell" || updateState.AlertLevel.ValueString() != "4" {
		t.Fatalf("retained alert state = %q/%q, want WebShell/4", updateState.AlertType.ValueString(), updateState.AlertLevel.ValueString())
	}
	if updateState.ScheduleMaxRetries.ValueInt64() != 5 || updateState.ScheduleMaxTimeout.ValueInt64() != 120 {
		t.Fatalf("retained scheduling state = %d/%d, want 5/120", updateState.ScheduleMaxRetries.ValueInt64(), updateState.ScheduleMaxTimeout.ValueInt64())
	}
	for name, value := range map[string]types.String{
		"AlertTypeMapping": updateState.AlertTypeMapping, "AlertLevelMapping": updateState.AlertLevelMapping, "AlertAttCkMapping": updateState.AlertAttCkMapping,
	} {
		if !value.IsNull() {
			t.Fatalf("cleared mapping %s = %v, want null", name, value)
		}
	}
	if forms[6].Get("DetectionRuleType") != "custom_template" || forms[6].Get("DetectionRuleId") != "template-a" {
		t.Fatalf("template query form = %v", forms[6])
	}
}

func TestUnitDetectionRuleCreateReadbackFailureState(t *testing.T) {
	var createForm url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "CreateDetectionRule":
			createForm = r.Form
			detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRuleId": "rule-a"})
		case "ListDetectionRules":
			http.Error(w, "readback denied", http.StatusBadRequest)
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return endpoint }
	t.Cleanup(func() { detectionRuleEndpoint = previousEndpoint })
	ruleResource := &detectionRuleResource{}
	ctx := context.Background()
	var configureResponse frameworkresource.ConfigureResponse
	ruleResource.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: newDetectionRuleWireClient(t)}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResponse.Diagnostics)
	}
	var schemaResponse frameworkresource.SchemaResponse
	ruleResource.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResponse)
	initial := detectionRuleResourceModel{
		Timeouts:                     frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType})},
		DetectionRuleName:            types.StringValue("name"),
		DetectionRuleType:            types.StringValue("custom"),
		DetectionRuleStatus:          types.StringValue("enabled"),
		AlertThresholdPeriod:         types.StringValue("5m"),
		DetectionRuleTemplateId:      types.StringValue("template-a"),
		DetectionRuleTemplateVersion: types.StringValue("v1.0.0"),
	}
	plan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := plan.Set(ctx, initial); diags.HasError() {
		t.Fatalf("build create plan: %v", diags)
	}
	createResponse := frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
	ruleResource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, &createResponse)
	if !createResponse.Diagnostics.HasError() {
		t.Fatal("create succeeded despite failed visibility readback")
	}
	var state detectionRuleResourceModel
	if diags := createResponse.State.Get(ctx, &state); diags.HasError() {
		t.Fatalf("read checkpoint state: %v", diags)
	}
	if state.Id.ValueString() != "rule-a" || state.DetectionRuleStatus.ValueString() != "disabled" {
		t.Fatalf("checkpoint ID/status = %q/%q, want rule-a/disabled", state.Id.ValueString(), state.DetectionRuleStatus.ValueString())
	}
	if createForm.Get("DetectionRuleStatus") != "disabled" {
		t.Fatalf("create status = %q, want disabled", createForm.Get("DetectionRuleStatus"))
	}
}

func TestUnitDetectionRuleEnabledLifecycleWire(t *testing.T) {
	template := map[string]interface{}{
		"DetectionRuleId":              "template-a",
		"DetectionRuleTemplateId":      "template-a",
		"DetectionRuleTemplateVersion": "v1.0.0",
		"DetectionRuleType":            "custom_template",
		"DetectionExpressionType":      "sql",
		"DetectionExpressionContent":   "select * from logs",
		"AlertThresholdCount":          float64(10),
		"AlertThresholdGroup":          "[\"alert_type\",\"ip\"]",
		"ScheduleMaxRetries":           float64(3),
		"ScheduleMaxTimeout":           float64(60),
	}
	var current map[string]interface{}
	var createForm url.Values
	updateForms := make([]url.Values, 0, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "CreateDetectionRule":
			createForm = r.Form
			current = detectionRuleWireRuleFromForm(template, r.Form)
			current["DetectionRuleId"] = "rule-a"
			current["DetectionRuleStatus"] = "disabled"
			detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRuleId": "rule-a"})
		case "ListDetectionRules":
			if r.Form.Get("DetectionRuleType") == "custom_template" {
				detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{template}, "TotalCount": 1})
				return
			}
			if current == nil {
				detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{}, "TotalCount": 0})
				return
			}
			detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{current}, "TotalCount": 1})
		case "UpdateDetectionRule":
			updateForms = append(updateForms, r.Form)
			if fmt.Sprint(current["DetectionRuleStatus"]) == "enabled" && r.Form.Get("DetectionRuleStatus") != "disabled" {
				http.Error(w, "enabled rules must be disabled before modification", http.StatusBadRequest)
				return
			}
			current = detectionRuleWireRuleFromForm(template, r.Form)
			current["DetectionRuleId"] = "rule-a"
			detectionRuleWireWriteJSON(w, map[string]interface{}{})
		case "DeleteDetectionRule":
			if fmt.Sprint(current["DetectionRuleStatus"]) != "disabled" {
				http.Error(w, "enabled rules must be disabled before deletion", http.StatusForbidden)
				return
			}
			current = nil
			detectionRuleWireWriteJSON(w, map[string]interface{}{})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return endpoint }
	t.Cleanup(func() { detectionRuleEndpoint = previousEndpoint })
	ruleResource := &detectionRuleResource{}
	ctx := context.Background()
	var configureResponse frameworkresource.ConfigureResponse
	ruleResource.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: newDetectionRuleWireClient(t)}, &configureResponse)
	if configureResponse.Diagnostics.HasError() {
		t.Fatalf("configure resource: %v", configureResponse.Diagnostics)
	}
	var schemaResponse frameworkresource.SchemaResponse
	ruleResource.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResponse)
	initial := detectionRuleResourceModel{
		Timeouts:                     frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType})},
		DetectionRuleName:            types.StringValue("name"),
		DetectionRuleType:            types.StringValue("custom"),
		DetectionRuleStatus:          types.StringValue("enabled"),
		DetectionExpressionType:      types.StringValue("sql"),
		AlertType:                    types.StringValue("WebShell"),
		AlertLevel:                   types.StringValue("4"),
		AlertThresholdPeriod:         types.StringValue("5m"),
		AlertThresholdCount:          types.Int64Value(10),
		AlertThresholdGroup:          types.StringValue("[\"alert_type\",\"ip\"]"),
		ScheduleMaxRetries:           types.Int64Value(3),
		ScheduleMaxTimeout:           types.Int64Value(60),
		DetectionRuleTemplateId:      types.StringValue("template-a"),
		DetectionRuleTemplateVersion: types.StringValue("v1.0.0"),
	}
	plan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := plan.Set(ctx, initial); diags.HasError() {
		t.Fatalf("build create plan: %v", diags)
	}
	createResponse := frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResponse.Schema}}
	ruleResource.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, &createResponse)
	if createResponse.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResponse.Diagnostics)
	}
	if createForm.Get("DetectionRuleStatus") != "disabled" {
		t.Fatalf("create status = %q, want disabled", createForm.Get("DetectionRuleStatus"))
	}
	if got := createForm.Get("AlertThresholdGroup"); got != `["alert_type","ip"]` {
		t.Fatalf("create alert threshold group = %q, want JSON string array", got)
	}
	if len(updateForms) != 1 || updateForms[0].Get("DetectionRuleStatus") != "enabled" {
		t.Fatalf("post-create updates = %v, want one enable request", updateForms)
	}
	updated := initial
	updated.DetectionRuleName = types.StringValue("name-updated")
	updated.AlertLevel = types.StringValue("5")
	updated.DetectionRuleStatus = types.StringUnknown()
	updatedPlan := tfsdk.Plan{Schema: schemaResponse.Schema}
	if diags := updatedPlan.Set(ctx, updated); diags.HasError() {
		t.Fatalf("build update plan: %v", diags)
	}
	updateResponse := frameworkresource.UpdateResponse{State: createResponse.State}
	ruleResource.Update(ctx, frameworkresource.UpdateRequest{Plan: updatedPlan, State: createResponse.State}, &updateResponse)
	if updateResponse.Diagnostics.HasError() {
		t.Fatalf("update: %v", updateResponse.Diagnostics)
	}
	wantStatuses := []string{"enabled", "disabled", "disabled", "enabled"}
	wantNames := []string{"name", "name", "name-updated", "name-updated"}
	if len(updateForms) != len(wantStatuses) {
		t.Fatalf("update count = %d, want %d", len(updateForms), len(wantStatuses))
	}
	for i, form := range updateForms {
		if got := form.Get("DetectionRuleStatus"); got != wantStatuses[i] {
			t.Fatalf("update %d status = %q, want %q", i, got, wantStatuses[i])
		}
		if got := form.Get("DetectionRuleName"); got != wantNames[i] {
			t.Fatalf("update %d name = %q, want %q", i, got, wantNames[i])
		}
		if got := form.Get("AlertThresholdGroup"); got != `["alert_type","ip"]` {
			t.Fatalf("update %d alert threshold group = %q, want JSON string array", i, got)
		}
	}
	var updateState detectionRuleResourceModel
	if diags := updateResponse.State.Get(ctx, &updateState); diags.HasError() {
		t.Fatalf("read update state: %v", diags)
	}
	if updateState.DetectionRuleStatus.ValueString() != "enabled" || updateState.DetectionRuleName.ValueString() != "name-updated" || updateState.AlertLevel.ValueString() != "5" {
		t.Fatalf("unexpected final state: %#v", updateState)
	}
	deleteResponse := frameworkresource.DeleteResponse{}
	ruleResource.Delete(ctx, frameworkresource.DeleteRequest{State: updateResponse.State}, &deleteResponse)
	if deleteResponse.Diagnostics.HasError() {
		t.Fatalf("delete: %v", deleteResponse.Diagnostics)
	}
	if len(updateForms) != len(wantStatuses)+1 {
		t.Fatalf("update count after delete = %d, want %d", len(updateForms), len(wantStatuses)+1)
	}
	disableForDelete := updateForms[len(updateForms)-1]
	if got := disableForDelete.Get("DetectionRuleStatus"); got != "disabled" {
		t.Fatalf("delete precondition status = %q, want disabled", got)
	}
	if got := disableForDelete.Get("AlertThresholdGroup"); got != `["alert_type","ip"]` {
		t.Fatalf("delete precondition alert threshold group = %q, want JSON string array", got)
	}
}

func TestUnitDetectionRuleUpdateFailureCompensation(t *testing.T) {
	for _, originalStatus := range []string{"enabled", "testing"} {
		t.Run(originalStatus, func(t *testing.T) {
			template := map[string]interface{}{
				"DetectionRuleId":              "template-a",
				"DetectionRuleTemplateId":      "template-a",
				"DetectionRuleTemplateVersion": "v1.0.0",
				"DetectionRuleType":            "custom_template",
				"DetectionExpressionType":      "sql",
				"DetectionExpressionContent":   "select * from logs",
				"AlertThresholdCount":          float64(10),
				"AlertThresholdGroup":          "[\"alert_type\",\"ip\"]",
			}
			current := detectionRuleWireCopyRule(template)
			current["DetectionRuleId"] = "rule-a"
			current["DetectionRuleType"] = "custom"
			current["DetectionRuleName"] = "name"
			current["DetectionRuleStatus"] = originalStatus
			current["AlertThresholdPeriod"] = "5m"
			updateForms := make([]url.Values, 0, 3)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("parse form: %s", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				switch r.Form.Get("Action") {
				case "ListDetectionRules":
					if r.Form.Get("DetectionRuleType") == "custom_template" {
						detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{template}, "TotalCount": 1})
						return
					}
					detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{current}, "TotalCount": 1})
				case "UpdateDetectionRule":
					updateForms = append(updateForms, r.Form)
					switch len(updateForms) {
					case 1:
						if r.Form.Get("DetectionRuleStatus") != "disabled" {
							t.Errorf("disable request status = %q, want disabled", r.Form.Get("DetectionRuleStatus"))
						}
						current = detectionRuleWireRuleFromForm(template, r.Form)
						current["DetectionRuleId"] = "rule-a"
						detectionRuleWireWriteJSON(w, map[string]interface{}{})
					case 2:
						cancel()
						http.Error(w, "injected update failure", http.StatusInternalServerError)
					case 3:
						if r.Form.Get("DetectionRuleStatus") != originalStatus {
							t.Errorf("compensation request status = %q, want %s", r.Form.Get("DetectionRuleStatus"), originalStatus)
						}
						current = detectionRuleWireRuleFromForm(template, r.Form)
						current["DetectionRuleId"] = "rule-a"
						detectionRuleWireWriteJSON(w, map[string]interface{}{})
					default:
						t.Errorf("unexpected extra UpdateDetectionRule request: %v", r.Form)
						http.Error(w, "unexpected update", http.StatusBadRequest)
					}
				default:
					t.Errorf("unexpected Action %q", r.Form.Get("Action"))
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			endpoint := strings.TrimPrefix(server.URL, "http://")
			t.Setenv("NO_PROXY", endpoint)
			previousEndpoint := detectionRuleEndpoint
			detectionRuleEndpoint = func(string) string { return endpoint }
			t.Cleanup(func() { detectionRuleEndpoint = previousEndpoint })
			ruleResource := &detectionRuleResource{}
			var configureResponse frameworkresource.ConfigureResponse
			ruleResource.Configure(context.Background(), frameworkresource.ConfigureRequest{ProviderData: newDetectionRuleWireClient(t)}, &configureResponse)
			if configureResponse.Diagnostics.HasError() {
				t.Fatalf("configure resource: %v", configureResponse.Diagnostics)
			}
			var schemaResponse frameworkresource.SchemaResponse
			ruleResource.Schema(context.Background(), frameworkresource.SchemaRequest{}, &schemaResponse)
			initial := detectionRuleResourceModel{
				Timeouts:                     frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType})},
				Id:                           types.StringValue("rule-a"),
				DetectionRuleName:            types.StringValue("name"),
				DetectionRuleType:            types.StringValue("custom"),
				DetectionRuleStatus:          types.StringValue(originalStatus),
				DetectionExpressionType:      types.StringValue("sql"),
				AlertThresholdPeriod:         types.StringValue("5m"),
				AlertThresholdCount:          types.Int64Value(10),
				AlertThresholdGroup:          types.StringValue("[\"alert_type\",\"ip\"]"),
				DetectionRuleTemplateId:      types.StringValue("template-a"),
				DetectionRuleTemplateVersion: types.StringValue("v1.0.0"),
			}
			initialState := tfsdk.State{Schema: schemaResponse.Schema}
			if diags := initialState.Set(context.Background(), initial); diags.HasError() {
				t.Fatalf("build initial state: %v", diags)
			}
			updated := initial
			updated.DetectionRuleName = types.StringValue("name-updated")
			updated.DetectionRuleStatus = types.StringUnknown()
			updatedPlan := tfsdk.Plan{Schema: schemaResponse.Schema}
			if diags := updatedPlan.Set(context.Background(), updated); diags.HasError() {
				t.Fatalf("build update plan: %v", diags)
			}
			updateResponse := frameworkresource.UpdateResponse{State: initialState}
			ruleResource.Update(ctx, frameworkresource.UpdateRequest{Plan: updatedPlan, State: initialState}, &updateResponse)
			if !updateResponse.Diagnostics.HasError() {
				t.Fatal("update succeeded despite the injected modification failure")
			}
			if got := fmt.Sprint(current["DetectionRuleStatus"]); got != originalStatus {
				t.Fatalf("remote status after failed update = %q, want %s compensation", got, originalStatus)
			}
			wantStatuses := []string{"disabled", "disabled", originalStatus}
			if len(updateForms) != len(wantStatuses) {
				t.Fatalf("update count = %d, want %d; forms = %v", len(updateForms), len(wantStatuses), updateForms)
			}
			for index, want := range wantStatuses {
				if got := updateForms[index].Get("DetectionRuleStatus"); got != want {
					t.Fatalf("update %d status = %q, want %q", index, got, want)
				}
			}
			if got := updateForms[2].Get("DetectionRuleName"); got != "name" {
				t.Fatalf("compensation name = %q, want the last successfully stored name", got)
			}
		})
	}
}

func TestUnitDetectionRuleTestingStatusCompensation(t *testing.T) {
	template := map[string]interface{}{
		"DetectionRuleTemplateId":      "template-a",
		"DetectionRuleTemplateVersion": "v1.0.0",
		"DetectionExpressionContent":   "select * from logs",
	}
	current := map[string]interface{}{
		"DetectionRuleId":              "rule-a",
		"DetectionRuleName":            "name",
		"DetectionRuleType":            "custom",
		"DetectionRuleStatus":          "disabled",
		"DetectionRuleTemplateId":      "template-a",
		"DetectionRuleTemplateVersion": "v1.0.0",
		"AlertThresholdPeriod":         "5m",
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %s", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Form.Get("Action") {
		case "ListDetectionRules":
			detectionRuleWireWriteJSON(w, map[string]interface{}{"DetectionRules": []interface{}{current}, "TotalCount": 1})
		case "UpdateDetectionRule":
			if got := r.Form.Get("DetectionRuleStatus"); got != "testing" {
				t.Errorf("compensation status = %q, want testing", got)
			}
			current = detectionRuleWireRuleFromForm(template, r.Form)
			current["DetectionRuleId"] = "rule-a"
			detectionRuleWireWriteJSON(w, map[string]interface{}{})
		default:
			t.Errorf("unexpected Action %q", r.Form.Get("Action"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	endpoint := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("NO_PROXY", endpoint)
	previousEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return endpoint }
	t.Cleanup(func() { detectionRuleEndpoint = previousEndpoint })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := detectionRuleRestoreStatus(ctx, NewService(newDetectionRuleWireClient(t)), template, "rule-a", "testing", time.Second)
	if err != nil {
		t.Fatalf("testing compensation with a cancelled caller context: %v", err)
	}
	if got := fmt.Sprint(current["DetectionRuleStatus"]); got != "testing" {
		t.Fatalf("remote status = %q, want testing", got)
	}
}

func newDetectionRuleWireClient(t *testing.T) *client.AliyunClient {
	t.Helper()
	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").SetAccessKeyId("test-key").SetAccessKeySecret("test-secret"))
	if err != nil {
		t.Fatalf("build dummy credential: %s", err)
	}
	config := &clientconfig.Config{
		AccessKey: "test-key", SecretKey: "test-secret", Credential: credential,
		RegionId: "cn-hangzhou", AccountType: "test", Protocol: "http",
		Endpoints: new(sync.Map), SignVersion: new(sync.Map), SkipRegionValidation: true,
	}
	client, err := client.NewClient(config)
	if err != nil {
		t.Fatalf("build client: %s", err)
	}
	return client
}

func detectionRuleWireRuleFromForm(template map[string]interface{}, form url.Values) map[string]interface{} {
	rule := detectionRuleWireCopyRule(template)
	for _, key := range []string{
		"DetectionRuleName", "DetectionRuleDescription", "DetectionRuleType", "DetectionRuleStatus", "DetectionExpressionType", "DetectionExpressionContent",
		"LogCategoryId", "LogSchemaId", "AlertSchemaId", "AlertTacticId", "AlertAttCk", "AlertType", "AlertLevel", "AlertThresholdPeriod", "AlertThresholdGroup",
		"AlertTypeMapping", "AlertLevelMapping", "AlertAttCkMapping", "ScheduleType", "ScheduleExpression", "ScheduleWindow", "IncidentAggregationType",
		"IncidentAggregationExpression", "PlaybookParameters", "PlaybookUuid", "EntityMappings", "AlertName", "AlertDescription", "DetectionRuleTemplateId", "DetectionRuleTemplateVersion",
	} {
		if values, ok := form[key]; ok && len(values) > 0 {
			rule[key] = values[0]
		}
	}
	for _, key := range []string{"AlertThresholdCount", "ScheduleMaxRetries", "ScheduleMaxTimeout", "ScheduleBeginTime"} {
		if values, ok := form[key]; ok && len(values) > 0 {
			if value, err := strconv.ParseInt(values[0], 10, 64); err == nil {
				rule[key] = value
			}
		}
	}
	return rule
}

func detectionRuleWireCopyRule(rule map[string]interface{}) map[string]interface{} {
	copied := make(map[string]interface{}, len(rule))
	for key, value := range rule {
		copied[key] = value
	}
	return copied
}

func detectionRuleWireWriteJSON(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func TestUnitDetectionRuleWriteOutcomeUnknown(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "explicit rejection", err: fmt.Errorf("%w: status 400: InvalidParameter", client.ErrRpcRejectedResponse), want: false},
		{name: "decodable server error", err: &tea.SDKError{StatusCode: tea.Int(500), Message: tea.String("server error")}, want: true},
		{name: "decodable client error", err: &tea.SDKError{StatusCode: tea.Int(400), Message: tea.String("bad request")}, want: false},
		{name: "missing create identity", err: fmt.Errorf("create: %w", errDetectionRuleCreateIdentityMissing), want: true},
		{name: "request not sent", err: fmt.Errorf("%w: %w", client.ErrRpcRequestNotSent, context.Canceled), want: false},
		{name: "user cancellation", err: context.Canceled, want: true},
		{name: "undecodable response", err: &client.UnreadableResponseError{StatusCode: 502, Cause: fmt.Errorf("%w: status 502", client.ErrUnreadableResponse)}, want: true},
		{name: "wrapped rejection cause", err: &errs.ComplexError{Cause: fmt.Errorf("%w: status 403", client.ErrRpcRejectedResponse)}, want: false},
		{name: "deadline exceeded", err: context.DeadlineExceeded, want: true},
		{name: "transport error", err: &url.Error{Op: "Post", URL: "https://cloud-siem.cn-shanghai.aliyuncs.com", Err: fmt.Errorf("connection reset")}, want: true},
		{name: "plain business error", err: fmt.Errorf("InvalidParameter: name is invalid"), want: false},
	}
	for _, tc := range cases {
		if got := detectionRuleWriteOutcomeUnknown(tc.err); got != tc.want {
			t.Fatalf("%s: outcome unknown = %v, want %v", tc.name, got, tc.want)
		}
	}
}
