package threatdetection

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
