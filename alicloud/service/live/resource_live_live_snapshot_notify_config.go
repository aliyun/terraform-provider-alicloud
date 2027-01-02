package live

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerror "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const (
	liveLiveSnapshotNotifyConfigTypeName                 = "alicloud_live_live_snapshot_notify_config"
	liveLiveSnapshotNotifyConfigDefaultRegionId          = "cn-shanghai"
	liveLiveSnapshotNotifyConfigDefaultTimeout           = 5 * time.Minute
	liveLiveSnapshotNotifyConfigPollInterval             = 2 * time.Second
	liveLiveSnapshotNotifyConfigNotFoundCode             = "InvalidDomain.NotFound"
	liveLiveSnapshotNotifyConfigConfigNotFoundCode       = "ConfigNotFound"
	liveLiveSnapshotNotifyConfigExistsCode               = "ConfigAlreadyExists"
	liveLiveSnapshotNotifyConfigLockFailCode             = "LockFail"
	liveLiveSnapshotNotifyConfigCreateLockFailMaxRetries = 2
	liveLiveSnapshotNotifyConfigCreatePendingKey         = "create_pending"
	liveLiveSnapshotNotifyConfigCreatePendingAbsentKey   = "create_pending_absent"
	liveLiveSnapshotNotifyConfigCreateExpectedKeyHash    = "create_expected_key_sha256"
	liveLiveSnapshotNotifyConfigCreatePendingMaxAbsent   = 3
)

var liveLiveSnapshotNotifyConfigCreateRetryBackoff = 3 * time.Second

var (
	_ resource.Resource                = &liveLiveSnapshotNotifyConfigResource{}
	_ resource.ResourceWithImportState = &liveLiveSnapshotNotifyConfigResource{}
	_ resource.ResourceWithModifyPlan  = &liveLiveSnapshotNotifyConfigResource{}
)

func NewLiveLiveSnapshotNotifyConfigResource() resource.Resource {
	return &liveLiveSnapshotNotifyConfigResource{}
}

type liveLiveSnapshotNotifyConfigResource struct {
	fwadapt.ResourceBase
}

type liveLiveSnapshotNotifyConfigResourceModel struct {
	Id                   types.String   `tfsdk:"id"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
	DomainName           types.String   `tfsdk:"domain_name"`
	NotifyUrl            types.String   `tfsdk:"notify_url"`
	NotifyReqAuth        types.String   `tfsdk:"notify_req_auth"`
	NotifyAuthKey        types.String   `tfsdk:"notify_auth_key"`
	NotifyAuthKeyVersion types.Int64    `tfsdk:"notify_auth_key_version"`
	NotifyAuthKeyPresent types.Bool     `tfsdk:"notify_auth_key_present"`
	RegionId             types.String   `tfsdk:"region_id"`
}

type liveLiveSnapshotNotifyConfigAuthKeyValidator struct{}

func (v liveLiveSnapshotNotifyConfigAuthKeyValidator) Description(context.Context) string {
	return "value must contain only letters and digits"
}

func (v liveLiveSnapshotNotifyConfigAuthKeyValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v liveLiveSnapshotNotifyConfigAuthKeyValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	if regexp.MustCompile(`^[A-Za-z0-9]+$`).MatchString(value) {
		return
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Invalid notify_auth_key",
		"`notify_auth_key` must contain only letters and digits.",
	)
}

func (r *liveLiveSnapshotNotifyConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = liveLiveSnapshotNotifyConfigTypeName
}

func (r *liveLiveSnapshotNotifyConfigResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Live snapshot notify config resource. A streaming domain has at most one snapshot notify config.",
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
			},
			"domain_name": schema.StringAttribute{
				Required:    true,
				Description: "The streaming domain name. Changing this parameter will create a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"notify_url": schema.StringAttribute{
				Required:    true,
				Description: "The callback URL. It must be a valid URL no longer than 500 characters, and its domain must be publicly resolvable.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 500),
				},
			},
			"notify_req_auth": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The callback authentication switch. Valid values: `yes` and `no`. Default value: `no`. When set to `yes`, `notify_auth_key` is required if no key is stored.",
				Validators: []validator.String{
					stringvalidator.OneOf("yes", "no"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"notify_auth_key": schema.StringAttribute{
				Optional:    true,
				WriteOnly:   true,
				Sensitive:   true,
				Description: "The callback authentication key. It must be 16 to 32 letters or digits. Required when `notify_req_auth` is `yes` and no key is stored. Increment `notify_auth_key_version` to rotate it. Write-only values require Terraform 1.11 or later.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(16, 32),
					liveLiveSnapshotNotifyConfigAuthKeyValidator{},
				},
			},
			"notify_auth_key_version": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The authentication key generation. Increment this value together with `notify_auth_key` to rotate the key; omit it to retain the current key.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"notify_auth_key_present": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the service currently stores an authentication key. This non-sensitive marker is refreshed from the API instead of storing the key in Terraform state.",
			},
			"region_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The region ID. Default value: `cn-shanghai`. Changing this parameter will create a new resource.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *liveLiveSnapshotNotifyConfigResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var config, plan, state liveLiveSnapshotNotifyConfigResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if !req.State.Raw.IsNull() {
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	configuredKey := !config.NotifyAuthKey.IsNull() && !config.NotifyAuthKey.IsUnknown() && config.NotifyAuthKey.ValueString() != ""
	if liveLiveSnapshotNotifyConfigKeyVersionDecreased(plan.NotifyAuthKeyVersion, state.NotifyAuthKeyVersion) {
		resp.Diagnostics.AddAttributeError(
			path.Root("notify_auth_key_version"),
			"Invalid notify_auth_key_version",
			"`notify_auth_key_version` must not decrease; increment it to rotate the key.",
		)
		return
	}
	versionChanged := liveLiveSnapshotNotifyConfigKeyVersionChanged(plan.NotifyAuthKeyVersion, state.NotifyAuthKeyVersion, configuredKey)
	if versionChanged && config.NotifyAuthKey.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("notify_auth_key"),
			"Missing notify_auth_key",
			"`notify_auth_key` is required when incrementing `notify_auth_key_version` to rotate the key.",
		)
		return
	}
	if liveLiveSnapshotNotifyConfigNotifyReqAuth(plan.NotifyReqAuth) != "yes" || config.NotifyAuthKey.IsUnknown() {
		return
	}
	if !config.NotifyAuthKey.IsNull() && config.NotifyAuthKey.ValueString() != "" {
		return
	}
	if state.NotifyAuthKeyPresent.ValueBool() && !versionChanged {
		return
	}
	resp.Diagnostics.AddAttributeError(
		path.Root("notify_auth_key"),
		"Missing notify_auth_key",
		"`notify_auth_key` is required when `notify_req_auth` is `yes` and no key is stored.",
	)
}

func (r *liveLiveSnapshotNotifyConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config liveLiveSnapshotNotifyConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	regionId := liveLiveSnapshotNotifyConfigRegionId(plan.RegionId)
	notifyReqAuth := liveLiveSnapshotNotifyConfigNotifyReqAuth(plan.NotifyReqAuth)
	notifyAuthKey := liveLiveSnapshotNotifyConfigOptionalString(config.NotifyAuthKey)
	if p, summary, detail, invalid := liveLiveSnapshotNotifyConfigValidateInput(plan, notifyReqAuth, notifyAuthKey); invalid {
		resp.Diagnostics.AddAttributeError(p, summary, detail)
		return
	}
	if plan.NotifyAuthKeyVersion.IsNull() || plan.NotifyAuthKeyVersion.IsUnknown() {
		plan.NotifyAuthKeyVersion = types.Int64Value(1)
	}

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, liveLiveSnapshotNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	request := map[string]interface{}{
		"DomainName":    plan.DomainName.ValueString(),
		"NotifyUrl":     plan.NotifyUrl.ValueString(),
		"NotifyReqAuth": notifyReqAuth,
		"RegionId":      regionId,
	}
	if notifyAuthKey != "" {
		request["NotifyAuthKey"] = notifyAuthKey
	}

	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "AddLiveSnapshotNotifyConfig"
	var lockFailAttempts atomic.Int32
	createPolicy := helper.NonIdempotentWritePolicy().WithExtraRetryable(func(err error) bool {
		return liveLiveSnapshotNotifyConfigHasErrorCode(err, liveLiveSnapshotNotifyConfigLockFailCode) &&
			int(lockFailAttempts.Load()) <= liveLiveSnapshotNotifyConfigCreateLockFailMaxRetries
	})
	createPolicy.InitialBackoff = liveLiveSnapshotNotifyConfigCreateRetryBackoff
	createPolicy.BackoffStep = liveLiveSnapshotNotifyConfigCreateRetryBackoff
	createPolicy.MaxBackoff = liveLiveSnapshotNotifyConfigCreateRetryBackoff
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), createPolicy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		callResponse, callErr := r.Meta().RpcPostWithContext(opCtx, "live", "2016-11-01", action, nil, request)
		if liveLiveSnapshotNotifyConfigHasErrorCode(callErr, liveLiveSnapshotNotifyConfigLockFailCode) {
			lockFailAttempts.Add(1)
		}
		return callResponse, callErr
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		existsErr := liveLiveSnapshotNotifyConfigHasErrorCode(err, liveLiveSnapshotNotifyConfigExistsCode)
		unknownOutcome := liveLiveSnapshotNotifyConfigWriteOutcomeUnknown(opCtx, err)
		if existsErr && lockFailAttempts.Load() == 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
				liveLiveSnapshotNotifyConfigCreateConflictDetail(plan.DomainName.ValueString(), regionId, err),
			)
			return
		}
		if lockFailAttempts.Load() == 0 && !existsErr && !unknownOutcome {
			// The service rejected the request deterministically without any
			// retried lock conflict, so no config was created; return the error
			// without writing state or polling.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
				errs.WrapErrorf(err, "Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action).Error(),
			)
			return
		}
		// An ambiguous response may represent a completed write, and a retried
		// LockFail attempt may have created the config before a later error;
		// both paths reconcile an exact remote match and keep the identity.
		plan.Id = types.StringValue(plan.DomainName.ValueString())
		plan.NotifyReqAuth = types.StringValue(notifyReqAuth)
		plan.RegionId = types.StringValue(regionId)
		if plan.NotifyAuthKey.IsUnknown() {
			plan.NotifyAuthKey = types.StringNull()
		}
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, []byte(strconv.Quote(liveLiveSnapshotNotifyConfigKeyHash(notifyAuthKey))))...)
		if resp.Diagnostics.HasError() {
			return
		}
		if existsErr || (lockFailAttempts.Load() > 0 && !unknownOutcome) {
			object, describeErr := r.describeLiveLiveSnapshotNotifyConfig(opCtx, plan.DomainName.ValueString(), regionId)
			if describeErr == nil && liveLiveSnapshotNotifyConfigPendingCreateMatches(object, plan, liveLiveSnapshotNotifyConfigKeyHash(notifyAuthKey)) {
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Creating %s: retried request found matching config", liveLiveSnapshotNotifyConfigTypeName),
					fmt.Sprintf("The %s call failed after a retried lock conflict, but the snapshot notify config of domain %s matches the planned values; the resource is now tracked.", action, plan.DomainName.ValueString()),
				)
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, nil)...)
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
				resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigState(object, plan))...)
				return
			}
			if describeErr == nil && !existsErr && liveLiveSnapshotNotifyConfigNotifyUrl(object) == "" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
					errs.WrapErrorf(err, "Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action).Error(),
				)
				return
			}
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, []byte("true"))...)
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
			resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigPendingState(plan, notifyAuthKey != ""))...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
				fmt.Sprintf("The snapshot notify config for domain %s could not be adopted after a retried lock conflict and does not match the planned values; refresh or import the intended object explicitly. %s", plan.DomainName.ValueString(), errs.WrapErrorf(err, "Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action).Error()),
			)
			return
		}
		object, describeErr := r.waitForConfigVisible(opCtx, plan.DomainName.ValueString(), regionId, plan.NotifyUrl.ValueString(), notifyReqAuth, notifyAuthKey)
		if describeErr == nil && object != nil {
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: response failed but config exists", liveLiveSnapshotNotifyConfigTypeName),
				fmt.Sprintf("The %s call returned an error (%s), but the snapshot notify config of domain %s is present on readback; the resource is now tracked.", action, err, plan.DomainName.ValueString()),
			)
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, nil)...)
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
			resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigState(object, plan))...)
			return
		}
		// The outcome is unknown: keep the deterministic identity in state with
		// a pending marker so a later Read does not drop it before it becomes
		// visible, and let the caller retry/taint instead of leaving an orphan.
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, []byte("true"))...)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
		resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigPendingState(plan, notifyAuthKey != ""))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
			errs.WrapErrorf(err, "Creating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action).Error(),
		)
		return
	}

	plan.Id = types.StringValue(plan.DomainName.ValueString())
	plan.NotifyReqAuth = types.StringValue(notifyReqAuth)
	plan.RegionId = types.StringValue(regionId)
	if plan.NotifyAuthKey.IsUnknown() {
		plan.NotifyAuthKey = types.StringNull()
	}
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, []byte(strconv.Quote(liveLiveSnapshotNotifyConfigKeyHash(notifyAuthKey))))...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.waitForConfigVisible(opCtx, plan.DomainName.ValueString(), regionId, plan.NotifyUrl.ValueString(), notifyReqAuth, notifyAuthKey)
	if err != nil || object == nil {
		// The create request was sent but the service did not confirm the
		// planned values. Keep the pending identity so a later refresh can
		// adopt it, but fail the apply instead of reporting an unverified
		// success whose state disagrees with the remote object.
		reason := fmt.Sprintf("the snapshot notify config of domain %s was not readable with the planned values right after creation", plan.DomainName.ValueString())
		if err != nil {
			reason = err.Error()
		}
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, []byte("true"))...)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
		resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigPendingState(plan, notifyAuthKey != ""))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: readback not confirmed", liveLiveSnapshotNotifyConfigTypeName),
			fmt.Sprintf("%s. The create request was sent; the resource is tracked with pending identity. Run terraform apply again to confirm the configuration.", reason),
		)
		return
	}

	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, nil)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigState(object, plan))...)
}

func (r *liveLiveSnapshotNotifyConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state liveLiveSnapshotNotifyConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, liveLiveSnapshotNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	domainName := state.Id.ValueString()
	if domainName == "" {
		domainName = state.DomainName.ValueString()
	}
	regionId := liveLiveSnapshotNotifyConfigRegionId(state.RegionId)

	createPending, privateDiagnostics := req.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
	resp.Diagnostics.Append(privateDiagnostics...)
	expectedKeyHash, expectedKeyDiagnostics := req.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash)
	resp.Diagnostics.Append(expectedKeyDiagnostics...)
	pendingAbsent, absentDiagnostics := req.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey)
	resp.Diagnostics.Append(absentDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	expectedKeyHashText := ""
	if len(expectedKeyHash) > 0 {
		value, err := strconv.Unquote(string(expectedKeyHash))
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: invalid pending Create key digest", liveLiveSnapshotNotifyConfigTypeName),
				"The pending Create key digest is not valid JSON; refresh cannot prove ownership and no remote object was adopted.",
			)
			return
		}
		expectedKeyHashText = value
	}
	opCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	object, err := r.describeLiveLiveSnapshotNotifyConfig(opCtx, domainName, regionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeLiveSnapshotNotifyConfig", liveLiveSnapshotNotifyConfigTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeLiveSnapshotNotifyConfig", liveLiveSnapshotNotifyConfigTypeName).Error(),
		)
		return
	}
	if object == nil || liveLiveSnapshotNotifyConfigNotifyUrl(object) == "" {
		if len(createPending) > 0 {
			// A create/update outcome was recorded but is not visible yet. Keep
			// the identity in state, but bound how long absence may be ignored:
			// surface the unconfirmed state on every read and let repeated
			// absence take effect so the next plan can recreate the config.
			absentCount := liveLiveSnapshotNotifyConfigPendingAbsentCount(pendingAbsent) + 1
			if absentCount < liveLiveSnapshotNotifyConfigCreatePendingMaxAbsent {
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, []byte(strconv.Itoa(absentCount)))...)
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Reading %s: snapshot notify config still not visible", liveLiveSnapshotNotifyConfigTypeName),
					fmt.Sprintf("The snapshot notify config for domain %s was recorded as pending but is still absent from DescribeLiveSnapshotNotifyConfig (%d/%d confirmations before the pending state is discarded).", domainName, absentCount, liveLiveSnapshotNotifyConfigCreatePendingMaxAbsent),
				)
				return
			}
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, nil)...)
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
			resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
			if resp.Diagnostics.HasError() {
				return
			}
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Reading %s: pending snapshot notify config was not found", liveLiveSnapshotNotifyConfigTypeName),
				fmt.Sprintf("The snapshot notify config for domain %s was still absent after %d consecutive reads, so it is removed from state; the next plan will recreate it if it is still configured.", domainName, absentCount),
			)
			resp.State.RemoveResource(ctx)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}

	if len(createPending) > 0 && !liveLiveSnapshotNotifyConfigPendingCreateMatches(object, state, expectedKeyHashText) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: visible config does not match pending Create", liveLiveSnapshotNotifyConfigTypeName),
			fmt.Sprintf("The snapshot notify config for domain %s does not match the unconfirmed Create values. It has not been adopted; resolve the conflict or import the intended object explicitly.", domainName),
		)
		return
	}

	state.Id = types.StringValue(domainName)
	state.DomainName = types.StringValue(domainName)
	state.RegionId = types.StringValue(regionId)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, nil)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigState(object, state))...)
}

func (r *liveLiveSnapshotNotifyConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config liveLiveSnapshotNotifyConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createPending, privateDiagnostics := req.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
	resp.Diagnostics.Append(privateDiagnostics...)
	expectedKeyHash, expectedKeyDiagnostics := req.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash)
	resp.Diagnostics.Append(expectedKeyDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	expectedKeyHashText := ""
	if len(expectedKeyHash) > 0 {
		value, err := strconv.Unquote(string(expectedKeyHash))
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: invalid pending Create key digest", liveLiveSnapshotNotifyConfigTypeName),
				"The pending Create key digest is not valid JSON; update cannot prove ownership and no remote object was written.",
			)
			return
		}
		expectedKeyHashText = value
	}

	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, liveLiveSnapshotNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	domainName := state.Id.ValueString()
	if domainName == "" {
		domainName = state.DomainName.ValueString()
	}
	if domainName == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("domain_name"),
			"Missing domain_name",
			"The snapshot notify config has no domain name in state; refresh or import the resource first.",
		)
		return
	}
	regionId := liveLiveSnapshotNotifyConfigRegionId(plan.RegionId)
	effectiveNotifyReqAuth := liveLiveSnapshotNotifyConfigNotifyReqAuth(plan.NotifyReqAuth)
	configuredKey := liveLiveSnapshotNotifyConfigOptionalString(config.NotifyAuthKey)
	if liveLiveSnapshotNotifyConfigKeyVersionDecreased(plan.NotifyAuthKeyVersion, state.NotifyAuthKeyVersion) {
		resp.Diagnostics.AddAttributeError(
			path.Root("notify_auth_key_version"),
			"Invalid notify_auth_key_version",
			"`notify_auth_key_version` must not decrease; increment it to rotate the key.",
		)
		return
	}
	versionChanged := liveLiveSnapshotNotifyConfigKeyVersionChanged(plan.NotifyAuthKeyVersion, state.NotifyAuthKeyVersion, configuredKey != "")
	if versionChanged && configuredKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("notify_auth_key"),
			"Missing notify_auth_key",
			"`notify_auth_key` is required when incrementing `notify_auth_key_version` to rotate the key.",
		)
		return
	}
	if effectiveNotifyReqAuth == "yes" && configuredKey == "" && !state.NotifyAuthKeyPresent.ValueBool() && !config.NotifyAuthKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("notify_auth_key"),
			"Missing notify_auth_key",
			"`notify_auth_key` is required when `notify_req_auth` is `yes` and no key is stored.",
		)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	current, err := r.describeLiveLiveSnapshotNotifyConfig(opCtx, domainName, regionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading current configuration", liveLiveSnapshotNotifyConfigTypeName),
			err.Error(),
		)
		return
	}
	if current == nil || liveLiveSnapshotNotifyConfigNotifyUrl(current) == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: configuration no longer exists", liveLiveSnapshotNotifyConfigTypeName),
			fmt.Sprintf("The snapshot notify config of domain %s no longer exists. Refresh or import it before updating.", domainName),
		)
		return
	}
	if len(createPending) > 0 {
		if !liveLiveSnapshotNotifyConfigPendingCreateMatches(current, state, expectedKeyHashText) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: Create ownership is unconfirmed", liveLiveSnapshotNotifyConfigTypeName),
				fmt.Sprintf("The snapshot notify config for domain %s does not match the unconfirmed Create values. It has not been adopted; refresh or import the intended object explicitly before updating.", domainName),
			)
			return
		}
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey, nil)...)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	currentKey, _ := current["NotifyAuthKey"].(string)
	effectiveNotifyAuthKey := currentKey
	if configuredKey != "" && (versionChanged || !state.NotifyAuthKeyPresent.ValueBool()) {
		effectiveNotifyAuthKey = configuredKey
	}
	if p, summary, detail, invalid := liveLiveSnapshotNotifyConfigValidateInput(plan, effectiveNotifyReqAuth, effectiveNotifyAuthKey); invalid {
		resp.Diagnostics.AddAttributeError(p, summary, detail)
		return
	}

	changed := !plan.NotifyUrl.Equal(state.NotifyUrl) ||
		!plan.NotifyReqAuth.Equal(state.NotifyReqAuth) ||
		versionChanged ||
		(configuredKey != "" && !state.NotifyAuthKeyPresent.ValueBool())
	if changed {
		// A write-only key is unavailable in state, so reuse the current API value
		// unless the configured generation explicitly rotates it.
		request := map[string]interface{}{
			"DomainName":    domainName,
			"RegionId":      regionId,
			"NotifyUrl":     plan.NotifyUrl.ValueString(),
			"NotifyReqAuth": effectiveNotifyReqAuth,
		}
		if effectiveNotifyAuthKey != "" {
			request["NotifyAuthKey"] = effectiveNotifyAuthKey
		}

		action := "UpdateLiveSnapshotNotifyConfig"
		response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("LockFail").WithActionTimeoutRetries(), func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RpcPostWithContext(opCtx, "live", "2016-11-01", action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
				errs.WrapErrorf(err, "Updating %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action).Error(),
			)
			return
		}
	}

	plan.Id = types.StringValue(domainName)
	plan.NotifyReqAuth = types.StringValue(effectiveNotifyReqAuth)
	plan.RegionId = types.StringValue(regionId)
	if plan.NotifyAuthKeyVersion.IsUnknown() {
		plan.NotifyAuthKeyVersion = state.NotifyAuthKeyVersion
	}

	object, readErr := r.waitForConfigVisible(opCtx, domainName, regionId, plan.NotifyUrl.ValueString(), effectiveNotifyReqAuth, effectiveNotifyAuthKey)
	if readErr != nil || object == nil {
		reason := fmt.Sprintf("the snapshot notify config of domain %s was not readable with the planned values right after update", domainName)
		if readErr != nil {
			reason = readErr.Error()
		}
		// Keep the previous state and fail the apply: a successful update must
		// be backed by a readback matching the planned values.
		detail := fmt.Sprintf("%s. The update request was sent; run terraform apply again to confirm the update.", reason)
		if !changed {
			detail = fmt.Sprintf("%s. No write request was sent because the plan matched the stored state; refresh and apply again to confirm the remote configuration.", reason)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: readback not confirmed", liveLiveSnapshotNotifyConfigTypeName),
			detail,
		)
		return
	}
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingAbsentKey, nil)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, liveLiveSnapshotNotifyConfigCreateExpectedKeyHash, nil)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, liveLiveSnapshotNotifyConfigState(object, plan))...)
}

func (r *liveLiveSnapshotNotifyConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state liveLiveSnapshotNotifyConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createPending, pendingDiagnostics := req.Private.GetKey(ctx, liveLiveSnapshotNotifyConfigCreatePendingKey)
	resp.Diagnostics.Append(pendingDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, liveLiveSnapshotNotifyConfigDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	domainName := state.Id.ValueString()
	if domainName == "" {
		domainName = state.DomainName.ValueString()
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	regionId := liveLiveSnapshotNotifyConfigRegionId(state.RegionId)
	if len(createPending) > 0 {
		object, describeErr := r.describeLiveLiveSnapshotNotifyConfig(opCtx, domainName, regionId)
		if describeErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: Create ownership is unconfirmed", liveLiveSnapshotNotifyConfigTypeName),
				fmt.Sprintf("The pending Create has not been reconciled and absence could not be confirmed for domain %s; no Delete request was sent: %s", domainName, describeErr),
			)
			return
		}
		if object != nil && liveLiveSnapshotNotifyConfigNotifyUrl(object) != "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: Create ownership is unconfirmed", liveLiveSnapshotNotifyConfigTypeName),
				"The pending Create has not been reconciled to an exact remote match. Refresh and resolve the pending/conflict state first; no Delete request was sent.",
			)
			return
		}
		// The config looks absent, but a lagging read or an in-flight create
		// can still leave it behind: send the idempotent Delete and confirm
		// disappearance instead of returning success on a single observation.
	}
	action := "DeleteLiveSnapshotNotifyConfig"
	request := map[string]interface{}{
		"DomainName": domainName,
		"RegionId":   regionId,
	}
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy().WithExtraCodes("LockFail").WithActionTimeoutRetries(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RpcPostWithContext(opCtx, "live", "2016-11-01", action, nil, request)
	})
	if err == nil {
		logs.AddDebug(action, response, request)
	} else if !liveLiveSnapshotNotifyConfigIsNotFoundError(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action),
			errs.WrapErrorf(err, "Deleting %s: calling %s", liveLiveSnapshotNotifyConfigTypeName, action).Error(),
		)
		return
	}
	if err == nil {
		// DeleteLiveSnapshotNotifyConfig may return before the configuration is
		// gone; confirm it disappears within the remaining operation budget so a
		// failed asynchronous delete is not reported as a successful destroy.
		if waitErr := r.waitForConfigGone(opCtx, domainName, regionId); waitErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: waiting for the configuration to disappear", liveLiveSnapshotNotifyConfigTypeName),
				errs.WrapErrorf(waitErr, "Deleting %s: the snapshot notify config of domain %s still exists after %s", liveLiveSnapshotNotifyConfigTypeName, domainName, action).Error(),
			)
			return
		}
	}
}

func (r *liveLiveSnapshotNotifyConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	domainName := strings.TrimSpace(req.ID)
	regionId := ""
	if parts := strings.SplitN(req.ID, ",", 2); len(parts) == 2 {
		regionId = strings.TrimSpace(parts[0])
		domainName = strings.TrimSpace(parts[1])
	}
	if domainName == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Use `<domain_name>` or `<region_id>,<domain_name>`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), domainName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), domainName)...)
	if regionId != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("region_id"), regionId)...)
	}
}

// describeLiveLiveSnapshotNotifyConfig returns nil when the domain or its config is
// proven absent. Only exact not-found business codes count as proof; other
// errors, including the ambiguous InvalidRegion, are returned so Read and Delete
// never drop state or report success on an unverified region failure.
func (r *liveLiveSnapshotNotifyConfigResource) describeLiveLiveSnapshotNotifyConfig(ctx context.Context, domainName, regionId string) (map[string]interface{}, error) {
	action := "DescribeLiveSnapshotNotifyConfig"
	request := map[string]interface{}{
		"DomainName": domainName,
		"RegionId":   regionId,
	}
	response, err := helper.RetryWithPolicy(ctx, liveLiveSnapshotNotifyConfigRemaining(ctx), helper.DefaultReadPolicy().WithActionTimeoutRetries(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RpcPostWithContext(ctx, "live", "2016-11-01", action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if liveLiveSnapshotNotifyConfigIsNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	return response, nil
}

// waitForConfigVisible waits within the caller's remaining operation budget
// until the config is readable with the planned values. Add and Update are
// effectively asynchronous: an immediate Describe can still return the empty
// "no config" shape or the previous configuration. A timeout returns (nil, nil)
// so callers can keep the resource tracked; other errors are returned.
func (r *liveLiveSnapshotNotifyConfigResource) waitForConfigVisible(ctx context.Context, domainName, regionId, expectedNotifyUrl, expectedNotifyReqAuth, expectedNotifyAuthKey string) (map[string]interface{}, error) {
	timeout := liveLiveSnapshotNotifyConfigRemaining(ctx)
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"present"},
		timeout,
		liveLiveSnapshotNotifyConfigPollInterval,
		func() (interface{}, string, error) {
			object, err := r.describeLiveLiveSnapshotNotifyConfig(ctx, domainName, regionId)
			if err != nil {
				return nil, "", err
			}
			if liveLiveSnapshotNotifyConfigMatchesDesired(object, expectedNotifyUrl, expectedNotifyReqAuth, expectedNotifyAuthKey) {
				return object, "present", nil
			}
			return map[string]interface{}{}, "pending", nil
		},
	)
	stateConf.PollInterval = liveLiveSnapshotNotifyConfigPollInterval
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		var timeoutErr *retry.TimeoutError
		if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &timeoutErr) {
			return nil, nil
		}
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	if len(object) == 0 {
		return nil, nil
	}
	return object, nil
}

// liveLiveSnapshotNotifyConfigMatchesDesired reports whether a Describe response
// already reflects the planned configuration. Accepting an older value after
// an update would surface as an inconsistent result after apply.
func liveLiveSnapshotNotifyConfigMatchesDesired(object map[string]interface{}, expectedNotifyUrl, expectedNotifyReqAuth, expectedNotifyAuthKey string) bool {
	if object == nil {
		return false
	}
	if liveLiveSnapshotNotifyConfigNotifyUrl(object) != expectedNotifyUrl {
		return false
	}
	observedAuth := "no"
	if v, ok := object["NotifyReqAuth"].(string); ok && v != "" {
		observedAuth = v
	}
	if expectedNotifyReqAuth != "" && observedAuth != expectedNotifyReqAuth {
		return false
	}
	if expectedNotifyAuthKey != "" {
		if v, _ := object["NotifyAuthKey"].(string); v != expectedNotifyAuthKey {
			return false
		}
	}
	return true
}

func liveLiveSnapshotNotifyConfigRemaining(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return liveLiveSnapshotNotifyConfigDefaultTimeout
}

// waitForConfigGone polls DescribeLiveSnapshotNotifyConfig until the config is
// absent within the caller's remaining operation budget. It returns an error
// when the config is still readable at the deadline so a successful Delete is
// never reported while the remote configuration remains.
func (r *liveLiveSnapshotNotifyConfigResource) waitForConfigGone(ctx context.Context, domainName, regionId string) error {
	timeout := liveLiveSnapshotNotifyConfigRemaining(ctx)
	if timeout <= 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		return fmt.Errorf("no operation budget left to confirm the snapshot notify config of domain %s was deleted", domainName)
	}
	stateConf := helper.BuildStateConf(
		[]string{"present"},
		[]string{"gone"},
		timeout,
		liveLiveSnapshotNotifyConfigPollInterval,
		func() (interface{}, string, error) {
			object, err := r.describeLiveLiveSnapshotNotifyConfig(ctx, domainName, regionId)
			if err != nil {
				return nil, "", err
			}
			if object == nil || liveLiveSnapshotNotifyConfigNotifyUrl(object) == "" {
				return map[string]interface{}{}, "gone", nil
			}
			return object, "present", nil
		},
	)
	stateConf.PollInterval = liveLiveSnapshotNotifyConfigPollInterval
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("the snapshot notify config of domain %s was still readable via DescribeLiveSnapshotNotifyConfig after deletion: %w", domainName, err)
	}
	return nil
}

// liveLiveSnapshotNotifyConfigIsNotFoundError reports whether an error proves the
// configuration is absent for read purposes. Only exact business codes count.
func liveLiveSnapshotNotifyConfigIsNotFoundError(err error) bool {
	return liveLiveSnapshotNotifyConfigHasErrorCode(err,
		liveLiveSnapshotNotifyConfigNotFoundCode,
		liveLiveSnapshotNotifyConfigConfigNotFoundCode,
	)
}

// liveLiveSnapshotNotifyConfigDecodedWriteOutcomeUnknown classifies a decoded
// business response by its own code/status only, never by message text or data:
// 5xx, InternalError, ServiceUnavailable and SocketTimeout.Exception keep the
// outcome unknown, while a decoded client/business rejection is definite.
// The second return reports whether the error was a decoded business response.
func liveLiveSnapshotNotifyConfigDecodedWriteOutcomeUnknown(err error) (bool, bool) {
	err = liveLiveSnapshotNotifyConfigUnwrapError(err)
	switch e := err.(type) {
	case *tea.SDKError:
		if tea.IntValue(e.StatusCode) >= 500 || tea.IntValue(e.StatusCode) == 408 {
			return true, true
		}
		switch tea.StringValue(e.Code) {
		case "InternalError", "ServiceUnavailable", "SocketTimeout.Exception", "RequestTimeout":
			return true, true
		}
		return false, true
	case *sdkerror.ServerError:
		if e.HttpStatus() >= 500 || e.HttpStatus() == 408 {
			return true, true
		}
		if e.ErrorCode() == "InternalError" || e.ErrorCode() == "RequestTimeout" {
			return true, true
		}
		return false, true
	case *common.Error:
		if e.StatusCode >= 500 || e.StatusCode == 408 {
			return true, true
		}
		if e.Code == "InternalError" || e.Code == "RequestTimeout" {
			return true, true
		}
		return false, true
	}
	return false, false
}

// liveLiveSnapshotNotifyConfigWriteOutcomeUnknown settles decoded business
// responses locally (by code/status only) and delegates every other error to
// the shared client classifier with the caller context: unsent requests and
// deterministic rejections are definite, while transport failures, cancellation
// after send and unreadable responses stay unknown.
func liveLiveSnapshotNotifyConfigWriteOutcomeUnknown(ctx context.Context, err error) bool {
	if unknown, decoded := liveLiveSnapshotNotifyConfigDecodedWriteOutcomeUnknown(err); decoded {
		return unknown
	}
	return client.RpcWriteOutcomeUnknown(ctx, err)
}

// liveLiveSnapshotNotifyConfigHasErrorCode compares the exact business error code.
// Message substrings, data payloads and code prefixes are deliberately ignored
// so unrelated failures are not mistaken for absence or existence.
func liveLiveSnapshotNotifyConfigHasErrorCode(err error, codes ...string) bool {
	code := liveLiveSnapshotNotifyConfigErrorCode(err)
	if code == "" {
		return false
	}
	for _, expected := range codes {
		if code == expected {
			return true
		}
	}
	return false
}

func liveLiveSnapshotNotifyConfigUnwrapError(err error) error {
	for {
		ce, ok := err.(*errs.ComplexError)
		if !ok || ce.Cause == nil {
			return err
		}
		err = ce.Cause
	}
}

func liveLiveSnapshotNotifyConfigErrorCode(err error) string {
	err = liveLiveSnapshotNotifyConfigUnwrapError(err)
	if err == nil {
		return ""
	}
	switch e := err.(type) {
	case *tea.SDKError:
		return tea.StringValue(e.Code)
	case *sdkerror.ServerError:
		return e.ErrorCode()
	case *sdkerror.ClientError:
		return e.ErrorCode()
	case *errs.ProviderError:
		return e.ErrorCode()
	case *common.Error:
		return e.Code
	default:
		return ""
	}
}

func liveLiveSnapshotNotifyConfigPendingAbsentCount(raw []byte) int {
	if len(raw) == 0 {
		return 0
	}
	count, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || count < 0 {
		return 0
	}
	return count
}

func liveLiveSnapshotNotifyConfigNotifyUrl(object map[string]interface{}) string {
	if notifyUrl, _ := object["NotifyUrl"].(string); notifyUrl != "" {
		return notifyUrl
	}
	return ""
}

func liveLiveSnapshotNotifyConfigRegionId(value types.String) string {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		return value.ValueString()
	}
	return liveLiveSnapshotNotifyConfigDefaultRegionId
}

func liveLiveSnapshotNotifyConfigNotifyReqAuth(value types.String) string {
	if !value.IsNull() && !value.IsUnknown() && value.ValueString() != "" {
		return value.ValueString()
	}
	return "no"
}

func liveLiveSnapshotNotifyConfigKeyVersionChanged(plan, state types.Int64, configuredKey bool) bool {
	if plan.IsUnknown() || plan.IsNull() {
		return false
	}
	if state.IsNull() || state.IsUnknown() {
		return plan.ValueInt64() > 1 || (plan.ValueInt64() == 1 && configuredKey)
	}
	return plan.ValueInt64() > state.ValueInt64()
}

func liveLiveSnapshotNotifyConfigKeyVersionDecreased(plan, state types.Int64) bool {
	if plan.IsUnknown() || plan.IsNull() || state.IsNull() || state.IsUnknown() {
		return false
	}
	return plan.ValueInt64() < state.ValueInt64()
}

func liveLiveSnapshotNotifyConfigOptionalString(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func liveLiveSnapshotNotifyConfigKeyHash(value string) string {
	if value == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}

func liveLiveSnapshotNotifyConfigPendingCreateMatches(object map[string]interface{}, state liveLiveSnapshotNotifyConfigResourceModel, expectedKeyHash string) bool {
	if !liveLiveSnapshotNotifyConfigMatchesDesired(object, state.NotifyUrl.ValueString(), liveLiveSnapshotNotifyConfigNotifyReqAuth(state.NotifyReqAuth), "") {
		return false
	}
	if expectedKeyHash == "" {
		return true
	}
	key, _ := object["NotifyAuthKey"].(string)
	return liveLiveSnapshotNotifyConfigKeyHash(key) == expectedKeyHash
}

func liveLiveSnapshotNotifyConfigCreateConflictDetail(domainName, regionId string, err error) string {
	importId := domainName
	if regionId != liveLiveSnapshotNotifyConfigDefaultRegionId {
		importId = fmt.Sprintf("%s,%s", regionId, domainName)
	}
	return fmt.Sprintf("The snapshot notify config for domain %s already exists: %s. Import it with `terraform import %s.<name> %s` instead of creating it again.", domainName, err, liveLiveSnapshotNotifyConfigTypeName, importId)
}

// liveLiveSnapshotNotifyConfigValidateInput re-checks only the cross-field
// conditional requirement at apply time. Attribute-level constraints (non-empty
// region, yes/no switch and key format) stay with the Schema validators, which
// Terraform Core re-runs after unknown values resolve.
func liveLiveSnapshotNotifyConfigValidateInput(plan liveLiveSnapshotNotifyConfigResourceModel, notifyReqAuth, notifyAuthKey string) (path.Path, string, string, bool) {
	if notifyReqAuth == "yes" && notifyAuthKey == "" {
		return path.Root("notify_auth_key"), "Missing notify_auth_key", "`notify_auth_key` is required when `notify_req_auth` is `yes`.", true
	}
	return path.Path{}, "", "", false
}

func liveLiveSnapshotNotifyConfigPendingState(model liveLiveSnapshotNotifyConfigResourceModel, keyPresent bool) liveLiveSnapshotNotifyConfigResourceModel {
	model.NotifyAuthKey = types.StringNull()
	model.NotifyAuthKeyPresent = types.BoolValue(keyPresent)
	return model
}

func liveLiveSnapshotNotifyConfigState(object map[string]interface{}, model liveLiveSnapshotNotifyConfigResourceModel) liveLiveSnapshotNotifyConfigResourceModel {
	model.NotifyUrl = types.StringValue(liveLiveSnapshotNotifyConfigNotifyUrl(object))
	if v, ok := object["NotifyReqAuth"].(string); ok && v != "" {
		model.NotifyReqAuth = types.StringValue(v)
	} else {
		model.NotifyReqAuth = types.StringValue("no")
	}
	model.NotifyAuthKey = types.StringNull()
	key, _ := object["NotifyAuthKey"].(string)
	model.NotifyAuthKeyPresent = types.BoolValue(key != "")
	return model
}
