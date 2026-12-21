package threatdetection

import (
	"context"
	"fmt"
	"regexp"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const responseRulesTypeName = "alicloud_threat_detection_response_rules"

var (
	_ datasource.DataSource              = &responseRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &responseRulesDataSource{}
)

func NewResponseRulesDataSource() datasource.DataSource {
	return &responseRulesDataSource{}
}

type responseRulesDataSource struct {
	fwadapt.DataSourceBase
}

type responseRulesModel struct {
	Id                  types.String             `tfsdk:"id"`
	NameRegex           types.String             `tfsdk:"name_regex"`
	Ids                 types.List               `tfsdk:"ids"`
	Names               types.List               `tfsdk:"names"`
	TotalCount          types.Int64              `tfsdk:"total_count"`
	ResponseRuleName    types.String             `tfsdk:"response_rule_name"`
	ResponseRuleType    types.String             `tfsdk:"response_rule_type"`
	ResponseRuleStatus  types.Int64              `tfsdk:"response_rule_status"`
	ResponseActionType  types.String             `tfsdk:"response_action_type"`
	ResponseTriggerType types.String             `tfsdk:"response_trigger_type"`
	Rules               []responseRulesItemModel `tfsdk:"rules"`
}

type responseRulesItemModel struct {
	Id                         types.String `tfsdk:"id"`
	ResponseRuleId             types.String `tfsdk:"response_rule_id"`
	ResponseRuleName           types.String `tfsdk:"response_rule_name"`
	ResponseRulePriority       types.Int64  `tfsdk:"response_rule_priority"`
	ResponseExecutionCondition types.String `tfsdk:"response_execution_condition"`
	ResponseActionType         types.String `tfsdk:"response_action_type"`
	ResponseTriggerType        types.String `tfsdk:"response_trigger_type"`
	ResponseActionConfig       types.String `tfsdk:"response_action_config"`
	ResponseRuleStatus         types.Int64  `tfsdk:"response_rule_status"`
	ResponseRuleType           types.String `tfsdk:"response_rule_type"`
	ResponseRuleRemark         types.String `tfsdk:"response_rule_remark"`
}

var responseRulesItemObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"id":                           types.StringType,
	"response_rule_id":             types.StringType,
	"response_rule_name":           types.StringType,
	"response_rule_priority":       types.Int64Type,
	"response_execution_condition": types.StringType,
	"response_action_type":         types.StringType,
	"response_trigger_type":        types.StringType,
	"response_action_config":       types.StringType,
	"response_rule_status":         types.Int64Type,
	"response_rule_type":           types.StringType,
	"response_rule_remark":         types.StringType,
}}

func (d *responseRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = responseRulesTypeName
}

func (d *responseRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection automated response rules of the current Alibaba Cloud user.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters and the matched rule IDs.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by rule name. The filter is applied on the provider side after all pages are read.",
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of rule IDs used to filter the results. When omitted or empty, no ID filter is applied. The attribute is also an output holding the IDs of the matched rules.",
			},
			"names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of rule names that match the configured filters.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of rules returned by ListResponseRules before the provider-side `ids` and `name_regex` filters are applied.",
			},
			"response_rule_name": schema.StringAttribute{
				Optional:    true,
				Description: "The exact rule name passed to ListResponseRules.",
			},
			"response_rule_type": schema.StringAttribute{
				Optional:    true,
				Description: "The rule type passed to ListResponseRules. Valid values: `preset` and `custom`.",
				Validators: []validator.String{
					stringvalidator.OneOf("preset", "custom"),
				},
			},
			"response_rule_status": schema.Int64Attribute{
				Optional:    true,
				Description: "The rule status passed to ListResponseRules. Valid values: `0` and `100`.",
				Validators: []validator.Int64{
					int64validator.OneOf(0, 100),
				},
			},
			"response_action_type": schema.StringAttribute{
				Optional:    true,
				Description: "The action type passed to ListResponseRules. Valid values: `doPlaybook`, `changeEventStatus`, `changeThreatLevel`, `addEventTag`, `deleteEventTag` and `alertWhitelist`.",
				Validators: []validator.String{
					stringvalidator.OneOf(responseRuleActionTypes...),
				},
			},
			"response_trigger_type": schema.StringAttribute{
				Optional:    true,
				Description: "The trigger type passed to ListResponseRules. Valid values: `event`, `event_update` and `alert`.",
				Validators: []validator.String{
					stringvalidator.OneOf("event", "event_update", "alert"),
				},
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: responseRulesItemObjectType,
				Description: "A list of response rules that match the configured filters. Each element contains the fields returned by ListResponseRules.",
			},
		},
	}
}

func (d *responseRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model responseRulesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filters := map[string]interface{}{}
	if !model.ResponseRuleName.IsNull() && !model.ResponseRuleName.IsUnknown() && model.ResponseRuleName.ValueString() != "" {
		filters["ResponseRuleName"] = model.ResponseRuleName.ValueString()
	}
	if !model.ResponseRuleType.IsNull() && !model.ResponseRuleType.IsUnknown() && model.ResponseRuleType.ValueString() != "" {
		filters["ResponseRuleType"] = model.ResponseRuleType.ValueString()
	}
	if !model.ResponseRuleStatus.IsNull() && !model.ResponseRuleStatus.IsUnknown() {
		filters["ResponseRuleStatus"] = model.ResponseRuleStatus.ValueInt64()
	}
	if !model.ResponseActionType.IsNull() && !model.ResponseActionType.IsUnknown() && model.ResponseActionType.ValueString() != "" {
		filters["ResponseActionType"] = model.ResponseActionType.ValueString()
	}
	if !model.ResponseTriggerType.IsNull() && !model.ResponseTriggerType.IsUnknown() && model.ResponseTriggerType.ValueString() != "" {
		filters["ResponseTriggerType"] = model.ResponseTriggerType.ValueString()
	}

	var nameRegex *regexp.Regexp
	if v := model.NameRegex.ValueString(); !model.NameRegex.IsNull() && !model.NameRegex.IsUnknown() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", responseRulesTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}
	var idFilter map[string]struct{}
	if !model.Ids.IsNull() && !model.Ids.IsUnknown() {
		var ids []string
		resp.Diagnostics.Append(model.Ids.ElementsAs(ctx, &ids, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(ids) > 0 {
			idFilter = make(map[string]struct{}, len(ids))
			for _, id := range ids {
				idFilter[id] = struct{}{}
			}
		}
	}

	ctx2, cancel := context.WithTimeout(ctx, responseRuleReadTimeout)
	defer cancel()
	deadline, _ := ctx2.Deadline()
	items, err := responseRuleList(ctx2, d.Meta(), responseRulesTypeName, filters, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListResponseRules", responseRulesTypeName),
			err.Error(),
		)
		return
	}

	names := make([]string, 0, len(items))
	ruleIds := make([]string, 0, len(items))
	rules := make([]responseRulesItemModel, 0, len(items))
	for _, item := range items {
		ruleId := responseRuleString(item, "ResponseRuleId")
		if ruleId.IsNull() {
			continue
		}
		if idFilter != nil {
			if _, ok := idFilter[ruleId.ValueString()]; !ok {
				continue
			}
		}
		name := responseRuleStringAllowEmpty(item, "ResponseRuleName")
		if nameRegex != nil && !nameRegex.MatchString(name.ValueString()) {
			continue
		}
		names = append(names, name.ValueString())
		ruleIds = append(ruleIds, ruleId.ValueString())
		rules = append(rules, responseRulesItemModel{
			Id:                         ruleId,
			ResponseRuleId:             ruleId,
			ResponseRuleName:           name,
			ResponseRulePriority:       responseRuleInt64(item, "ResponseRulePriority"),
			ResponseExecutionCondition: responseRuleStringAllowEmpty(item, "ResponseExecutionCondition"),
			ResponseActionType:         responseRuleStringAllowEmpty(item, "ResponseActionType"),
			ResponseTriggerType:        responseRuleStringAllowEmpty(item, "ResponseTriggerType"),
			ResponseActionConfig:       responseRuleStringAllowEmpty(item, "ResponseActionConfig"),
			ResponseRuleStatus:         responseRuleInt64(item, "ResponseRuleStatus"),
			ResponseRuleType:           responseRuleStringAllowEmpty(item, "ResponseRuleType"),
			ResponseRuleRemark:         responseRuleStringAllowEmpty(item, "ResponseRuleRemark"),
		})
	}

	namesList, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	idsList, diags := types.ListValueFrom(ctx, types.StringType, ruleIds)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash([]string{
		model.NameRegex.ValueString(),
		model.ResponseRuleName.ValueString(),
		model.ResponseRuleType.ValueString(),
		fmt.Sprint(model.ResponseRuleStatus.ValueInt64()),
		fmt.Sprint(ruleIds),
	}))
	model.Names = namesList
	model.Ids = idsList
	model.TotalCount = types.Int64Value(int64(len(items)))
	model.Rules = rules
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
