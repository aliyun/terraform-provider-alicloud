package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestUnitAliCloudApigGatewayQuotaRuleStringSetProjection(t *testing.T) {
	ctx := context.Background()
	emptyPrior := types.SetValueMust(types.StringType, []attr.Value{})
	nullPrior := types.SetNull(types.StringType)
	cases := []struct {
		name       string
		values     []string
		prior      types.Set
		wantNull   bool
		wantValues []string
	}{
		{"explicit empty keeps empty prior", nil, emptyPrior, false, nil},
		{"absent prior stays null", nil, nullPrior, true, nil},
		{"unknown prior stays null", nil, types.SetUnknown(types.StringType), true, nil},
		{"remote values fill empty prior", []string{"cs-1", "cs-2"}, emptyPrior, false, []string{"cs-1", "cs-2"}},
		{"remote values fill null prior", []string{"cs-1"}, nullPrior, false, []string{"cs-1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set, diags := gatewayQuotaRuleStringSet(ctx, c.values, c.prior)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			if set.IsNull() != c.wantNull {
				t.Fatalf("IsNull=%t, want %t (set=%v)", set.IsNull(), c.wantNull, set)
			}
			if c.wantNull {
				return
			}
			var got []string
			if d := set.ElementsAs(ctx, &got, false); d.HasError() {
				t.Fatalf("reading the projected elements: %v", d)
			}
			if len(got) != len(c.wantValues) {
				t.Fatalf("projected %v, want %v", got, c.wantValues)
			}
			gotSet := make(map[string]struct{}, len(got))
			for _, value := range got {
				gotSet[value] = struct{}{}
			}
			for _, want := range c.wantValues {
				if _, ok := gotSet[want]; !ok {
					t.Fatalf("projected %v, want %v", got, c.wantValues)
				}
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleTimezoneValidation(t *testing.T) {
	var schemaResp resource.SchemaResponse
	(&gatewayQuotaRuleResource{}).Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	attr, ok := schemaResp.Schema.Attributes["timezone"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("timezone attribute is %T, want schema.StringAttribute", schemaResp.Schema.Attributes["timezone"])
	}
	cases := []struct {
		name      string
		value     types.String
		wantError bool
	}{
		{"explicit empty is rejected", types.StringValue(""), true},
		{"explicit value is accepted", types.StringValue("UTC+8"), false},
		{"omitted value is accepted", types.StringNull(), false},
		{"unknown value is accepted", types.StringUnknown(), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var resp validator.StringResponse
			for _, v := range attr.Validators {
				v.ValidateString(context.Background(), validator.StringRequest{
					Path:        path.Root("timezone"),
					ConfigValue: c.value,
				}, &resp)
			}
			if got := resp.Diagnostics.HasError(); got != c.wantError {
				t.Fatalf("timezone validator diagnostics = %v, want error=%t", resp.Diagnostics, c.wantError)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleCollectSubjects(t *testing.T) {
	subject := func(id, subjectType string) map[string]interface{} {
		return map[string]interface{}{"id": id, "subjectType": subjectType}
	}
	unexpectedFetch := func(page int) (map[string]interface{}, error) {
		return nil, fmt.Errorf("unexpected fetch of subjects page %d", page)
	}
	cases := []struct {
		name             string
		data             map[string]interface{}
		priorHasBindings bool
		fetch            func(page int) (map[string]interface{}, error)
		wantConsumers    []string
		wantGroups       []string
		wantErrPart      string
	}{
		{
			name:          "explicit empty binding is legal",
			data:          map[string]interface{}{"subjects": []interface{}{}, "subjectCount": float64(0)},
			fetch:         unexpectedFetch,
			wantConsumers: []string{},
			wantGroups:    []string{},
		},
		{
			name:             "explicit empty binding with prior bindings is legal",
			data:             map[string]interface{}{"subjects": []interface{}{}, "subjectCount": float64(0)},
			priorHasBindings: true,
			fetch:            unexpectedFetch,
			wantConsumers:    []string{},
			wantGroups:       []string{},
		},
		{
			name:          "explicit empty binding without a total is legal",
			data:          map[string]interface{}{"subjects": []interface{}{}},
			fetch:         unexpectedFetch,
			wantConsumers: []string{},
			wantGroups:    []string{},
		},
		{
			name:             "missing subjects list with an explicit zero total clears prior consumer and group bindings",
			data:             map[string]interface{}{"subjectCount": float64(0)},
			priorHasBindings: true,
			fetch:            unexpectedFetch,
			wantConsumers:    []string{},
			wantGroups:       []string{},
		},
		{
			name:             "missing subjects list without a total is rejected while bindings are configured",
			data:             map[string]interface{}{},
			priorHasBindings: true,
			fetch:            unexpectedFetch,
			wantErrPart:      "while bindings are configured",
		},
		{
			name:             "missing subjects list with a malformed total is rejected while bindings are configured",
			data:             map[string]interface{}{"subjectCount": "two"},
			priorHasBindings: true,
			fetch:            unexpectedFetch,
			wantErrPart:      "malformed subjectCount",
		},
		{
			name:             "missing subjects list with a positive total is rejected while bindings are configured",
			data:             map[string]interface{}{"subjectCount": float64(2)},
			priorHasBindings: true,
			fetch:            unexpectedFetch,
			wantErrPart:      "but no subjects list",
		},
		{
			name:          "missing subjects list without prior bindings is empty",
			data:          map[string]interface{}{},
			fetch:         unexpectedFetch,
			wantConsumers: []string{},
			wantGroups:    []string{},
		},
		{
			name:          "missing subjects list with a zero total is empty",
			data:          map[string]interface{}{"subjectCount": float64(0)},
			fetch:         unexpectedFetch,
			wantConsumers: []string{},
			wantGroups:    []string{},
		},
		{
			name:        "missing subjects list with a positive total is rejected",
			data:        map[string]interface{}{"subjectCount": float64(2)},
			fetch:       unexpectedFetch,
			wantErrPart: "but no subjects list",
		},
		{
			name:        "null subjects list is rejected",
			data:        map[string]interface{}{"subjects": nil, "subjectCount": float64(0)},
			fetch:       unexpectedFetch,
			wantErrPart: "malformed subjects list",
		},
		{
			name:        "non-array subjects is rejected",
			data:        map[string]interface{}{"subjects": map[string]interface{}{}, "subjectCount": float64(0)},
			fetch:       unexpectedFetch,
			wantErrPart: "malformed subjects list",
		},
		{
			name:        "non-empty subjects without a total is rejected",
			data:        map[string]interface{}{"subjects": []interface{}{subject("cs-1", "consumer")}},
			fetch:       unexpectedFetch,
			wantErrPart: "without a subjectCount",
		},
		{
			name:        "malformed total is rejected",
			data:        map[string]interface{}{"subjects": []interface{}{}, "subjectCount": "two"},
			fetch:       unexpectedFetch,
			wantErrPart: "malformed subjectCount",
		},
		{
			name:        "negative total is rejected",
			data:        map[string]interface{}{"subjects": []interface{}{}, "subjectCount": float64(-1)},
			fetch:       unexpectedFetch,
			wantErrPart: "malformed subjectCount",
		},
		{
			name:          "first page covers the reported total",
			data:          map[string]interface{}{"subjects": []interface{}{subject("cs-1", "consumer"), subject("cg-1", "consumer_group")}, "subjectCount": float64(2)},
			fetch:         unexpectedFetch,
			wantConsumers: []string{"cs-1"},
			wantGroups:    []string{"cg-1"},
		},
		{
			name:          "remaining pages are fetched until the total is collected",
			data:          map[string]interface{}{"subjects": []interface{}{subject("cs-1", "consumer")}, "subjectCount": json.Number("2")},
			wantConsumers: []string{"cs-1"},
			wantGroups:    []string{"cg-1"},
			fetch: func(page int) (map[string]interface{}, error) {
				if page != 2 {
					return nil, fmt.Errorf("unexpected page %d", page)
				}
				return map[string]interface{}{"subjects": []interface{}{subject("cg-1", "consumer_group")}}, nil
			},
		},
		{
			name:        "a page that stops advancing before the total is rejected",
			data:        map[string]interface{}{"subjects": []interface{}{subject("cs-1", "consumer")}, "subjectCount": float64(3)},
			wantErrPart: "only 1 could be read",
			fetch: func(page int) (map[string]interface{}, error) {
				return map[string]interface{}{"subjects": []interface{}{}}, nil
			},
		},
		{
			name:        "a page without a subjects list stops the walk and is rejected",
			data:        map[string]interface{}{"subjects": []interface{}{subject("cs-1", "consumer")}, "subjectCount": float64(2)},
			wantErrPart: "only 1 could be read",
			fetch: func(page int) (map[string]interface{}, error) {
				return map[string]interface{}{}, nil
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fetch := c.fetch
			if fetch == nil {
				fetch = unexpectedFetch
			}
			consumers, groups, err := gatewayQuotaRuleCollectSubjectsForRead(fetch, c.data, "gw-unit", "rule-unit", c.priorHasBindings)
			if c.wantErrPart != "" {
				if err == nil {
					t.Fatalf("want an error containing %q, got consumers=%v groups=%v", c.wantErrPart, consumers, groups)
				}
				if !strings.Contains(err.Error(), c.wantErrPart) {
					t.Fatalf("error %q does not contain %q", err.Error(), c.wantErrPart)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(consumers, c.wantConsumers) {
				t.Fatalf("consumers = %v, want %v", consumers, c.wantConsumers)
			}
			if !reflect.DeepEqual(groups, c.wantGroups) {
				t.Fatalf("consumer groups = %v, want %v", groups, c.wantGroups)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleUpdateBindingDiff(t *testing.T) {
	ctx := context.Background()
	newSet := func(values ...string) types.Set {
		elements := make([]attr.Value, 0, len(values))
		for _, value := range values {
			elements = append(elements, types.StringValue(value))
		}
		return types.SetValueMust(types.StringType, elements)
	}
	model := func(consumerIds types.Set) gatewayQuotaRuleResourceModel {
		return gatewayQuotaRuleResourceModel{
			Id:               types.StringValue("gw-unit:rule-unit"),
			GatewayId:        types.StringValue("gw-unit"),
			RuleId:           types.StringValue("rule-unit"),
			RuleName:         types.StringValue("rule-unit"),
			QuotaDimension:   types.StringValue("token"),
			QuotaLimit:       types.Int64Value(1000),
			WindowAlignment:  types.StringValue("calendar"),
			PeriodType:       types.StringValue("day"),
			PeriodMultiplier: types.Int64Null(),
			Timezone:         types.StringValue("UTC+8"),
			SubjectType:      types.StringValue("consumer"),
			ConsumerIds:      consumerIds,
			ConsumerGroupIds: types.SetNull(types.StringType),
			RuleStatus:       types.StringValue("enabled"),
		}
	}
	cases := []struct {
		name          string
		stateIds      types.Set
		planIds       types.Set
		wantAddIds    []string
		wantRemoveIds []string
	}{
		{
			name:       "restoring an externally removed binding adds it back",
			stateIds:   newSet(),
			planIds:    newSet("cs-1"),
			wantAddIds: []string{"cs-1"},
		},
		{
			name:          "removing a binding reports it in removeIds",
			stateIds:      newSet("cs-1"),
			planIds:       newSet(),
			wantRemoveIds: []string{"cs-1"},
		},
		{
			name:          "replacing a binding adds the new and removes the old subject",
			stateIds:      newSet("cs-1"),
			planIds:       newSet("cs-2"),
			wantAddIds:    []string{"cs-2"},
			wantRemoveIds: []string{"cs-1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state := model(c.stateIds)
			plan := model(c.planIds)
			body, diags := gatewayQuotaRuleRequest(ctx, plan, &state)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}
			addIds, _ := body["addIds"].([]string)
			if !reflect.DeepEqual(addIds, c.wantAddIds) {
				t.Fatalf("addIds = %#v, want %#v (body=%v)", body["addIds"], c.wantAddIds, body)
			}
			removeIds, _ := body["removeIds"].([]string)
			if !reflect.DeepEqual(removeIds, c.wantRemoveIds) {
				t.Fatalf("removeIds = %#v, want %#v (body=%v)", body["removeIds"], c.wantRemoveIds, body)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRulesEmptyPageErr(t *testing.T) {
	cases := []struct {
		name        string
		totalSize   int
		collected   int
		pageNumber  string
		wantErrPart string
	}{
		{"zero total allows empty listing", 0, 0, "1", ""},
		{"complete listing allows trailing empty page", 2, 2, "2", ""},
		{"first empty page with positive total fails", 1, 0, "1", "refuses to publish a partial result"},
		{"mid-walk empty page before total fails", 3, 2, "2", "refuses to publish a partial result"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := gatewayQuotaRulesEmptyPageErr(c.totalSize, c.collected, c.pageNumber)
			if c.wantErrPart == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.wantErrPart) {
				t.Fatalf("err = %v, want error containing %q", err, c.wantErrPart)
			}
		})
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleDisabledFallbackNote(t *testing.T) {
	if got := gatewayQuotaRuleDisabledFallbackNote(types.StringValue("enabled"), types.StringValue("enabled"), false); got != "" {
		t.Fatalf("want empty note for enabled target, got %q", got)
	}
	if got := gatewayQuotaRuleDisabledFallbackNote(types.StringValue("disabled"), types.StringValue("disabled"), false); got != "" {
		t.Fatalf("want empty note when already disabled, got %q", got)
	}
	if got := gatewayQuotaRuleDisabledFallbackNote(types.StringValue("disabled"), types.StringNull(), true); !strings.Contains(got, `rule_status="enabled"`) {
		t.Fatalf("want created-unverified enabled warning, got %q", got)
	}
	if got := gatewayQuotaRuleDisabledFallbackNote(types.StringValue("disabled"), types.StringValue("enabled"), false); !strings.Contains(got, `remains remotely with rule_status="enabled"`) {
		t.Fatalf("want status-failure enabled warning, got %q", got)
	}
}

func TestUnitAliCloudApigGatewayQuotaRuleModifyPlanOmitsSubjectType(t *testing.T) {
	ctx := context.Background()
	res := &gatewayQuotaRuleResource{}
	var schemaResp resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building schema: %v", schemaResp.Diagnostics)
	}
	objType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	baseVals := func(subjectType tftypes.Value, consumerGroupIds tftypes.Value) map[string]tftypes.Value {
		vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
		for k, typ := range objType.AttributeTypes {
			vals[k] = tftypes.NewValue(typ, nil)
		}
		vals["gateway_id"] = tftypes.NewValue(tftypes.String, "gw-unit")
		vals["rule_name"] = tftypes.NewValue(tftypes.String, "rule-unit")
		vals["quota_dimension"] = tftypes.NewValue(tftypes.String, "token")
		vals["quota_limit"] = tftypes.NewValue(tftypes.Number, 100)
		vals["period_type"] = tftypes.NewValue(tftypes.String, "day")
		vals["window_alignment"] = tftypes.NewValue(tftypes.String, "calendar")
		vals["subject_type"] = subjectType
		vals["consumer_group_ids"] = consumerGroupIds
		return vals
	}
	cgSetType := objType.AttributeTypes["consumer_group_ids"]
	cgSet := tftypes.NewValue(cgSetType, []tftypes.Value{tftypes.NewValue(tftypes.String, "cg-1")})

	t.Run("unknown plan defaults to consumer", func(t *testing.T) {
		rawCfg := tftypes.NewValue(objType, baseVals(tftypes.NewValue(tftypes.String, nil), tftypes.NewValue(cgSetType, nil)))
		rawPlan := tftypes.NewValue(objType, baseVals(tftypes.NewValue(tftypes.String, tftypes.UnknownValue), tftypes.NewValue(cgSetType, nil)))
		req := resource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: rawCfg},
			Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: rawPlan},
		}
		resp := resource.ModifyPlanResponse{Plan: req.Plan}
		res.ModifyPlan(ctx, req, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		var out gatewayQuotaRuleResourceModel
		if d := resp.Plan.Get(ctx, &out); d.HasError() {
			t.Fatalf("reading modified plan: %v", d)
		}
		if out.SubjectType.ValueString() != "consumer" {
			t.Fatalf("subject_type = %q, want consumer", out.SubjectType.ValueString())
		}
		if len(resp.RequiresReplace) != 0 {
			t.Fatalf("unexpected RequiresReplace: %v", resp.RequiresReplace)
		}
	})

	t.Run("omitted subject_type preserves existing consumer_group without replacement", func(t *testing.T) {
		rawCfg := tftypes.NewValue(objType, baseVals(tftypes.NewValue(tftypes.String, nil), cgSet))
		rawPlan := tftypes.NewValue(objType, baseVals(tftypes.NewValue(tftypes.String, "consumer_group"), cgSet))
		req := resource.ModifyPlanRequest{
			Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: rawCfg},
			Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: rawPlan},
		}
		resp := resource.ModifyPlanResponse{Plan: req.Plan}
		res.ModifyPlan(ctx, req, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
		}
		var out gatewayQuotaRuleResourceModel
		if d := resp.Plan.Get(ctx, &out); d.HasError() {
			t.Fatalf("reading modified plan: %v", d)
		}
		if out.SubjectType.ValueString() != "consumer_group" {
			t.Fatalf("subject_type = %q, want consumer_group", out.SubjectType.ValueString())
		}
		if len(resp.RequiresReplace) != 0 {
			t.Fatalf("unexpected RequiresReplace: %v", resp.RequiresReplace)
		}
	})
}
