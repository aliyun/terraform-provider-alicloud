package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const planMaintenanceWindowTypeName = "alicloud_ecs_plan_maintenance_window"

// planMaintenanceWindowTimeout is the internal retry/wait budget for each write
// call, matching the SDKv2 resource default of 5 minutes. It is not a
// user-configurable terraform `timeouts` block.
const planMaintenanceWindowTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &planMaintenanceWindowResource{}
	_ resource.ResourceWithImportState = &planMaintenanceWindowResource{}
)

func NewPlanMaintenanceWindowResource() resource.Resource {
	return &planMaintenanceWindowResource{}
}

type planMaintenanceWindowResource struct {
	fwadapt.ResourceBase
}

type planMaintenanceWindowResourceModel struct {
	Id                       types.String                              `tfsdk:"id"`
	PlanWindowId             types.String                              `tfsdk:"plan_window_id"`
	PlanWindowName           types.String                              `tfsdk:"plan_window_name"`
	Enable                   types.Bool                                `tfsdk:"enable"`
	SupportMaintenanceAction types.String                              `tfsdk:"support_maintenance_action"`
	TimePeriod               *planMaintenanceWindowTimePeriodModel     `tfsdk:"time_period"`
	TargetResource           *planMaintenanceWindowTargetResourceModel `tfsdk:"target_resource"`
	ResourceGroupId          types.String                              `tfsdk:"resource_group_id"`
	MinMaintenanceInterval   types.Int64                               `tfsdk:"min_maintenance_interval"`
	CreateTime               types.String                              `tfsdk:"create_time"`
	ModifiedTime             types.String                              `tfsdk:"modified_time"`
}

type planMaintenanceWindowTimePeriodModel struct {
	PeriodUnit types.String                      `tfsdk:"period_unit"`
	RangeList  []planMaintenanceWindowRangeModel `tfsdk:"range_list"`
}

type planMaintenanceWindowRangeModel struct {
	StartTime types.String `tfsdk:"start_time"`
	EndTime   types.String `tfsdk:"end_time"`
}

type planMaintenanceWindowTargetResourceModel struct {
	Scope types.String                    `tfsdk:"scope"`
	Tags  []planMaintenanceWindowTagModel `tfsdk:"tags"`
}

type planMaintenanceWindowTagModel struct {
	Key   types.String `tfsdk:"key"`
	Value types.String `tfsdk:"value"`
}

func (r *planMaintenanceWindowResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = planMaintenanceWindowTypeName
}

func (r *planMaintenanceWindowResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an ECS Plan Maintenance Window resource. A plan maintenance window tells ECS when planned maintenance actions (Redeploy, PerformanceImpact, Reboot) may run on the instances matched by its target-resource filter.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It is the same as `plan_window_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"plan_window_id": schema.StringAttribute{
				Computed:    true,
				Description: "The first ID of the resource, returned by CreatePlanMaintenanceWindow.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"plan_window_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the plan maintenance window.",
			},
			"enable": schema.BoolAttribute{
				Required:    true,
				Description: "Specifies whether to enable the plan maintenance window. `true` enables it, `false` disables it.",
			},
			"support_maintenance_action": schema.StringAttribute{
				Required:    true,
				Description: "The maintenance action supported by the window. Valid values: `Redeploy`, `PerformanceImpact`, `Reboot`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Redeploy", "PerformanceImpact", "Reboot"),
				},
			},
			"time_period": schema.SingleNestedAttribute{
				Required:    true,
				Description: "The period and time ranges of the plan maintenance window. Time values are in UTC.",
				Attributes: map[string]schema.Attribute{
					"period_unit": schema.StringAttribute{
						Required:    true,
						Description: "The period unit of the window. `Daily` repeats every day, `Weekly` repeats every week.",
						Validators: []validator.String{
							stringvalidator.OneOf("Daily", "Weekly"),
						},
					},
					"range_list": schema.ListNestedAttribute{
						Required:    true,
						Description: "The time ranges in which the window takes effect within the period. Each range must span at least 2 hours.",
						Validators: []validator.List{
							listvalidator.SizeAtLeast(1),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"start_time": schema.StringAttribute{
									Required:    true,
									Description: "The start time of the window (UTC). `Weekly` format: `Monday,22:00` (weekday substitutable, Sunday included); `Daily` format: `22:00`. Hours: `00`-`23`; minutes: only `00` is supported.",
								},
								"end_time": schema.StringAttribute{
									Required:    true,
									Description: "The end time of the window (UTC), in the same format as `start_time`. Each range must span at least 2 hours; 1-hour ranges are rejected.",
								},
							},
						},
					},
				},
			},
			"target_resource": schema.SingleNestedAttribute{
				Required:    true,
				Description: "The target resources that the plan maintenance window applies to.",
				Attributes: map[string]schema.Attribute{
					"scope": schema.StringAttribute{
						Required:    true,
						Description: "The scope type of the target resources. `All` applies to all resources, `Tag` filters by tags, `ResourceGroup` filters by resource group.",
						Validators: []validator.String{
							stringvalidator.OneOf("All", "Tag", "ResourceGroup"),
						},
					},
					"tags": schema.SetNestedAttribute{
						Optional:    true,
						Description: "The tag key-value pairs that the window applies to. Required when `scope` is `Tag`.",
						Validators: []validator.Set{
							setvalidator.SizeAtLeast(1),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"key": schema.StringAttribute{
									Required:    true,
									Description: "The key of the tag used to filter the target resources.",
								},
								"value": schema.StringAttribute{
									Required:    true,
									Description: "The value of the tag used to filter the target resources.",
								},
							},
						},
					},
				},
			},
			// The model promotes TargetResource.ResourceGroupId to a top-level
			// attribute so the resource-group dependency reference and the
			// parent-resource filter are addressable in configuration.
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the resource group that the window applies to. Required when `target_resource.scope` is `ResourceGroup`.",
			},
			"min_maintenance_interval": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The minimum interval between planned maintenance actions on the same instance, in hours. Valid values: `1` to `48`.",
				Validators: []validator.Int64{
					int64validator.Between(1, 48),
				},
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the plan maintenance window, in ISO 8601 UTC format `yyyy-MM-ddTHH:mm:ssZ`.",
			},
			"modified_time": schema.StringAttribute{
				Computed:    true,
				Description: "The last modification time of the plan maintenance window.",
			},
		},
	}
}

func (r *planMaintenanceWindowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := "CreatePlanMaintenanceWindow"
	request, err := planMaintenanceWindowWriteRequest(&plan, r.Meta().RegionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: validating plan", planMaintenanceWindowTypeName),
			err.Error(),
		)
		return
	}

	var response map[string]interface{}
	response, err = helper.RetryWithPolicy(ctx, planMaintenanceWindowTimeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreatePlanMaintenanceWindow", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Creating %s: calling CreatePlanMaintenanceWindow", planMaintenanceWindowTypeName).Error(),
		)
		return
	}

	windowId, _ := response["PlanWindowId"].(string)
	if windowId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing response", planMaintenanceWindowTypeName),
			fmt.Sprintf("CreatePlanMaintenanceWindow returned no PlanWindowId: %v", response),
		)
		return
	}

	object, err := NewService(r.Meta()).DescribePlanMaintenanceWindow(ctx, windowId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
	state := planMaintenanceWindowState(object)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *planMaintenanceWindowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).DescribePlanMaintenanceWindow(ctx, state.Id.ValueString())
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, planMaintenanceWindowState(object))...)
}

func (r *planMaintenanceWindowResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := "ModifyPlanMaintenanceWindow"
	request, err := planMaintenanceWindowWriteRequest(&plan, r.Meta().RegionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: validating plan", planMaintenanceWindowTypeName),
			err.Error(),
		)
		return
	}
	request["PlanWindowId"] = state.Id.ValueString()

	var response map[string]interface{}
	response, err = helper.RetryWithPolicy(ctx, planMaintenanceWindowTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling ModifyPlanMaintenanceWindow", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Updating %s: calling ModifyPlanMaintenanceWindow", planMaintenanceWindowTypeName).Error(),
		)
		return
	}

	object, err := NewService(r.Meta()).DescribePlanMaintenanceWindow(ctx, state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, planMaintenanceWindowState(object))...)
}

func (r *planMaintenanceWindowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := "DeletePlanMaintenanceWindow"
	request := map[string]interface{}{
		"PlanWindowId": state.Id.ValueString(),
		"RegionId":     r.Meta().RegionId,
	}

	response, err := helper.RetryWithPolicy(ctx, planMaintenanceWindowTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		// DescribePlanMaintenanceWindows reports a deleted window as an empty
		// list, so a not-found error here means the window is already gone.
		if errs.NotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeletePlanMaintenanceWindow", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Deleting %s: calling DeletePlanMaintenanceWindow", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
}

func (r *planMaintenanceWindowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// planMaintenanceWindowWriteRequest builds the CreatePlanMaintenanceWindow /
// ModifyPlanMaintenanceWindow request body. RegionId is SDK-routing only and
// comes from the provider region. TargetResource.ResourceGroupId carries the
// top-level resource_group_id attribute. Neither write API takes a ClientToken.
func planMaintenanceWindowWriteRequest(plan *planMaintenanceWindowResourceModel, regionId string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":                 regionId,
		"PlanWindowName":           plan.PlanWindowName.ValueString(),
		"Enable":                   plan.Enable.ValueBool(),
		"SupportMaintenanceAction": plan.SupportMaintenanceAction.ValueString(),
	}

	timePeriod := map[string]interface{}{}
	if plan.TimePeriod != nil {
		timePeriod["PeriodUnit"] = plan.TimePeriod.PeriodUnit.ValueString()
		rangeList := make([]interface{}, 0, len(plan.TimePeriod.RangeList))
		for _, item := range plan.TimePeriod.RangeList {
			rangeList = append(rangeList, map[string]interface{}{
				"StartTime": item.StartTime.ValueString(),
				"EndTime":   item.EndTime.ValueString(),
			})
		}
		timePeriod["RangeList"] = rangeList
	}
	request["TimePeriod"] = timePeriod

	targetResource := map[string]interface{}{}
	if plan.TargetResource != nil {
		targetResource["Scope"] = plan.TargetResource.Scope.ValueString()
		tags := make([]interface{}, 0, len(plan.TargetResource.Tags))
		for _, item := range plan.TargetResource.Tags {
			tags = append(tags, map[string]interface{}{
				"Key":   item.Key.ValueString(),
				"Value": item.Value.ValueString(),
			})
		}
		if len(tags) > 0 {
			targetResource["Tags"] = tags
		}
		// The write APIs document Tags as required when Scope is Tag.
		if plan.TargetResource.Scope.ValueString() == "Tag" && len(plan.TargetResource.Tags) == 0 {
			return nil, fmt.Errorf("target_resource.tags is required when target_resource.scope is Tag")
		}
		// The write APIs document ResourceGroupId as required when Scope is
		// ResourceGroup; it is carried by the top-level attribute.
		if plan.TargetResource.Scope.ValueString() == "ResourceGroup" && plan.ResourceGroupId.IsNull() {
			return nil, fmt.Errorf("resource_group_id is required when target_resource.scope is ResourceGroup")
		}
	}
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		targetResource["ResourceGroupId"] = plan.ResourceGroupId.ValueString()
	}
	request["TargetResource"] = targetResource

	if !plan.MinMaintenanceInterval.IsNull() && !plan.MinMaintenanceInterval.IsUnknown() {
		request["MinMaintenanceInterval"] = plan.MinMaintenanceInterval.ValueInt64()
	}

	return request, nil
}

// planMaintenanceWindowState maps a DescribePlanMaintenanceWindows item onto
// the resource model.
func planMaintenanceWindowState(object map[string]interface{}) planMaintenanceWindowResourceModel {
	str := func(key string) types.String {
		if v, ok := object[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	nestedStr := func(container map[string]interface{}, key string) types.String {
		if container == nil {
			return types.StringNull()
		}
		if v, ok := container[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	// The tea-rpc client decodes RPC numbers as json.Number, int or float64,
	// so every numeric encoding the transport produces must map back to Int64
	// or planned values would collapse to null ("inconsistent result after
	// apply").
	int64Val := func(key string) types.Int64 {
		switch v := object[key].(type) {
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
	// The response decodes Enable as a JSON boolean; some gateways answer with
	// a string, so both encodings map to types.Bool.
	boolVal := func(key string) types.Bool {
		switch v := object[key].(type) {
		case bool:
			return types.BoolValue(v)
		case string:
			if b, err := strconv.ParseBool(v); err == nil {
				return types.BoolValue(b)
			}
		}
		return types.BoolNull()
	}

	timePeriod := (*planMaintenanceWindowTimePeriodModel)(nil)
	if tp, ok := object["TimePeriod"].(map[string]interface{}); ok {
		timePeriod = &planMaintenanceWindowTimePeriodModel{
			PeriodUnit: nestedStr(tp, "PeriodUnit"),
		}
		if ranges, ok := tp["RangeList"].([]interface{}); ok {
			rangeList := make([]planMaintenanceWindowRangeModel, 0, len(ranges))
			for _, raw := range ranges {
				item, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				rangeList = append(rangeList, planMaintenanceWindowRangeModel{
					StartTime: nestedStr(item, "StartTime"),
					EndTime:   nestedStr(item, "EndTime"),
				})
			}
			if len(rangeList) > 0 {
				timePeriod.RangeList = rangeList
			}
		}
	}

	targetResource := (*planMaintenanceWindowTargetResourceModel)(nil)
	resourceGroupId := types.StringNull()
	if tr, ok := object["TargetResource"].(map[string]interface{}); ok {
		targetResource = &planMaintenanceWindowTargetResourceModel{
			Scope: nestedStr(tr, "Scope"),
		}
		if tags, ok := tr["Tags"].([]interface{}); ok {
			tagList := make([]planMaintenanceWindowTagModel, 0, len(tags))
			for _, raw := range tags {
				item, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				tagList = append(tagList, planMaintenanceWindowTagModel{
					Key:   nestedStr(item, "Key"),
					Value: nestedStr(item, "Value"),
				})
			}
			if len(tagList) > 0 {
				targetResource.Tags = tagList
			}
		}
		resourceGroupId = nestedStr(tr, "ResourceGroupId")
	}

	return planMaintenanceWindowResourceModel{
		Id:                       str("PlanWindowId"),
		PlanWindowId:             str("PlanWindowId"),
		PlanWindowName:           str("PlanWindowName"),
		Enable:                   boolVal("Enable"),
		SupportMaintenanceAction: str("SupportMaintenanceAction"),
		TimePeriod:               timePeriod,
		TargetResource:           targetResource,
		ResourceGroupId:          resourceGroupId,
		MinMaintenanceInterval:   int64Val("MinMaintenanceInterval"),
		CreateTime:               str("CreateTime"),
		ModifiedTime:             str("ModifiedTime"),
	}
}
