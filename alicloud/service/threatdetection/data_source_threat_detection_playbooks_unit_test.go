package threatdetection

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnitThreatDetectionPlaybooksListBaseRequest(t *testing.T) {
	model := playbooksDataSourceModel{
		Status:             types.Int64Value(0),
		PlaybookType:       types.StringValue("user"),
		ExecutionStartTime: types.Int64Value(0),
		ExecutionEndTime:   types.Int64Value(9999999999999),
		Order:              types.StringValue("asc"),
		OrderField:         types.StringValue("UpdateTime"),
	}
	want := map[string]interface{}{
		"PlaybookStatus":             int64(0),
		"PlaybookType":               "user",
		"PlaybookExecutionStartTime": int64(0),
		"PlaybookExecutionEndTime":   int64(9999999999999),
		"Order":                      "asc",
		"OrderField":                 "UpdateTime",
	}
	if got := playbookListBaseRequest(model); !reflect.DeepEqual(got, want) {
		t.Fatalf("full request = %#v, want %#v", got, want)
	}

	model.Order = types.StringValue("desc")
	if got := playbookListBaseRequest(model)["Order"]; got != "desc" {
		t.Fatalf("descending order request = %v", got)
	}
	model.ExecutionStartTime = types.Int64Value(1)
	model.ExecutionEndTime = types.Int64Value(1)
	request := playbookListBaseRequest(model)
	if request["PlaybookExecutionStartTime"] != int64(1) || request["PlaybookExecutionEndTime"] != int64(1) {
		t.Fatalf("narrow execution window was not preserved: %#v", request)
	}
	if got := playbookListBaseRequest(playbooksDataSourceModel{}); len(got) != 0 {
		t.Fatalf("omitted filters must stay absent, got %#v", got)
	}
}

func TestUnitThreatDetectionPlaybooksSchemaValidation(t *testing.T) {
	ctx := context.Background()
	d := &playbooksDataSource{}
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	status := schemaResp.Schema.Attributes["status"].(datasourceschema.Int64Attribute)
	for _, tc := range []struct {
		value     types.Int64
		wantError bool
	}{
		{value: types.Int64Value(0)},
		{value: types.Int64Value(1)},
		{value: types.Int64Value(2), wantError: true},
		{value: types.Int64Value(-1), wantError: true},
	} {
		resp := &validator.Int64Response{}
		for _, item := range status.Validators {
			item.ValidateInt64(ctx, validator.Int64Request{Path: path.Root("status"), ConfigValue: tc.value}, resp)
		}
		if got := resp.Diagnostics.HasError(); got != tc.wantError {
			t.Fatalf("status %d validation error=%t, want %t: %v", tc.value.ValueInt64(), got, tc.wantError, resp.Diagnostics)
		}
	}
	paramTypes := schemaResp.Schema.Attributes["param_types"].(datasourceschema.ListAttribute)
	for _, tc := range []struct {
		name      string
		values    []attr.Value
		wantError bool
	}{
		{name: "supported", values: []attr.Value{types.StringValue("custom"), types.StringValue("template-ip")}},
		{name: "uppercase", values: []attr.Value{types.StringValue("CUSTOM")}, wantError: true},
		{name: "misspelled", values: []attr.Value{types.StringValue("template-ipp")}, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := &validator.ListResponse{}
			for _, item := range paramTypes.Validators {
				item.ValidateList(ctx, validator.ListRequest{Path: path.Root("param_types"), ConfigValue: types.ListValueMust(types.StringType, tc.values)}, resp)
			}
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("param_types validation error=%t, want %t: %v", got, tc.wantError, resp.Diagnostics)
			}
		})
	}
}
