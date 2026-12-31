package rkvstore

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestUnitKvstoreParameterGroupEngineVersionValidator pins the plan-time contract of
// engine_version through the public resource schema: only the exact canonical spellings
// sent to CreateParameterGroup and reported by DescribeParameterGroup are accepted, so a
// configured value such as " 5.0" or "5" cannot be created and then read back as "5.0"
// (inconsistent result / orphan).
func TestUnitKvstoreParameterGroupEngineVersionValidator(t *testing.T) {
	var schemaResp resource.SchemaResponse
	(&parameterGroupResource{}).Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema returned diagnostics: %v", schemaResp.Diagnostics.Errors())
	}
	raw, ok := schemaResp.Schema.Attributes["engine_version"]
	if !ok {
		t.Fatal("engine_version attribute is missing from the schema")
	}
	attr, ok := raw.(schema.StringAttribute)
	if !ok {
		t.Fatalf("engine_version should be a string attribute, got %T", raw)
	}
	if len(attr.Validators) == 0 {
		t.Fatal("engine_version should declare a validator")
	}
	validate := func(value types.String) validator.StringResponse {
		resp := validator.StringResponse{}
		for _, v := range attr.Validators {
			v.ValidateString(context.Background(), validator.StringRequest{
				ConfigValue: value,
				Path:        path.Root("engine_version"),
			}, &resp)
		}
		return resp
	}

	accepted := map[string]types.String{
		"1.0":     types.StringValue("1.0"),
		"2.0":     types.StringValue("2.0"),
		"5.0":     types.StringValue("5.0"),
		"6.0":     types.StringValue("6.0"),
		"7.0":     types.StringValue("7.0"),
		"null":    types.StringNull(),
		"unknown": types.StringUnknown(),
	}
	for name, value := range accepted {
		resp := validate(value)
		if resp.Diagnostics.HasError() {
			t.Fatalf("%s: expected no error, got %v", name, resp.Diagnostics.Errors())
		}
	}

	rejected := []string{" 5.0", "5.0 ", " 5.0 ", "5", "5.00", "6.1", "v5.0", ""}
	for _, value := range rejected {
		resp := validate(types.StringValue(value))
		if !resp.Diagnostics.HasError() {
			t.Fatalf("%q: expected an error", value)
		}
	}
}

// TestUnitKvstoreParameterGroupDescState pins the description round-trip contract: an
// explicitly configured empty string stays empty in state while an omitted (null)
// description stays null, and a non-empty remote value still surfaces as drift.
func TestUnitKvstoreParameterGroupDescState(t *testing.T) {
	cases := []struct {
		name   string
		object map[string]interface{}
		prior  *parameterGroupResourceModel
		want   types.String
	}{
		{name: "omitted stays null when api omits desc", object: map[string]interface{}{}, prior: &parameterGroupResourceModel{ParameterGroupDesc: types.StringNull()}, want: types.StringNull()},
		{name: "omitted stays null when api returns empty desc", object: map[string]interface{}{"ParameterGroupDesc": ""}, prior: &parameterGroupResourceModel{ParameterGroupDesc: types.StringNull()}, want: types.StringNull()},
		{name: "explicit empty stays empty when api returns empty desc", object: map[string]interface{}{"ParameterGroupDesc": ""}, prior: &parameterGroupResourceModel{ParameterGroupDesc: types.StringValue("")}, want: types.StringValue("")},
		{name: "explicit empty stays empty when api omits desc", object: map[string]interface{}{}, prior: &parameterGroupResourceModel{ParameterGroupDesc: types.StringValue("")}, want: types.StringValue("")},
		{name: "api value round-trips", object: map[string]interface{}{"ParameterGroupDesc": "managed"}, prior: &parameterGroupResourceModel{ParameterGroupDesc: types.StringValue("managed")}, want: types.StringValue("managed")},
		{name: "remote clear surfaces as null", object: map[string]interface{}{"ParameterGroupDesc": ""}, prior: &parameterGroupResourceModel{ParameterGroupDesc: types.StringValue("managed")}, want: types.StringNull()},
		{name: "no prior maps empty to null", object: map[string]interface{}{"ParameterGroupDesc": ""}, prior: nil, want: types.StringNull()},
	}
	for _, tc := range cases {
		got := parameterGroupDescState(tc.object, tc.prior)
		if !got.Equal(tc.want) {
			t.Fatalf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}

	if got := parameterGroupDescString(types.StringNull()); got != "" {
		t.Fatalf("null description should request the empty API string, got %q", got)
	}
	if got := parameterGroupDescString(types.StringUnknown()); got != "" {
		t.Fatalf("unknown description should request the empty API string, got %q", got)
	}
	if got := parameterGroupDescString(types.StringValue("")); got != "" {
		t.Fatalf("explicit empty description should request the empty API string, got %q", got)
	}
	if got := parameterGroupDescString(types.StringValue("managed")); got != "managed" {
		t.Fatalf("non-empty description should be sent verbatim, got %q", got)
	}
}

// TestUnitKvstoreParameterGroupDescSchemaKeepsExplicitEmpty pins the plan-time contract
// of parameter_group_desc: the optional, non-computed attribute must not rewrite an
// explicitly configured empty string into null, which Terraform rejects as an invalid
// plan before Create/Update/Read ever run.
func TestUnitKvstoreParameterGroupDescSchemaKeepsExplicitEmpty(t *testing.T) {
	var resp resource.SchemaResponse
	(&parameterGroupResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema returned diagnostics: %v", resp.Diagnostics.Errors())
	}
	raw, ok := resp.Schema.Attributes["parameter_group_desc"]
	if !ok {
		t.Fatal("parameter_group_desc attribute is missing from the schema")
	}
	attr, ok := raw.(schema.StringAttribute)
	if !ok {
		t.Fatalf("parameter_group_desc should be a string attribute, got %T", raw)
	}
	if !attr.Optional || attr.Required || attr.Computed {
		t.Fatalf("parameter_group_desc should be Optional non-Computed only, got optional=%v required=%v computed=%v", attr.Optional, attr.Required, attr.Computed)
	}
	if len(attr.PlanModifiers) != 0 {
		t.Fatalf("parameter_group_desc must not rewrite the planned value, got %d plan modifiers", len(attr.PlanModifiers))
	}
}

// TestUnitKvstoreParameterGroupEngineVersionNormalization pins the shared engine version
// form: short API spellings are normalized to the request form so the list wire filter and
// the local comparison cannot drop matching groups.
func TestUnitKvstoreParameterGroupEngineVersionNormalization(t *testing.T) {
	cases := map[string]string{
		"5":     "5.0",
		"5.0":   "5.0",
		" 6 ":   "6.0",
		"7.0":   "7.0",
		" 1.0 ": "1.0",
		"":      "",
		"  ":    "",
	}
	for input, want := range cases {
		if got := canonicalEngineVersion(input); got != want {
			t.Fatalf("canonicalEngineVersion(%q) = %q, want %q", input, got, want)
		}
	}
	if !engineVersionsEqual("5", "5.0") || !engineVersionsEqual(" 6 ", "6.0") {
		t.Fatal("engineVersionsEqual should compare canonical forms")
	}
	if engineVersionsEqual("5", "6.0") {
		t.Fatal("engineVersionsEqual must distinguish different versions")
	}
}

// TestUnitKvstoreParameterGroupReconcileMatchesPlan pins the reconcile adoption contract:
// only a group whose mutable fields also match the plan may be adopted as the created group;
// a pre-existing group sharing the creation identity but carrying another description or
// parameter set must stay unconverged instead of returning create success.
func TestUnitKvstoreParameterGroupReconcileMatchesPlan(t *testing.T) {
	plan := &parameterGroupResourceModel{
		Category:           types.StringValue("standard"),
		EngineType:         types.StringValue("redis"),
		EngineVersion:      types.StringValue("5.0"),
		ParameterGroupName: types.StringValue("tf_reconcile_group"),
		ParameterGroupDesc: types.StringValue("Managed by Terraform"),
		Parameters:         types.MapValueMust(types.StringType, map[string]attr.Value{"hz": types.StringValue("20")}),
	}
	base := func() map[string]interface{} {
		return map[string]interface{}{
			"ParamGroupId":       "grp-existing",
			"ParameterGroupName": "tf_reconcile_group",
			"Engine":             "redis",
			"EngineVersion":      "5",
			"Category":           float64(0),
			"ParameterGroupDesc": "Managed by Terraform",
			"ParamGroupsDetails": []interface{}{
				map[string]interface{}{"ParamName": "hz", "ParamValue": "20"},
			},
		}
	}
	if got, err := parameterGroupMatchesPlan(base(), plan); err != nil || !got {
		t.Fatalf("matching detail should converge: got %v err %v", got, err)
	}
	differentDesc := base()
	differentDesc["ParameterGroupDesc"] = "pre-existing"
	if got, err := parameterGroupMatchesPlan(differentDesc, plan); err != nil || got {
		t.Fatalf("a group with another description must not converge: got %v err %v", got, err)
	}
	differentParams := base()
	differentParams["ParamGroupsDetails"] = []interface{}{
		map[string]interface{}{"ParamName": "hz", "ParamValue": "10"},
	}
	if got, err := parameterGroupMatchesPlan(differentParams, plan); err != nil || got {
		t.Fatalf("a group with other parameters must not converge: got %v err %v", got, err)
	}
	missingDetails := base()
	delete(missingDetails, "ParamGroupsDetails")
	if got, err := parameterGroupMatchesPlan(missingDetails, plan); err != nil || got {
		t.Fatalf("a response without parameter details must not converge: got %v err %v", got, err)
	}
}
