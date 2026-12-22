package ebs

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const diskPoolTypeName = "alicloud_diskpool"

var (
	_ resource.Resource                = &diskPoolResource{}
	_ resource.ResourceWithImportState = &diskPoolResource{}
	_ resource.ResourceWithModifyPlan  = &diskPoolResource{}
)

func NewDiskPoolResource() resource.Resource {
	return &diskPoolResource{}
}

type diskPoolResource struct {
	fwadapt.ResourceBase
}

type diskPoolResourceModel struct {
	Id                         types.String   `tfsdk:"id"`
	Timeouts                   timeouts.Value `tfsdk:"timeouts"`
	DiskPoolId                 types.String   `tfsdk:"disk_pool_id"`
	RegionId                   types.String   `tfsdk:"region_id"`
	ZoneId                     types.String   `tfsdk:"zone_id"`
	CapacityGb                 types.Int64    `tfsdk:"capacity_gb"`
	Type                       types.String   `tfsdk:"type"`
	DiskPoolName               types.String   `tfsdk:"disk_pool_name"`
	EnableAutoExpand           types.Bool     `tfsdk:"enable_auto_expand"`
	ExpandTargetThreshold      types.Float64  `tfsdk:"expand_target_threshold"`
	ExpandTriggerFreeThreshold types.Float64  `tfsdk:"expand_trigger_free_threshold"`
	Status                     types.String   `tfsdk:"status"`
}

func (r *diskPoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = diskPoolTypeName
}

func (r *diskPoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Agentic DiskPool resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the DiskPool. Same as `disk_pool_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"disk_pool_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the DiskPool, for example `dp-cn-r5gejruiexazzyn4`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"region_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The region ID of the DiskPool. It must match the region configured on the provider; a mismatch is rejected because the requests are signed and routed for the provider region. If not set, the region configured on the provider is used.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"zone_id": schema.StringAttribute{
				Required:    true,
				Description: "The zone ID of the DiskPool. It cannot be changed after creation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"capacity_gb": schema.Int64Attribute{
				Required:    true,
				Description: "The capacity of the DiskPool in GB.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "The type of the DiskPool. Valid value: `Standard`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Standard"),
				},
			},
			"disk_pool_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the DiskPool. It is accepted only at creation and cannot be changed in place.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^([^\x00-\xff]|[\w.,;/@\n-])+$`), "must only contain Chinese characters, letters, digits and the characters `_ . , ; / @ -`"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"enable_auto_expand": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether automatic capacity expansion is enabled. It is accepted only at creation and cannot be changed in place.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"expand_target_threshold": schema.Float64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The target usage threshold used by automatic capacity expansion. It is accepted only at creation and cannot be changed in place. The value is read back from the AutoResizePolicy of the DiskPool because the GetDiskPool API does not return it as a top-level field.",
				PlanModifiers: []planmodifier.Float64{
					float64planmodifier.RequiresReplace(),
					float64planmodifier.UseStateForUnknown(),
				},
			},
			"expand_trigger_free_threshold": schema.Float64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The free-space threshold that triggers automatic capacity expansion. It is accepted only at creation and cannot be changed in place. The value is read back from the AutoResizePolicy of the DiskPool because the GetDiskPool API does not return it as a top-level field.",
				PlanModifiers: []planmodifier.Float64{
					float64planmodifier.RequiresReplace(),
					float64planmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the DiskPool. Valid values: `Creating`, `Running` and `Deleting`.",
			},
		},
	}
}

// ModifyPlan rejects a region_id that differs from the provider region: the
// DiskPool requests are sent through RpcPostWithContext, whose endpoint
// resolution and V4 signing scope are derived from the provider region, so a
// divergent region_id would only place a different RegionId in the request
// body while the request itself is still signed and routed for the provider
// region. Pointing the provider, or the provider alias applied to this
// resource, at the DiskPool's region is the supported way to manage another
// region (QA V-02).
func (r *diskPoolResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.Meta() == nil {
		return
	}
	var plan diskPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || plan.RegionId.IsNull() || plan.RegionId.IsUnknown() {
		return
	}
	if region := plan.RegionId.ValueString(); region != "" && region != r.Meta().RegionId {
		resp.Diagnostics.AddAttributeError(
			path.Root("region_id"),
			"Region must match the provider region",
			diskPoolRegionMismatchMessage(region, r.Meta().RegionId),
		)
	}
}

func (r *diskPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan diskPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 30*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		// The apply failed before any resource exists, so the pre-populated
		// plan state (whose unconfigured Computed attributes are unknown) is
		// dropped instead of persisted: Terraform rejects a state containing
		// unknown values and that error would mask the real failure (AI review
		// 269439784).
		resp.State.RemoveResource(ctx)
		return
	}

	if configured := diskPoolStringValue(plan.RegionId); configured != "" && configured != r.Meta().RegionId {
		resp.State.RemoveResource(ctx)
		resp.Diagnostics.AddAttributeError(
			path.Root("region_id"),
			fmt.Sprintf("Creating %s: region must match the provider region", diskPoolTypeName),
			diskPoolRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}
	regionId := diskPoolRegion(plan.RegionId, r.Meta().RegionId)
	// The CreateDiskPool API marks Tag and ResourceGroupId as not supported
	// in its parameter metadata, and the live GetDiskPool never echoes them,
	// so neither attribute exists on the resource (QA V-03, real-cloud
	// contract capture).
	request := map[string]interface{}{
		"RegionId":    regionId,
		"ZoneId":      plan.ZoneId.ValueString(),
		"CapacityGb":  plan.CapacityGb.ValueInt64(),
		"Type":        plan.Type.ValueString(),
		"ClientToken": helper.BuildClientToken("CreateDiskPool"),
	}
	if !plan.DiskPoolName.IsNull() && !plan.DiskPoolName.IsUnknown() {
		request["DiskPoolName"] = plan.DiskPoolName.ValueString()
	}
	if !plan.EnableAutoExpand.IsNull() && !plan.EnableAutoExpand.IsUnknown() {
		request["EnableAutoExpand"] = plan.EnableAutoExpand.ValueBool()
	}
	if !plan.ExpandTargetThreshold.IsNull() && !plan.ExpandTargetThreshold.IsUnknown() {
		request["ExpandTargetThreshold"] = plan.ExpandTargetThreshold.ValueFloat64()
	}
	if !plan.ExpandTriggerFreeThreshold.IsNull() && !plan.ExpandTriggerFreeThreshold.IsUnknown() {
		request["ExpandTriggerFreeThreshold"] = plan.ExpandTriggerFreeThreshold.ValueFloat64()
	}

	// The write call and the status wait share one user-configured operation
	// budget: the deadline bounds both the CreateDiskPool retry — the write
	// policy's custom-class retry of OperationDenied.InvalidStatus is
	// otherwise unbounded within the timeout it is passed — and the waiter,
	// so one create cannot consume about twice the configured timeout (AI
	// review 269591774).
	waitCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	response, err := NewEbsService(r.Meta()).CreateDiskPool(waitCtx, request, operationTimeout)
	if err != nil {
		resp.State.RemoveResource(ctx)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateDiskPool", diskPoolTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, diskPoolTypeName, "CreateDiskPool", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	diskPoolId, ok := diskPoolStringFrom(response, "DiskPoolId")
	if !ok {
		resp.State.RemoveResource(ctx)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.DiskPoolId", diskPoolTypeName),
			errs.WrapErrorf(fmt.Errorf("CreateDiskPool returned no DiskPoolId: %v", response), errs.FailedGetAttributeMsg, diskPoolTypeName, "$.DiskPoolId", response).Error(),
		)
		return
	}

	// The identity is the fallback for the known state persisted when a later
	// step fails: the created DiskPool must stay tracked (AI review 269439784).
	identity := diskPoolResourceModel{
		Id:         types.StringValue(diskPoolId),
		DiskPoolId: types.StringValue(diskPoolId),
		RegionId:   types.StringValue(regionId),
	}
	// Persist the identity before waiting so a slow or failed wait does not leave
	// a created DiskPool untracked in state.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(diskPoolId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("disk_pool_id"), types.StringValue(diskPoolId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The pending set is deliberately open ([]string{}): any status that is
	// neither the Running target nor a refresh-reported fail state keeps the
	// waiter polling until the shared timeout, instead of being rejected by the
	// SDK as an UnexpectedStateError. A closed pending list would abort the
	// create the first time the live service reports a transitional status the
	// waiter did not model (an SDK poll that catches an undocumented status
	// mid-transition); the timeout backstop still bounds the wait, and the
	// fail states cover both delete outcomes — Deleting and the soft-deleted
	// Deleted terminal status — so a create that raced a delete settles fast
	// instead of polling until the timeout (AI review 269582251, 269591771,
	// formal review F-12).
	stateConf := helper.BuildStateConf([]string{}, []string{diskPoolStatusRunning}, operationTimeout, 10*time.Second,
		NewEbsService(r.Meta()).DiskPoolStateRefreshFunc(waitCtx, diskPoolId, regionId, diskPoolWaiterFailStatuses()))
	if _, err := stateConf.WaitForStateContext(waitCtx); err != nil {
		persistDiskPoolCreateFallback(ctx, resp, plan, identity)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for status %s", diskPoolTypeName, diskPoolStatusRunning),
			errs.WrapErrorf(err, errs.IdMsg, diskPoolId).Error(),
		)
		return
	}

	object, err := NewEbsService(r.Meta()).DescribeDiskPool(ctx, diskPoolId, regionId)
	if err != nil {
		persistDiskPoolCreateFallback(ctx, resp, plan, identity)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the created DiskPool", diskPoolTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, diskPoolId, "GetDiskPool", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, err := diskPoolState(object, plan, diskPoolId, regionId)
	if err != nil {
		persistDiskPoolCreateFallback(ctx, resp, plan, identity)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping the GetDiskPool response", diskPoolTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *diskPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state diskPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	if configured := diskPoolStringValue(state.RegionId); configured != "" && configured != r.Meta().RegionId {
		resp.Diagnostics.AddAttributeError(
			path.Root("region_id"),
			fmt.Sprintf("Reading %s: region must match the provider region", diskPoolTypeName),
			diskPoolRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}
	regionId := diskPoolRegion(state.RegionId, r.Meta().RegionId)

	object, err := NewEbsService(r.Meta()).DescribeDiskPool(ctx, id, regionId)
	if err != nil {
		// Only the provider's own not-found error — synthesized by
		// DescribeDiskPool from the API's not-found codes — removes the
		// resource from state. A non-resource-level HTTP 404 (a gateway or
		// permission failure whose status happens to be 404) must surface as an
		// error instead, otherwise Read would drop a DiskPool that still
		// exists and orphan the remote resource (Codex P1-1).
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetDiskPool", diskPoolTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDiskPool", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, err := diskPoolState(object, state, id, regionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping the GetDiskPool response", diskPoolTypeName),
			err.Error(),
		)
		return
	}
	// A DiskPool the service is deleting is gone: GetDiskPool can echo the
	// Deleting status — or, once the soft delete settles, the Deleted terminal
	// status the delete refresh function reports as its waiter sentinel —
	// instead of a NotFound error, so the resource is removed from state on
	// either status instead of keeping a deleted DiskPool that every later
	// capacity update would fail on. This mirrors the delete waiter, which
	// settles on both terminal outcomes, so Read no longer disagrees with
	// DiskPoolDeleteStateRefreshFunc's contract. A recreate that races the
	// transitional window retries through the 403 OperationDenied.InvalidStatus
	// write policy (AI reviews 269464793 and 269582252, formal review F-12).
	if diskPoolReadGoneStatus(model.Status.ValueString()) {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *diskPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan diskPoolResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state diskPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 30*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		persistDiskPoolUpdateFallback(ctx, resp, state)
		return
	}

	id := state.Id.ValueString()
	if configured := diskPoolStringValue(state.RegionId); configured != "" && configured != r.Meta().RegionId {
		persistDiskPoolUpdateFallback(ctx, resp, state)
		resp.Diagnostics.AddAttributeError(
			path.Root("region_id"),
			fmt.Sprintf("Updating %s: region must match the provider region", diskPoolTypeName),
			diskPoolRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}
	if configured := diskPoolStringValue(plan.RegionId); configured != "" && configured != r.Meta().RegionId {
		persistDiskPoolUpdateFallback(ctx, resp, state)
		resp.Diagnostics.AddAttributeError(
			path.Root("region_id"),
			fmt.Sprintf("Updating %s: region must match the provider region", diskPoolTypeName),
			diskPoolRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}
	regionId := diskPoolRegion(state.RegionId, r.Meta().RegionId)

	// The capacity request is skipped when nothing changed: a timeouts-only
	// change also triggers Update, and re-requesting the current capacity may
	// be rejected by an expansion-only API contract, so the remote state is
	// refreshed instead (AI review 269439787).
	capacityUnchanged := !plan.CapacityGb.IsUnknown() && !state.CapacityGb.IsNull() &&
		plan.CapacityGb.ValueInt64() == state.CapacityGb.ValueInt64()
	typeUnchanged := plan.Type.IsNull() || plan.Type.IsUnknown() ||
		plan.Type.ValueString() == diskPoolStringValue(state.Type)
	if !typeUnchanged {
		// UpdateDiskPool only supports capacity changes (ModifyType
		// "capacity"), so a drifted type cannot be corrected in place and the
		// mismatch is reported instead of sending a Type the API cannot apply
		// (AI review 269464798).
		persistDiskPoolUpdateFallback(ctx, resp, state)
		resp.Diagnostics.AddAttributeError(
			path.Root("type"),
			fmt.Sprintf("Updating %s: type is create-only", diskPoolTypeName),
			fmt.Sprintf("The UpdateDiskPool API only supports capacity changes, so the type cannot be updated in place. The configured type %q differs from the remote type %q; recreate the DiskPool with the desired type instead.", plan.Type.ValueString(), diskPoolStringValue(state.Type)),
		)
		return
	}
	if !capacityUnchanged && !plan.CapacityGb.IsUnknown() && !state.CapacityGb.IsNull() &&
		plan.CapacityGb.ValueInt64() < state.CapacityGb.ValueInt64() {
		// UpdateDiskPool is expansion-only: sending a smaller capacity would
		// either be rejected or silently ignored while the update waiter waits
		// for the capacity to reach a value it can never reach. Automatic
		// expansion (enable_auto_expand) grows the remote capacity beyond the
		// configured value, so the shrink is reported with the supported
		// recovery paths instead of a doomed request (AI review 269464797).
		persistDiskPoolUpdateFallback(ctx, resp, state)
		resp.Diagnostics.AddAttributeError(
			path.Root("capacity_gb"),
			fmt.Sprintf("Updating %s: capacity can only be expanded", diskPoolTypeName),
			fmt.Sprintf("The remote capacity is %d GB but %d GB was configured. UpdateDiskPool is expansion-only, so the capacity cannot be reduced. Raise capacity_gb to at least the remote capacity, or add `lifecycle { ignore_changes = [capacity_gb] }` when automatic expansion keeps growing the remote capacity beyond the configured value.", state.CapacityGb.ValueInt64(), plan.CapacityGb.ValueInt64()),
		)
		return
	}
	if !capacityUnchanged {
		request := map[string]interface{}{
			"DiskPoolId": id,
			"RegionId":   regionId,
			"CapacityGb": plan.CapacityGb.ValueInt64(),
			// The UpdateDiskPool contract classifies the change through ModifyType
			// and currently only supports capacity, so the capacity update is
			// declared explicitly (QA V-07).
			"ModifyType":  "capacity",
			"ClientToken": helper.BuildClientToken("UpdateDiskPool"),
		}

		// The write call and the capacity wait share one user-configured
		// operation budget, like Create and Delete do: the deadline bounds the
		// UpdateDiskPool retry (the write policy's custom-class retry is
		// otherwise unbounded within the timeout it is passed) as well as the
		// waiter (AI review 269591774).
		waitCtx, cancel := context.WithTimeout(ctx, operationTimeout)
		defer cancel()
		if _, err := NewEbsService(r.Meta()).UpdateDiskPool(waitCtx, request, operationTimeout); err != nil {
			persistDiskPoolUpdateFallback(ctx, resp, state)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateDiskPool", diskPoolTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateDiskPool", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}

		// The wait targets Running together with the requested capacity: the
		// pre-update status is already Running, so a waiter that only checks the
		// status would return while an asynchronous expansion is still in flight
		// and project the old capacity into state. Running stays out of the
		// Pending list so the wait keeps polling only through the
		// diskPoolUpdatePendingCapacity sentinel instead of relying on the SDK
		// resolving a status that is both pending and target (formal review
		// F-01, AI review 269464800). The fail states cover both delete
		// outcomes, like the create waiter (AI review 269591771).
		stateConf := helper.BuildStateConf([]string{diskPoolUpdatePendingCapacity, diskPoolStatusCreating}, []string{diskPoolStatusRunning}, operationTimeout, 10*time.Second,
			NewEbsService(r.Meta()).DiskPoolUpdateStateRefreshFunc(waitCtx, id, regionId, plan.CapacityGb.ValueInt64(), diskPoolWaiterFailStatuses()))
		if _, err := stateConf.WaitForStateContext(waitCtx); err != nil {
			persistDiskPoolUpdateFallback(ctx, resp, state)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for status %s with capacity %d", diskPoolTypeName, diskPoolStatusRunning, plan.CapacityGb.ValueInt64()),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			return
		}
	}

	object, err := NewEbsService(r.Meta()).DescribeDiskPool(ctx, id, regionId)
	if err != nil {
		persistDiskPoolUpdateFallback(ctx, resp, state)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the updated DiskPool", diskPoolTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetDiskPool", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, err := diskPoolState(object, plan, id, regionId)
	if err != nil {
		persistDiskPoolUpdateFallback(ctx, resp, state)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: mapping the GetDiskPool response", diskPoolTypeName),
			err.Error(),
		)
		return
	}
	// capacity_gb is a Required argument the user configured, but the final
	// read reflects the remote actual value: automatic expansion
	// (enable_auto_expand) can push the remote capacity beyond the requested
	// target, and writing the larger value back would disagree with the plan
	// and fail the apply with "Provider produced inconsistent result after
	// apply". When the remote capacity exceeds the configured capacity, the
	// planned value is kept in state and a warning explains the drift, so the
	// next plan only shows the shrink guard instead of a spurious diff the
	// expansion-only API cannot apply (Codex P1-2).
	if !model.CapacityGb.IsNull() && !model.CapacityGb.IsUnknown() &&
		!plan.CapacityGb.IsNull() && !plan.CapacityGb.IsUnknown() &&
		model.CapacityGb.ValueInt64() > plan.CapacityGb.ValueInt64() {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Updating %s: remote capacity exceeds the configured capacity_gb", diskPoolTypeName),
			fmt.Sprintf("The remote DiskPool capacity is %d GB while %d GB is configured. The configured value is kept in the state; automatic expansion (enable_auto_expand) may grow the remote capacity beyond capacity_gb. Reduce the drift with `lifecycle { ignore_changes = [capacity_gb] }`, or raise capacity_gb to match, when the configured value must follow the remote one.", model.CapacityGb.ValueInt64(), plan.CapacityGb.ValueInt64()),
		)
		model.CapacityGb = plan.CapacityGb
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *diskPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state diskPoolResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	if configured := diskPoolStringValue(state.RegionId); configured != "" && configured != r.Meta().RegionId {
		resp.Diagnostics.AddAttributeError(
			path.Root("region_id"),
			fmt.Sprintf("Deleting %s: region must match the provider region", diskPoolTypeName),
			diskPoolRegionMismatchMessage(configured, r.Meta().RegionId),
		)
		return
	}
	regionId := diskPoolRegion(state.RegionId, r.Meta().RegionId)

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 30*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The delete call and the wait share one user-configured delete budget:
	// the deadline bounds both the DeleteDiskPool retry — the write policy's
	// custom-class retry of OperationDenied.InvalidStatus is otherwise
	// unbounded within the timeout it is passed — and the waiter, so one
	// destroy cannot consume about twice the configured timeout (AI review
	// 269591774, 269464809).
	waitCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	if err := NewEbsService(r.Meta()).DeleteDiskPool(waitCtx, id, regionId, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteDiskPool", diskPoolTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteDiskPool", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Deletion converges on either the soft-deleted status or the DiskPool
	// disappearing from GetDiskPool; the refresh function reports the
	// "no longer found" outcome as the Deleted waiter sentinel so the waiter
	// settles on either one (QA V-01). The pending set is deliberately open
	// ([]string{}): a poll that catches the DiskPool still in any status —
	// modeled transitional statuses like Creating/Running/Deleting included,
	// or an unmodeled one the live service reports mid-transition — keeps
	// waiting for the delete to take effect instead of aborting with an SDK
	// UnexpectedStateError; the timeout backstop still bounds the wait (AI
	// review 269582251, formal review F-12).
	stateConf := helper.BuildStateConf([]string{}, []string{diskPoolDeletedWaiterStatus}, operationTimeout, 10*time.Second,
		NewEbsService(r.Meta()).DiskPoolDeleteStateRefreshFunc(waitCtx, id, regionId))
	if _, err := stateConf.WaitForStateContext(waitCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the DiskPool to be gone", diskPoolTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *diskPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// diskPoolState maps a GetDiskPool object into the tfsdk model. Required and
// create-only values whose API echo is missing keep the prior state instead of
// being overwritten with null, so a partial response cannot force a replacement
// loop; when the prior value itself is null or unknown (the create and update
// paths pass the plan, where unconfigured optional values are unknown), the
// fallback is null instead, because an unknown value cannot be written to the
// final state (QA V-14). Response fields that fail to parse are reported as
// errors instead of being replaced by zero values (QA V-05).
func diskPoolState(object map[string]interface{}, prior diskPoolResourceModel, id, regionId string) (diskPoolResourceModel, error) {
	model := diskPoolResourceModel{
		Id:         types.StringValue(id),
		Timeouts:   prior.Timeouts,
		DiskPoolId: types.StringValue(id),
		RegionId:   diskPoolStringOr(object, "RegionId", regionId),
		ZoneId:     diskPoolStringOr(object, "ZoneId", diskPoolStringValue(prior.ZoneId)),
		Type:       diskPoolStringOr(object, "Type", diskPoolStringValue(prior.Type)),
	}
	capacityGb, err := diskPoolInt64Field(object, "CapacityGb", prior.CapacityGb)
	if err != nil {
		return model, err
	}
	model.CapacityGb = capacityGb
	model.DiskPoolName = diskPoolStringOrNull(object, "DiskPoolName", prior.DiskPoolName)
	model.Status = diskPoolString(object, "Status")
	// The live GetDiskPool echoes the expansion-related fields only inside the
	// AutoResizePolicy JSON string, not as top-level fields, so the policy is
	// parsed first and used as a secondary source for EnableAutoExpand and both
	// thresholds. A malformed policy is an error instead of a silent null (QA
	// V-05, AI review 269464804).
	autoResizePolicy, err := diskPoolParsedAutoResizePolicy(object)
	if err != nil {
		return model, err
	}
	enableAutoExpand, err := diskPoolBoolField(object, "EnableAutoExpand")
	if err != nil {
		return model, err
	}
	switch {
	case enableAutoExpand != nil:
		model.EnableAutoExpand = types.BoolValue(*enableAutoExpand)
	case autoResizePolicy.EnableAutoExpand != nil:
		model.EnableAutoExpand = types.BoolValue(*autoResizePolicy.EnableAutoExpand)
	default:
		model.EnableAutoExpand = diskPoolBoolOrNull(prior.EnableAutoExpand)
	}
	expandTargetThreshold, err := diskPoolFloat64Field(object, "ExpandTargetThreshold")
	if err != nil {
		return model, err
	}
	if expandTargetThreshold == nil {
		expandTargetThreshold = autoResizePolicy.ExpandTargetThreshold
	}
	if expandTargetThreshold != nil {
		model.ExpandTargetThreshold = types.Float64Value(*expandTargetThreshold)
	} else {
		model.ExpandTargetThreshold = diskPoolFloat64OrNull(prior.ExpandTargetThreshold)
	}
	expandTriggerFreeThreshold, err := diskPoolFloat64Field(object, "ExpandTriggerFreeThreshold")
	if err != nil {
		return model, err
	}
	if expandTriggerFreeThreshold == nil {
		expandTriggerFreeThreshold = autoResizePolicy.ExpandTriggerFreeThreshold
	}
	if expandTriggerFreeThreshold != nil {
		model.ExpandTriggerFreeThreshold = types.Float64Value(*expandTriggerFreeThreshold)
	} else {
		model.ExpandTriggerFreeThreshold = diskPoolFloat64OrNull(prior.ExpandTriggerFreeThreshold)
	}
	return model, nil
}

// diskPoolReadGoneStatus reports whether a GetDiskPool status means the
// DiskPool is gone for Read's purposes. Deletion converges through two
// terminal outcomes — the soft-deleted Deleting status, or the Deleted
// terminal status the live service echoes (and the delete refresh function
// reuses as its waiter sentinel once the DiskPool is no longer found) — and
// Read removes state on either, mirroring the delete waiter, so a settled
// delete no longer depends on the service flipping to a NotFound error (AI
// reviews 269582252, 269591771).
func diskPoolReadGoneStatus(status string) bool {
	return status == diskPoolStatusDeleting || status == diskPoolDeletedWaiterStatus
}

// diskPoolWaiterFailStatuses lists the statuses a create or update wait
// treats as terminal failure: both delete outcomes — the soft-deleted
// Deleting status and the Deleted terminal status the service can echo once
// the soft delete settles — so a write that raced a delete fails fast with
// the status in the error instead of polling until the operation timeout
// (AI review 269591771). It mirrors diskPoolReadGoneStatus so the waiter and
// Read agree on what "gone" means.
func diskPoolWaiterFailStatuses() []string {
	return []string{diskPoolStatusDeleting, diskPoolDeletedWaiterStatus}
}

// diskPoolRegionMismatchMessage explains why a region_id that differs from
// the provider region is rejected instead of being placed in the request body.
func diskPoolRegionMismatchMessage(configured, providerRegion string) string {
	return fmt.Sprintf("region_id must be %q (the provider region) because the requests are signed and routed for the provider region, but %q was configured. Point the provider, or the provider alias applied to this resource, at the DiskPool's region instead.", providerRegion, configured)
}

// diskPoolKnownModel normalizes the plan into a fully known model for the
// fallback state persisted when Create fails after the DiskPool exists: an
// unknown plan value cannot be written to the final state (Terraform rejects
// it and that error would mask the real failure), so every unknown is replaced
// by the fallback value, or by null when the fallback is unknown too (AI
// review 269439784).
func diskPoolKnownModel(model, fallback diskPoolResourceModel) diskPoolResourceModel {
	return diskPoolResourceModel{
		Id:                         diskPoolStringKnownOr(model.Id, fallback.Id),
		Timeouts:                   model.Timeouts,
		DiskPoolId:                 diskPoolStringKnownOr(model.DiskPoolId, fallback.DiskPoolId),
		RegionId:                   diskPoolStringKnownOr(model.RegionId, fallback.RegionId),
		ZoneId:                     diskPoolStringKnownOr(model.ZoneId, fallback.ZoneId),
		CapacityGb:                 diskPoolInt64KnownOr(model.CapacityGb, fallback.CapacityGb),
		Type:                       diskPoolStringKnownOr(model.Type, fallback.Type),
		DiskPoolName:               diskPoolStringKnownOr(model.DiskPoolName, fallback.DiskPoolName),
		EnableAutoExpand:           diskPoolBoolKnownOr(model.EnableAutoExpand, fallback.EnableAutoExpand),
		ExpandTargetThreshold:      diskPoolFloat64KnownOr(model.ExpandTargetThreshold, fallback.ExpandTargetThreshold),
		ExpandTriggerFreeThreshold: diskPoolFloat64KnownOr(model.ExpandTriggerFreeThreshold, fallback.ExpandTriggerFreeThreshold),
		Status:                     diskPoolStringKnownOr(model.Status, fallback.Status),
	}
}

// persistDiskPoolCreateFallback writes a fully known state for a Create that
// failed after the DiskPool was created: the apply response state is
// pre-populated with the plan, whose unconfigured Computed attributes are
// unknown, and Terraform rejects a state containing unknown values, which
// would mask the real error and drop the created DiskPool from tracking. The
// identity keeps the resource tracked so the next refresh converges (AI
// review 269439784).
func persistDiskPoolCreateFallback(ctx context.Context, resp *resource.CreateResponse, plan, identity diskPoolResourceModel) {
	resp.Diagnostics.Append(resp.State.Set(ctx, diskPoolKnownModel(plan, identity))...)
}

// persistDiskPoolUpdateFallback re-persists the prior, fully known state for
// an Update that failed, replacing the plan pre-populated into the apply
// response state (AI review 269439784).
func persistDiskPoolUpdateFallback(ctx context.Context, resp *resource.UpdateResponse, state diskPoolResourceModel) {
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func diskPoolRegion(value types.String, fallback string) string {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		return value.ValueString()
	}
	return fallback
}

func diskPoolStringValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func diskPoolStringFrom(object map[string]interface{}, key string) (string, bool) {
	v, ok := object[key].(string)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func diskPoolString(object map[string]interface{}, key string) types.String {
	if v, ok := diskPoolStringFrom(object, key); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func diskPoolStringOr(object map[string]interface{}, key, fallback string) types.String {
	if v, ok := diskPoolStringFrom(object, key); ok {
		return types.StringValue(v)
	}
	if fallback == "" {
		return types.StringNull()
	}
	return types.StringValue(fallback)
}

func diskPoolStringOrNull(object map[string]interface{}, key string, fallback types.String) types.String {
	if v, ok := diskPoolStringFrom(object, key); ok {
		return types.StringValue(v)
	}
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.StringNull()
	}
	return fallback
}

// The diskPool*KnownOr helpers keep a known plan value and replace an unknown
// one with the fallback (or null when the fallback is unknown too): an unknown
// value cannot be written to the final state (AI review 269439784).
func diskPoolStringKnownOr(value, fallback types.String) types.String {
	if !value.IsUnknown() {
		return value
	}
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.StringNull()
	}
	return fallback
}

func diskPoolInt64KnownOr(value, fallback types.Int64) types.Int64 {
	if !value.IsUnknown() {
		return value
	}
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.Int64Null()
	}
	return fallback
}

func diskPoolBoolKnownOr(value, fallback types.Bool) types.Bool {
	if !value.IsUnknown() {
		return value
	}
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.BoolNull()
	}
	return fallback
}

func diskPoolFloat64KnownOr(value, fallback types.Float64) types.Float64 {
	if !value.IsUnknown() {
		return value
	}
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.Float64Null()
	}
	return fallback
}

// diskPoolInt64Field maps an integer response field. A present field that
// fails to parse is an error instead of a silent fallback (QA V-05); a
// missing field keeps the prior value, with an unknown prior normalized to
// null (QA V-14).
func diskPoolInt64Field(object map[string]interface{}, key string, fallback types.Int64) (types.Int64, error) {
	raw, ok := object[key]
	if ok && raw != nil {
		v, err := diskPoolInt64(raw)
		if err != nil {
			return types.Int64Null(), fmt.Errorf("$.DiskPool.%s: %s", key, err)
		}
		return types.Int64Value(v), nil
	}
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.Int64Null(), nil
	}
	return fallback, nil
}

func diskPoolInt64(raw interface{}) (int64, error) {
	switch v := raw.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	case json.Number:
		return v.Int64()
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("unexpected integer value %T %v", raw, raw)
	}
}

// diskPoolAutoResizePolicy is the parsed form of the AutoResizePolicy JSON
// string returned by GetDiskPool. The live service echoes the expansion
// fields only there (for example
// `{"enableAutoExpand":true,"enableAutoShrink":false,"expandTargetThreshold":0.2,"expandTriggerFreeThreshold":0.1}`),
// not as top-level $.DiskPool fields, so the policy is the secondary read
// source for them.
type diskPoolAutoResizePolicy struct {
	EnableAutoExpand           *bool    `json:"enableAutoExpand"`
	ExpandTargetThreshold      *float64 `json:"expandTargetThreshold"`
	ExpandTriggerFreeThreshold *float64 `json:"expandTriggerFreeThreshold"`
}

// diskPoolParsedAutoResizePolicy parses $.DiskPool.AutoResizePolicy. An
// absent, null or empty policy yields a zero policy; a non-string value or
// malformed JSON is an error instead of a silent null (QA V-05).
func diskPoolParsedAutoResizePolicy(object map[string]interface{}) (diskPoolAutoResizePolicy, error) {
	var policy diskPoolAutoResizePolicy
	raw, ok := object["AutoResizePolicy"]
	if !ok || raw == nil {
		return policy, nil
	}
	s, ok := raw.(string)
	if !ok {
		return policy, fmt.Errorf("$.DiskPool.AutoResizePolicy: unexpected policy value %T %v", raw, raw)
	}
	if s == "" {
		return policy, nil
	}
	if err := json.Unmarshal([]byte(s), &policy); err != nil {
		return policy, fmt.Errorf("$.DiskPool.AutoResizePolicy: %s", err)
	}
	return policy, nil
}

// diskPoolFloat64Field maps a float response field. A present field that
// fails to parse is an error instead of a silent zero value (QA V-05); a
// missing field reports nil so the caller applies its fallback.
func diskPoolFloat64Field(object map[string]interface{}, key string) (*float64, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return nil, nil
	}
	v, err := diskPoolFloat64(raw)
	if err != nil {
		return nil, fmt.Errorf("$.DiskPool.%s: %s", key, err)
	}
	return &v, nil
}

// diskPoolBoolField maps a boolean response field with the same contract as
// diskPoolFloat64Field (QA V-05).
func diskPoolBoolField(object map[string]interface{}, key string) (*bool, error) {
	raw, ok := object[key]
	if !ok || raw == nil {
		return nil, nil
	}
	v, err := diskPoolBool(raw)
	if err != nil {
		return nil, fmt.Errorf("$.DiskPool.%s: %s", key, err)
	}
	return &v, nil
}

func diskPoolBoolOrNull(fallback types.Bool) types.Bool {
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.BoolNull()
	}
	return fallback
}

func diskPoolFloat64OrNull(fallback types.Float64) types.Float64 {
	if fallback.IsNull() || fallback.IsUnknown() {
		return types.Float64Null()
	}
	return fallback
}

func diskPoolFloat64(raw interface{}) (float64, error) {
	switch v := raw.(type) {
	case float64:
		return v, nil
	case int64:
		return float64(v), nil
	case int:
		return float64(v), nil
	case json.Number:
		return v.Float64()
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("unexpected float value %T %v", raw, raw)
	}
}

func diskPoolBool(raw interface{}) (bool, error) {
	switch v := raw.(type) {
	case bool:
		return v, nil
	case string:
		return strconv.ParseBool(v)
	default:
		return false, fmt.Errorf("unexpected boolean value %T %v", raw, raw)
	}
}
