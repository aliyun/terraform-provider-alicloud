package cloudfirewall

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	retry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const explicitProxyConfigTypeName = "alicloud_cloud_firewall_explicit_proxy_config"

// explicitProxyConfigReadTimeout bounds the Get calls that are not governed by
// a lifecycle timeout argument (refresh).
const explicitProxyConfigReadTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &explicitProxyConfigResource{}
	_ resource.ResourceWithImportState = &explicitProxyConfigResource{}
)

func NewExplicitProxyConfigResource() resource.Resource {
	return &explicitProxyConfigResource{}
}

type explicitProxyConfigResource struct {
	fwadapt.ResourceBase
}

type explicitProxyConfigResourceModel struct {
	Id                   types.String                                `tfsdk:"id"`
	Timeouts             timeouts.Value                              `tfsdk:"timeouts"`
	ConfigName           types.String                                `tfsdk:"config_name"`
	DefaultAction        types.String                                `tfsdk:"default_action"`
	AppIdEnabled         types.Bool                                  `tfsdk:"app_id_enabled"`
	Description          types.String                                `tfsdk:"description"`
	HeaderRewriteEnabled types.Bool                                  `tfsdk:"header_rewrite_enabled"`
	HeaderRewriteRules   []explicitProxyConfigHeaderRewriteRuleModel `tfsdk:"header_rewrite_rules"`
}

type explicitProxyConfigHeaderRewriteRuleModel struct {
	Type        types.String `tfsdk:"type"`
	HeaderName  types.String `tfsdk:"header_name"`
	HeaderValue types.String `tfsdk:"header_value"`
}

func (r *explicitProxyConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = explicitProxyConfigTypeName
}

func (r *explicitProxyConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Cloud Firewall Explicit Proxy Config resource.",
		// The provider serves protocol version 5, where nested attributes are
		// not representable; the rule list is declared as a block, matching the
		// TypeList/Elem conversion the shared framework schema uses for the
		// SDKv2 resources.
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"header_rewrite_rules": schema.ListNestedBlock{
				Description: "A list of HTTP header rewrite rules. The whole list is replaced on every update and the config is read back to verify it was applied. Removing the whole block is rejected before any update request is sent.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.OneOf("ADD", "DELETE"),
							},
							Description: "The rewrite type of the header. Valid values: `ADD`, `DELETE`.",
						},
						"header_name": schema.StringAttribute{
							Required:    true,
							Description: "The name of the HTTP header to rewrite.",
						},
						"header_value": schema.StringAttribute{
							Optional:    true,
							Description: "The value of the HTTP header. Required and must not be empty when `type` is `ADD`; a `DELETE` rule must not set a non-empty value.",
						},
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"config_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(128),
				},
			},
			// GetExplicitProxyConfig always returns the optional API fields. During
			// update, UseStateForUnknown keeps omitted fields at their prior values;
			// during create, the request builder leaves their unknown values unsent.
			"default_action": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("ALLOW", "MONITOR", "DENY"),
				},
			},
			"app_id_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(256),
				},
			},
			"header_rewrite_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *explicitProxyConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config explicitProxyConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := explicitProxyConfigValidateWrite(&plan, &config); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", explicitProxyConfigTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the whole create: the write and the read-back spend
	// from it, so the configured timeout is not consumed twice.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "CreateExplicitProxyConfig"
	request := map[string]interface{}{
		"ConfigName":  plan.ConfigName.ValueString(),
		"ClientToken": helper.BuildClientToken(action),
	}
	if err := explicitProxyConfigRequestOptionalFields(request, &plan, &config); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", explicitProxyConfigTypeName), err.Error())
		return
	}

	response, err := explicitProxyConfigRpcCall(opCtx, r.Meta(), action, request, explicitProxyConfigTypeName, operationTimeout, explicitProxyConfigCreatePolicy())
	if err != nil {
		if !explicitProxyConfigCreateOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", explicitProxyConfigTypeName, action),
				err.Error(),
			)
			return
		}
		configId, recoveryErr := explicitProxyConfigRecoverCreatedID(opCtx, r.Meta(), action, request, operationTimeout)
		if recoveryErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", explicitProxyConfigTypeName, action),
				fmt.Sprintf("%s; retrying with the same ClientToken also failed: %v", err, recoveryErr),
			)
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), configId)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", explicitProxyConfigTypeName, action),
			fmt.Sprintf("%s. The provider recovered ConfigId %q by retrying with the same ClientToken and kept it in state so the tainted resource can be replaced or destroyed", err, configId),
		)
		return
	}

	configId := explicitProxyConfigString(response, "ConfigId")
	if configId.IsNull() {
		recoveredId, recoveryErr := explicitProxyConfigRecoverCreatedID(opCtx, r.Meta(), action, request, operationTimeout)
		if recoveryErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: parsing ConfigId from %s response", explicitProxyConfigTypeName, action),
				fmt.Sprintf("the response contains no ConfigId, response: %v; retrying with the same ClientToken also failed: %v", tfclient.RedactLogValue(response), recoveryErr),
			)
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), recoveredId)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing ConfigId from %s response", explicitProxyConfigTypeName, action),
			fmt.Sprintf("the response contains no ConfigId, response: %v. The provider recovered ConfigId %q by retrying with the same ClientToken and kept it in state so the tainted resource can be replaced or destroyed", tfclient.RedactLogValue(response), recoveredId),
		)
		return
	}

	object, err := explicitProxyConfigDescribe(opCtx, r.Meta(), configId.ValueString(), operationTimeout)
	if err != nil {
		// The config exists remotely: keep the created ID in state so it stays
		// trackable instead of becoming an untracked config. Terraform marks the
		// resource as tainted.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), configId.ValueString())...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetExplicitProxyConfig", explicitProxyConfigTypeName),
			err.Error(),
		)
		return
	}
	if err := explicitProxyConfigValidateIdentity(object, configId.ValueString()); err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), configId.ValueString())...)
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after create", explicitProxyConfigTypeName), err.Error())
		return
	}
	state := explicitProxyConfigState(object, nil)
	if !explicitProxyConfigRulesApplied(plan.HeaderRewriteRules, state.HeaderRewriteRules) {
		// The config exists with rules Terraform does not track, so the ID is
		// kept in state for the same reason as a failed read.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), configId.ValueString())...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: verifying header_rewrite_rules", explicitProxyConfigTypeName),
			explicitProxyConfigRulesMismatchMessage(plan.HeaderRewriteRules, state.HeaderRewriteRules),
		)
		return
	}
	// The block cannot be computed over protocol version 5, so the applied
	// state keeps the plan's representation of the rules (null for an unset
	// header_value, a known empty string for one configured as ""). Every value
	// is known here: a value that was still unknown at apply time was rejected
	// before the write request.
	state.HeaderRewriteRules = plan.HeaderRewriteRules
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *explicitProxyConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state explicitProxyConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, explicitProxyConfigReadTimeout)
	defer cancel()
	object, err := explicitProxyConfigDescribe(readCtx, r.Meta(), state.Id.ValueString(), explicitProxyConfigReadTimeout)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetExplicitProxyConfig", explicitProxyConfigTypeName),
			err.Error(),
		)
		return
	}
	if err := explicitProxyConfigValidateIdentity(object, state.Id.ValueString()); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", explicitProxyConfigTypeName), err.Error())
		return
	}
	model := explicitProxyConfigState(object, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *explicitProxyConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config explicitProxyConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := explicitProxyConfigValidateWrite(&plan, &config); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", explicitProxyConfigTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the whole update: the write and the read-back spend
	// from it.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// Removing the whole block cannot be expressed by the API (an absent
	// parameter keeps the stored rules), so reject it before any update request.
	if len(plan.HeaderRewriteRules) == 0 && len(state.HeaderRewriteRules) > 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: removing header_rewrite_rules", explicitProxyConfigTypeName),
			explicitProxyConfigRulesRemovalMessage(state.HeaderRewriteRules),
		)
		return
	}

	if explicitProxyConfigChanged(&plan, &state) {
		action := "UpdateExplicitProxyConfig"
		// ConfigName travels with every update so a rename converges: the
		// read-back reports the new name and the applied state matches the
		// plan, the same wire shape the address book uses for GroupName.
		request := map[string]interface{}{
			"ConfigId":   state.Id.ValueString(),
			"ConfigName": plan.ConfigName.ValueString(),
		}
		if err := explicitProxyConfigRequestOptionalFields(request, &plan, &config); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", explicitProxyConfigTypeName), err.Error())
			return
		}

		if _, err := explicitProxyConfigRpcCall(opCtx, r.Meta(), action, request, explicitProxyConfigTypeName, operationTimeout, helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", explicitProxyConfigTypeName, action),
				err.Error(),
			)
			return
		}
	}

	object, err := explicitProxyConfigDescribe(opCtx, r.Meta(), state.Id.ValueString(), operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetExplicitProxyConfig", explicitProxyConfigTypeName),
			err.Error(),
		)
		return
	}
	if err := explicitProxyConfigValidateIdentity(object, state.Id.ValueString()); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update", explicitProxyConfigTypeName), err.Error())
		return
	}
	model := explicitProxyConfigState(object, nil)
	if !explicitProxyConfigRulesApplied(plan.HeaderRewriteRules, model.HeaderRewriteRules) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: verifying header_rewrite_rules", explicitProxyConfigTypeName),
			explicitProxyConfigRulesMismatchMessage(plan.HeaderRewriteRules, model.HeaderRewriteRules),
		)
		return
	}
	// The update request replaces the whole rule list, so the applied state
	// reports the planned list; a server that did not apply it is an error
	// above instead of a silently diverging state. Every planned value is known
	// here because an explicitly configured unknown value was rejected before
	// the write request.
	model.HeaderRewriteRules = plan.HeaderRewriteRules
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *explicitProxyConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state explicitProxyConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the delete request and the whole disappearance poll.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "DeleteExplicitProxyConfig"
	request := map[string]interface{}{
		"ConfigId": state.Id.ValueString(),
	}
	if _, err := explicitProxyConfigRpcCall(opCtx, r.Meta(), action, request, explicitProxyConfigTypeName, operationTimeout, helper.DefaultWritePolicy()); err != nil {
		if explicitProxyConfigHasErrorCode(err, "ResourceNotFound") {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", explicitProxyConfigTypeName, action),
			err.Error(),
		)
		return
	}

	// Deletion may be asynchronous: the config can still be returned by
	// GetExplicitProxyConfig for a while, so the delete returns only once the
	// read reports it gone. The backoff is abandoned as soon as the lifecycle
	// context is cancelled, so a cancelled destroy stops polling.
	wait := helper.IncrementalWaitContext(opCtx, 3*time.Second, 3*time.Second)
	err := retry.RetryContext(opCtx, operationTimeout, func() *retry.RetryError {
		_, err := explicitProxyConfigDescribe(opCtx, r.Meta(), state.Id.ValueString(), operationTimeout)
		if err != nil {
			if errs.IsProviderNotFound(err) {
				return nil
			}
			return retry.NonRetryableError(err)
		}
		if !wait() {
			return retry.NonRetryableError(opCtx.Err())
		}
		return retry.RetryableError(fmt.Errorf("explicit proxy config %s still exists", state.Id.ValueString()))
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for %s to disappear", explicitProxyConfigTypeName, state.Id.ValueString()),
			err.Error(),
		)
	}
}

func (r *explicitProxyConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// explicitProxyConfigRpcCall invokes a Cloudfw RPC action for the explicit
// proxy config through the shared retrying write path: errors are retried by
// the policy the lifecycle step chooses, and the "not buy user" error switches
// to the control policy endpoint shared by this product family exactly once.
// Create and its recovery replay use explicitProxyConfigCreatePolicy; update
// and delete use DefaultWritePolicy, reads use DefaultReadPolicy. Unknown
// final outcomes use fresh bounded contexts; pre-existing same-name configs
// are never adopted.
func explicitProxyConfigRpcCall(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, invoker string, timeout time.Duration, policy helper.RetryPolicy) (map[string]interface{}, error) {
	return explicitProxyConfigRpcCallWith(ctx, action, request, invoker, timeout, policy, func(ctx context.Context, endpoint string) (map[string]interface{}, error) {
		// The lifecycle context reaches the HTTP round trip, so cancellation
		// aborts an in-flight request instead of leaving it running.
		return client.RpcPostWithContextAndEndpoint(ctx, "Cloudfw", "2017-12-07", action, nil, request, endpoint)
	})
}

// explicitProxyConfigRpcCallWith runs call under the retry policy the caller
// chose. The endpoint switch is decided inside the extra retryable predicate:
// the first "not buy user" error switches the endpoint for the next attempt
// and stays retryable, a second one is final. The state is therefore a pending
// switch, not a flag that has to be flipped before the predicate runs.
func explicitProxyConfigRpcCallWith(ctx context.Context, action string, request map[string]interface{}, invoker string, timeout time.Duration, policy helper.RetryPolicy, call func(context.Context, string) (map[string]interface{}, error)) (map[string]interface{}, error) {
	var endpoint string
	var attempted atomic.Bool
	response, err := helper.RetryWithPolicy(ctx, timeout, policy.WithExtraRetryable(func(e error) bool {
		if explicitProxyConfigIsNotBuyUser(e) {
			if endpoint == "" {
				endpoint = config.CloudFirewallOpenAPIEndpointControlPolicy
				return true
			}
			return false
		}
		return false
	}), func() (map[string]interface{}, error) {
		attempted.Store(true)
		return call(ctx, endpoint)
	})
	// RetryWithPolicy refuses to launch an attempt once the context ended, so a
	// pre-transport cancellation reaches this point unattempted. Wrap it with
	// the not-sent sentinel so create-recovery treats it as a definite failure
	// instead of an unknown outcome that would trigger a recovery replay of a
	// request that was never sent.
	if err != nil && !attempted.Load() && ctx.Err() != nil {
		err = fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
	}
	// A gateway that echoes the request in a 200 response must not be able to
	// write the signed URL (access key, signature, security token) into the
	// provider log.
	logs.AddDebug(action, tfclient.RedactLogValue(response), tfclient.RedactLogValue(request))
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.DefaultErrorMsg, invoker, action, errs.AlibabaCloudSdkGoERROR)
	}
	return response, nil
}

// explicitProxyConfigCreatePolicy returns the write retry policy for the
// create send and its create-recovery replay: a transport-level transient
// failure (EOF, connection reset, gateway 502/503/504) proves nothing about
// whether the service committed the config, so it must fail fast into the
// create-recovery protocol — one same-ClientToken replay, then exact-name
// candidate reporting — instead of blind transport retries. Throttling keeps
// the standard unbounded budget because it proves the request was rejected
// before execution.
func explicitProxyConfigCreatePolicy() helper.RetryPolicy {
	policy := helper.DefaultWritePolicy()
	policy.MaxTransientInfraRetries = 0
	return policy
}

// explicitProxyConfigDescribe reads one config by GetExplicitProxyConfig. Only
// the explicit ResourceNotFound business code is folded into the shared
// NotFound error; transport status and message text are not absence evidence.
func explicitProxyConfigDescribe(ctx context.Context, client *tfclient.AliyunClient, configId string, timeout time.Duration) (map[string]interface{}, error) {
	action := "GetExplicitProxyConfig"
	request := map[string]interface{}{
		"ConfigId": configId,
	}
	response, err := explicitProxyConfigRpcCall(ctx, client, action, request, configId, timeout, helper.DefaultReadPolicy())
	if err != nil {
		if explicitProxyConfigHasErrorCode(err, "ResourceNotFound") {
			return nil, errs.WrapErrorf(errs.NotFoundErr("ExplicitProxyConfig", configId), errs.NotFoundMsg, "ExplicitProxyConfig")
		}
		return nil, err
	}
	return response, nil
}

// explicitProxyConfigCreateOutcomeUnknown reports failures that cannot prove
// the service rejected the create. Decoded 4xx and business errors are definite;
// 5xx, post-send cancellation and observation timeouts require identity recovery;
// the shared not-sent sentinel makes pre-transport cancellation a definite failure.
func explicitProxyConfigCreateOutcomeUnknown(err error) bool {
	for err != nil {
		if stderrors.Is(err, tfclient.ErrRpcRequestNotSent) {
			return false
		}
		if stderrors.Is(err, tfclient.ErrRpcRejectedResponse) {
			return false
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			status := tea.IntValue(sdkErr.StatusCode)
			return status >= 500 && status < 600
		}
		if stderrors.Is(err, tfclient.ErrUnreadableResponse) || stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) || stderrors.Is(err, io.EOF) {
			return true
		}
		var urlErr *url.Error
		if stderrors.As(err, &urlErr) {
			return true
		}
		var opErr *net.OpError
		if stderrors.As(err, &opErr) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		// The SDK retry budget error does not necessarily wrap the deadline.
		return strings.Contains(strings.ToLower(err.Error()), "timeout while waiting for state to become")
	}
	return false
}

// explicitProxyConfigRecoverCreatedID replays the identical Create request and
// ClientToken under a bounded recovery context. If that also fails, the returned
// diagnostic carries exact-name ConfigId candidates for manual verification and
// cleanup; none is adopted or deleted without service-observable ownership proof.
func explicitProxyConfigRecoverCreatedID(ctx context.Context, client *tfclient.AliyunClient, action string, request map[string]interface{}, timeout time.Duration) (string, error) {
	// The write context may already be cancelled or exhausted. Recovery gets an
	// independent bounded budget because skipping it could orphan a committed ID.
	recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	response, err := explicitProxyConfigRpcCall(recoveryCtx, client, action, request, explicitProxyConfigTypeName, timeout, explicitProxyConfigCreatePolicy())
	if err != nil {
		candidates, listErr := explicitProxyConfigRecoveryCleanupHint(ctx, client, request["ConfigName"].(string))
		if listErr != nil {
			return "", fmt.Errorf("same-ClientToken replay failed: %v; listing recovery candidates failed: %v", err, listErr)
		}
		// The newline keeps the manual-cleanup hint on its own diagnostic line so
		// the CLI's word wrapping cannot split its key phrases across lines.
		return "", fmt.Errorf("same-ClientToken replay failed: %v;\n%s", err, candidates)
	}
	configId := explicitProxyConfigString(response, "ConfigId")
	if configId.IsNull() {
		candidates, listErr := explicitProxyConfigRecoveryCleanupHint(ctx, client, request["ConfigName"].(string))
		if listErr != nil {
			return "", fmt.Errorf("%s recovery response contains no ConfigId; listing recovery candidates failed: %v", action, listErr)
		}
		return "", fmt.Errorf("%s recovery response contains no ConfigId; %s", action, candidates)
	}
	return configId.ValueString(), nil
}

func explicitProxyConfigConfigIDsWithName(ctx context.Context, client *tfclient.AliyunClient, name string) (map[string]struct{}, error) {
	items, _, err := listExplicitProxyConfigs(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("listing recovery candidates: %w", err)
	}
	ids := make(map[string]struct{})
	for _, item := range items {
		if item["ConfigName"] != name {
			continue
		}
		configId := explicitProxyConfigString(item, "ConfigId")
		if configId.IsNull() {
			return nil, fmt.Errorf("ListExplicitProxyConfigs returned exact-name config %q without ConfigId", name)
		}
		ids[configId.ValueString()] = struct{}{}
	}
	return ids, nil
}

func explicitProxyConfigRecoveryCleanupHint(ctx context.Context, client *tfclient.AliyunClient, name string) (string, error) {
	// Replay may have consumed the write budget; cleanup discovery gets its own
	// bounded read budget instead of returning immediately without candidate IDs.
	recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), explicitProxyConfigReadTimeout)
	defer cancel()
	candidateIds, err := explicitProxyConfigConfigIDsWithName(recoveryCtx, client, name)
	if err != nil {
		return "", err
	}
	if len(candidateIds) == 0 {
		return fmt.Sprintf("ListExplicitProxyConfigs returned no ConfigId candidates for exact name %q; no ID was adopted", name), nil
	}
	ids := make([]string, 0, len(candidateIds))
	for configId := range candidateIds {
		ids = append(ids, configId)
	}
	sort.Strings(ids)
	// The line breaks keep the hint's key phrases on their own diagnostic lines
	// so the CLI's word wrapping cannot split them mid-phrase.
	return fmt.Sprintf("ListExplicitProxyConfigs returned ConfigId candidates for exact name %q: %s. Verify which candidate this Create committed and delete it manually;\nno candidate was adopted or deleted automatically because duplicate names are allowed", name, strings.Join(ids, ", ")), nil
}

func explicitProxyConfigValidateIdentity(object map[string]interface{}, expectedId string) error {
	configId := explicitProxyConfigString(object, "ConfigId")
	if configId.IsNull() {
		return fmt.Errorf("GetExplicitProxyConfig returned no ConfigId for requested config %q", expectedId)
	}
	if configId.ValueString() != expectedId {
		return fmt.Errorf("GetExplicitProxyConfig returned ConfigId %q for requested config %q", configId.ValueString(), expectedId)
	}
	return nil
}

// explicitProxyConfigRequestOptionalFields fills configured optional attributes
// into a Create or Update request. Omitted fields stay unsent so server defaults
// and prior values are preserved; UseStateForUnknown converges update plans.
// A configured value that is still unknown at apply time was already rejected.
func explicitProxyConfigRequestOptionalFields(request map[string]interface{}, plan, config *explicitProxyConfigResourceModel) error {
	if !config.DefaultAction.IsNull() {
		request["DefaultAction"] = plan.DefaultAction.ValueString()
	}
	if !config.AppIdEnabled.IsNull() {
		request["AppIdEnabled"] = plan.AppIdEnabled.ValueBool()
	}
	if !config.Description.IsNull() {
		request["Description"] = plan.Description.ValueString()
	}
	if !config.HeaderRewriteEnabled.IsNull() {
		request["HeaderRewriteEnabled"] = plan.HeaderRewriteEnabled.ValueBool()
	}
	if len(plan.HeaderRewriteRules) > 0 {
		// HeaderRewriteRules is declared as a JSON-style array of structs on the
		// wire, not as indexed parameters: the whole list is sent as one JSON
		// string on the HeaderRewriteRules parameter, the same shape the VPC
		// firewall resource uses for its CIDR table lists.
		rules := make([]map[string]interface{}, 0, len(plan.HeaderRewriteRules))
		for _, rule := range plan.HeaderRewriteRules {
			item := map[string]interface{}{
				"Type":       rule.Type.ValueString(),
				"HeaderName": rule.HeaderName.ValueString(),
			}
			if !rule.HeaderValue.IsNull() && rule.HeaderValue.ValueString() != "" {
				item["HeaderValue"] = rule.HeaderValue.ValueString()
			}
			rules = append(rules, item)
		}
		encoded, err := json.Marshal(rules)
		if err != nil {
			return fmt.Errorf("encoding header_rewrite_rules: %v", err)
		}
		request["HeaderRewriteRules"] = string(encoded)
	}
	return nil
}

// explicitProxyConfigValidateWrite rejects a write request that cannot be
// applied as configured, before any request is sent.
//
// Unknown values: an Optional+Computed attribute omitted during create may be
// unknown because its value comes from the server; update uses prior state. Only
// a configured value that stays unknown is an error. Such a value cannot be sent,
// and omitting it would apply a request the user did not ask for.
//
// Rule values: the API rejects an ADD rule without a header value
// (InvalidHeaderRewriteRules), so the invalid list is caught here instead of
// being sent.
func explicitProxyConfigValidateWrite(plan, config *explicitProxyConfigResourceModel) error {
	var unknown []string
	check := func(name string, planValue, configValue attr.Value) {
		if planValue.IsUnknown() && !configValue.IsNull() {
			unknown = append(unknown, name)
		}
	}
	check("config_name", plan.ConfigName, config.ConfigName)
	check("default_action", plan.DefaultAction, config.DefaultAction)
	check("app_id_enabled", plan.AppIdEnabled, config.AppIdEnabled)
	check("description", plan.Description, config.Description)
	check("header_rewrite_enabled", plan.HeaderRewriteEnabled, config.HeaderRewriteEnabled)
	for i := range config.HeaderRewriteRules {
		var planned explicitProxyConfigHeaderRewriteRuleModel
		if i < len(plan.HeaderRewriteRules) {
			planned = plan.HeaderRewriteRules[i]
		}
		rule := config.HeaderRewriteRules[i]
		check(fmt.Sprintf("header_rewrite_rules.%d.type", i), planned.Type, rule.Type)
		check(fmt.Sprintf("header_rewrite_rules.%d.header_name", i), planned.HeaderName, rule.HeaderName)
		check(fmt.Sprintf("header_rewrite_rules.%d.header_value", i), planned.HeaderValue, rule.HeaderValue)
	}
	if len(unknown) > 0 {
		return fmt.Errorf("these values are configured but not known until apply, so the request cannot carry them: %s. Make the referenced values known before applying, for example by depending on the resource that produces them", strings.Join(unknown, ", "))
	}
	for i, rule := range config.HeaderRewriteRules {
		switch rule.Type.ValueString() {
		case "ADD":
			if rule.HeaderValue.IsNull() || rule.HeaderValue.ValueString() == "" {
				return fmt.Errorf("header_rewrite_rules.%d.header_value is required and must not be empty for an ADD rule: the API rejects an ADD rule without a header value", i)
			}
		case "DELETE":
			if !rule.HeaderValue.IsNull() && rule.HeaderValue.ValueString() != "" {
				return fmt.Errorf("header_rewrite_rules.%d.header_value must not be set to a non-empty value for a DELETE rule", i)
			}
		}
	}
	return nil
}

// explicitProxyConfigChanged reports whether any attribute of the plan differs
// from the state, so an update request is only sent for a real change.
func explicitProxyConfigChanged(plan, state *explicitProxyConfigResourceModel) bool {
	if !plan.ConfigName.Equal(state.ConfigName) {
		return true
	}
	if !plan.DefaultAction.Equal(state.DefaultAction) {
		return true
	}
	if !plan.AppIdEnabled.Equal(state.AppIdEnabled) {
		return true
	}
	if !plan.Description.Equal(state.Description) {
		return true
	}
	if !plan.HeaderRewriteEnabled.Equal(state.HeaderRewriteEnabled) {
		return true
	}
	if len(plan.HeaderRewriteRules) != len(state.HeaderRewriteRules) {
		return true
	}
	for i := range plan.HeaderRewriteRules {
		if !plan.HeaderRewriteRules[i].Type.Equal(state.HeaderRewriteRules[i].Type) {
			return true
		}
		if !plan.HeaderRewriteRules[i].HeaderName.Equal(state.HeaderRewriteRules[i].HeaderName) {
			return true
		}
		if !plan.HeaderRewriteRules[i].HeaderValue.Equal(state.HeaderRewriteRules[i].HeaderValue) {
			return true
		}
	}
	return false
}

// explicitProxyConfigState maps a GetExplicitProxyConfig response onto the
// resource model. Matching prior rules preserve explicit empty values and
// stable ordering; see explicitProxyConfigHeaderRewriteRules.
func explicitProxyConfigState(object map[string]interface{}, prior *explicitProxyConfigResourceModel) explicitProxyConfigResourceModel {
	m := explicitProxyConfigResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:                   explicitProxyConfigString(object, "ConfigId"),
		ConfigName:           explicitProxyConfigString(object, "ConfigName"),
		DefaultAction:        explicitProxyConfigString(object, "DefaultAction"),
		AppIdEnabled:         explicitProxyConfigBool(object, "AppIdEnabled"),
		Description:          explicitProxyConfigStringAllowEmpty(object, "Description"),
		HeaderRewriteEnabled: explicitProxyConfigBool(object, "HeaderRewriteEnabled"),
	}
	if prior != nil {
		m.Timeouts = prior.Timeouts
		m.HeaderRewriteRules = explicitProxyConfigHeaderRewriteRules(object, prior.HeaderRewriteRules)
		return m
	}
	m.HeaderRewriteRules = explicitProxyConfigHeaderRewriteRules(object, nil)
	return m
}

// explicitProxyConfigHeaderRewriteRules preserves the server-reported rule
// order so an out-of-band reorder remains visible as drift. An unset and an
// explicitly empty header_value are distinguished only by the prior position.
func explicitProxyConfigHeaderRewriteRules(object map[string]interface{}, prior []explicitProxyConfigHeaderRewriteRuleModel) []explicitProxyConfigHeaderRewriteRuleModel {
	raw, ok := object["HeaderRewriteRules"].([]interface{})
	if !ok {
		return nil
	}
	var rules []explicitProxyConfigHeaderRewriteRuleModel
	for i, v := range raw {
		item, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		rule := explicitProxyConfigHeaderRewriteRuleModel{
			Type:        explicitProxyConfigString(item, "Type"),
			HeaderName:  explicitProxyConfigString(item, "HeaderName"),
			HeaderValue: explicitProxyConfigString(item, "HeaderValue"),
		}
		if rule.HeaderValue.IsNull() && i < len(prior) {
			previous := prior[i]
			if !previous.HeaderValue.IsNull() && !previous.HeaderValue.IsUnknown() && previous.HeaderValue.ValueString() == "" &&
				previous.Type.Equal(rule.Type) && previous.HeaderName.Equal(rule.HeaderName) {
				rule.HeaderValue = previous.HeaderValue
			}
		}
		rules = append(rules, rule)
	}
	return rules
}

func explicitProxyConfigRuleEqual(left, right explicitProxyConfigHeaderRewriteRuleModel) bool {
	if left.Type.IsUnknown() || left.HeaderName.IsUnknown() || left.HeaderValue.IsUnknown() ||
		right.Type.IsUnknown() || right.HeaderName.IsUnknown() || right.HeaderValue.IsUnknown() {
		return false
	}
	if !left.Type.Equal(right.Type) || !left.HeaderName.Equal(right.HeaderName) {
		return false
	}
	if left.HeaderValue.IsNull() || right.HeaderValue.IsNull() {
		return left.HeaderValue.ValueString() == "" && right.HeaderValue.ValueString() == ""
	}
	return left.HeaderValue.Equal(right.HeaderValue)
}

// explicitProxyConfigRulesApplied verifies the configured rule order observed
// by the reorder-only acceptance step, treating omitted and empty values as
// equivalent only at the same position.
func explicitProxyConfigRulesApplied(plan, remote []explicitProxyConfigHeaderRewriteRuleModel) bool {
	if len(plan) != len(remote) {
		return false
	}
	for i := range plan {
		if !explicitProxyConfigRuleEqual(plan[i], remote[i]) {
			return false
		}
	}
	return true
}

func explicitProxyConfigRulesRemovalMessage(remote []explicitProxyConfigHeaderRewriteRuleModel) string {
	return fmt.Sprintf("removing the whole header_rewrite_rules block is not supported because the API keeps the stored rules when the parameter is absent. No update request was sent and no other attributes were changed. Keep at least one rule in the configuration or delete and recreate the explicit proxy config. Existing rules: %s", explicitProxyConfigRulesSummary(remote))
}

// explicitProxyConfigRulesMismatchMessage explains a rule list the server
// reported after an applied request. A read-back with no planned rules keeps a
// distinct message from the pre-write block-removal rejection above.
func explicitProxyConfigRulesMismatchMessage(plan, remote []explicitProxyConfigHeaderRewriteRuleModel) string {
	if len(plan) == 0 {
		return fmt.Sprintf("the API kept the %d existing header rewrite rule(s) although the configuration has none, because the request does not carry the parameter. The rule list cannot be cleared by removing the block; keep at least one rule in the configuration or delete and recreate the explicit proxy config. Server rules: %s", len(remote), explicitProxyConfigRulesSummary(remote))
	}
	return fmt.Sprintf("the server reported a different header rewrite rule list after the request was applied: planned [%s], server reports [%s]. The rule list is replaced as a whole; review the configured rules and retry.", explicitProxyConfigRulesSummary(plan), explicitProxyConfigRulesSummary(remote))
}

func explicitProxyConfigRulesSummary(rules []explicitProxyConfigHeaderRewriteRuleModel) string {
	parts := make([]string, 0, len(rules))
	for _, rule := range rules {
		parts = append(parts, fmt.Sprintf("{type: %q, header_name: %q, header_value: %q}", rule.Type.ValueString(), rule.HeaderName.ValueString(), rule.HeaderValue.ValueString()))
	}
	return strings.Join(parts, ", ")
}

// explicitProxyConfigIsNotBuyUser reports whether err is the Cloud Firewall
// "not buy user" control policy error. The gateway returns it with HTTP 200 and
// Code 202, with the phrase in Message, so the check looks at the exact code and
// the message text; it never treats an empty code as a wildcard.
func explicitProxyConfigIsNotBuyUser(err error) bool {
	for err != nil {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
			continue
		case *tea.SDKError:
			if e.Code != nil && *e.Code == "not buy user" {
				return true
			}
			return e.Message != nil && strings.Contains(*e.Message, "not buy user")
		case *errors.ServerError:
			return e.ErrorCode() == "not buy user" || strings.Contains(e.Message(), "not buy user")
		case *errors.ClientError:
			return e.ErrorCode() == "not buy user" || strings.Contains(e.Message(), "not buy user")
		case *common.Error:
			return e.Code == "not buy user" || strings.Contains(e.Message, "not buy user")
		}
		return false
	}
	return false
}

// explicitProxyConfigHasErrorCode reports whether err carries exactly code.
// It deliberately does not use errs.IsExpectedErrors: that helper compares an
// empty business code as a prefix of every expected code ("" is a prefix of
// everything), so an error without a Code - a plain 4xx, or a 200 body with
// only Success=false - would match any code. Such a false match would remove a
// live resource on a 403 in Read and would retry Create on an unknown outcome.
func explicitProxyConfigHasErrorCode(err error, code string) bool {
	for err != nil {
		switch e := err.(type) {
		case *errs.ComplexError:
			err = e.Cause
			continue
		case *tea.SDKError:
			return e.Code != nil && *e.Code == code
		case *errors.ServerError:
			return e.ErrorCode() == code
		case *errors.ClientError:
			return e.ErrorCode() == code
		case *common.Error:
			return e.Code == code
		}
		return false
	}
	return false
}

// explicitProxyConfigString reads a string field of a response object,
// yielding null for empty or missing values.
func explicitProxyConfigString(object map[string]interface{}, key string) types.String {
	if v, ok := object[key].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// explicitProxyConfigStringAllowEmpty reads a string field and keeps an empty
// string as a known value, so a field configured as "" stays "" in the state
// instead of turning into null on the next read. Only a missing or non-string
// field maps to null.
func explicitProxyConfigStringAllowEmpty(object map[string]interface{}, key string) types.String {
	if v, ok := object[key].(string); ok {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// explicitProxyConfigBool reads a boolean field of a response object. The
// transport may decode booleans as bool, string or JSON numbers 0 and 1.
func explicitProxyConfigBool(object map[string]interface{}, key string) types.Bool {
	switch v := object[key].(type) {
	case bool:
		return types.BoolValue(v)
	case string:
		if b, err := strconv.ParseBool(v); err == nil {
			return types.BoolValue(b)
		}
	case float64:
		if v == 0 || v == 1 {
			return types.BoolValue(v == 1)
		}
	case json.Number:
		if v.String() == "0" || v.String() == "1" {
			return types.BoolValue(v.String() == "1")
		}
	}
	return types.BoolNull()
}
