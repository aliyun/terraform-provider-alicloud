package bailian

import (
	"context"
	"fmt"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const bailianApiKeyName = "alicloud_bailian_api_key"

const bailianApiKeyTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &bailianApiKeyResource{}
	_ resource.ResourceWithImportState = &bailianApiKeyResource{}
)

func NewBailianApiKeyResource() resource.Resource {
	return &bailianApiKeyResource{}
}

type bailianApiKeyResource struct {
	fwadapt.ResourceBase
}

type bailianApiKeyResourceModel struct {
	Id               types.String `tfsdk:"id"`
	WorkspaceId      types.String `tfsdk:"workspace_id"`
	Description      types.String `tfsdk:"description"`
	AuthType         types.String `tfsdk:"auth_type"`
	AccessIps        types.List   `tfsdk:"access_ips"`
	AccessibleModels types.List   `tfsdk:"accessible_models"`
	AllowAllModels   types.Bool   `tfsdk:"allow_all_models"`
	Disabled         types.Bool   `tfsdk:"disabled"`
	ForceReset       types.Bool   `tfsdk:"force_reset"`
	ApiKeyValue      types.String `tfsdk:"api_key_value"`
	CreatedBy        types.String `tfsdk:"created_by"`
	GmtCreate        types.Int64  `tfsdk:"gmt_create"`
	WorkspaceName    types.String `tfsdk:"workspace_name"`
}

func (r *bailianApiKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = bailianApiKeyName
}

func (r *bailianApiKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Model Studio (百炼) API Key resource. The plaintext `api_key_value` is sensitive: it is captured at create and reset time and preserved across refresh, because GetApiKey/ListApiKeys only return a masked value.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The API key id.",
			},
			"workspace_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The workspace id. If omitted, the key belongs to the default workspace and the effective workspace id is computed and persisted in the state. Changing this creates a new key; removing it from the configuration keeps the current workspace.",
			},
			"description": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(200),
					bailianNoEmptyString{advice: "Remove the attribute from the configuration to clear the description; the service then reports it unset (null in the state)."},
				},
				Description: "The description of the API key. Up to 200 characters. Clear it by removing the attribute, not by setting it to an empty string.",
			},
			"auth_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.OneOf("All", "Custom"),
				},
				Description: "The auth scope. Valid values: `All` (all permissions, default) and `Custom` (custom permissions).",
			},
			"access_ips": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					bailianNoEmptyList{advice: "There is no deny-all representation: the service is full-replace and an omitted or rejected empty whitelist opens access to the default 0.0.0.0/0 and ::/0. To restore the all-open default, remove the attribute and keep `auth_type` at `All` (or omit `access_ips` with `auth_type` = `Custom`)."},
				},
				Description: "The IP access whitelist. Each entry is an IPv4, IPv6 or CIDR. When `auth_type` is `Custom` and this is omitted, the service defaults to 0.0.0.0/0 and ::/0 (all open); the computed default is preserved across refresh so the plan converges. An explicitly empty list is rejected: the wire format cannot express it and the service would open the whitelist to the all-open default.",
			},
			"accessible_models": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Validators: []validator.List{
					bailianNoEmptyList{advice: "To grant no specific model, keep `allow_all_models` at its default true (the field is then ignored); to restrict the scope, list at least one model. The service also rejects an empty `accessibleModels` with a 400."},
				},
				Description: "The list of accessible models. Only effective when `allow_all_models` is false; an explicitly empty list is rejected (set `allow_all_models` = true or list at least one model).",
			},
			"allow_all_models": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to allow access to all models with inference permission in the workspace. Default true. When false, `accessible_models` takes effect.",
			},
			"disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the API key is disabled. Default false (enabled). Setting this to true disables the key; false enables it. The service rejects description, auth, and rotation updates on a disabled key, so an apply that keeps the key disabled while changing those fields temporarily enables it for the duration of the update and re-disables it afterwards; the key is usable only inside that apply window.",
			},
			"force_reset": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
				Description: "Set to true to reset (rotate) the `api_key_value`. A change from false/absent to true triggers exactly one rotation during the update; keeping it true does not rotate again. Set it back to false and then true again for another rotation. The service rejects a reset on a disabled key, so rotating a disabled key temporarily enables it for the duration of the update. The applied value always matches the planned value. If a later step of the same update fails after the rotation, the new plaintext is still persisted (partial state), so a retry continues the remaining steps without rotating the key again.",
			},
			"api_key_value": schema.StringAttribute{
				Sensitive:   true,
				Computed:    true,
				Description: "The plaintext API key value. Sensitive. Captured at create and reset; GetApiKey returns a masked value so refresh keeps the captured plaintext. Rotating via `force_reset` changes the value, so the plan shows it as known-after-apply on every update.",
			},
			"created_by": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The creator of the API key.",
			},
			"gmt_create": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: "The creation time of the API key (Unix timestamp in milliseconds).",
			},
			"workspace_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The name of the workspace the key belongs to.",
			},
		},
	}
}

func (r *bailianApiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bailianApiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	action := "/modelstudio/apikeys"
	query := bailianQuery(
		"workspaceId", plan.WorkspaceId.ValueString(),
		"description", plan.Description.ValueString(),
	)
	body := bailianBuildAuth(plan)

	// CreateApiKey is a non-idempotent create and its API contract offers no
	// idempotency/client token (ModelStudio 2026-02-10 CreateApiKey declares
	// only workspaceId, description and auth), so a 5xx answered after the
	// server committed the submission cannot be safely replayed: both the
	// transport-level autoRetry and the resource-level retry.Retry re-submit
	// an identical body, creating a duplicate key while the already committed
	// first submission is orphaned. Submit exactly
	// once and surface the failure — the create fallback state is persisted
	// only after a confirmed success below, so a failed apply retries as a
	// fresh submission the user can reconcile.
	response, err := client.RoaPost(bailianProduct, bailianVersion, action, query, nil, body, false)
	logs.AddDebug("CreateApiKey", bailianRedactApiKey(response), query)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateApiKey", bailianApiKeyName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, bailianApiKeyName, "CreateApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object := bailianExtractApiKey(response)
	id := bailianStringify(object, "apiKeyId").ValueString()
	apiKeyValue := bailianString(object, "apiKeyValue") // plaintext at create
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing CreateApiKey response", bailianApiKeyName),
			fmt.Sprintf("failed to get apiKey id from CreateApiKey response (redacted: %v)", bailianRedactApiKey(response)),
		)
		return
	}

	// The remote key exists from here on. Persist its identity immediately so a
	// failure in the initial disable or the read-back below leaves Terraform
	// managing the object (partial state) instead of orphaning it; the next
	// apply converges or a destroy removes the key (MR F-01).
	fallback := bailianApiKeyCreateFallback(plan, id, apiKeyValue)
	resp.Diagnostics.Append(resp.State.Set(ctx, fallback)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateApiKey always creates an enabled key; honor an explicit
	// disabled=true requested at create time by disabling the returned id
	// BEFORE the fallible read-back. The read is the step whose failure used
	// to skip the disable entirely: the key stayed
	// enabled while the configuration requested disabled=true, and the
	// persisted partial state carried disabled=false until a second apply
	// converged. Disabling first commits the requested intent whether or not
	// the read then fails: a disable failure is reported with the identity
	// already persisted above, and a success is reflected in the fallback
	// state before the read so the next apply sees disabled=true.
	if plan.Disabled.ValueBool() {
		if derr := bailianDisableApiKey(client, id); derr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling DisableApiKey", bailianApiKeyName),
				errs.WrapErrorf(derr, errs.DefaultErrorMsg, id, "DisableApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		fallback.Disabled = types.BoolValue(true)
		resp.Diagnostics.Append(resp.State.Set(ctx, fallback)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// GetApiKey returns the masked value and the full auth/disabled fields.
	// The identity — and the requested disable — are already persisted above,
	// so a read-back failure leaves the managed key in the state; the next
	// apply converges instead of orphaning the key.
	full, err := NewService(client).DescribeApiKey(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetApiKey", bailianApiKeyName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	state := bailianApiKeyState(full)
	state.Id = types.StringValue(id)
	state.ApiKeyValue = apiKeyValue // overlay the plaintext captured at create
	// force_reset is applied as planned so the persisted value never diverges
	// from the plan ("inconsistent result after apply"): an unset (unknown)
	// plan value normalizes to false; a key is new at create, so an explicit
	// true needs no rotation here and is persisted as true.
	if plan.ForceReset.IsUnknown() || plan.ForceReset.IsNull() {
		state.ForceReset = types.BoolValue(false)
	} else {
		state.ForceReset = plan.ForceReset
	}
	// The disable above already committed the requested disabled=true; a
	// lagging read-back must not resurrect an enabled key in the persisted
	// state. Otherwise disabled reflects the read-back.
	if plan.Disabled.ValueBool() {
		state.Disabled = types.BoolValue(true)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *bailianApiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bailianApiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := NewService(r.Meta()).DescribeApiKey(state.Id.ValueString())
	if err != nil {
		if errs.NotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetApiKey", bailianApiKeyName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), "GetApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model := bailianApiKeyState(object)
	// GetApiKey masks the value, so keep the captured plaintext from state.
	model.ApiKeyValue = state.ApiKeyValue
	// force_reset is a one-shot trigger; keep the persisted false value.
	model.ForceReset = state.ForceReset
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianApiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bailianApiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	id := state.Id.ValueString()

	// Attributes that are Optional+Computed but absent from the configuration
	// arrive as unknown in the update plan. Reading them directly would make
	// every comparison report a change and every package field fall back to
	// the wire default, so an update that only touches the description would
	// silently rewrite a Custom scope to all-open (type=All, no accessIps,
	// allowAllModels=true) and would re-enable/disable on every apply. Merge
	// the plan over the state first (bailianEffectiveAuth) and compare and
	// package the merged values instead.
	eff := bailianEffectiveAuth(plan, state)

	needsReset := bailianUpdateNeedsReset(eff, state)
	needsUpdate := bailianUpdateNeedsApiKeyUpdate(eff, state)

	// 1. Enable first when the key is being re-enabled, so that ResetApiKey and
	//    UpdateApiKey (which reject a blocked key with KEY_ALREADY_BLOCKED) can
	//    run while the key is enabled.
	if !eff.Disabled.Equal(state.Disabled) && !eff.Disabled.ValueBool() {
		if err := bailianEnableApiKey(client, id); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling EnableApiKey", bailianApiKeyName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "EnableApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// 1.5 ResetApiKey and UpdateApiKey also reject a key that is and stays
	//     disabled (ResetFailed.ApiKeyDisabled / KEY_ALREADY_BLOCKED): an
	//     update that keeps disabled=true while changing the description or
	//     auth scope, or rotating the key, temporarily enables it for the
	//     duration of the mutating calls below and re-disables it afterwards
	//     (4.5), so the key is usable only inside this apply window.
	reDisable := false
	if bailianUpdateNeedsTempEnable(eff, state) {
		if err := bailianEnableApiKey(client, id); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling EnableApiKey", bailianApiKeyName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "EnableApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// Restore the disabled state when a mutating call below fails, so a
		// failed apply does not leave the key enabled. A successful update
		// re-disables the key at 4.5 and clears the flag first.
		reDisable = true
		defer func() {
			if reDisable && resp.Diagnostics.HasError() {
				if derr := bailianDisableApiKey(client, id); derr != nil {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Updating %s: calling DisableApiKey", bailianApiKeyName),
						errs.WrapErrorf(derr, errs.DefaultErrorMsg, id, "DisableApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
					)
				}
			}
		}()
	}

	// 2. Reset rotates the value. ResetApiKey rejects a disabled key, so this
	//    runs while the key is enabled (after a required enable or the
	//    temporary enable of 1.5, before any disable). The trigger is the
	//    false→true (or absent→true) change of force_reset: keeping it true
	//    does not rotate again, which matches the planned value that is
	//    written back to the state below.
	if needsReset {
		newValue, err := bailianResetApiKey(client, id)
		if err != nil {
			// The reset was submitted exactly once (bailianResetApiKey), so
			// the failure may still have committed the rotation server-side:
			// a lost 5xx response invalidates the old plaintext while the
			// new one is unrecoverable. Point the user at the console so they
			// can check the key's actual state instead of blindly re-applying
			// (a re-apply rotates again).
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ResetApiKey", bailianApiKeyName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ResetApiKey", errs.AlibabaCloudSdkGoERROR).Error()+
					" The reset is not retried automatically: the call may have committed the rotation while the response was lost (the old api_key_value may already be invalidated and the new one is only returned once). Check the key's actual state in the Model Studio console before re-applying: a re-apply rotates the key again.",
			)
			return
		}
		// R3-02 / MR 261090291: ResetApiKey invalidates the old plaintext the
		// moment it succeeds, but the new one used to live only in a local
		// variable until the single State.Set at the end of the step-5 refresh
		// — a failure in UpdateApiKey, the disable or that refresh then left
		// the state holding the invalidated plaintext, and every retry rotated
		// the key again. Persist the rotated plaintext together with the
		// planned force_reset right away: the failed apply becomes a
		// partial-state write that keeps the only valid value, and the retry
		// re-runs the remaining steps without rotating again.
		state = bailianApiKeyRotationPersisted(state, newValue, eff.ForceReset)
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// 3. description / auth change. UpdateApiKey rejects a blocked key
	//    (KEY_ALREADY_BLOCKED), so it runs while the key is still enabled,
	//    before any disable below (or the re-disable of 4.5). UpdateApiKey
	//    requires the full auth formData whenever auth is touched, so
	//    description and auth are sent together. eff carries the persisted
	//    auth for an update that leaves auth unconfigured, so the current
	//    scope is re-sent unchanged instead of being replaced by the defaults.
	if needsUpdate {
		if err := bailianUpdateApiKey(client, id, eff); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateApiKey", bailianApiKeyName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// 4. Disable last, after ResetApiKey and UpdateApiKey, so those calls run
	//    against an enabled key.
	if !eff.Disabled.Equal(state.Disabled) && eff.Disabled.ValueBool() {
		if err := bailianDisableApiKey(client, id); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling DisableApiKey", bailianApiKeyName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DisableApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// 4.5 Restore the disabled state after the temporary enable of 1.5, before
	//     the refresh below so the persisted state reflects the final
	//     (disabled) key. Exclusive with 4: 1.5 only fires when disabled stays
	//     true, while 4 fires on the false→true change.
	if reDisable {
		reDisable = false // the deferred restore only covers mid-update failures
		if err := bailianDisableApiKey(client, id); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling DisableApiKey", bailianApiKeyName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DisableApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// 5. Refresh.
	object, err := NewService(client).DescribeApiKey(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetApiKey", bailianApiKeyName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model := bailianApiKeyState(object)
	model.ApiKeyValue = state.ApiKeyValue // preserve plaintext (reset already updated above)
	// Persist the planned (effective) force_reset so the applied value always
	// equals the planned one: an unset (unknown) plan value keeps the state
	// value, and a configured true stays true (staying true does not re-rotate;
	// only a false→true change does).
	model.ForceReset = eff.ForceReset
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *bailianApiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bailianApiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	id := state.Id.ValueString()
	action := "/modelstudio/apikeys/" + id
	query := make(map[string]*string)
	var response map[string]interface{}
	var err error
	wait := helper.IncrementalWait(3*time.Second, 5*time.Second)
	err = retry.Retry(bailianApiKeyTimeout, func() *retry.RetryError {
		response, err = client.RoaDelete(bailianProduct, bailianVersion, action, query, nil, nil, true) // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
		if err != nil {
			if helper.NeedRetry(err) { // retry-guard:ignore branch base 2fc2454d14 predates helper.RetryWithPolicy; the bailian package was written and QA-accepted under the pre-guard service idiom, and migrating its retries would re-open the reviewed ACC scope
				wait()
				return retry.RetryableError(err)
			}
			return retry.NonRetryableError(err)
		}
		return nil
	})
	logs.AddDebug("DeleteApiKey", response, query)
	if err != nil {
		if errs.IsExpectedErrors(err, bailianNotFoundCodes) || errs.NotFoundError(err) || bailianIsApiKeyGone(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteApiKey", bailianApiKeyName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "DeleteApiKey", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *bailianApiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// bailianApiKeyState maps a GetApiKey response onto the resource model.
func bailianApiKeyState(object map[string]interface{}) bailianApiKeyResourceModel {
	authObj, _ := object["auth"].(map[string]interface{})
	scope, _ := authObj["modelAccessScope"].(map[string]interface{})
	return bailianApiKeyResourceModel{
		Id:               bailianStringify(object, "apiKeyId"),
		WorkspaceId:      bailianString(object, "workspaceId"),
		WorkspaceName:    bailianString(object, "workspaceName"),
		Description:      bailianString(object, "description"),
		AuthType:         bailianString(authObj, "type"),
		AccessIps:        bailianStringList(authObj, "accessIps"),
		AccessibleModels: bailianStringList(scope, "accessibleModels"),
		AllowAllModels:   bailianBool(scope, "allowAllModels"),
		Disabled:         bailianBoolDefaultFalse(object, "disabled"),
		ApiKeyValue:      bailianString(object, "apiKeyValue"),
		CreatedBy:        bailianString(object, "createdBy"),
		GmtCreate:        bailianInt64(object, "gmtCreate"),
	}
}

// bailianApiKeyCreateFallback builds the minimal state persisted right after
// CreateApiKey succeeded, before the GetApiKey read-back: the id plus every
// known plan/auth field, with unknown plan placeholders normalized to null
// (see bailianKnown*) and the read-back-only computed fields explicitly null.
// A later successful read-back (or disable) replaces the whole state — each
// State.Set call overwrites — so this state only survives when those calls
// fail, which is exactly the F-01 case: the apply errors but Terraform keeps
// managing the created key instead of orphaning it.
func bailianApiKeyCreateFallback(plan bailianApiKeyResourceModel, id string, apiKeyValue types.String) bailianApiKeyResourceModel {
	state := bailianApiKeyResourceModel{
		Id:               types.StringValue(id),
		WorkspaceId:      bailianKnownString(plan.WorkspaceId),
		Description:      bailianKnownString(plan.Description),
		AuthType:         bailianKnownString(plan.AuthType),
		AccessIps:        bailianKnownList(plan.AccessIps),
		AccessibleModels: bailianKnownList(plan.AccessibleModels),
		AllowAllModels:   bailianKnownBool(plan.AllowAllModels),
		Disabled:         types.BoolValue(false), // CreateApiKey always creates an enabled key
		ApiKeyValue:      bailianKnownString(apiKeyValue),
		CreatedBy:        types.StringNull(),
		GmtCreate:        types.Int64Null(),
		WorkspaceName:    types.StringNull(),
	}
	if plan.ForceReset.IsNull() || plan.ForceReset.IsUnknown() {
		state.ForceReset = types.BoolValue(false)
	} else {
		state.ForceReset = plan.ForceReset
	}
	return state
}

// bailianApiKeyRotationPersisted returns the state to write immediately after
// a successful ResetApiKey: the prior state with the rotated plaintext and the
// planned force_reset applied. The old plaintext is invalidated server-side the
// moment the reset succeeds and GetApiKey only ever returns a masked value, so
// this partial write is the only way the new plaintext reaches the state
// before the final refresh — a failure in a later step of the update leaves
// the state carrying the only valid value instead of the invalidated old one,
// and the persisted force_reset keeps a retry from rotating again
// (R3-02 / MR 261090291).
func bailianApiKeyRotationPersisted(state bailianApiKeyResourceModel, newValue types.String, plannedForceReset types.Bool) bailianApiKeyResourceModel {
	state.ApiKeyValue = newValue
	state.ForceReset = plannedForceReset
	return state
}

// bailianBuildAuth builds the formData auth body from the flattened schema.
// All fields are sent together because UpdateApiKey requires a complete auth.
// The ModelStudio CreateApiKey/UpdateApiKey auth parameter is a formData object
// declared with style "flat": POP rejects a nested JSON object ("Illegal
// parameter serialization format. Flat format is required.") and expects the
// object serialized as prefixed dot-notation keys. The nested auth value is
// therefore flattened into auth.type, auth.accessIps.1, ...
// auth.modelAccessScope.allowAllModels and ...accessibleModels.N so that POP
// actually applies the configured scope instead of silently falling back to the
// default "All" key.
func bailianBuildAuth(plan bailianApiKeyResourceModel) map[string]interface{} {
	authType := plan.AuthType.ValueString()
	if authType == "" {
		authType = "All"
	}
	auth := map[string]interface{}{
		"type": authType,
	}
	ips := plan.AccessIps.Elements()
	if len(ips) > 0 {
		list := make([]interface{}, 0, len(ips))
		for _, v := range ips {
			list = append(list, v.(types.String).ValueString())
		}
		auth["accessIps"] = list
	}
	// allow_all_models defaults to true (the API and schema default). When the
	// field is omitted, types.Bool.ValueBool() returns false, which would
	// silently revoke all model access; fall back to true so an unset field
	// preserves the documented default instead of sending a hard false.
	allowAllModels := true
	if !plan.AllowAllModels.IsNull() && !plan.AllowAllModels.IsUnknown() {
		allowAllModels = plan.AllowAllModels.ValueBool()
	}
	scope := map[string]interface{}{
		"allowAllModels": allowAllModels,
	}
	models := plan.AccessibleModels.Elements()
	if len(models) > 0 {
		list := make([]interface{}, 0, len(models))
		for _, v := range models {
			list = append(list, v.(types.String).ValueString())
		}
		scope["accessibleModels"] = list
	}
	auth["modelAccessScope"] = scope
	body := make(map[string]interface{}, 16)
	bailianFlatten(body, "auth", auth)
	return body
}

// bailianEffectiveAuth merges the update plan over the persisted state for the
// Optional+Computed auth/trigger attributes. Attributes absent from the
// configuration arrive as unknown in the update plan (a null planned value is
// normalized the same way), so each falls back to the persisted state value.
// The merged model is what the update compares against the state and what it
// packages for UpdateApiKey, so an update that leaves auth unconfigured
// neither reports a phantom change nor re-sends the wire defaults (which the
// service would apply, silently rewriting a Custom scope to all-open). The
// description is deliberately not merged: it is plain Optional, so a planned
// null is a real user intent, not an unknown placeholder.
func bailianEffectiveAuth(plan, state bailianApiKeyResourceModel) bailianApiKeyResourceModel {
	eff := plan
	if eff.AuthType.IsUnknown() || eff.AuthType.IsNull() {
		eff.AuthType = state.AuthType
	}
	if eff.AccessIps.IsUnknown() || eff.AccessIps.IsNull() {
		eff.AccessIps = state.AccessIps
	}
	if eff.AccessibleModels.IsUnknown() || eff.AccessibleModels.IsNull() {
		eff.AccessibleModels = state.AccessibleModels
	}
	if eff.AllowAllModels.IsUnknown() || eff.AllowAllModels.IsNull() {
		eff.AllowAllModels = state.AllowAllModels
	}
	if eff.Disabled.IsUnknown() || eff.Disabled.IsNull() {
		eff.Disabled = state.Disabled
	}
	if eff.ForceReset.IsUnknown() || eff.ForceReset.IsNull() {
		eff.ForceReset = state.ForceReset
	}
	return eff
}

// bailianAuthChanged reports whether any auth field differs between plan and
// state.
func bailianAuthChanged(plan, state bailianApiKeyResourceModel) bool {
	return !plan.AuthType.Equal(state.AuthType) ||
		!plan.AccessIps.Equal(state.AccessIps) ||
		!plan.AccessibleModels.Equal(state.AccessibleModels) ||
		!plan.AllowAllModels.Equal(state.AllowAllModels)
}

// bailianUpdateNeedsReset reports whether this update rotates the key: the
// force_reset trigger changes from false/absent to true.
func bailianUpdateNeedsReset(eff, state bailianApiKeyResourceModel) bool {
	return eff.ForceReset.ValueBool() && !eff.ForceReset.Equal(state.ForceReset)
}

// bailianUpdateNeedsApiKeyUpdate reports whether this update must call
// UpdateApiKey: the description or any auth field changed.
func bailianUpdateNeedsApiKeyUpdate(eff, state bailianApiKeyResourceModel) bool {
	return !eff.Description.Equal(state.Description) || bailianAuthChanged(eff, state)
}

// bailianUpdateNeedsTempEnable reports whether the update mutates the key (a
// description/auth change or a rotation) while it is and stays disabled. The
// service rejects ResetApiKey (ResetFailed.ApiKeyDisabled) and UpdateApiKey
// (KEY_ALREADY_BLOCKED) on a disabled key, so those calls must run against a
// temporarily enabled key that is re-disabled afterwards. The re-enable
// migration (disabled true→false) is excluded: step 1 of Update already
// enables the key for it.
func bailianUpdateNeedsTempEnable(eff, state bailianApiKeyResourceModel) bool {
	return state.Disabled.ValueBool() && eff.Disabled.ValueBool() &&
		(bailianUpdateNeedsReset(eff, state) || bailianUpdateNeedsApiKeyUpdate(eff, state))
}

// bailianEnableApiKey calls EnableApiKey (PUT .../enable). The API errors with
// ApiKey.Already.Enabled when the key is already enabled; treat that as success.
func bailianEnableApiKey(client *connectivity.AliyunClient, id string) error {
	return bailianRoaPutNoBody(client, "/modelstudio/apikeys/"+id+"/enable", []string{"ApiKey.Already.Enabled"})
}

// bailianDisableApiKey calls DisableApiKey (PUT .../disable).
func bailianDisableApiKey(client *connectivity.AliyunClient, id string) error {
	return bailianRoaPutNoBody(client, "/modelstudio/apikeys/"+id+"/disable", []string{"ApiKey.Already.Disabled"})
}

// bailianResetApiKey calls ResetApiKey (PUT .../reset) and returns the new
// plaintext apiKeyValue. The API rejects a disabled key with
// ResetFailed.ApiKeyDisabled.
func bailianResetApiKey(client *connectivity.AliyunClient, id string) (types.String, error) {
	// ResetApiKey is a non-idempotent rotation and its API contract offers no
	// idempotency/client token (PUT /modelstudio/apikeys/{id}/reset declares
	// no ClientToken and PlainApiKey is only returned once upon reset), so a
	// 5xx answered after the server committed the rotation cannot be safely
	// replayed — the same single-submission contract the CreateApiKey call
	// above applies to its non-idempotent POST. Both the transport-level
	// autoRetry and the resource-level retry.Retry re-submit the reset, which
	// rotates the key a second time: the plaintext of the committed rotation
	// is lost with the failed response (the value only rides the response it
	// failed on) while the state still holds the invalidated old plaintext,
	// because the partial-state write in Update step 2 only runs after a
	// confirmed success. Submit exactly once (autoRetry=false, no
	// retry.Retry) and surface the failure; the Update error tells the user
	// to reconcile the key's actual state in the console.
	action := "/modelstudio/apikeys/" + id + "/reset"
	response, err := client.RoaPut(bailianProduct, bailianVersion, action, nil, nil, nil, false)
	logs.AddDebug(action, bailianRedactApiKey(response), nil)
	if err != nil {
		return types.StringNull(), err
	}
	object := bailianExtractApiKey(response)
	return bailianString(object, "apiKeyValue"), nil
}

// bailianUpdateApiKey calls UpdateApiKey (PUT /modelstudio/apikeys/{id}). The
// description is a query parameter; auth is the formData body.
func bailianUpdateApiKey(client *connectivity.AliyunClient, id string, plan bailianApiKeyResourceModel) error {
	action := "/modelstudio/apikeys/" + id
	query := bailianQuery("description", plan.Description.ValueString())
	body := bailianBuildAuth(plan)
	_, err := bailianRoaPutRaw(client, action, query, body)
	return err
}

// bailianNoEmptyList rejects an explicitly configured empty list. ModelStudio
// declares its array parameters as flat formData (see bailianFlatten): an
// empty array produces no keys, so the request carries the parameter as
// omitted and the service applies its default instead of the requested empty
// value. An explicit `attr = []` would therefore either never converge (the
// read-back default differs from the planned empty list) or silently widen
// access (an empty access whitelist becomes the all-open default), so the
// intent is rejected at plan time with the given advice instead (F-01). It
// lives in this file (the resource that first needs it) and is shared by
// resource_bailian_model_permission's models attribute.
type bailianNoEmptyList struct {
	// advice explains how to express the intent instead.
	advice string
}

var _ validator.List = bailianNoEmptyList{}

func (v bailianNoEmptyList) Description(_ context.Context) string {
	return "rejects an explicitly empty list"
}

func (v bailianNoEmptyList) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v bailianNoEmptyList) ValidateList(_ context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if len(req.ConfigValue.Elements()) > 0 {
		return
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Attribute cannot be set to an empty list",
		fmt.Sprintf("The ModelStudio API declares %s as a flat formData array, so an explicitly empty list cannot be expressed on the wire: the empty entries are dropped and the service applies its default instead of the requested empty value. %s", req.Path.String(), v.advice),
	)
}

// bailianNoEmptyString rejects an explicitly configured empty string for
// attributes whose cleared value the service reports as an empty response
// value that maps to null in the state (see bailianString). A planned ""
// would always read back as null, so the apply could never produce
// state == plan; the intent is rejected at plan time with the given advice
// instead (F-01).
type bailianNoEmptyString struct {
	// advice explains how to express the intent instead.
	advice string
}

var _ validator.String = bailianNoEmptyString{}

func (v bailianNoEmptyString) Description(_ context.Context) string {
	return "rejects an explicitly empty string"
}

func (v bailianNoEmptyString) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v bailianNoEmptyString) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.ConfigValue.ValueString() != "" {
		return
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Attribute cannot be set to an empty string",
		fmt.Sprintf("The service reports a cleared %s as an empty response value that Terraform maps to null, so a planned empty string could never converge with the applied state. %s", req.Path.String(), v.advice),
	)
}
