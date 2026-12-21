package threatdetection

import (
	"context"
	"net/http"
	"testing"

	frameworkdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

func TestUnitThreatDetectionResponseRulesPreserveEmptyStrings(t *testing.T) {
	ctx := context.Background()
	api := &responseRuleFakeAPI{list: func(page int64) (int, map[string]interface{}) {
		return http.StatusOK, responseRuleTestListBody([]map[string]interface{}{{
			"ResponseRuleId":             responseRuleTestId,
			"ResponseRuleName":           "",
			"ResponseRulePriority":       1,
			"ResponseExecutionCondition": "",
			"ResponseActionType":         "",
			"ResponseTriggerType":        "",
			"ResponseActionConfig":       "",
			"ResponseRuleStatus":         100,
			"ResponseRuleType":           "",
			"ResponseRuleRemark":         "",
		}}, 1)
	}}
	h := newResponseRuleHarness(t, api)

	d := NewResponseRulesDataSource()
	var schemaResp frameworkdatasource.SchemaResponse
	d.Schema(ctx, frameworkdatasource.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("building the data source schema: %v", schemaResp.Diagnostics)
	}
	configurable := d.(frameworkdatasource.DataSourceWithConfigure)
	var configureResp frameworkdatasource.ConfigureResponse
	configurable.Configure(ctx, frameworkdatasource.ConfigureRequest{ProviderData: h.client}, &configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configuring the data source: %v", configureResp.Diagnostics)
	}

	configPlan := tfsdk.Plan{Schema: schemaResp.Schema}
	model := responseRulesModel{
		NameRegex:           types.StringNull(),
		Ids:                 types.ListNull(types.StringType),
		Names:               types.ListNull(types.StringType),
		ResponseRuleName:    types.StringNull(),
		ResponseRuleType:    types.StringNull(),
		ResponseRuleStatus:  types.Int64Null(),
		ResponseActionType:  types.StringNull(),
		ResponseTriggerType: types.StringNull(),
	}
	if diags := configPlan.Set(ctx, model); diags.HasError() {
		t.Fatalf("building the data source config: %v", diags)
	}
	resp := &frameworkdatasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	d.Read(ctx, frameworkdatasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: configPlan.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("reading the data source: %v", resp.Diagnostics)
	}

	var got responseRulesModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("reading the data source state: %v", diags)
	}
	var names []string
	if diags := got.Names.ElementsAs(ctx, &names, false); diags.HasError() {
		t.Fatalf("reading names: %v", diags)
	}
	assert.Equal(t, []string{""}, names)
	if assert.Len(t, got.Rules, 1) {
		rule := got.Rules[0]
		fields := map[string]types.String{
			"response_rule_name":           rule.ResponseRuleName,
			"response_execution_condition": rule.ResponseExecutionCondition,
			"response_action_type":         rule.ResponseActionType,
			"response_trigger_type":        rule.ResponseTriggerType,
			"response_action_config":       rule.ResponseActionConfig,
			"response_rule_type":           rule.ResponseRuleType,
			"response_rule_remark":         rule.ResponseRuleRemark,
		}
		for name, value := range fields {
			assert.False(t, value.IsNull(), "%s must preserve an empty string", name)
			assert.Equal(t, "", value.ValueString(), name)
		}
	}
}
