package paiworkspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	paiWorkspaceResourceTypeName = "alicloud_pai_workspace_resource"
	paiWorkspaceResourceProduct  = "AIWorkSpace"
	paiWorkspaceResourceVersion  = "2021-02-04"
	// The workspace resource collection path; DeleteWorkspaceResource and
	// CreateWorkspaceResource share it and only the HTTP method and parameters
	// differ.
	paiWorkspaceResourcePathFormat = "/api/v1/workspaces/%s/resources"
	// ListResources is the public read path; GetResource is a private API and must
	// not back this resource.
	paiWorkspaceResourceListPath = "/api/v1/resources"

	paiWorkspaceResourceCreateTimeout = 5 * time.Minute
	paiWorkspaceResourceUpdateTimeout = 3 * time.Minute
	paiWorkspaceResourceReadTimeout   = 3 * time.Minute
	paiWorkspaceResourceDeleteTimeout = 3 * time.Minute

	paiWorkspaceResourceListPageSize = 100
	paiWorkspaceResourceListMaxPages = 1000
)

// CreateWorkspaceResource couples the created resource to the workspace, while
// MaxCompute and the SelfManaged* cluster types attach an existing resource.
const (
	paiWorkspaceResourceOptionCreateAndAttach = "CreateAndAttach"
	paiWorkspaceResourceOptionAttach          = "Attach"
	paiWorkspaceResourceOptionDetach          = "Detach"
	paiWorkspaceResourceOptionDetachAndDelete = "DetachAndDelete"
)

var (
	_ resource.Resource                = (*paiWorkspaceResourceResource)(nil)
	_ resource.ResourceWithImportState = (*paiWorkspaceResourceResource)(nil)
)

// These AIWorkSpace errors share HTTP 404 with a missing resource but mean the
// caller cannot see the workspace; treating them as missing would drop live
// state or hide a failed delete.
var paiWorkspaceResourceAccessErrorCodes = map[string]struct{}{
	"100700008": {}, // No permission
	"100600006": {}, // Workspace member not found
}

type paiWorkspaceResourceNonEmptyStringValidator struct{}

func (v paiWorkspaceResourceNonEmptyStringValidator) Description(context.Context) string {
	return "group_name must not be an empty or whitespace-only string; omit it to let the server generate one"
}

func (v paiWorkspaceResourceNonEmptyStringValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v paiWorkspaceResourceNonEmptyStringValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if strings.TrimSpace(req.ConfigValue.ValueString()) == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid empty group_name",
			"group_name must not be an empty or whitespace-only string; omit it to let the server generate one.",
		)
	}
}

func NewPaiWorkspaceResourceResource() resource.Resource {
	return &paiWorkspaceResourceResource{}
}

type paiWorkspaceResourceResource struct {
	fwadapt.ResourceBase
}

type paiWorkspaceResourceResourceModel struct {
	Id           types.String `tfsdk:"id"`
	WorkspaceId  types.String `tfsdk:"workspace_id"`
	ResourceType types.String `tfsdk:"resource_type"`
	ResourceId   types.String `tfsdk:"resource_id"`
	Name         types.String `tfsdk:"name"`
	EnvType      types.String `tfsdk:"env_type"`
	GroupName    types.String `tfsdk:"group_name"`
	Spec         types.Map    `tfsdk:"spec"`
	IsDefault    types.Bool   `tfsdk:"is_default"`
	CreateTime   types.String `tfsdk:"create_time"`
}

func (r *paiWorkspaceResourceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = paiWorkspaceResourceTypeName
}

func (r *paiWorkspaceResourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Workspace resource that binds a computing resource to a PAI workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The composite ID of the resource, formatted as `workspace_id:resource_type:resource_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the PAI workspace the resource belongs to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_type": schema.StringAttribute{
				Required:    true,
				Description: "The resource type. Valid values: `MaxCompute`, `DLC`, `ECS`, `Lingjun`, `ACS`, `FLINK`, `SelfManagedAckPro`, `SelfManagedAckLingjun`, `SelfManagedASI`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"MaxCompute", "DLC", "ECS", "Lingjun", "ACS", "FLINK",
						"SelfManagedAckPro", "SelfManagedAckLingjun", "SelfManagedASI",
					),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource returned by CreateWorkspaceResource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The resource name. The name must be 3 to 28 characters long, start with a letter, and contain only letters, digits and underscores. It must be unique in the region. For `MaxCompute`, the name is the project name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"env_type": schema.StringAttribute{
				Required:    true,
				Description: "The environment type. Valid values: `dev`, `prod`.",
				Validators: []validator.String{
					stringvalidator.OneOf("dev", "prod"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"group_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The resource group name, which is unique in the account. It is required for the Attach types: `MaxCompute`, `SelfManagedAckPro`, `SelfManagedAckLingjun` and `SelfManagedASI`; it is also required for the `ECS`, `Lingjun`, `ACS` and `FLINK` types. For the other types it is generated by the server when omitted. It is also the group selector used by in-place `spec` updates; changing it replaces the binding.",
				Validators: []validator.String{
					paiWorkspaceResourceNonEmptyStringValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"spec": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "The resource specification. It is required for the `DLC` public resource group, where the value is `{\"clusterType\": \"share\"}`. Changing this value updates the resource in place through UpdateWorkspaceResource.",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseStateForUnknown(),
				},
			},
			"is_default": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the resource is the default resource of its type in the workspace.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the resource was created, in ISO8601 UTC format.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *paiWorkspaceResourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config paiWorkspaceResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One operation deadline covers the create call and its read-back. Keep
	// group_name from the configuration so a replacement never replays a
	// server-generated value from the previous binding.
	plan = paiWorkspaceResourceCreatePlan(plan, config)
	opCtx, cancel := context.WithTimeout(ctx, paiWorkspaceResourceCreateTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	workspaceId := plan.WorkspaceId.ValueString()
	resourceType := plan.ResourceType.ValueString()

	// group_name is required by the API for the Attach types; the
	// CreateAndAttach types let the server generate one when it is omitted.
	if paiWorkspaceResourceRequiresGroupName(resourceType) {
		if plan.GroupName.IsNull() || plan.GroupName.IsUnknown() || strings.TrimSpace(plan.GroupName.ValueString()) == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("group_name"),
				"Missing group_name",
				fmt.Sprintf("group_name is required when resource_type is %q.", resourceType),
			)
			return
		}
	}

	// CreateWorkspaceResource has no request-correlation token. An uncertain
	// outcome must therefore fail for manual reconciliation instead of adopting
	// a same-name binding that may have been created by another actor.
	body, err := paiWorkspaceResourceCreateBody(plan)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("spec"), "Invalid spec", err.Error())
		return
	}
	action := fmt.Sprintf(paiWorkspaceResourcePathFormat, workspaceId)

	// CreateWorkspaceResource carries no idempotency token, so retries are
	// limited to pre-execution rejections and throttling; autoRetry=false keeps
	// helper.RetryWithPolicy the single owner of retries.
	response, err := helper.RetryWithPolicy(opCtx, paiWorkspaceResourceRemaining(deadline), helper.NonIdempotentWritePolicy(),
		func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaPost(paiWorkspaceResourceProduct, paiWorkspaceResourceVersion, action, nil, nil, body, false)
		})
	logs.AddDebug("CreateWorkspaceResource", response, body)
	if err != nil {
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, paiWorkspaceResourceTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()
		if paiWorkspaceResourceCreateOutcomeUncertain(err) {
			detail += "; the create outcome is unknown and name/env matches cannot prove ownership. Check ListResources, then explicitly import a binding only after confirming it was created by this request"
		} else {
			detail += "; the create was rejected by the service, so no binding from this request was adopted"
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateWorkspaceResource", paiWorkspaceResourceTypeName),
			detail,
		)
		return
	}

	// CreateWorkspaceResource returns Resources[].Id; the rest of the object is not
	// part of the public response contract. A missing Id is uncertain and must not
	// be replaced with a same-name match whose ownership cannot be proven.
	object, ok := paiWorkspaceResourceCreatedObject(response)
	resourceId := ""
	if ok {
		resourceId = paiWorkspaceResourceString(object["Id"])
	}
	if !ok || resourceId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading $.Resources[0].Id", paiWorkspaceResourceTypeName),
			fmt.Sprintf("CreateWorkspaceResource did not return a non-empty Resources[0].Id. Response: %v. Check ListResources, then explicitly import a binding only after confirming it was created by this request", response),
		)
		return
	}
	// The public Create response only promises Resources[].Id, so the state keeps
	// every configured value from the plan and fills the computed attributes from
	// a public ListResources read-back rather than relying on response fields the
	// contract does not promise.
	model, readErr := r.createResultModel(opCtx, plan, resourceId, object)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	if readErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading back with ListResources", paiWorkspaceResourceTypeName),
			errs.WrapErrorf(readErr, errs.DefaultErrorMsg, model.Id.ValueString(), "ListResources", errs.AlibabaCloudSdkGoERROR).Error(),
		)
	}
}

func (r *paiWorkspaceResourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state paiWorkspaceResourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId, resourceType, resourceId, err := paiWorkspaceResourceIdentity(state)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: parsing id", paiWorkspaceResourceTypeName), err.Error())
		return
	}
	// One read deadline bounds the whole pagination scan.
	opCtx, cancel := context.WithTimeout(ctx, paiWorkspaceResourceReadTimeout)
	defer cancel()

	object, err := r.findResourceObject(opCtx, workspaceId, resourceType, resourceId)
	if err != nil {
		// A deleted parent workspace makes ListResources return NotFound
		// (100400027); the binding cannot exist without it, so refresh must
		// converge instead of blocking every plan and destroy.
		if paiWorkspaceResourceIsMissing(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListResources", paiWorkspaceResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "ListResources", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model := paiWorkspaceResourceModelFromObject(workspaceId, resourceType, object, state.Spec)
	model.Id = types.StringValue(paiWorkspaceResourceCompositeId(model.WorkspaceId.ValueString(), model.ResourceType.ValueString(), resourceId))
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *paiWorkspaceResourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state paiWorkspaceResourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId, resourceType, resourceId, err := paiWorkspaceResourceIdentity(state)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: parsing id", paiWorkspaceResourceTypeName), err.Error())
		return
	}
	if plan.Spec.IsUnknown() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid spec", paiWorkspaceResourceTypeName),
			"spec must be known when updating the resource",
		)
		return
	}
	if plan.Spec.IsNull() {
		// spec is Optional+Computed; an omitted or removed spec keeps the state
		// value through UseStateForUnknown, so a null plan has no in-place change.
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, paiWorkspaceResourceUpdateTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if !paiWorkspaceResourceSupportsResourceIds(resourceType) {
		groupName := state.GroupName.ValueString()
		if strings.TrimSpace(groupName) == "" {
			groupName = plan.GroupName.ValueString()
		}
		if strings.TrimSpace(groupName) == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("group_name"),
				"Missing group_name",
				fmt.Sprintf("group_name is empty in state; UpdateWorkspaceResource for resource type %q requires group_name to locate the resource group.", resourceType),
			)
			return
		}
		members, guardErr := r.inspectResourceGroupMembers(opCtx, workspaceId, resourceType, groupName, resourceId)
		if guardErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: listing resource group members", paiWorkspaceResourceTypeName),
				errs.WrapErrorf(guardErr, errs.DefaultErrorMsg, state.Id.ValueString(), "ListResources", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		switch paiWorkspaceResourceEvaluateGroupGuard(members) {
		case paiWorkspaceResourceGroupGuardTargetAbsent:
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: binding not found", paiWorkspaceResourceTypeName),
				fmt.Sprintf("The tracked binding %q is not present in resource group %q; refresh the state before updating.", resourceId, groupName),
			)
			return
		case paiWorkspaceResourceGroupGuardShared:
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: resource group is shared", paiWorkspaceResourceTypeName),
				fmt.Sprintf("UpdateWorkspaceResource for resource type %q locates the resource by group_name %q, which also contains %d other binding(s); refusing to update them in place. Update the group manually or split the bindings first.", resourceType, groupName, members.Count-1),
			)
			return
		}
	}

	body, err := paiWorkspaceResourceUpdateBody(plan, state, resourceType, resourceId)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("spec"), "Invalid update", err.Error())
		return
	}
	action := fmt.Sprintf(paiWorkspaceResourcePathFormat, workspaceId)
	response, err := helper.RetryWithPolicy(opCtx, paiWorkspaceResourceRemaining(deadline), helper.DefaultWritePolicy(),
		func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaPut(paiWorkspaceResourceProduct, paiWorkspaceResourceVersion, action, nil, nil, body, false)
		})
	logs.AddDebug("UpdateWorkspaceResource", response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateWorkspaceResource", paiWorkspaceResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// The PUT response does not promise the resulting Spec. Read the target back
	// within this Update's remaining budget to verify it, while preserving every
	// known or null plan value required by the Framework Update contract.
	object, readErr := r.findResourceObject(opCtx, workspaceId, resourceType, resourceId)
	if readErr != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back with ListResources", paiWorkspaceResourceTypeName),
			errs.WrapErrorf(readErr, errs.DefaultErrorMsg, state.Id.ValueString(), "ListResources", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: binding not found after update", paiWorkspaceResourceTypeName),
			fmt.Sprintf("UpdateWorkspaceResource succeeded but the tracked binding %q was not returned by ListResources; refresh the state before applying again", resourceId),
		)
		return
	}
	model, driftErr := paiWorkspaceResourceModelFromUpdateReadback(plan, resourceId, object)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	if driftErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: remote spec differs from plan", paiWorkspaceResourceTypeName),
			driftErr.Error(),
		)
	}
}

func (r *paiWorkspaceResourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state paiWorkspaceResourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceId, resourceType, resourceId, err := paiWorkspaceResourceIdentity(state)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: parsing id", paiWorkspaceResourceTypeName), err.Error())
		return
	}
	// One delete deadline covers the group guard scan and the delete call.
	opCtx, cancel := context.WithTimeout(ctx, paiWorkspaceResourceDeleteTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := fmt.Sprintf(paiWorkspaceResourcePathFormat, workspaceId)
	groupName := ""
	if !paiWorkspaceResourceSupportsResourceIds(resourceType) {
		groupName = state.GroupName.ValueString()
		if groupName == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: missing group_name", paiWorkspaceResourceTypeName),
				fmt.Sprintf("DeleteWorkspaceResource for resource type %q requires the resource group name, but group_name is empty in state.", resourceType),
			)
			return
		}
		// A group may legally hold one dev and one prod binding, and
		// DeleteWorkspaceResource deletes the whole group. Scan the group and
		// only delete when the tracked binding itself is present and is the
		// sole member; when the tracked binding is already gone converge without
		// touching any sibling binding.
		members, countErr := r.inspectResourceGroupMembers(opCtx, workspaceId, resourceType, groupName, resourceId)
		if countErr != nil {
			// A deleted parent workspace means the binding is already gone.
			if paiWorkspaceResourceIsMissing(countErr) {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: listing resource group members", paiWorkspaceResourceTypeName),
				errs.WrapErrorf(countErr, errs.DefaultErrorMsg, state.Id.ValueString(), "ListResources", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		switch paiWorkspaceResourceEvaluateGroupGuard(members) {
		case paiWorkspaceResourceGroupGuardTargetAbsent:
			logs.AddDebug("DeleteWorkspaceResourceSkipped", map[string]interface{}{
				"reason": "target binding is absent from the resource group", "group_name": groupName, "resource_id": resourceId,
			}, nil)
			return
		case paiWorkspaceResourceGroupGuardShared:
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: resource group is shared", paiWorkspaceResourceTypeName),
				fmt.Sprintf("DeleteWorkspaceResource for resource type %q deletes the whole resource group %q, which also contains %d other binding(s); refusing to delete them. Remove the other bindings from this group first.", resourceType, groupName, members.Count-1),
			)
			return
		}
	}
	query := paiWorkspaceResourceDeleteQuery(resourceType, resourceId, groupName)
	// Types attached at create (MaxCompute and the SelfManaged* clusters) are
	// only detached; create-and-attach types detach and delete. A re-delete of an
	// already removed binding is treated as success.
	response, err := helper.RetryWithPolicy(opCtx, paiWorkspaceResourceRemaining(deadline), helper.DefaultWritePolicy(),
		func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaDelete(paiWorkspaceResourceProduct, paiWorkspaceResourceVersion, action, query, nil, nil, false)
		})
	logs.AddDebug("DeleteWorkspaceResource", response, paiWorkspaceResourceLogQuery(query))
	if err != nil && !paiWorkspaceResourceIsMissing(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteWorkspaceResource", paiWorkspaceResourceTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
	}
}

func (r *paiWorkspaceResourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// findResourceObject locates a workspace resource by its API Id using the public
// ListResources API. GetResource is private, so Read must not depend on it. The
// listing requires the ResourceTypes filter (without it ListResourceByWorkspace
// returns an empty list) and is paginated; the target Id is matched on the client
// side because ListResources has no Id filter.
func (r *paiWorkspaceResourceResource) findResourceObject(ctx context.Context, workspaceId, resourceType, resourceId string) (map[string]interface{}, error) {
	return paiWorkspaceResourceFindResource(resourceId, func(page int) (map[string]interface{}, error) {
		return r.listResourcePage(ctx, workspaceId, resourceType, page)
	})
}

// paiWorkspaceResourceModelFromUpdateReadback verifies the remote result without
// changing known or null plan values. Only unknown computed attributes may be
// filled from the read-back; a Spec mismatch is returned as a drift error.
func paiWorkspaceResourceModelFromUpdateReadback(plan paiWorkspaceResourceResourceModel, resourceId string, object map[string]interface{}) (paiWorkspaceResourceResourceModel, error) {
	model := plan
	if plan.Id.IsUnknown() {
		model.Id = types.StringValue(paiWorkspaceResourceCompositeId(plan.WorkspaceId.ValueString(), plan.ResourceType.ValueString(), resourceId))
	}
	if plan.ResourceId.IsUnknown() {
		model.ResourceId = types.StringValue(resourceId)
	}
	if plan.GroupName.IsUnknown() {
		model.GroupName = paiWorkspaceResourceStringOrNull(object["GroupName"])
	}
	if plan.IsDefault.IsUnknown() {
		model.IsDefault = types.BoolNull()
		if value, ok := object["IsDefault"].(bool); ok {
			model.IsDefault = types.BoolValue(value)
		}
	}
	if plan.CreateTime.IsUnknown() {
		model.CreateTime = paiWorkspaceResourceStringOrNull(object["GmtCreateTime"])
	}
	remoteSpec := paiWorkspaceResourceSpecFromObject(object["Spec"], plan.Spec)
	if !remoteSpec.Equal(plan.Spec) {
		return model, fmt.Errorf("ListResources returned a spec that does not match the planned configuration; refresh the state and reconcile the remote change before applying again")
	}
	return model, nil
}

// createResultModel fills the post-create state from the public read-back. A
// read-back error or completed scan without the confirmed Id returns the
// identity-preserving fallback model together with an error so Create can persist
// the confirmed identity without concealing an unverified result.
func (r *paiWorkspaceResourceResource) createResultModel(opCtx context.Context, plan paiWorkspaceResourceResourceModel, resourceId string, responseObject map[string]interface{}) (paiWorkspaceResourceResourceModel, error) {
	workspaceId := plan.WorkspaceId.ValueString()
	resourceType := plan.ResourceType.ValueString()
	readObject, err := r.findResourceObject(opCtx, workspaceId, resourceType, resourceId)
	if err != nil {
		return paiWorkspaceResourceModelFromCreatePlan(plan, resourceId, responseObject), err
	}
	if readObject == nil {
		return paiWorkspaceResourceModelFromCreatePlan(plan, resourceId, responseObject), fmt.Errorf("CreateWorkspaceResource returned resource Id %q but the binding was not returned by ListResources after a complete scan; refresh the state before applying again", resourceId)
	}
	return paiWorkspaceResourceModelFromCreateReadback(plan, resourceId, readObject), nil
}

// paiWorkspaceResourceModelFromCreateReadback keeps every configured value from
// the plan and fills the computed attributes (group_name, is_default,
// create_time) from the public ListResources object.
func paiWorkspaceResourceModelFromCreateReadback(plan paiWorkspaceResourceResourceModel, resourceId string, object map[string]interface{}) paiWorkspaceResourceResourceModel {
	model := paiWorkspaceResourceModelFromCreatePlan(plan, resourceId, nil)
	if model.GroupName.IsNull() || model.GroupName.IsUnknown() {
		if groupName := paiWorkspaceResourceStringOrNull(object["GroupName"]); !groupName.IsNull() {
			model.GroupName = groupName
		}
	}
	if value, ok := object["IsDefault"].(bool); ok {
		model.IsDefault = types.BoolValue(value)
	}
	if createTime := paiWorkspaceResourceStringOrNull(object["GmtCreateTime"]); !createTime.IsNull() {
		model.CreateTime = createTime
	}
	return model
}

// listResourcePage fetches one ListResources page for the workspace and type.
func (r *paiWorkspaceResourceResource) listResourcePage(ctx context.Context, workspaceId, resourceType string, page int) (map[string]interface{}, error) {
	query := paiWorkspaceResourceListQuery(workspaceId, resourceType, page)
	timeout := paiWorkspaceResourceContextBudget(ctx, paiWorkspaceResourceReadTimeout)
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(),
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaGetNoRetry(paiWorkspaceResourceProduct, paiWorkspaceResourceVersion, paiWorkspaceResourceListPath, query, nil, nil)
		})
	logs.AddDebug("ListResources", response, paiWorkspaceResourceLogQuery(query))
	return response, err
}

// paiWorkspaceResourceContextBudget returns the remaining lifecycle budget of
// ctx so a page retry never expires earlier than the surrounding CRUD budget.
func paiWorkspaceResourceContextBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 {
			return remaining
		}
		return 0
	}
	return fallback
}

// paiWorkspaceResourceLogQuery converts the request query into a JSON-able map so
// the debug trace records the exact selectors that were sent.
func paiWorkspaceResourceLogQuery(query map[string]*string) map[string]interface{} {
	out := make(map[string]interface{}, len(query))
	for key, value := range query {
		if value == nil {
			out[key] = nil
			continue
		}
		out[key] = *value
	}
	return out
}

func paiWorkspaceResourceListQuery(workspaceId, resourceType string, page int) map[string]*string {
	workspaceVal := workspaceId
	optionVal := "ListResourceByWorkspace"
	typeVal := resourceType
	pageVal := strconv.Itoa(page)
	sizeVal := strconv.Itoa(paiWorkspaceResourceListPageSize)
	return map[string]*string{
		"WorkspaceId":   &workspaceVal,
		"Option":        &optionVal,
		"ResourceTypes": &typeVal,
		"PageNumber":    &pageVal,
		"PageSize":      &sizeVal,
	}
}

// paiWorkspaceResourceScanPages performs a complete paginated ListResources scan.
// It never treats an incomplete page sequence as a completed scan: an empty page
// while TotalCount still reports unseen items is an error, and without
// TotalCount a short page is followed until an empty page confirms the end so a
// server-capped PageSize is not mistaken for the last page.
func paiWorkspaceResourceScanPages(fetch func(page int) (map[string]interface{}, error), visit func(item map[string]interface{}) (bool, error)) (bool, error) {
	seen := 0
	maxTotal := 0
	hasTotal := false
	for page := 1; page <= paiWorkspaceResourceListMaxPages; page++ {
		response, err := fetch(page)
		if err != nil {
			return false, err
		}
		rawItems, present := response["Resources"]
		items, ok := rawItems.([]interface{})
		if !ok && present && rawItems != nil {
			return false, fmt.Errorf("ListResources returned an unexpected Resources payload of type %T on page %d", rawItems, page)
		}
		total, pageHasTotal := paiWorkspaceResourceInt(response["TotalCount"])
		if pageHasTotal {
			if len(items) > 0 && total < seen+len(items) {
				return false, fmt.Errorf("ListResources TotalCount %d on page %d is smaller than the %d returned items", total, page, seen+len(items))
			}
			if !hasTotal || total > maxTotal {
				maxTotal = total
			}
			hasTotal = true
		}
		if len(items) == 0 {
			if hasTotal && seen < maxTotal {
				return false, fmt.Errorf("ListResources returned an empty page %d after %d of %d items", page, seen, maxTotal)
			}
			return false, nil
		}
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			found, err := visit(item)
			if err != nil {
				return false, err
			}
			if found {
				return true, nil
			}
		}
		seen += len(items)
		if hasTotal && seen >= maxTotal {
			return false, nil
		}
	}
	return false, fmt.Errorf("ListResources scan did not complete after %d pages", paiWorkspaceResourceListMaxPages)
}

// paiWorkspaceResourceFindResource scans every ListResources page and returns the
// object whose Id matches. It returns (nil, nil) only after a complete scan, and
// an error when the scan cannot be completed.
func paiWorkspaceResourceFindResource(resourceId string, fetch func(page int) (map[string]interface{}, error)) (map[string]interface{}, error) {
	var found map[string]interface{}
	_, err := paiWorkspaceResourceScanPages(fetch, func(item map[string]interface{}) (bool, error) {
		if paiWorkspaceResourceString(item["Id"]) == resourceId {
			found = item
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

func paiWorkspaceResourceInt(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, true
	case int64:
		return int(value), true
	case float64:
		return int(value), true
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	case string:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return 0, false
		}
		return parsed, true
	}
	return 0, false
}

// paiWorkspaceResourceGroupMembers describes the bindings of one resource group.
type paiWorkspaceResourceGroupMembers struct {
	Count       int
	TargetFound bool
}

type paiWorkspaceResourceGroupGuardAction int

const (
	paiWorkspaceResourceGroupGuardAllow paiWorkspaceResourceGroupGuardAction = iota
	paiWorkspaceResourceGroupGuardTargetAbsent
	paiWorkspaceResourceGroupGuardShared
)

// paiWorkspaceResourceEvaluateGroupGuard decides whether a group-scoped delete
// or in-place update may proceed: the tracked binding must be present and be the
// only member of the group, otherwise a sibling binding would be touched.
func paiWorkspaceResourceEvaluateGroupGuard(members paiWorkspaceResourceGroupMembers) paiWorkspaceResourceGroupGuardAction {
	if !members.TargetFound {
		return paiWorkspaceResourceGroupGuardTargetAbsent
	}
	if members.Count > 1 {
		return paiWorkspaceResourceGroupGuardShared
	}
	return paiWorkspaceResourceGroupGuardAllow
}

// inspectResourceGroupMembers scans every workspace binding of the type and
// records both the group member count and whether the tracked binding is one of
// them. The tracked binding must be present and be the only member before a
// group-scoped delete or update is allowed. Callers supply the operation context
// and deadline so the scan shares the CRUD budget.
func (r *paiWorkspaceResourceResource) inspectResourceGroupMembers(ctx context.Context, workspaceId, resourceType, groupName, resourceId string) (paiWorkspaceResourceGroupMembers, error) {
	return paiWorkspaceResourceInspectGroupMembers(groupName, resourceId, func(page int) (map[string]interface{}, error) {
		return r.listResourcePage(ctx, workspaceId, resourceType, page)
	})
}

func paiWorkspaceResourceInspectGroupMembers(groupName, resourceId string, fetch func(page int) (map[string]interface{}, error)) (paiWorkspaceResourceGroupMembers, error) {
	var members paiWorkspaceResourceGroupMembers
	_, err := paiWorkspaceResourceScanPages(fetch, func(item map[string]interface{}) (bool, error) {
		if paiWorkspaceResourceString(item["GroupName"]) != groupName {
			return false, nil
		}
		members.Count++
		if paiWorkspaceResourceString(item["Id"]) == resourceId {
			members.TargetFound = true
		}
		return false, nil
	})
	if err != nil {
		return paiWorkspaceResourceGroupMembers{}, err
	}
	return members, nil
}

// paiWorkspaceResourceCreatePlan ignores a server-generated group_name copied
// into the plan from prior state during replacement; only a configured value is
// sent to CreateWorkspaceResource.
func paiWorkspaceResourceCreatePlan(plan, config paiWorkspaceResourceResourceModel) paiWorkspaceResourceResourceModel {
	if config.GroupName.IsNull() || config.GroupName.IsUnknown() {
		plan.GroupName = types.StringNull()
	} else {
		plan.GroupName = config.GroupName
	}
	return plan
}

// paiWorkspaceResourceRemaining returns the time left before the operation
// deadline so every stage shares one CRUD budget.
func paiWorkspaceResourceRemaining(deadline time.Time) time.Duration {
	if remaining := time.Until(deadline); remaining > 0 {
		return remaining
	}
	return 0
}

// paiWorkspaceResourceCreateOutcomeUncertain reports whether a CreateWorkspaceResource
// failure leaves it unknown whether the server committed the binding. Numeric
// product business codes (even when carried on a 5xx) and other 4xx rejections
// are definitive; transport errors, timeouts, generic 5xx and missing statuses
// are uncertain.
func paiWorkspaceResourceCreateOutcomeUncertain(err error) bool {
	if err == nil {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		if paiWorkspaceResourceIsBusinessErrorCode(tea.StringValue(sdkErr.Code)) {
			return false
		}
		status := tea.IntValue(sdkErr.StatusCode)
		return status == 0 || status == http.StatusRequestTimeout || status >= http.StatusInternalServerError
	}
	return true
}

// paiWorkspaceResourceIsBusinessErrorCode recognizes the long numeric product
// codes (for example duplicate-name 1101091004). They are definitive rejections
// even when the gateway wraps them in a 5xx response.
func paiWorkspaceResourceIsBusinessErrorCode(code string) bool {
	if len(code) < 6 {
		return false
	}
	for _, char := range code {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// paiWorkspaceResourceIsMissing reports whether an API error proves the binding
// or its parent workspace is already gone. Only the documented missing code and
// a generic NotFound are accepted; permission and workspace-membership failures
// also use HTTP 404 and must surface as errors instead of dropping state.
func paiWorkspaceResourceIsMissing(err error) bool {
	if err == nil {
		return false
	}
	switch typed := err.(type) {
	case *errs.ComplexError:
		if typed.Err != nil && strings.HasPrefix(typed.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return paiWorkspaceResourceIsMissing(typed.Cause)
	case errs.ComplexError:
		if typed.Err != nil && strings.HasPrefix(typed.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return paiWorkspaceResourceIsMissing(typed.Cause)
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		code := tea.StringValue(sdkErr.Code)
		if _, access := paiWorkspaceResourceAccessErrorCodes[code]; access {
			return false
		}
		if code == "100400027" {
			return true
		}
		if tea.IntValue(sdkErr.StatusCode) == 404 {
			return code == "" || code == "404" || strings.EqualFold(code, "NotFound")
		}
		return false
	}
	return errs.IsExpectedErrors(err, []string{"100400027"})
}

// paiWorkspaceResourceRequiresGroupName reports whether CreateWorkspaceResource
// requires GroupName for this type. Every Attach type requires it; the
// CreateAndAttach types let the server generate it.
func paiWorkspaceResourceRequiresGroupName(resourceType string) bool {
	switch resourceType {
	case "MaxCompute", "ECS", "Lingjun", "ACS", "FLINK",
		"SelfManagedAckPro", "SelfManagedAckLingjun", "SelfManagedASI":
		return true
	}
	return false
}

func paiWorkspaceResourceCreateOption(resourceType string) string {
	switch resourceType {
	case "MaxCompute", "SelfManagedAckPro", "SelfManagedAckLingjun", "SelfManagedASI":
		return paiWorkspaceResourceOptionAttach
	default:
		return paiWorkspaceResourceOptionCreateAndAttach
	}
}

// paiWorkspaceResourceDeleteOption mirrors the create option: resources that
// were attached (MaxCompute and the SelfManaged* clusters) are only detached so
// a pre-existing cluster is never deleted, while resources that were created by
// the binding are detached and deleted.
func paiWorkspaceResourceDeleteOption(resourceType string) string {
	switch resourceType {
	case "MaxCompute", "SelfManagedAckPro", "SelfManagedAckLingjun", "SelfManagedASI":
		return paiWorkspaceResourceOptionDetach
	}
	return paiWorkspaceResourceOptionDetachAndDelete
}

// paiWorkspaceResourceDeleteQuery builds the DeleteWorkspaceResource query.
// ResourceIds is used for the types that accept it; the other types are deleted
// by group name because the API deletes the whole group for them.
func paiWorkspaceResourceDeleteQuery(resourceType, resourceId, groupName string) map[string]*string {
	optionVal := paiWorkspaceResourceDeleteOption(resourceType)
	typeVal := resourceType
	query := map[string]*string{
		"Option":       helper.StringPointer(optionVal),
		"ResourceType": helper.StringPointer(typeVal),
	}
	if paiWorkspaceResourceSupportsResourceIds(resourceType) {
		query["ResourceIds"] = helper.StringPointer(resourceId)
	} else {
		query["GroupName"] = helper.StringPointer(groupName)
	}
	return query
}

// paiWorkspaceResourceSupportsResourceIds reports whether
// UpdateWorkspaceResource and DeleteWorkspaceResource accept ResourceIds for
// this type. The other types are located by GroupName instead.
func paiWorkspaceResourceSupportsResourceIds(resourceType string) bool {
	switch resourceType {
	case "ACS", "SelfManagedAckPro", "SelfManagedAckLingjun", "SelfManagedASI":
		return true
	}
	return false
}

func paiWorkspaceResourceCompositeId(workspaceId, resourceType, resourceId string) string {
	return fmt.Sprintf("%s:%s:%s", workspaceId, resourceType, resourceId)
}

// paiWorkspaceResourceIdentity returns the three identity parts, preferring the
// dedicated attributes and falling back to the composite id after import. Every
// part must be non-empty so a malformed id cannot send an empty query or
// silently skip a delete.
func paiWorkspaceResourceIdentity(model paiWorkspaceResourceResourceModel) (string, string, string, error) {
	workspaceId := model.WorkspaceId.ValueString()
	resourceType := model.ResourceType.ValueString()
	resourceId := model.ResourceId.ValueString()
	if workspaceId != "" && resourceType != "" && resourceId != "" {
		return workspaceId, resourceType, resourceId, nil
	}
	id := model.Id.ValueString()
	parts, err := helper.ParseResourceIdN(id, 3)
	if err != nil {
		return "", "", "", err
	}
	workspaceId, resourceType, resourceId = parts[0], parts[1], parts[2]
	var missing []string
	if workspaceId == "" {
		missing = append(missing, "workspace_id")
	}
	if resourceType == "" {
		missing = append(missing, "resource_type")
	}
	if resourceId == "" {
		missing = append(missing, "resource_id")
	}
	if len(missing) > 0 {
		return "", "", "", fmt.Errorf("the resource id %q does not carry a non-empty %s; expected workspace_id:resource_type:resource_id", id, strings.Join(missing, ", "))
	}
	return workspaceId, resourceType, resourceId, nil
}

// paiWorkspaceResourceCreateBody builds the CreateWorkspaceResource request.
func paiWorkspaceResourceCreateBody(plan paiWorkspaceResourceResourceModel) (map[string]interface{}, error) {
	item := map[string]interface{}{
		"Name":         plan.Name.ValueString(),
		"EnvType":      plan.EnvType.ValueString(),
		"WorkspaceId":  plan.WorkspaceId.ValueString(),
		"ResourceType": plan.ResourceType.ValueString(),
	}
	if !plan.GroupName.IsNull() && !plan.GroupName.IsUnknown() && strings.TrimSpace(plan.GroupName.ValueString()) != "" {
		item["GroupName"] = plan.GroupName.ValueString()
	}
	if !plan.Spec.IsNull() && !plan.Spec.IsUnknown() {
		spec, err := paiWorkspaceResourceSpecToAPI(plan.Spec)
		if err != nil {
			return nil, err
		}
		item["Spec"] = spec
	}
	return map[string]interface{}{
		"Resources": []interface{}{item},
		"Option":    paiWorkspaceResourceCreateOption(plan.ResourceType.ValueString()),
	}, nil
}

// paiWorkspaceResourceUpdateBody builds the UpdateWorkspaceResource request for
// an in-place spec change. ResourceIds locates the binding for the types that
// support it; the other types are located by the resource group name.
func paiWorkspaceResourceUpdateBody(plan, state paiWorkspaceResourceResourceModel, resourceType, resourceId string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"ResourceType": resourceType,
	}
	if paiWorkspaceResourceSupportsResourceIds(resourceType) {
		body["ResourceIds"] = []string{resourceId}
	} else {
		groupName := state.GroupName.ValueString()
		if strings.TrimSpace(groupName) == "" {
			groupName = plan.GroupName.ValueString()
		}
		if strings.TrimSpace(groupName) == "" {
			return nil, fmt.Errorf("group_name is empty in state; UpdateWorkspaceResource for resource type %q requires group_name to locate the resource group", resourceType)
		}
		body["GroupName"] = groupName
	}
	if !plan.Spec.IsNull() && !plan.Spec.IsUnknown() {
		spec, err := paiWorkspaceResourceSpecToAPI(plan.Spec)
		if err != nil {
			return nil, err
		}
		body["Spec"] = spec
	}
	return body, nil
}

// paiWorkspaceResourceModelFromCreatePlan builds the post-create state. The
// public CreateWorkspaceResource response only promises Resources[].Id, so each
// configured value is kept from the plan and only computed attributes may be
// taken from the response when the service returns them.
func paiWorkspaceResourceModelFromCreatePlan(plan paiWorkspaceResourceResourceModel, resourceId string, response map[string]interface{}) paiWorkspaceResourceResourceModel {
	groupName := plan.GroupName
	if groupName.IsNull() || groupName.IsUnknown() {
		groupName = paiWorkspaceResourceStringOrNull(response["GroupName"])
	}
	spec := plan.Spec
	if spec.IsUnknown() {
		spec = types.MapNull(types.StringType)
	}
	isDefault := types.BoolNull()
	if value, ok := response["IsDefault"].(bool); ok {
		isDefault = types.BoolValue(value)
	}
	return paiWorkspaceResourceResourceModel{
		Id:           types.StringValue(paiWorkspaceResourceCompositeId(plan.WorkspaceId.ValueString(), plan.ResourceType.ValueString(), resourceId)),
		WorkspaceId:  plan.WorkspaceId,
		ResourceType: plan.ResourceType,
		ResourceId:   types.StringValue(resourceId),
		Name:         plan.Name,
		EnvType:      plan.EnvType,
		GroupName:    groupName,
		Spec:         spec,
		IsDefault:    isDefault,
		CreateTime:   paiWorkspaceResourceStringOrNull(response["GmtCreateTime"]),
	}
}

func paiWorkspaceResourceCreatedObject(response map[string]interface{}) (map[string]interface{}, bool) {
	items, ok := response["Resources"].([]interface{})
	if !ok || len(items) == 0 {
		return nil, false
	}
	item, ok := items[0].(map[string]interface{})
	if !ok {
		return nil, false
	}
	return item, true
}

func paiWorkspaceResourceModelFromObject(workspaceId, resourceType string, object map[string]interface{}, priorSpec types.Map) paiWorkspaceResourceResourceModel {
	resourceId := paiWorkspaceResourceString(object["Id"])
	if resourceType == "" {
		resourceType = paiWorkspaceResourceString(object["ResourceType"])
	}
	workspace := paiWorkspaceResourceString(object["WorkspaceId"])
	if workspace == "" {
		workspace = workspaceId
	}
	isDefault := types.BoolNull()
	if v, ok := object["IsDefault"].(bool); ok {
		isDefault = types.BoolValue(v)
	}
	return paiWorkspaceResourceResourceModel{
		WorkspaceId:  types.StringValue(workspace),
		ResourceType: types.StringValue(resourceType),
		ResourceId:   types.StringValue(resourceId),
		Name:         types.StringValue(paiWorkspaceResourceString(object["Name"])),
		EnvType:      types.StringValue(paiWorkspaceResourceString(object["EnvType"])),
		GroupName:    paiWorkspaceResourceStringOrNull(object["GroupName"]),
		Spec:         paiWorkspaceResourceSpecFromObject(object["Spec"], priorSpec),
		IsDefault:    isDefault,
		CreateTime:   paiWorkspaceResourceStringOrNull(object["GmtCreateTime"]),
	}
}

func paiWorkspaceResourceSpecToAPI(spec types.Map) (map[string]interface{}, error) {
	elements := spec.Elements()
	out := make(map[string]interface{}, len(elements))
	for key, value := range elements {
		stringValue, ok := value.(types.String)
		if !ok {
			return nil, fmt.Errorf("spec[%q] is not a string value", key)
		}
		if stringValue.IsNull() || stringValue.IsUnknown() {
			return nil, fmt.Errorf("spec[%q] must be a known string value", key)
		}
		out[key] = stringValue.ValueString()
	}
	return out, nil
}

// paiWorkspaceResourceSpecFromObject projects the configured spec keys onto the
// API response. A configured key missing from the response is dropped so drift
// is visible. A null prior (import or unconfigured) surfaces the remote expanded
// Spec, while an explicit empty map keeps its empty projection so the plan
// converges instead of expanding server-owned keys on every refresh.
func paiWorkspaceResourceSpecFromObject(raw interface{}, prior types.Map) types.Map {
	object, _ := raw.(map[string]interface{})
	if prior.IsUnknown() {
		return types.MapNull(types.StringType)
	}
	if prior.IsNull() {
		if len(object) == 0 {
			return types.MapNull(types.StringType)
		}
		elements := make(map[string]attr.Value, len(object))
		for key, value := range object {
			elements[key] = types.StringValue(paiWorkspaceResourceString(value))
		}
		return types.MapValueMust(types.StringType, elements)
	}
	priorElements := prior.Elements()
	if len(priorElements) == 0 {
		return types.MapValueMust(types.StringType, map[string]attr.Value{})
	}
	elements := make(map[string]attr.Value, len(priorElements))
	for key := range priorElements {
		if value, ok := object[key]; ok {
			elements[key] = types.StringValue(paiWorkspaceResourceString(value))
		}
	}
	return types.MapValueMust(types.StringType, elements)
}

func paiWorkspaceResourceString(raw interface{}) string {
	switch value := raw.(type) {
	case string:
		return value
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", value)
	}
}

func paiWorkspaceResourceStringOrNull(raw interface{}) types.String {
	if value := paiWorkspaceResourceString(raw); strings.TrimSpace(value) != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}
