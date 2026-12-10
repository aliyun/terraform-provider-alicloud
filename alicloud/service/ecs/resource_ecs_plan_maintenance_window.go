package ecs

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	resourceTimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const planMaintenanceWindowTypeName = "alicloud_ecs_plan_maintenance_window"

// planMaintenanceWindowTimeout is the default Create, Update and Delete operation budget.
const planMaintenanceWindowTimeout = 5 * time.Minute

// The provider serves protocol 5 through the tf5muxserver, which cannot carry
// nested attributes. time_period is modelled as a one-element ListAttribute of
// ObjectType (both of its fields are required), and the target-resource filter
// (scope, tags, resource_group_id) is flattened to top-level attributes so its
// optional parts need not be supplied together. State paths stay flat
// (time_period.0.range_list.0.start_time).
var planMaintenanceWindowRangeAttrTypes = map[string]attr.Type{
	"start_time": types.StringType,
	"end_time":   types.StringType,
}

var planMaintenanceWindowRangeType = types.ObjectType{AttrTypes: planMaintenanceWindowRangeAttrTypes}

var planMaintenanceWindowTimePeriodAttrTypes = map[string]attr.Type{
	"period_unit": types.StringType,
	"range_list":  types.ListType{ElemType: planMaintenanceWindowRangeType},
}

var planMaintenanceWindowTimePeriodType = types.ObjectType{AttrTypes: planMaintenanceWindowTimePeriodAttrTypes}

var planMaintenanceWindowTagAttrTypes = map[string]attr.Type{
	"key":   types.StringType,
	"value": types.StringType,
}

var planMaintenanceWindowTagType = types.ObjectType{AttrTypes: planMaintenanceWindowTagAttrTypes}

var (
	_ resource.Resource                     = &planMaintenanceWindowResource{}
	_ resource.ResourceWithImportState      = &planMaintenanceWindowResource{}
	_ resource.ResourceWithConfigValidators = &planMaintenanceWindowResource{}
)

func NewPlanMaintenanceWindowResource() resource.Resource {
	return &planMaintenanceWindowResource{}
}

type planMaintenanceWindowResource struct {
	fwadapt.ResourceBase
}

type planMaintenanceWindowResourceModel struct {
	Id                       types.String           `tfsdk:"id"`
	PlanWindowId             types.String           `tfsdk:"plan_window_id"`
	PlanWindowName           types.String           `tfsdk:"plan_window_name"`
	Enable                   types.Bool             `tfsdk:"enable"`
	SupportMaintenanceAction types.String           `tfsdk:"support_maintenance_action"`
	TimePeriod               types.List             `tfsdk:"time_period"`
	Scope                    types.String           `tfsdk:"scope"`
	Tags                     types.Set              `tfsdk:"tags"`
	ResourceGroupId          types.String           `tfsdk:"resource_group_id"`
	MinMaintenanceInterval   types.Int64            `tfsdk:"min_maintenance_interval"`
	CreateTime               types.String           `tfsdk:"create_time"`
	ModifiedTime             types.String           `tfsdk:"modified_time"`
	Timeouts                 resourceTimeouts.Value `tfsdk:"timeouts"`
}

func (r *planMaintenanceWindowResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = planMaintenanceWindowTypeName
}

func (r *planMaintenanceWindowResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{planMaintenanceWindowTargetConfigValidator{}}
}

// planMaintenanceWindowTargetConfigValidator enforces the two cross-field
// contracts the API documents but the per-attribute schema cannot express:
// each window targets exactly one resource type (scope), and the minimum
// maintenance interval is only valid for Reboot/Redeploy, not PerformanceImpact.
type planMaintenanceWindowTargetConfigValidator struct{}

func (v planMaintenanceWindowTargetConfigValidator) Description(context.Context) string {
	return "Each window targets exactly one resource type (scope), and min_maintenance_interval is not supported for PerformanceImpact."
}

func (v planMaintenanceWindowTargetConfigValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v planMaintenanceWindowTargetConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var scope, resourceGroupId, action types.String
	var tags types.Set
	var minInterval types.Int64
	for _, item := range []struct {
		path   path.Path
		target interface{}
	}{
		{path: path.Root("scope"), target: &scope},
		{path: path.Root("tags"), target: &tags},
		{path: path.Root("resource_group_id"), target: &resourceGroupId},
		{path: path.Root("support_maintenance_action"), target: &action},
		{path: path.Root("min_maintenance_interval"), target: &minInterval},
	} {
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, item.path, item.target)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	tagsUnknown := tags.IsUnknown()
	resourceGroupUnknown := resourceGroupId.IsUnknown()
	tagsConfigured := !tags.IsNull() && !tagsUnknown
	resourceGroupConfigured := !resourceGroupId.IsNull() && !resourceGroupUnknown
	hasTags := tagsConfigured && planMaintenanceWindowHasValidTag(tags)
	hasResourceGroup := resourceGroupConfigured && resourceGroupId.ValueString() != ""

	if !scope.IsNull() && !scope.IsUnknown() {
		switch scope.ValueString() {
		case "All":
			if tagsConfigured {
				resp.Diagnostics.AddAttributeError(path.Root("tags"), "Invalid target resource scope",
					"When scope is \"All\", tags must not be set. Only one target type may be configured per window.")
			}
			if resourceGroupConfigured {
				resp.Diagnostics.AddAttributeError(path.Root("resource_group_id"), "Invalid target resource scope",
					"When scope is \"All\", resource_group_id must not be set. Only one target type may be configured per window.")
			}
		case "Tag":
			if !hasTags && !tagsUnknown {
				resp.Diagnostics.AddAttributeError(path.Root("tags"), "Missing target resource tags",
					"When scope is \"Tag\", tags must contain at least one key-value pair.")
			}
			if resourceGroupConfigured {
				resp.Diagnostics.AddAttributeError(path.Root("resource_group_id"), "Invalid target resource scope",
					"When scope is \"Tag\", resource_group_id must not be set. Only one target type may be configured per window.")
			}
		case "ResourceGroup":
			if !hasResourceGroup && !resourceGroupUnknown {
				resp.Diagnostics.AddAttributeError(path.Root("resource_group_id"), "Missing resource group id",
					"When scope is \"ResourceGroup\", resource_group_id is required.")
			}
			if tagsConfigured {
				resp.Diagnostics.AddAttributeError(path.Root("tags"), "Invalid target resource scope",
					"When scope is \"ResourceGroup\", tags must not be set. Only one target type may be configured per window.")
			}
		}
	}

	if !action.IsNull() && !action.IsUnknown() && action.ValueString() == "PerformanceImpact" &&
		!minInterval.IsNull() && !minInterval.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("min_maintenance_interval"), "Unsupported maintenance interval",
			"min_maintenance_interval is only supported when support_maintenance_action is \"Reboot\" or \"Redeploy\", not \"PerformanceImpact\".")
	}
}

func planMaintenanceWindowHasValidTag(tags types.Set) bool {
	for _, raw := range tags.Elements() {
		item, ok := raw.(types.Object)
		if ok && !item.IsNull() && !item.IsUnknown() {
			return true
		}
	}
	return false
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
				Description: "The name of the plan maintenance window. It must be 2 to 200 characters long and may contain Unicode letters and digits, plus the half-width colon (`:`), underscore (`_`), period (`.`) and hyphen (`-`).",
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
			"time_period": schema.ListAttribute{
				Required:    true,
				ElementType: planMaintenanceWindowTimePeriodType,
				Description: "A one-element list holding the period and time ranges of the plan maintenance window. Time values are in UTC. Each element has `period_unit` and a `range_list`.",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
			},
			"scope": schema.StringAttribute{
				Required:    true,
				Description: "The scope of the target resources. Valid values: `All`, `Tag`, `ResourceGroup`. Exactly one target type is allowed per window: `Tag` requires `tags` and forbids `resource_group_id`, `ResourceGroup` requires `resource_group_id` and forbids `tags`, and `All` forbids both.",
				Validators: []validator.String{
					stringvalidator.OneOf("All", "Tag", "ResourceGroup"),
				},
			},
			"tags": schema.SetAttribute{
				Optional:    true,
				ElementType: planMaintenanceWindowTagType,
				Description: "The tag key-value pairs that the window applies to. Required when `scope` is `Tag`. See [`tags`](#tags) below.",
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the resource group that the window applies to. Required when `scope` is `ResourceGroup`.",
			},
			"min_maintenance_interval": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The minimum lead time, in hours, from publication of a matching planned-maintenance event to its planned execution on instances matched by the window. Valid values: `1` to `48`; the default is `1`. It is only supported when `support_maintenance_action` is `Reboot` or `Redeploy`, not `PerformanceImpact`.",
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
		Blocks: map[string]schema.Block{
			"timeouts": resourceTimeouts.Block(ctx, resourceTimeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *planMaintenanceWindowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, planMaintenanceWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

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
	response, err = helper.RetryWithPolicy(operationCtx, planMaintenanceWindowRemainingTimeout(operationCtx, operationTimeout), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := operationCtx.Err(); err != nil {
			return nil, err
		}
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

	// Persist the window identity before the fallible readback so that a
	// readback failure still leaves a tracked resource instead of an orphan.
	// Computed values must be known nulls in this early state; returning unknown
	// values with a failed Apply can prevent Core from persisting the identity.
	planned := plan
	planned.Id = types.StringValue(windowId)
	planned.PlanWindowId = types.StringValue(windowId)
	planned.CreateTime = types.StringNull()
	planned.ModifiedTime = types.StringNull()
	if planned.MinMaintenanceInterval.IsUnknown() {
		planned.MinMaintenanceInterval = types.Int64Null()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &planned)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).WaitForPlanMaintenanceWindow(operationCtx, windowId, operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
	state, err := planMaintenanceWindowState(object)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: decoding DescribePlanMaintenanceWindows response", planMaintenanceWindowTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, planMaintenanceWindowPreserveOptional(state, plan))...)
}

func (r *planMaintenanceWindowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, planMaintenanceWindowReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	object, err := NewService(r.Meta()).DescribePlanMaintenanceWindowWithTimeout(operationCtx, state.Id.ValueString(), operationTimeout)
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
	newState, err := planMaintenanceWindowState(object)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: decoding DescribePlanMaintenanceWindows response", planMaintenanceWindowTypeName),
			err.Error(),
		)
		return
	}
	// On import the prior state holds only the ID (plan_window_name is null), so
	// every attribute is read from the API; for a managed refresh, keep Optional
	// attributes that the configuration left unset to avoid server-default drift.
	newState.Timeouts = state.Timeouts
	if !state.PlanWindowName.IsNull() {
		newState = planMaintenanceWindowPreserveOptional(newState, state)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *planMaintenanceWindowResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, planMaintenanceWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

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
	response, err = helper.RetryWithPolicy(operationCtx, planMaintenanceWindowRemainingTimeout(operationCtx, operationTimeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := operationCtx.Err(); err != nil {
			return nil, err
		}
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

	object, err := NewService(r.Meta()).WaitForPlanMaintenanceWindowUpdate(operationCtx, state.Id.ValueString(), planMaintenanceWindowUpdateMatcher(&plan), operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribePlanMaintenanceWindows", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
	newState, err := planMaintenanceWindowState(object)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: decoding DescribePlanMaintenanceWindows response", planMaintenanceWindowTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, planMaintenanceWindowPreserveOptional(newState, plan))...)
}

func (r *planMaintenanceWindowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state planMaintenanceWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, planMaintenanceWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "DeletePlanMaintenanceWindow"
	request := map[string]interface{}{
		"PlanWindowId": state.Id.ValueString(),
		"RegionId":     r.Meta().RegionId,
	}

	response, err := helper.RetryWithPolicy(operationCtx, planMaintenanceWindowRemainingTimeout(operationCtx, operationTimeout), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := operationCtx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RpcPost("Ecs", "2014-05-26", action, nil, request, false)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		// DeletePlanMaintenanceWindow documents no not-found error code. Treat a
		// delete error as "already gone" only when Describe confirms absence;
		// otherwise keep the error.
		if !errs.NotFoundError(err) {
			if _, descErr := NewService(r.Meta()).DescribePlanMaintenanceWindowWithTimeout(operationCtx, state.Id.ValueString(), planMaintenanceWindowRemainingTimeout(operationCtx, operationTimeout)); descErr == nil || !errs.NotFoundError(descErr) {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Deleting %s: calling DeletePlanMaintenanceWindow", planMaintenanceWindowTypeName),
					errs.WrapErrorf(err, "Deleting %s: calling DeletePlanMaintenanceWindow", planMaintenanceWindowTypeName).Error(),
				)
				return
			}
		}
	}

	// Confirm the window is gone so a following refresh or destroy does not
	// still observe it; Describe can lag behind DeletePlanMaintenanceWindow.
	if waitErr := NewService(r.Meta()).WaitForPlanMaintenanceWindowDeletion(operationCtx, state.Id.ValueString(), operationTimeout); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for removal", planMaintenanceWindowTypeName),
			errs.WrapErrorf(waitErr, "Deleting %s: waiting for removal", planMaintenanceWindowTypeName).Error(),
		)
		return
	}
}

func (r *planMaintenanceWindowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// planMaintenanceWindowWriteRequest builds the CreatePlanMaintenanceWindow /
// ModifyPlanMaintenanceWindow request body. RegionId is SDK-routing only and
// comes from the provider region. The flattened scope/tags/resource_group_id
// attributes are grouped into the API TargetResource object. Neither write API
// takes a ClientToken.
func planMaintenanceWindowWriteRequest(plan *planMaintenanceWindowResourceModel, regionId string) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":                 regionId,
		"PlanWindowName":           plan.PlanWindowName.ValueString(),
		"Enable":                   plan.Enable.ValueBool(),
		"SupportMaintenanceAction": plan.SupportMaintenanceAction.ValueString(),
	}

	timePeriod, err := planMaintenanceWindowTimePeriodFromList(plan.TimePeriod)
	if err != nil {
		return nil, err
	}
	timePeriodJson, err := json.Marshal(timePeriod)
	if err != nil {
		return nil, fmt.Errorf("encoding TimePeriod: %v", err)
	}
	request["TimePeriod"] = string(timePeriodJson)

	targetResource, err := planMaintenanceWindowTargetResource(plan)
	if err != nil {
		return nil, err
	}
	targetResourceJson, err := json.Marshal(targetResource)
	if err != nil {
		return nil, fmt.Errorf("encoding TargetResource: %v", err)
	}
	request["TargetResource"] = string(targetResourceJson)

	// The minimum interval only applies to Reboot/Redeploy. Sending the documented
	// default when configuration removes the value also resets a prior Modify value;
	// omitting the parameter would leave the previous server value unchanged.
	if plan.SupportMaintenanceAction.ValueString() != "PerformanceImpact" {
		minInterval := int64(1)
		if !plan.MinMaintenanceInterval.IsNull() && !plan.MinMaintenanceInterval.IsUnknown() &&
			plan.MinMaintenanceInterval.ValueInt64() >= 1 {
			minInterval = plan.MinMaintenanceInterval.ValueInt64()
		}
		request["MinMaintenanceInterval"] = minInterval
	}

	return request, nil
}

func planMaintenanceWindowTimePeriodFromList(list types.List) (map[string]interface{}, error) {
	if list.IsNull() || list.IsUnknown() || len(list.Elements()) == 0 {
		return nil, fmt.Errorf("time_period is required")
	}
	obj, ok := list.Elements()[0].(types.Object)
	if !ok || obj.IsNull() {
		return nil, fmt.Errorf("time_period is required")
	}
	attrs := obj.Attributes()

	periodUnit, _ := attrs["period_unit"].(types.String)
	unit := periodUnit.ValueString()
	if periodUnit.IsNull() || periodUnit.IsUnknown() || unit == "" {
		return nil, fmt.Errorf("time_period.0.period_unit is required")
	}
	if unit != "Daily" && unit != "Weekly" {
		return nil, fmt.Errorf("time_period.0.period_unit must be one of Daily, Weekly")
	}

	rangeList, _ := attrs["range_list"].(types.List)
	if rangeList.IsNull() || rangeList.IsUnknown() || len(rangeList.Elements()) == 0 {
		return nil, fmt.Errorf("time_period.0.range_list is required")
	}
	ranges := make([]interface{}, 0, len(rangeList.Elements()))
	for _, raw := range rangeList.Elements() {
		item, ok := raw.(types.Object)
		if !ok || item.IsNull() {
			continue
		}
		rangeAttrs := item.Attributes()
		startTime, _ := rangeAttrs["start_time"].(types.String)
		endTime, _ := rangeAttrs["end_time"].(types.String)
		ranges = append(ranges, map[string]interface{}{
			"StartTime": startTime.ValueString(),
			"EndTime":   endTime.ValueString(),
		})
	}
	if len(ranges) == 0 {
		return nil, fmt.Errorf("time_period.0.range_list is required")
	}
	return map[string]interface{}{
		"PeriodUnit": unit,
		"RangeList":  ranges,
	}, nil
}

// planMaintenanceWindowTargetResource builds the TargetResource object for exactly
// one target type. Only the field belonging to the chosen scope is sent: All sends
// neither tags nor a resource group, Tag sends only tags, ResourceGroup sends only
// resource_group_id. This mirrors the product contract that a window targets one
// resource type, so an inconsistent config can never leak an extra field.
func planMaintenanceWindowTargetResource(plan *planMaintenanceWindowResourceModel) (map[string]interface{}, error) {
	scope := plan.Scope.ValueString()
	target := map[string]interface{}{"Scope": scope}

	tagsConfigured := !plan.Tags.IsNull() && !plan.Tags.IsUnknown()
	resourceGroupConfigured := !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown()
	hasResourceGroup := resourceGroupConfigured && plan.ResourceGroupId.ValueString() != ""

	switch scope {
	case "All":
		if tagsConfigured || resourceGroupConfigured {
			return nil, fmt.Errorf("when scope is All, tags and resource_group_id must not be set")
		}
	case "Tag":
		tags := make([]interface{}, 0)
		if tagsConfigured {
			for _, raw := range plan.Tags.Elements() {
				item, ok := raw.(types.Object)
				if !ok || item.IsNull() || item.IsUnknown() {
					continue
				}
				tagAttrs := item.Attributes()
				key, _ := tagAttrs["key"].(types.String)
				value, _ := tagAttrs["value"].(types.String)
				tags = append(tags, map[string]interface{}{
					"Key":   key.ValueString(),
					"Value": value.ValueString(),
				})
			}
		}
		if len(tags) == 0 {
			return nil, fmt.Errorf("tags is required when scope is Tag")
		}
		if resourceGroupConfigured {
			return nil, fmt.Errorf("resource_group_id must not be set when scope is Tag")
		}
		target["Tags"] = tags
	case "ResourceGroup":
		if !hasResourceGroup {
			return nil, fmt.Errorf("resource_group_id is required when scope is ResourceGroup")
		}
		if tagsConfigured {
			return nil, fmt.Errorf("tags must not be set when scope is ResourceGroup")
		}
		target["ResourceGroupId"] = plan.ResourceGroupId.ValueString()
	default:
		return nil, fmt.Errorf("scope must be one of All, Tag, ResourceGroup")
	}
	return target, nil
}

// planMaintenanceWindowAsMap accepts either an already-decoded object or a JSON
// string, because style=json response fields may arrive as either encoding.
func planMaintenanceWindowAsMap(v interface{}) (map[string]interface{}, bool) {
	switch typed := v.(type) {
	case map[string]interface{}:
		return typed, true
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil, false
		}
		var decoded map[string]interface{}
		if err := json.Unmarshal([]byte(typed), &decoded); err == nil {
			return decoded, true
		}
	}
	return nil, false
}

func planMaintenanceWindowAsSlice(v interface{}) ([]interface{}, bool) {
	switch typed := v.(type) {
	case []interface{}:
		return typed, true
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil, false
		}
		var decoded []interface{}
		if err := json.Unmarshal([]byte(typed), &decoded); err == nil {
			return decoded, true
		}
	}
	return nil, false
}

// planMaintenanceWindowUpdateMatcher reports whether a Describe item already
// reflects every field the update wrote, so the readback waits out the eventual
// consistency between ModifyPlanMaintenanceWindow and DescribePlanMaintenanceWindows
// for all mutable fields, not just a subset.
func planMaintenanceWindowUpdateMatcher(plan *planMaintenanceWindowResourceModel) func(map[string]interface{}) (bool, error) {
	wantName := plan.PlanWindowName.ValueString()
	wantEnable := plan.Enable.ValueBool()
	wantAction := plan.SupportMaintenanceAction.ValueString()
	wantScope := plan.Scope.ValueString()

	wantPeriodUnit := ""
	wantRanges := make([][2]string, 0)
	if elements := plan.TimePeriod.Elements(); len(elements) > 0 {
		if object, ok := elements[0].(types.Object); ok {
			attributes := object.Attributes()
			if periodUnit, ok := attributes["period_unit"].(types.String); ok {
				wantPeriodUnit = periodUnit.ValueString()
			}
			if rangeList, ok := attributes["range_list"].(types.List); ok {
				for _, raw := range rangeList.Elements() {
					item, ok := raw.(types.Object)
					if !ok {
						continue
					}
					attrs := item.Attributes()
					start, _ := attrs["start_time"].(types.String)
					end, _ := attrs["end_time"].(types.String)
					wantRanges = append(wantRanges, [2]string{start.ValueString(), end.ValueString()})
				}
			}
		}
	}

	wantMin := int64(1)
	if !plan.MinMaintenanceInterval.IsNull() && !plan.MinMaintenanceInterval.IsUnknown() &&
		plan.MinMaintenanceInterval.ValueInt64() >= 1 {
		wantMin = plan.MinMaintenanceInterval.ValueInt64()
	}
	hasResourceGroup := !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown()
	wantResourceGroup := plan.ResourceGroupId.ValueString()
	hasTags := !plan.Tags.IsNull() && !plan.Tags.IsUnknown()
	wantTags := make([]string, 0)
	if hasTags {
		for _, raw := range plan.Tags.Elements() {
			item, ok := raw.(types.Object)
			if !ok {
				continue
			}
			attrs := item.Attributes()
			key, _ := attrs["key"].(types.String)
			value, _ := attrs["value"].(types.String)
			wantTags = append(wantTags, key.ValueString()+"="+value.ValueString())
		}
		sort.Strings(wantTags)
	}

	return func(object map[string]interface{}) (bool, error) {
		if planMaintenanceWindowsString(object, "PlanWindowName") != wantName {
			return false, nil
		}
		enabled, err := ecsDecodeBoolMember(object, "Enable")
		if err != nil {
			return false, err
		}
		if enabled.IsNull() || enabled.ValueBool() != wantEnable {
			return false, nil
		}
		if planMaintenanceWindowsString(object, "SupportMaintenanceAction") != wantAction {
			return false, nil
		}
		timePeriod, ok := planMaintenanceWindowAsMap(object["TimePeriod"])
		if !ok {
			return false, nil
		}
		if periodUnit, _ := timePeriod["PeriodUnit"].(string); periodUnit != wantPeriodUnit {
			return false, nil
		}
		ranges, _ := planMaintenanceWindowAsSlice(timePeriod["RangeList"])
		if len(ranges) != len(wantRanges) {
			return false, nil
		}
		for index, raw := range ranges {
			item, ok := raw.(map[string]interface{})
			if !ok {
				return false, nil
			}
			start, _ := item["StartTime"].(string)
			end, _ := item["EndTime"].(string)
			if start != wantRanges[index][0] || end != wantRanges[index][1] {
				return false, nil
			}
		}
		if wantAction != "PerformanceImpact" {
			got, err := ecsDecodeInt64Member(object, "MinMaintenanceInterval", "MinMaintenanceInterval")
			if err != nil {
				return false, err
			}
			if got.IsNull() || got.ValueInt64() != wantMin {
				return false, nil
			}
		}
		target, ok := planMaintenanceWindowAsMap(object["TargetResource"])
		if !ok {
			return false, nil
		}
		if scope, _ := target["Scope"].(string); scope != wantScope {
			return false, nil
		}
		if hasResourceGroup {
			if resourceGroup, _ := target["ResourceGroupId"].(string); resourceGroup != wantResourceGroup {
				return false, nil
			}
		}
		if hasTags {
			gotTags := make([]string, 0)
			if tagSlice, ok := planMaintenanceWindowAsSlice(target["Tags"]); ok {
				for _, raw := range tagSlice {
					item, ok := raw.(map[string]interface{})
					if !ok {
						continue
					}
					key, _ := item["Key"].(string)
					value, _ := item["Value"].(string)
					gotTags = append(gotTags, key+"="+value)
				}
			}
			sort.Strings(gotTags)
			if strings.Join(gotTags, ",") != strings.Join(wantTags, ",") {
				return false, nil
			}
		}
		return true, nil
	}
}

// planMaintenanceWindowPreserveOptional keeps an Optional non-Computed
// attribute null when the configuration (or prior state) left it unset, so a
// server-side default does not create persistent drift.
func planMaintenanceWindowPreserveOptional(state planMaintenanceWindowResourceModel, preserve planMaintenanceWindowResourceModel) planMaintenanceWindowResourceModel {
	state.Timeouts = preserve.Timeouts
	if preserve.ResourceGroupId.IsNull() || preserve.ResourceGroupId.IsUnknown() {
		state.ResourceGroupId = types.StringNull()
	}
	if preserve.Tags.IsNull() || preserve.Tags.IsUnknown() {
		state.Tags = types.SetNull(planMaintenanceWindowTagType)
	}
	return state
}

// planMaintenanceWindowState maps a DescribePlanMaintenanceWindows item onto
// the resource model.
func planMaintenanceWindowState(object map[string]interface{}) (planMaintenanceWindowResourceModel, error) {
	str := func(key string) types.String {
		if v, ok := object[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	enable, err := ecsDecodeBoolMember(object, "Enable")
	if err != nil {
		return planMaintenanceWindowResourceModel{}, fmt.Errorf("decoding plan maintenance window response: %w", err)
	}
	minMaintenanceInterval, err := ecsDecodeInt64Member(object, "MinMaintenanceInterval", "MinMaintenanceInterval")
	if err != nil {
		return planMaintenanceWindowResourceModel{}, fmt.Errorf("decoding plan maintenance window response: %w", err)
	}

	timePeriod := types.ListNull(planMaintenanceWindowTimePeriodType)
	if tp, ok := planMaintenanceWindowAsMap(object["TimePeriod"]); ok {
		periodUnit := ""
		if v, ok := tp["PeriodUnit"].(string); ok {
			periodUnit = v
		}
		rangeValues := make([]attr.Value, 0)
		if ranges, ok := planMaintenanceWindowAsSlice(tp["RangeList"]); ok {
			for _, raw := range ranges {
				item, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				startTime, endTime := "", ""
				if v, ok := item["StartTime"].(string); ok {
					startTime = v
				}
				if v, ok := item["EndTime"].(string); ok {
					endTime = v
				}
				rangeValues = append(rangeValues, types.ObjectValueMust(planMaintenanceWindowRangeAttrTypes, map[string]attr.Value{
					"start_time": types.StringValue(startTime),
					"end_time":   types.StringValue(endTime),
				}))
			}
		}
		timePeriodValue := types.ObjectValueMust(planMaintenanceWindowTimePeriodAttrTypes, map[string]attr.Value{
			"period_unit": types.StringValue(periodUnit),
			"range_list":  types.ListValueMust(planMaintenanceWindowRangeType, rangeValues),
		})
		timePeriod = types.ListValueMust(planMaintenanceWindowTimePeriodType, []attr.Value{timePeriodValue})
	}

	scope := types.StringNull()
	tags := types.SetNull(planMaintenanceWindowTagType)
	resourceGroupId := types.StringNull()
	if tr, ok := planMaintenanceWindowAsMap(object["TargetResource"]); ok {
		if v, ok := tr["Scope"].(string); ok && v != "" {
			scope = types.StringValue(v)
		}
		tagValues := make([]attr.Value, 0)
		if trTags, ok := planMaintenanceWindowAsSlice(tr["Tags"]); ok {
			for _, raw := range trTags {
				item, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				key, value := "", ""
				if v, ok := item["Key"].(string); ok {
					key = v
				}
				if v, ok := item["Value"].(string); ok {
					value = v
				}
				tagValues = append(tagValues, types.ObjectValueMust(planMaintenanceWindowTagAttrTypes, map[string]attr.Value{
					"key":   types.StringValue(key),
					"value": types.StringValue(value),
				}))
			}
		}
		if len(tagValues) > 0 {
			tags = types.SetValueMust(planMaintenanceWindowTagType, tagValues)
		}
		if v, ok := tr["ResourceGroupId"].(string); ok && v != "" {
			resourceGroupId = types.StringValue(v)
		}
	}

	model := planMaintenanceWindowResourceModel{
		Id:                       str("PlanWindowId"),
		PlanWindowId:             str("PlanWindowId"),
		PlanWindowName:           str("PlanWindowName"),
		Enable:                   enable,
		SupportMaintenanceAction: str("SupportMaintenanceAction"),
		TimePeriod:               timePeriod,
		Scope:                    scope,
		Tags:                     tags,
		ResourceGroupId:          resourceGroupId,
		MinMaintenanceInterval:   minMaintenanceInterval,
		CreateTime:               str("CreateTime"),
		ModifiedTime:             str("ModifiedTime"),
	}
	// The minimum interval does not apply to PerformanceImpact; Describe still
	// reports the server default (1) for such windows, so it must not be surfaced
	// as a configured value or every import of a PerformanceImpact window would
	// generate a min_maintenance_interval that the config validator rejects.
	if model.SupportMaintenanceAction.ValueString() == "PerformanceImpact" {
		model.MinMaintenanceInterval = types.Int64Null()
	}
	return model, nil
}
