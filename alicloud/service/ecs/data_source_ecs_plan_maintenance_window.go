package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const planMaintenanceWindowsTypeName = "alicloud_ecs_plan_maintenance_windows"

// The provider serves protocol 5 through the tf5muxserver, which cannot carry
// nested attributes, so `windows` is a ListAttribute of ObjectType rather than a
// ListNestedAttribute. The state paths (windows.0.time_period.range_list.0.*)
// stay the same.
var planMaintenanceWindowRangeItemAttrTypes = map[string]attr.Type{
	"start_time": types.StringType,
	"end_time":   types.StringType,
}

var planMaintenanceWindowRangeItemType = types.ObjectType{AttrTypes: planMaintenanceWindowRangeItemAttrTypes}

var planMaintenanceWindowTimePeriodItemAttrTypes = map[string]attr.Type{
	"period_unit": types.StringType,
	"range_list":  types.ListType{ElemType: planMaintenanceWindowRangeItemType},
}

var planMaintenanceWindowTimePeriodItemType = types.ObjectType{AttrTypes: planMaintenanceWindowTimePeriodItemAttrTypes}

var planMaintenanceWindowTagItemAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

var planMaintenanceWindowTagItemType = types.ObjectType{AttrTypes: planMaintenanceWindowTagItemAttrTypes}

var planMaintenanceWindowTargetItemAttrTypes = map[string]attr.Type{
	"scope":             types.StringType,
	"resource_group_id": types.StringType,
	"tags":              types.ListType{ElemType: planMaintenanceWindowTagItemType},
}

var planMaintenanceWindowTargetItemType = types.ObjectType{AttrTypes: planMaintenanceWindowTargetItemAttrTypes}

var planMaintenanceWindowItemAttrTypes = map[string]attr.Type{
	"plan_window_id":             types.StringType,
	"plan_window_name":           types.StringType,
	"enable":                     types.BoolType,
	"support_maintenance_action": types.StringType,
	"min_maintenance_interval":   types.Int64Type,
	"create_time":                types.StringType,
	"modified_time":              types.StringType,
	"time_period":                planMaintenanceWindowTimePeriodItemType,
	"target_resource":            planMaintenanceWindowTargetItemType,
}

var planMaintenanceWindowItemType = types.ObjectType{AttrTypes: planMaintenanceWindowItemAttrTypes}

var (
	_ datasource.DataSource              = &planMaintenanceWindowsDataSource{}
	_ datasource.DataSourceWithConfigure = &planMaintenanceWindowsDataSource{}
)

func NewPlanMaintenanceWindowsDataSource() datasource.DataSource {
	return &planMaintenanceWindowsDataSource{}
}

type planMaintenanceWindowsDataSource struct {
	fwadapt.DataSourceBase
}

type planMaintenanceWindowsModel struct {
	Id         types.String `tfsdk:"id"`
	NameRegex  types.String `tfsdk:"name_regex"`
	Enable     types.Bool   `tfsdk:"enable"`
	OutputFile types.String `tfsdk:"output_file"`
	Ids        types.List   `tfsdk:"ids"`
	Windows    types.List   `tfsdk:"windows"`
}

// planMaintenanceWindowsNameRegexValidator rejects a `name_regex` that cannot
// compile, so the mismatch surfaces at plan time and no request is sent.
type planMaintenanceWindowsNameRegexValidator struct{}

func (v planMaintenanceWindowsNameRegexValidator) Description(context.Context) string {
	return "The value must be a valid regular expression."
}

func (v planMaintenanceWindowsNameRegexValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v planMaintenanceWindowsNameRegexValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Name Regex", err.Error())
	}
}

func (d *planMaintenanceWindowsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = planMaintenanceWindowsTypeName
}

func (d *planMaintenanceWindowsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of ECS plan maintenance windows that match the filters, following the whole NextToken pagination of DescribePlanMaintenanceWindows.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the filters so that it stays stable across refreshes.",
			},
			"name_regex": schema.StringAttribute{
				Optional:    true,
				Description: "A regex string to filter results by plan maintenance window name. The filter is applied on the provider side after all pages are read.",
				Validators: []validator.String{
					planMaintenanceWindowsNameRegexValidator{},
				},
			},
			"enable": schema.BoolAttribute{
				Optional:    true,
				Description: "Filter the plan maintenance windows by their enablement. The value is sent to the server as the `Enable` filter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.",
			},
			"output_file": schema.StringAttribute{
				Optional:    true,
				Description: "Save the result to a file after running the data source.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "A list of plan maintenance window IDs that match the filters.",
			},
			"windows": schema.ListAttribute{
				Computed:    true,
				ElementType: planMaintenanceWindowItemType,
				Description: "A list of plan maintenance windows that match the filters. Each element contains the fields returned by DescribePlanMaintenanceWindows.",
			},
		},
	}
}

func (d *planMaintenanceWindowsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config planMaintenanceWindowsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var nameRegex *regexp.Regexp
	if v := config.NameRegex.ValueString(); !config.NameRegex.IsNull() && v != "" {
		compiled, err := regexp.Compile(v)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid name_regex", planMaintenanceWindowsTypeName),
				err.Error(),
			)
			return
		}
		nameRegex = compiled
	}

	// DescribePlanMaintenanceWindows filters server-side through Enable; the
	// whole NextToken cursor chain is walked by the service layer.
	filters := map[string]interface{}{}
	if !config.Enable.IsNull() && !config.Enable.IsUnknown() {
		filters["Enable"] = config.Enable.ValueBool()
	}
	items, err := NewService(d.Meta()).ListPlanMaintenanceWindows(ctx, filters)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowsTypeName),
			err.Error(),
		)
		return
	}

	ids := make([]string, 0, len(items))
	windows := make([]attr.Value, 0, len(items))
	output := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		name := planMaintenanceWindowsString(item, "PlanWindowName")
		if nameRegex != nil && !nameRegex.MatchString(name) {
			continue
		}
		if !config.Enable.IsNull() && !config.Enable.IsUnknown() {
			enabled, ok := planMaintenanceWindowsBool(item, "Enable")
			if !ok || enabled != config.Enable.ValueBool() {
				continue
			}
		}
		ids = append(ids, planMaintenanceWindowsString(item, "PlanWindowId"))
		windows = append(windows, planMaintenanceWindowItemValue(item))
		output = append(output, item)
	}

	idsList, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	enableFilter := ""
	if !config.Enable.IsNull() && !config.Enable.IsUnknown() {
		enableFilter = fmt.Sprint(config.Enable.ValueBool())
	}
	config.Id = types.StringValue(helper.DataResourceIdHash([]string{
		config.NameRegex.ValueString(),
		enableFilter,
	}))
	config.Ids = idsList
	config.Windows = types.ListValueMust(planMaintenanceWindowItemType, windows)

	if !config.OutputFile.IsNull() && !config.OutputFile.IsUnknown() {
		if err := helper.WriteToFile(config.OutputFile.ValueString(), output); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: writing output file", planMaintenanceWindowsTypeName),
				err.Error(),
			)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func planMaintenanceWindowsString(item map[string]interface{}, key string) string {
	if v, ok := item[key].(string); ok {
		return v
	}
	return ""
}

func planMaintenanceWindowsBool(item map[string]interface{}, key string) (bool, bool) {
	switch v := item[key].(type) {
	case bool:
		return v, true
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return b, true
		}
	}
	return false, false
}

func planMaintenanceWindowsInt64(item map[string]interface{}, key string) types.Int64 {
	switch v := item[key].(type) {
	case float64:
		return types.Int64Value(int64(v))
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return types.Int64Value(n)
		}
	case int:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}
	return types.Int64Null()
}

func planMaintenanceWindowsStringAttr(item map[string]interface{}, key string) attr.Value {
	if v, ok := item[key].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// planMaintenanceWindowItemValue maps one DescribePlanMaintenanceWindows item
// onto the ObjectType element used by the `windows` list.
func planMaintenanceWindowItemValue(item map[string]interface{}) attr.Value {
	enable := types.BoolNull()
	if b, ok := planMaintenanceWindowsBool(item, "Enable"); ok {
		enable = types.BoolValue(b)
	}

	timePeriod := types.ObjectNull(planMaintenanceWindowTimePeriodItemAttrTypes)
	if tp, ok := item["TimePeriod"].(map[string]interface{}); ok {
		periodUnit := ""
		if v, ok := tp["PeriodUnit"].(string); ok {
			periodUnit = v
		}
		rangeValues := make([]attr.Value, 0)
		if ranges, ok := tp["RangeList"].([]interface{}); ok {
			for _, raw := range ranges {
				entry, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				startTime, endTime := "", ""
				if v, ok := entry["StartTime"].(string); ok {
					startTime = v
				}
				if v, ok := entry["EndTime"].(string); ok {
					endTime = v
				}
				rangeValues = append(rangeValues, types.ObjectValueMust(planMaintenanceWindowRangeItemAttrTypes, map[string]attr.Value{
					"start_time": types.StringValue(startTime),
					"end_time":   types.StringValue(endTime),
				}))
			}
		}
		timePeriod = types.ObjectValueMust(planMaintenanceWindowTimePeriodItemAttrTypes, map[string]attr.Value{
			"period_unit": types.StringValue(periodUnit),
			"range_list":  types.ListValueMust(planMaintenanceWindowRangeItemType, rangeValues),
		})
	}

	targetResource := types.ObjectNull(planMaintenanceWindowTargetItemAttrTypes)
	if tr, ok := item["TargetResource"].(map[string]interface{}); ok {
		scope := ""
		if v, ok := tr["Scope"].(string); ok {
			scope = v
		}
		resourceGroupId := types.StringNull()
		if v, ok := tr["ResourceGroupId"].(string); ok && v != "" {
			resourceGroupId = types.StringValue(v)
		}
		tagValues := make([]attr.Value, 0)
		if tags, ok := tr["Tags"].([]interface{}); ok {
			for _, raw := range tags {
				entry, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				tagValues = append(tagValues, types.ObjectValueMust(planMaintenanceWindowTagItemAttrTypes, map[string]attr.Value{
					"key":   types.StringValue(planMaintenanceWindowsString(entry, "Key")),
					"value": types.StringValue(planMaintenanceWindowsString(entry, "Value")),
				}))
			}
		}
		targetResource = types.ObjectValueMust(planMaintenanceWindowTargetItemAttrTypes, map[string]attr.Value{
			"scope":             types.StringValue(scope),
			"resource_group_id": resourceGroupId,
			"tags":              types.ListValueMust(planMaintenanceWindowTagItemType, tagValues),
		})
	}

	return types.ObjectValueMust(planMaintenanceWindowItemAttrTypes, map[string]attr.Value{
		"plan_window_id":             planMaintenanceWindowsStringAttr(item, "PlanWindowId"),
		"plan_window_name":           planMaintenanceWindowsStringAttr(item, "PlanWindowName"),
		"enable":                     enable,
		"support_maintenance_action": planMaintenanceWindowsStringAttr(item, "SupportMaintenanceAction"),
		"min_maintenance_interval":   planMaintenanceWindowsInt64(item, "MinMaintenanceInterval"),
		"create_time":                planMaintenanceWindowsStringAttr(item, "CreateTime"),
		"modified_time":              planMaintenanceWindowsStringAttr(item, "ModifiedTime"),
		"time_period":                timePeriod,
		"target_resource":            targetResource,
	})
}
