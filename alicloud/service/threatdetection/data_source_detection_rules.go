package threatdetection

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const detectionRulesDataSourceTypeName = "alicloud_threat_detection_detection_rules"

var (
	_ datasource.DataSource = &detectionRulesDataSource{}
)

func NewDetectionRulesDataSource() datasource.DataSource {
	return &detectionRulesDataSource{}
}

type detectionRulesDataSource struct {
	fwadapt.DataSourceBase
}

type detectionRulesDataSourceModel struct {
	Id                      types.String `tfsdk:"id"`
	Ids                     types.List   `tfsdk:"ids"`
	DetectionRuleName       types.String `tfsdk:"detection_rule_name"`
	DetectionRuleType       types.String `tfsdk:"detection_rule_type"`
	DetectionRuleStatus     types.String `tfsdk:"detection_rule_status"`
	AlertType               types.String `tfsdk:"alert_type"`
	AlertLevel              types.String `tfsdk:"alert_level"`
	AlertTacticId           types.String `tfsdk:"alert_tactic_id"`
	AlertAttCk              types.String `tfsdk:"alert_att_ck"`
	IncidentAggregationType types.String `tfsdk:"incident_aggregation_type"`
	LogCategoryId           types.String `tfsdk:"log_category_id"`
	LogSchemaId             types.String `tfsdk:"log_schema_id"`
	DetectionExpressionType types.String `tfsdk:"detection_expression_type"`
	Rules                   types.List   `tfsdk:"rules"`
}

type detectionRulesItemModel struct {
	Id                           types.String `tfsdk:"id"`
	DetectionRuleName            types.String `tfsdk:"detection_rule_name"`
	DetectionRuleDescription     types.String `tfsdk:"detection_rule_description"`
	DetectionRuleType            types.String `tfsdk:"detection_rule_type"`
	DetectionRuleStatus          types.String `tfsdk:"detection_rule_status"`
	DetectionExpressionType      types.String `tfsdk:"detection_expression_type"`
	AlertType                    types.String `tfsdk:"alert_type"`
	AlertLevel                   types.String `tfsdk:"alert_level"`
	AlertThresholdPeriod         types.String `tfsdk:"alert_threshold_period"`
	AlertThresholdCount          types.Int64  `tfsdk:"alert_threshold_count"`
	AlertThresholdGroup          types.String `tfsdk:"alert_threshold_group"`
	AlertTypeMapping             types.String `tfsdk:"alert_type_mapping"`
	AlertLevelMapping            types.String `tfsdk:"alert_level_mapping"`
	AlertAttCkMapping            types.String `tfsdk:"alert_att_ck_mapping"`
	ScheduleMaxRetries           types.Int64  `tfsdk:"schedule_max_retries"`
	ScheduleMaxTimeout           types.Int64  `tfsdk:"schedule_max_timeout"`
	DetectionRuleTemplateId      types.String `tfsdk:"detection_rule_template_id"`
	DetectionRuleTemplateVersion types.String `tfsdk:"detection_rule_template_version"`
}

func detectionRulesItemObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"id":                              types.StringType,
		"detection_rule_name":             types.StringType,
		"detection_rule_description":      types.StringType,
		"detection_rule_type":             types.StringType,
		"detection_rule_status":           types.StringType,
		"detection_expression_type":       types.StringType,
		"alert_type":                      types.StringType,
		"alert_level":                     types.StringType,
		"alert_threshold_period":          types.StringType,
		"alert_threshold_count":           types.Int64Type,
		"alert_threshold_group":           types.StringType,
		"alert_type_mapping":              types.StringType,
		"alert_level_mapping":             types.StringType,
		"alert_att_ck_mapping":            types.StringType,
		"schedule_max_retries":            types.Int64Type,
		"schedule_max_timeout":            types.Int64Type,
		"detection_rule_template_id":      types.StringType,
		"detection_rule_template_version": types.StringType,
	}}
}

func (d *detectionRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = detectionRulesDataSourceTypeName
}

func (d *detectionRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection detection rules.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"ids": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of non-empty detection rule IDs to filter. The matched rule IDs are also returned here.",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"detection_rule_name": schema.StringAttribute{
				Optional:    true,
				Description: "The name of the detection rule to filter.",
			},
			"detection_rule_type": schema.StringAttribute{
				Optional:    true,
				Description: "The type of the detection rules to filter. Valid values: `preset`, `custom`, `custom_template`. Defaults to `custom`.",
			},
			"detection_rule_status": schema.StringAttribute{
				Optional:    true,
				Description: "The status of the detection rules to filter. Valid values: `enabled`, `disabled`, `testing`.",
			},
			"alert_type": schema.StringAttribute{
				Optional:    true,
				Description: "The alert type of the detection rules to filter.",
			},
			"alert_level": schema.StringAttribute{
				Optional:    true,
				Description: "The alert severity level of the detection rules to filter. Valid values: `1`, `2`, `3`, `4`, `5`.",
			},
			"alert_tactic_id": schema.StringAttribute{
				Optional:    true,
				Description: "The alert tactic ID of the detection rules to filter, for example `TA0042`.",
			},
			"alert_att_ck": schema.StringAttribute{
				Optional:    true,
				Description: "The ATT&CK technique of the detection rules to filter, for example `Discovery`.",
			},
			"incident_aggregation_type": schema.StringAttribute{
				Optional:    true,
				Description: "The incident aggregation type of the detection rules to filter.",
			},
			"log_category_id": schema.StringAttribute{
				Optional:    true,
				Description: "The log normalization category ID of the detection rules to filter.",
			},
			"log_schema_id": schema.StringAttribute{
				Optional:    true,
				Description: "The log normalization schema ID of the detection rules to filter.",
			},
			"detection_expression_type": schema.StringAttribute{
				Optional:    true,
				Description: "The expression type of the detection rules to filter.",
			},
			"rules": schema.ListAttribute{
				Computed:    true,
				ElementType: detectionRulesItemObjectType(),
				Description: "The matched detection rules.",
			},
		},
	}
}

func (d *detectionRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model detectionRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(d.Meta())
	request := detectionRuleRequestBase(service.DetectionRuleRegion())
	if !model.DetectionRuleName.IsNull() && !model.DetectionRuleName.IsUnknown() {
		request["DetectionRuleName"] = model.DetectionRuleName.ValueString()
	}
	if !model.DetectionRuleType.IsNull() && !model.DetectionRuleType.IsUnknown() {
		request["DetectionRuleType"] = model.DetectionRuleType.ValueString()
	} else {
		request["DetectionRuleType"] = detectionRuleTypeCustom
	}
	if !model.DetectionRuleStatus.IsNull() && !model.DetectionRuleStatus.IsUnknown() {
		request["DetectionRuleStatus"] = model.DetectionRuleStatus.ValueString()
	}
	if !model.AlertType.IsNull() && !model.AlertType.IsUnknown() {
		request["AlertType"] = model.AlertType.ValueString()
	}
	if !model.AlertLevel.IsNull() && !model.AlertLevel.IsUnknown() {
		request["AlertLevel"] = model.AlertLevel.ValueString()
	}
	if !model.AlertTacticId.IsNull() && !model.AlertTacticId.IsUnknown() {
		request["AlertTacticId"] = model.AlertTacticId.ValueString()
	}
	if !model.AlertAttCk.IsNull() && !model.AlertAttCk.IsUnknown() {
		request["AlertAttCk"] = model.AlertAttCk.ValueString()
	}
	if !model.IncidentAggregationType.IsNull() && !model.IncidentAggregationType.IsUnknown() {
		request["IncidentAggregationType"] = model.IncidentAggregationType.ValueString()
	}
	if !model.LogCategoryId.IsNull() && !model.LogCategoryId.IsUnknown() {
		request["LogCategoryId"] = model.LogCategoryId.ValueString()
	}
	if !model.LogSchemaId.IsNull() && !model.LogSchemaId.IsUnknown() {
		request["LogSchemaId"] = model.LogSchemaId.ValueString()
	}
	if !model.DetectionExpressionType.IsNull() && !model.DetectionExpressionType.IsUnknown() {
		request["DetectionExpressionType"] = model.DetectionExpressionType.ValueString()
	}
	requestedFields := make(map[string]string, 2)
	if !model.LogCategoryId.IsNull() && !model.LogCategoryId.IsUnknown() {
		requestedFields["LogCategoryId"] = model.LogCategoryId.ValueString()
	}
	if !model.LogSchemaId.IsNull() && !model.LogSchemaId.IsUnknown() {
		requestedFields["LogSchemaId"] = model.LogSchemaId.ValueString()
	}
	requestedIds, uniqueIds, err := detectionRuleRequestedIDs(ctx, model.Ids)
	if err != nil {
		resp.Diagnostics.AddError("Reading "+detectionRulesDataSourceTypeName, err.Error())
		return
	}
	if len(uniqueIds) > 0 {
		// DetectionRuleIds is a simple-style array parameter: the gateway
		// reads it as one comma-separated value.
		request["DetectionRuleIds"] = strings.Join(uniqueIds, ",")
	}

	pageSize := 50
	rules, err := detectionRulesListAll(ctx, func(fetchCtx context.Context, page, size int) ([]map[string]interface{}, int, error) {
		request["PageNumber"] = page
		request["PageSize"] = size
		return service.ListDetectionRules(fetchCtx, request)
	}, pageSize)
	if err != nil {
		resp.Diagnostics.AddError(
			"Listing "+detectionRulesDataSourceTypeName,
			err.Error(),
		)
		return
	}
	// The server may ignore the ID filter (or a duplicate in it), so the
	// requested IDs are matched locally and the result is ordered by ID: the
	// rules list is positional and its ids must not drift between refreshes.
	rules = detectionRulesFilterAndSort(rules, requestedIds, requestedFields)

	ruleModels := make([]detectionRulesItemModel, len(rules))
	ids := make([]string, len(rules))
	for index, rule := range rules {
		ruleModels[index] = detectionRulesItemModel{
			Id:                           detectionRuleString(rule, "DetectionRuleId"),
			DetectionRuleName:            detectionRuleString(rule, "DetectionRuleName"),
			DetectionRuleDescription:     detectionRuleString(rule, "DetectionRuleDescription"),
			DetectionRuleType:            detectionRuleString(rule, "DetectionRuleType"),
			DetectionRuleStatus:          detectionRuleString(rule, "DetectionRuleStatus"),
			DetectionExpressionType:      detectionRuleString(rule, "DetectionExpressionType"),
			AlertType:                    detectionRuleString(rule, "AlertType"),
			AlertLevel:                   detectionRuleString(rule, "AlertLevel"),
			AlertThresholdPeriod:         detectionRuleString(rule, "AlertThresholdPeriod"),
			AlertThresholdCount:          detectionRuleInt64(rule, "AlertThresholdCount"),
			AlertThresholdGroup:          detectionRuleString(rule, "AlertThresholdGroup"),
			AlertTypeMapping:             detectionRuleString(rule, "AlertTypeMapping"),
			AlertLevelMapping:            detectionRuleString(rule, "AlertLevelMapping"),
			AlertAttCkMapping:            detectionRuleString(rule, "AlertAttCkMapping"),
			ScheduleMaxRetries:           detectionRuleInt64(rule, "ScheduleMaxRetries"),
			ScheduleMaxTimeout:           detectionRuleInt64(rule, "ScheduleMaxTimeout"),
			DetectionRuleTemplateId:      detectionRuleString(rule, "DetectionRuleTemplateId"),
			DetectionRuleTemplateVersion: detectionRuleString(rule, "DetectionRuleTemplateVersion"),
		}
		ids[index] = ruleModels[index].Id.ValueString()
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	rulesList, diags := types.ListValueFrom(ctx, detectionRulesItemObjectType(), ruleModels)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = idsList
	model.Rules = rulesList
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func detectionRuleRequestedIDs(ctx context.Context, value types.List) (map[string]struct{}, []string, error) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil, nil
	}
	var ids []string
	if err := value.ElementsAs(ctx, &ids, false); err != nil {
		return nil, nil, fmt.Errorf("reading detection rule IDs: %v", err)
	}
	requested := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for index, id := range ids {
		if id == "" {
			return nil, nil, fmt.Errorf("ids[%d] must not be empty", index)
		}
		if _, ok := requested[id]; ok {
			continue
		}
		requested[id] = struct{}{}
		unique = append(unique, id)
	}
	return requested, unique, nil
}

// detectionRulesFilterAndSort applies exact local ID and log-field filters,
// drops duplicate objects, and orders the result by rule ID. A nil requested ID
// set means no ID filter; a configured empty set matches no rules.
func detectionRulesFilterAndSort(rules []map[string]interface{}, requested map[string]struct{}, fields map[string]string) []map[string]interface{} {
	filtered := make([]map[string]interface{}, 0, len(rules))
	seen := make(map[string]struct{}, len(rules))
rulesLoop:
	for _, rule := range rules {
		id, _ := rule["DetectionRuleId"].(string)
		if id == "" {
			continue
		}
		if requested != nil {
			if _, ok := requested[id]; !ok {
				continue
			}
		}
		for key, expected := range fields {
			actual, ok := rule[key].(string)
			if !ok || actual != expected {
				continue rulesLoop
			}
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		filtered = append(filtered, rule)
	}
	sort.Slice(filtered, func(i, j int) bool {
		left, _ := filtered[i]["DetectionRuleId"].(string)
		right, _ := filtered[j]["DetectionRuleId"].(string)
		return left < right
	})
	return filtered
}

// detectionRulesListAll pages until the reported total is reached. A short or
// empty page without a valid total is inconclusive and must not return partial results.
func detectionRulesListAll(ctx context.Context, fetch func(context.Context, int, int) ([]map[string]interface{}, int, error), pageSize int) ([]map[string]interface{}, error) {
	opCtx, cancel := detectionRuleReadContext(ctx)
	defer cancel()
	rules := make([]map[string]interface{}, 0)
	for page := 1; page <= 1000; page++ {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		items, total, err := fetch(opCtx, page, pageSize)
		if err != nil {
			return nil, err
		}
		rules = append(rules, items...)
		if total >= 0 {
			if total < len(rules) {
				return nil, fmt.Errorf("ListDetectionRules reported TotalCount %d after %d rules were read", total, len(rules))
			}
			if len(rules) >= total {
				return rules, nil
			}
			continue
		}
		if len(items) < pageSize {
			return nil, fmt.Errorf("ListDetectionRules ended without a valid TotalCount; refusing to return partial results")
		}
	}
	return nil, fmt.Errorf("ListDetectionRules exceeded 1000 pages; refusing to keep paging")
}
