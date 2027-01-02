package maxcompute

import (
	"strings"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
)

func TestUnitFunctionModelFromAPI(t *testing.T) {
	data := map[string]interface{}{
		"displayName":  "example_project.example_schema.example_function",
		"name":         "example_function",
		"owner":        "1234567890123456",
		"schema":       "example_schema",
		"resources":    "[example_project.example_schema.example.jar]",
		"creationTime": float64(1793520000123),
		"class":        "com.example.udf.ExampleFunction",
	}

	model, diags := functionModelFromAPI("example_project", "example_function", data)
	if diags.HasError() {
		t.Fatalf("functionModelFromAPI returned diagnostics: %v", diags)
	}

	if got := model.Id.ValueString(); got != "example_project:example_function" {
		t.Errorf("id = %q, want composite project and function name", got)
	}
	if got := model.ProjectName.ValueString(); got != "example_project" {
		t.Errorf("project_name = %q, want example_project", got)
	}
	if got := model.FunctionName.ValueString(); got != "example_function" {
		t.Errorf("function_name = %q, want example_function", got)
	}
	if got := model.Owner.ValueString(); got != "1234567890123456" {
		t.Errorf("owner = %q, want 1234567890123456", got)
	}
	if got := model.Schema.ValueString(); got != "example_schema" {
		t.Errorf("schema = %q, want example_schema", got)
	}
	if got := model.Class.ValueString(); got != "com.example.udf.ExampleFunction" {
		t.Errorf("class = %q, want com.example.udf.ExampleFunction", got)
	}
	if got := model.Resources.ValueString(); got != "[example_project.example_schema.example.jar]" {
		t.Errorf("resources = %q, want resource list string", got)
	}
	if got := model.CreateTime.ValueString(); got != "2026-11-01T08:00:00.123Z" {
		t.Errorf("create_time = %q, want 2026-11-01T08:00:00.123Z", got)
	}
}

func TestUnitFunctionModelFromAPINullableFields(t *testing.T) {
	model, diags := functionModelFromAPI("project_a", "func_a", map[string]interface{}{
		"name": "func_a",
	})
	if diags.HasError() {
		t.Fatalf("functionModelFromAPI returned diagnostics: %v", diags)
	}
	for name, value := range map[string]interface {
		IsNull() bool
	}{
		"owner":       model.Owner,
		"schema":      model.Schema,
		"create_time": model.CreateTime,
		"class":       model.Class,
		"resources":   model.Resources,
	} {
		if !value.IsNull() {
			t.Errorf("%s = %v, want null when the API omits the field", name, value)
		}
	}
	if model.Id.IsNull() || model.Id.ValueString() != "project_a:func_a" {
		t.Errorf("id = %v, want project_a:func_a", model.Id)
	}
}

func TestUnitFunctionCreateTimeRejectsUnsetValues(t *testing.T) {
	for _, value := range []*int64{nil, int64Pointer(0), int64Pointer(-1)} {
		if got := functionCreateTime(value); !got.IsNull() {
			t.Errorf("functionCreateTime(%v) = %v, want null", value, got)
		}
	}
}

func TestUnitFunctionModelFromAPIIdentityMismatch(t *testing.T) {
	_, diags := functionModelFromAPI("project_a", "func_a", map[string]interface{}{
		"name": "func_b",
	})
	if !diags.HasError() {
		t.Fatal("functionModelFromAPI returned no diagnostics for a mismatched function name")
	}
	if !strings.Contains(diags.Errors()[0].Detail(), "func_b") {
		t.Errorf("diagnostic detail = %q, want returned function name", diags.Errors()[0].Detail())
	}

	model, diags := functionModelFromAPI("project_a", "Func_A", map[string]interface{}{
		"name": "func_a",
	})
	if diags.HasError() {
		t.Fatalf("functionModelFromAPI returned diagnostics for a case-insensitive match: %v", diags)
	}
	if got := model.FunctionName.ValueString(); got != "Func_A" {
		t.Errorf("function_name = %q, want the configured name Func_A", got)
	}
}

func TestUnitFunctionNotFoundClassification(t *testing.T) {
	notFound := &tea.SDKError{
		Code:       tea.String("OBJECT_NOT_EXIST"),
		Message:    tea.String("code: 404, ODPS-0423111: Function not found - 'project_a.func_a'. request id: req-1"),
		StatusCode: tea.Int(404),
	}
	if !functionNotFound(notFound) {
		t.Error("functionNotFound(OBJECT_NOT_EXIST 404) = false, want true")
	}
	if !functionNotFound(&tea.SDKError{Code: tea.String("ODPS-0423111"), StatusCode: tea.Int(400)}) {
		t.Error("functionNotFound(ODPS-0423111) = false, want true")
	}
	if functionNotFound(&tea.SDKError{Code: tea.String("ODPS-0420095"), StatusCode: tea.Int(403), Message: tea.String("Access Denied")}) {
		t.Errorf("functionNotFound(ODPS-0420095) = true, want false for an access-denied error")
	}
	if functionNotFound(&tea.SDKError{Code: tea.String("InternalError"), StatusCode: tea.Int(500)}) {
		t.Error("functionNotFound(InternalError 500) = true, want false")
	}
}

func TestUnitFunctionData(t *testing.T) {
	if _, ok := functionData(nil); ok {
		t.Error("functionData(nil) = true, want false")
	}
	if _, ok := functionData(map[string]interface{}{"requestId": "req-1"}); ok {
		t.Error("functionData without data = true, want false")
	}
	if fields := functionResponseFields(map[string]interface{}{"requestId": "req-1", "code": "X"}); fields != "code, requestId" {
		t.Errorf("functionResponseFields = %q, want sorted field names", fields)
	}
}

func TestUnitFunctionInfoActionEscapesPath(t *testing.T) {
	got := functionInfoAction("project_a", "func/a b")
	want := "/api/v1/projects/project_a/functions/func%2Fa%20b"
	if got != want {
		t.Errorf("functionInfoAction = %q, want %q", got, want)
	}
}

func TestUnitFunctionCreateTimeUsesUTC(t *testing.T) {
	value := int64(time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC).UnixMilli())
	if got := functionCreateTime(&value).ValueString(); got != "2026-11-01T08:00:00.000Z" {
		t.Errorf("functionCreateTime = %q, want 2026-11-01T08:00:00.000Z", got)
	}
}

func int64Pointer(value int64) *int64 {
	return &value
}
