package bailian

import (
	"context"
	"fmt"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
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

const bailianModelPermissionTypeName = "alicloud_bailian_model_permission"

var (
	_ resource.Resource                = &bailianModelPermissionResource{}
	_ resource.ResourceWithImportState = &bailianModelPermissionResource{}
)

func NewBailianModelPermissionResource() resource.Resource {
	return &bailianModelPermissionResource{}
}

type bailianModelPermissionResource struct {
	fwadapt.ResourceBase
}

// bailianModelPermissionEntry is the per-element shape of the models list. A
// plain list attribute with an object element type is used because protocol v5
// cannot express nested attributes (the canonical fwadapt list-of-objects
// pattern), mirroring data_source_metric_list.
type bailianModelPermissionEntry struct {
	Model     types.String `tfsdk:"model"`
	Inference types.Bool   `tfsdk:"inference"`
	FineTune  types.Bool   `tfsdk:"fine_tune"`
	Deploy    types.Bool   `tfsdk:"deploy"`
}

var bailianModelPermissionAttrTypes = map[string]attr.Type{
	"model":     types.StringType,
	"inference": types.BoolType,
	"fine_tune": types.BoolType,
	"deploy":    types.BoolType,
}

var bailianModelPermissionObjectType = types.ObjectType{AttrTypes: bailianModelPermissionAttrTypes}

type bailianModelPermissionResourceModel struct {
	Id                types.String `tfsdk:"id"`
	WorkspaceId       types.String `tfsdk:"workspace_id"`
	AccessAllEntities types.String `tfsdk:"access_all_entities"`
	Models            types.List   `tfsdk:"models"`
}

func (r *bailianModelPermissionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = bailianModelPermissionTypeName
}

func (r *bailianModelPermissionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Model Studio (百炼) model permission resource. Model permissions are scoped per workspace, so the resource id is the `workspace_id` and there is at most one configuration per workspace. Create and update call UpdateModelPermissions with the full per-model list; read uses ListModelPermissions. The Model Studio permission APIs are only available in cn-beijing.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The resource id, equal to the workspace_id (model permissions are per workspace).",
			},
			"workspace_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The workspace id. Model permissions are scoped per workspace. Changing this creates a new resource.",
			},
			"access_all_entities": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf("OPEN", "CLOSE", "KEEP"),
				},
				Description: "One-shot bulk-action trigger: `OPEN` grants all models, `CLOSE` revokes every model not granted by a `models` entry, `KEEP` keeps per-model grants (default). `CLOSE` is a default deny, not a revoke-all: the `models` entries are still applied alongside it, so a listed model keeps the actions set to true — `CLOSE` with `models` expresses authorizing exactly the listed grants. ListModelPermissions does not return this value, so it is preserved from configuration across refresh; set it then change or remove it to perform the action again. When omitted, no bulk action is sent (KEEP). To revoke every model permission, destroy the resource: delete issues the bulk `CLOSE` action alone and clears all grants.",
			},
			"models": schema.ListAttribute{
				Required:    true,
				ElementType: bailianModelPermissionObjectType,
				Validators: []validator.List{
					bailianNoEmptyList{advice: "List at least one model: `models` entries are the per-model grants and an empty list cannot be expressed on the wire. To revoke every model permission, destroy the resource — its delete issues the bulk `CLOSE` action alone and clears all grants."},
				},
				Description: "The per-model permission list. Each element has: model, inference, fine_tune, deploy. An explicitly empty list is rejected: the flat formData wire format drops empty entries, so an empty `models` cannot be expressed. An entry with every action false expresses an explicitly revoked model; entries are applied alongside `access_all_entities`, so with `CLOSE` the listed grants are kept and every other model is revoked. To revoke every model permission, destroy the resource. The list always mirrors the configuration: a model granted out of band never enters it and never drifts the state — add an entry for it to manage it, or revoke it with an all-false entry or a `CLOSE` apply.",
			},
		},
	}
}

func (r *bailianModelPermissionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bailianModelPermissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	workspaceId := plan.WorkspaceId.ValueString()
	models, err := bailianBuildPermissionModels(ctx, plan.Models)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing models", bailianModelPermissionTypeName),
			err.Error(),
		)
		return
	}
	if err := bailianUpdateModelPermissions(client, workspaceId, plan.AccessAllEntities.ValueString(), models); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling UpdateModelPermissions", bailianModelPermissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "UpdateModelPermissions", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// The remote permissions exist from here on. Persist the workspace
	// identity and the safely persistable plan fields immediately, before the
	// ListModelPermissions read-back, so a read-back failure (network,
	// permission or response-parsing error) leaves Terraform managing the
	// object with a known id/workspace_id instead of returning with an empty
	// state — without the saved identity a later removal of the configuration
	// could not locate the workspace to revoke the granted permissions (P1,
	// review 263297874). The failed apply still surfaces the original error;
	// no permissions are rolled back, because revoking everything here would
	// destroy grants made outside this resource too. A successful read-back
	// replaces the whole state below.
	resp.Diagnostics.Append(resp.State.Set(ctx, bailianModelPermissionCreateFallback(plan, workspaceId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, err := bailianPermissionRefreshState(ctx, client, workspaceId, plan.Models)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListModelPermissions", bailianModelPermissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	state.Id = types.StringValue(workspaceId)
	state.WorkspaceId = plan.WorkspaceId
	// access_all_entities is not returned by ListModelPermissions; mirror the
	// configured value so the state is stable across refresh.
	state.AccessAllEntities = plan.AccessAllEntities
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *bailianModelPermissionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bailianModelPermissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId := state.WorkspaceId.ValueString()
	if workspaceId == "" {
		workspaceId = state.Id.ValueString()
	}
	model, err := bailianPermissionRefreshState(ctx, r.Meta(), workspaceId, state.Models)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListModelPermissions", bailianModelPermissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model.Id = state.Id
	// workspace_id equals id for this resource (model permissions are scoped
	// per workspace). After import only id is populated, so recover workspace_id
	// from the id-derived workspace id so ImportStateVerify sees a stable value.
	if state.WorkspaceId.IsNull() && workspaceId != "" {
		model.WorkspaceId = types.StringValue(workspaceId)
	} else {
		model.WorkspaceId = state.WorkspaceId
	}
	// access_all_entities is write-only; preserve the configured value. The
	// models list merges the AUTHORIZED response with the prior state list, so
	// an all-false entry persists instead of drifting (F-05); response-only
	// models stay out of the list in every mode (F-01, F-03).
	model.AccessAllEntities = state.AccessAllEntities
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianModelPermissionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bailianModelPermissionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	workspaceId := plan.WorkspaceId.ValueString()
	models, err := bailianBuildPermissionModels(ctx, plan.Models)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing models", bailianModelPermissionTypeName),
			err.Error(),
		)
		return
	}
	if err := bailianUpdateModelPermissions(client, workspaceId, plan.AccessAllEntities.ValueString(), models); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateModelPermissions", bailianModelPermissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "UpdateModelPermissions", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, err := bailianPermissionRefreshState(ctx, client, workspaceId, plan.Models)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListModelPermissions", bailianModelPermissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "ListModelPermissions", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model.Id = plan.Id
	model.WorkspaceId = plan.WorkspaceId
	model.AccessAllEntities = plan.AccessAllEntities
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianModelPermissionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bailianModelPermissionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId := state.WorkspaceId.ValueString()
	if workspaceId == "" {
		workspaceId = state.Id.ValueString()
	}
	// Revoke all model permissions for the workspace via the CLOSE bulk action.
	// The idempotent-absence decision lives in RevokeModelPermissions so it is
	// unit-testable at request level: only the API's own explicit NotFound
	// family converges to done, while the 403 10110438 permission denial stays
	// a real error (P1, review 263086728; 2026-12 conservative ruling).
	if err := NewService(r.Meta()).RevokeModelPermissions(workspaceId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling UpdateModelPermissions", bailianModelPermissionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceId, "UpdateModelPermissions", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *bailianModelPermissionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// bailianModelPermissionCreateFallback builds the state persisted right
// after UpdateModelPermissions succeeded in Create, before the
// ListModelPermissions read-back: the workspace id (model permissions are
// scoped per workspace, so it is the resource id) plus the known plan fields,
// with unknown placeholders normalized to null by the bailianKnown* helpers
// (the framework rejects an unknown in a persisted state, and a types.String
// zero value can be unknown). access_all_entities is not returned by
// ListModelPermissions, so mirroring the configured value here also keeps the
// fallback consistent with what a successful read-back would persist. A
// successful read-back replaces the whole state; this state only survives
// when the read-back fails, which is exactly the P1 case (review 263297874):
// the apply errors but Terraform keeps managing the workspace's permissions,
// so a later destroy can revoke them.
func bailianModelPermissionCreateFallback(plan bailianModelPermissionResourceModel, workspaceId string) bailianModelPermissionResourceModel {
	return bailianModelPermissionResourceModel{
		Id:                types.StringValue(workspaceId),
		WorkspaceId:       bailianKnownString(plan.WorkspaceId),
		AccessAllEntities: bailianKnownString(plan.AccessAllEntities),
		Models:            bailianKnownList(plan.Models),
	}
}

// bailianPermissionRefreshState reads ListModelPermissions for a workspace and
// builds the resource model, merging the response with the prior models list
// from the plan or state (see bailianPermissionMergeModels). It does not
// populate id/workspace_id/access_all_entities; the caller overlays those from
// plan/state.
func bailianPermissionRefreshState(ctx context.Context, client *connectivity.AliyunClient, workspaceId string, prior types.List) (*bailianModelPermissionResourceModel, error) {
	items, err := NewService(client).ListModelPermissions(workspaceId)
	if err != nil {
		return nil, err
	}
	logs.AddDebug("bailianPermissionRefreshState", items)

	values := bailianPermissionMergeModels(prior, items)
	list, diags := types.ListValue(bailianModelPermissionObjectType, values)
	if diags.HasError() {
		return nil, fmt.Errorf("building models list: %v", diags.Errors())
	}
	return &bailianModelPermissionResourceModel{
		Models: list,
	}, nil
}

// bailianPermissionMergeModels merges the ListModelPermissions response into
// the prior models list from the plan or state, and the result is always
// exactly the configured entries — never more. The read uses
// authorizationScope=AUTHORIZED, which returns only models with a granted
// action, so an entry whose permissions are all false is absent from the
// response; such an entry persists with all permissions false — matching what
// the server holds — instead of disappearing from the state, which would
// leave config≠state on every plan (F-05). Response-only models are never
// appended, in every access_all_entities mode: appending them under non-OPEN
// made state.models exceed plan.models — apply terminated with "Provider
// produced inconsistent result after apply (.models: new element has
// appeared)" while the out-of-band grant itself was never revoked (F-01,
// reproduced on real cloud cn-beijing) — and under OPEN the bulk action
// grants every model, so the appended models were the bulk action's own
// product and every apply failed differently (F-03). Out-of-band grants are
// therefore unmanaged: they never drift the state, and revoking them takes an
// explicit all-false entry, a CLOSE apply, or destroying the resource. A null
// prior (import) has no configuration to mirror and reduces to the response
// alone. The prior order leads, keeping the state list stable relative to
// configuration.
func bailianPermissionMergeModels(prior types.List, items []map[string]interface{}) []attr.Value {
	listed := make(map[string]map[string]interface{}, len(items))
	for _, item := range items {
		listed[bailianString(item, "model").ValueString()] = item
	}
	values := make([]attr.Value, 0, len(prior.Elements()))
	for _, el := range prior.Elements() {
		obj, ok := el.(types.Object)
		if !ok {
			continue
		}
		model, _ := obj.Attributes()["model"].(types.String)
		name := model.ValueString()
		item, found := listed[name]
		if found && name != "" {
			values = append(values, bailianPermissionListedValue(item))
			continue
		}
		// Not in the AUTHORIZED response: every action is revoked, so persist
		// the entry as all-false instead of dropping it (F-05).
		values = append(values, types.ObjectValueMust(bailianModelPermissionAttrTypes, map[string]attr.Value{
			"model":     model,
			"inference": types.BoolValue(false),
			"fine_tune": types.BoolValue(false),
			"deploy":    types.BoolValue(false),
		}))
	}
	if prior.IsNull() {
		// Import path: no configuration to mirror, so the response alone is
		// the state.
		for _, item := range items {
			values = append(values, bailianPermissionListedValue(item))
		}
	}
	return values
}

// bailianPermissionListedValue maps one ListModelPermissions item onto the
// models element object shape.
func bailianPermissionListedValue(item map[string]interface{}) attr.Value {
	perms, _ := item["permissions"].(map[string]interface{})
	return types.ObjectValueMust(bailianModelPermissionAttrTypes, map[string]attr.Value{
		"model":     bailianString(item, "model"),
		"inference": bailianBoolDefaultFalse(perms, "inference"),
		"fine_tune": bailianBoolDefaultFalse(perms, "fineTune"),
		"deploy":    bailianBoolDefaultFalse(perms, "deploy"),
	})
}

// bailianBuildPermissionModels converts the configured models list into the
// formData payload expected by UpdateModelPermissions.
func bailianBuildPermissionModels(ctx context.Context, list types.List) ([]map[string]interface{}, error) {
	elements := list.Elements()
	out := make([]map[string]interface{}, 0, len(elements))
	for _, el := range elements {
		// Model permissions are stored as a list of plain objects (protocol v5
		// cannot express nested attributes, mirroring data_source_metric_list).
		// Read each object's attribute map directly instead of relying on
		// Object.As, so the field extraction stays explicit and matches the
		// declared bailianModelPermissionAttrTypes shape.
		obj, ok := el.(types.Object)
		if !ok {
			return nil, fmt.Errorf("parsing models block: expected object element, got %T", el)
		}
		attrs := obj.Attributes()
		var entry bailianModelPermissionEntry
		if v, ok := attrs["model"].(types.String); ok {
			entry.Model = v
		}
		if v, ok := attrs["inference"].(types.Bool); ok {
			entry.Inference = v
		}
		if v, ok := attrs["fine_tune"].(types.Bool); ok {
			entry.FineTune = v
		}
		if v, ok := attrs["deploy"].(types.Bool); ok {
			entry.Deploy = v
		}
		out = append(out, map[string]interface{}{
			"model":     entry.Model.ValueString(),
			"inference": entry.Inference.ValueBool(),
			"fineTune":  entry.FineTune.ValueBool(),
			"deploy":    entry.Deploy.ValueBool(),
		})
	}
	return out, nil
}
