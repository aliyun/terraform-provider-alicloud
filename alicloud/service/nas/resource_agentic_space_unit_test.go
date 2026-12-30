package nas

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func agenticSpaceUnitPlan(description types.String, fileCountLimit, sizeLimit int64) *agenticSpaceResourceModel {
	return &agenticSpaceResourceModel{
		Description: description,
		Quota: []agenticSpaceQuotaModel{
			{
				FileCountLimit: types.Int64Value(fileCountLimit),
				SizeLimit:      types.Int64Value(sizeLimit),
			},
		},
	}
}

func TestUnitAgenticSpaceMatchesPlan(t *testing.T) {
	plan := agenticSpaceUnitPlan(types.StringValue("planned"), 20000, 21474836480)

	cases := []struct {
		name               string
		current            agenticSpaceResourceModel
		descriptionChanged bool
		quotaChanged       bool
		want               bool
	}{
		{
			name:               "both written and converged",
			current:            *agenticSpaceUnitPlan(types.StringValue("planned"), 20000, 21474836480),
			descriptionChanged: true,
			quotaChanged:       true,
			want:               true,
		},
		{
			name:               "description written but not converged",
			current:            *agenticSpaceUnitPlan(types.StringValue("stale"), 20000, 21474836480),
			descriptionChanged: true,
			quotaChanged:       true,
			want:               false,
		},
		{
			name:               "quota written but not converged",
			current:            *agenticSpaceUnitPlan(types.StringValue("planned"), 10000, 21474836480),
			descriptionChanged: true,
			quotaChanged:       true,
			want:               false,
		},
		{
			name:               "unwritten description drift does not block quota convergence",
			current:            *agenticSpaceUnitPlan(types.StringValue("drifted-out-of-band"), 20000, 21474836480),
			descriptionChanged: false,
			quotaChanged:       true,
			want:               true,
		},
		{
			name:               "unwritten quota drift does not block description convergence",
			current:            *agenticSpaceUnitPlan(types.StringValue("planned"), 10000, 10737418240),
			descriptionChanged: true,
			quotaChanged:       false,
			want:               true,
		},
		{
			name:               "no field written converges immediately",
			current:            *agenticSpaceUnitPlan(types.StringValue("drifted-out-of-band"), 10000, 10737418240),
			descriptionChanged: false,
			quotaChanged:       false,
			want:               true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := agenticSpaceMatchesPlan(tc.current, plan, tc.descriptionChanged, tc.quotaChanged); got != tc.want {
				t.Fatalf("agenticSpaceMatchesPlan = %v, want %v", got, tc.want)
			}
		})
	}

	nullPlan := agenticSpaceUnitPlan(types.StringNull(), 20000, 21474836480)
	if !agenticSpaceMatchesPlan(*agenticSpaceUnitPlan(types.StringNull(), 20000, 21474836480), nullPlan, true, true) {
		t.Fatal("a null planned description must converge with an omitted server description")
	}
	if !agenticSpaceMatchesPlan(*agenticSpaceUnitPlan(types.StringValue(""), 20000, 21474836480), nullPlan, true, true) {
		t.Fatal("an empty server description must converge with a null planned description")
	}
}

func TestUnitAgenticSpaceDescriptionSemantics(t *testing.T) {
	if got := agenticSpaceDescriptionState(nil); !got.IsNull() {
		t.Fatalf("agenticSpaceDescriptionState(nil) = %v, want null", got)
	}
	if got := agenticSpaceDescriptionState(""); !got.IsNull() {
		t.Fatalf("agenticSpaceDescriptionState(empty) = %v, want null", got)
	}
	if got := agenticSpaceDescriptionState("desc"); got.IsNull() || got.ValueString() != "desc" {
		t.Fatalf("agenticSpaceDescriptionState(desc) = %v, want desc", got)
	}
	if got := agenticSpaceDescriptionState(42); !got.IsNull() {
		t.Fatalf("agenticSpaceDescriptionState(42) = %v, want null", got)
	}

	if !agenticSpaceDescriptionEqual(types.StringNull(), types.StringValue("")) {
		t.Fatal("null and empty string descriptions must compare equal")
	}
	if !agenticSpaceDescriptionEqual(types.StringNull(), types.StringNull()) {
		t.Fatal("null and null descriptions must compare equal")
	}
	if agenticSpaceDescriptionEqual(types.StringNull(), types.StringValue("desc")) {
		t.Fatal("null and a non-empty description must not compare equal")
	}
	if agenticSpaceDescriptionEqual(types.StringValue(""), types.StringValue("desc")) {
		t.Fatal("empty and a non-empty description must not compare equal")
	}
	if !agenticSpaceDescriptionEqual(types.StringValue("desc"), types.StringValue("desc")) {
		t.Fatal("equal descriptions must compare equal")
	}
}

func TestUnitAgenticSpaceDescriptionValidator(t *testing.T) {
	var schemaResponse resource.SchemaResponse
	NewAgenticSpaceResource().Schema(context.Background(), resource.SchemaRequest{}, &schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResponse.Diagnostics)
	}
	description, ok := schemaResponse.Schema.Attributes["description"].(fwschema.StringAttribute)
	if !ok {
		t.Fatalf("description attribute has type %T", schemaResponse.Schema.Attributes["description"])
	}
	if len(description.Validators) == 0 {
		t.Fatal("description must carry a length validator")
	}

	cases := []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{name: "null is skipped", value: types.StringNull(), wantError: false},
		{name: "unknown is skipped", value: types.StringUnknown(), wantError: false},
		{name: "empty string", value: types.StringValue(""), wantError: true},
		{name: "single character", value: types.StringValue("a"), wantError: true},
		{name: "single han character", value: types.StringValue("中"), wantError: true},
		{name: "two characters", value: types.StringValue("ab"), wantError: false},
		{name: "two han characters", value: types.StringValue("中文"), wantError: false},
		{name: "128 characters", value: types.StringValue(strings.Repeat("a", 128)), wantError: false},
		{name: "128 han characters", value: types.StringValue(strings.Repeat("中", 128)), wantError: false},
		{name: "129 characters", value: types.StringValue(strings.Repeat("a", 129)), wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var response validator.StringResponse
			for _, descriptionValidator := range description.Validators {
				descriptionValidator.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("description"),
					ConfigValue: tc.value,
				}, &response)
			}
			if response.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("validation error = %v, want %v (diagnostics: %v)", response.Diagnostics.HasError(), tc.wantError, response.Diagnostics)
			}
		})
	}
}
