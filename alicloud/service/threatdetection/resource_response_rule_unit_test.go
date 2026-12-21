package threatdetection

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

const (
	responseRuleTestId = "resp-rule-1"

	responseRuleTestConditionJSON = `{"logic":"AND","conditions":[{"logic":"AND","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]}]}`
	responseRuleTestActionJSON    = `[{"actionType":"doPlaybook","playbookName":"block waf IP","playbookUuid":"system_aliyun_waf_whole_process_book","disposeParam":{"period":"7d"}}]`
)

func responseRuleTestConditionModel() []responseRuleConditionModel {
	return []responseRuleConditionModel{{
		Logic: types.StringValue("AND"),
		Groups: []responseRuleConditionGroupModel{{
			Logic: types.StringValue("AND"),
			Conditions: []responseRuleConditionItemModel{{
				LeftValue:  types.StringValue("threat_level"),
				Operator:   types.StringValue("equals"),
				RightValue: types.StringValue("suspicious"),
			}},
			NestedGroups: types.StringNull(),
		}},
	}}
}

func responseRuleTestActionModel() []responseRuleActionModel {
	return []responseRuleActionModel{{
		ActionType:   types.StringValue("doPlaybook"),
		PlaybookName: types.StringValue("block waf IP"),
		PlaybookUuid: types.StringValue("system_aliyun_waf_whole_process_book"),
		EntityType:   types.StringNull(),
		DisposeParam: []responseRuleActionDisposeParamModel{{
			Period: types.StringValue("7d"),
		}},
		Priority:    types.Int64Null(),
		EventStatus: types.Int64Null(),
		ThreatLevel: types.StringNull(),
	}}
}

func responseRuleTestPage(size int) []map[string]interface{} {
	items := make([]map[string]interface{}, 0, size)
	for i := 0; i < size; i++ {
		items = append(items, map[string]interface{}{"ResponseRuleId": fmt.Sprintf("rule-%d", i)})
	}
	return items
}

func responseRuleSDKError(status int, code, message string, data string) *tea.SDKError {
	err := &tea.SDKError{
		StatusCode: tea.Int(status),
		Code:       tea.String(code),
		Message:    tea.String(message),
	}
	if data != "" {
		err.Data = tea.String(data)
	}
	return err
}

func TestUnitThreatDetectionResponseRuleConditionEncoding(t *testing.T) {
	t.Run("the structured conditions encode to the grouped JSON document", func(t *testing.T) {
		encoded, err := expandResponseRuleExecutionCondition(responseRuleTestConditionModel())
		if err != nil {
			t.Fatalf("encoding the conditions failed: %v", err)
		}
		assert.JSONEq(t, responseRuleTestConditionJSON, encoded)
	})

	t.Run("the grouped document decodes and re-encodes canonically", func(t *testing.T) {
		decoded, err := flattenResponseRuleExecutionCondition(responseRuleTestConditionJSON, nil)
		if err != nil {
			t.Fatalf("decoding the conditions failed: %v", err)
		}
		reencoded, err := expandResponseRuleExecutionCondition(decoded)
		if err != nil {
			t.Fatalf("re-encoding the conditions failed: %v", err)
		}
		assert.JSONEq(t, responseRuleTestConditionJSON, reencoded)
	})

	t.Run("a legacy flat condition array is normalized into one AND group", func(t *testing.T) {
		flat := `[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]`
		decoded, err := flattenResponseRuleExecutionCondition(flat, nil)
		if err != nil {
			t.Fatalf("decoding the flat conditions failed: %v", err)
		}
		if len(decoded) != 1 || len(decoded[0].Groups) != 1 {
			t.Fatalf("a flat array must decode into one root group, got %+v", decoded)
		}
		assert.Equal(t, "AND", decoded[0].Logic.ValueString())
		assert.Equal(t, "AND", decoded[0].Groups[0].Logic.ValueString())
		assert.Equal(t, "threat_level", decoded[0].Groups[0].Conditions[0].LeftValue.ValueString())
		reencoded, err := expandResponseRuleExecutionCondition(decoded)
		if err != nil {
			t.Fatalf("re-encoding the normalized conditions failed: %v", err)
		}
		assert.JSONEq(t, responseRuleTestConditionJSON, reencoded)
	})

	t.Run("nested condition groups round trip with their operators", func(t *testing.T) {
		document := `{"logic":"OR","conditions":[{"logic":"AND","conditions":[{"left":{"value":"product_code"},"operator":"equals","right":{"value":"alibaba_cloud_sas"}},{"left":{"value":"alert_level"},"operator":"inSet","right":{"value":"4,5"}}]},{"logic":"OR","conditions":[{"left":{"value":"src_ip"},"operator":"notEmpty","right":{"value":""}}]}]}`
		decoded, err := flattenResponseRuleExecutionCondition(document, nil)
		if err != nil {
			t.Fatalf("decoding the grouped conditions failed: %v", err)
		}
		if len(decoded) != 1 || len(decoded[0].Groups) != 2 {
			t.Fatalf("expected one root with two groups, got %+v", decoded)
		}
		assert.Equal(t, "OR", decoded[0].Logic.ValueString())
		assert.Equal(t, "AND", decoded[0].Groups[0].Logic.ValueString())
		assert.Equal(t, "OR", decoded[0].Groups[1].Logic.ValueString())
		assert.True(t, decoded[0].Groups[1].Conditions[0].RightValue.IsNull(), "an empty right value must be omitted from the model")
		reencoded, err := expandResponseRuleExecutionCondition(decoded)
		if err != nil {
			t.Fatalf("re-encoding the grouped conditions failed: %v", err)
		}
		assert.JSONEq(t, document, reencoded)
	})

	t.Run("a lowercase logic operator is rejected", func(t *testing.T) {
		_, err := flattenResponseRuleExecutionCondition(`{"logic":"and","conditions":[{"left":{"value":"alert_status"},"operator":"equals","right":{"value":"3"}}]}`, nil)
		assert.Error(t, err)
	})

	t.Run("a group nested deeper than two levels round trips through nested_groups", func(t *testing.T) {
		document := `{"logic":"AND","conditions":[{"logic":"OR","conditions":[{"logic":"AND","conditions":[{"left":{"value":"a"},"operator":"equals","right":{"value":"b"}}]}]}]}`
		decoded, err := flattenResponseRuleExecutionCondition(document, nil)
		if err != nil {
			t.Fatalf("a deeply nested group must be readable, got %v", err)
		}
		if len(decoded) != 1 || len(decoded[0].Groups) != 1 {
			t.Fatalf("expected one root with one group, got %+v", decoded)
		}
		group := decoded[0].Groups[0]
		assert.Equal(t, "OR", group.Logic.ValueString())
		assert.Empty(t, group.Conditions)
		assert.False(t, group.NestedGroups.IsNull(), "the third level must be kept in nested_groups")
		reencoded, err := expandResponseRuleExecutionCondition(decoded)
		if err != nil {
			t.Fatalf("re-encoding the deeply nested conditions failed: %v", err)
		}
		assert.JSONEq(t, document, reencoded)

		// The same model also survives a second decode/encode cycle unchanged.
		decodedAgain, err := flattenResponseRuleExecutionCondition(reencoded, nil)
		if err != nil {
			t.Fatalf("decoding the re-encoded deeply nested conditions failed: %v", err)
		}
		reencodedAgain, err := expandResponseRuleExecutionCondition(decodedAgain)
		if err != nil {
			t.Fatalf("re-encoding the second cycle failed: %v", err)
		}
		assert.JSONEq(t, reencoded, reencodedAgain)
	})

	t.Run("a group mixing simple conditions and child groups keeps both", func(t *testing.T) {
		document := `{"logic":"AND","conditions":[{"logic":"OR","conditions":[{"left":{"value":"alert_status"},"operator":"equals","right":{"value":"3"}},{"logic":"AND","conditions":[{"left":{"value":"a"},"operator":"equals","right":{"value":"b"}}]}]}]}`
		decoded, err := flattenResponseRuleExecutionCondition(document, nil)
		if err != nil {
			t.Fatalf("decoding the mixed group failed: %v", err)
		}
		group := decoded[0].Groups[0]
		assert.Len(t, group.Conditions, 1)
		assert.False(t, group.NestedGroups.IsNull())
		reencoded, err := expandResponseRuleExecutionCondition(decoded)
		if err != nil {
			t.Fatalf("re-encoding the mixed group failed: %v", err)
		}
		assert.JSONEq(t, document, reencoded)
	})

	t.Run("an empty document keeps the prior model", func(t *testing.T) {
		prior := responseRuleTestConditionModel()
		decoded, err := flattenResponseRuleExecutionCondition("", prior)
		if err != nil {
			t.Fatalf("an empty document must not fail: %v", err)
		}
		assert.True(t, reflect.DeepEqual(prior, decoded))
	})
}

func TestUnitThreatDetectionResponseRuleNestedGroupsFormatting(t *testing.T) {
	spaced := `[ { "logic": "AND", "conditions": [ {"left":{"value":"a"},"operator":"equals","right":{"value":"b"}} ] } ]`
	canonical := `[{"conditions":[{"left":{"value":"a"},"operator":"equals","right":{"value":"b"}}],"logic":"AND"}]`
	different := `[{"conditions":[{"left":{"value":"a"},"operator":"equals","right":{"value":"c"}}],"logic":"AND"}]`

	t.Run("semantically equal JSON documents ignore layout and key order", func(t *testing.T) {
		assert.True(t, responseRuleJSONSemanticallyEqual(spaced, canonical))
		assert.False(t, responseRuleJSONSemanticallyEqual(canonical, different))
		assert.False(t, responseRuleJSONSemanticallyEqual("not-json", canonical))
	})

	t.Run("the plan modifier keeps the prior value when the config is semantically equal", func(t *testing.T) {
		modifier := responseRuleJSONPlanModifier{}
		resp := &planmodifier.StringResponse{}
		modifier.PlanModifyString(context.Background(), planmodifier.StringRequest{
			StateValue:  types.StringValue(canonical),
			ConfigValue: types.StringValue(spaced),
			PlanValue:   types.StringValue(spaced),
		}, resp)
		assert.False(t, resp.Diagnostics.HasError())
		assert.Equal(t, canonical, resp.PlanValue.ValueString())
	})

	t.Run("the plan modifier keeps the configured value when the documents differ", func(t *testing.T) {
		modifier := responseRuleJSONPlanModifier{}
		resp := &planmodifier.StringResponse{}
		modifier.PlanModifyString(context.Background(), planmodifier.StringRequest{
			StateValue:  types.StringValue(canonical),
			ConfigValue: types.StringValue(different),
			PlanValue:   types.StringValue(different),
		}, resp)
		assert.Equal(t, different, resp.PlanValue.ValueString())
	})

	t.Run("state keeps the prior nested_groups text when it is semantically equal", func(t *testing.T) {
		priorModel := responseRuleTestModel("remark", types.Int64Value(0))
		priorModel.ResponseExecutionCondition = []responseRuleConditionModel{{
			Logic: types.StringValue("AND"),
			Groups: []responseRuleConditionGroupModel{{
				Logic:        types.StringValue("OR"),
				Conditions:   nil,
				NestedGroups: types.StringValue(spaced),
			}},
		}}
		object := map[string]interface{}{
			"ResponseRuleId":             responseRuleTestId,
			"ResponseRuleName":           "rule-name",
			"ResponseRulePriority":       1,
			"ResponseExecutionCondition": `{"logic":"AND","conditions":[{"logic":"OR","conditions":` + canonical + `}]}`,
			"ResponseActionType":         "doPlaybook",
			"ResponseTriggerType":        "event",
			"ResponseActionConfig":       responseRuleTestActionJSON,
			"ResponseRuleRemark":         "remark",
			"ResponseRuleStatus":         0,
			"ResponseRuleType":           "custom",
		}
		state, err := responseRuleState(object, &priorModel)
		if err != nil {
			t.Fatalf("mapping the state failed: %v", err)
		}
		if len(state.ResponseExecutionCondition) != 1 || len(state.ResponseExecutionCondition[0].Groups) != 1 {
			t.Fatalf("unexpected condition model: %+v", state.ResponseExecutionCondition)
		}
		assert.Equal(t, spaced, state.ResponseExecutionCondition[0].Groups[0].NestedGroups.ValueString())
	})
}

func TestUnitThreatDetectionResponseRuleMergePreservesUnmodeledMembers(t *testing.T) {
	currentCondition := `{"logic":"AND","conditions":[{"logic":"AND","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]}]}`
	priorCondition := `{"logic":"AND","rootNote":"keep-root","conditions":[{"logic":"AND","groupNote":"keep-group","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"},"note":"keep-condition"}]}]}`
	mergedCondition := responseRuleMergeJSON(currentCondition, priorCondition)
	assert.JSONEq(t, `{"logic":"AND","rootNote":"keep-root","conditions":[{"logic":"AND","groupNote":"keep-group","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"},"note":"keep-condition"}]}]}`, mergedCondition)

	currentAction := `[{"actionType":"doPlaybook","playbookUuid":"system_aliyun_waf_whole_process_book"}]`
	priorAction := `[{"actionType":"doPlaybook","playbookUuid":"system_aliyun_waf_whole_process_book","tagKey":"keep-action"},{"actionType":"changeEventStatus","eventStatus":10}]`
	mergedAction := responseRuleMergeJSON(currentAction, priorAction)
	assert.JSONEq(t, `[{"actionType":"doPlaybook","playbookUuid":"system_aliyun_waf_whole_process_book","tagKey":"keep-action"}]`, mergedAction,
		"a removed action must not be resurrected while unknown members of retained actions are kept")

	// Modeled members that the new configuration removed or changed are not
	// restored from the previous document.
	changedAction := responseRuleMergeJSON(
		`[{"actionType":"changeThreatLevel","threatLevel":"suspicious"}]`,
		`[{"actionType":"doPlaybook","playbookUuid":"system_aliyun_waf_whole_process_book","tagKey":"keep-action"}]`,
	)
	assert.JSONEq(t, `[{"actionType":"changeThreatLevel","threatLevel":"suspicious","tagKey":"keep-action"}]`, changedAction)

	// Without a prior document the current document is returned unchanged.
	assert.Equal(t, currentCondition, responseRuleMergeJSON(currentCondition, ""))

	// Private-state helpers store and return the raw documents.
	ctx := context.Background()
	object := map[string]interface{}{
		"ResponseExecutionCondition": priorCondition,
		"ResponseActionConfig":       priorAction,
	}
	store := &frameworkresource.CreateResponse{}
	responseRuleInitPrivate(store)
	diags := responseRuleStoreRawDocuments(ctx, store.Private, object)
	assert.False(t, diags.HasError())
	assert.Equal(t, priorCondition, responseRuleRawDocument(ctx, store.Private, responseRuleConditionDocumentKey))
	assert.Equal(t, priorAction, responseRuleRawDocument(ctx, store.Private, responseRuleActionDocumentKey))
}

func TestUnitThreatDetectionResponseRuleMergePreservesFlatConditionMembers(t *testing.T) {
	priorFlat := `[{"left":{"value":"threat_level","source":"cfg"},"operator":"equals","right":{"value":"suspicious","tag":"t"},"note":"keep-flat"},{"left":{"value":"alert_type"},"operator":"containsString","right":{"value":"x"}}]`

	// A preset rule read back as a flat condition array is flattened into the
	// structured model and expanded again on update; the merged document must
	// keep the flat array form and the unmodeled members of every condition.
	flatModel, err := flattenResponseRuleExecutionCondition(priorFlat, nil)
	if err != nil {
		t.Fatalf("flattening the flat condition array failed: %v", err)
	}
	expandedGrouped, err := expandResponseRuleExecutionCondition(flatModel)
	if err != nil {
		t.Fatalf("expanding the flattened flat condition failed: %v", err)
	}
	mergedFlat, err := responseRuleMergeExecutionConditionJSON(expandedGrouped, priorFlat)
	if err != nil {
		t.Fatalf("merging the flat condition failed: %v", err)
	}
	assert.JSONEq(t, priorFlat, mergedFlat,
		"the flat array form and the unmodeled members of each condition must be preserved")
	mergedValue, err := responseRuleDecodeJSON(mergedFlat)
	if err != nil {
		t.Fatalf("decoding the merged flat condition failed: %v", err)
	}
	if _, isArray := mergedValue.([]interface{}); !isArray {
		t.Fatalf("the merged condition must stay a flat array, got %s", mergedFlat)
	}

	// A grouped object that cannot be expressed as a flat array must not
	// silently drop remote unmodeled members.
	orGrouped := `{"logic":"AND","conditions":[{"logic":"OR","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]}]}`
	if _, err := responseRuleMergeExecutionConditionJSON(orGrouped, priorFlat); err == nil {
		t.Fatal("expected an explicit error when unmodeled remote members cannot be preserved")
	} else if !strings.Contains(err.Error(), "flat condition array form") {
		t.Fatalf("unexpected error: %v", err)
	}

	// Without unmodeled remote members the shape may change to the grouped form.
	flatWithoutExtras := `[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]`
	rewritten, err := responseRuleMergeExecutionConditionJSON(orGrouped, flatWithoutExtras)
	if err != nil {
		t.Fatalf("rewriting a flat condition without unmodeled members failed: %v", err)
	}
	assert.JSONEq(t, orGrouped, rewritten)

	// Grouped remote documents keep using the object merge.
	currentGrouped := `{"logic":"AND","conditions":[{"logic":"AND","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}]}]}`
	priorGrouped := `{"logic":"AND","rootNote":"keep-root","conditions":[{"logic":"AND","groupNote":"keep-group","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"},"note":"keep-condition"}]}]}`
	mergedGrouped, err := responseRuleMergeExecutionConditionJSON(currentGrouped, priorGrouped)
	if err != nil {
		t.Fatalf("merging the grouped condition failed: %v", err)
	}
	assert.JSONEq(t, `{"logic":"AND","rootNote":"keep-root","conditions":[{"logic":"AND","groupNote":"keep-group","conditions":[{"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"},"note":"keep-condition"}]}]}`, mergedGrouped)
}

func TestUnitThreatDetectionResponseRuleActionEncoding(t *testing.T) {
	t.Run("the structured actions encode to the JSON array", func(t *testing.T) {
		encoded, err := expandResponseRuleActionConfig(responseRuleTestActionModel())
		if err != nil {
			t.Fatalf("encoding the actions failed: %v", err)
		}
		assert.JSONEq(t, responseRuleTestActionJSON, encoded)
	})

	t.Run("multiple actions and all modelled fields round trip", func(t *testing.T) {
		actions := []responseRuleActionModel{
			{
				ActionType:   types.StringValue("doPlaybook"),
				PlaybookName: types.StringValue("block waf IP"),
				PlaybookUuid: types.StringValue("system_aliyun_waf_whole_process_book"),
				EntityType:   types.StringValue("template-ip"),
				DisposeParam: []responseRuleActionDisposeParamModel{{Period: types.StringValue("7d")}},
				Priority:     types.Int64Value(1),
				EventStatus:  types.Int64Null(),
				ThreatLevel:  types.StringNull(),
			},
			{
				ActionType:   types.StringValue("changeEventStatus"),
				PlaybookName: types.StringNull(),
				PlaybookUuid: types.StringNull(),
				EntityType:   types.StringNull(),
				Priority:     types.Int64Value(2),
				EventStatus:  types.Int64Value(10),
				ThreatLevel:  types.StringNull(),
			},
			{
				ActionType:   types.StringValue("changeThreatLevel"),
				PlaybookName: types.StringNull(),
				PlaybookUuid: types.StringNull(),
				EntityType:   types.StringNull(),
				Priority:     types.Int64Null(),
				EventStatus:  types.Int64Null(),
				ThreatLevel:  types.StringValue("serious"),
			},
		}
		encoded, err := expandResponseRuleActionConfig(actions)
		if err != nil {
			t.Fatalf("encoding the actions failed: %v", err)
		}
		decoded, err := flattenResponseRuleActionConfig(encoded, nil)
		if err != nil {
			t.Fatalf("decoding the actions failed: %v", err)
		}
		reencoded, err := expandResponseRuleActionConfig(decoded)
		if err != nil {
			t.Fatalf("re-encoding the actions failed: %v", err)
		}
		assert.JSONEq(t, encoded, reencoded)
		assert.Equal(t, 3, len(decoded))
		assert.Equal(t, int64(10), decoded[1].EventStatus.ValueInt64())
		assert.Equal(t, "serious", decoded[2].ThreatLevel.ValueString())
	})

	t.Run("an empty dispose_param block encodes as an empty object", func(t *testing.T) {
		encoded, err := expandResponseRuleActionConfig([]responseRuleActionModel{{
			ActionType:   types.StringValue("doPlaybook"),
			PlaybookUuid: types.StringValue("system_aliyun_alert_notify_process_book"),
			EntityType:   types.StringValue("template-alert"),
			DisposeParam: []responseRuleActionDisposeParamModel{{Period: types.StringNull()}},
			Priority:     types.Int64Value(1),
		}})
		if err != nil {
			t.Fatalf("encoding the action failed: %v", err)
		}
		assert.JSONEq(t, `[{"actionType":"doPlaybook","playbookUuid":"system_aliyun_alert_notify_process_book","entityType":"template-alert","disposeParam":{},"priority":1}]`, encoded)
	})

	t.Run("an empty document keeps the prior model", func(t *testing.T) {
		prior := responseRuleTestActionModel()
		decoded, err := flattenResponseRuleActionConfig("", prior)
		if err != nil {
			t.Fatalf("an empty document must not fail: %v", err)
		}
		assert.True(t, reflect.DeepEqual(prior, decoded))
	})

	t.Run("a non-array document is rejected", func(t *testing.T) {
		_, err := flattenResponseRuleActionConfig(`{"actionType":"doPlaybook"}`, nil)
		assert.Error(t, err)
	})
}

func responseRuleTestTimeouts() timeouts.Value {
	return timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	})}
}

func responseRuleTestTimeoutsWithDelete(deleteTimeout string) timeouts.Value {
	return timeouts.Value{Object: types.ObjectValueMust(map[string]attr.Type{
		"create": types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	}, map[string]attr.Value{
		"create": types.StringNull(),
		"update": types.StringNull(),
		"delete": types.StringValue(deleteTimeout),
	})}
}

func responseRuleTestModel(remark string, status types.Int64) responseRuleResourceModel {
	return responseRuleResourceModel{
		Id:                         types.StringValue(responseRuleTestId),
		Timeouts:                   responseRuleTestTimeouts(),
		ResponseRuleName:           types.StringValue("rule-name"),
		ResponseRulePriority:       types.Int64Value(1),
		ResponseExecutionCondition: responseRuleTestConditionModel(),
		ResponseActionType:         types.StringValue("doPlaybook"),
		ResponseTriggerType:        types.StringValue("event"),
		ResponseActionConfig:       responseRuleTestActionModel(),
		ResponseRuleRemark:         types.StringValue(remark),
		ResponseRuleStatus:         status,
		ResponseRuleType:           types.StringValue("custom"),
	}
}

func responseRuleTestConfigModel(remark string, status types.Int64) responseRuleResourceModel {
	model := responseRuleTestModel(remark, status)
	model.Id = types.StringNull()
	model.ResponseRuleType = types.StringNull()
	return model
}

// The framework initializes the private state in production; reflection avoids
// importing its internal package here.
func responseRuleInitPrivate(target any) {
	field := reflect.ValueOf(target).Elem().FieldByName("Private")
	field.Set(reflect.New(field.Type().Elem()))
}

func responseRuleCopyPrivate(source, target any) {
	field := reflect.ValueOf(target).Elem().FieldByName("Private")
	field.Set(reflect.ValueOf(source).Elem().FieldByName("Private"))
}

func TestUnitThreatDetectionResponseRuleValidateConfig(t *testing.T) {
	ctx := context.Background()
	r := NewResponseRuleResource()
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the schema: %v", schemaResp.Diagnostics)
	}
	validator, ok := r.(frameworkresource.ResourceWithValidateConfig)
	if !ok {
		t.Fatal("the resource does not implement ValidateConfig")
	}
	validate := func(t *testing.T, model responseRuleResourceModel) *frameworkresource.ValidateConfigResponse {
		t.Helper()
		plan := tfsdk.Plan{Schema: schemaResp.Schema}
		if diags := plan.Set(ctx, model); diags.HasError() {
			t.Fatalf("building the config: %v", diags)
		}
		config := tfsdk.Config{Schema: schemaResp.Schema, Raw: plan.Raw}
		resp := &frameworkresource.ValidateConfigResponse{}
		validator.ValidateConfig(ctx, frameworkresource.ValidateConfigRequest{Config: config}, resp)
		return resp
	}
	configModel := func() responseRuleResourceModel {
		model := responseRuleTestConfigModel("remark", types.Int64Null())
		model.ResponseRuleRemark = types.StringNull()
		model.ResponseRuleStatus = types.Int64Null()
		return model
	}

	t.Run("a valid configuration passes", func(t *testing.T) {
		resp := validate(t, configModel())
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
	})

	t.Run("a missing condition block is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition = nil
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing response_execution_condition")
	})

	t.Run("a missing action block is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseActionConfig = nil
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing response_action_config")
	})

	t.Run("an operator requiring a right value without one is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition[0].Groups[0].Conditions[0].RightValue = types.StringNull()
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing right_value")
	})

	t.Run("a right value for an operator without one is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition[0].Groups[0].Conditions[0].Operator = types.StringValue("notEmpty")
		model.ResponseExecutionCondition[0].Groups[0].Conditions[0].RightValue = types.StringValue("unexpected")
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Invalid right_value")
	})

	t.Run("an explicit empty right value for an operator without one is rejected", func(t *testing.T) {
		for _, operator := range []string{"isEmpty", "notEmpty"} {
			t.Run(operator, func(t *testing.T) {
				model := configModel()
				model.ResponseExecutionCondition[0].Groups[0].Conditions[0].Operator = types.StringValue(operator)
				model.ResponseExecutionCondition[0].Groups[0].Conditions[0].RightValue = types.StringValue("")
				resp := validate(t, model)
				assert.True(t, resp.Diagnostics.HasError())
				assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Invalid right_value")
			})
		}
	})

	t.Run("an omitted right value for an operator without one is accepted", func(t *testing.T) {
		for _, operator := range []string{"isEmpty", "notEmpty"} {
			t.Run(operator, func(t *testing.T) {
				model := configModel()
				model.ResponseExecutionCondition[0].Groups[0].Conditions[0].Operator = types.StringValue(operator)
				model.ResponseExecutionCondition[0].Groups[0].Conditions[0].RightValue = types.StringNull()
				resp := validate(t, model)
				assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
			})
		}
	})

	t.Run("empty and whitespace-only nested_groups are rejected", func(t *testing.T) {
		for _, raw := range []string{"", " \n\t "} {
			model := configModel()
			model.ResponseExecutionCondition[0].Groups[0].NestedGroups = types.StringValue(raw)
			resp := validate(t, model)
			assert.True(t, resp.Diagnostics.HasError(), "nested_groups %q must be rejected", raw)
			assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Invalid nested_groups")
		}
	})

	t.Run("a doPlaybook action requires playbook_uuid", func(t *testing.T) {
		model := configModel()
		model.ResponseActionConfig[0].PlaybookUuid = types.StringNull()
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing playbook_uuid")
	})

	t.Run("a changeEventStatus action requires event_status", func(t *testing.T) {
		model := configModel()
		model.ResponseActionType = types.StringValue("changeEventStatus")
		model.ResponseActionConfig = []responseRuleActionModel{{
			ActionType:   types.StringValue("changeEventStatus"),
			PlaybookName: types.StringNull(),
			PlaybookUuid: types.StringNull(),
			EntityType:   types.StringNull(),
			Priority:     types.Int64Null(),
			EventStatus:  types.Int64Null(),
			ThreatLevel:  types.StringNull(),
		}}
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing event_status")
	})

	t.Run("a changeThreatLevel action requires threat_level", func(t *testing.T) {
		model := configModel()
		model.ResponseActionType = types.StringValue("changeThreatLevel")
		model.ResponseActionConfig = []responseRuleActionModel{{
			ActionType:   types.StringValue("changeThreatLevel"),
			PlaybookName: types.StringNull(),
			PlaybookUuid: types.StringNull(),
			EntityType:   types.StringNull(),
			Priority:     types.Int64Null(),
			EventStatus:  types.Int64Null(),
			ThreatLevel:  types.StringNull(),
		}}
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing threat_level")
	})

	t.Run("changeThreatLevel is accepted for an alert trigger", func(t *testing.T) {
		model := configModel()
		model.ResponseTriggerType = types.StringValue("alert")
		model.ResponseActionType = types.StringValue("changeThreatLevel")
		model.ResponseActionConfig = []responseRuleActionModel{{
			ActionType:   types.StringValue("changeThreatLevel"),
			PlaybookName: types.StringNull(),
			PlaybookUuid: types.StringNull(),
			EntityType:   types.StringNull(),
			Priority:     types.Int64Null(),
			EventStatus:  types.Int64Null(),
			ThreatLevel:  types.StringValue("serious"),
		}}
		resp := validate(t, model)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
	})

	t.Run("alertWhitelist is accepted for event triggers", func(t *testing.T) {
		for _, trigger := range []string{"event", "event_update"} {
			t.Run(trigger, func(t *testing.T) {
				model := configModel()
				model.ResponseTriggerType = types.StringValue(trigger)
				model.ResponseActionType = types.StringValue("alertWhitelist")
				model.ResponseActionConfig = []responseRuleActionModel{{
					ActionType:   types.StringValue("alertWhitelist"),
					PlaybookName: types.StringNull(),
					PlaybookUuid: types.StringNull(),
					EntityType:   types.StringNull(),
					Priority:     types.Int64Null(),
					EventStatus:  types.Int64Null(),
					ThreatLevel:  types.StringNull(),
				}}
				resp := validate(t, model)
				assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
			})
		}
	})

	t.Run("alertWhitelist is accepted for an alert trigger", func(t *testing.T) {
		model := configModel()
		model.ResponseTriggerType = types.StringValue("alert")
		model.ResponseActionType = types.StringValue("alertWhitelist")
		model.ResponseActionConfig = []responseRuleActionModel{{
			ActionType:   types.StringValue("alertWhitelist"),
			PlaybookName: types.StringNull(),
			PlaybookUuid: types.StringNull(),
			EntityType:   types.StringNull(),
			Priority:     types.Int64Null(),
			EventStatus:  types.Int64Null(),
			ThreatLevel:  types.StringNull(),
		}}
		resp := validate(t, model)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
	})
	t.Run("a group with only nested_groups is accepted", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition[0].Groups[0].Conditions = nil
		model.ResponseExecutionCondition[0].Groups[0].NestedGroups = types.StringValue(`[{"logic":"AND","conditions":[{"left":{"value":"a"},"operator":"equals","right":{"value":"b"}}]}]`)
		resp := validate(t, model)
		assert.False(t, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
	})

	t.Run("a group with neither conditions nor nested_groups is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition[0].Groups[0].Conditions = nil
		model.ResponseExecutionCondition[0].Groups[0].NestedGroups = types.StringNull()
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Missing conditions block")
	})

	t.Run("malformed nested_groups JSON is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition[0].Groups[0].NestedGroups = types.StringValue(`{"logic":"AND"}`)
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Invalid nested_groups")
	})

	t.Run("nested_groups requires exactly one JSON document", func(t *testing.T) {
		valid := `[{"logic":"AND","conditions":[{"left":{"value":"a"},"operator":"equals","right":{"value":"b"}}]}]`
		cases := []struct {
			name      string
			raw       string
			wantError bool
		}{
			{name: "second JSON value", raw: valid + ` true`, wantError: true},
			{name: "trailing garbage", raw: valid + ` garbage`, wantError: true},
			{name: "leading garbage", raw: `garbage ` + valid, wantError: true},
			{name: "surrounding whitespace", raw: " \n" + valid + "\n\t ", wantError: false},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				model := configModel()
				model.ResponseExecutionCondition[0].Groups[0].Conditions = nil
				model.ResponseExecutionCondition[0].Groups[0].NestedGroups = types.StringValue(tc.raw)
				resp := validate(t, model)
				assert.Equal(t, tc.wantError, resp.Diagnostics.HasError(), "unexpected diagnostics: %v", resp.Diagnostics)
				if tc.wantError {
					assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Invalid nested_groups")
				}
			})
		}
	})

	t.Run("a nested_groups entry without a conditions array is rejected", func(t *testing.T) {
		model := configModel()
		model.ResponseExecutionCondition[0].Groups[0].NestedGroups = types.StringValue(`[{"logic":"AND"}]`)
		resp := validate(t, model)
		assert.True(t, resp.Diagnostics.HasError())
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "Invalid nested_groups")
	})
}

// responseRuleFakeAPI serves the cloud-siem RPC actions the resource uses so the
// Update and Read paths can be driven end to end without a cloud account.
type responseRuleFakeAPI struct {
	mu                   sync.Mutex
	name                 string
	remark               string
	status               int64
	regionId             string
	failList             bool
	deleted              bool
	deleteSucceeds       bool
	stillExistsPolls     int
	omitEmptyRemarkField bool
	list                 func(page int64) (int, map[string]interface{})
	calls                map[string]int
}

func (f *responseRuleFakeAPI) count(action string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[action]
}

func (f *responseRuleFakeAPI) rule() map[string]interface{} {
	rule := map[string]interface{}{
		"ResponseRuleId":             responseRuleTestId,
		"ResponseRuleName":           f.name,
		"ResponseRulePriority":       1,
		"ResponseExecutionCondition": responseRuleTestConditionJSON,
		"ResponseActionType":         "doPlaybook",
		"ResponseTriggerType":        "event",
		"ResponseActionConfig":       responseRuleTestActionJSON,
		"ResponseRuleRemark":         f.remark,
		"ResponseRuleStatus":         f.status,
		"ResponseRuleType":           "custom",
	}
	if f.omitEmptyRemarkField && f.remark == "" {
		delete(rule, "ResponseRuleRemark")
	}
	return rule
}

func (f *responseRuleFakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	action := r.FormValue("Action")
	f.mu.Lock()
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[action]++
	f.regionId = r.FormValue("RegionId")
	f.mu.Unlock()

	write := func(status int, body map[string]interface{}) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}

	switch action {
	case "ListResponseRules":
		f.mu.Lock()
		customList := f.list
		if customList != nil {
			f.mu.Unlock()
			page := int64(0)
			_, _ = fmt.Sscan(r.FormValue("PageNumber"), &page)
			status, body := customList(page)
			write(status, body)
			return
		}
		if f.failList {
			f.mu.Unlock()
			write(http.StatusInternalServerError, map[string]interface{}{
				"Code":      "InternalError",
				"Message":   "service unavailable",
				"RequestId": "req-list-fail",
			})
			return
		}
		if f.deleted {
			if f.stillExistsPolls > 0 {
				f.stillExistsPolls--
				rule := f.rule()
				f.mu.Unlock()
				write(http.StatusOK, map[string]interface{}{
					"RequestId":     "req-list",
					"TotalCount":    1,
					"ResponseRules": []interface{}{rule},
				})
				return
			}
			f.mu.Unlock()
			write(http.StatusOK, map[string]interface{}{
				"RequestId":     "req-list",
				"TotalCount":    0,
				"ResponseRules": []interface{}{},
			})
			return
		}
		rule := f.rule()
		f.mu.Unlock()
		write(http.StatusOK, map[string]interface{}{
			"RequestId":     "req-list",
			"TotalCount":    1,
			"ResponseRules": []interface{}{rule},
		})
	case "UpdateResponseRule":
		f.mu.Lock()
		defer f.mu.Unlock()
		if rawStatus := r.FormValue("ResponseRuleStatus"); rawStatus != "" {
			status := int64(0)
			if _, err := fmt.Sscan(rawStatus, &status); err != nil {
				write(http.StatusBadRequest, map[string]interface{}{"Code": "InvalidParameter", "Message": "bad status", "RequestId": "req"})
				return
			}
			f.status = status
			write(http.StatusOK, map[string]interface{}{"RequestId": "req-status", "ResponseRuleId": responseRuleTestId})
			return
		}
		if name := r.FormValue("ResponseRuleName"); name != "" {
			f.name = name
		}
		if values, ok := r.Form["ResponseRuleRemark"]; ok && len(values) > 0 {
			f.remark = values[0]
		}
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-update", "ResponseRuleId": responseRuleTestId})
	case "DeleteResponseRule":
		f.mu.Lock()
		if f.deleteSucceeds {
			f.deleted = true
			f.mu.Unlock()
			write(http.StatusOK, map[string]interface{}{"RequestId": "req-delete-ok"})
			return
		}
		exists := f.status != -1
		f.mu.Unlock()
		if exists {
			write(http.StatusBadRequest, map[string]interface{}{
				"Code":      "400",
				"Message":   "The response rule is not exist.",
				"RequestId": "req-delete",
			})
			return
		}
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-delete-ok"})
	default:
		write(http.StatusOK, map[string]interface{}{"RequestId": "req-default"})
	}
}

type responseRuleHarness struct {
	t        *testing.T
	client   *tfclient.AliyunClient
	resource frameworkresource.Resource
	schema   frameworkresource.SchemaResponse
}

func newResponseRuleHarness(t *testing.T, api *responseRuleFakeAPI) *responseRuleHarness {
	t.Helper()
	t.Setenv(helper.EnvRetryMax5xx, "0")
	server := httptest.NewServer(api)
	t.Cleanup(server.Close)
	originalEndpoint := detectionRuleEndpoint
	detectionRuleEndpoint = func(string) string { return server.Listener.Addr().String() }
	t.Cleanup(func() { detectionRuleEndpoint = originalEndpoint })

	credential, err := credentials.NewCredential(new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId("test-access-key").
		SetAccessKeySecret("test-access-secret"))
	if err != nil {
		t.Fatalf("building the test credential: %s", err)
	}
	endpoints := new(sync.Map)
	endpoints.Store("cloud_siem", server.Listener.Addr().String())
	conf := config.Config{
		Region:               config.Region("cn-hangzhou"),
		RegionId:             "cn-hangzhou",
		Protocol:             "HTTP",
		AccessKey:            "test-access-key",
		SecretKey:            "test-access-secret",
		Credential:           credential,
		Endpoints:            endpoints,
		AccountType:          "Domestic",
		SkipRegionValidation: true,
	}
	client, err := tfclient.NewClient(&conf)
	if err != nil {
		t.Fatalf("building the test client: %s", err)
	}

	r := NewResponseRuleResource()
	ctx := context.Background()
	var schemaResp frameworkresource.SchemaResponse
	r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the resource schema: %v", schemaResp.Diagnostics)
	}
	configurable, ok := r.(frameworkresource.ResourceWithConfigure)
	if !ok {
		t.Fatal("the resource does not accept provider configuration")
	}
	var configureResp frameworkresource.ConfigureResponse
	configurable.Configure(ctx, frameworkresource.ConfigureRequest{ProviderData: client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the resource: %v", configureResp.Diagnostics)
	}
	return &responseRuleHarness{t: t, client: client, resource: r, schema: schemaResp}
}

func (h *responseRuleHarness) state(ctx context.Context, model responseRuleResourceModel) tfsdk.State {
	state := tfsdk.State{Schema: h.schema.Schema}
	if diags := state.Set(ctx, model); diags.HasError() {
		h.t.Fatalf("building the state: %v", diags)
	}
	return state
}

func (h *responseRuleHarness) read(ctx context.Context, state tfsdk.State) (*frameworkresource.ReadResponse, tfsdk.State) {
	req := frameworkresource.ReadRequest{State: state}
	responseRuleInitPrivate(&req)
	resp := &frameworkresource.ReadResponse{State: state}
	responseRuleInitPrivate(resp)
	responseRuleCopyPrivate(&req, resp)
	h.resource.Read(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		h.t.Fatalf("Read failed: %v", resp.Diagnostics)
	}
	return resp, resp.State
}

func TestUnitThreatDetectionResponseRuleManagementCenter(t *testing.T) {
	cases := []struct {
		providerRegion string
		region         string
		endpoint       string
	}{
		{providerRegion: "cn-hangzhou", region: "cn-hangzhou", endpoint: "cloud-siem.cn-shanghai.aliyuncs.com"},
		{providerRegion: "cn-hongkong", region: "cn-hangzhou", endpoint: "cloud-siem.cn-shanghai.aliyuncs.com"},
		{providerRegion: "ap-southeast-1", region: "ap-southeast-1", endpoint: "cloud-siem.ap-southeast-1.aliyuncs.com"},
	}
	for _, tc := range cases {
		t.Run(tc.providerRegion, func(t *testing.T) {
			region := NewService(&tfclient.AliyunClient{RegionId: tc.providerRegion}).DetectionRuleRegion()
			assert.Equal(t, tc.region, region)
			assert.Equal(t, tc.endpoint, detectionRuleEndpoint(region))
		})
	}

	api := &responseRuleFakeAPI{name: "rule-name", status: 100}
	h := newResponseRuleHarness(t, api)
	h.client.RegionId = "cn-hongkong"
	_, err := responseRuleCall(context.Background(), h.client, "ListResponseRules", map[string]interface{}{}, responseRuleTypeName, time.Now().Add(time.Minute), helper.DefaultReadPolicy())
	assert.NoError(t, err)
	api.mu.Lock()
	defer api.mu.Unlock()
	assert.Equal(t, "cn-hangzhou", api.regionId)
}

func TestUnitThreatDetectionResponseRuleConfigurationUpdatePreservesStatus(t *testing.T) {
	ctx := context.Background()
	api := &responseRuleFakeAPI{name: "rule-name", remark: "remark-old", status: 100}
	h := newResponseRuleHarness(t, api)

	state := h.state(ctx, responseRuleTestModel("remark-old", types.Int64Value(100)))
	plan := tfsdk.Plan{Schema: h.schema.Schema}
	if diags := plan.Set(ctx, responseRuleTestModel("remark-new", types.Int64Value(100))); diags.HasError() {
		t.Fatalf("building the plan: %v", diags)
	}
	req := frameworkresource.UpdateRequest{Plan: plan, State: state}
	responseRuleInitPrivate(&req)
	resp := &frameworkresource.UpdateResponse{State: state}
	responseRuleInitPrivate(resp)
	responseRuleCopyPrivate(&req, resp)
	h.resource.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuration update failed: %v", resp.Diagnostics)
	}

	assert.Equal(t, 1, api.count("UpdateResponseRule"), "a configuration-only update must not stop or restore the rule")
	api.mu.Lock()
	assert.Equal(t, int64(100), api.status)
	assert.Equal(t, "remark-new", api.remark)
	api.mu.Unlock()
	var persisted responseRuleResourceModel
	if diags := resp.State.Get(ctx, &persisted); diags.HasError() {
		t.Fatalf("reading the updated state: %v", diags)
	}
	assert.Equal(t, int64(100), persisted.ResponseRuleStatus.ValueInt64())
	assert.Equal(t, "remark-new", persisted.ResponseRuleRemark.ValueString())
}

func TestUnitThreatDetectionResponseRuleConfigurationAndStatusUpdate(t *testing.T) {
	ctx := context.Background()
	api := &responseRuleFakeAPI{name: "rule-name", remark: "remark-old", status: 100}
	h := newResponseRuleHarness(t, api)

	state := h.state(ctx, responseRuleTestModel("remark-old", types.Int64Value(100)))
	plan := tfsdk.Plan{Schema: h.schema.Schema}
	if diags := plan.Set(ctx, responseRuleTestModel("remark-new", types.Int64Value(0))); diags.HasError() {
		t.Fatalf("building the plan: %v", diags)
	}
	req := frameworkresource.UpdateRequest{Plan: plan, State: state}
	responseRuleInitPrivate(&req)
	resp := &frameworkresource.UpdateResponse{State: state}
	responseRuleInitPrivate(resp)
	responseRuleCopyPrivate(&req, resp)
	h.resource.Update(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("configuration and status update failed: %v", resp.Diagnostics)
	}

	assert.Equal(t, 2, api.count("UpdateResponseRule"), "only the configuration and requested status change should be written")
	api.mu.Lock()
	assert.Equal(t, int64(0), api.status)
	assert.Equal(t, "remark-new", api.remark)
	api.mu.Unlock()
}

func TestUnitThreatDetectionResponseRuleReadLeavesExternalDisableAlone(t *testing.T) {
	ctx := context.Background()
	api := &responseRuleFakeAPI{name: "rule-name", remark: "remark", status: 0}
	h := newResponseRuleHarness(t, api)

	// The rule was disabled outside Terraform while the configuration omits
	// response_rule_status. The read records the observed status so the next plan
	// keeps the externally disabled state.
	state := h.state(ctx, responseRuleTestModel("remark", types.Int64Value(100)))
	readResp, _ := h.read(ctx, state)
	var refreshed responseRuleResourceModel
	if diags := readResp.State.Get(ctx, &refreshed); diags.HasError() {
		t.Fatalf("reading the refreshed state: %v", diags)
	}
	assert.Equal(t, int64(0), refreshed.ResponseRuleStatus.ValueInt64())
}

func responseRuleTestListBody(items []map[string]interface{}, total int) map[string]interface{} {
	raw := make([]interface{}, 0, len(items))
	for _, item := range items {
		raw = append(raw, item)
	}
	return map[string]interface{}{
		"RequestId":     "req-list",
		"TotalCount":    total,
		"ResponseRules": raw,
	}
}

func TestUnitThreatDetectionResponseRuleWaitRetryable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "provider not-found from a complete listing is retryable",
			err:  errs.WrapErrorf(errs.NotFoundErr("ResponseRule", "rule-1"), errs.NotFoundMsg, "rule-1"),
			want: true,
		},
		{
			name: "an incomplete listing is retryable",
			err:  newResponseRuleListingIncompleteError("truncated listing"),
			want: true,
		},
		{
			name: "a gateway 404 is not retried as a transient snapshot",
			err:  responseRuleSDKError(404, "NotFound", "404 page not found", ""),
			want: false,
		},
		{
			name: "a generic failure stops the wait",
			err:  fmt.Errorf("permission denied"),
			want: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "provider not-found from a complete listing is retryable" {
				assert.True(t, errs.IsProviderNotFound(c.err))
				return
			}
			if c.name == "an incomplete listing is retryable" {
				assert.True(t, responseRuleListingIncomplete(c.err))
				return
			}
			assert.False(t, errs.IsProviderNotFound(c.err))
			assert.False(t, responseRuleListingIncomplete(c.err))
		})
	}
}

func TestUnitThreatDetectionResponseRuleEmptyRemarkClearsAndConverges(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name                 string
		omitEmptyRemarkField bool
	}{
		{name: "the service returns an empty remark string", omitEmptyRemarkField: false},
		{name: "the service omits an empty remark field", omitEmptyRemarkField: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			api := &responseRuleFakeAPI{name: "rule-name", remark: "old-remark", status: 0, omitEmptyRemarkField: c.omitEmptyRemarkField}
			h := newResponseRuleHarness(t, api)

			state := h.state(ctx, responseRuleTestModel("old-remark", types.Int64Value(0)))
			plan := tfsdk.Plan{Schema: h.schema.Schema}
			if diags := plan.Set(ctx, responseRuleTestModel("", types.Int64Value(0))); diags.HasError() {
				t.Fatalf("building the plan: %v", diags)
			}
			req := frameworkresource.UpdateRequest{Plan: plan, State: state}
			responseRuleInitPrivate(&req)
			resp := &frameworkresource.UpdateResponse{State: state}
			responseRuleInitPrivate(resp)
			responseRuleCopyPrivate(&req, resp)
			h.resource.Update(ctx, req, resp)
			if resp.Diagnostics.HasError() {
				t.Fatalf("an explicit empty remark must clear and converge: %v", resp.Diagnostics)
			}
			api.mu.Lock()
			assert.Equal(t, "", api.remark)
			api.mu.Unlock()
			var updated responseRuleResourceModel
			if diags := resp.State.Get(ctx, &updated); diags.HasError() {
				t.Fatalf("reading the updated state: %v", diags)
			}
			assert.False(t, updated.ResponseRuleRemark.IsNull())
			assert.Equal(t, "", updated.ResponseRuleRemark.ValueString())

			readResp, readState := h.read(ctx, resp.State)
			var refreshed responseRuleResourceModel
			if diags := readState.Get(ctx, &refreshed); diags.HasError() {
				t.Fatalf("reading the refreshed state: %v", diags)
			}
			assert.False(t, refreshed.ResponseRuleRemark.IsNull())
			assert.Equal(t, "", refreshed.ResponseRuleRemark.ValueString())
			_ = readResp
		})
	}
}

func TestUnitThreatDetectionResponseRuleDeleteWaitsForConvergence(t *testing.T) {
	ctx := context.Background()

	t.Run("delete converges once the listing no longer reports the rule", func(t *testing.T) {
		api := &responseRuleFakeAPI{name: "rule-name", remark: "remark", status: 0, deleteSucceeds: true}
		h := newResponseRuleHarness(t, api)
		state := h.state(ctx, responseRuleTestModel("remark", types.Int64Value(0)))
		req := frameworkresource.DeleteRequest{State: state}
		responseRuleInitPrivate(&req)
		resp := &frameworkresource.DeleteResponse{State: state}
		responseRuleInitPrivate(resp)
		h.resource.Delete(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete must converge after the rule disappears: %v", resp.Diagnostics)
		}
		assert.Equal(t, 1, api.count("DeleteResponseRule"))
		assert.GreaterOrEqual(t, api.count("ListResponseRules"), 2)
	})

	t.Run("a stale listing is retried until the rule is gone", func(t *testing.T) {
		api := &responseRuleFakeAPI{name: "rule-name", remark: "remark", status: 0, deleteSucceeds: true, stillExistsPolls: 1}
		h := newResponseRuleHarness(t, api)
		state := h.state(ctx, responseRuleTestModel("remark", types.Int64Value(0)))
		req := frameworkresource.DeleteRequest{State: state}
		responseRuleInitPrivate(&req)
		resp := &frameworkresource.DeleteResponse{State: state}
		responseRuleInitPrivate(resp)
		h.resource.Delete(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete must retry a stale listing until the rule is gone: %v", resp.Diagnostics)
		}
		assert.GreaterOrEqual(t, api.count("ListResponseRules"), 3)
	})
}

func TestUnitThreatDetectionResponseRuleDeleteRetriesIncompleteListing(t *testing.T) {
	ctx := context.Background()

	t.Run("an incomplete listing during the delete wait is retried and converges", func(t *testing.T) {
		api := &responseRuleFakeAPI{name: "rule-name", remark: "remark", status: 0, deleteSucceeds: true}
		var mu sync.Mutex
		pollsAfterDelete := 0
		api.list = func(page int64) (int, map[string]interface{}) {
			mu.Lock()
			pollsAfterDelete++
			poll := pollsAfterDelete
			mu.Unlock()
			api.mu.Lock()
			deleted := api.deleted
			rule := api.rule()
			api.mu.Unlock()
			if !deleted {
				if page == 1 {
					return http.StatusOK, responseRuleTestListBody([]map[string]interface{}{rule}, 1)
				}
				return http.StatusOK, responseRuleTestListBody(nil, 1)
			}
			const incompletePageRequests = 3
			if poll <= incompletePageRequests {
				// First poll after the delete: a truncated listing that cannot
				// prove the rule absent (page 1 has rows, page 2 is empty while
				// TotalCount is still ahead).
				if page == 1 {
					return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(10), 100)
				}
				return http.StatusOK, responseRuleTestListBody(nil, 100)
			}
			return http.StatusOK, responseRuleTestListBody(nil, 0)
		}
		h := newResponseRuleHarness(t, api)
		state := h.state(ctx, responseRuleTestModel("remark", types.Int64Value(0)))
		req := frameworkresource.DeleteRequest{State: state}
		responseRuleInitPrivate(&req)
		resp := &frameworkresource.DeleteResponse{State: state}
		responseRuleInitPrivate(resp)
		h.resource.Delete(ctx, req, resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("Delete must retry an incomplete listing and converge: %v", resp.Diagnostics)
		}
		assert.Equal(t, 1, api.count("DeleteResponseRule"))
		// initial describe (runs the list callback once) + two incomplete pages on
		// page 1 and page 2, then the page that proves absence.
		assert.GreaterOrEqual(t, api.count("ListResponseRules"), 4)
	})

	t.Run("a listing that stays incomplete fails the delete within its timeout", func(t *testing.T) {
		api := &responseRuleFakeAPI{name: "rule-name", remark: "remark", status: 0, deleteSucceeds: true}
		api.list = func(page int64) (int, map[string]interface{}) {
			api.mu.Lock()
			deleted := api.deleted
			rule := api.rule()
			api.mu.Unlock()
			if !deleted {
				if page == 1 {
					return http.StatusOK, responseRuleTestListBody([]map[string]interface{}{rule}, 1)
				}
				return http.StatusOK, responseRuleTestListBody(nil, 1)
			}
			if page == 1 {
				return http.StatusOK, responseRuleTestListBody(responseRuleTestPage(10), 100)
			}
			return http.StatusOK, responseRuleTestListBody(nil, 100)
		}
		h := newResponseRuleHarness(t, api)
		model := responseRuleTestModel("remark", types.Int64Value(0))
		model.Timeouts = responseRuleTestTimeoutsWithDelete("1s")
		state := h.state(ctx, model)
		req := frameworkresource.DeleteRequest{State: state}
		responseRuleInitPrivate(&req)
		resp := &frameworkresource.DeleteResponse{State: state}
		responseRuleInitPrivate(resp)
		h.resource.Delete(ctx, req, resp)
		if !resp.Diagnostics.HasError() {
			t.Fatal("Delete must fail when the listing never proves the rule absent")
		}
		assert.Contains(t, resp.Diagnostics.Errors()[0].Summary(), "waiting for the rule to disappear")
	})
}

func TestUnitThreatDetectionResponseRuleDeleteTreatsAbsentRuleAsRemoved(t *testing.T) {
	ctx := context.Background()
	api := &responseRuleFakeAPI{name: "rule-name", remark: "remark", status: 0}
	h := newResponseRuleHarness(t, api)

	state := h.state(ctx, responseRuleTestModel("remark", types.Int64Value(100)))
	// The fake keeps listing the rule, so Delete calls the write API, which
	// rejects with the service's absence response; Delete must converge on it
	// instead of treating the rule as still existing.
	deleteReq := frameworkresource.DeleteRequest{State: state}
	responseRuleInitPrivate(&deleteReq)
	deleteResp := &frameworkresource.DeleteResponse{State: state}
	responseRuleInitPrivate(deleteResp)
	h.resource.Delete(ctx, deleteReq, deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("Delete must treat the service absence response as completion: %v", deleteResp.Diagnostics)
	}
	assert.GreaterOrEqual(t, api.count("DeleteResponseRule"), 1)
}
