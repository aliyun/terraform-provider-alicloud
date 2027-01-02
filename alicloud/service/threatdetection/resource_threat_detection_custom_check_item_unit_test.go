package threatdetection

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func customCheckItemUnitList(ids ...int64) types.List {
	elements := make([]attr.Value, len(ids))
	for index, id := range ids {
		elements[index] = types.Int64Value(id)
	}
	return types.ListValueMust(types.Int64Type, elements)
}

func customCheckItemUnitPolicies(sectionIds ...int64) map[string]interface{} {
	entries := make([]interface{}, len(sectionIds))
	for index, id := range sectionIds {
		entries[index] = map[string]interface{}{"SectionId": json.Number(strconv.FormatInt(id, 10))}
	}
	return map[string]interface{}{"CheckPolicies": entries}
}

func customCheckItemUnitListIds(list types.List) []int64 {
	return customCheckItemInt64Elements(list)
}

func TestUnitCustomCheckItemSectionIdsReconcile(t *testing.T) {
	cases := []struct {
		name     string
		prior    types.List
		object   map[string]interface{}
		want     []int64
		wantNull bool
	}{
		{
			name:   "matching membership keeps configured order",
			prior:  customCheckItemUnitList(740, 739),
			object: customCheckItemUnitPolicies(739, 740),
			want:   []int64{740, 739},
		},
		{
			name:   "remote member replacement is surfaced",
			prior:  customCheckItemUnitList(740),
			object: customCheckItemUnitPolicies(739),
			want:   []int64{739},
		},
		{
			name:   "remote member addition is surfaced sorted",
			prior:  customCheckItemUnitList(740),
			object: customCheckItemUnitPolicies(740, 739),
			want:   []int64{739, 740},
		},
		{
			name:   "remote member removal is surfaced",
			prior:  customCheckItemUnitList(740, 739),
			object: customCheckItemUnitPolicies(740),
			want:   []int64{740},
		},
		{
			name:   "empty prior derives remote members sorted",
			prior:  types.ListNull(types.Int64Type),
			object: customCheckItemUnitPolicies(740, 739),
			want:   []int64{739, 740},
		},
		{
			name:   "missing CheckPolicies keeps prior",
			prior:  customCheckItemUnitList(740),
			object: map[string]interface{}{},
			want:   []int64{740},
		},
		{
			name:     "empty remote membership clears state",
			prior:    customCheckItemUnitList(740),
			object:   customCheckItemUnitPolicies(),
			wantNull: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := customCheckItemSectionIdsFromObject(tc.object, tc.prior)
			if tc.wantNull {
				if !got.IsNull() {
					t.Fatalf("got %v, want null list", customCheckItemUnitListIds(got))
				}
				return
			}
			ids := customCheckItemUnitListIds(got)
			if len(ids) != len(tc.want) {
				t.Fatalf("got %v, want %v", ids, tc.want)
			}
			for index := range ids {
				if ids[index] != tc.want[index] {
					t.Fatalf("got %v, want %v", ids, tc.want)
				}
			}
		})
	}
}

func customCheckItemUnitModel() customCheckItemResourceModel {
	return customCheckItemResourceModel{
		Id:              types.StringValue("1000000002284"),
		SectionIds:      customCheckItemUnitList(740),
		Vendor:          types.StringValue("ALIYUN"),
		InstanceType:    types.StringValue("ECS"),
		InstanceSubType: types.StringValue("DISK"),
		CheckShowName:   types.StringValue("tfacc"),
		RiskLevel:       types.StringValue("HIGH"),
		Status:          types.StringValue("EDIT"),
		Remark:          types.StringNull(),
		CheckRule:       customCheckItemJSONValue{StringValue: types.StringValue(`{"a":1}`)},
		Description:     types.ListNull(customCheckItemTextObjectType()),
		AssistInfo:      types.ListNull(customCheckItemTextObjectType()),
		Solution:        types.ListNull(customCheckItemTextObjectType()),
	}
}

func TestUnitCustomCheckItemBusinessChanged(t *testing.T) {
	state := customCheckItemUnitModel()
	plan := customCheckItemUnitModel()
	if changed, diags := customCheckItemBusinessChanged(plan, state); changed || diags.HasError() {
		t.Fatalf("identical models reported changed=%v diags=%v", changed, diags)
	}

	plan = customCheckItemUnitModel()
	plan.CheckRule = customCheckItemJSONValue{StringValue: types.StringValue("{\n  \"a\": 1\n}")}
	if changed, _ := customCheckItemBusinessChanged(plan, state); changed {
		t.Fatalf("semantically equal formatted check_rule must not count as a change")
	}

	plan = customCheckItemUnitModel()
	plan.SectionIds = customCheckItemUnitList(739, 740)
	reorderedState := customCheckItemUnitModel()
	reorderedState.SectionIds = customCheckItemUnitList(740, 739)
	if changed, _ := customCheckItemBusinessChanged(plan, reorderedState); changed {
		t.Fatalf("section_ids reorder with identical membership must not count as a change")
	}

	plan = customCheckItemUnitModel()
	plan.Remark = types.StringValue("tfaccupdate")
	if changed, _ := customCheckItemBusinessChanged(plan, state); !changed {
		t.Fatalf("remark change must count as a change")
	}

	plan = customCheckItemUnitModel()
	textBlock := types.ListValueMust(customCheckItemTextObjectType(), []attr.Value{
		types.ObjectValueMust(customCheckItemTextObjectType().AttrTypes, map[string]attr.Value{
			"type":  types.StringValue("text"),
			"value": types.StringValue("changed description"),
		}),
	})
	plan.Description = textBlock
	if changed, _ := customCheckItemBusinessChanged(plan, state); !changed {
		t.Fatalf("description block change must count as a change")
	}

	plan = customCheckItemUnitModel()
	plan.SectionIds = customCheckItemUnitList(739)
	if changed, _ := customCheckItemBusinessChanged(plan, state); !changed {
		t.Fatalf("section_ids member change must count as a change")
	}
}

func TestUnitCustomCheckItemUpdateReleaseGuard(t *testing.T) {
	state := customCheckItemUnitModel()
	state.Status = types.StringValue("RELEASE")
	plan := customCheckItemUnitModel()
	plan.Status = types.StringValue("RELEASE")
	if !customCheckItemUpdateBlockedByRelease(plan, state) {
		t.Fatalf("RELEASE to RELEASE update must be blocked")
	}
	plan.Status = types.StringValue("EDIT")
	if customCheckItemUpdateBlockedByRelease(plan, state) {
		t.Fatalf("RELEASE to EDIT update must be allowed")
	}
	state.Status = types.StringValue("EDIT")
	plan.Status = types.StringValue("RELEASE")
	if customCheckItemUpdateBlockedByRelease(plan, state) {
		t.Fatalf("EDIT to RELEASE update must be allowed")
	}
}

func TestUnitCustomCheckItemResourceDirectoryAccountIDValidation(t *testing.T) {
	cases := []struct {
		value   string
		wantErr bool
	}{
		{value: "1276085894171234"},
		{value: "2147483648"},
		{value: "9223372036854775807"},
		{value: "9223372036854775808", wantErr: true},
		{value: "", wantErr: true},
		{value: "0", wantErr: true},
		{value: "-1", wantErr: true},
		{value: "01", wantErr: true},
		{value: "+1", wantErr: true},
		{value: "not-a-number", wantErr: true},
		{value: "1.5", wantErr: true},
		{value: " 12", wantErr: true},
	}
	v := customCheckItemResourceDirectoryAccountIDValidator{}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			resp := &validator.StringResponse{}
			v.ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("resource_directory_account_id"),
				ConfigValue: types.StringValue(tc.value),
			}, resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Fatalf("validation errors = %v, wantErr %t", resp.Diagnostics, tc.wantErr)
			}
		})
	}
}

func TestUnitCustomCheckItemResourceDirectoryAccountIDSchemaWiring(t *testing.T) {
	r := &customCheckItemResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", schemaResp.Diagnostics)
	}
	attribute, ok := schemaResp.Schema.Attributes["resource_directory_account_id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("resource_directory_account_id attribute is missing or not a string attribute")
	}
	if !attribute.Optional || attribute.Computed || attribute.Required {
		t.Fatalf("resource_directory_account_id must be optional and not computed/required")
	}
	if len(attribute.PlanModifiers) == 0 {
		t.Fatalf("resource_directory_account_id must carry a replacement plan modifier")
	}
	if len(attribute.Validators) == 0 {
		t.Fatalf("resource_directory_account_id must carry a value validator")
	}
	cases := []struct {
		name        string
		state       types.String
		plan        types.String
		wantReplace bool
	}{
		{name: "value change", state: types.StringValue("1276085894171234"), plan: types.StringValue("1276085894171235"), wantReplace: true},
		{name: "removed value", state: types.StringValue("1276085894171234"), plan: types.StringNull(), wantReplace: true},
		{name: "added value", state: types.StringNull(), plan: types.StringValue("1276085894171234"), wantReplace: true},
		{name: "unchanged value", state: types.StringValue("1276085894171234"), plan: types.StringValue("1276085894171234"), wantReplace: false},
	}
	nonNullObject := tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, map[string]tftypes.Value{})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requiresReplace := false
			for _, modifier := range attribute.PlanModifiers {
				resp := &planmodifier.StringResponse{}
				modifier.PlanModifyString(context.Background(), planmodifier.StringRequest{
					Path:        path.Root("resource_directory_account_id"),
					State:       tfsdk.State{Raw: nonNullObject},
					Plan:        tfsdk.Plan{Raw: nonNullObject},
					StateValue:  tc.state,
					PlanValue:   tc.plan,
					ConfigValue: tc.plan,
				}, resp)
				if resp.RequiresReplace {
					requiresReplace = true
				}
			}
			if requiresReplace != tc.wantReplace {
				t.Fatalf("schema plan modifiers reported RequiresReplace=%v, want %v", requiresReplace, tc.wantReplace)
			}
		})
	}
}

func TestUnitCustomCheckItemResourceDirectoryAccountIDRequests(t *testing.T) {
	ctx := context.Background()
	const accountID = "1276085894171234"
	for _, tc := range []struct {
		name      string
		accountId types.String
	}{
		{name: "configured", accountId: types.StringValue(accountID)},
		{name: "omitted", accountId: types.StringNull()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := customCheckItemUnitModel()
			plan.ResourceDirectoryAccountId = tc.accountId

			createRequest, createDiags := customCheckItemCreateRequest(ctx, plan)
			if createDiags.HasError() {
				t.Fatalf("customCheckItemCreateRequest diagnostics: %v", createDiags)
			}
			updateRequest, updateDiags := customCheckItemUpdateRequest(ctx, plan, plan, 1000000002284)
			if updateDiags.HasError() {
				t.Fatalf("customCheckItemUpdateRequest diagnostics: %v", updateDiags)
			}
			for name, request := range map[string]map[string]interface{}{
				"CreateCheckItem": createRequest,
				"UpdateCheckItem": updateRequest,
			} {
				raw, present := request["ResourceDirectoryAccountId"]
				if tc.accountId.IsNull() {
					if present {
						t.Fatalf("%s sent ResourceDirectoryAccountId=%v when omitted", name, raw)
					}
					continue
				}
				if !present {
					t.Fatalf("%s omitted ResourceDirectoryAccountId when configured", name)
				}
				accountId, ok := raw.(int64)
				if !ok || strconv.FormatInt(accountId, 10) != accountID {
					t.Fatalf("%s ResourceDirectoryAccountId = %#v, want int64 %s", name, raw, accountID)
				}
			}

			object := map[string]interface{}{
				"CheckId":         json.Number("1000000002284"),
				"Vendor":          "ALIYUN",
				"InstanceType":    "ECS",
				"InstanceSubType": "DISK",
				"CheckShowName":   "tfacc",
				"RiskLevel":       "HIGH",
				"Status":          "EDIT",
				"CheckRule":       `{"a":1}`,
			}
			state, stateDiags := customCheckItemStateFromObject(object, &plan)
			if stateDiags.HasError() {
				t.Fatalf("customCheckItemStateFromObject diagnostics: %v", stateDiags)
			}
			if !state.ResourceDirectoryAccountId.Equal(tc.accountId) {
				t.Fatalf("state ResourceDirectoryAccountId = %v, want preserved %v", state.ResourceDirectoryAccountId, tc.accountId)
			}
		})
	}
}

func TestUnitCustomCheckItemResourceDirectoryAccountIDImportID(t *testing.T) {
	cases := []struct {
		raw      string
		wantId   string
		wantAcct string
		wantHas  bool
		wantErr  bool
	}{
		{raw: "1000000002284", wantId: "1000000002284"},
		{raw: "1000000002284:1276085894171234", wantId: "1000000002284", wantAcct: "1276085894171234", wantHas: true},
		{raw: ":1276085894171234", wantErr: true},
		{raw: "1000000002284:", wantErr: true},
		{raw: "1000000002284:abc", wantErr: true},
		{raw: "1000000002284:01", wantErr: true},
		{raw: "1000000002284:+1", wantErr: true},
		{raw: "1000000002284:0", wantErr: true},
		{raw: "1000000002284:-1", wantErr: true},
		{raw: "1000000002284:9223372036854775808", wantErr: true},
		{raw: "1000000002284:1276085894171234:1", wantErr: true},
		{raw: "abc:1276085894171234", wantErr: true},
		{raw: "abc", wantErr: true},
		{raw: "", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			resourceId, accountId, hasAccountId, err := customCheckItemParseImportID(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("customCheckItemParseImportID(%q) accepted with id=%q account=%q", tc.raw, resourceId, accountId)
				}
				return
			}
			if err != nil {
				t.Fatalf("customCheckItemParseImportID(%q) unexpected error: %v", tc.raw, err)
			}
			if resourceId != tc.wantId || accountId != tc.wantAcct || hasAccountId != tc.wantHas {
				t.Fatalf("customCheckItemParseImportID(%q) = (%q, %q, %v), want (%q, %q, %v)", tc.raw, resourceId, accountId, hasAccountId, tc.wantId, tc.wantAcct, tc.wantHas)
			}
		})
	}
}
