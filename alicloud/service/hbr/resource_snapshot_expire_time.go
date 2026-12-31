package hbr

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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

const snapshotExpireTimeTypeName = "alicloud_hbr_snapshot_expire_time"

var (
	_ resource.Resource                   = &snapshotExpireTimeResource{}
	_ resource.ResourceWithConfigure      = &snapshotExpireTimeResource{}
	_ resource.ResourceWithImportState    = &snapshotExpireTimeResource{}
	_ resource.ResourceWithValidateConfig = &snapshotExpireTimeResource{}
)

func NewSnapshotExpireTimeResource() resource.Resource {
	return &snapshotExpireTimeResource{}
}

type snapshotExpireTimeResource struct {
	fwadapt.ResourceBase
}

type snapshotExpireTimeResourceModel struct {
	Id                  types.String   `tfsdk:"id"`
	VaultId             types.String   `tfsdk:"vault_id"`
	SnapshotId          types.String   `tfsdk:"snapshot_id"`
	SourceType          types.String   `tfsdk:"source_type"`
	ProtectedResourceId types.String   `tfsdk:"protected_resource_id"`
	ExpireTime          types.Int64    `tfsdk:"expire_time"`
	EffectiveExpireTime types.Int64    `tfsdk:"effective_expire_time"`
	CompleteTime        types.Int64    `tfsdk:"complete_time"`
	Timeouts            timeouts.Value `tfsdk:"timeouts"`
}

func (r *snapshotExpireTimeResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = snapshotExpireTimeTypeName
}

func (r *snapshotExpireTimeResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the expiration time of an existing HBR backup snapshot. Destroying this resource only removes it from Terraform state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"vault_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"snapshot_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"source_type": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf("NAS", "COMMON_FILE_SYSTEM", "CPFS", "ECS_FILE", "COMMON_NAS", "File", "OSS"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"protected_resource_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"expire_time": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"effective_expire_time": schema.Int64Attribute{
				Computed: true,
			},
			"complete_time": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
			}),
		},
	}
}

func (r *snapshotExpireTimeResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config snapshotExpireTimeResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.ExpireTime.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("expire_time"), "Missing required argument", "expire_time must be configured as a Unix timestamp in seconds.")
	}
}

func (r *snapshotExpireTimeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan snapshotExpireTimeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	createTimeout, diags := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	plan.Id = types.StringValue(snapshotExpireTimeId(plan.VaultId.ValueString(), plan.SnapshotId.ValueString(), plan.SourceType.ValueString(), plan.ProtectedResourceId.ValueString()))
	state, found, err := r.readSnapshot(opCtx, plan, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s before Create: calling ListSnapshots", snapshotExpireTimeTypeName), err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s before Create", snapshotExpireTimeTypeName), fmt.Sprintf("Snapshot %q was not returned by ListSnapshots.", plan.SnapshotId.ValueString()))
		return
	}
	if state.CompleteTime.IsNull() || state.CompleteTime.IsUnknown() {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s before Create", snapshotExpireTimeTypeName), "ListSnapshots did not return CompleteTime, so the effective expiration day cannot be computed.")
		return
	}
	plan.CompleteTime = state.CompleteTime
	if err := r.updateExpireTime(opCtx, plan, deadline); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: calling UpdateSnapshotExpireTime", snapshotExpireTimeTypeName), err.Error())
		return
	}
	state, found, err = r.readSnapshot(opCtx, plan, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after Create: calling ListSnapshots", snapshotExpireTimeTypeName), err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after Create", snapshotExpireTimeTypeName), fmt.Sprintf("Snapshot %q was not returned by ListSnapshots after its expiration time was updated.", plan.SnapshotId.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *snapshotExpireTimeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var prior snapshotExpireTimeResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	readTimeout, diags := prior.Timeouts.Read(ctx, 5*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	state, found, err := r.readSnapshot(opCtx, prior, deadline)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: calling ListSnapshots", snapshotExpireTimeTypeName), err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *snapshotExpireTimeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, prior snapshotExpireTimeResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}
	updateTimeout, diags := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	plan.Id = prior.Id
	if !plan.ExpireTime.Equal(prior.ExpireTime) {
		if err := r.updateExpireTime(opCtx, plan, deadline); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: calling UpdateSnapshotExpireTime", snapshotExpireTimeTypeName), err.Error())
			return
		}
	}
	state, found, err := r.readSnapshot(opCtx, plan, deadline)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after Update: calling ListSnapshots", snapshotExpireTimeTypeName), err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after Update", snapshotExpireTimeTypeName), fmt.Sprintf("Snapshot %q was not returned by ListSnapshots after its expiration time was updated.", plan.SnapshotId.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *snapshotExpireTimeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *snapshotExpireTimeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := parseSnapshotExpireTimeId(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *snapshotExpireTimeResource) updateExpireTime(ctx context.Context, model snapshotExpireTimeResourceModel, deadline time.Time) error {
	action := "UpdateSnapshotExpireTime"
	request := map[string]interface{}{
		"VaultId":    model.VaultId.ValueString(),
		"SnapshotId": model.SnapshotId.ValueString(),
		"SourceType": model.SourceType.ValueString(),
		"ExpireTime": model.ExpireTime.ValueInt64(),
	}
	response, err := helper.RetryWithPolicy(ctx, r.Meta().GetRetryTimeout(time.Until(deadline)), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RpcPostWithContextUseNumber(ctx, "hbr", "2017-09-08", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return errs.WrapErrorf(err, errs.DefaultErrorMsg, model.Id.ValueString(), action, errs.AlibabaCloudSdkGoERROR)
	}
	if success, ok := response["Success"].(bool); ok && !success {
		return fmt.Errorf("%s failed for %s: code=%v message=%v", action, model.Id.ValueString(), response["Code"], response["Message"])
	}
	return nil
}

func (r *snapshotExpireTimeResource) readSnapshot(ctx context.Context, prior snapshotExpireTimeResourceModel, deadline time.Time) (snapshotExpireTimeResourceModel, bool, error) {
	identity, err := parseSnapshotExpireTimeId(prior.Id.ValueString())
	if err != nil {
		return snapshotExpireTimeResourceModel{}, false, err
	}
	items, err := listProtectedResourceSnapshots(ctx, r.Meta(), map[string]interface{}{
		"SourceType":          identity.sourceType,
		"ProtectedResourceId": identity.protectedResourceId,
		"VaultId":             identity.vaultId,
	}, deadline)
	if err != nil {
		return snapshotExpireTimeResourceModel{}, false, errs.WrapErrorf(err, errs.DefaultErrorMsg, prior.Id.ValueString(), "ListSnapshots", errs.AlibabaCloudSdkGoERROR)
	}
	for _, item := range items {
		if hbrString(item, "SnapshotId") != identity.snapshotId {
			continue
		}
		expireTime := hbrInt64(item, "ExpireTime")
		completeTime := hbrInt64(item, "CompleteTime")
		if expireTime.IsNull() || expireTime.IsUnknown() {
			return snapshotExpireTimeResourceModel{}, false, fmt.Errorf("ListSnapshots returned snapshot %q without a valid ExpireTime", identity.snapshotId)
		}
		if completeTime.IsNull() || completeTime.IsUnknown() {
			return snapshotExpireTimeResourceModel{}, false, fmt.Errorf("ListSnapshots returned snapshot %q without a valid CompleteTime", identity.snapshotId)
		}
		configuredExpireTime := prior.ExpireTime
		if configuredExpireTime.IsNull() || configuredExpireTime.IsUnknown() {
			configuredExpireTime = expireTime
		}
		return snapshotExpireTimeResourceModel{
			Id:                  types.StringValue(snapshotExpireTimeId(identity.vaultId, identity.snapshotId, identity.sourceType, identity.protectedResourceId)),
			VaultId:             types.StringValue(identity.vaultId),
			SnapshotId:          types.StringValue(identity.snapshotId),
			SourceType:          types.StringValue(identity.sourceType),
			ProtectedResourceId: types.StringValue(identity.protectedResourceId),
			ExpireTime:          configuredExpireTime,
			EffectiveExpireTime: expireTime,
			CompleteTime:        completeTime,
			Timeouts:            prior.Timeouts,
		}, true, nil
	}
	return snapshotExpireTimeResourceModel{}, false, nil
}

type snapshotExpireTimeIdentity struct {
	vaultId             string
	snapshotId          string
	sourceType          string
	protectedResourceId string
}

func snapshotExpireTimeId(vaultId, snapshotId, sourceType, protectedResourceId string) string {
	return strings.Join([]string{vaultId, snapshotId, sourceType, protectedResourceId}, ":")
}

func parseSnapshotExpireTimeId(id string) (snapshotExpireTimeIdentity, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 4 || parts[0] == "" || parts[1] == "" || parts[2] == "" || parts[3] == "" {
		return snapshotExpireTimeIdentity{}, fmt.Errorf("invalid Resource Id %q; expected <vault_id>:<snapshot_id>:<source_type>:<protected_resource_id>", id)
	}
	return snapshotExpireTimeIdentity{vaultId: parts[0], snapshotId: parts[1], sourceType: parts[2], protectedResourceId: parts[3]}, nil
}
