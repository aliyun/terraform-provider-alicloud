package autoscaling

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func alarmTaskUnitExpressions() types.Set {
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	makeExpression := func(metric string) attr.Value {
		return types.ObjectValueMust(alarmTaskExpressionAttributeTypes(), map[string]attr.Value{
			"metric_name":         types.StringValue(metric),
			"comparison_operator": types.StringValue(">="),
			"period":              types.Int64Value(300),
			"statistics":          types.StringValue("Average"),
			"threshold":           types.Float64Value(60),
		})
	}
	return types.SetValueMust(objectType, []attr.Value{
		makeExpression("CpuUtilization"),
		makeExpression("MemoryUtilization"),
	})
}

// TestUnitAlarmTaskCreateRequestOperatorRequiresExpressions pins the CreateAlarm
// request shape: expressions_logic_operator is sent only for a multi-metric
// request. A single-metric plan carrying an operator inherited from state (for
// example during a replacement) must not leak it into the request.
func TestUnitAlarmTaskCreateRequestOperatorRequiresExpressions(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	actions := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("arn:acs:ess:rule")})
	base := alarmTaskResourceModel{
		ScalingGroupId:           types.StringValue("sg-1"),
		Name:                     types.StringValue("alarm"),
		MetricType:               types.StringValue("system"),
		MetricName:               types.StringValue("CpuUtilization"),
		Threshold:                types.Float64Value(70),
		AlarmActions:             actions,
		Dimensions:               types.MapNull(types.StringType),
		Expressions:              types.SetNull(objectType),
		EvaluationCount:          types.Int64Null(),
		ExpressionsLogicOperator: types.StringValue("||"),
	}

	for name, expressions := range map[string]types.Set{
		"null expressions":  types.SetNull(objectType),
		"empty expressions": types.SetValueMust(objectType, []attr.Value{}),
	} {
		plan := base
		plan.Expressions = expressions
		request := alarmTaskCreateRequest(plan)
		if _, ok := request["ExpressionsLogicOperator"]; ok {
			t.Fatalf("%s: single-metric request must not carry ExpressionsLogicOperator, got %v", name, request["ExpressionsLogicOperator"])
		}
		if _, ok := request["Expression"]; ok {
			t.Fatalf("%s: single-metric request must not carry Expression", name)
		}
	}

	multi := base
	multi.Expressions = alarmTaskUnitExpressions()
	multi.ExpressionsLogicOperator = types.StringValue("||")
	request := alarmTaskCreateRequest(multi)
	if got := request["ExpressionsLogicOperator"]; got != "||" {
		t.Fatalf("multi-metric request ExpressionsLogicOperator = %v, want ||", got)
	}
	if _, ok := request["Expression"]; !ok {
		t.Fatal("multi-metric request must carry Expression")
	}
}

// TestUnitAlarmTaskAdoptionMatchAllowsOmittedName pins the reconciliation
// contract for a nameless CreateAlarm: Name is not required for the baseline
// matcher, while a configured Name must still match exactly.
func TestUnitAlarmTaskAdoptionMatchAllowsOmittedName(t *testing.T) {
	object := map[string]interface{}{
		"ScalingGroupId":           "sg-1",
		"MetricType":               "system",
		"MetricName":               "CpuUtilization",
		"Threshold":                70.0,
		"Period":                   300,
		"Statistics":               "Average",
		"ComparisonOperator":       ">=",
		"Effective":                "* * * * * ?",
		"ExpressionsLogicOperator": "&&",
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
	request := map[string]interface{}{
		"ScalingGroupId": "sg-1",
		"MetricType":     "system",
		"MetricName":     "CpuUtilization",
		"Threshold":      70.0,
		"AlarmAction":    []interface{}{"arn:acs:ess:rule"},
	}
	if !alarmTaskMatchesCreateRequest(object, request) {
		t.Fatal("a nameless create request must match its full-configuration candidate")
	}
	namedRequest := map[string]interface{}{
		"ScalingGroupId": "sg-1",
		"Name":           "configured-name",
		"MetricType":     "system",
		"MetricName":     "CpuUtilization",
		"Threshold":      70.0,
		"AlarmAction":    []interface{}{"arn:acs:ess:rule"},
	}
	if alarmTaskMatchesCreateRequest(object, namedRequest) {
		t.Fatal("a configured Name must still be compared")
	}
	object["Name"] = "configured-name"
	if !alarmTaskMatchesCreateRequest(object, namedRequest) {
		t.Fatal("matching configured Name should match")
	}

	// A nameless request must still match a candidate whose Name was not
	// configured but synthesized by the service.
	synthesized := map[string]interface{}{
		"AlarmTaskId":              "at-1",
		"ScalingGroupId":           "sg-1",
		"Name":                     "service-generated-name",
		"MetricType":               "system",
		"MetricName":               "CpuUtilization",
		"Threshold":                70.0,
		"Period":                   300,
		"Statistics":               "Average",
		"ComparisonOperator":       ">=",
		"Effective":                "* * * * * ?",
		"ExpressionsLogicOperator": "&&",
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
	if !alarmTaskMatchesCreateRequest(synthesized, request) {
		t.Fatal("a nameless create request must match a candidate with a synthesized Name")
	}

	baseline := map[string]struct{}{"at-old": {}}
	existing := map[string]interface{}{
		"AlarmTaskId":              "at-old",
		"ScalingGroupId":           "sg-1",
		"MetricType":               "system",
		"MetricName":               "CpuUtilization",
		"Threshold":                70.0,
		"Period":                   300,
		"Statistics":               "Average",
		"ComparisonOperator":       ">=",
		"Effective":                "* * * * * ?",
		"ExpressionsLogicOperator": "&&",
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
	match, ambiguous := alarmTaskFindAdoptable([]map[string]interface{}{existing, synthesized}, request, baseline)
	if ambiguous || match == nil || match["AlarmTaskId"] != "at-1" {
		t.Fatalf("baseline exclusion with a nameless request failed: match=%v ambiguous=%v", match, ambiguous)
	}
	second := map[string]interface{}{
		"AlarmTaskId":              "at-2",
		"ScalingGroupId":           "sg-1",
		"MetricType":               "system",
		"MetricName":               "CpuUtilization",
		"Threshold":                70.0,
		"Period":                   300,
		"Statistics":               "Average",
		"ComparisonOperator":       ">=",
		"Effective":                "* * * * * ?",
		"ExpressionsLogicOperator": "&&",
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
	match, ambiguous = alarmTaskFindAdoptable([]map[string]interface{}{synthesized, second}, request, baseline)
	if !ambiguous || match != nil {
		t.Fatalf("two new matching tasks must be ambiguous: match=%v ambiguous=%v", match, ambiguous)
	}
	match, ambiguous = alarmTaskFindAdoptable([]map[string]interface{}{synthesized, synthesized}, request, baseline)
	if ambiguous || match == nil || match["AlarmTaskId"] != "at-1" {
		t.Fatalf("duplicate page entry of the same id must not be ambiguous: match=%v ambiguous=%v", match, ambiguous)
	}
	missingID := map[string]interface{}{
		"ScalingGroupId":           "sg-1",
		"MetricType":               "system",
		"MetricName":               "CpuUtilization",
		"Threshold":                70.0,
		"Period":                   300,
		"Statistics":               "Average",
		"ComparisonOperator":       ">=",
		"Effective":                "* * * * * ?",
		"ExpressionsLogicOperator": "&&",
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
	match, ambiguous = alarmTaskFindAdoptable([]map[string]interface{}{missingID}, request, baseline)
	if ambiguous || match != nil {
		t.Fatalf("a candidate without AlarmTaskId must not be adopted: match=%v ambiguous=%v", match, ambiguous)
	}
}

// TestUnitAlarmTaskDimensionsRemoved pins the removal predicate used by both
// ModifyPlan and Update: only a plan that drops a state key is a removal;
// retaining, changing values, adding keys, or an unknown plan are not.
func TestUnitAlarmTaskDimensionsRemoved(t *testing.T) {
	dimensions := func(values map[string]string) types.Map {
		if values == nil {
			return types.MapNull(types.StringType)
		}
		elems := make(map[string]attr.Value, len(values))
		for key, value := range values {
			elems[key] = types.StringValue(value)
		}
		return types.MapValueMust(types.StringType, elems)
	}
	cases := []struct {
		name  string
		plan  types.Map
		state types.Map
		want  bool
	}{
		{"null plan drops all state keys", dimensions(nil), dimensions(map[string]string{"device": "eth0"}), true},
		{"empty plan drops all state keys", dimensions(map[string]string{}), dimensions(map[string]string{"device": "eth0"}), true},
		{"retained key", dimensions(map[string]string{"device": "eth0"}), dimensions(map[string]string{"device": "eth0"}), false},
		{"changed value only", dimensions(map[string]string{"device": "eth1"}), dimensions(map[string]string{"device": "eth0"}), false},
		{"add-only key", dimensions(map[string]string{"device": "eth0", "state": "TCP_TOTAL"}), dimensions(map[string]string{"device": "eth0"}), false},
		{"partial drop plus add", dimensions(map[string]string{"state": "TCP_TOTAL"}), dimensions(map[string]string{"device": "eth0", "cpu": "total"}), true},
		{"unknown plan is deferred", types.MapUnknown(types.StringType), dimensions(map[string]string{"device": "eth0"}), false},
		{"null state", dimensions(map[string]string{}), dimensions(nil), false},
	}
	for _, tc := range cases {
		if got := alarmTaskDimensionsRemoved(tc.plan, tc.state); got != tc.want {
			t.Fatalf("%s: alarmTaskDimensionsRemoved = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func alarmTaskUnitSchemaAndType(t *testing.T) (fwschema.Schema, tftypes.Object) {
	t.Helper()
	ctx := context.Background()
	var schemaResp fwresource.SchemaResponse
	NewAlarmTaskResource().Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatalf("schema type is %T, want tftypes.Object", schemaResp.Schema.Type().TerraformType(ctx))
	}
	return schemaResp.Schema, objType
}

func alarmTaskUnitRawValue(objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if value, ok := overrides[name]; ok {
			values[name] = value
			continue
		}
		values[name] = tftypes.NewValue(attrType, nil)
	}
	return tftypes.NewValue(objType, values)
}

func alarmTaskUnitStringSet(objType tftypes.Object, name string, items ...string) tftypes.Value {
	setType, ok := objType.AttributeTypes[name].(tftypes.Set)
	if !ok {
		panic("attribute " + name + " is not a set")
	}
	values := make([]tftypes.Value, 0, len(items))
	for _, item := range items {
		values = append(values, tftypes.NewValue(setType.ElementType, item))
	}
	return tftypes.NewValue(setType, values)
}

func alarmTaskUnitStringMap(objType tftypes.Object, name string, items map[string]string) tftypes.Value {
	mapType, ok := objType.AttributeTypes[name].(tftypes.Map)
	if !ok {
		panic("attribute " + name + " is not a map")
	}
	values := make(map[string]tftypes.Value, len(items))
	for key, value := range items {
		values[key] = tftypes.NewValue(mapType.ElementType, value)
	}
	return tftypes.NewValue(mapType, values)
}

func alarmTaskUnitExpressionsRaw(objType tftypes.Object) tftypes.Value {
	setType, ok := objType.AttributeTypes["expressions"].(tftypes.Set)
	if !ok {
		panic("expressions attribute is not a set")
	}
	elementType, ok := setType.ElementType.(tftypes.Object)
	if !ok {
		panic("expressions element is not an object")
	}
	entry := func(metric string) tftypes.Value {
		return tftypes.NewValue(elementType, map[string]tftypes.Value{
			"metric_name":         tftypes.NewValue(elementType.AttributeTypes["metric_name"], metric),
			"comparison_operator": tftypes.NewValue(elementType.AttributeTypes["comparison_operator"], ">="),
			"period":              tftypes.NewValue(elementType.AttributeTypes["period"], 300),
			"statistics":          tftypes.NewValue(elementType.AttributeTypes["statistics"], "Average"),
			"threshold":           tftypes.NewValue(elementType.AttributeTypes["threshold"], 60.0),
		})
	}
	return tftypes.NewValue(setType, []tftypes.Value{entry("CpuUtilization"), entry("MemoryUtilization")})
}

// TestUnitAlarmTaskUpdateRejectsResolvedDimensionRemoval drives Update with a
// plan that had unknown dimensions at plan time but resolves to a map missing a
// state key. The guard must fail before any API call and keep the resource.
func TestUnitAlarmTaskUpdateRejectsResolvedDimensionRemoval(t *testing.T) {
	resourceSchema, objType := alarmTaskUnitSchemaAndType(t)
	ctx := context.Background()
	base := func(dimensions tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"id":               tftypes.NewValue(objType.AttributeTypes["id"], "at-1"),
			"scaling_group_id": tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-1"),
			"metric_type":      tftypes.NewValue(objType.AttributeTypes["metric_type"], "system"),
			"metric_name":      tftypes.NewValue(objType.AttributeTypes["metric_name"], "CpuUtilization"),
			"threshold":        tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
			"alarm_actions":    alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
			"dimensions":       dimensions,
		}
	}
	planValue := alarmTaskUnitRawValue(objType, base(alarmTaskUnitStringMap(objType, "dimensions", map[string]string{"state": "TCP_TOTAL"})))
	stateValue := alarmTaskUnitRawValue(objType, base(alarmTaskUnitStringMap(objType, "dimensions", map[string]string{"device": "eth0"})))
	req := fwresource.UpdateRequest{
		Plan:  tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		State: tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.UpdateResponse{State: tfsdk.State{Schema: resourceSchema, Raw: stateValue}}
	(&alarmTaskResource{}).Update(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("Update must reject a resolved plan that drops an existing dimension key")
	}
	text := resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(text, "Removing dimensions is not supported") {
		t.Fatalf("unexpected diagnostic: %s", text)
	}
}

// TestUnitAlarmTaskModifyPlanReplacementResetsLogicOperator pins the
// replacement guard: a replacement plan without expressions resets an operator
// inherited from state to unknown so CreateAlarm does not send it, and rejects
// an explicitly configured operator.
func TestUnitAlarmTaskModifyPlanReplacementResetsLogicOperator(t *testing.T) {
	resourceSchema, objType := alarmTaskUnitSchemaAndType(t)
	ctx := context.Background()
	stateOverrides := map[string]tftypes.Value{
		"id":                         tftypes.NewValue(objType.AttributeTypes["id"], "at-1"),
		"scaling_group_id":           tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-old"),
		"metric_type":                tftypes.NewValue(objType.AttributeTypes["metric_type"], "system"),
		"alarm_actions":              alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
		"expressions":                alarmTaskUnitExpressionsRaw(objType),
		"expressions_logic_operator": tftypes.NewValue(objType.AttributeTypes["expressions_logic_operator"], "||"),
	}
	planOverrides := map[string]tftypes.Value{
		"id":                         tftypes.NewValue(objType.AttributeTypes["id"], "at-1"),
		"scaling_group_id":           tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-new"),
		"metric_type":                tftypes.NewValue(objType.AttributeTypes["metric_type"], "system"),
		"metric_name":                tftypes.NewValue(objType.AttributeTypes["metric_name"], "CpuUtilization"),
		"threshold":                  tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
		"comparison_operator":        tftypes.NewValue(objType.AttributeTypes["comparison_operator"], ">="),
		"alarm_actions":              alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
		"expressions_logic_operator": tftypes.NewValue(objType.AttributeTypes["expressions_logic_operator"], "||"),
	}
	configOverrides := map[string]tftypes.Value{
		"scaling_group_id":    tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-new"),
		"metric_name":         tftypes.NewValue(objType.AttributeTypes["metric_name"], "CpuUtilization"),
		"threshold":           tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
		"comparison_operator": tftypes.NewValue(objType.AttributeTypes["comparison_operator"], ">="),
		"alarm_actions":       alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
	}

	planValue := alarmTaskUnitRawValue(objType, planOverrides)
	stateValue := alarmTaskUnitRawValue(objType, stateOverrides)
	configValue := alarmTaskUnitRawValue(objType, configOverrides)
	req := fwresource.ModifyPlanRequest{
		Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
		Config: tfsdk.Config{Schema: resourceSchema, Raw: configValue},
		State:  tfsdk.State{Schema: resourceSchema, Raw: stateValue},
	}
	resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	(&alarmTaskResource{}).ModifyPlan(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	var operator types.String
	if diags := resp.Plan.GetAttribute(ctx, path.Root("expressions_logic_operator"), &operator); diags.HasError() {
		t.Fatalf("reading planned operator: %v", diags)
	}
	if !operator.IsUnknown() {
		t.Fatalf("replacement single-metric plan operator = %v, want unknown", operator)
	}

	explicitConfig := make(map[string]tftypes.Value, len(configOverrides)+1)
	for key, value := range configOverrides {
		explicitConfig[key] = value
	}
	explicitConfig["expressions_logic_operator"] = tftypes.NewValue(objType.AttributeTypes["expressions_logic_operator"], "||")
	req.Config = tfsdk.Config{Schema: resourceSchema, Raw: alarmTaskUnitRawValue(objType, explicitConfig)}
	resp = &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
	(&alarmTaskResource{}).ModifyPlan(ctx, req, resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("replacement single-metric plan with an explicit operator must be rejected")
	}
	text := resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(text, "expressions_logic_operator requires expressions") {
		t.Fatalf("unexpected diagnostic: %s", text)
	}
}

// TestUnitAlarmTaskStateKeepsConfiguredEffectiveWhenResponseOmitsIt pins the
// restricted-response contract: a DescribeAlarms response that omits Effective
// keeps the configured value instead of clearing it, while a returned value
// still replaces the prior state.
func TestUnitAlarmTaskStateKeepsConfiguredEffectiveWhenResponseOmitsIt(t *testing.T) {
	ctx := context.Background()
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	actions := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("arn:acs:ess:rule")})
	prior := alarmTaskResourceModel{
		Id:                 types.StringValue("at-1"),
		ScalingGroupId:     types.StringValue("sg-1"),
		MetricType:         types.StringValue("system"),
		MetricName:         types.StringValue("CpuUtilization"),
		Period:             types.Int64Value(300),
		Statistics:         types.StringValue("Average"),
		Threshold:          types.Float64Value(70),
		ComparisonOperator: types.StringValue(">="),
		Effective:          types.StringValue("* * 1-2 * * ?"),
		AlarmActions:       actions,
		Dimensions:         types.MapNull(types.StringType),
		Expressions:        types.SetNull(objectType),
		Enable:             types.BoolValue(true),
	}
	object := map[string]interface{}{
		"AlarmTaskId":        "at-1",
		"ScalingGroupId":     "sg-1",
		"MetricType":         "system",
		"MetricName":         "CpuUtilization",
		"Period":             float64(300),
		"Statistics":         "Average",
		"Threshold":          70.0,
		"ComparisonOperator": ">=",
		"Enable":             true,
		"AlarmActions":       []interface{}{"arn:acs:ess:rule"},
	}

	model, diags := alarmTaskState(ctx, object, prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !model.Effective.Equal(types.StringValue("* * 1-2 * * ?")) {
		t.Fatalf("omitted Effective cleared the configured value: %v", model.Effective)
	}

	object["Effective"] = "* * 3-4 * * ?"
	model, diags = alarmTaskState(ctx, object, prior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if model.Effective.ValueString() != "* * 3-4 * * ?" {
		t.Fatalf("returned Effective = %v, want the response value", model.Effective)
	}

	unknownPrior := prior
	unknownPrior.Effective = types.StringUnknown()
	delete(object, "Effective")
	model, diags = alarmTaskState(ctx, object, unknownPrior)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !model.Effective.IsNull() {
		t.Fatalf("unknown prior without a response value must settle to null, got %v", model.Effective)
	}
}

// TestUnitAlarmTaskConvergenceIgnoresAbsentEffective proves the Update wait
// does not depend on a response field that may be omitted, while still waiting
// for a returned value that disagrees with the plan.
func TestUnitAlarmTaskConvergenceIgnoresAbsentEffective(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	actions := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("arn:acs:ess:rule")})
	plan := alarmTaskResourceModel{
		Name:                     types.StringValue("alarm"),
		Description:              types.StringValue("desc"),
		MetricName:               types.StringValue("CpuUtilization"),
		Period:                   types.Int64Value(300),
		Statistics:               types.StringValue("Average"),
		Threshold:                types.Float64Value(70),
		ComparisonOperator:       types.StringValue(">="),
		Effective:                types.StringValue("* * 1-2 * * ?"),
		AlarmActions:             actions,
		Dimensions:               types.MapNull(types.StringType),
		Expressions:              types.SetNull(objectType),
		ExpressionsLogicOperator: types.StringNull(),
		Enable:                   types.BoolValue(true),
	}
	object := map[string]interface{}{
		"Name":                     "alarm",
		"Description":              "desc",
		"MetricName":               "CpuUtilization",
		"Period":                   float64(300),
		"Statistics":               "Average",
		"Threshold":                70.0,
		"ComparisonOperator":       ">=",
		"ExpressionsLogicOperator": "&&",
		"Enable":                   true,
		"AlarmActions":             []interface{}{"arn:acs:ess:rule"},
	}
	if !alarmTaskObjectMatchesPlan(object, plan) {
		t.Fatal("a response without Effective must not block convergence")
	}
	object["Effective"] = "* * 1-2 * * ?"
	if !alarmTaskObjectMatchesPlan(object, plan) {
		t.Fatal("a matching Effective must converge")
	}
	object["Effective"] = "* * 9-10 * * ?"
	if alarmTaskObjectMatchesPlan(object, plan) {
		t.Fatal("a returned Effective that disagrees with the plan must keep waiting")
	}
}

// TestUnitAlarmTaskAdoptionIgnoresAbsentEffective proves the unconfirmed-create
// adoption match skips an Effective field the response does not return.
func TestUnitAlarmTaskAdoptionIgnoresAbsentEffective(t *testing.T) {
	object := map[string]interface{}{
		"AlarmTaskId":        "at-1",
		"ScalingGroupId":     "sg-1",
		"MetricType":         "system",
		"MetricName":         "CpuUtilization",
		"Period":             float64(300),
		"Statistics":         "Average",
		"Threshold":          70.0,
		"ComparisonOperator": ">=",
		"AlarmActions":       []interface{}{"arn:acs:ess:rule"},
	}
	request := map[string]interface{}{
		"ScalingGroupId": "sg-1",
		"MetricType":     "system",
		"MetricName":     "CpuUtilization",
		"Period":         300,
		"Statistics":     "Average",
		"Threshold":      70.0,
		"Effective":      "* * 1-2 * * ?",
		"AlarmAction":    []interface{}{"arn:acs:ess:rule"},
	}
	if !alarmTaskMatchesCreateRequest(object, request) {
		t.Fatal("an absent Effective must not reject the adoption match")
	}
	object["Effective"] = "* * 3-4 * * ?"
	if alarmTaskMatchesCreateRequest(object, request) {
		t.Fatal("a returned Effective that disagrees with the request must reject the adoption match")
	}
	object["Effective"] = "* * 1-2 * * ?"
	if !alarmTaskMatchesCreateRequest(object, request) {
		t.Fatal("a matching Effective must allow the adoption match")
	}
}

// TestUnitAlarmTaskCustomGroupIdRequestShape pins the custom metric write path:
// CreateAlarm carries MetricType custom and GroupId only for custom tasks, and
// ModifyAlarm sends GroupId for custom tasks when it changes or any other
// field changes.
func TestUnitAlarmTaskCustomGroupIdRequestShape(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	actions := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("arn:acs:ess:rule")})
	base := alarmTaskResourceModel{
		Id:                 types.StringValue("at-1"),
		ScalingGroupId:     types.StringValue("sg-1"),
		MetricType:         types.StringValue("custom"),
		MetricName:         types.StringValue("customMetric"),
		Period:             types.Int64Value(300),
		Statistics:         types.StringValue("Average"),
		Threshold:          types.Float64Value(70),
		ComparisonOperator: types.StringValue(">="),
		GroupId:            types.Int64Value(4055401),
		AlarmActions:       actions,
		Dimensions:         types.MapNull(types.StringType),
		Expressions:        types.SetNull(objectType),
		Enable:             types.BoolValue(true),
	}

	createRequest := alarmTaskCreateRequest(base)
	if createRequest["MetricType"] != "custom" {
		t.Fatalf("create MetricType = %v, want custom", createRequest["MetricType"])
	}
	if createRequest["GroupId"] != int64(4055401) {
		t.Fatalf("create GroupId = %v, want 4055401", createRequest["GroupId"])
	}

	systemPlan := base
	systemPlan.MetricType = types.StringValue("system")
	createRequest = alarmTaskCreateRequest(systemPlan)
	if _, ok := createRequest["GroupId"]; ok {
		t.Fatalf("system create request must not carry GroupId, got %v", createRequest["GroupId"])
	}

	state := base
	plan := base
	plan.GroupId = types.Int64Value(4055402)
	requests := alarmTaskModifyRequests("at-1", plan, state)
	if len(requests) != 1 {
		t.Fatalf("custom GroupId change produced %d requests, want 1", len(requests))
	}
	if requests[0]["GroupId"] != int64(4055402) {
		t.Fatalf("modify GroupId = %v, want 4055402", requests[0]["GroupId"])
	}
	if requests[0]["MetricType"] != "custom" {
		t.Fatalf("modify MetricType = %v, want custom", requests[0]["MetricType"])
	}

	if got := alarmTaskModifyRequests("at-1", base, base); len(got) != 0 {
		t.Fatalf("unchanged custom alarm task produced requests: %v", got)
	}

	systemPlan = base
	systemPlan.MetricType = types.StringValue("system")
	systemPlan.GroupId = types.Int64Value(4055402)
	systemState := base
	systemState.MetricType = types.StringValue("system")
	if got := alarmTaskModifyRequests("at-1", systemPlan, systemState); len(got) != 0 {
		t.Fatalf("system alarm task must not send GroupId: %v", got)
	}
}

// TestUnitAlarmTaskValidateGroupIdRequired pins the custom-metric requirement:
// custom metric alarm tasks need a CloudMonitor application group, while a
// system task or an unknown value is not rejected at plan time.
func TestUnitAlarmTaskValidateGroupIdRequired(t *testing.T) {
	cases := []struct {
		name       string
		metricType types.String
		groupId    types.Int64
		wantError  bool
	}{
		{"custom without group_id", types.StringValue("custom"), types.Int64Null(), true},
		{"custom with group_id", types.StringValue("custom"), types.Int64Value(4055401), false},
		{"custom with unknown group_id", types.StringValue("custom"), types.Int64Unknown(), false},
		{"system without group_id", types.StringValue("system"), types.Int64Null(), false},
		{"omitted metric_type defaults to system", types.StringNull(), types.Int64Null(), false},
		{"unknown metric_type deferred", types.StringUnknown(), types.Int64Null(), false},
	}
	for _, tc := range cases {
		plan := alarmTaskResourceModel{MetricType: tc.metricType, GroupId: tc.groupId}
		resp := &fwresource.ModifyPlanResponse{}
		alarmTaskValidateGroupIdRequired(&plan, tc.groupId, resp)
		if resp.Diagnostics.HasError() != tc.wantError {
			t.Fatalf("%s: hasError = %v, want %v", tc.name, resp.Diagnostics.HasError(), tc.wantError)
		}
		if tc.wantError {
			text := resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(text, "group_id is required when metric_type is custom") {
				t.Fatalf("%s: unexpected diagnostic: %s", tc.name, text)
			}
		}
	}
}

// TestUnitAlarmTaskModifyPlanCustomGroupIdRequired drives ModifyPlan for a new
// custom metric alarm task: without group_id the plan fails, with group_id it
// succeeds.
func TestUnitAlarmTaskModifyPlanCustomGroupIdRequired(t *testing.T) {
	resourceSchema, objType := alarmTaskUnitSchemaAndType(t)
	ctx := context.Background()

	values := func(groupId *float64) map[string]tftypes.Value {
		overrides := map[string]tftypes.Value{
			"scaling_group_id": tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-1"),
			"metric_type":      tftypes.NewValue(objType.AttributeTypes["metric_type"], "custom"),
			"metric_name":      tftypes.NewValue(objType.AttributeTypes["metric_name"], "customMetric"),
			"threshold":        tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
			"alarm_actions":    alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
			"dimensions":       alarmTaskUnitStringMap(objType, "dimensions", map[string]string{"key1": "value1"}),
		}
		if groupId != nil {
			overrides["group_id"] = tftypes.NewValue(objType.AttributeTypes["group_id"], *groupId)
		}
		return overrides
	}
	run := func(groupId *float64) *fwresource.ModifyPlanResponse {
		raw := alarmTaskUnitRawValue(objType, values(groupId))
		req := fwresource.ModifyPlanRequest{
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: raw},
			Config: tfsdk.Config{Schema: resourceSchema, Raw: raw},
			State:  tfsdk.State{Schema: resourceSchema, Raw: tftypes.NewValue(objType, nil)},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: raw}}
		(&alarmTaskResource{}).ModifyPlan(ctx, req, resp)
		return resp
	}

	resp := run(nil)
	if !resp.Diagnostics.HasError() {
		t.Fatal("a custom metric alarm task without group_id must be rejected at plan time")
	}
	text := resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(text, "group_id is required when metric_type is custom") {
		t.Fatalf("unexpected diagnostic: %s", text)
	}

	groupId := 4055401.0
	resp = run(&groupId)
	if resp.Diagnostics.HasError() {
		t.Fatalf("custom metric alarm task with group_id produced diagnostics: %v", resp.Diagnostics)
	}
}

// TestUnitAlarmTaskModifyPlanCustomReplacementGroupId pins the replacement
// branch: a replacement is planned again with an empty prior state, so a
// custom task must configure metric_type and group_id again.
func TestUnitAlarmTaskModifyPlanCustomReplacementGroupId(t *testing.T) {
	resourceSchema, objType := alarmTaskUnitSchemaAndType(t)
	ctx := context.Background()

	run := func(stateType, planType, configType string, planGroup, configGroup *float64) *fwresource.ModifyPlanResponse {
		stateOverrides := map[string]tftypes.Value{
			"id":                  tftypes.NewValue(objType.AttributeTypes["id"], "at-1"),
			"scaling_group_id":    tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-old"),
			"metric_type":         tftypes.NewValue(objType.AttributeTypes["metric_type"], stateType),
			"metric_name":         tftypes.NewValue(objType.AttributeTypes["metric_name"], "customMetric"),
			"threshold":           tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
			"comparison_operator": tftypes.NewValue(objType.AttributeTypes["comparison_operator"], ">="),
			"alarm_actions":       alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
			"group_id":            tftypes.NewValue(objType.AttributeTypes["group_id"], 4055401.0),
			"dimensions":          alarmTaskUnitStringMap(objType, "dimensions", map[string]string{"key1": "value1"}),
		}
		planOverrides := map[string]tftypes.Value{
			"id":                  tftypes.NewValue(objType.AttributeTypes["id"], "at-1"),
			"scaling_group_id":    tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-new"),
			"metric_type":         tftypes.NewValue(objType.AttributeTypes["metric_type"], planType),
			"metric_name":         tftypes.NewValue(objType.AttributeTypes["metric_name"], "customMetric"),
			"threshold":           tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
			"comparison_operator": tftypes.NewValue(objType.AttributeTypes["comparison_operator"], ">="),
			"alarm_actions":       alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
			"dimensions":          alarmTaskUnitStringMap(objType, "dimensions", map[string]string{"key1": "value1"}),
		}
		if planGroup == nil {
			planOverrides["group_id"] = tftypes.NewValue(objType.AttributeTypes["group_id"], nil)
		} else {
			planOverrides["group_id"] = tftypes.NewValue(objType.AttributeTypes["group_id"], *planGroup)
		}
		configOverrides := map[string]tftypes.Value{
			"scaling_group_id":    tftypes.NewValue(objType.AttributeTypes["scaling_group_id"], "sg-new"),
			"metric_name":         tftypes.NewValue(objType.AttributeTypes["metric_name"], "customMetric"),
			"threshold":           tftypes.NewValue(objType.AttributeTypes["threshold"], 70.0),
			"comparison_operator": tftypes.NewValue(objType.AttributeTypes["comparison_operator"], ">="),
			"alarm_actions":       alarmTaskUnitStringSet(objType, "alarm_actions", "arn:acs:ess:rule"),
			"dimensions":          alarmTaskUnitStringMap(objType, "dimensions", map[string]string{"key1": "value1"}),
		}
		if configGroup != nil {
			configOverrides["group_id"] = tftypes.NewValue(objType.AttributeTypes["group_id"], *configGroup)
		}
		if configType != "" {
			configOverrides["metric_type"] = tftypes.NewValue(objType.AttributeTypes["metric_type"], configType)
		}
		planValue := alarmTaskUnitRawValue(objType, planOverrides)
		req := fwresource.ModifyPlanRequest{
			Plan:   tfsdk.Plan{Schema: resourceSchema, Raw: planValue},
			Config: tfsdk.Config{Schema: resourceSchema, Raw: alarmTaskUnitRawValue(objType, configOverrides)},
			State:  tfsdk.State{Schema: resourceSchema, Raw: alarmTaskUnitRawValue(objType, stateOverrides)},
		}
		resp := &fwresource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: resourceSchema, Raw: planValue}}
		(&alarmTaskResource{}).ModifyPlan(ctx, req, resp)
		return resp
	}

	prior := 4055401.0
	// A replacement is planned again with an empty prior state, so an omitted
	// group_id must be configured again for a custom task.
	resp := run("custom", "custom", "custom", &prior, nil)
	if !resp.Diagnostics.HasError() {
		t.Fatal("custom replacement without a configured group_id must be rejected")
	}
	text := resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(text, "group_id is required when metric_type is custom") {
		t.Fatalf("unexpected diagnostic: %s", text)
	}

	priorNext := 4055402.0
	if resp := run("custom", "custom", "custom", &priorNext, &priorNext); resp.Diagnostics.HasError() {
		t.Fatalf("custom replacement with group_id produced diagnostics: %v", resp.Diagnostics)
	}

	// A custom replacement cannot omit metric_type either: the new task would
	// otherwise be created with the service default.
	resp = run("custom", "custom", "", &prior, &prior)
	if !resp.Diagnostics.HasError() {
		t.Fatal("custom replacement without a configured metric_type must be rejected")
	}
	text = resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
	if !strings.Contains(text, "metric_type is required when replacing a custom alarm task") {
		t.Fatalf("unexpected diagnostic: %s", text)
	}

	if resp := run("system", "custom", "custom", &prior, nil); !resp.Diagnostics.HasError() {
		t.Fatal("switching to custom without group_id must be rejected")
	}
	if resp := run("system", "custom", "custom", &priorNext, &priorNext); resp.Diagnostics.HasError() {
		t.Fatalf("switching to custom with group_id produced diagnostics: %v", resp.Diagnostics)
	}
}

// TestUnitAlarmTaskModifyRequestCustomDimensions pins the custom metric
// ModifyAlarm contract: the service validates the metric against the
// configured dimensions, so a custom task sends its dimension list whenever
// another field changes, even if the dimensions themselves did not.
func TestUnitAlarmTaskModifyRequestCustomDimensions(t *testing.T) {
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	actions := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("arn:acs:ess:rule")})
	dimensions := types.MapValueMust(types.StringType, map[string]attr.Value{
		"key1": types.StringValue("value1"),
	})
	base := alarmTaskResourceModel{
		Id:                 types.StringValue("at-1"),
		ScalingGroupId:     types.StringValue("sg-1"),
		MetricType:         types.StringValue("custom"),
		MetricName:         types.StringValue("customMetric"),
		Period:             types.Int64Value(300),
		Statistics:         types.StringValue("Average"),
		Threshold:          types.Float64Value(70),
		ComparisonOperator: types.StringValue(">="),
		GroupId:            types.Int64Value(4055401),
		AlarmActions:       actions,
		Dimensions:         dimensions,
		Expressions:        types.SetNull(objectType),
		Enable:             types.BoolValue(true),
	}

	if got := alarmTaskModifyRequests("at-1", base, base); len(got) != 0 {
		t.Fatalf("unchanged custom alarm task produced requests: %v", got)
	}

	groupPlan := base
	groupPlan.GroupId = types.Int64Value(4055402)
	requests := alarmTaskModifyRequests("at-1", groupPlan, base)
	if len(requests) != 1 || requests[0]["Dimension"] == nil {
		t.Fatalf("custom GroupId change must carry Dimension: %v", requests)
	}

	descriptionPlan := base
	descriptionPlan.Description = types.StringValue("updated")
	requests = alarmTaskModifyRequests("at-1", descriptionPlan, base)
	if len(requests) != 1 || requests[0]["Dimension"] == nil {
		t.Fatalf("custom description change must carry Dimension: %v", requests)
	}
	if _, ok := requests[0]["Description"]; !ok {
		t.Fatalf("description change missing Description: %v", requests[0])
	}
	if requests[0]["GroupId"] != int64(4055401) {
		t.Fatalf("custom description change must carry GroupId, got %v", requests[0]["GroupId"])
	}

	dimensionsPlan := base
	dimensionsPlan.Dimensions = types.MapValueMust(types.StringType, map[string]attr.Value{
		"key1": types.StringValue("value2"),
	})
	requests = alarmTaskModifyRequests("at-1", dimensionsPlan, base)
	if len(requests) != 1 || requests[0]["Dimension"] == nil {
		t.Fatalf("custom dimensions change must carry Dimension: %v", requests)
	}
	if requests[0]["GroupId"] != int64(4055401) {
		t.Fatalf("custom dimensions change must carry GroupId, got %v", requests[0]["GroupId"])
	}

	systemPlan := base
	systemPlan.MetricType = types.StringValue("system")
	systemPlan.Description = types.StringValue("updated")
	requests = alarmTaskModifyRequests("at-1", systemPlan, base)
	if len(requests) != 1 {
		t.Fatalf("system description change produced %d requests, want 1", len(requests))
	}
	if _, ok := requests[0]["Dimension"]; ok {
		t.Fatalf("system task must not send unchanged Dimension: %v", requests[0])
	}
}

// TestUnitAlarmTaskValidateCustomDimensionsRequired pins the custom metric
// dimension requirement: a custom task needs at least one configured
// dimension, while a system task or an unknown value is not rejected.
func TestUnitAlarmTaskValidateCustomDimensionsRequired(t *testing.T) {
	dimensions := func(values map[string]string) types.Map {
		if values == nil {
			return types.MapNull(types.StringType)
		}
		elems := make(map[string]attr.Value, len(values))
		for key, value := range values {
			elems[key] = types.StringValue(value)
		}
		return types.MapValueMust(types.StringType, elems)
	}
	cases := []struct {
		name       string
		metricType types.String
		value      types.Map
		wantError  bool
	}{
		{"custom without dimensions", types.StringValue("custom"), dimensions(nil), true},
		{"custom with empty dimensions", types.StringValue("custom"), dimensions(map[string]string{}), true},
		{"custom with dimensions", types.StringValue("custom"), dimensions(map[string]string{"key1": "value1"}), false},
		{"custom with null value", types.StringValue("custom"), types.MapValueMust(types.StringType, map[string]attr.Value{"key1": types.StringNull()}), true},
		{"custom with empty value", types.StringValue("custom"), types.MapValueMust(types.StringType, map[string]attr.Value{"key1": types.StringValue("")}), true},
		{"custom with unknown value", types.StringValue("custom"), types.MapValueMust(types.StringType, map[string]attr.Value{"key1": types.StringUnknown()}), false},
		{"custom with one usable value", types.StringValue("custom"), types.MapValueMust(types.StringType, map[string]attr.Value{"key1": types.StringNull(), "key2": types.StringValue("value2")}), false},
		{"custom with unknown dimensions", types.StringValue("custom"), types.MapUnknown(types.StringType), false},
		{"system without dimensions", types.StringValue("system"), dimensions(nil), false},
		{"omitted metric_type defaults to system", types.StringNull(), dimensions(nil), false},
		{"unknown metric_type deferred", types.StringUnknown(), dimensions(nil), false},
	}
	for _, tc := range cases {
		plan := alarmTaskResourceModel{MetricType: tc.metricType, Dimensions: tc.value}
		resp := &fwresource.ModifyPlanResponse{}
		alarmTaskValidateCustomDimensionsRequired(&plan, tc.value, resp)
		if resp.Diagnostics.HasError() != tc.wantError {
			t.Fatalf("%s: hasError = %v, want %v", tc.name, resp.Diagnostics.HasError(), tc.wantError)
		}
		if tc.wantError {
			text := resp.Diagnostics.Errors()[0].Summary() + "\n" + resp.Diagnostics.Errors()[0].Detail()
			if !strings.Contains(text, "dimensions is required when metric_type is custom") {
				t.Fatalf("%s: unexpected diagnostic: %s", tc.name, text)
			}
		}
	}
}
