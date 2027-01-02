// Framework resource for alicloud_pai_workspace_default_workspace.
//
// The account-level default workspace is a singleton per region: the API exposes create (REST
// POST), get and "set default" but no update of the business fields and no delete. The service
// assigns the description; env_types is the only configurable business attribute. The resource
// adopts an existing singleton only when env_types matches and removes only Terraform state on destroy.
package paiworkspace

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	defaultWorkspaceTypeName = "alicloud_pai_workspace_default_workspace"
	defaultWorkspacePath     = "/api/v1/defaultWorkspaces"
	// The API reports an absent default workspace with this product code and HTTP 404.
	defaultWorkspaceNotFoundCode   = "100400020"
	defaultWorkspaceDefaultTimeout = 20 * time.Minute
	defaultWorkspaceReadTimeout    = 2 * time.Minute
)

var (
	_ resource.Resource                = &defaultWorkspaceResource{}
	_ resource.ResourceWithImportState = &defaultWorkspaceResource{}
	_ resource.ResourceWithModifyPlan  = &defaultWorkspaceResource{}
)

func NewDefaultWorkspaceResource() resource.Resource {
	return &defaultWorkspaceResource{}
}

// defaultWorkspaceEnvTypesValidator enforces the two documentable modes: a
// simple-mode workspace contains only prod, and a standard-mode workspace contains dev and prod.
type defaultWorkspaceEnvTypesValidator struct{}

func (v defaultWorkspaceEnvTypesValidator) Description(context.Context) string {
	return "env_types must be [`prod`] or [`dev`, `prod`]"
}

func (v defaultWorkspaceEnvTypesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v defaultWorkspaceEnvTypesValidator) ValidateSet(ctx context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	// A configured variable can be unknown at plan time. The framework rejects unknown
	// elements when they are decoded into a slice, so defer validation until the set is known.
	for _, element := range req.ConfigValue.Elements() {
		if element.IsUnknown() {
			return
		}
	}
	var values []string
	resp.Diagnostics.Append(req.ConfigValue.ElementsAs(ctx, &values, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := defaultWorkspaceValidateEnvTypes(values); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid env_types", err.Error())
	}
}

// defaultWorkspaceValidateEnvTypes enforces the two supported modes. It is shared by the
// config validator and Create: a value that is unknown during validation is only checked
// once the framework resolves it before the create request is sent.
func defaultWorkspaceValidateEnvTypes(values []string) error {
	hasDev, hasProd := false, false
	for _, value := range values {
		switch value {
		case "dev":
			hasDev = true
		case "prod":
			hasProd = true
		}
	}
	if (len(values) == 1 && hasProd) || (len(values) == 2 && hasDev && hasProd) {
		return nil
	}
	return fmt.Errorf("env_types must be [`prod`] for a simple-mode workspace or [`dev`, `prod`] for a standard-mode workspace")
}

// defaultWorkspaceRecoveryContext derives an independent, bounded context for a follow-up read
// after a failed write or wait. It intentionally drops the parent's cancellation and deadline:
// the operation context can be expired exactly when the recovery read is needed.
func defaultWorkspaceRecoveryContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(parent), defaultWorkspaceReadTimeout)
}

type defaultWorkspaceResource struct {
	fwadapt.ResourceBase
}

type defaultWorkspaceResourceModel struct {
	Id              types.String   `tfsdk:"id"`
	WorkspaceId     types.String   `tfsdk:"workspace_id"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
	Description     types.String   `tfsdk:"description"`
	EnvTypes        types.Set      `tfsdk:"env_types"`
	WorkspaceName   types.String   `tfsdk:"workspace_name"`
	DisplayName     types.String   `tfsdk:"display_name"`
	Creator         types.String   `tfsdk:"creator"`
	Owner           types.List     `tfsdk:"owner"`
	Status          types.String   `tfsdk:"status"`
	Conditions      types.List     `tfsdk:"conditions"`
	GmtCreateTime   types.String   `tfsdk:"gmt_create_time"`
	GmtModifiedTime types.String   `tfsdk:"gmt_modified_time"`
}

func defaultWorkspaceOwnerAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"user_id":   types.StringType,
		"user_name": types.StringType,
		"user_kp":   types.StringType,
	}
}

func defaultWorkspaceConditionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":    types.StringType,
		"code":    types.Int64Type,
		"message": types.StringType,
	}
}

func (r *defaultWorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = defaultWorkspaceTypeName
}

// Object-valued attributes use a list of object types to stay compatible with Terraform Plugin Protocol 5.
func (r *defaultWorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the default workspace, which is its `WorkspaceId`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the default workspace, which is the `WorkspaceId` returned by the API and has the same value as `id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "The description of the default workspace. The service assigns it when the default workspace is created; the create API does not accept a custom description.",
			},
			"env_types": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The environments contained in the default workspace. A simple-mode workspace contains `prod`; a standard-mode workspace contains `dev` and `prod`. Changing it forces a replacement.",
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.OneOf("dev", "prod")),
					defaultWorkspaceEnvTypesValidator{},
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"workspace_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the default workspace, which is unique in the region.",
			},
			"display_name": schema.StringAttribute{
				Computed:    true,
				Description: "The display name of the default workspace.",
			},
			"creator": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the Alibaba Cloud account that created the default workspace.",
			},
			"owner": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: defaultWorkspaceOwnerAttrTypes()},
				Description: "The owner of the default workspace.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the default workspace. Valid values: `ENABLED`, `INITIALIZING`, `FAILURE`, `DISABLED`, `FROZEN`, `UPDATING`.",
			},
			"conditions": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: defaultWorkspaceConditionAttrTypes()},
				Description: "The details of the stages in the default workspace creation process.",
			},
			"gmt_create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the default workspace was created, in ISO 8601 format.",
			},
			"gmt_modified_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the default workspace was last modified, in ISO 8601 format.",
			},
		},
	}
}

// ModifyPlan warns before a replacement that cannot succeed: the remote singleton cannot be
// modified, and destroy only clears this resource's state.
func (r *defaultWorkspaceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state defaultWorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.EnvTypes.IsNull() {
		return
	}
	if defaultWorkspaceEnvTypesUnknown(plan.EnvTypes) {
		// RequiresReplace has no unknown exemption: an unknown set is unequal to the state
		// value at plan time, so Terraform may plan a replacement. Warn that applying it
		// cannot succeed, because the singleton cannot be modified or deleted.
		resp.Diagnostics.AddWarning(
			"The default workspace environments may change",
			"env_types is unknown at plan time, so it cannot be compared with the value in state. If the resolved value differs, Terraform plans a replacement. Applying it removes this resource from the Terraform state (destroy only clears state) and then fails because the existing default workspace cannot be modified or deleted. Confirm the resolved value before applying.",
		)
		return
	}
	if !plan.EnvTypes.Equal(state.EnvTypes) {
		resp.Diagnostics.AddWarning(
			"Changing the default workspace environments cannot succeed",
			"Changing env_types plans a replacement. Applying it removes this resource from the Terraform state (destroy only clears state) and then fails because the existing default workspace cannot be modified or deleted. Revert env_types to the value in state, or import the existing default workspace and align the configuration with it.",
		)
	}
}

func defaultWorkspaceEnvTypesUnknown(value types.Set) bool {
	if value.IsNull() || value.IsUnknown() {
		return value.IsUnknown()
	}
	for _, element := range value.Elements() {
		if element.IsUnknown() {
			return true
		}
	}
	return false
}

func (r *defaultWorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan defaultWorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, defaultWorkspaceDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	configuredEnvTypes, envDiagnostics := defaultWorkspaceSetToStrings(ctx, plan.EnvTypes)
	resp.Diagnostics.Append(envDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Validation is deferred when the set is unknown at plan time, and the framework does not
	// re-run config validators before Create. Check the resolved value again before any read or
	// write so an invalid combination never reaches the API.
	if validateErr := defaultWorkspaceValidateEnvTypes(configuredEnvTypes); validateErr != nil {
		resp.Diagnostics.AddAttributeError(path.Root("env_types"), "Invalid env_types", validateErr.Error())
		return
	}

	// The pre-read is bounded by the read budget, not the whole create budget: an unlimited
	// throttling retry here must not consume the deadline that the write and the status wait need.
	existing, err := defaultWorkspaceGet(opCtx, r.Meta(), defaultWorkspaceReadTimeout)
	if err != nil && !errs.NotFoundError(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the existing default workspace", defaultWorkspaceTypeName),
			err.Error(),
		)
		return
	}
	if err == nil && existing != nil && defaultWorkspaceString(existing["WorkspaceId"]) != "" {
		// A default workspace already exists. It is a singleton that cannot be modified or
		// deleted, so it is adopted only when the immutable configuration matches it.
		if matchErr := defaultWorkspaceMatchConfig(plan, existing); matchErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the default workspace already exists", defaultWorkspaceTypeName),
				matchErr.Error(),
			)
			return
		}
	} else {
		request := map[string]interface{}{
			"EnvTypes": configuredEnvTypes,
		}
		if _, createErr := defaultWorkspaceCreate(opCtx, r.Meta(), request, operationTimeout); createErr != nil {
			// The create may have succeeded even though its response was lost or the operation
			// context expired while the request was in flight. The POST has no idempotency token:
			// NonIdempotentWritePolicy does not replay transport or 5xx failures, while throttling
			// rejections happen before execution and may be retried. This follow-up read decides
			// the outcome instead of retrying the write, and it uses its own bounded context
			// because opCtx may already be expired.
			recoveryCtx, cancelRecovery := defaultWorkspaceRecoveryContext(ctx)
			recovered, getErr := defaultWorkspaceGet(recoveryCtx, r.Meta(), defaultWorkspaceReadTimeout)
			cancelRecovery()
			if getErr != nil || recovered == nil || defaultWorkspaceString(recovered["WorkspaceId"]) == "" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling the create default workspace API", defaultWorkspaceTypeName),
					errs.WrapErrorf(createErr, "Creating %s: calling the create default workspace API", defaultWorkspaceTypeName).Error(),
				)
				return
			}
			if matchErr := defaultWorkspaceMatchConfig(plan, recovered); matchErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: the default workspace was created with different values", defaultWorkspaceTypeName),
					matchErr.Error(),
				)
				return
			}
		}
	}

	object, waitErr := defaultWorkspaceWaitForEnabled(opCtx, r.Meta(), operationTimeout)
	if waitErr != nil {
		// The create may still have reached ENABLED after the operation deadline. Recover with a
		// bounded read that does not inherit the expired parent, and track the object only when it
		// matches the configuration, so an unrelated singleton is never persisted as this resource.
		recoveryCtx, cancelRecovery := defaultWorkspaceRecoveryContext(ctx)
		if final, getErr := defaultWorkspaceGet(recoveryCtx, r.Meta(), defaultWorkspaceReadTimeout); getErr == nil && final != nil && defaultWorkspaceString(final["WorkspaceId"]) != "" {
			if matchErr := defaultWorkspaceMatchConfig(plan, final); matchErr == nil {
				if state, stateDiagnostics := defaultWorkspaceState(ctx, final, &plan); !stateDiagnostics.HasError() {
					resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
				}
			}
		}
		cancelRecovery()
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the default workspace to become enabled", defaultWorkspaceTypeName),
			errs.WrapErrorf(waitErr, "Creating %s: waiting for the default workspace to become enabled", defaultWorkspaceTypeName).Error(),
		)
		return
	}
	if object == nil || defaultWorkspaceString(object["WorkspaceId"]) == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: after create", defaultWorkspaceTypeName),
			"The default workspace is not visible or has no ID after creation.",
		)
		return
	}
	if matchErr := defaultWorkspaceMatchConfig(plan, object); matchErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: the resulting default workspace does not match the configuration", defaultWorkspaceTypeName),
			matchErr.Error(),
		)
		return
	}

	state, stateDiagnostics := defaultWorkspaceState(ctx, object, &plan)
	resp.Diagnostics.Append(stateDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *defaultWorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state defaultWorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := defaultWorkspaceGet(ctx, r.Meta(), defaultWorkspaceReadTimeout)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling the get default workspace API", defaultWorkspaceTypeName),
			err.Error(),
		)
		return
	}
	if object == nil || defaultWorkspaceString(object["WorkspaceId"]) == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid get default workspace response", defaultWorkspaceTypeName),
			"The get default workspace API returned a successful response without WorkspaceId; the existing state was preserved.",
		)
		return
	}
	actualId := defaultWorkspaceString(object["WorkspaceId"])
	// UpdateDefaultWorkspace can move the default to another workspace outside Terraform.
	// Re-identifying state silently would make this resource manage an object it never
	// addressed, so the old identity is dropped and the next plan reports the new default.
	if priorId := state.Id; !priorId.IsNull() && !priorId.IsUnknown() && priorId.ValueString() != "" && priorId.ValueString() != actualId {
		resp.State.RemoveResource(ctx)
		return
	}

	model, stateDiagnostics := defaultWorkspaceState(ctx, object, &state)
	resp.Diagnostics.Append(stateDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update only refreshes state: env_types requires replacement and description is computed, so
// there is no in-place update path, and the API can only change which workspace is the default.
// An update must never return empty state, so a disappeared or switched default is reported as an
// error here; the disappearance itself is handled by Refresh/Read.
func (r *defaultWorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state defaultWorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := defaultWorkspaceGet(ctx, r.Meta(), defaultWorkspaceReadTimeout)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the default workspace no longer exists", defaultWorkspaceTypeName),
				"The account has no default workspace in this region. Run terraform refresh (or plan) so the resource is removed from state, then create it again.",
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling the get default workspace API", defaultWorkspaceTypeName),
			err.Error(),
		)
		return
	}
	if object == nil || defaultWorkspaceString(object["WorkspaceId"]) == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid get default workspace response", defaultWorkspaceTypeName),
			"The get default workspace API returned a successful response without WorkspaceId; the existing state was preserved.",
		)
		return
	}
	actualId := defaultWorkspaceString(object["WorkspaceId"])
	if priorId := state.Id; !priorId.IsNull() && !priorId.IsUnknown() && priorId.ValueString() != "" && priorId.ValueString() != actualId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the account default workspace changed outside Terraform", defaultWorkspaceTypeName),
			fmt.Sprintf("State tracks workspace %q but the account default is now %q. Run terraform refresh (or plan) so the stale identity is dropped, then align the configuration with the new default workspace.", priorId.ValueString(), actualId),
		)
		return
	}

	model, stateDiagnostics := defaultWorkspaceState(ctx, object, &plan)
	resp.Diagnostics.Append(stateDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Delete only removes the Terraform state. The AIWorkSpace API exposes no operation that deletes
// the account's default workspace, so destroying the resource leaves the singleton in place.
func (r *defaultWorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state defaultWorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *defaultWorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	object, err := defaultWorkspaceGet(ctx, r.Meta(), defaultWorkspaceReadTimeout)
	if err != nil {
		if errs.NotFoundError(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Importing %s: no default workspace exists", defaultWorkspaceTypeName),
				"The account has no default workspace in this region, so there is nothing to import.",
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: calling the get default workspace API", defaultWorkspaceTypeName),
			err.Error(),
		)
		return
	}
	actual := ""
	if object != nil {
		actual = defaultWorkspaceString(object["WorkspaceId"])
	}
	if actual == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid get default workspace response", defaultWorkspaceTypeName),
			"The get default workspace API returned a successful response without WorkspaceId.",
		)
		return
	}
	if req.ID != actual {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: the ID is not the default workspace", defaultWorkspaceTypeName),
			fmt.Sprintf("The import ID %q does not match the default workspace ID %q. The API has no lookup by a given workspace ID; import the default workspace by its own ID.", req.ID, actual),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), actual)...)
}

func defaultWorkspaceGet(ctx context.Context, client *tfclient.AliyunClient, timeout time.Duration) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	query := map[string]*string{
		"Verbose": helper.StringPointer("true"),
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaGetNoRetry("AIWorkSpace", "2021-02-04", defaultWorkspacePath, query, nil, nil)
	})
	if err != nil {
		if errs.IsExpectedErrors(err, []string{defaultWorkspaceNotFoundCode}) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("PaiWorkspaceDefaultWorkspace", "default"), errs.NotFoundMsg, "no default workspace exists")
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, "defaultWorkspace", defaultWorkspacePath, errs.AlibabaCloudSdkGoERROR)
	}
	if response == nil || defaultWorkspaceString(response["WorkspaceId"]) == "" {
		return nil, fmt.Errorf("get default workspace returned a successful response without WorkspaceId")
	}
	return response, nil
}

func defaultWorkspaceCreate(ctx context.Context, client *tfclient.AliyunClient, request map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// The create carries no idempotency token, so it is not retried: the caller performs a
	// follow-up read to decide the outcome of a failed attempt.
	return helper.RetryWithPolicy(ctx, timeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RoaPost("AIWorkSpace", "2021-02-04", defaultWorkspacePath, nil, nil, request, false)
	})
}

func defaultWorkspaceWaitForEnabled(ctx context.Context, client *tfclient.AliyunClient, timeout time.Duration) (map[string]interface{}, error) {
	stateConf := &retry.StateChangeConf{
		Pending:        []string{"", "INITIALIZING", "UPDATING"},
		Target:         []string{"ENABLED"},
		Delay:          5 * time.Second,
		MinTimeout:     5 * time.Second,
		Timeout:        timeout,
		NotFoundChecks: 120,
		Refresh: func() (interface{}, string, error) {
			object, err := defaultWorkspaceGet(ctx, client, defaultWorkspaceReadTimeout)
			if err != nil {
				if errs.NotFoundError(err) {
					return nil, "", nil
				}
				return nil, "", err
			}
			if object == nil {
				return nil, "", nil
			}
			status := defaultWorkspaceString(object["Status"])
			switch status {
			case "FAILURE", "DISABLED", "FROZEN":
				return object, status, fmt.Errorf("the default workspace reached status %s", status)
			}
			return object, status, nil
		},
	}
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if object, ok := raw.(map[string]interface{}); ok {
		return object, nil
	}
	return nil, nil
}

// defaultWorkspaceMatchConfig reports why an existing default workspace cannot be
// adopted for the configured environments, or nil when the environments match. The service
// assigns the description, so it is not part of the comparison.
func defaultWorkspaceMatchConfig(plan defaultWorkspaceResourceModel, object map[string]interface{}) error {
	actualEnvTypes := defaultWorkspaceStrings(object["EnvTypes"])
	configuredEnvTypes := defaultWorkspaceSetStrings(plan.EnvTypes)
	if !defaultWorkspaceSameStrings(actualEnvTypes, configuredEnvTypes) {
		return fmt.Errorf(
			"the account already has a default workspace (ID %s) in this region with env_types %v, which differ from the configured env_types %v. A default workspace is a singleton that cannot be modified or deleted; import it with `terraform import %s.<name> %s` and set env_types to the existing value",
			defaultWorkspaceString(object["WorkspaceId"]),
			actualEnvTypes,
			configuredEnvTypes,
			defaultWorkspaceTypeName,
			defaultWorkspaceString(object["WorkspaceId"]),
		)
	}
	return nil
}

func defaultWorkspaceState(ctx context.Context, object map[string]interface{}, prior *defaultWorkspaceResourceModel) (defaultWorkspaceResourceModel, diag.Diagnostics) {
	var diagnostics diag.Diagnostics

	envTypes, envTypeDiagnostics := defaultWorkspaceEnvTypesValue(object["EnvTypes"])
	owner, ownerDiagnostics := defaultWorkspaceOwnerValue(object["Owner"])
	conditions, conditionDiagnostics := defaultWorkspaceConditionsValue(object["Conditions"])
	diagnostics.Append(envTypeDiagnostics...)
	diagnostics.Append(ownerDiagnostics...)
	diagnostics.Append(conditionDiagnostics...)
	if diagnostics.HasError() {
		return defaultWorkspaceResourceModel{}, diagnostics
	}

	model := defaultWorkspaceResourceModel{
		Timeouts:        prior.Timeouts,
		Id:              types.StringValue(defaultWorkspaceString(object["WorkspaceId"])),
		WorkspaceId:     types.StringValue(defaultWorkspaceString(object["WorkspaceId"])),
		Description:     types.StringValue(defaultWorkspaceString(object["Description"])),
		EnvTypes:        envTypes,
		WorkspaceName:   defaultWorkspaceOptionalString(object["WorkspaceName"]),
		DisplayName:     defaultWorkspaceOptionalString(object["DisplayName"]),
		Creator:         defaultWorkspaceOptionalString(object["Creator"]),
		Owner:           owner,
		Status:          defaultWorkspaceOptionalString(object["Status"]),
		Conditions:      conditions,
		GmtCreateTime:   defaultWorkspaceOptionalString(object["GmtCreateTime"]),
		GmtModifiedTime: defaultWorkspaceOptionalString(object["GmtModifiedTime"]),
	}
	return model, diagnostics
}

func defaultWorkspaceEnvTypesValue(value interface{}) (types.Set, diag.Diagnostics) {
	items := defaultWorkspaceStrings(value)
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		values = append(values, types.StringValue(item))
	}
	return types.SetValue(types.StringType, values)
}

func defaultWorkspaceOwnerValue(value interface{}) (types.List, diag.Diagnostics) {
	attrTypes := defaultWorkspaceOwnerAttrTypes()
	objectType := types.ObjectType{AttrTypes: attrTypes}
	owner, ok := value.(map[string]interface{})
	if !ok {
		return types.ListValue(objectType, []attr.Value{})
	}
	object, objectDiagnostics := types.ObjectValue(attrTypes, map[string]attr.Value{
		"user_id":   defaultWorkspaceOptionalString(owner["UserId"]),
		"user_name": defaultWorkspaceOptionalString(owner["UserName"]),
		"user_kp":   defaultWorkspaceOptionalString(owner["UserKp"]),
	})
	if objectDiagnostics.HasError() {
		return types.ListNull(objectType), objectDiagnostics
	}
	return types.ListValue(objectType, []attr.Value{object})
}

func defaultWorkspaceConditionsValue(value interface{}) (types.List, diag.Diagnostics) {
	attrTypes := defaultWorkspaceConditionAttrTypes()
	objectType := types.ObjectType{AttrTypes: attrTypes}
	items, ok := value.([]interface{})
	if !ok {
		return types.ListValue(objectType, []attr.Value{})
	}
	var diagnostics diag.Diagnostics
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		condition, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		object, objectDiagnostics := types.ObjectValue(attrTypes, map[string]attr.Value{
			"type":    types.StringValue(defaultWorkspaceString(condition["Type"])),
			"code":    types.Int64Value(defaultWorkspaceInt64(condition["Code"])),
			"message": types.StringValue(defaultWorkspaceString(condition["Message"])),
		})
		diagnostics.Append(objectDiagnostics...)
		if diagnostics.HasError() {
			return types.ListNull(objectType), diagnostics
		}
		values = append(values, object)
	}
	list, listDiagnostics := types.ListValue(objectType, values)
	diagnostics.Append(listDiagnostics...)
	return list, diagnostics
}

func defaultWorkspaceOptionalString(value interface{}) types.String {
	if text := defaultWorkspaceString(value); text != "" {
		return types.StringValue(text)
	}
	return types.StringNull()
}

func defaultWorkspaceString(value interface{}) string {
	text, _ := value.(string)
	return text
}

func defaultWorkspaceStrings(value interface{}) []string {
	items, ok := value.([]interface{})
	if !ok {
		return nil
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			result = append(result, text)
		}
	}
	return result
}

func defaultWorkspaceSetStrings(value types.Set) []string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := make([]string, 0, len(value.Elements()))
	for _, item := range value.Elements() {
		if text, ok := item.(types.String); ok && !text.IsNull() && !text.IsUnknown() {
			result = append(result, text.ValueString())
		}
	}
	return result
}

func defaultWorkspaceSetToStrings(ctx context.Context, value types.Set) ([]string, diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil
	}
	var result []string
	diagnostics := value.ElementsAs(ctx, &result, false)
	return result, diagnostics
}

func defaultWorkspaceSameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	leftCopy := append([]string(nil), left...)
	rightCopy := append([]string(nil), right...)
	sort.Strings(leftCopy)
	sort.Strings(rightCopy)
	for i := range leftCopy {
		if leftCopy[i] != rightCopy[i] {
			return false
		}
	}
	return true
}

func defaultWorkspaceInt64(value interface{}) int64 {
	switch number := value.(type) {
	case float64:
		return int64(number)
	case float32:
		return int64(number)
	case int:
		return int64(number)
	case int32:
		return int64(number)
	case int64:
		return number
	case json.Number:
		if parsed, err := number.Int64(); err == nil {
			return parsed
		}
		if parsed, err := number.Float64(); err == nil {
			return int64(parsed)
		}
	case string:
		if parsed, err := strconv.ParseInt(number, 10, 64); err == nil {
			return parsed
		}
	}
	return 0
}
