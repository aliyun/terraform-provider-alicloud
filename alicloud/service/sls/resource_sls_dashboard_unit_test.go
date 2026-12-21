package sls

// These package-internal unit tests cover unexported error classification and
// attribute state helpers. The external sls_test package cannot call the
// private symbols without cloud ACC calls, so this is the single
// resource_sls_dashboard_unit_test.go file for the implementation.

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	sls "github.com/aliyun/aliyun-log-go-sdk"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitAliCloudSlsDashboardRetryClassification(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want helper.RetryErrorClass
	}{
		{
			name: "structured 500",
			err:  &sls.Error{HTTPCode: 500, Code: "InternalServerError", Message: "internal error"},
			want: helper.RetryClassServer5xx,
		},
		{
			name: "structured 502",
			err:  &sls.Error{HTTPCode: 502, Code: "BadGateway", Message: "bad gateway"},
			want: helper.RetryClassTransientInfra,
		},
		{
			name: "service unavailable",
			err:  &sls.Error{HTTPCode: 500, Code: "ServiceUnavailable", Message: "service unavailable"},
			want: helper.RetryClassTransientInfra,
		},
		{
			name: "request timeout",
			err:  &sls.Error{HTTPCode: 408, Code: "RequestTimeout", Message: "request timeout"},
			want: helper.RetryClassTransientInfra,
		},
		{
			name: "throttling",
			err:  &sls.Error{HTTPCode: 429, Code: "Throttling.User", Message: "rate limit"},
			want: helper.RetryClassThrottling,
		},
		{
			name: "bad response 503",
			err:  &sls.BadResponseError{HTTPCode: 503, RespBody: "upstream unavailable"},
			want: helper.RetryClassTransientInfra,
		},
		{
			name: "dashboard not exist",
			err:  &sls.Error{HTTPCode: 404, Code: "DashboardNotExist", Message: "dashboard not exist"},
			want: helper.RetryClassNonRetryable,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := helper.ClassifyRetryError(dashboardNormalizeError(tc.err), nil); got != tc.want {
				t.Fatalf("ClassifyRetryError() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestUnitAliCloudSlsDashboardTransientRetryBudget(t *testing.T) {
	attempts := 0
	policy := helper.RetryPolicy{
		MaxTransientInfraRetries: 2,
		InitialBackoff:           time.Millisecond,
		BackoffStep:              time.Millisecond,
		MaxBackoff:               time.Millisecond,
	}
	_, err := helper.RetryWithPolicy(context.Background(), time.Second, policy, func() (struct{}, error) {
		attempts++
		return struct{}{}, dashboardNormalizeError(&sls.Error{HTTPCode: 503, Code: "ServiceUnavailable", Message: "service unavailable"})
	})
	if err == nil {
		t.Fatalf("expected retry budget exhaustion error")
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}

func TestUnitAliCloudSlsDashboardNotFoundAndAlreadyExists(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantNotFound bool
		wantExists   bool
	}{
		{
			name:         "dashboard not exist",
			err:          &sls.Error{HTTPCode: 404, Code: "DashboardNotExist", Message: "dashboard not exist"},
			wantNotFound: true,
		},
		{
			name:         "project not exist",
			err:          &sls.Error{HTTPCode: 404, Code: "ProjectNotExist", Message: "project not exist"},
			wantNotFound: true,
		},
		{
			name:         "normalized project not exist",
			err:          dashboardNormalizeError(&sls.Error{HTTPCode: 404, Code: "ProjectNotExist", Message: "project not exist"}),
			wantNotFound: true,
		},
		{
			name:         "provider not found",
			err:          dashboardNotFound("proj", "dash"),
			wantNotFound: true,
		},
		{
			name:         "other not found code",
			err:          &sls.Error{HTTPCode: 404, Code: "NotFoundArticle", Message: "not found"},
			wantNotFound: false,
		},
		{
			name:       "already exists message",
			err:        &sls.Error{HTTPCode: 409, Code: "ParameterInvalid", Message: "specified dashboard already exists"},
			wantExists: true,
		},
		{
			name:       "already exists code",
			err:        &sls.Error{HTTPCode: 409, Code: "DashboardAlreadyExist", Message: "exists"},
			wantExists: true,
		},
		{
			name:       "normalized already exists",
			err:        dashboardNormalizeError(&sls.Error{HTTPCode: 409, Code: "ParameterInvalid", Message: "specified dashboard already exists"}),
			wantExists: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dashboardIsNotFound(tc.err); got != tc.wantNotFound {
				t.Fatalf("dashboardIsNotFound() = %v, want %v", got, tc.wantNotFound)
			}
			if got := dashboardAlreadyExistsError(tc.err); got != tc.wantExists {
				t.Fatalf("dashboardAlreadyExistsError() = %v, want %v", got, tc.wantExists)
			}
		})
	}
}

func TestUnitAliCloudSlsDashboardAttributeStateAndExpand(t *testing.T) {
	empty, err := dashboardAttributeState(map[string]interface{}{})
	if err != nil || empty.IsNull() || len(empty.Elements()) != 0 {
		t.Fatalf("empty attribute state = %v, err = %v", empty, err)
	}
	missing, err := dashboardAttributeState(nil)
	if err != nil || missing.IsNull() || len(missing.Elements()) != 0 {
		t.Fatalf("missing attribute state = %v, err = %v", missing, err)
	}
	state, err := dashboardAttributeState(map[string]interface{}{
		"num":  float64(1),
		"flag": true,
		"obj":  map[string]interface{}{"k": "x"},
		"arr":  []interface{}{float64(1), float64(2)},
		"text": "plain",
	})
	if err != nil {
		t.Fatalf("dashboardAttributeState() error: %v", err)
	}
	wantValues := map[string]string{
		"num":  "1",
		"flag": "true",
		"obj":  `{"k":"x"}`,
		"arr":  "[1,2]",
		"text": "plain",
	}
	for key, want := range wantValues {
		value, ok := state.Elements()[key].(types.String)
		if !ok || value.IsNull() || value.ValueString() != want {
			t.Fatalf("state[%q] = %#v, want %q", key, state.Elements()[key], want)
		}
	}
	plan := types.MapValueMust(types.StringType, map[string]attr.Value{
		"num":  types.StringValue("1"),
		"flag": types.StringValue("false"),
		"obj":  types.StringValue(`{"k":"x"}`),
		"arr":  types.StringValue("[1,2]"),
		"text": types.StringValue("plain"),
		"new":  types.StringValue("added"),
	})
	remote := map[string]interface{}{
		"num":  float64(1),
		"flag": true,
		"obj":  map[string]interface{}{"k": "x"},
		"arr":  []interface{}{float64(1), float64(2)},
		"text": "plain",
	}
	expanded, err := dashboardExpandAttribute(plan, state, remote)
	if err != nil {
		t.Fatalf("dashboardExpandAttribute() error: %v", err)
	}
	for key, want := range map[string]string{
		"num":  "1",
		"flag": "false",
		"obj":  `{"k":"x"}`,
		"arr":  "[1,2]",
		"text": "plain",
		"new":  "added",
	} {
		if value, ok := expanded[key].(string); !ok || value != want {
			t.Fatalf("expanded[%q] = %#v, want wire string %q", key, expanded[key], want)
		}
	}
	omitted, err := dashboardExpandAttribute(types.MapNull(types.StringType), state, remote)
	if err != nil {
		t.Fatalf("dashboardExpandAttribute(omitted) error: %v", err)
	}
	for key, want := range wantValues {
		if value, ok := omitted[key].(string); !ok || value != want {
			t.Fatalf("omitted attribute[%q] = %#v, want wire string %q", key, omitted[key], want)
		}
	}
}

func TestUnitAliCloudSlsDashboardChartNameValidators(t *testing.T) {
	resp := &resource.SchemaResponse{}
	(&dashboardResource{}).Schema(context.Background(), resource.SchemaRequest{}, resp)
	block, ok := resp.Schema.Blocks["charts"].(schema.SetNestedBlock)
	if !ok {
		t.Fatalf("charts block has unexpected type %T", resp.Schema.Blocks["charts"])
	}
	for name, validValue := range map[string]string{"title": "valid-title", "type": "linepro"} {
		attribute, ok := block.NestedObject.Attributes[name].(schema.StringAttribute)
		if !ok || len(attribute.Validators) == 0 {
			t.Fatalf("chart %s must declare configuration validators", name)
		}
		for _, validatorUnderTest := range attribute.Validators {
			emptyResp := &validator.StringResponse{}
			validatorUnderTest.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root(name),
				ConfigValue: types.StringValue(""),
			}, emptyResp)
			if !emptyResp.Diagnostics.HasError() {
				t.Fatalf("chart %s accepted an empty configuration value", name)
			}
			validResp := &validator.StringResponse{}
			validatorUnderTest.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root(name),
				ConfigValue: types.StringValue(validValue),
			}, validResp)
			if validResp.Diagnostics.HasError() {
				t.Fatalf("chart %s rejected valid value %q: %v", name, validValue, validResp.Diagnostics)
			}
		}
	}
}

func TestUnitAliCloudSlsDashboardChartJSONValidator(t *testing.T) {
	validatorUnderTest := dashboardJSONObjectValidator{field: "search"}
	cases := []struct {
		name       string
		raw        string
		wantErrors bool
	}{
		{name: "empty object", raw: "{}", wantErrors: false},
		{name: "default fields only", raw: `{"logstore":"","xPos":0}`, wantErrors: false},
		{name: "non-empty object", raw: `{"logstore":"example"}`, wantErrors: false},
		{name: "empty string", raw: "", wantErrors: true},
		{name: "array", raw: `[]`, wantErrors: true},
		{name: "null literal", raw: `null`, wantErrors: true},
		{name: "invalid json", raw: `{`, wantErrors: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			validatorUnderTest.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("search"),
				ConfigValue: types.StringValue(tc.raw),
			}, resp)
			if resp.Diagnostics.HasError() != tc.wantErrors {
				t.Fatalf("ValidateString(%q) hasError = %v, want %v: %v", tc.raw, resp.Diagnostics.HasError(), tc.wantErrors, resp.Diagnostics)
			}
		})
	}
}

func dashboardChartTestValue(title, chartType, search, display, action string) dashboardChartValue {
	return dashboardChartValue{ObjectValue: types.ObjectValueMust(dashboardChartAttrTypes, map[string]attr.Value{
		"title":   types.StringValue(title),
		"type":    types.StringValue(chartType),
		"search":  types.StringValue(search),
		"display": types.StringValue(display),
		"action":  types.StringValue(action),
	})}
}

func TestUnitAliCloudSlsDashboardChartExpandAlwaysEmitsKeys(t *testing.T) {
	charts := types.SetValueMust(dashboardChartType{}, []attr.Value{
		dashboardChartTestValue("chart-empty", "linepro", "{}", "{}", "{}"),
		dashboardChartValue{ObjectValue: types.ObjectValueMust(dashboardChartAttrTypes, map[string]attr.Value{
			"title":   types.StringValue("chart-null"),
			"type":    types.StringValue("map"),
			"search":  types.StringNull(),
			"display": types.StringNull(),
			"action":  types.StringValue(`{"type":"drilldown"}`),
		})},
	})
	expanded, diags := dashboardExpandCharts(charts)
	if diags.HasError() {
		t.Fatalf("dashboardExpandCharts() diagnostics: %v", diags)
	}
	if len(expanded) != 2 {
		t.Fatalf("dashboardExpandCharts() returned %d charts, want 2", len(expanded))
	}
	byTitle := map[string]map[string]interface{}{}
	for _, item := range expanded {
		chart, ok := item.(map[string]interface{})
		if !ok {
			t.Fatalf("expanded chart is %T, want map", item)
		}
		for _, key := range []string{"search", "display", "action"} {
			if _, exists := chart[key]; !exists {
				t.Fatalf("chart %v missing key %q: %#v", chart["title"], key, chart)
			}
			if _, ok := chart[key].(map[string]interface{}); !ok {
				t.Fatalf("chart %v key %q is %T, want JSON object", chart["title"], key, chart[key])
			}
		}
		byTitle[chart["title"].(string)] = chart
	}
	if got := len(byTitle["chart-empty"]["search"].(map[string]interface{})); got != 0 {
		t.Fatalf("empty search object was not sent as {}: %#v", byTitle["chart-empty"]["search"])
	}
	if got := len(byTitle["chart-empty"]["display"].(map[string]interface{})); got != 0 {
		t.Fatalf("empty display object was not sent as {}: %#v", byTitle["chart-empty"]["display"])
	}
	if got := len(byTitle["chart-null"]["search"].(map[string]interface{})); got != 0 {
		t.Fatalf("null search was not sent as {}: %#v", byTitle["chart-null"]["search"])
	}
	if got := len(byTitle["chart-null"]["display"].(map[string]interface{})); got != 0 {
		t.Fatalf("null display was not sent as {}: %#v", byTitle["chart-null"]["display"])
	}
	if got := byTitle["chart-null"]["action"].(map[string]interface{})["type"]; got != "drilldown" {
		t.Fatalf("action type = %#v, want drilldown", got)
	}
}

func TestUnitAliCloudSlsDashboardChartJSONSemanticEquality(t *testing.T) {
	cases := []struct {
		name  string
		left  string
		right string
		want  bool
	}{
		{name: "empty both", left: "{}", right: "{}", want: true},
		{name: "default only vs empty", left: `{"logstore":"","xPos":0,"width":0}`, right: "{}", want: true},
		{name: "default only vs completed", left: `{"logstore":"","query":""}`, right: `{"topic":"","start":"","end":"","xPos":0,"yPos":0,"width":0,"height":0}`, want: true},
		{name: "non-empty vs empty", left: `{"logstore":"example"}`, right: "{}", want: false},
		{name: "extra field differs", left: `{"xAxis":["time"],"yAxis":["count"],"xPos":0,"yPos":0,"width":10,"height":8}`, right: `{"xAxis":["time"],"yAxis":["count"],"xPos":0,"yPos":0,"width":10,"height":8,"displayName":"","xPos2":1}`, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dashboardChartJSONSemanticallyEqual(tc.left, tc.right); got != tc.want {
				t.Fatalf("dashboardChartJSONSemanticallyEqual(%s, %s) = %v, want %v", tc.left, tc.right, got, tc.want)
			}
		})
	}
}

func TestUnitAliCloudSlsDashboardChartObjectSemanticEquals(t *testing.T) {
	cases := []struct {
		name     string
		proposed dashboardChartValue
		prior    dashboardChartValue
		want     bool
	}{
		{
			name:     "same chart with equivalent json text",
			proposed: dashboardChartTestValue("chart-a", "linepro", "{}", "{}", "{}"),
			prior:    dashboardChartTestValue("chart-a", "linepro", "{}", `{"xPos":0}`, "{}"),
			want:     true,
		},
		{
			name:     "different titles never correlate on one equal json field",
			proposed: dashboardChartTestValue("chart-a", "linepro", "{}", "{}", "{}"),
			prior:    dashboardChartTestValue("chart-b", "linepro", "{}", `{"xPos":0}`, "{}"),
			want:     false,
		},
		{
			name:     "same title different type",
			proposed: dashboardChartTestValue("chart-a", "linepro", "{}", "{}", "{}"),
			prior:    dashboardChartTestValue("chart-a", "map", "{}", "{}", "{}"),
			want:     false,
		},
		{
			name:     "same title different search",
			proposed: dashboardChartTestValue("chart-a", "linepro", `{"logstore":"example"}`, "{}", "{}"),
			prior:    dashboardChartTestValue("chart-a", "linepro", "{}", "{}", "{}"),
			want:     false,
		},
		{
			name:     "same chart with different action",
			proposed: dashboardChartTestValue("chart-a", "linepro", "{}", "{}", "{}"),
			prior:    dashboardChartTestValue("chart-a", "linepro", "{}", "{}", `{"type":"drilldown"}`),
			want:     false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, diags := tc.proposed.ObjectSemanticEquals(context.Background(), tc.prior)
			if diags.HasError() {
				t.Fatalf("ObjectSemanticEquals diagnostics: %v", diags)
			}
			if got != tc.want {
				t.Fatalf("ObjectSemanticEquals() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnitAliCloudSlsDashboardChartStorageValue(t *testing.T) {
	cases := []struct {
		name  string
		field string
		raw   interface{}
		want  string
	}{
		{name: "empty search object", field: "search", raw: map[string]interface{}{}, want: "{}"},
		{name: "empty display default", field: "display", raw: map[string]interface{}{"displayName": ""}, want: "{}"},
		{name: "empty action object", field: "action", raw: map[string]interface{}{}, want: "{}"},
		{name: "normalized search", field: "search", raw: map[string]interface{}{"logstore": "example", "query": "*", "topic": ""}, want: `{"logstore":"example","query":"*"}`},
		{name: "non-empty action", field: "action", raw: map[string]interface{}{"type": "drilldown"}, want: `{"type":"drilldown"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := dashboardChartJSONStorageValue(tc.field, tc.raw)
			if err != nil {
				t.Fatalf("dashboardChartJSONStorageValue(%q, %#v) error: %v", tc.field, tc.raw, err)
			}
			if got.IsNull() || got.IsUnknown() || got.ValueString() != tc.want {
				t.Fatalf("dashboardChartJSONStorageValue(%q, %#v) = %#v, want %q", tc.field, tc.raw, got, tc.want)
			}
		})
	}
}

func TestUnitAliCloudSlsDashboardResponseFieldTypes(t *testing.T) {
	if _, err := dashboardChartJSONStorageValue("search", []interface{}{map[string]interface{}{}}); err == nil {
		t.Fatalf("array search must return an error instead of being stored as an empty object")
	}
	if _, err := dashboardChartJSONStorageValue("display", "text"); err == nil {
		t.Fatalf("scalar display must return an error instead of being stored as an empty object")
	}
	if _, err := dashboardChartsState([]interface{}{
		map[string]interface{}{"title": "chart-a", "type": "linepro", "search": []interface{}{}, "display": map[string]interface{}{}, "action": map[string]interface{}{}},
	}); err == nil {
		t.Fatalf("non-object chart search must propagate an error")
	}
	if _, err := dashboardChartsState([]interface{}{
		map[string]interface{}{"title": json.Number("1"), "type": "linepro", "search": map[string]interface{}{}, "display": map[string]interface{}{}, "action": map[string]interface{}{}},
	}); err == nil {
		t.Fatalf("non-string chart title must return an error")
	}
	if _, err := dashboardChartsState([]interface{}{
		map[string]interface{}{"title": "", "type": "linepro", "search": map[string]interface{}{}, "display": map[string]interface{}{}, "action": map[string]interface{}{}},
	}); err == nil {
		t.Fatalf("empty chart title must return an error")
	}
	charts, err := dashboardChartsState([]interface{}{
		map[string]interface{}{"title": "chart-a", "type": "linepro", "search": map[string]interface{}{"logstore": "example"}, "display": map[string]interface{}{}, "action": map[string]interface{}{}},
	})
	if err != nil {
		t.Fatalf("valid dashboard charts returned an error: %v", err)
	}
	if len(charts.Elements()) != 1 {
		t.Fatalf("dashboardChartsState returned %d charts, want 1", len(charts.Elements()))
	}
	_, diags := dashboardState("p:d", "p", "d", map[string]interface{}{"dashboardName": "d", "displayName": json.Number("1")}, timeouts.Value{})
	if !diags.HasError() {
		t.Fatalf("non-string displayName must produce a diagnostic")
	}
	_, diags = dashboardState("p:d", "p", "d", map[string]interface{}{"dashboardName": "d", "displayName": "display", "description": []interface{}{}}, timeouts.Value{})
	if !diags.HasError() {
		t.Fatalf("non-string description must produce a diagnostic")
	}
	_, diags = dashboardState("p:d", "p", "d", map[string]interface{}{"dashboardName": "d", "displayName": "display", "charts": []interface{}{}}, timeouts.Value{})
	if diags.HasError() {
		t.Fatalf("valid response produced an unexpected diagnostic: %v", diags)
	}
}

func TestUnitAliCloudSlsDashboardResponseCompleteness(t *testing.T) {
	for _, raw := range []string{`{} trailing`, `{}{}`, `{} null`} {
		if _, err := dashboardDecodeJSON(raw); err == nil {
			t.Fatalf("dashboardDecodeJSON(%q) must reject trailing non-whitespace data", raw)
		}
	}
	if _, err := dashboardDecodeJSON("{} \n\t"); err != nil {
		t.Fatalf("dashboardDecodeJSON must accept trailing whitespace: %v", err)
	}

	for _, field := range []string{"search", "display", "action"} {
		for _, missing := range []bool{true, false} {
			chart := map[string]interface{}{
				"title":   "chart-a",
				"type":    "linepro",
				"search":  map[string]interface{}{},
				"display": map[string]interface{}{},
				"action":  map[string]interface{}{},
			}
			if missing {
				delete(chart, field)
			} else {
				chart[field] = nil
			}
			if _, err := dashboardChartsState([]interface{}{chart}); err == nil {
				t.Fatalf("chart %s with missing=%v must return an error", field, missing)
			}
		}
	}

	validResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"dashboardName": "d",
			"displayName":   "display",
			"charts":        []interface{}{},
		}
	}
	for _, tc := range []struct {
		name    string
		value   interface{}
		missing bool
	}{
		{name: "missing", missing: true},
		{name: "null", value: nil},
		{name: "non-string", value: json.Number("1")},
		{name: "empty", value: ""},
		{name: "wrong identity", value: "other"},
	} {
		t.Run("dashboardName "+tc.name, func(t *testing.T) {
			object := validResponse()
			if tc.missing {
				delete(object, "dashboardName")
			} else {
				object["dashboardName"] = tc.value
			}
			if _, diags := dashboardState("p:d", "p", "d", object, timeouts.Value{}); !diags.HasError() {
				t.Fatalf("invalid dashboardName must produce a diagnostic")
			}
		})
	}
	for _, missing := range []bool{true, false} {
		object := validResponse()
		if missing {
			delete(object, "charts")
		} else {
			object["charts"] = nil
		}
		if _, diags := dashboardState("p:d", "p", "d", object, timeouts.Value{}); !diags.HasError() {
			t.Fatalf("charts with missing=%v must produce a diagnostic", missing)
		}
	}
	model, diags := dashboardState("p:d", "p", "d", validResponse(), timeouts.Value{})
	if diags.HasError() {
		t.Fatalf("valid empty charts and identity produced a diagnostic: %v", diags)
	}
	if model.DashboardName.ValueString() != "d" || len(model.Charts.Elements()) != 0 {
		t.Fatalf("valid response did not preserve identity and empty charts")
	}
}

func TestUnitAliCloudSlsDashboardUpdatePreReadValidation(t *testing.T) {
	r := &dashboardResource{}
	charts := types.SetValueMust(dashboardChartType{}, []attr.Value{})
	requestBody := func(object map[string]interface{}) (string, bool) {
		body, diags := r.dashboardRequestBody(context.Background(), "p", "d", types.StringValue("display"), types.StringNull(), types.MapNull(types.StringType), types.MapNull(types.StringType), charts, object)
		return body, diags.HasError()
	}
	validResponse := func() map[string]interface{} {
		return map[string]interface{}{
			"dashboardName": "d",
			"displayName":   "remote display",
			"description":   "remote description",
			"attribute":     map[string]interface{}{"owner": "remote"},
			"charts":        []interface{}{},
		}
	}
	for _, tc := range []struct {
		name   string
		mutate func(map[string]interface{})
	}{
		{name: "wrong identity", mutate: func(object map[string]interface{}) { object["dashboardName"] = "other" }},
		{name: "missing charts", mutate: func(object map[string]interface{}) { delete(object, "charts") }},
		{name: "null charts", mutate: func(object map[string]interface{}) { object["charts"] = nil }},
		{name: "missing chart search", mutate: func(object map[string]interface{}) {
			object["charts"] = []interface{}{map[string]interface{}{"title": "chart-a", "type": "linepro", "display": map[string]interface{}{}, "action": map[string]interface{}{}}}
		}},
		{name: "null chart action", mutate: func(object map[string]interface{}) {
			object["charts"] = []interface{}{map[string]interface{}{"title": "chart-a", "type": "linepro", "search": map[string]interface{}{}, "display": map[string]interface{}{}, "action": nil}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			object := validResponse()
			tc.mutate(object)
			body, hasError := requestBody(object)
			if !hasError || body != "" {
				t.Fatalf("invalid pre-read must produce diagnostics and an empty request body; body=%q hasError=%v", body, hasError)
			}
		})
	}
	body, hasError := requestBody(validResponse())
	if hasError || body == "" {
		t.Fatalf("valid pre-read must build an update request; body=%q hasError=%v", body, hasError)
	}
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("valid pre-read produced malformed request JSON: %v", err)
	}
	if payload["dashboardName"] != "d" || payload["description"] != "remote description" {
		t.Fatalf("valid pre-read values were not preserved in update request: %#v", payload)
	}
	model, diags := dashboardState("p:d", "p", "d", validResponse(), timeouts.Value{})
	if diags.HasError() || model.DashboardName.ValueString() != "d" {
		t.Fatalf("valid post-update response must pass shared validation: %v", diags)
	}
}
