// Framework resource for alicloud_realtime_compute_custom_role.
// Object-valued attributes use list of object types to stay compatible with Terraform Plugin Protocol 5.
package realtimecompute

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper/wire"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const customRoleTypeName = "alicloud_realtime_compute_custom_role"

const (
	customRoleProduct = "ververica"
	customRoleVersion = "2022-07-18"

	customRoleCreatePath = "/gateway/v2/namespaces/%s/rbac/custom-role/full"
	customRoleListPath   = "/gateway/v2/namespaces/%s/rbac/custom-role"
	customRoleRolePath   = "/gateway/v2/namespaces/%s/rbac/custom-role/%s"
	customRoleRoleFull   = "/gateway/v2/namespaces/%s/rbac/custom-role/%s/full"
)

var (
	_ resource.Resource                = &customRoleResource{}
	_ resource.ResourceWithImportState = &customRoleResource{}
)

func NewCustomRoleResource() resource.Resource {
	return &customRoleResource{}
}

type customRoleResource struct {
	fwadapt.ResourceBase
}

type customRoleResourceModel struct {
	Id              types.String   `tfsdk:"id"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
	Workspace       types.String   `tfsdk:"workspace"`
	Namespace       types.String   `tfsdk:"namespace"`
	RoleName        types.String   `tfsdk:"role_name"`
	Description     types.String   `tfsdk:"description"`
	PolicyIds       types.Set      `tfsdk:"policy_ids"`
	DeniedPolicyIds types.Set      `tfsdk:"denied_policy_ids"`
	RoleId          types.String   `tfsdk:"role_id"`
	PreDefined      types.Bool     `tfsdk:"pre_defined"`
	CreatedAt       types.Int64    `tfsdk:"created_at"`
	ModifiedAt      types.Int64    `tfsdk:"modified_at"`
	Policies        types.List     `tfsdk:"policies"`
	DeniedPolicies  types.List     `tfsdk:"denied_policies"`
}

// customRolePolicyAttrTypes is the object type of one effective policy entry reported by
// DescribeCustomRole. source is DIRECT for a directly granted policy and SUB_POLICY for a policy
// pulled in by the recursive expansion of a directly granted one.
var customRolePolicyAttrTypes = map[string]attr.Type{
	"policy_id":   types.StringType,
	"policy_name": types.StringType,
	"source":      types.StringType,
}

var customRolePolicyObjType = types.ObjectType{AttrTypes: customRolePolicyAttrTypes}

var customRoleDeniedPolicyAttrTypes = map[string]attr.Type{
	"policy_id":   types.StringType,
	"policy_name": types.StringType,
}

var customRoleDeniedPolicyObjType = types.ObjectType{AttrTypes: customRoleDeniedPolicyAttrTypes}

func emptyCustomRoleStringSet() types.Set {
	return types.SetValueMust(types.StringType, []attr.Value{})
}

func (r *customRoleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = customRoleTypeName
}

func (r *customRoleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Realtime Compute custom role.",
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
				Description: "The ID of the custom role, in the format `<workspace>:<namespace>:<role_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					customRoleWorkspaceValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the Realtime Compute workspace that owns the namespace. This value is sent as the `workspace` request header. For a workspace created by `alicloud_realtime_compute_vvp_instance`, use its `resource_id` attribute, not its `id`. Changing it forces a new custom role. Leading or trailing whitespace is rejected and is not silently trimmed.",
			},
			"namespace": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					vvpNamespaceNameValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the project namespace that owns the custom role. Changing it forces a new custom role.",
			},
			"role_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					customRoleNameValidator{},
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the custom role. `UpdateCustomRole` does not accept a role name, so changing it forces a new custom role (the old role is deleted). Leading or trailing whitespace is rejected and is not silently trimmed.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "The description of the custom role. It can be changed in place; the empty string clears the description.",
			},
			"policy_ids": schema.SetAttribute{
				ElementType: types.StringType,
				Required:    true,
				Description: "The IDs of the policies granted directly to the custom role. Obtain policy IDs from the `ListPolicies` API of the workspace; the role is created with exactly these direct grants. The order is not significant.",
			},
			"denied_policy_ids": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(emptyCustomRoleStringSet()),
				Description: "The IDs of the policies denied directly by the custom role. It can be changed in place; an empty set removes every direct denial. The order is not significant.",
			},
			"role_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID assigned to the custom role by Realtime Compute. It is stable for the lifetime of the role.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"pre_defined": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the role is predefined by Realtime Compute.",
			},
			"created_at": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation time of the custom role, as a Unix timestamp in seconds.",
			},
			"modified_at": schema.Int64Attribute{
				Computed:    true,
				Description: "The last modification time of the custom role, as a Unix timestamp in seconds.",
			},
			"policies": schema.ListAttribute{
				ElementType: customRolePolicyObjType,
				Computed:    true,
				Description: "The effective policies of the custom role. Each element has `policy_id`, `policy_name` and `source`; `source` is `DIRECT` for a direct grant and `SUB_POLICY` for a policy expanded from a direct grant's sub-policies.",
			},
			"denied_policies": schema.ListAttribute{
				ElementType: customRoleDeniedPolicyObjType,
				Computed:    true,
				Description: "The directly denied policies of the custom role. Each element has `policy_id` and `policy_name`.",
			},
		},
	}
}

type customRoleNameValidator struct{}

func (customRoleNameValidator) Description(context.Context) string {
	return "role_name must not be empty and must not have leading or trailing whitespace"
}

func (v customRoleNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (customRoleNameValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := validateCustomRoleName(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid role name", err.Error())
	}
}

func validateCustomRoleName(value string) error {
	if value == "" {
		return fmt.Errorf("role_name must not be empty.")
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("role_name must not have leading or trailing whitespace.")
	}
	return nil
}

// customRoleOperationBudget gives every stage of one lifecycle the same deadline, so a create,
// update or delete cannot spend a fresh timeout per stage.
func customRoleOperationBudget(ctx context.Context, timeout time.Duration) (context.Context, func() time.Duration, context.CancelFunc) {
	deadline := time.Now().Add(timeout)
	operationCtx, cancel := context.WithDeadline(ctx, deadline)
	return operationCtx, func() time.Duration {
		remaining := time.Until(deadline)
		if remaining < 0 {
			return 0
		}
		return remaining
	}, cancel
}

func customRoleTakeBudget(remaining func() time.Duration) (time.Duration, error) {
	budget := remaining()
	if budget <= 0 {
		return 0, fmt.Errorf("the operation timeout elapsed before the next stage could run")
	}
	return budget, nil
}

type customRoleWorkspaceValidator struct{}

func (customRoleWorkspaceValidator) Description(context.Context) string {
	return "workspace must not be empty and must not have leading or trailing whitespace"
}

func (v customRoleWorkspaceValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (customRoleWorkspaceValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if err := validateCustomRoleWorkspace(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid workspace", err.Error())
	}
}

func validateCustomRoleWorkspace(value string) error {
	if value == "" {
		return fmt.Errorf("workspace must not be empty.")
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("workspace must not have leading or trailing whitespace.")
	}
	return nil
}

func (r *customRoleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customRoleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// customRoleCreateRole owns every identity decision of the create: it returns a trackable model
	// only for an identity this request verifiably created, so state is written exclusively for that
	// case and never for a name-recovered candidate whose ownership cannot be proven.
	tracked, createDiagnostics := customRoleCreateRole(ctx, customRoleTransportFrom(r.Meta()), plan, operationTimeout)
	resp.Diagnostics.Append(createDiagnostics...)
	if tracked != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	}
}

// customRoleCreateRole performs the create and returns the model Terraform should track. The only
// identity eligible for state is one the create answer itself reported — a readable roleId in this
// request's 2xx response — and that identity survives a failed visibility wait so a slow or failed
// read never drops a role the service already created. A create whose result is uncertain — the
// call failed ambiguously, or succeeded with an unreadable body — yields no model: a role that
// appears under the name afterwards may belong to a concurrent request (the pre-check proves only
// that no such role existed before the call, not who created one afterwards), so it is reported as
// a candidate for the user to verify and import instead of being adopted into state.
func customRoleCreateRole(ctx context.Context, client customRoleTransport, plan customRoleResourceModel, operationTimeout time.Duration) (*customRoleResourceModel, diag.Diagnostics) {
	diagnostics := diag.Diagnostics{}
	operationCtx, remaining, cancelOperation := customRoleOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	workspace := plan.Workspace.ValueString()
	namespace := plan.Namespace.ValueString()
	roleName := plan.RoleName.ValueString()
	if err := validateCustomRoleWorkspace(workspace); err != nil {
		diagnostics.AddAttributeError(path.Root("workspace"), "Creating "+customRoleTypeName+": invalid workspace", err.Error())
		return nil, diagnostics
	}
	if err := validateVvpNamespaceName(namespace); err != nil {
		diagnostics.AddAttributeError(path.Root("namespace"), "Creating "+customRoleTypeName+": invalid namespace", err.Error())
		return nil, diagnostics
	}
	if err := validateCustomRoleName(roleName); err != nil {
		diagnostics.AddAttributeError(path.Root("role_name"), "Creating "+customRoleTypeName+": invalid role_name", err.Error())
		return nil, diagnostics
	}

	// Realtime Compute exposes no request correlation or idempotency token for CreateCustomRole. The
	// pre-write lookup reports an existing role instead of claiming it; after an uncertain create it
	// can only surface a candidate, because a name match alone does not prove this request created
	// the role.
	preCheckBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		diagnostics.AddError("Creating "+customRoleTypeName+": operation budget", budgetErr.Error())
		return nil, diagnostics
	}
	existing, err := customRoleFindByName(operationCtx, client, workspace, namespace, roleName, preCheckBudget)
	if err != nil {
		diagnostics.AddError("Creating "+customRoleTypeName+": checking whether the role already exists", err.Error())
		return nil, diagnostics
	}
	if existing != nil {
		diagnostics.AddError(
			"Creating "+customRoleTypeName+": already exists",
			fmt.Sprintf("A custom role named %q already exists in namespace %q of workspace %q. Import it into state instead of creating it again.", roleName, namespace, workspace),
		)
		return nil, diagnostics
	}

	body, bodyErr := customRoleCreateBody(plan)
	if bodyErr != nil {
		diagnostics.AddError("Building CreateCustomRole request", bodyErr.Error())
		return nil, diagnostics
	}

	createBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		diagnostics.AddError("Creating "+customRoleTypeName+": operation budget", budgetErr.Error())
		return nil, diagnostics
	}
	response, createErr := customRoleCallWrite(operationCtx, client, "POST", fmt.Sprintf(customRoleCreatePath, namespace), workspace, body, createBudget, helper.NonIdempotentWritePolicy())
	if createErr != nil {
		// The result of this create is unknown. A role now visible under the name is only a
		// candidate: without request correlation the provider cannot prove this request — and not a
		// concurrent one — created it, and adopting it would put another request's role under
		// Terraform's destroy. The candidate is reported for the user to verify and import; no
		// identity is written to state.
		recovered, recoveryErr := customRoleRecoverCreatedRole(ctx, client, workspace, namespace, roleName, createErr)
		if recoveryErr != nil {
			diagnostics.AddError("Creating "+customRoleTypeName+": the create result is uncertain", recoveryErr.Error())
			return nil, diagnostics
		}
		if recovered != "" {
			candidate := customRoleID(workspace, namespace, recovered)
			diagnostics.AddError(
				"Creating "+customRoleTypeName+": the create result is uncertain",
				fmt.Sprintf("CreateCustomRole failed with %s, and a role named %q now exists in namespace %q of workspace %q with role id %q. The provider cannot prove this request created that role, so its identity %q was not written to Terraform state. Check the role; if it is this create's result, adopt it with: terraform import %s %s. Otherwise it belongs to another request and must not be managed by this configuration.", customRoleErrorMessage(createErr), roleName, namespace, workspace, recovered, candidate, customRoleTypeName, candidate),
			)
			return nil, diagnostics
		}
		diagnostics.AddError(
			"Creating "+customRoleTypeName+": calling CreateCustomRole",
			fmt.Sprintf("%s. If the role exists in the namespace, import it instead of applying the configuration again.", customRoleErrorMessage(createErr)),
		)
		return nil, diagnostics
	}

	roleID, dataErr := customRoleResponseRoleID(response)
	if dataErr != nil {
		// The call returned 2xx but its answer was unreadable, so this request's identity is not
		// established either. The role visible under the name is reported as a candidate for the
		// same ownership reason as above and is not adopted into state.
		recovered, lookupErr := customRoleLookupRoleIDByName(ctx, client, workspace, namespace, roleName)
		if lookupErr != nil {
			diagnostics.AddError(
				"Creating "+customRoleTypeName+": reading the create response",
				fmt.Sprintf("%s, and looking the role up by name also failed: %s. A role named %q may exist in namespace %q of workspace %q with an unknown identity; if it exists, import it into state instead of creating it again.", dataErr.Error(), customRoleErrorMessage(lookupErr), roleName, namespace, workspace),
			)
			return nil, diagnostics
		}
		if recovered == "" {
			diagnostics.AddError(
				"Creating "+customRoleTypeName+": reading the create response",
				fmt.Sprintf("%s, and no role named %q is visible in namespace %q of workspace %q yet. The create may still be propagating; run terraform refresh and review whether the role exists before applying again.", dataErr.Error(), roleName, namespace, workspace),
			)
			return nil, diagnostics
		}
		candidate := customRoleID(workspace, namespace, recovered)
		diagnostics.AddError(
			"Creating "+customRoleTypeName+": reading the create response",
			fmt.Sprintf("%s. A role named %q now exists in namespace %q of workspace %q with role id %q. The provider cannot prove that role is this create's result, so its identity %q was not written to Terraform state. Check the role; if it is this create's result, adopt it with: terraform import %s %s. Otherwise it belongs to another request and must not be managed by this configuration.", dataErr.Error(), roleName, namespace, workspace, recovered, candidate, customRoleTypeName, candidate),
		)
		return nil, diagnostics
	}
	id := customRoleID(workspace, namespace, roleID)
	tracked := customRoleTrackedPlan(plan, id, roleID)

	// The create answer reported this request's own role id, so the returned model — and with it the
	// state the caller writes — keeps the identity even when the visibility wait below fails.
	visibilityBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		diagnostics.AddError("Creating "+customRoleTypeName+": operation budget", budgetErr.Error())
		return &tracked, diagnostics
	}
	model, waitErr := customRoleWaitForVisible(operationCtx, client, id, &tracked, visibilityBudget)
	if waitErr != nil {
		diagnostics.AddError("Creating "+customRoleTypeName+": waiting for the role to become visible with the planned configuration", waitErr.Error())
		return &tracked, diagnostics
	}
	return model, diagnostics
}

func (r *customRoleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customRoleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	model, found, err := customRoleRefresh(ctx, customRoleTransportFrom(r.Meta()), id, &state, 1*time.Minute)
	if err != nil {
		resp.Diagnostics.AddError("Reading "+customRoleTypeName, err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *customRoleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.State = req.State
	var plan, state customRoleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, remaining, cancelOperation := customRoleOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	workspace, namespace, roleID, idErr := customRoleParseID(state.Id.ValueString())
	if idErr != nil {
		resp.Diagnostics.AddError("Updating "+customRoleTypeName+": invalid identity", idErr.Error())
		return
	}
	body, bodyErr := customRoleUpdateBody(plan)
	if bodyErr != nil {
		resp.Diagnostics.AddError("Building UpdateCustomRole request", bodyErr.Error())
		return
	}

	updateBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Updating "+customRoleTypeName+": operation budget", budgetErr.Error())
		return
	}
	if _, err := customRoleCallWrite(operationCtx, customRoleTransportFrom(r.Meta()), "PUT", fmt.Sprintf(customRoleRoleFull, namespace, roleID), workspace, body, updateBudget, helper.DefaultWritePolicy()); err != nil {
		resp.Diagnostics.AddError("Updating "+customRoleTypeName+": calling UpdateCustomRole", customRoleErrorMessage(err))
		return
	}

	waitBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Updating "+customRoleTypeName+": operation budget", budgetErr.Error())
		return
	}
	model, waitErr := customRoleWaitForUpdated(operationCtx, customRoleTransportFrom(r.Meta()), state.Id.ValueString(), &plan, waitBudget)
	if waitErr != nil {
		resp.Diagnostics.AddError("Updating "+customRoleTypeName+": waiting for the new configuration to be visible", waitErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *customRoleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customRoleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationCtx, remaining, cancelOperation := customRoleOperationBudget(ctx, operationTimeout)
	defer cancelOperation()

	workspace, namespace, roleID, idErr := customRoleParseID(state.Id.ValueString())
	if idErr != nil {
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": invalid identity", idErr.Error())
		return
	}
	client := customRoleTransportFrom(r.Meta())

	readBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": operation budget", budgetErr.Error())
		return
	}
	if _, readErr := customRoleDescribe(operationCtx, client, workspace, namespace, roleID, readBudget); readErr != nil {
		if customRoleIsNotFound(readErr) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": checking the existing role", customRoleErrorMessage(readErr))
		return
	}
	deleteBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": operation budget", budgetErr.Error())
		return
	}
	if _, err := customRoleCallWrite(operationCtx, client, "DELETE", fmt.Sprintf(customRoleRolePath, namespace, roleID), workspace, nil, deleteBudget, helper.DefaultWritePolicy()); err != nil {
		if customRoleIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": calling DeleteCustomRole", customRoleErrorMessage(err))
		return
	}

	goneBudget, budgetErr := customRoleTakeBudget(remaining)
	if budgetErr != nil {
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": operation budget", budgetErr.Error())
		return
	}
	if waitErr := customRoleWaitForGone(operationCtx, client, workspace, namespace, roleID, goneBudget); waitErr != nil {
		resp.Diagnostics.AddError("Deleting "+customRoleTypeName+": waiting for the role to disappear", waitErr.Error())
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *customRoleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, _, _, err := customRoleParseID(req.ID); err != nil {
		resp.Diagnostics.AddError("Importing "+customRoleTypeName+": invalid composite identity", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// DescribeRealtimeComputeCustomRole returns the role details for the composite identity, or nil when
// the role no longer exists. It is the read entry used by tests to verify cleanup independently of
// the Terraform state the provider writes.
func DescribeRealtimeComputeCustomRole(client *connectivity.AliyunClient, id string) (map[string]interface{}, error) {
	workspace, namespace, roleID, err := customRoleParseID(id)
	if err != nil {
		return nil, err
	}
	object, err := customRoleDescribe(context.Background(), customRoleTransportFrom(client), workspace, namespace, roleID, 1*time.Minute)
	if err != nil {
		if customRoleIsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return object, nil
}

// customRoleTrackedPlan materializes the computed attributes of the planned state so the identity
// can be persisted before the visibility read. Terraform rejects a state write that still carries
// unknown values.
func customRoleTrackedPlan(plan customRoleResourceModel, id, roleID string) customRoleResourceModel {
	tracked := plan
	tracked.Id = types.StringValue(id)
	tracked.RoleId = types.StringValue(roleID)
	tracked.Description = wire.KnownValue(tracked.Description).(types.String)
	tracked.PolicyIds = wire.KnownValue(tracked.PolicyIds).(types.Set)
	tracked.DeniedPolicyIds = wire.KnownValue(tracked.DeniedPolicyIds).(types.Set)
	tracked.PreDefined = wire.KnownValue(tracked.PreDefined).(types.Bool)
	tracked.CreatedAt = wire.KnownValue(tracked.CreatedAt).(types.Int64)
	tracked.ModifiedAt = wire.KnownValue(tracked.ModifiedAt).(types.Int64)
	tracked.Policies = wire.KnownValue(tracked.Policies).(types.List)
	tracked.DeniedPolicies = wire.KnownValue(tracked.DeniedPolicies).(types.List)
	return tracked
}

// customRoleID builds the composite identity <workspace>:<namespace>:<role_id>.
func customRoleID(workspace, namespace, roleID string) string {
	return strings.Join([]string{workspace, namespace, roleID}, ":")
}

func customRoleParseID(id string) (workspace, namespace, roleID string, err error) {
	parts, partsErr := wire.GetIdentityParts(id, ":", 3, map[int]string{}, []int{0, 1, 2})
	if partsErr != nil {
		return "", "", "", fmt.Errorf("custom role identity %q is invalid: %w; expected <workspace>:<namespace>:<role_id>", id, partsErr)
	}
	workspace, namespace, roleID = parts[0], parts[1], parts[2]
	if err := validateCustomRoleWorkspace(workspace); err != nil {
		return "", "", "", fmt.Errorf("custom role identity %q has an invalid workspace: %w", id, err)
	}
	if err := validateVvpNamespaceName(namespace); err != nil {
		return "", "", "", fmt.Errorf("custom role identity %q has an invalid namespace: %w", id, err)
	}
	if err := validateCustomRoleID(roleID); err != nil {
		return "", "", "", fmt.Errorf("custom role identity %q has an invalid role_id: %w", id, err)
	}
	return workspace, namespace, roleID, nil
}

// validateCustomRoleID restricts the role id to a safe single path segment. The id is interpolated
// into the request path, so characters that alter path semantics (slash, dot-dot, query or fragment
// markers) would address a different resource; the service assigns UUID-shaped ids, which stay valid.
func validateCustomRoleID(value string) error {
	if value == "" {
		return fmt.Errorf("role_id must not be empty.")
	}
	if value != strings.TrimSpace(value) {
		return fmt.Errorf("role_id must not have leading or trailing whitespace.")
	}
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9', char == '-', char == '_':
		default:
			return fmt.Errorf("role_id must contain only letters, digits, hyphens and underscores.")
		}
	}
	return nil
}

// customRoleCreateBody maps the planned attributes onto the CreateCustomRole body. roleName and
// policyIds are required by the contract; the schema defaults make description and deniedPolicyIds
// known even when the configuration omits them, so they are sent with their planned value.
func customRoleCreateBody(plan customRoleResourceModel) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"roleName": plan.RoleName.ValueString(),
	}
	policyIDs, err := customRoleStringValues(plan.PolicyIds, true)
	if err != nil {
		return nil, fmt.Errorf("policy_ids: %w", err)
	}
	body["policyIds"] = policyIDs
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		body["description"] = plan.Description.ValueString()
	}
	if !plan.DeniedPolicyIds.IsNull() && !plan.DeniedPolicyIds.IsUnknown() {
		denied, deniedErr := customRoleStringValues(plan.DeniedPolicyIds, false)
		if deniedErr != nil {
			return nil, fmt.Errorf("denied_policy_ids: %w", deniedErr)
		}
		body["deniedPolicyIds"] = denied
	}
	return body, nil
}

// customRoleUpdateBody builds the full replacement body of UpdateCustomRole. The endpoint is the
// role's /full view and treats the three fields as the complete direct grant/denial set, so every
// field is sent on each update instead of only the changed ones.
func customRoleUpdateBody(plan customRoleResourceModel) (map[string]interface{}, error) {
	policyIDs, err := customRoleStringValues(plan.PolicyIds, true)
	if err != nil {
		return nil, fmt.Errorf("policy_ids: %w", err)
	}
	denied, err := customRoleStringValues(plan.DeniedPolicyIds, false)
	if err != nil {
		return nil, fmt.Errorf("denied_policy_ids: %w", err)
	}
	return map[string]interface{}{
		"description":     plan.Description.ValueString(),
		"policyIds":       policyIDs,
		"deniedPolicyIds": denied,
	}, nil
}

func customRoleStringValues(set types.Set, required bool) ([]string, error) {
	if set.IsUnknown() {
		return nil, fmt.Errorf("the value is not known yet")
	}
	if set.IsNull() {
		if required {
			return nil, fmt.Errorf("the value is required")
		}
		return []string{}, nil
	}
	values := make([]string, 0, len(set.Elements()))
	for index, element := range set.Elements() {
		text, ok := element.(types.String)
		if !ok {
			return nil, fmt.Errorf("element %d has unexpected type %T", index, element)
		}
		if text.IsNull() || text.IsUnknown() {
			return nil, fmt.Errorf("element %d is not a known string", index)
		}
		values = append(values, text.ValueString())
	}
	return values, nil
}

func customRoleHeaders(workspace string) map[string]*string {
	header := make(map[string]*string)
	header["workspace"] = helper.StringPointer(workspace)
	return header
}

// customRoleTransport is the slice of the Realtime Compute ROA surface the custom-role lifecycle
// uses, expressed as plain function values: the helpers take this struct instead of the concrete
// client so the create's identity contract — a role whose ownership this request cannot prove is
// never written to state — can be regression-tested with a fake transport without redeclaring the
// shared client's method names inside this package.
type customRoleTransport struct {
	post   func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error)
	put    func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error)
	delete func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}, autoRetry bool) (map[string]interface{}, error)
	get    func(apiProductCode, apiVersion, pathName string, query, headers map[string]*string, body interface{}) (map[string]interface{}, error)
}

func customRoleTransportFrom(client *connectivity.AliyunClient) customRoleTransport {
	return customRoleTransport{
		post:   client.RoaPost,
		put:    client.RoaPut,
		delete: client.RoaDelete,
		get:    client.RoaGetNoRetry,
	}
}

func customRoleCallWrite(ctx context.Context, client customRoleTransport, method, apiPath, workspace string, body interface{}, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	call := func() (map[string]interface{}, error) {
		switch method {
		case "POST":
			return client.post(customRoleProduct, customRoleVersion, apiPath, nil, customRoleHeaders(workspace), body, false)
		case "PUT":
			return client.put(customRoleProduct, customRoleVersion, apiPath, nil, customRoleHeaders(workspace), body, false)
		case "DELETE":
			return client.delete(customRoleProduct, customRoleVersion, apiPath, nil, customRoleHeaders(workspace), nil, false)
		default:
			return nil, fmt.Errorf("unsupported method %s", method)
		}
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, policy, call)
	if err != nil {
		return nil, err
	}
	if response == nil {
		return nil, fmt.Errorf("the service returned an empty response")
	}
	return response, nil
}

// customRoleDescribe returns the role details. An absent role is reported as an error recognized by
// customRoleIsNotFound; a response without data is an unreadable response instead.
func customRoleDescribe(ctx context.Context, client customRoleTransport, workspace, namespace, roleID string, timeout time.Duration) (map[string]interface{}, error) {
	apiPath := fmt.Sprintf(customRoleRoleFull, namespace, roleID)
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.get(customRoleProduct, customRoleVersion, apiPath, nil, customRoleHeaders(workspace), nil)
	})
	if err != nil {
		return nil, err
	}
	if response == nil {
		return nil, fmt.Errorf("DescribeCustomRole returned an empty response")
	}
	// A missing data field is an unreadable response, not evidence that the role is gone: only an
	// explicit not-found answer may make Read drop the resource from state or Delete skip the delete.
	raw, present := response["data"]
	if !present || raw == nil {
		return nil, fmt.Errorf("DescribeCustomRole response does not contain data")
	}
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeCustomRole response data has unexpected type %T", raw)
	}
	return object, nil
}

// customRoleList returns every custom role of one namespace. ListCustomRoles has no pagination
// parameters, so one response carries the complete collection; an absent data field is an
// unreadable response instead of an empty list.
func customRoleList(ctx context.Context, client customRoleTransport, workspace, namespace string, timeout time.Duration) ([]map[string]interface{}, error) {
	apiPath := fmt.Sprintf(customRoleListPath, namespace)
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.get(customRoleProduct, customRoleVersion, apiPath, nil, customRoleHeaders(workspace), nil)
	})
	if err != nil {
		return nil, err
	}
	if response == nil {
		return nil, fmt.Errorf("ListCustomRoles returned an empty response")
	}
	raw, present := response["data"]
	if !present {
		return nil, fmt.Errorf("ListCustomRoles response does not contain data")
	}
	if raw == nil {
		return []map[string]interface{}{}, nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ListCustomRoles response data has unexpected type %T", raw)
	}
	objects := make([]map[string]interface{}, 0, len(rows))
	for index, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("ListCustomRoles row %d has unexpected type %T", index, row)
		}
		objects = append(objects, object)
	}
	return objects, nil
}

func customRoleFindByName(ctx context.Context, client customRoleTransport, workspace, namespace, roleName string, timeout time.Duration) (map[string]interface{}, error) {
	roles, err := customRoleList(ctx, client, workspace, namespace, timeout)
	if err != nil {
		return nil, err
	}
	var match map[string]interface{}
	for _, role := range roles {
		name, present, nameErr := customRoleStringField(role, "roleName")
		if nameErr != nil {
			return nil, nameErr
		}
		if !present || name != roleName {
			continue
		}
		if match != nil {
			return nil, fmt.Errorf("ListCustomRoles returned more than one role named %q", roleName)
		}
		match = role
	}
	return match, nil
}

func customRoleResponseRoleID(response map[string]interface{}) (string, error) {
	raw, present := response["data"]
	if !present || raw == nil {
		return "", fmt.Errorf("CreateCustomRole response does not contain data")
	}
	object, ok := raw.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("CreateCustomRole response data has unexpected type %T", raw)
	}
	roleID, present, err := customRoleStringField(object, "roleId")
	if err != nil {
		return "", err
	}
	if !present || roleID == "" {
		return "", fmt.Errorf("CreateCustomRole response does not contain a readable roleId")
	}
	if err := validateCustomRoleID(roleID); err != nil {
		return "", fmt.Errorf("CreateCustomRole response contains an unusable roleId: %w", err)
	}
	return roleID, nil
}

// customRoleLookupRoleIDByName finds the role id of the named role after a create whose result or
// response could not be read. An empty result without error means no visible role carries the name
// yet. The lookup runs without the caller's cancellation so a cancelled or timed-out create can
// still recover the identity the service already created.
func customRoleLookupRoleIDByName(ctx context.Context, client customRoleTransport, workspace, namespace, roleName string) (string, error) {
	lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	role, err := customRoleFindByName(lookupCtx, client, workspace, namespace, roleName, 30*time.Second)
	if err != nil {
		return "", err
	}
	if role == nil {
		return "", nil
	}
	roleID, present, readErr := customRoleStringField(role, "roleId")
	if readErr != nil {
		return "", readErr
	}
	if !present || roleID == "" {
		return "", fmt.Errorf("the recovered role has no readable roleId")
	}
	if err := validateCustomRoleID(roleID); err != nil {
		return "", fmt.Errorf("the recovered role has an unusable roleId: %w", err)
	}
	return roleID, nil
}

// customRoleRecoverCreatedRole looks the role up by name after an uncertain create failure. It
// returns the role id of a role that is now visible under the name, as a candidate: without a
// request correlation the provider cannot prove this request created it, so the caller reports the
// candidate for the user to verify and import instead of writing it to state.
func customRoleRecoverCreatedRole(ctx context.Context, client customRoleTransport, workspace, namespace, roleName string, cause error) (string, error) {
	if !customRoleCreateResultUncertain(cause) {
		return "", nil
	}
	roleID, err := customRoleLookupRoleIDByName(ctx, client, workspace, namespace, roleName)
	if err != nil {
		return "", fmt.Errorf("CreateCustomRole failed with %s, and looking the role up by name also failed: %s", customRoleErrorMessage(cause), customRoleErrorMessage(err))
	}
	if roleID == "" {
		return "", nil
	}
	return roleID, nil
}

// customRoleCreateResultUncertain reports whether a failed CreateCustomRole may still have created
// the role. Transport timeouts, cancellation and 5xx answers do not prove rejection; deterministic
// product answers do.
func customRoleCreateResultUncertain(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if errors.Is(err, connectivity.ErrRpcRejectedResponse) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, connectivity.ErrUnreadableResponse) {
		return true
	}
	// The ROA client decodes the body before it classifies the HTTP status, so an undecodable body
	// reaches the caller as a JSON error even when the write itself succeeded.
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return true
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) && sdkErr.StatusCode != nil && *sdkErr.StatusCode >= 500 {
		return true
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"timeout", "timed out", "connection reset", "connection refused", "broken pipe",
		"unexpected eof", "no such host", "tls handshake", "server closed",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

// customRoleWaitForVisible polls the role until it exists and the service reports the planned
// description and direct grant/denial sets. Visibility alone is not enough: the create response may
// be visible before the granted policies are, and writing that intermediate view would disagree with
// the plan and make the next refresh show a diff.
func customRoleWaitForVisible(ctx context.Context, client customRoleTransport, id string, prior *customRoleResourceModel, timeout time.Duration) (*customRoleResourceModel, error) {
	var model *customRoleResourceModel
	stateConf := &retry.StateChangeConf{
		Pending: []string{"MISSING"},
		Target:  []string{"VISIBLE"},
		Refresh: func() (interface{}, string, error) {
			current, found, err := customRoleRefresh(ctx, client, id, prior, timeout)
			if err != nil {
				return nil, "", err
			}
			if !found {
				// A nil result is treated as not-found by StateChangeConf; a sentinel keeps the
				// visibility wait polling until the timeout.
				return struct{}{}, "MISSING", nil
			}
			if !customRoleMatchesPlan(prior, current) {
				return current, "MISSING", nil
			}
			model = current
			return current, "VISIBLE", nil
		},
		Timeout:    timeout,
		Delay:      2 * time.Second,
		MinTimeout: 1 * time.Second,
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return nil, customRoleWaitError(err, model)
	}
	if model == nil {
		return nil, fmt.Errorf("the custom role %s did not become visible with the planned configuration", id)
	}
	return model, nil
}

// customRoleWaitError adds the last observed configuration to a wait timeout so a permanent
// mismatch is distinguishable from a slow service.
func customRoleWaitError(err error, model *customRoleResourceModel) error {
	if model == nil {
		return err
	}
	return fmt.Errorf("%w (the last read reported description %q, %d direct grants and %d direct denials)", err, model.Description.ValueString(), len(model.PolicyIds.Elements()), len(model.DeniedPolicyIds.Elements()))
}

// customRoleWaitForUpdated polls the role until the service reports the planned direct grants,
// direct denials and description. UpdateCustomRole may return before the new configuration is
// visible; writing the plan into state without this wait would make the next refresh show a diff.
func customRoleWaitForUpdated(ctx context.Context, client customRoleTransport, id string, plan *customRoleResourceModel, timeout time.Duration) (*customRoleResourceModel, error) {
	var model *customRoleResourceModel
	stateConf := &retry.StateChangeConf{
		Pending: []string{"PENDING"},
		Target:  []string{"UPDATED"},
		Refresh: func() (interface{}, string, error) {
			current, found, err := customRoleRefresh(ctx, client, id, plan, timeout)
			if err != nil {
				return nil, "", err
			}
			if !found {
				return nil, "", fmt.Errorf("the custom role %s disappeared during the update", id)
			}
			model = current
			if customRoleMatchesPlan(plan, current) {
				return current, "UPDATED", nil
			}
			return current, "PENDING", nil
		},
		Timeout:    timeout,
		Delay:      2 * time.Second,
		MinTimeout: 1 * time.Second,
	}
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return nil, customRoleWaitError(err, model)
	}
	if model == nil {
		return nil, fmt.Errorf("the custom role %s did not report the updated configuration", id)
	}
	return model, nil
}

// customRoleMatchesPlan compares the fields UpdateCustomRole controls. The policy collections are
// compared as sets because the service does not promise to keep the requested order.
func customRoleMatchesPlan(plan, current *customRoleResourceModel) bool {
	if plan == nil || current == nil {
		return false
	}
	if plan.Description.IsNull() || plan.Description.IsUnknown() || current.Description.IsNull() || current.Description.IsUnknown() {
		return false
	}
	if plan.Description.ValueString() != current.Description.ValueString() {
		return false
	}
	plannedPolicies, err := customRoleStringValues(plan.PolicyIds, true)
	if err != nil {
		return false
	}
	currentPolicies, err := customRoleStringValues(current.PolicyIds, true)
	if err != nil {
		return false
	}
	plannedDenied, err := customRoleStringValues(plan.DeniedPolicyIds, false)
	if err != nil {
		return false
	}
	currentDenied, err := customRoleStringValues(current.DeniedPolicyIds, false)
	if err != nil {
		return false
	}
	return customRoleSameStringSet(plannedPolicies, currentPolicies) && customRoleSameStringSet(plannedDenied, currentDenied)
}

func customRoleSameStringSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	seen := make(map[string]int, len(left))
	for _, value := range left {
		seen[value]++
	}
	for _, value := range right {
		if seen[value] == 0 {
			return false
		}
		seen[value]--
	}
	return true
}

func customRoleWaitForGone(ctx context.Context, client customRoleTransport, workspace, namespace, roleID string, timeout time.Duration) error {
	stateConf := &retry.StateChangeConf{
		Pending: []string{"EXISTS"},
		// An empty target is the absence condition: StateChangeConf completes when Refresh
		// returns a nil result, which is how a gone role is reported.
		Target: []string{},
		Refresh: func() (interface{}, string, error) {
			object, err := customRoleDescribe(ctx, client, workspace, namespace, roleID, timeout)
			if err != nil {
				if customRoleIsNotFound(err) {
					return nil, "", nil
				}
				return nil, "", err
			}
			return object, "EXISTS", nil
		},
		Timeout:    timeout,
		Delay:      2 * time.Second,
		MinTimeout: 1 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

// customRoleRefresh reads the role and maps it onto the resource model. found=false means the role
// is gone, which only an explicit not-found answer can prove.
func customRoleRefresh(ctx context.Context, client customRoleTransport, id string, prior *customRoleResourceModel, timeout time.Duration) (*customRoleResourceModel, bool, error) {
	workspace, namespace, roleID, err := customRoleParseID(id)
	if err != nil {
		return nil, false, fmt.Errorf("reading %s: %w", customRoleTypeName, err)
	}
	object, err := customRoleDescribe(ctx, client, workspace, namespace, roleID, timeout)
	if err != nil {
		if customRoleIsNotFound(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("reading %s %s: %s", customRoleTypeName, id, customRoleErrorMessage(err))
	}
	model, err := customRoleStateFromObject(id, object, prior)
	if err != nil {
		return nil, false, fmt.Errorf("reading %s %s: %w", customRoleTypeName, id, err)
	}
	return model, true, nil
}

func customRoleStateFromObject(id string, object map[string]interface{}, prior *customRoleResourceModel) (*customRoleResourceModel, error) {
	workspace, namespace, roleID, err := customRoleParseID(id)
	if err != nil {
		return nil, err
	}
	if value, present, fieldErr := customRoleStringField(object, "workspace"); fieldErr != nil {
		return nil, fieldErr
	} else if present && value != "" && value != workspace {
		return nil, fmt.Errorf("the role reports workspace %q but the identity records %q", value, workspace)
	}
	if value, present, fieldErr := customRoleStringField(object, "namespace"); fieldErr != nil {
		return nil, fieldErr
	} else if present && value != "" && value != namespace {
		return nil, fmt.Errorf("the role reports namespace %q but the identity records %q", value, namespace)
	}
	// The role id is the identity the path addressed; a response that reports a different one is
	// another role's object and must not be adopted into this resource's state.
	if value, present, fieldErr := customRoleStringField(object, "roleId"); fieldErr != nil {
		return nil, fieldErr
	} else if present && value != "" && value != roleID {
		return nil, fmt.Errorf("the role reports roleId %q but the identity records %q", value, roleID)
	}
	roleName, present, err := customRoleStringField(object, "roleName")
	if err != nil {
		return nil, err
	}
	if !present || roleName == "" {
		if prior == nil || prior.RoleName.IsNull() || prior.RoleName.IsUnknown() {
			return nil, fmt.Errorf("the response does not contain a readable roleName")
		}
		roleName = prior.RoleName.ValueString()
	}

	// An omitted description or policy collection is the service's report of an empty value, not an
	// unknown one: the value is cleared instead of falling back to the prior state, so drift stays
	// visible in Read and the update wait only converges on values the service actually reported.
	description := types.StringValue("")
	if value, present, fieldErr := customRoleStringField(object, "description"); fieldErr != nil {
		return nil, fieldErr
	} else if present {
		description = types.StringValue(value)
	}

	directIDs, directPresent, err := customRolePolicyIDs(object["policies"])
	if err != nil {
		return nil, err
	}
	if !directPresent {
		directIDs = []string{}
	}

	deniedIDs, deniedPresent, err := customRoleDeniedPolicyIDs(object["deniedPolicies"])
	if err != nil {
		return nil, err
	}
	if !deniedPresent {
		deniedIDs = []string{}
	}

	policies, err := customRolePolicyObjects(object["policies"])
	if err != nil {
		return nil, err
	}
	deniedPolicies, err := customRoleDeniedPolicyObjects(object["deniedPolicies"])
	if err != nil {
		return nil, err
	}
	preDefined, _, err := customRoleBoolField(object, "preDefined")
	if err != nil {
		return nil, err
	}
	createdAt, _, err := customRoleInt64Field(object, "createdAt")
	if err != nil {
		return nil, err
	}
	modifiedAt, _, err := customRoleInt64Field(object, "modifiedAt")
	if err != nil {
		return nil, err
	}

	model := &customRoleResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:              types.StringValue(id),
		Workspace:       types.StringValue(workspace),
		Namespace:       types.StringValue(namespace),
		RoleName:        types.StringValue(roleName),
		Description:     description,
		PolicyIds:       customRoleStringSetValue(directIDs),
		DeniedPolicyIds: customRoleStringSetValue(deniedIDs),
		RoleId:          types.StringValue(roleID),
		PreDefined:      preDefined,
		CreatedAt:       createdAt,
		ModifiedAt:      modifiedAt,
		Policies:        policies,
		DeniedPolicies:  deniedPolicies,
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}
	return model, nil
}

func customRoleStringSetValue(values []string) types.Set {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.SetValueMust(types.StringType, elements)
}

// customRolePolicyIDs extracts directly granted policy ids. Entries without a source are treated
// as direct, which is the shape of the create response.
func customRolePolicyIDs(raw interface{}) ([]string, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("policies has unexpected type %T", raw)
	}
	ids := make([]string, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for index, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return nil, false, fmt.Errorf("policies[%d] has unexpected type %T", index, row)
		}
		source, present, err := customRoleStringField(object, "source")
		if err != nil {
			return nil, false, err
		}
		if present && source != "" && source != "DIRECT" {
			continue
		}
		policyID, present, err := customRoleStringField(object, "policyId")
		if err != nil {
			return nil, false, err
		}
		if !present || policyID == "" {
			return nil, false, fmt.Errorf("policies[%d] has no readable policyId", index)
		}
		if _, duplicate := seen[policyID]; duplicate {
			continue
		}
		seen[policyID] = struct{}{}
		ids = append(ids, policyID)
	}
	return ids, true, nil
}

func customRoleDeniedPolicyIDs(raw interface{}) ([]string, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("deniedPolicies has unexpected type %T", raw)
	}
	ids := make([]string, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for index, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return nil, false, fmt.Errorf("deniedPolicies[%d] has unexpected type %T", index, row)
		}
		policyID, present, err := customRoleStringField(object, "policyId")
		if err != nil {
			return nil, false, err
		}
		if !present || policyID == "" {
			return nil, false, fmt.Errorf("deniedPolicies[%d] has no readable policyId", index)
		}
		if _, duplicate := seen[policyID]; duplicate {
			continue
		}
		seen[policyID] = struct{}{}
		ids = append(ids, policyID)
	}
	return ids, true, nil
}

func customRolePolicyObjects(raw interface{}) (types.List, error) {
	if raw == nil {
		return types.ListValueMust(customRolePolicyObjType, []attr.Value{}), nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(customRolePolicyObjType), fmt.Errorf("policies has unexpected type %T", raw)
	}
	type entry struct {
		id     string
		name   string
		source string
	}
	entries := make([]entry, 0, len(rows))
	for index, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return types.ListNull(customRolePolicyObjType), fmt.Errorf("policies[%d] has unexpected type %T", index, row)
		}
		policyID, _, err := customRoleStringField(object, "policyId")
		if err != nil {
			return types.ListNull(customRolePolicyObjType), fmt.Errorf("policies[%d]: %w", index, err)
		}
		policyName, _, err := customRoleStringField(object, "policyName")
		if err != nil {
			return types.ListNull(customRolePolicyObjType), fmt.Errorf("policies[%d]: %w", index, err)
		}
		source, present, err := customRoleStringField(object, "source")
		if err != nil {
			return types.ListNull(customRolePolicyObjType), fmt.Errorf("policies[%d]: %w", index, err)
		}
		if !present || source == "" {
			source = "DIRECT"
		}
		entries = append(entries, entry{id: policyID, name: policyName, source: source})
	}
	// The service does not promise an order for the effective policy view; sort it so a refresh and
	// an import always produce the same state.
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].id != entries[j].id {
			return entries[i].id < entries[j].id
		}
		return entries[i].source < entries[j].source
	})
	elements := make([]attr.Value, 0, len(entries))
	for index, item := range entries {
		element, diags := types.ObjectValue(customRolePolicyAttrTypes, map[string]attr.Value{
			"policy_id":   types.StringValue(item.id),
			"policy_name": types.StringValue(item.name),
			"source":      types.StringValue(item.source),
		})
		if diags.HasError() {
			return types.ListNull(customRolePolicyObjType), fmt.Errorf("building policies[%d]: %v", index, diags)
		}
		elements = append(elements, element)
	}
	return types.ListValueMust(customRolePolicyObjType, elements), nil
}

func customRoleDeniedPolicyObjects(raw interface{}) (types.List, error) {
	if raw == nil {
		return types.ListValueMust(customRoleDeniedPolicyObjType, []attr.Value{}), nil
	}
	rows, ok := raw.([]interface{})
	if !ok {
		return types.ListNull(customRoleDeniedPolicyObjType), fmt.Errorf("deniedPolicies has unexpected type %T", raw)
	}
	type entry struct {
		id   string
		name string
	}
	entries := make([]entry, 0, len(rows))
	for index, row := range rows {
		object, ok := row.(map[string]interface{})
		if !ok {
			return types.ListNull(customRoleDeniedPolicyObjType), fmt.Errorf("deniedPolicies[%d] has unexpected type %T", index, row)
		}
		policyID, _, err := customRoleStringField(object, "policyId")
		if err != nil {
			return types.ListNull(customRoleDeniedPolicyObjType), fmt.Errorf("deniedPolicies[%d]: %w", index, err)
		}
		policyName, _, err := customRoleStringField(object, "policyName")
		if err != nil {
			return types.ListNull(customRoleDeniedPolicyObjType), fmt.Errorf("deniedPolicies[%d]: %w", index, err)
		}
		entries = append(entries, entry{id: policyID, name: policyName})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].id < entries[j].id })
	elements := make([]attr.Value, 0, len(entries))
	for index, item := range entries {
		element, diags := types.ObjectValue(customRoleDeniedPolicyAttrTypes, map[string]attr.Value{
			"policy_id":   types.StringValue(item.id),
			"policy_name": types.StringValue(item.name),
		})
		if diags.HasError() {
			return types.ListNull(customRoleDeniedPolicyObjType), fmt.Errorf("building deniedPolicies[%d]: %v", index, diags)
		}
		elements = append(elements, element)
	}
	return types.ListValueMust(customRoleDeniedPolicyObjType, elements), nil
}

func customRoleStringField(object map[string]interface{}, key string) (string, bool, error) {
	raw, present := object[key]
	if !present || raw == nil {
		return "", false, nil
	}
	value, ok := raw.(string)
	if !ok {
		return "", false, fmt.Errorf("the %s field has unexpected type %T", key, raw)
	}
	return value, true, nil
}

func customRoleBoolField(object map[string]interface{}, key string) (types.Bool, bool, error) {
	raw, present := object[key]
	if !present || raw == nil {
		return types.BoolNull(), false, nil
	}
	value, ok := raw.(bool)
	if !ok {
		return types.BoolNull(), false, fmt.Errorf("the %s field has unexpected type %T", key, raw)
	}
	return types.BoolValue(value), true, nil
}

func customRoleInt64Field(object map[string]interface{}, key string) (types.Int64, bool, error) {
	value, present, err := vvpNamespaceIntField(object, key)
	if err != nil {
		return types.Int64Null(), false, err
	}
	if !present {
		return types.Int64Null(), false, nil
	}
	return types.Int64Value(value), true, nil
}

func customRoleFirstString(object map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if value, present := object[key]; present && value != nil {
			if text, ok := value.(string); ok {
				return text
			}
		}
	}
	return ""
}

func customRoleSDKErrorDetails(sdkErr *tea.SDKError) (code, message string) {
	if sdkErr == nil {
		return "", ""
	}
	// formatError passes tea.ToString(nil), which renders as "<nil>", for an absent code or
	// message. Treat that sentinel as absent so the business fields in Data are still read.
	if sdkErr.Code != nil {
		if candidate := strings.TrimSpace(*sdkErr.Code); candidate != "" && candidate != "<nil>" {
			code = candidate
		}
	}
	if sdkErr.Message != nil {
		if candidate := strings.TrimSpace(*sdkErr.Message); candidate != "" && candidate != "<nil>" {
			message = candidate
		}
	}
	// tea.SDKError.Data is a JSON-encoded copy of the response body, not a map.
	if sdkErr.Data != nil && strings.TrimSpace(*sdkErr.Data) != "" {
		var data map[string]interface{}
		if json.Unmarshal([]byte(*sdkErr.Data), &data) == nil {
			if code == "" {
				code = customRoleFirstString(data, "errorCode", "code", "Code")
			}
			if message == "" {
				message = customRoleFirstString(data, "errorMessage", "message", "Message")
			}
		}
	}
	return code, message
}

func customRoleErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		code, message := customRoleSDKErrorDetails(sdkErr)
		switch {
		case code != "" && message != "":
			return fmt.Sprintf("%s: %s", code, message)
		case message != "":
			return message
		case code != "":
			return code
		}
	}
	return err.Error()
}

// customRoleIsNotFound recognizes a missing role across the transport and business layers. A bare
// empty business error code is not treated as not found, because the ROA formatter reports several
// unrelated business failures with an empty Code.
func customRoleIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.NotFoundError(err) {
		return true
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	if sdkErr.StatusCode != nil && *sdkErr.StatusCode == 404 {
		return true
	}
	code, _ := customRoleSDKErrorDetails(sdkErr)
	return customRoleNotFoundCode(code)
}

func customRoleNotFoundCode(code string) bool {
	normalized := strings.ToLower(strings.TrimSpace(code))
	if normalized == "" {
		return false
	}
	switch normalized {
	case "990301", "404":
		return true
	}
	for _, marker := range []string{"notfound", "not_found", "not-exist", "notexist", "not_exist", "no_such", "does_not_exist"} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}
