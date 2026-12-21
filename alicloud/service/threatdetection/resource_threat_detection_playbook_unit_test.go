package threatdetection

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitThreatDetectionPlaybookPendingRetryable(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "still exists", err: fmt.Errorf("read: %w", errPlaybookStillExists), want: true},
		{name: "not published", err: fmt.Errorf("read: %w", errPlaybookNotPublished), want: true},
		{name: "access denied", err: errors.New("AccessDenied"), want: false},
		{name: "invalid argument", err: errors.New("InvalidParameter"), want: false},
		{name: "nil", err: nil, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := playbookPendingRetryable(tc.err); got != tc.want {
				t.Fatalf("playbookPendingRetryable(%v) = %t, want %t", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookTaskFlowEqual(t *testing.T) {
	for _, tc := range []struct {
		name  string
		left  string
		right string
		want  bool
	}{
		{name: "formatting and object order", left: `{"first":1,"second":[2,3]}`, right: "{\n  \"second\": [2, 3],\n  \"first\": 1\n}", want: true},
		{name: "real value change", left: `{"first":1,"second":[2,3]}`, right: `{"first":2,"second":[2,3]}`, want: false},
		{name: "equivalent number forms", left: `{"number":1000,"decimal":1}`, right: `{"number":1e3,"decimal":1.0}`, want: true},
		{name: "large integer change", left: `{"number":9007199254740993}`, right: `{"number":9007199254740992}`, want: false},
		{name: "large integer formatting", left: `{"number":9007199254740993}`, right: "{\"number\":9007199254740993.0}", want: true},
		{name: "duplicate key value order", left: `{"key":1,"key":2}`, right: `{"key":2,"key":1}`, want: false},
		{name: "duplicate key removed", left: `{"key":1,"key":2}`, right: `{"key":2}`, want: false},
		{name: "duplicate key members reordered", left: `{"first":1,"second":2,"first":3}`, right: `{"second":2,"first":1,"first":3}`, want: true},
		{name: "multiple JSON values", left: `{"key":1} {"key":1}`, right: `{"key":1}`, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := playbookTaskFlowEqual(types.StringValue(tc.left), types.StringValue(tc.right)); got != tc.want {
				t.Fatalf("playbookTaskFlowEqual(%s, %s) = %t, want %t", tc.left, tc.right, got, tc.want)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookImportType(t *testing.T) {
	for _, tc := range []struct {
		name         string
		playbookType string
		wantError    bool
	}{
		{name: "user", playbookType: "user"},
		{name: "preset", playbookType: "preset", wantError: true},
		{name: "component", playbookType: "component", wantError: true},
		{name: "missing", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			object := map[string]interface{}{}
			if tc.playbookType != "" {
				object["PlaybookType"] = tc.playbookType
			}
			if err := validatePlaybookImportType(object); (err != nil) != tc.wantError {
				t.Fatalf("validatePlaybookImportType error=%v, wantError=%t", err, tc.wantError)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookUnpublishRejected(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plan  types.Int64
		state types.Int64
		want  bool
	}{
		{name: "published to unpublished", plan: types.Int64Value(0), state: types.Int64Value(1), want: true},
		{name: "remain published", plan: types.Int64Value(1), state: types.Int64Value(1)},
		{name: "remain unpublished", plan: types.Int64Value(0), state: types.Int64Value(0)},
		{name: "unknown plan", plan: types.Int64Unknown(), state: types.Int64Value(1)},
		{name: "unknown state", plan: types.Int64Value(0), state: types.Int64Unknown()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := playbookUnpublishRejected(tc.plan, tc.state); got != tc.want {
				t.Fatalf("playbookUnpublishRejected = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookModifyPlanRestoresComputed(t *testing.T) {
	ctx := context.Background()
	r := &playbookResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	value := func(overrides map[string]tftypes.Value) tftypes.Value {
		values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for name, attrType := range objectType.AttributeTypes {
			values[name] = tftypes.NewValue(attrType, nil)
		}
		for name, item := range overrides {
			values[name] = item
		}
		return tftypes.NewValue(objectType, values)
	}
	common := map[string]tftypes.Value{
		"id":                  tftypes.NewValue(tftypes.String, "playbook-id"),
		"playbook_name":       tftypes.NewValue(tftypes.String, "playbook"),
		"playbook_param_type": tftypes.NewValue(tftypes.String, "custom"),
		"playbook_status":     tftypes.NewValue(tftypes.Number, int64(0)),
		"playbook_task_flow":  tftypes.NewValue(tftypes.String, "[]"),
	}
	stateValues := map[string]tftypes.Value{
		"playbook_version":        tftypes.NewValue(tftypes.String, "version"),
		"playbook_task_flow_uuid": tftypes.NewValue(tftypes.String, "flow-id"),
		"update_time":             tftypes.NewValue(tftypes.String, "123"),
	}
	for name, item := range common {
		stateValues[name] = item
	}
	stateValues["playbook_task_flow"] = tftypes.NewValue(tftypes.String, `{"a":1,"b":2}`)
	planValues := map[string]tftypes.Value{
		"playbook_version":        tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"playbook_task_flow_uuid": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"update_time":             tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	}
	for name, item := range common {
		planValues[name] = item
	}
	planValues["playbook_task_flow"] = tftypes.NewValue(tftypes.String, `{"a":1,"b":2}`)
	stateRaw := value(stateValues)
	planRaw := value(planValues)
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw}}
	r.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planRaw},
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
	}
	var got playbookResourceModel
	if diags := resp.Plan.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading modified plan: %v", diags)
	}
	if got.PlaybookVersion.ValueString() != "version" || got.PlaybookTaskFlowUuid.ValueString() != "flow-id" || got.UpdateTime.ValueString() != "123" || got.PlaybookTaskFlow.ValueString() != `{"a":1,"b":2}` {
		t.Fatalf("computed values were not restored: version=%s flow=%s update=%s task=%s", got.PlaybookVersion.ValueString(), got.PlaybookTaskFlowUuid.ValueString(), got.UpdateTime.ValueString(), got.PlaybookTaskFlow.ValueString())
	}
}

func TestUnitThreatDetectionPlaybookModifyPlanKeepsWriteResultsUnknown(t *testing.T) {
	ctx := context.Background()
	r := &playbookResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	value := func(name string, version interface{}) tftypes.Value {
		values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for attribute, attrType := range objectType.AttributeTypes {
			values[attribute] = tftypes.NewValue(attrType, nil)
		}
		values["id"] = tftypes.NewValue(tftypes.String, "playbook-id")
		values["playbook_name"] = tftypes.NewValue(tftypes.String, name)
		values["playbook_param_type"] = tftypes.NewValue(tftypes.String, "custom")
		values["playbook_status"] = tftypes.NewValue(tftypes.Number, int64(0))
		values["playbook_task_flow"] = tftypes.NewValue(tftypes.String, "[]")
		values["playbook_version"] = tftypes.NewValue(tftypes.String, version)
		return tftypes.NewValue(objectType, values)
	}
	planRaw := value("new-name", tftypes.UnknownValue)
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw}}
	r.ModifyPlan(ctx, fwresource.ModifyPlanRequest{
		Plan:  tfsdk.Plan{Schema: schemaResp.Schema, Raw: planRaw},
		State: tfsdk.State{Schema: schemaResp.Schema, Raw: value("old-name", "old-version")},
	}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
	}
	var got playbookResourceModel
	if diags := resp.Plan.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading modified plan: %v", diags)
	}
	if !got.PlaybookVersion.IsUnknown() {
		t.Fatalf("write plan pinned playbook_version to %q instead of unknown", got.PlaybookVersion.ValueString())
	}
}

func TestUnitThreatDetectionPlaybookPlanImportEquivalence(t *testing.T) {
	state := playbookResourceModel{
		PlaybookName:        types.StringValue("playbook"),
		PlaybookDescription: types.StringValue("description"),
		PlaybookParamType:   types.StringValue("custom"),
		PlaybookStatus:      types.Int64Value(0),
		PlaybookTaskFlow:    types.StringValue("[]"),
		PlaybookInputConfigs: []playbookInputConfigModel{{
			FieldName:        types.StringValue("field"),
			FieldType:        types.StringValue("String"),
			DefaultValue:     types.StringValue("value"),
			Required:         types.BoolValue(false),
			Arrayed:          types.BoolValue(false),
			FieldPath:        types.StringValue("local.path"),
			FieldCheckRegex:  types.StringValue("rule"),
			FieldClass:       types.StringValue("normal"),
			FieldDescription: types.StringValue("description"),
		}},
	}
	plan := state
	plan.PlaybookInputConfigs = []playbookInputConfigModel{{
		FieldName:        types.StringValue("field"),
		FieldType:        types.StringValue("String"),
		DefaultValue:     types.StringValue("value"),
		Required:         types.BoolValue(false),
		Arrayed:          types.BoolValue(false),
		FieldPath:        types.StringValue("local.path"),
		FieldCheckRegex:  types.StringValue("rule"),
		FieldClass:       types.StringValue("normal"),
		FieldDescription: types.StringValue("description"),
	}}
	if playbookPlanHasWriteChanges(&plan, &state) {
		t.Fatal("import-only null representations must not suppress computed state restoration")
	}
	plan.PlaybookInputConfigs[0].FieldCheckRegex = types.StringValue("changed")
	if !playbookPlanHasWriteChanges(&plan, &state) {
		t.Fatal("a real regex update must keep computed attributes unknown")
	}
	plan = state
	plan.PlaybookInputConfigs = nil
	if !playbookPlanHasWriteChanges(&plan, &state) {
		t.Fatal("clearing input configurations must keep computed attributes unknown")
	}
}

func TestUnitThreatDetectionPlaybookImportRestoresReadableInputValues(t *testing.T) {
	object := map[string]interface{}{playbookInputConfigsName: []interface{}{
		map[string]interface{}{
			"FieldName":  "field",
			"FieldClass": "normal",
			"Required":   false,
			"Arrayed":    false,
		},
	}}
	got := playbookInputConfigsFromObject(object, nil, true)
	if len(got) != 1 {
		t.Fatalf("imported input count=%d, want 1", len(got))
	}
	if got[0].FieldClass.ValueString() != "normal" || got[0].Required.IsNull() || got[0].Required.ValueBool() || got[0].Arrayed.IsNull() || got[0].Arrayed.ValueBool() {
		t.Fatalf("readable import values were not preserved: %#v", got[0])
	}
}

func TestUnitThreatDetectionPlaybookPlanWriteConsistency(t *testing.T) {
	ctx := context.Background()
	r := &playbookResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	timeoutValue := func(update string) timeouts.Value {
		attrTypes := map[string]attr.Type{"create": types.StringType, "update": types.StringType, "delete": types.StringType}
		object, diags := types.ObjectValue(attrTypes, map[string]attr.Value{
			"create": types.StringValue("30m"),
			"update": types.StringValue(update),
			"delete": types.StringValue("30m"),
		})
		if diags.HasError() {
			t.Fatalf("building timeout fixture: %v", diags)
		}
		return timeouts.Value{Object: object}
	}
	newModel := func(status int64) playbookResourceModel {
		model := playbookStateFromObject(map[string]interface{}{
			"PlaybookUuid":      "playbook-id",
			"PlaybookName":      "playbook",
			"PlaybookParamType": "custom",
			"PlaybookStatus":    status,
			"PlaybookTaskFlow":  "[]",
			"PlaybookVersion":   "old-version",
		}, nil)
		model.PlaybookStatus = types.Int64Value(status)
		model.PlaybookInputConfigs = []playbookInputConfigModel{
			{FieldName: types.StringValue("first"), FieldPath: types.StringValue("first.path"), FieldClass: types.StringValue("normal"), Required: types.BoolValue(false), Arrayed: types.BoolValue(false)},
			{FieldName: types.StringValue("second"), FieldPath: types.StringValue("second.path"), FieldClass: types.StringValue("custom"), Required: types.BoolValue(false), Arrayed: types.BoolValue(false)},
		}
		return model
	}
	reorder := func(model *playbookResourceModel) {
		model.PlaybookInputConfigs[0], model.PlaybookInputConfigs[1] = model.PlaybookInputConfigs[1], model.PlaybookInputConfigs[0]
	}
	for _, tc := range []struct {
		name        string
		status      int64
		mutateState func(*playbookResourceModel)
		mutatePlan  func(*playbookResourceModel)
		wantUpdate  bool
		wantWrite   bool
		wantPublish bool
	}{
		{name: "published unchanged", status: 1, mutatePlan: func(*playbookResourceModel) {}},
		{name: "equivalent workflow formatting", status: 1, mutatePlan: func(model *playbookResourceModel) { model.PlaybookTaskFlow = types.StringValue("[\n]") }, wantUpdate: true},
		{name: "field path removed", mutatePlan: func(model *playbookResourceModel) { model.PlaybookInputConfigs[0].FieldPath = types.StringNull() }, wantUpdate: true, wantWrite: true},
		{name: "field class restored to default", mutatePlan: func(model *playbookResourceModel) {
			model.PlaybookInputConfigs[1].FieldClass = types.StringValue("normal")
		}, wantUpdate: true, wantWrite: true},
		{name: "published reorder publishes", status: 1, mutatePlan: reorder, wantWrite: true, wantPublish: true},
		{name: "unpublished reorder is not a write", status: 0, mutatePlan: reorder},
		{
			name:   "published timeout only does not publish",
			status: 1,
			mutateState: func(model *playbookResourceModel) {
				model.Timeouts = timeoutValue("10m")
			},
			mutatePlan: func(model *playbookResourceModel) {
				model.Timeouts = timeoutValue("30m")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := newModel(tc.status)
			plan := newModel(tc.status)
			plan.PlaybookVersion = types.StringUnknown()
			if tc.mutateState != nil {
				tc.mutateState(&state)
			}
			tc.mutatePlan(&plan)
			if got := playbookUpdateChanged(&plan, &state); got != tc.wantUpdate {
				t.Fatalf("playbookUpdateChanged=%t, want %t", got, tc.wantUpdate)
			}
			if got := playbookPlanHasWriteChanges(&plan, &state); got != tc.wantWrite {
				t.Fatalf("playbookPlanHasWriteChanges=%t, want %t", got, tc.wantWrite)
			}
			if got := playbookPublishNeeded(&plan, &state); got != tc.wantPublish {
				t.Fatalf("playbookPublishNeeded=%t, want %t", got, tc.wantPublish)
			}

			planDocument := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := planDocument.Set(ctx, &plan); diags.HasError() {
				t.Fatalf("setting plan fixture: %v", diags)
			}
			stateDocument := tfsdk.State{Schema: schemaResp.Schema}
			if diags := stateDocument.Set(ctx, &state); diags.HasError() {
				t.Fatalf("setting state fixture: %v", diags)
			}
			resp := &fwresource.ModifyPlanResponse{Plan: planDocument}
			r.ModifyPlan(ctx, fwresource.ModifyPlanRequest{Plan: planDocument, State: stateDocument}, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("ModifyPlan returned diagnostics: %v", resp.Diagnostics)
			}
			var got playbookResourceModel
			if diags := resp.Plan.Get(ctx, &got); diags.HasError() {
				t.Fatalf("reading modified plan: %v", diags)
			}
			if tc.wantWrite != got.PlaybookVersion.IsUnknown() {
				t.Fatalf("playbook_version unknown=%t, want %t", got.PlaybookVersion.IsUnknown(), tc.wantWrite)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookDuplicateConfigOrder(t *testing.T) {
	prior := []playbookInputConfigModel{
		{FieldName: types.StringValue("same"), FieldType: types.StringValue("String")},
		{FieldName: types.StringValue("same"), FieldType: types.StringValue("Integer")},
	}
	object := map[string]interface{}{playbookInputConfigsName: []interface{}{
		map[string]interface{}{"FieldName": "same", "FieldType": "Integer"},
		map[string]interface{}{"FieldName": "same", "FieldType": "String"},
	}}
	got := playbookInputConfigsFromObject(object, prior, true)
	if len(got) != 2 || got[0].FieldType.ValueString() != "String" || got[1].FieldType.ValueString() != "Integer" {
		t.Fatalf("duplicate input names did not retain their deterministic configured order: %#v", got)
	}

	priorOutput := []playbookOutputConfigModel{
		{FieldName: types.StringValue("same"), FieldType: types.StringValue("String")},
		{FieldName: types.StringValue("same"), FieldType: types.StringValue("Integer")},
	}
	outputObject := map[string]interface{}{playbookOutputConfigsName: []interface{}{
		map[string]interface{}{"FieldName": "same", "FieldType": "Integer"},
		map[string]interface{}{"FieldName": "same", "FieldType": "String"},
	}}
	gotOutput := playbookOutputConfigsFromObject(outputObject, priorOutput, true)
	if len(gotOutput) != 2 || gotOutput[0].FieldType.ValueString() != "String" || gotOutput[1].FieldType.ValueString() != "Integer" {
		t.Fatalf("duplicate output names did not retain their deterministic configured order: %#v", gotOutput)
	}
}

func TestUnitThreatDetectionPlaybookSchemaValidation(t *testing.T) {
	ctx := context.Background()
	r := &playbookResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	description := schemaResp.Schema.Attributes["playbook_description"].(resourceschema.StringAttribute)
	taskFlow := schemaResp.Schema.Attributes["playbook_task_flow"].(resourceschema.StringAttribute)
	for _, tc := range []struct {
		name       string
		attribute  string
		validators []validator.String
		value      types.String
		wantError  bool
	}{
		{name: "description empty", attribute: "playbook_description", validators: description.Validators, value: types.StringValue(""), wantError: true},
		{name: "description multibyte within character limit", attribute: "playbook_description", validators: description.Validators, value: types.StringValue(strings.Repeat("汉", 171))},
		{name: "description above character limit", attribute: "playbook_description", validators: description.Validators, value: types.StringValue(strings.Repeat("汉", 513)), wantError: true},
		{name: "task flow empty", attribute: "playbook_task_flow", validators: taskFlow.Validators, value: types.StringValue(""), wantError: true},
		{name: "task flow invalid JSON", attribute: "playbook_task_flow", validators: taskFlow.Validators, value: types.StringValue("not-json"), wantError: true},
		{name: "task flow valid JSON", attribute: "playbook_task_flow", validators: taskFlow.Validators, value: types.StringValue(`[{"id":"start"}]`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			for _, item := range tc.validators {
				item.ValidateString(ctx, validator.StringRequest{Path: path.Root(tc.attribute), ConfigValue: tc.value}, resp)
			}
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("validation error = %t, want %t; diagnostics: %v", got, tc.wantError, resp.Diagnostics)
			}
		})
	}
}

func TestUnitThreatDetectionPlaybookRejectsUnknownNestedConfig(t *testing.T) {
	ctx := context.Background()
	r := &playbookResource{}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objectType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	inputListType := objectType.AttributeTypes["playbook_input_configs"].(tftypes.List)
	inputObjectType := inputListType.ElementType.(tftypes.Object)
	objectValue := func(inputOverrides map[string]tftypes.Value) tftypes.Value {
		inputValues := make(map[string]tftypes.Value, len(inputObjectType.AttributeTypes))
		for name, attrType := range inputObjectType.AttributeTypes {
			inputValues[name] = tftypes.NewValue(attrType, nil)
		}
		for name, item := range inputOverrides {
			inputValues[name] = item
		}
		values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
		for name, attrType := range objectType.AttributeTypes {
			values[name] = tftypes.NewValue(attrType, nil)
		}
		values["id"] = tftypes.NewValue(tftypes.String, "playbook-id")
		values["playbook_name"] = tftypes.NewValue(tftypes.String, "playbook")
		values["playbook_param_type"] = tftypes.NewValue(tftypes.String, "custom")
		values["playbook_status"] = tftypes.NewValue(tftypes.Number, int64(0))
		values["playbook_task_flow"] = tftypes.NewValue(tftypes.String, "[]")
		values["playbook_input_configs"] = tftypes.NewValue(inputListType, []tftypes.Value{tftypes.NewValue(inputObjectType, inputValues)})
		return tftypes.NewValue(objectType, values)
	}

	createRaw := objectValue(map[string]tftypes.Value{
		"field_name":        tftypes.NewValue(tftypes.String, "field"),
		"default_value":     tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
		"required":          tftypes.NewValue(tftypes.Bool, false),
		"field_class":       tftypes.NewValue(tftypes.String, "normal"),
		"field_check_regex": tftypes.NewValue(tftypes.String, "rule"),
	})
	createResp := &fwresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, fwresource.CreateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: createRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: createRaw},
	}, createResp)
	if !createResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(createResp.Diagnostics), "default_value") {
		t.Fatalf("Create must reject an unknown nested string before RPC, diagnostics: %v", createResp.Diagnostics)
	}

	stateRaw := objectValue(map[string]tftypes.Value{
		"field_name":    tftypes.NewValue(tftypes.String, "field"),
		"default_value": tftypes.NewValue(tftypes.String, "value"),
		"required":      tftypes.NewValue(tftypes.Bool, false),
	})
	updateRaw := objectValue(map[string]tftypes.Value{
		"field_name":    tftypes.NewValue(tftypes.String, "field"),
		"default_value": tftypes.NewValue(tftypes.String, "value"),
		"required":      tftypes.NewValue(tftypes.Bool, tftypes.UnknownValue),
	})
	updateResp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw}}
	r.Update(ctx, fwresource.UpdateRequest{
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: updateRaw},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: stateRaw},
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: updateRaw},
	}, updateResp)
	if !updateResp.Diagnostics.HasError() || !strings.Contains(fmt.Sprint(updateResp.Diagnostics), "required") {
		t.Fatalf("Update must reject an unknown nested bool before RPC, diagnostics: %v", updateResp.Diagnostics)
	}
}
