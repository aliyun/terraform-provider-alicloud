package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const planMaintenanceWindowsTypeName = "alicloud_ecs_plan_maintenance_windows"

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
	Id         types.String                     `tfsdk:"id"`
	NameRegex  types.String                     `tfsdk:"name_regex"`
	Enable     types.Bool                       `tfsdk:"enable"`
	OutputFile types.String                     `tfsdk:"output_file"`
	Ids        types.List                       `tfsdk:"ids"`
	Windows    []planMaintenanceWindowItemModel `tfsdk:"windows"`
}

// planMaintenanceWindowItemModel mirrors one DescribePlanMaintenanceWindows
// item; unlike the resource model, the data source keeps the response layout,
// so TargetResource.ResourceGroupId stays nested.
type planMaintenanceWindowItemModel struct {
	PlanWindowId             types.String                              `tfsdk:"plan_window_id"`
	PlanWindowName           types.String                              `tfsdk:"plan_window_name"`
	Enable                   types.Bool                                `tfsdk:"enable"`
	SupportMaintenanceAction types.String                              `tfsdk:"support_maintenance_action"`
	TimePeriod               *planMaintenanceWindowTimePeriodItemModel `tfsdk:"time_period"`
	TargetResource           *planMaintenanceWindowTargetItemModel     `tfsdk:"target_resource"`
	MinMaintenanceInterval   types.Int64                               `tfsdk:"min_maintenance_interval"`
	CreateTime               types.String                              `tfsdk:"create_time"`
	ModifiedTime             types.String                              `tfsdk:"modified_time"`
}

type planMaintenanceWindowTimePeriodItemModel struct {
	PeriodUnit types.String                          `tfsdk:"period_unit"`
	RangeList  []planMaintenanceWindowRangeItemModel `tfsdk:"range_list"`
}

type planMaintenanceWindowRangeItemModel struct {
	StartTime types.String `tfsdk:"start_time"`
	EndTime   types.String `tfsdk:"end_time"`
}

type planMaintenanceWindowTargetItemModel struct {
	Scope           types.String                        `tfsdk:"scope"`
	ResourceGroupId types.String                        `tfsdk:"resource_group_id"`
	Tags            []planMaintenanceWindowTagItemModel `tfsdk:"tags"`
}

type planMaintenanceWindowTagItemModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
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
			"windows": schema.ListNestedAttribute{
				Computed:    true,
				Description: "A list of plan maintenance windows that match the filters. Each element contains the fields returned by DescribePlanMaintenanceWindows.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"plan_window_id": schema.StringAttribute{
							Computed:    true,
							Description: "The unique ID of the plan maintenance window.",
						},
						"plan_window_name": schema.StringAttribute{
							Computed:    true,
							Description: "The name of the plan maintenance window.",
						},
						"enable": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether the plan maintenance window is enabled.",
						},
						"support_maintenance_action": schema.StringAttribute{
							Computed:    true,
							Description: "The maintenance action supported by the window.",
						},
						"min_maintenance_interval": schema.Int64Attribute{
							Computed:    true,
							Description: "The minimum interval between planned maintenance actions on the same instance, in hours.",
						},
						"create_time": schema.StringAttribute{
							Computed:    true,
							Description: "The creation time of the window.",
						},
						"modified_time": schema.StringAttribute{
							Computed:    true,
							Description: "The last modification time of the window.",
						},
						"time_period": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "The period and time ranges of the window.",
							Attributes: map[string]schema.Attribute{
								"period_unit": schema.StringAttribute{
									Computed:    true,
									Description: "The period unit of the window.",
								},
								"range_list": schema.ListNestedAttribute{
									Computed:    true,
									Description: "The time ranges in which the window takes effect.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"start_time": schema.StringAttribute{
												Computed:    true,
												Description: "The start time of the window (UTC).",
											},
											"end_time": schema.StringAttribute{
												Computed:    true,
												Description: "The end time of the window (UTC).",
											},
										},
									},
								},
							},
						},
						"target_resource": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "The target resources that the window applies to.",
							Attributes: map[string]schema.Attribute{
								"scope": schema.StringAttribute{
									Computed:    true,
									Description: "The scope type of the target resources.",
								},
								"resource_group_id": schema.StringAttribute{
									Computed:    true,
									Description: "The ID of the resource group that the window applies to.",
								},
								"tags": schema.ListNestedAttribute{
									Computed:    true,
									Description: "The tag key-value pairs that the window applies to.",
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"key": schema.StringAttribute{
												Computed:    true,
												Description: "The key of the tag used to filter the target resources.",
											},
											"value": schema.StringAttribute{
												Computed:    true,
												Description: "The value of the tag used to filter the target resources.",
											},
										},
									},
								},
							},
						},
					},
				},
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
	windows := make([]planMaintenanceWindowItemModel, 0, len(items))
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
		windows = append(windows, planMaintenanceWindowItemState(item))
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
	config.Windows = windows

	if !config.OutputFile.IsNull() && !config.OutputFile.IsUnknown() {
		if err := helper.WriteToFile(config.OutputFile.ValueString(), windows); err != nil {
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

// planMaintenanceWindowItemState maps a DescribePlanMaintenanceWindows item
// onto the data source model, keeping the response layout intact.
func planMaintenanceWindowItemState(item map[string]interface{}) planMaintenanceWindowItemModel {
	str := func(key string) types.String {
		if v, ok := item[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}

	window := planMaintenanceWindowItemModel{
		PlanWindowId:             str("PlanWindowId"),
		PlanWindowName:           str("PlanWindowName"),
		SupportMaintenanceAction: str("SupportMaintenanceAction"),
		MinMaintenanceInterval:   planMaintenanceWindowsInt64(item, "MinMaintenanceInterval"),
		CreateTime:               str("CreateTime"),
		ModifiedTime:             str("ModifiedTime"),
	}
	if enabled, ok := planMaintenanceWindowsBool(item, "Enable"); ok {
		window.Enable = types.BoolValue(enabled)
	}

	if tp, ok := item["TimePeriod"].(map[string]interface{}); ok {
		timePeriod := &planMaintenanceWindowTimePeriodItemModel{}
		if v, ok := tp["PeriodUnit"].(string); ok && v != "" {
			timePeriod.PeriodUnit = types.StringValue(v)
		}
		if ranges, ok := tp["RangeList"].([]interface{}); ok {
			rangeList := make([]planMaintenanceWindowRangeItemModel, 0, len(ranges))
			for _, raw := range ranges {
				entry, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				startTime, endTime := types.StringNull(), types.StringNull()
				if v, ok := entry["StartTime"].(string); ok && v != "" {
					startTime = types.StringValue(v)
				}
				if v, ok := entry["EndTime"].(string); ok && v != "" {
					endTime = types.StringValue(v)
				}
				rangeList = append(rangeList, planMaintenanceWindowRangeItemModel{
					StartTime: startTime,
					EndTime:   endTime,
				})
			}
			timePeriod.RangeList = rangeList
		}
		window.TimePeriod = timePeriod
	}

	if tr, ok := item["TargetResource"].(map[string]interface{}); ok {
		target := &planMaintenanceWindowTargetItemModel{}
		if v, ok := tr["Scope"].(string); ok && v != "" {
			target.Scope = types.StringValue(v)
		}
		if v, ok := tr["ResourceGroupId"].(string); ok && v != "" {
			target.ResourceGroupId = types.StringValue(v)
		}
		if tags, ok := tr["Tags"].([]interface{}); ok {
			tagList := make([]planMaintenanceWindowTagItemModel, 0, len(tags))
			for _, raw := range tags {
				entry, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				tagList = append(tagList, planMaintenanceWindowTagItemModel{
					Key:   types.StringValue(planMaintenanceWindowsString(entry, "Key")),
					Value: types.StringValue(planMaintenanceWindowsString(entry, "Value")),
				})
			}
			target.Tags = tagList
		}
		window.TargetResource = target
	}
	return window
}
