package live

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const liveRecordNotifyConfigTypeName = "alicloud_live_record_notify_config"

// The record notify configuration is a domain-level singleton: there is no
// list API, and one Describe/Add/Update/Delete pair addresses it by domain.
const liveRecordNotifyConfigDefaultTimeout = 10 * time.Minute

var (
	_ resource.Resource                = &liveRecordNotifyConfigResource{}
	_ resource.ResourceWithImportState = &liveRecordNotifyConfigResource{}
)

func NewLiveRecordNotifyConfigResource() resource.Resource {
	return &liveRecordNotifyConfigResource{}
}

type liveRecordNotifyConfigResource struct {
	fwadapt.ResourceBase
}

type liveRecordNotifyConfigResourceModel struct {
	Id               types.String   `tfsdk:"id"`
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
	DomainName       types.String   `tfsdk:"domain_name"`
	NotifyUrl        types.String   `tfsdk:"notify_url"`
	NeedStatusNotify types.Bool     `tfsdk:"need_status_notify"`
	OnDemandUrl      types.String   `tfsdk:"on_demand_url"`
	NotifyReqAuth    types.Bool     `tfsdk:"notify_req_auth"`
	NotifyAuthKey    types.String   `tfsdk:"notify_auth_key"`
}

func (r *liveRecordNotifyConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = liveRecordNotifyConfigTypeName
}

func (r *liveRecordNotifyConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Live Record Notify Config resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. Same as `domain_name`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"domain_name": schema.StringAttribute{
				Required:    true,
				Description: "The live streaming domain name that owns the record notify configuration. Changing this forces a new resource to be created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"notify_url": schema.StringAttribute{
				Required:    true,
				Description: "The callback URL for record event notifications. The URL must use the `http://` or `https://` scheme.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^https?://.+$`), "must be an http:// or https:// URL"),
				},
			},
			"need_status_notify": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether to send notifications when the recording status changes. Defaults to `false` when creating; removing the argument keeps the current value.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"on_demand_url": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The callback URL for on-demand recording notifications. When omitted, the service default is used and returned as `*`. Set it to `*` to restore the default value; removing the argument keeps the current value.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(`^(https?://.+|\*)$`), "must be an http:// or https:// URL, or `*` to restore the default"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"notify_req_auth": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether callback requests require authentication. Defaults to `false` when creating; removing the argument keeps the current value. Setting it to `false` clears the stored authentication key.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"notify_auth_key": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				Description: "The authentication key used for callbacks. Required when `notify_req_auth` is `true`. The value must be 16 to 32 characters in length and contain only letters and digits. When `notify_req_auth` stays `true` and this argument is omitted, the stored key is reused; set a new value to rotate it. When `notify_req_auth` is `false`, the service clears the stored key and this argument must not be set.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(16, 32),
					stringvalidator.RegexMatches(regexp.MustCompile(`^[A-Za-z0-9]+$`), "must contain only letters and digits"),
				},
				PlanModifiers: []planmodifier.String{
					liveRecordNotifyConfigAuthKeyPlanModifier{},
				},
			},
		},
	}
}

// liveRecordNotifyConfigAuthKeyPlanModifier keeps an omitted authentication
// key at its stored value while authentication stays enabled, so an unrelated
// update can resend it and the plan converges. When authentication is disabled
// the stored key is cleared by the service, so the planned key settles to null
// instead of keeping a stale value that the update would reject.
type liveRecordNotifyConfigAuthKeyPlanModifier struct{}

func (m liveRecordNotifyConfigAuthKeyPlanModifier) Description(context.Context) string {
	return "Retains the stored key while authentication stays enabled and clears the planned key when authentication is disabled."
}

func (m liveRecordNotifyConfigAuthKeyPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m liveRecordNotifyConfigAuthKeyPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !resp.PlanValue.IsUnknown() || !req.ConfigValue.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		return
	}
	// Resolve the target authentication setting from the configuration, falling
	// back to the stored setting only when notify_req_auth is omitted. An
	// unknown configuration value leaves the planned key unknown so the plan
	// stays consistent with that value.
	var configReqAuth, stateReqAuth types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("notify_req_auth"), &configReqAuth)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("notify_req_auth"), &stateReqAuth)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if configReqAuth.IsUnknown() {
		return
	}
	authEnabled := stateReqAuth.ValueBool()
	if !configReqAuth.IsNull() {
		authEnabled = configReqAuth.ValueBool()
	}
	if !authEnabled {
		resp.PlanValue = types.StringNull()
		return
	}
	if req.StateValue.IsNull() {
		return
	}
	resp.PlanValue = req.StateValue
}

// Optional+Computed attributes may have an unknown plan when their config is
// null; an explicit unknown config instead represents an unresolved user value.
func liveRecordNotifyConfigExplicitUnknownFields(config liveRecordNotifyConfigResourceModel) []string {
	values := []struct {
		name    string
		unknown bool
	}{
		{name: "need_status_notify", unknown: config.NeedStatusNotify.IsUnknown()},
		{name: "on_demand_url", unknown: config.OnDemandUrl.IsUnknown()},
		{name: "notify_req_auth", unknown: config.NotifyReqAuth.IsUnknown()},
		{name: "notify_auth_key", unknown: config.NotifyAuthKey.IsUnknown()},
	}
	var fields []string
	for _, value := range values {
		if value.unknown {
			fields = append(fields, fmt.Sprintf("`%s`", value.name))
		}
	}
	return fields
}

func (r *liveRecordNotifyConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config liveRecordNotifyConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if fields := liveRecordNotifyConfigExplicitUnknownFields(config); len(fields) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: unknown configuration", liveRecordNotifyConfigTypeName),
			fmt.Sprintf("The configured values for %s must be known before creating the resource. No API request was sent.", strings.Join(fields, ", ")),
		)
		return
	}

	if plan.NotifyReqAuth.ValueBool() && plan.NotifyAuthKey.ValueString() == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: invalid configuration", liveRecordNotifyConfigTypeName),
			"`notify_auth_key` is required when `notify_req_auth` is `true`.",
		)
		return
	}
	if !plan.NotifyReqAuth.ValueBool() && !plan.NotifyAuthKey.IsNull() && !plan.NotifyAuthKey.IsUnknown() && plan.NotifyAuthKey.ValueString() != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: invalid configuration", liveRecordNotifyConfigTypeName),
			"`notify_auth_key` can only be set when `notify_req_auth` is `true`.",
		)
		return
	}

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, liveRecordNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	domainName := plan.DomainName.ValueString()
	request := liveRecordNotifyConfigRequest(plan)
	if _, err := liveRecordNotifyConfigRpcPost(opCtx, r.Meta(), "AddLiveRecordNotifyConfig", request, helper.NonIdempotentWritePolicy()); err != nil {
		if errs.IsExpectedErrors(err, []string{"ConfigAlreadyExists"}) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling AddLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
				fmt.Sprintf("A record notify configuration already exists for domain %s. Import it with `terraform import %s.<name> %s` instead of creating a new one.",
					domainName, liveRecordNotifyConfigTypeName, domainName),
			)
			return
		}
		if !liveRecordNotifyConfigWriteOutcomeUnknown(opCtx, err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling AddLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
				err.Error(),
			)
			return
		}
		// The write may have taken effect even though its response was lost or
		// the call timed out. Persist the known identity, then reconcile with the
		// remaining operation budget instead of starting a second timeout.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), domainName)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), domainName)...)
		if resp.Diagnostics.HasError() {
			return
		}
		state, found, describeErr := liveRecordNotifyConfigDescribe(opCtx, r.Meta(), domainName, helper.DefaultReadPolicy())
		var mismatches []string
		if describeErr == nil && found {
			mismatches = liveRecordNotifyConfigPlanMismatches(state, plan)
			if len(mismatches) == 0 {
				state.Timeouts = plan.Timeouts
				resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
				return
			}
		}
		detail := err.Error()
		switch {
		case describeErr != nil:
			detail = fmt.Sprintf("%s; reconciliation DescribeLiveRecordNotifyConfig failed: %v", detail, describeErr)
		case !found:
			detail = fmt.Sprintf("%s; reconciliation DescribeLiveRecordNotifyConfig found no configuration for domain %s", detail, domainName)
		default:
			detail = fmt.Sprintf("%s; reconciliation DescribeLiveRecordNotifyConfig does not match the plan on: %s", detail, strings.Join(mismatches, ", "))
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling AddLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
			detail,
		)
		return
	}

	// Persist the identity before the read-back so a late Describe failure
	// leaves an importable resource instead of a remote configuration that
	// Terraform no longer tracks.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), domainName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), domainName)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, found, err := liveRecordNotifyConfigDescribe(opCtx, r.Meta(), domainName, helper.DefaultReadPolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after creation: calling DescribeLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
			err.Error(),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after creation: calling DescribeLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
			fmt.Sprintf("The record notify configuration of domain %s is not visible right after creation.", domainName),
		)
		return
	}

	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *liveRecordNotifyConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state liveRecordNotifyConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, liveRecordNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	domainName := state.DomainName.ValueString()
	if domainName == "" {
		domainName = state.Id.ValueString()
	}
	object, found, err := liveRecordNotifyConfigDescribe(opCtx, r.Meta(), domainName, helper.DefaultReadPolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
			err.Error(),
		)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	object.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, object)...)
}

func (r *liveRecordNotifyConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config liveRecordNotifyConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if fields := liveRecordNotifyConfigExplicitUnknownFields(config); len(fields) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unknown configuration", liveRecordNotifyConfigTypeName),
			fmt.Sprintf("The configured values for %s must be known before updating the resource. No API request was sent.", strings.Join(fields, ", ")),
		)
		return
	}

	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, liveRecordNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	// notify_auth_key keeps the stored key while authentication stays enabled
	// and settles to null when it is disabled; it is unknown only when no key
	// is stored yet, the authentication setting is not known at plan time, or
	// the key itself is configured as an unknown value.
	authKeyChanged := !plan.NotifyAuthKey.IsUnknown() && !plan.NotifyAuthKey.Equal(state.NotifyAuthKey)
	changed := !plan.NotifyUrl.Equal(state.NotifyUrl) ||
		!plan.NeedStatusNotify.Equal(state.NeedStatusNotify) ||
		!plan.OnDemandUrl.Equal(state.OnDemandUrl) ||
		!plan.NotifyReqAuth.Equal(state.NotifyReqAuth) ||
		authKeyChanged

	if changed {
		if plan.NotifyReqAuth.ValueBool() && !plan.NotifyAuthKey.IsUnknown() && plan.NotifyAuthKey.ValueString() == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: invalid configuration", liveRecordNotifyConfigTypeName),
				"`notify_auth_key` is required when `notify_req_auth` is `true`.",
			)
			return
		}
		if !plan.NotifyReqAuth.ValueBool() && !plan.NotifyAuthKey.IsUnknown() && plan.NotifyAuthKey.ValueString() != "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: invalid configuration", liveRecordNotifyConfigTypeName),
				"`notify_auth_key` can only be set when `notify_req_auth` is `true`; remove `notify_auth_key` to disable authentication.",
			)
			return
		}
		if plan.NotifyReqAuth.ValueBool() && plan.NotifyAuthKey.IsUnknown() &&
			(state.NotifyAuthKey.IsNull() || state.NotifyAuthKey.ValueString() == "") {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: invalid configuration", liveRecordNotifyConfigTypeName),
				"`notify_auth_key` is required when enabling `notify_req_auth` and no key is stored.",
			)
			return
		}
		// The update API writes the whole configuration. Optional strings are
		// sent whenever the plan carries a known value; the API ignores an empty
		// string, so `*` is the documented way to restore on_demand_url.
		request := liveRecordNotifyConfigRequest(plan)
		// NotifyAuthKey is required whenever NotifyReqAuth is true, so an
		// omitted key that keeps authentication enabled reuses the stored key.
		if plan.NotifyReqAuth.ValueBool() &&
			(plan.NotifyAuthKey.IsUnknown() || plan.NotifyAuthKey.IsNull() || plan.NotifyAuthKey.ValueString() == "") {
			if key := state.NotifyAuthKey.ValueString(); key != "" {
				request["NotifyAuthKey"] = key
			}
		}
		if _, err := liveRecordNotifyConfigRpcPost(opCtx, r.Meta(), "UpdateLiveRecordNotifyConfig", request, helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
				err.Error(),
			)
			return
		}
	}

	object, found, err := liveRecordNotifyConfigDescribe(opCtx, r.Meta(), plan.DomainName.ValueString(), helper.DefaultReadPolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling DescribeLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
			err.Error(),
		)
		return
	}
	if !found {
		// Removing the resource from state is reserved for Read; Update must
		// return an error instead of a null state that contradicts the plan.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: configuration no longer exists", liveRecordNotifyConfigTypeName),
			fmt.Sprintf("The record notify configuration of domain %s no longer exists. Run `terraform refresh` or import the resource before updating it.",
				plan.DomainName.ValueString()),
		)
		return
	}

	object.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, object)...)
}

func (r *liveRecordNotifyConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state liveRecordNotifyConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, liveRecordNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	domainName := state.DomainName.ValueString()
	if domainName == "" {
		domainName = state.Id.ValueString()
	}
	_, err := liveRecordNotifyConfigRpcPost(opCtx, r.Meta(), "DeleteLiveRecordNotifyConfig",
		map[string]interface{}{"DomainName": domainName}, helper.DefaultWritePolicy())
	if err != nil && !errs.IsExpectedErrors(err, []string{"InvalidConfig.NotFound", "InvalidDomain.NotFound"}) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteLiveRecordNotifyConfig", liveRecordNotifyConfigTypeName),
			err.Error(),
		)
		return
	}
}

func (r *liveRecordNotifyConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), req.ID)...)
}

// liveRecordNotifyConfigRequest builds the request body shared by Add and
// Update. Both APIs take the whole configuration. Optional strings are sent
// when the plan carries a known value; unknown values (an Optional+Computed
// attribute the user did not configure) are left out so the server default
// applies.
func liveRecordNotifyConfigRequest(plan liveRecordNotifyConfigResourceModel) map[string]interface{} {
	request := map[string]interface{}{
		"DomainName":       plan.DomainName.ValueString(),
		"NotifyUrl":        plan.NotifyUrl.ValueString(),
		"NeedStatusNotify": plan.NeedStatusNotify.ValueBool(),
		"NotifyReqAuth":    plan.NotifyReqAuth.ValueBool(),
	}
	if !plan.OnDemandUrl.IsNull() && !plan.OnDemandUrl.IsUnknown() {
		request["OnDemandUrl"] = plan.OnDemandUrl.ValueString()
	}
	// The API rejects a non-empty NotifyAuthKey when authentication is off and
	// clears the stored key in that case, so the key is only sent when
	// notify_req_auth is true and the value is known.
	if plan.NotifyReqAuth.ValueBool() && !plan.NotifyAuthKey.IsNull() && !plan.NotifyAuthKey.IsUnknown() && plan.NotifyAuthKey.ValueString() != "" {
		request["NotifyAuthKey"] = plan.NotifyAuthKey.ValueString()
	}
	return request
}

// liveRecordNotifyConfigDescribe reads the configuration of one domain. The
// boolean result is false when the API reports that the configuration or its
// parent domain does not exist, which the caller maps to a removed resource.
// A successful response without a usable configuration is an error rather than
// a missing resource so read does not drop existing state on a malformed body.
func liveRecordNotifyConfigDescribe(ctx context.Context, client *tfclient.AliyunClient, domainName string, policy helper.RetryPolicy) (liveRecordNotifyConfigResourceModel, bool, error) {
	response, err := liveRecordNotifyConfigRpcPost(ctx, client, "DescribeLiveRecordNotifyConfig",
		map[string]interface{}{"DomainName": domainName}, policy)
	if err != nil {
		if errs.IsExpectedErrors(err, []string{"InvalidConfig.NotFound", "InvalidDomain.NotFound"}) {
			return liveRecordNotifyConfigResourceModel{}, false, nil
		}
		return liveRecordNotifyConfigResourceModel{}, false, err
	}

	rawObject, ok := response["LiveRecordNotifyConfig"]
	if !ok || rawObject == nil {
		return liveRecordNotifyConfigResourceModel{}, false, fmt.Errorf("DescribeLiveRecordNotifyConfig returned no LiveRecordNotifyConfig for domain %s", domainName)
	}
	object, ok := rawObject.(map[string]interface{})
	if !ok {
		return liveRecordNotifyConfigResourceModel{}, false, fmt.Errorf("DescribeLiveRecordNotifyConfig returned an unexpected LiveRecordNotifyConfig type %T for domain %s", rawObject, domainName)
	}
	notifyUrl, ok := object["NotifyUrl"].(string)
	if !ok || notifyUrl == "" {
		return liveRecordNotifyConfigResourceModel{}, false, fmt.Errorf("DescribeLiveRecordNotifyConfig returned no NotifyUrl for domain %s", domainName)
	}

	return liveRecordNotifyConfigState(domainName, object, notifyUrl), true, nil
}

// liveRecordNotifyConfigWriteOutcomeUnknown reports whether an Add error leaves
// the remote outcome undetermined. Explicit rejections stay deterministic even
// if the operation deadline expires before the completed attempt is classified.
func liveRecordNotifyConfigWriteOutcomeUnknown(ctx context.Context, err error) bool {
	return tfclient.RpcWriteOutcomeUnknown(ctx, err,
		"InvalidNotifyUrl.Malformed",
		"InvalidNotifyUrl.Unsafe",
		"InvalidOnDemandUrl.Malformed",
		"InvalidOnDemandUrl.Unsafe",
		"InvalidDomain.NotFound",
		"InvalidConfig.NotFound",
		"Forbidden",
		"InvalidParameter",
		"MissingParameter",
	)
}

// liveRecordNotifyConfigPlanMismatches lists the planned attributes whose
// value read back after an indeterminate Add differs from the plan.
func liveRecordNotifyConfigPlanMismatches(state, plan liveRecordNotifyConfigResourceModel) []string {
	var fields []string
	if !state.NotifyUrl.Equal(plan.NotifyUrl) {
		fields = append(fields, "notify_url")
	}
	if !plan.NeedStatusNotify.IsUnknown() && !plan.NeedStatusNotify.IsNull() && !state.NeedStatusNotify.Equal(plan.NeedStatusNotify) {
		fields = append(fields, "need_status_notify")
	}
	if !plan.OnDemandUrl.IsUnknown() && !plan.OnDemandUrl.IsNull() && !state.OnDemandUrl.Equal(plan.OnDemandUrl) {
		fields = append(fields, "on_demand_url")
	}
	if !plan.NotifyReqAuth.IsUnknown() && !plan.NotifyReqAuth.IsNull() && !state.NotifyReqAuth.Equal(plan.NotifyReqAuth) {
		fields = append(fields, "notify_req_auth")
	}
	if !plan.NotifyAuthKey.IsUnknown() && !plan.NotifyAuthKey.IsNull() && plan.NotifyAuthKey.ValueString() != "" && !state.NotifyAuthKey.Equal(plan.NotifyAuthKey) {
		fields = append(fields, "notify_auth_key")
	}
	return fields
}

func liveRecordNotifyConfigState(domainName string, object map[string]interface{}, notifyUrl string) liveRecordNotifyConfigResourceModel {
	str := func(key string) types.String {
		if v, ok := object[key].(string); ok && v != "" {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	boolean := func(key string) types.Bool {
		if v, ok := object[key].(bool); ok {
			return types.BoolValue(v)
		}
		return types.BoolValue(false)
	}
	return liveRecordNotifyConfigResourceModel{
		Id:               types.StringValue(domainName),
		DomainName:       types.StringValue(domainName),
		NotifyUrl:        types.StringValue(notifyUrl),
		NeedStatusNotify: boolean("NeedStatusNotify"),
		OnDemandUrl:      str("OnDemandUrl"),
		NotifyReqAuth:    boolean("NotifyReqAuth"),
		NotifyAuthKey:    str("NotifyAuthKey"),
	}
}

// liveRecordNotifyConfigRpcPost sends one Live 2016-11-01 call. Retry is owned
// by the caller through helper.RetryWithPolicy, so the transport makes exactly
// one attempt per call; callers pass the policy that matches the operation.
func liveRecordNotifyConfigRpcPost(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, policy helper.RetryPolicy) (map[string]interface{}, error) {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, errs.WrapErrorf(fmt.Errorf("%w: %s was not sent: %v", tfclient.ErrRpcRequestNotSent, action, ctxErr), errs.DefaultErrorMsg, liveRecordNotifyConfigTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	var attemptStarted atomic.Bool
	response, err := helper.RetryWithPolicy(ctx, 0, policy, func() (map[string]interface{}, error) {
		attemptStarted.Store(true)
		return client.RpcPostWithContext(ctx, "live", "2016-11-01", action, nil, request)
	})
	if err != nil {
		if !attemptStarted.Load() {
			err = fmt.Errorf("%w: %v", tfclient.ErrRpcRequestNotSent, err)
		}
		if errs.IsExpectedErrors(err, []string{"ConfigAlreadyExists", "InvalidConfig.NotFound"}) {
			return nil, err
		}
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, liveRecordNotifyConfigTypeName, action, errs.AlibabaCloudSdkGoERROR)
	}
	logs.AddDebug(action, response, request)
	return response, nil
}
