package live

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const livePlaylistTypeName = "alicloud_live_playlist"

const livePlaylistDefaultTimeout = 5 * time.Minute

const livePlaylistMaxPages = 100

const livePlaylistPageSize = 20

const (
	livePlaylistStatusStopped = "Stopped"
	livePlaylistStatusRunning = "Running"
)

const (
	livePlaylistActionAddPlaylistItems  = "AddPlaylistItems"
	livePlaylistActionEditPlaylist      = "EditPlaylist"
	livePlaylistActionStartPlaylist     = "StartPlaylist"
	livePlaylistActionStopPlaylist      = "StopPlaylist"
	livePlaylistActionDeletePlaylist    = "DeletePlaylist"
	livePlaylistActionListPlaylist      = "ListPlaylist"
	livePlaylistActionListPlaylistItems = "ListPlaylistItems"
)

const livePlaylistErrorCodeNotFound = "PlayListNotFound"

const livePlaylistErrorCodeInUse = "IncorrectPlaylistStatus.Inuse"

const livePlaylistErrorCodeInternal = "InternalError"

var (
	_ resource.Resource                = &livePlaylistResource{}
	_ resource.ResourceWithImportState = &livePlaylistResource{}
)

type livePlaylistResource struct {
	fwadapt.ResourceBase
}

type livePlaylistResourceModel struct {
	Id           types.String                   `tfsdk:"id"`
	Timeouts     timeouts.Value                 `tfsdk:"timeouts"`
	CasterId     types.String                   `tfsdk:"caster_id"`
	ProgramName  types.String                   `tfsdk:"program_name"`
	RepeatNumber types.Int64                    `tfsdk:"repeat_number"`
	Status       types.String                   `tfsdk:"status"`
	ProgramItems []livePlaylistProgramItemModel `tfsdk:"program_items"`
}

type livePlaylistProgramItemModel struct {
	ItemName      types.String `tfsdk:"item_name"`
	ResourceType  types.String `tfsdk:"resource_type"`
	ResourceValue types.String `tfsdk:"resource_value"`
	ProgramItemId types.String `tfsdk:"program_item_id"`
	Index         types.Int64  `tfsdk:"index"`
}

type livePlaylistProgramItemRequest struct {
	ItemName      string `json:"ItemName"`
	ResourceType  string `json:"ResourceType"`
	ResourceValue string `json:"ResourceValue"`
}

// ProgramConfig is a JSON object whose ProgramName is a string and whose
// RepeatNumber is an integer. The array-shaped sample in the public definition
// is rejected by the service with HTTP 500 InternalError, while the object form
// is accepted by AddPlaylistItems and EditPlaylist.
type livePlaylistProgramConfigRequest struct {
	ProgramName  *string `json:"ProgramName,omitempty"`
	RepeatNumber *int64  `json:"RepeatNumber,omitempty"`
}

func NewLivePlaylistResource() resource.Resource {
	return &livePlaylistResource{}
}

// The repository schema analyzers recognize a required nested block only
// through a validator type whose name ends in RequiredValidator
// (scripts/internal/frameworkschema hasRequiredValidator), so the official
// listvalidator.IsRequired() is wrapped in this named type.
type livePlaylistProgramItemsRequiredValidator struct{}

func (v livePlaylistProgramItemsRequiredValidator) Description(ctx context.Context) string {
	return listvalidator.IsRequired().Description(ctx)
}

func (v livePlaylistProgramItemsRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return listvalidator.IsRequired().MarkdownDescription(ctx)
}

func (v livePlaylistProgramItemsRequiredValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	listvalidator.IsRequired().ValidateList(ctx, req, resp)
}

func (r *livePlaylistResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = livePlaylistTypeName
}

func (r *livePlaylistResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Live Playlist resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
			"program_items": schema.ListNestedBlock{
				Description: "The playlist items in playback order. The order of the blocks is the playback order sent to the service, and the items are read back sorted by their service-assigned `index`. The whole list is replaced on every update. Every item needs `item_name`, `resource_type` and `resource_value`.",
				Validators: []validator.List{
					livePlaylistProgramItemsRequiredValidator{},
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"item_name": schema.StringAttribute{
							Required:    true,
							Description: "The name of the playlist item.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"resource_type": schema.StringAttribute{
							Required:    true,
							Description: "The type of the media resource. Valid values: `vod` (an ApsaraVideo VOD media asset) and `url` (a third-party video URL). The `EditPlaylist` API currently documents `vod` only, so updating an existing playlist with a `url` item can be rejected by the service.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"resource_value": schema.StringAttribute{
							Required:    true,
							Sensitive:   true,
							Description: "The media resource identifier: the media asset ID of an ApsaraVideo VOD media asset in the account when `resource_type` is `vod`, or the third-party video URL when `resource_type` is `url`. Marked sensitive because a `url` value can contain access credentials.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"program_item_id": schema.StringAttribute{
							Computed:    true,
							Description: "The ID of the playlist item assigned by the service.",
						},
						"index": schema.Int64Attribute{
							Computed:    true,
							Description: "The playback index of the playlist item assigned by the service.",
						},
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It is the playlist ID returned by the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"caster_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the production studio that owns the playlist. The studio must be a lightweight carousel studio (`NormType` `3`) with `programEffect` set to `1`, `channelEnable` set to `0` and the `lp_noTranscode` caster template. A production studio has at most one playlist: `AddPlaylistItems` requires the existing `ProgramId` when the studio already has a playlist, so a second resource for the same `caster_id` cannot create another playlist; import the existing playlist instead. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"program_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The playlist name. Removing the argument keeps the value stored in the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"repeat_number": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The number of times the playlist repeats after one full playback. Valid values: `0` (no repeat, the service default), `-1` (repeat indefinitely) and positive integers. Removing the argument keeps the value stored in the service.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The playback status of the playlist. Valid values: `Running` (started with `StartPlaylist`) and `Stopped` (stopped with `StopPlaylist`). When omitted, the provider leaves the playback state to the service and reports the status read back from `ListPlaylist`; an existing playlist keeps its current status. Removing the argument keeps the value stored in the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(livePlaylistStatusRunning, livePlaylistStatusStopped),
				},
			},
		},
	}
}

func (r *livePlaylistResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan livePlaylistResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, livePlaylistDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	items, err := livePlaylistProgramItemsJSON(plan.ProgramItems)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: encoding program_items", livePlaylistTypeName), err.Error())
		return
	}
	request := map[string]interface{}{
		"RegionId":     r.Meta().RegionId,
		"CasterId":     plan.CasterId.ValueString(),
		"ProgramItems": items,
	}
	programConfig, err := livePlaylistProgramConfigJSON(plan.ProgramName, plan.RepeatNumber)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: encoding program name and repeat number", livePlaylistTypeName), err.Error())
		return
	}
	if programConfig != "" {
		request["ProgramConfig"] = programConfig
	}

	response, err := livePlaylistRpcPost(opCtx, r.Meta(), livePlaylistActionAddPlaylistItems, request, helper.NonIdempotentWritePolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", livePlaylistTypeName, livePlaylistActionAddPlaylistItems),
			fmt.Sprintf("%v\nIf the request was accepted and the playlist was already created, a production studio has at most one playlist: locate its ProgramId with the alicloud_live_playlist data source or the console, then import it with `terraform import %s.<name> <program_id>` before retrying.", err, livePlaylistTypeName),
		)
		return
	}

	programID, _ := livePlaylistRawString(response, "ProgramId")
	if programID == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing ProgramId from %s response", livePlaylistTypeName, livePlaylistActionAddPlaylistItems),
			fmt.Sprintf("The response contains no ProgramId, so the created playlist cannot be identified. If the request was accepted, a production studio has at most one playlist: locate its ProgramId with the alicloud_live_playlist data source or the console, then import it with `terraform import %s.<name> <program_id>` before retrying.", livePlaylistTypeName),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), programID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	failed, err := livePlaylistFailedItems(response)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing %s response", livePlaylistTypeName, livePlaylistActionAddPlaylistItems),
			err.Error(),
		)
		return
	}
	if len(failed) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", livePlaylistTypeName, livePlaylistActionAddPlaylistItems),
			fmt.Sprintf("The playlist %s was created but these items failed: %s.", programID, strings.Join(failed, ", ")),
		)
		return
	}

	if !plan.Status.IsNull() && !plan.Status.IsUnknown() {
		status := plan.Status.ValueString()
		action := livePlaylistActionStartPlaylist
		if status == livePlaylistStatusStopped {
			action = livePlaylistActionStopPlaylist
		}
		if _, err := livePlaylistRpcPost(opCtx, r.Meta(), action, livePlaylistProgramIDRequest(r.Meta(), programID), helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s on playlist %s", livePlaylistTypeName, action, programID),
				err.Error(),
			)
			return
		}
		if err := livePlaylistWaitStatus(opCtx, r.Meta(), programID, status, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: waiting for playlist %s to reach %s", livePlaylistTypeName, programID, status),
				err.Error(),
			)
			return
		}
	}

	described, found, err := livePlaylistDescribe(opCtx, r.Meta(), programID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s playlist %s after creation", livePlaylistTypeName, programID),
			err.Error(),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: playlist %s no longer exists", livePlaylistTypeName, programID),
			fmt.Sprintf("The playlist %s is no longer visible after creation. Run `terraform refresh` and re-apply to recreate it; if the playlist exists outside Terraform, import it with `terraform import alicloud_live_playlist.<name> %s`.", programID, programID),
		)
		return
	}
	described.Id = types.StringValue(programID)
	if described.CasterId.IsNull() {
		described.CasterId = plan.CasterId
	}
	described.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, described)...)
}

func (r *livePlaylistResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state livePlaylistResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, livePlaylistDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	described, found, err := livePlaylistDescribe(opCtx, r.Meta(), id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s playlist %s", livePlaylistTypeName, id),
			err.Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	described.Id = types.StringValue(id)
	if described.CasterId.IsNull() {
		described.CasterId = state.CasterId
	}
	described.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, described)...)
}

func (r *livePlaylistResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state livePlaylistResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, livePlaylistDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := state.Id.ValueString()
	currentStatus := state.Status.ValueString()
	editNeeded := livePlaylistProgramConfigChanged(plan, state) || !livePlaylistProgramItemsEqual(plan.ProgramItems, state.ProgramItems)

	stoppedForEdit := false
	restoreRunning := func() {
		if !stoppedForEdit {
			return
		}
		if _, startErr := livePlaylistRpcPost(opCtx, r.Meta(), livePlaylistActionStartPlaylist, livePlaylistProgramIDRequest(r.Meta(), id), helper.DefaultWritePolicy()); startErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Restoring %s playlist %s to Running", livePlaylistTypeName, id),
				fmt.Sprintf("The playlist was stopped before editing and could not be started again: %v. Set status = \"Running\" and re-apply, or call StartPlaylist for %s.", startErr, id),
			)
			return
		}
		currentStatus = livePlaylistStatusRunning
	}

	if editNeeded {
		items, err := livePlaylistProgramItemsJSON(plan.ProgramItems)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: encoding program_items", livePlaylistTypeName), err.Error())
			return
		}
		request := map[string]interface{}{
			"RegionId":     r.Meta().RegionId,
			"ProgramId":    id,
			"ProgramItems": items,
		}
		programConfig, err := livePlaylistProgramConfigJSON(plan.ProgramName, plan.RepeatNumber)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: encoding program name and repeat number", livePlaylistTypeName), err.Error())
			return
		}
		if programConfig != "" {
			request["ProgramConfig"] = programConfig
		}

		if currentStatus == livePlaylistStatusRunning {
			if _, err := livePlaylistRpcPost(opCtx, r.Meta(), livePlaylistActionStopPlaylist, livePlaylistProgramIDRequest(r.Meta(), id), helper.DefaultWritePolicy()); err != nil {
				if errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeNotFound}) {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Updating %s: stopping playlist %s", livePlaylistTypeName, id),
						fmt.Sprintf("The playlist %s no longer exists. Run `terraform refresh` and re-apply to recreate it; if the playlist still exists outside Terraform, import it with `terraform import alicloud_live_playlist.<name> %s`.", id, id),
					)
					return
				}
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: stopping playlist %s before editing", livePlaylistTypeName, id),
					err.Error(),
				)
				return
			}
			currentStatus = livePlaylistStatusStopped
			stoppedForEdit = true
		}

		response, err := livePlaylistWriteWhenStopped(opCtx, r.Meta(), id, livePlaylistActionEditPlaylist, request, deadline)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", livePlaylistTypeName, livePlaylistActionEditPlaylist),
				err.Error(),
			)
			restoreRunning()
			return
		}
		failed, err := livePlaylistFailedItems(response)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: parsing %s response", livePlaylistTypeName, livePlaylistActionEditPlaylist),
				err.Error(),
			)
			restoreRunning()
			return
		}
		if len(failed) > 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", livePlaylistTypeName, livePlaylistActionEditPlaylist),
				fmt.Sprintf("The playlist %s was edited but these items failed: %s.", id, strings.Join(failed, ", ")),
			)
			restoreRunning()
			return
		}
	}

	desiredStatus := currentStatus
	if !plan.Status.IsNull() && !plan.Status.IsUnknown() {
		desiredStatus = plan.Status.ValueString()
	}
	if desiredStatus != currentStatus {
		action := livePlaylistActionStartPlaylist
		if desiredStatus == livePlaylistStatusStopped {
			action = livePlaylistActionStopPlaylist
		}
		if _, err := livePlaylistRpcPost(opCtx, r.Meta(), action, livePlaylistProgramIDRequest(r.Meta(), id), helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", livePlaylistTypeName, action),
				err.Error(),
			)
			if action == livePlaylistActionStartPlaylist {
				restoreRunning()
			}
			return
		}
		if err := livePlaylistWaitStatus(opCtx, r.Meta(), id, desiredStatus, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for playlist %s to reach %s", livePlaylistTypeName, id, desiredStatus),
				err.Error(),
			)
			return
		}
	}

	described, found, err := livePlaylistDescribe(opCtx, r.Meta(), id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s playlist %s after update", livePlaylistTypeName, id),
			err.Error(),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: playlist no longer exists", livePlaylistTypeName),
			fmt.Sprintf("The playlist %s no longer exists. Run `terraform refresh` and re-apply to recreate it; if the playlist still exists outside Terraform, import it with `terraform import alicloud_live_playlist.<name> %s`.", id, id),
		)
		return
	}
	described.Id = types.StringValue(id)
	if described.CasterId.IsNull() {
		described.CasterId = state.CasterId
	}
	described.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, described)...)
}

func (r *livePlaylistResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state livePlaylistResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, livePlaylistDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := state.Id.ValueString()
	if state.Status.ValueString() == livePlaylistStatusRunning {
		if _, err := livePlaylistRpcPost(opCtx, r.Meta(), livePlaylistActionStopPlaylist, livePlaylistProgramIDRequest(r.Meta(), id), helper.DefaultWritePolicy()); err != nil {
			if errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeNotFound}) {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: stopping playlist %s", livePlaylistTypeName, id),
				err.Error(),
			)
			return
		}
	}

	if _, err := livePlaylistWriteWhenStopped(opCtx, r.Meta(), id, livePlaylistActionDeletePlaylist, livePlaylistProgramIDRequest(r.Meta(), id), deadline); err != nil && !errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeNotFound}) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", livePlaylistTypeName, livePlaylistActionDeletePlaylist),
			err.Error(),
		)
		return
	}
}

func (r *livePlaylistResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func livePlaylistProgramIDRequest(client *tfclient.AliyunClient, programID string) map[string]interface{} {
	return map[string]interface{}{
		"RegionId":  client.RegionId,
		"ProgramId": programID,
	}
}

// A running playlist rejects EditPlaylist/DeletePlaylist with
// IncorrectPlaylistStatus.Inuse in the contract and with HTTP 500 InternalError
// in observed service responses, so both codes trigger the bounded stop, wait
// and retry path that recovers a stale state.
func livePlaylistStopRetryable(err error) bool {
	return errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeInUse, livePlaylistErrorCodeInternal})
}

func livePlaylistWriteWhenStopped(ctx context.Context, client *tfclient.AliyunClient, id, action string, request map[string]interface{}, deadline time.Time) (map[string]interface{}, error) {
	response, err := livePlaylistRpcPost(ctx, client, action, request, helper.DefaultWritePolicy())
	if err == nil {
		return response, nil
	}
	for attempt := 0; attempt < 2 && livePlaylistStopRetryable(err); attempt++ {
		_, stopErr := livePlaylistRpcPost(ctx, client, livePlaylistActionStopPlaylist, livePlaylistProgramIDRequest(client, id), helper.DefaultWritePolicy())
		if stopErr != nil && !errs.IsExpectedErrors(stopErr, []string{livePlaylistErrorCodeNotFound}) {
			return nil, fmt.Errorf("%w; stopping playlist %s before retrying %s also failed: %v", err, id, action, stopErr)
		}
		if stopErr == nil {
			if waitErr := livePlaylistWaitStopped(ctx, client, id, deadline); waitErr != nil {
				if errs.IsProviderNotFound(waitErr) {
					if action == livePlaylistActionDeletePlaylist {
						return map[string]interface{}{}, nil
					}
					return nil, fmt.Errorf("playlist %s no longer exists while waiting for it to stop before retrying %s: %w", id, action, waitErr)
				}
				return nil, fmt.Errorf("%w; waiting for playlist %s to stop before retrying %s failed: %v", err, id, action, waitErr)
			}
		}
		response, err = livePlaylistRpcPost(ctx, client, action, request, helper.DefaultWritePolicy())
		if err == nil {
			return response, nil
		}
	}
	if err != nil && errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeInUse}) {
		return nil, fmt.Errorf("%w; playlist %s is still in use for playback after stopping it; refresh the state (for example `terraform apply -refresh-only`) and retry", err, id)
	}
	if err != nil && errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeInternal}) {
		return nil, fmt.Errorf("%w; playlist %s still reports an internal error after stopping it and retrying; refresh the state (for example `terraform apply -refresh-only`) and retry", err, id)
	}
	return nil, err
}

func livePlaylistWaitStopped(ctx context.Context, client *tfclient.AliyunClient, id string, deadline time.Time) error {
	return livePlaylistWaitStatus(ctx, client, id, livePlaylistStatusStopped, deadline)
}

func livePlaylistWaitStatus(ctx context.Context, client *tfclient.AliyunClient, id, target string, deadline time.Time) error {
	if time.Until(deadline) <= 0 {
		return fmt.Errorf("the operation deadline expired before playlist %s was confirmed %s", id, target)
	}
	pending := make([]string, 0, 1)
	for _, status := range []string{livePlaylistStatusRunning, livePlaylistStatusStopped} {
		if status != target {
			pending = append(pending, status)
		}
	}
	stateConf := helper.BuildStateConf(
		pending,
		[]string{target},
		time.Until(deadline),
		3*time.Second,
		func() (interface{}, string, error) {
			entry, found, err := livePlaylistFind(ctx, client, id)
			if err != nil {
				return nil, "", err
			}
			if !found {
				return nil, "", errs.WrapErrorf(errs.NotFoundErr("Playlist", id), errs.NotFoundMsg, id)
			}
			statusValue, ok, err := livePlaylistRawInt64(entry, "Status")
			if err != nil {
				return nil, "", err
			}
			if !ok {
				return nil, "", fmt.Errorf("ListPlaylist returned playlist %s without Status", id)
			}
			status, err := livePlaylistStatusFromAPI(statusValue)
			if err != nil {
				return nil, "", err
			}
			return entry, status, nil
		},
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func livePlaylistRpcPost(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%w: %s was not sent: %v", tfclient.ErrRpcRequestNotSent, action, ctxErr), errs.DefaultErrorMsg, livePlaylistTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	timeout := time.Duration(0)
	if deadline, ok := ctx.Deadline(); ok {
		timeout = client.GetRetryTimeout(time.Until(deadline))
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, "live", "2016-11-01", action, nil, request)
	})
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, livePlaylistTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, livePlaylistLoggableResponse(action, response), livePlaylistLoggableRequest(action, request))
	return response, nil
}

const livePlaylistRedactedURL = "***"

func livePlaylistRedactMediaURL(value string) string {
	if strings.Contains(value, "://") {
		return livePlaylistRedactedURL
	}
	return value
}

func livePlaylistLoggableRequest(action string, request map[string]interface{}) map[string]interface{} {
	if action != livePlaylistActionAddPlaylistItems && action != livePlaylistActionEditPlaylist {
		return request
	}
	rawItems, ok := request["ProgramItems"].(string)
	if !ok {
		return request
	}
	logged := make(map[string]interface{}, len(request))
	for key, value := range request {
		logged[key] = value
	}
	var items []map[string]interface{}
	if err := json.Unmarshal([]byte(rawItems), &items); err != nil {
		logged["ProgramItems"] = livePlaylistRedactedURL
		return logged
	}
	for i := range items {
		if value, ok := items[i]["ResourceValue"].(string); ok {
			items[i]["ResourceValue"] = livePlaylistRedactMediaURL(value)
		}
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		logged["ProgramItems"] = livePlaylistRedactedURL
		return logged
	}
	logged["ProgramItems"] = string(encoded)
	return logged
}

func livePlaylistLoggableResponse(action string, response map[string]interface{}) map[string]interface{} {
	if response == nil {
		return response
	}
	switch action {
	case livePlaylistActionStartPlaylist:
		filtered := make(map[string]interface{}, len(response))
		for key, value := range response {
			if key == "StreamInfo" {
				continue
			}
			filtered[key] = value
		}
		return filtered
	case livePlaylistActionListPlaylistItems:
		rawItems, ok := response["ProgramItems"]
		if !ok {
			return response
		}
		logged := make(map[string]interface{}, len(response))
		for key, value := range response {
			logged[key] = value
		}
		logged["ProgramItems"] = livePlaylistRedactResponseItems(rawItems)
		return logged
	default:
		return response
	}
}

func livePlaylistRedactResponseItems(raw interface{}) interface{} {
	redact := func(item interface{}) interface{} {
		entry, ok := item.(map[string]interface{})
		if !ok {
			return item
		}
		cloned := make(map[string]interface{}, len(entry))
		for key, value := range entry {
			if key == "ResourceValue" {
				if text, ok := value.(string); ok {
					cloned[key] = livePlaylistRedactMediaURL(text)
					continue
				}
			}
			cloned[key] = value
		}
		return cloned
	}
	switch value := raw.(type) {
	case []interface{}:
		redacted := make([]interface{}, len(value))
		for i, item := range value {
			redacted[i] = redact(item)
		}
		return redacted
	case map[string]interface{}:
		if nested, ok := value["ProgramItem"]; ok {
			cloned := make(map[string]interface{}, len(value))
			for key, item := range value {
				cloned[key] = item
			}
			cloned["ProgramItem"] = livePlaylistRedactResponseItems(nested)
			return cloned
		}
		return redact(value)
	default:
		return raw
	}
}

func livePlaylistProgramItemsJSON(items []livePlaylistProgramItemModel) (string, error) {
	requestItems := make([]livePlaylistProgramItemRequest, 0, len(items))
	for i, item := range items {
		if item.ItemName.IsNull() || item.ItemName.IsUnknown() ||
			item.ResourceType.IsNull() || item.ResourceType.IsUnknown() ||
			item.ResourceValue.IsNull() || item.ResourceValue.IsUnknown() {
			return "", fmt.Errorf("program_items[%d] must have known item_name, resource_type and resource_value values", i)
		}
		requestItems = append(requestItems, livePlaylistProgramItemRequest{
			ItemName:      item.ItemName.ValueString(),
			ResourceType:  item.ResourceType.ValueString(),
			ResourceValue: item.ResourceValue.ValueString(),
		})
	}
	encoded, err := json.Marshal(requestItems)
	if err != nil {
		return "", fmt.Errorf("encoding program items: %w", err)
	}
	return string(encoded), nil
}

func livePlaylistProgramConfigJSON(programName types.String, repeatNumber types.Int64) (string, error) {
	config := livePlaylistProgramConfigRequest{}
	empty := true
	if !programName.IsNull() && !programName.IsUnknown() {
		name := programName.ValueString()
		config.ProgramName = &name
		empty = false
	}
	if !repeatNumber.IsNull() && !repeatNumber.IsUnknown() {
		number := repeatNumber.ValueInt64()
		config.RepeatNumber = &number
		empty = false
	}
	if empty {
		return "", nil
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("encoding program config: %w", err)
	}
	return string(encoded), nil
}

func livePlaylistProgramConfigChanged(plan, state livePlaylistResourceModel) bool {
	if !plan.ProgramName.IsUnknown() && !plan.ProgramName.Equal(state.ProgramName) {
		return true
	}
	if !plan.RepeatNumber.IsUnknown() && !plan.RepeatNumber.Equal(state.RepeatNumber) {
		return true
	}
	return false
}

func livePlaylistProgramItemsEqual(plan, state []livePlaylistProgramItemModel) bool {
	if len(plan) != len(state) {
		return false
	}
	for i := range plan {
		if plan[i].ItemName.ValueString() != state[i].ItemName.ValueString() ||
			plan[i].ResourceType.ValueString() != state[i].ResourceType.ValueString() ||
			plan[i].ResourceValue.ValueString() != state[i].ResourceValue.ValueString() {
			return false
		}
	}
	return true
}

func livePlaylistFailedItems(response map[string]interface{}) ([]string, error) {
	itemsNode, ok := response["Items"].(map[string]interface{})
	if !ok {
		return nil, nil
	}
	failed, err := livePlaylistResponseList(itemsNode, "FailedItems", "FailedItem")
	if err != nil {
		return nil, fmt.Errorf("parsing failed items: %w", err)
	}
	if len(failed) == 0 {
		return nil, nil
	}
	descriptions := make([]string, 0, len(failed))
	for _, item := range failed {
		name, _ := livePlaylistRawString(item, "ItemName")
		id, _ := livePlaylistRawString(item, "ItemId")
		switch {
		case name != "" && id != "":
			descriptions = append(descriptions, fmt.Sprintf("%s (%s)", name, id))
		case name != "":
			descriptions = append(descriptions, name)
		case id != "":
			descriptions = append(descriptions, id)
		default:
			descriptions = append(descriptions, "unknown item")
		}
	}
	return descriptions, nil
}

func livePlaylistDescribe(ctx context.Context, client *tfclient.AliyunClient, id string) (livePlaylistResourceModel, bool, error) {
	entry, found, err := livePlaylistFind(ctx, client, id)
	if err != nil || !found {
		return livePlaylistResourceModel{}, found, err
	}

	model := livePlaylistResourceModel{
		CasterId:     types.StringNull(),
		ProgramName:  types.StringNull(),
		RepeatNumber: types.Int64Value(0),
		Status:       types.StringNull(),
	}
	if value, ok := livePlaylistRawString(entry, "CasterId"); ok && value != "" {
		model.CasterId = types.StringValue(value)
	}
	if value, ok := livePlaylistRawString(entry, "ProgramName"); ok && value != "" {
		model.ProgramName = types.StringValue(value)
	}
	if value, ok, err := livePlaylistRawInt64(entry, "RepeatNumber"); err != nil {
		return livePlaylistResourceModel{}, false, fmt.Errorf("ListPlaylist returned an invalid RepeatNumber for playlist %s: %w", id, err)
	} else if ok {
		model.RepeatNumber = types.Int64Value(value)
	}
	statusValue, ok, err := livePlaylistRawInt64(entry, "Status")
	if err != nil {
		return livePlaylistResourceModel{}, false, fmt.Errorf("ListPlaylist returned an invalid Status for playlist %s: %w", id, err)
	}
	if !ok {
		return livePlaylistResourceModel{}, false, fmt.Errorf("ListPlaylist returned playlist %s without Status", id)
	}
	status, err := livePlaylistStatusFromAPI(statusValue)
	if err != nil {
		return livePlaylistResourceModel{}, false, fmt.Errorf("ListPlaylist returned playlist %s with %w", id, err)
	}
	model.Status = types.StringValue(status)

	items, err := livePlaylistListItems(ctx, client, id)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeNotFound}) {
			return livePlaylistResourceModel{}, false, nil
		}
		return livePlaylistResourceModel{}, false, fmt.Errorf("calling %s for playlist %s: %w", livePlaylistActionListPlaylistItems, id, err)
	}
	model.ProgramItems = items
	return model, true, nil
}

func livePlaylistFind(ctx context.Context, client *tfclient.AliyunClient, id string) (map[string]interface{}, bool, error) {
	seen := make(map[string]struct{})
	totalCount := int64(0)
	for page := 1; page <= livePlaylistMaxPages; page++ {
		request := map[string]interface{}{
			"RegionId":  client.RegionId,
			"ProgramId": id,
			"Page":      page,
			"PageSize":  livePlaylistPageSize,
		}
		response, err := livePlaylistRpcPost(ctx, client, livePlaylistActionListPlaylist, request, helper.DefaultReadPolicy())
		if err != nil {
			if errs.IsExpectedErrors(err, []string{livePlaylistErrorCodeNotFound}) {
				return nil, false, nil
			}
			return nil, false, err
		}
		entries, err := livePlaylistResponseList(response, "ProgramList", "Program")
		if err != nil {
			return nil, false, err
		}
		added := 0
		for _, entry := range entries {
			programID, _ := livePlaylistRawString(entry, "ProgramId")
			if programID == "" {
				return nil, false, fmt.Errorf("ListPlaylist returned a playlist without ProgramId")
			}
			if programID == id {
				return entry, true, nil
			}
			if _, ok := seen[programID]; ok {
				continue
			}
			seen[programID] = struct{}{}
			added++
		}
		total, hasTotal, err := livePlaylistRawInt64(response, "Total")
		if err != nil {
			return nil, false, fmt.Errorf("ListPlaylist returned an invalid Total: %w", err)
		}
		if hasTotal && total > totalCount {
			totalCount = total
		}
		collected := int64(len(seen))
		if len(entries) == 0 {
			return nil, false, nil
		}
		if added == 0 {
			return nil, false, fmt.Errorf("ListPlaylist returned a page without new playlists while searching for %s although Total is %d and only %d unique playlists were read; pagination did not advance", id, totalCount, collected)
		}
		if len(entries) < livePlaylistPageSize && (!hasTotal || collected >= totalCount) {
			return nil, false, nil
		}
	}
	return nil, false, fmt.Errorf("ListPlaylist did not return playlist %s within %d pages", id, livePlaylistMaxPages)
}

func livePlaylistListItems(ctx context.Context, client *tfclient.AliyunClient, id string) ([]livePlaylistProgramItemModel, error) {
	request := map[string]interface{}{
		"RegionId":  client.RegionId,
		"ProgramId": id,
	}
	response, err := livePlaylistRpcPost(ctx, client, livePlaylistActionListPlaylistItems, request, helper.DefaultReadPolicy())
	if err != nil {
		return nil, err
	}
	entries, err := livePlaylistResponseList(response, "ProgramItems", "ProgramItem")
	if err != nil {
		return nil, err
	}
	items := make([]livePlaylistProgramItemModel, 0, len(entries))
	for i, entry := range entries {
		entryProgramID, _ := livePlaylistRawString(entry, "ProgramId")
		if entryProgramID == "" {
			return nil, fmt.Errorf("ListPlaylistItems returned an item without ProgramId for playlist %s at index %d", id, i)
		}
		if entryProgramID != id {
			continue
		}
		item := livePlaylistProgramItemModel{
			ItemName:      types.StringNull(),
			ResourceType:  types.StringNull(),
			ResourceValue: types.StringNull(),
			ProgramItemId: types.StringNull(),
			Index:         types.Int64Null(),
		}
		if value, ok := livePlaylistRawString(entry, "ProgramItemName"); ok && value != "" {
			item.ItemName = types.StringValue(value)
		}
		if value, ok := livePlaylistRawString(entry, "ResourceType"); ok && value != "" {
			item.ResourceType = types.StringValue(value)
		}
		if value, ok := livePlaylistRawString(entry, "ResourceValue"); ok && value != "" {
			item.ResourceValue = types.StringValue(value)
		}
		if value, ok := livePlaylistRawString(entry, "ProgramItemId"); ok && value != "" {
			item.ProgramItemId = types.StringValue(value)
		}
		if value, ok, err := livePlaylistRawInt64(entry, "Index"); err != nil {
			return nil, fmt.Errorf("ListPlaylistItems returned an invalid Index for playlist %s item %d: %w", id, i, err)
		} else if ok {
			item.Index = types.Int64Value(value)
		}
		items = append(items, item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Index.IsNull() {
			return false
		}
		if items[j].Index.IsNull() {
			return true
		}
		return items[i].Index.ValueInt64() < items[j].Index.ValueInt64()
	})
	return items, nil
}

func livePlaylistStatusFromAPI(value int64) (string, error) {
	switch value {
	case 0:
		return livePlaylistStatusStopped, nil
	case 1:
		return livePlaylistStatusRunning, nil
	default:
		return "", fmt.Errorf("unexpected playlist status %d", value)
	}
}

func livePlaylistResponseList(response map[string]interface{}, keys ...string) ([]map[string]interface{}, error) {
	if response == nil {
		return nil, fmt.Errorf("the API returned an empty response")
	}
	var raw interface{}
	foundKey := ""
	for _, key := range keys {
		if value, ok := response[key]; ok && value != nil {
			raw = value
			foundKey = key
			break
		}
	}
	if raw == nil {
		return nil, nil
	}
	switch value := raw.(type) {
	case []interface{}:
		entries := make([]map[string]interface{}, 0, len(value))
		for i, item := range value {
			entry, ok := item.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("%s returned an unexpected element type %T at index %d", foundKey, item, i)
			}
			entries = append(entries, entry)
		}
		return entries, nil
	case map[string]interface{}:
		if len(value) == 0 {
			return nil, nil
		}
		for _, key := range keys {
			if nested, ok := value[key]; ok && nested != nil {
				if list, ok := nested.([]interface{}); ok {
					entries := make([]map[string]interface{}, 0, len(list))
					for i, item := range list {
						entry, ok := item.(map[string]interface{})
						if !ok {
							return nil, fmt.Errorf("%s.%s returned an unexpected element type %T at index %d", foundKey, key, item, i)
						}
						entries = append(entries, entry)
					}
					return entries, nil
				}
			}
		}
		return []map[string]interface{}{value}, nil
	default:
		return nil, fmt.Errorf("%s returned an unexpected type %T", foundKey, raw)
	}
}

func livePlaylistRawString(object map[string]interface{}, key string) (string, bool) {
	value, ok := object[key]
	if !ok || value == nil {
		return "", false
	}
	if text, ok := value.(string); ok {
		return text, true
	}
	return fmt.Sprint(value), true
}

func livePlaylistRawInt64(object map[string]interface{}, key string) (int64, bool, error) {
	value, ok := object[key]
	if !ok || value == nil {
		return 0, false, nil
	}
	switch typed := value.(type) {
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) || typed != math.Trunc(typed) || typed > math.MaxInt64 || typed < math.MinInt64 {
			return 0, true, fmt.Errorf("%s has invalid integer value %v", key, typed)
		}
		return int64(typed), true, nil
	case float32:
		converted := float64(typed)
		if math.IsNaN(converted) || math.IsInf(converted, 0) || converted != math.Trunc(converted) {
			return 0, true, fmt.Errorf("%s has invalid integer value %v", key, typed)
		}
		return int64(converted), true, nil
	case json.Number:
		parsed, err := typed.Int64()
		if err != nil {
			return 0, true, fmt.Errorf("%s has invalid integer value %q", key, typed)
		}
		return parsed, true, nil
	case int:
		return int64(typed), true, nil
	case int32:
		return int64(typed), true, nil
	case int64:
		return typed, true, nil
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, true, fmt.Errorf("%s has invalid integer value %q", key, typed)
		}
		return parsed, true, nil
	default:
		return 0, true, fmt.Errorf("%s has unsupported type %T", key, value)
	}
}
