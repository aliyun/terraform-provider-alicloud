package eflo

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	vccGrantRuleTypeName     = "alicloud_eflo_vcc_grant_rule"
	vccGrantRuleProduct      = "eflo"
	vccGrantRuleVersion      = "2022-05-30"
	vccGrantRuleNotFoundCode = "1003"
)

// var so unit tests can shorten the operation budget for timeout regressions.
var vccGrantRuleTimeout = 5 * time.Minute

var (
	_ resource.Resource                = &vccGrantRuleResource{}
	_ resource.ResourceWithImportState = &vccGrantRuleResource{}

	// errVccGrantRuleIncompleteResponse marks a 2xx GetVccGrantRule response
	// whose Content is missing, empty or not an object. It is an API error, not
	// evidence that the grant rule is absent.
	errVccGrantRuleIncompleteResponse = stderrors.New("incomplete GetVccGrantRule response")
)

func NewVccGrantRuleResource() resource.Resource {
	return &vccGrantRuleResource{}
}

type vccGrantRuleResource struct {
	fwadapt.ResourceBase
}

type vccGrantRuleResourceModel struct {
	Id            types.String `tfsdk:"id"`
	InstanceId    types.String `tfsdk:"instance_id"`
	InstanceName  types.String `tfsdk:"instance_name"`
	TenantId      types.String `tfsdk:"tenant_id"`
	ErId          types.String `tfsdk:"er_id"`
	GrantTenantId types.String `tfsdk:"grant_tenant_id"`
	GrantRuleId   types.String `tfsdk:"grant_rule_id"`
	Used          types.Bool   `tfsdk:"used"`
	Product       types.String `tfsdk:"product"`
	CreateTime    types.String `tfsdk:"create_time"`
	RegionId      types.String `tfsdk:"region_id"`
}

func (r *vccGrantRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = vccGrantRuleTypeName
}

func (r *vccGrantRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Lingjun Connect (VCC) cross-account grant rule resource. The rule authorizes a VCC instance to a Lingjun HUB (ER) instance owned by another Alibaba Cloud account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the grant rule in the form `<instance_id>:<grant_rule_id>`.",
			},
			"instance_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the VCC instance to authorize.",
			},
			"er_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the Lingjun HUB (ER) instance to which the grant applies.",
			},
			"grant_tenant_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the Alibaba Cloud account (tenant) that is granted access to the VCC instance.",
			},
			"instance_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The name of the authorized VCC instance.",
			},
			"tenant_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the Alibaba Cloud account (tenant) that owns the VCC instance.",
			},
			"grant_rule_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the grant rule assigned by the service.",
			},
			"used": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the cross-account authorization is currently used by the granted account.",
			},
			"product": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The authorized network instance type. Valid values: `VPD` and `VCC`.",
			},
			"create_time": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The creation time of the grant rule, in milliseconds since the Unix epoch.",
			},
			"region_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the region where the grant rule is created.",
			},
		},
	}
}

func (r *vccGrantRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vccGrantRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := r.Meta()
	opCtx, cancel := context.WithTimeout(ctx, vccGrantRuleTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "CreateVccGrantRule"
	request := map[string]interface{}{
		"InstanceId":    plan.InstanceId.ValueString(),
		"ErId":          plan.ErId.ValueString(),
		"GrantTenantId": plan.GrantTenantId.ValueString(),
		"RegionId":      client.RegionId,
	}
	// CreateVccGrantRule has no ClientToken parameter, so the SDK-level
	// automatic retry is disabled and the retry policy never replays the
	// non-idempotent create after an ambiguous failure.
	var attemptsMu sync.Mutex
	dispatched := 0
	returned := 0
	var lastAttemptErr error
	attemptSnapshot := func() (int, bool, error) {
		attemptsMu.Lock()
		defer attemptsMu.Unlock()
		return dispatched, dispatched > returned, lastAttemptErr
	}
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, err)
		}
		attemptsMu.Lock()
		dispatched++
		attemptsMu.Unlock()
		response, callErr := client.RpcPostWithContext(opCtx, vccGrantRuleProduct, vccGrantRuleVersion, action, nil, request)
		attemptsMu.Lock()
		returned++
		lastAttemptErr = callErr
		attemptsMu.Unlock()
		return response, callErr
	})
	logs.AddDebug(action, response, request)
	if err != nil && !vccGrantRuleErrorIs(err, tfclient.ErrRpcRequestNotSent) &&
		(vccGrantRuleErrorIs(err, context.DeadlineExceeded) || vccGrantRuleErrorIs(err, context.Canceled)) {
		dispatchedCount, abandoned, last := attemptSnapshot()
		err = vccGrantRuleResolveCreateContextError(err, dispatchedCount, abandoned, last)
	}

	grantRuleId, idErr := vccGrantRuleExtractGrantRuleId(response)
	if err != nil || idErr != nil {
		originalErr := err
		if originalErr == nil {
			originalErr = idErr
		}
		// A definite 4xx rejection was not applied; report it directly.
		if err != nil && !vccGrantRuleCreateOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling %s", vccGrantRuleTypeName, action),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, vccGrantRuleTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// The request may have been applied even though its outcome is not
		// known. Reconcile through ListVccGrantRules by the unique create key
		// (instance, ER, granted tenant) so the rule stays manageable instead
		// of becoming an orphan that a retry would duplicate. Reconciliation
		// shares the single Create operation budget; when that budget is
		// already exhausted it must not open a second phase.
		reconciledId, found, reconcileErr := vccGrantRuleFindByCreateKey(opCtx, client, plan.InstanceId.ValueString(), plan.ErId.ValueString(), plan.GrantTenantId.ValueString(), deadline)
		if reconcileErr == nil && found {
			id := fmt.Sprintf("%s:%s", plan.InstanceId.ValueString(), reconciledId)
			plan.Id = types.StringValue(id)
			plan.GrantRuleId = types.StringValue(reconciledId)
			if object, getErr := vccGrantRuleGet(opCtx, client, client.RegionId, reconciledId, time.Until(deadline)); getErr == nil {
				if model, stateErr := vccGrantRuleState(object, id, plan, client.RegionId); stateErr == nil {
					resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
				} else {
					resp.Diagnostics.Append(resp.State.Set(ctx, vccGrantRulePartialState(plan, client.RegionId))...)
				}
			} else {
				resp.Diagnostics.Append(resp.State.Set(ctx, vccGrantRulePartialState(plan, client.RegionId))...)
			}
			if resp.Diagnostics.HasError() {
				return
			}
			// The rule is recorded in state under its reconciled identity, so
			// the create succeeded for Terraform. Returning an error here would
			// taint the resource and make the next apply replace (delete and
			// recreate) a rule this request did not necessarily create.
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: %s outcome was not readable; reconciled an existing matching rule", vccGrantRuleTypeName, action),
				fmt.Sprintf("The %s request did not return a usable GrantRuleId (%v), and a unique existing grant rule matching the requested instance, ER and tenant was found and saved to state as %q. Verify that no duplicate rule was created by the service. Original response error: %v", action, idErr, id, originalErr),
			)
			return
		}
		hint := "; the create outcome is unknown and no unique matching grant rule could be reconciled, so an orphaned rule may remain: list ListVccGrantRules for this instance and remove any unexpected rule with DeleteVccGrantRule before retrying"
		if reconcileErr != nil {
			hint = fmt.Sprintf("; the create outcome is unknown and reconciliation through ListVccGrantRules failed: %v. An orphaned rule may remain: list ListVccGrantRules for this instance and remove any unexpected rule with DeleteVccGrantRule before retrying", reconcileErr)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", vccGrantRuleTypeName, action),
			errs.WrapErrorf(originalErr, errs.DefaultErrorMsg, vccGrantRuleTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()+hint,
		)
		return
	}

	id := fmt.Sprintf("%s:%s", plan.InstanceId.ValueString(), grantRuleId)
	plan.Id = types.StringValue(id)
	plan.GrantRuleId = types.StringValue(grantRuleId)

	object, err := vccGrantRuleWaitForGet(opCtx, client, client.RegionId, grantRuleId, deadline)
	if err != nil {
		// The grant rule exists on the service side and its id is recorded in
		// state. Returning an error here would taint the new resource and make
		// the next apply replace (delete and recreate) a rule this request
		// just created, so report the read failure as a warning and leave it
		// to the next refresh.
		resp.Diagnostics.Append(resp.State.Set(ctx, vccGrantRulePartialState(plan, client.RegionId))...)
		if resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s after create: calling GetVccGrantRule", vccGrantRuleTypeName),
			fmt.Sprintf("%s was created with id %q and saved to state, but the first read did not complete: %v. Refresh this resource later or check it with GetVccGrantRule; returning an error here would mark the new resource for replacement.", vccGrantRuleTypeName, id, err),
		)
		return
	}

	model, err := vccGrantRuleState(object, id, plan, client.RegionId)
	if err != nil {
		// Same reasoning as the read failure above: the rule identity is known
		// and persisted, so a mapping problem must not taint the new resource.
		resp.Diagnostics.Append(resp.State.Set(ctx, vccGrantRulePartialState(plan, client.RegionId))...)
		if resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s after create: mapping GetVccGrantRule response", vccGrantRuleTypeName),
			fmt.Sprintf("%s was created with id %q and saved to state, but the read response could not be mapped: %v. Refresh this resource later; returning an error here would mark the new resource for replacement.", vccGrantRuleTypeName, id, err),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vccGrantRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vccGrantRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		return
	}
	_, grantRuleId, err := vccGrantRuleParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing id", vccGrantRuleTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()
	region, regionErr := vccGrantRuleExpectedRegion(state.RegionId.ValueString(), client.RegionId)
	if regionErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: region mismatch", vccGrantRuleTypeName),
			regionErr.Error(),
		)
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, vccGrantRuleTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	object, err := vccGrantRuleGet(opCtx, client, region, grantRuleId, time.Until(deadline))
	if err != nil {
		if vccGrantRuleIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetVccGrantRule", vccGrantRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetVccGrantRule", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, err := vccGrantRuleState(object, id, state, region)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping GetVccGrantRule response", vccGrantRuleTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vccGrantRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state vccGrantRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Every configurable attribute requires replacement, so Terraform never
	// plans an in-place update; keep the current state unchanged.
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *vccGrantRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vccGrantRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	instanceId, grantRuleId, err := vccGrantRuleParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing id", vccGrantRuleTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()
	region, regionErr := vccGrantRuleExpectedRegion(state.RegionId.ValueString(), client.RegionId)
	if regionErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: region mismatch", vccGrantRuleTypeName),
			regionErr.Error(),
		)
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, vccGrantRuleTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "DeleteVccGrantRule"
	request := map[string]interface{}{
		"GrantRuleId": grantRuleId,
		"InstanceId":  instanceId,
		"RegionId":    region,
	}
	if erId := state.ErId.ValueString(); erId != "" {
		request["ErId"] = erId
	}
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(opCtx, vccGrantRuleProduct, vccGrantRuleVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		if vccGrantRuleIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteVccGrantRule", vccGrantRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	stateConf := helper.BuildStateConf([]string{}, []string{}, time.Until(deadline), 5*time.Second, func() (interface{}, string, error) {
		object, err := vccGrantRuleGet(opCtx, client, region, grantRuleId, time.Until(deadline))
		if err != nil {
			if vccGrantRuleIsNotFound(err) {
				return nil, "", nil
			}
			if vccGrantRuleDeleteWaitPending(err) {
				// A transient unreadable or incomplete response does not prove
				// the rule is gone; keep polling until the exact 1003 absence
				// or the operation budget ends.
				return map[string]interface{}{}, "Pending", nil
			}
			return nil, "", err
		}
		return object, "Exists", nil
	})
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the grant rule to be removed", vccGrantRuleTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

func (r *vccGrantRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func vccGrantRulePartialState(plan vccGrantRuleResourceModel, regionId string) vccGrantRuleResourceModel {
	if plan.RegionId.IsUnknown() || plan.RegionId.IsNull() {
		plan.RegionId = types.StringValue(regionId)
	}
	if plan.InstanceName.IsUnknown() {
		plan.InstanceName = types.StringNull()
	}
	if plan.TenantId.IsUnknown() {
		plan.TenantId = types.StringNull()
	}
	if plan.GrantRuleId.IsUnknown() {
		plan.GrantRuleId = types.StringNull()
	}
	if plan.Used.IsUnknown() {
		plan.Used = types.BoolNull()
	}
	if plan.Product.IsUnknown() {
		plan.Product = types.StringNull()
	}
	if plan.CreateTime.IsUnknown() {
		plan.CreateTime = types.StringNull()
	}
	return plan
}

func vccGrantRuleParseId(id string) (instanceId string, grantRuleId string, err error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid %s id %q: expected <instance_id>:<grant_rule_id>", vccGrantRuleTypeName, id)
	}
	return parts[0], parts[1], nil
}

// vccGrantRuleExpectedRegion keeps refresh and delete on the region recorded in
// state. A provider pointed at another region must not look up the rule in the
// wrong region (where 1003 would erase or skip a live rule).
func vccGrantRuleExpectedRegion(stateRegion, clientRegion string) (string, error) {
	if stateRegion == "" {
		return clientRegion, nil
	}
	if clientRegion != "" && stateRegion != clientRegion {
		return "", fmt.Errorf("%s belongs to region %q but the provider is configured for region %q; use a provider with region = %q to manage it", vccGrantRuleTypeName, stateRegion, clientRegion, stateRegion)
	}
	return stateRegion, nil
}

// vccGrantRuleIsNotFound matches only an exact 1003 API error code. The generic
// errs.IsExpectedErrors helper also matches codes by prefix and by substring in
// the error payload, which would turn unrelated 403/5xx failures into a missing
// resource.
func vccGrantRuleIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if complexErr, ok := err.(*errs.ComplexError); ok {
		return vccGrantRuleIsNotFound(complexErr.Cause)
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return tea.StringValue(sdkErr.Code) == vccGrantRuleNotFoundCode
	}
	var coded interface{ ErrorCode() string }
	if stderrors.As(err, &coded) {
		return coded.ErrorCode() == vccGrantRuleNotFoundCode
	}
	return false
}

// vccGrantRuleErrorIs reports whether err or any wrapped ComplexError level
// matches target (ComplexError does not implement errors.Unwrap).
func vccGrantRuleErrorIs(err, target error) bool {
	for err != nil {
		if stderrors.Is(err, target) {
			return true
		}
		complexErr, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = complexErr.Cause
	}
	return false
}

// vccGrantRuleResolveCreateContextError classifies a context error returned by
// the Create retry loop. No dispatched attempt means the request was never
// sent; only when every dispatched attempt completed with a definite refusal
// (for example 429 throttling) may that refusal replace the context error. An
// attempt abandoned in flight may have been applied, so the outcome stays
// unknown and goes through reconciliation.
func vccGrantRuleResolveCreateContextError(ctxErr error, dispatched int, abandoned bool, lastAttemptErr error) error {
	if dispatched == 0 {
		return fmt.Errorf("%w: %w", tfclient.ErrRpcRequestNotSent, ctxErr)
	}
	if !abandoned && lastAttemptErr != nil && !vccGrantRuleCreateOutcomeUnknown(lastAttemptErr) {
		return lastAttemptErr
	}
	return ctxErr
}

// vccGrantRuleCreateOutcomeUnknown reports whether a CreateVccGrantRule error
// leaves the remote outcome uncertain. Rejections proven not to have applied
// (explicit 3xx/undecodable-4xx rejections, a request not sent, a decoded 4xx
// or 2xx business refusal) are not reconciled; 5xx, undecodable responses,
// transport failures, context expiry after a request was attempted, and any
// server failure reported through a 2xx response body business code may have
// been applied and are reconciled.
func vccGrantRuleCreateOutcomeUnknown(err error) bool {
	if err == nil {
		return true
	}
	if vccGrantRuleErrorIs(err, tfclient.ErrRpcRejectedResponse) || vccGrantRuleErrorIs(err, tfclient.ErrRpcRequestNotSent) {
		return false
	}
	if vccGrantRuleErrorIs(err, tfclient.ErrUnreadableResponse) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if stderrors.As(err, &unreadable) {
		return true
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		return true
	}
	if vccGrantRuleErrorIs(err, context.DeadlineExceeded) || vccGrantRuleErrorIs(err, context.Canceled) {
		return true
	}
	// The client classifies 5xx statuses and server-side business codes such as
	// InternalError or ServiceUnavailable (including a 2xx response body that
	// carries such a code) as retryable server failures. Those may have applied
	// the write, so reconcile instead of treating them as definite refusals.
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
		return true
	}
	return false
}

func vccGrantRuleGet(ctx context.Context, client *tfclient.AliyunClient, region, grantRuleId string, timeout time.Duration) (map[string]interface{}, error) {
	action := "GetVccGrantRule"
	if region == "" {
		region = client.RegionId
	}
	request := map[string]interface{}{
		"GrantRuleId": grantRuleId,
		"RegionId":    region,
	}
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return client.RpcPostWithContext(ctx, vccGrantRuleProduct, vccGrantRuleVersion, action, nil, request)
	})
	logs.AddDebug(action, response, request)
	if err != nil {
		return nil, err
	}
	raw, ok := response["Content"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("%w: GetVccGrantRule returned no Content for %s", errVccGrantRuleIncompleteResponse, grantRuleId)
	}
	content, ok := raw.(map[string]interface{})
	if !ok || len(content) == 0 {
		return nil, fmt.Errorf("%w: GetVccGrantRule returned an empty or non-object Content for %s", errVccGrantRuleIncompleteResponse, grantRuleId)
	}
	return content, nil
}

// vccGrantRuleReadPending reports whether a GetVccGrantRule failure only means
// the rule is not readable yet: the exact 1003 not-found code or an incomplete
// 2xx response body. A freshly created rule can be briefly invisible, so the
// post-create read waits for these instead of failing a successful create.
func vccGrantRuleReadPending(err error) bool {
	return vccGrantRuleIsNotFound(err) || stderrors.Is(err, errVccGrantRuleIncompleteResponse)
}

// vccGrantRuleDeleteWaitPending reports whether a GetVccGrantRule failure while
// waiting for a deleted rule only means absence cannot be confirmed yet. A
// 2xx unreadable or incomplete response or a transient server/transport error
// keeps the delete wait polling; only the exact 1003 absence completes it and a
// definite refusal fails it.
func vccGrantRuleDeleteWaitPending(err error) bool {
	if err == nil || vccGrantRuleIsNotFound(err) {
		return false
	}
	if stderrors.Is(err, errVccGrantRuleIncompleteResponse) {
		return true
	}
	if vccGrantRuleErrorIs(err, tfclient.ErrUnreadableResponse) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if stderrors.As(err, &unreadable) {
		return true
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
		return true
	}
	return false
}

// vccGrantRuleWaitForGet reads a freshly created rule within the remaining
// Create operation budget, retrying the transient not-found and
// incomplete-response outcomes until the rule becomes readable or the budget
// ends.
func vccGrantRuleWaitForGet(ctx context.Context, client *tfclient.AliyunClient, region, grantRuleId string, deadline time.Time) (map[string]interface{}, error) {
	return vccGrantRuleWaitForReadable(ctx, deadline, func() (map[string]interface{}, error) {
		return vccGrantRuleGet(ctx, client, region, grantRuleId, time.Until(deadline))
	})
}

// vccGrantRuleWaitForReadable waits for a read callback to return an object,
// retrying the transient pending outcomes within the caller's single operation
// budget.
func vccGrantRuleWaitForReadable(ctx context.Context, deadline time.Time, read func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	var pendingMu sync.Mutex
	var lastPending error
	stateConf := helper.BuildStateConf([]string{"Pending"}, []string{"Found"}, time.Until(deadline), 0, func() (interface{}, string, error) {
		object, err := read()
		if err != nil {
			if vccGrantRuleReadPending(err) {
				pendingMu.Lock()
				lastPending = err
				pendingMu.Unlock()
				// A non-nil pending result keeps StateChangeConf counting the
				// pending state instead of treating it as a not-found result.
				return map[string]interface{}{}, "Pending", nil
			}
			return nil, "", err
		}
		return object, "Found", nil
	})
	resolved, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		pendingMu.Lock()
		pending := lastPending
		pendingMu.Unlock()
		if pending != nil {
			return nil, fmt.Errorf("waiting for GetVccGrantRule to return the created grant rule: %w (last read error: %v)", err, pending)
		}
		return nil, err
	}
	object, ok := resolved.(map[string]interface{})
	if !ok || object == nil || len(object) == 0 {
		return nil, fmt.Errorf("%w: GetVccGrantRule returned no object for the read grant rule", errVccGrantRuleIncompleteResponse)
	}
	return object, nil
}

func vccGrantRuleExtractGrantRuleId(response map[string]interface{}) (string, error) {
	if response == nil {
		return "", fmt.Errorf("CreateVccGrantRule returned an empty response")
	}
	rawGrantRuleId, err := jsonpath.Get("$.Content.GrantRuleId", response)
	if err != nil {
		return "", fmt.Errorf("CreateVccGrantRule returned no usable Content.GrantRuleId: %w", err)
	}
	grantRuleId, ok := rawGrantRuleId.(string)
	if !ok || grantRuleId == "" {
		return "", fmt.Errorf("CreateVccGrantRule returned an empty or non-string GrantRuleId: %T %v", rawGrantRuleId, rawGrantRuleId)
	}
	return grantRuleId, nil
}

const (
	vccGrantRuleReconcilePageSize = 50
	vccGrantRuleReconcileMaxPages = 100
)

// vccGrantRuleListPage decodes one ListVccGrantRules Content object. A
// structurally unexpected Data value or entry is an error instead of being
// treated as an empty list, so a malformed response cannot be reported as
// "no matching rule".
func vccGrantRuleListPage(content map[string]interface{}) ([]map[string]interface{}, int, bool, error) {
	var entries []map[string]interface{}
	if rawData, exists := content["Data"]; exists && rawData != nil {
		data, ok := rawData.([]interface{})
		if !ok {
			return nil, 0, false, fmt.Errorf("Content.Data is %T instead of an array", rawData)
		}
		for index, item := range data {
			object, ok := item.(map[string]interface{})
			if !ok || object == nil {
				return nil, 0, false, fmt.Errorf("Content.Data[%d] is %T instead of an object", index, item)
			}
			entries = append(entries, object)
		}
	}
	total, ok := vccGrantRuleTotal(content)
	return entries, total, ok, nil
}

// vccGrantRuleReconcileMatches walks ListVccGrantRules pages through listPage
// until the reported Total is reached (or no further items arrive) and returns
// the distinct grant rule ids matching the create key. Pagination advances only
// on newly seen GrantRuleId values: a repeated page without new ids fails
// instead of counting duplicate rows toward Total and stopping before later
// pages are read.
func vccGrantRuleReconcileMatches(instanceId, erId, grantTenantId string, listPage func(page int) (map[string]interface{}, error)) ([]string, error) {
	var matches []string
	seenMatches := map[string]struct{}{}
	seenRuleIds := map[string]struct{}{}
	for page := 1; page <= vccGrantRuleReconcileMaxPages; page++ {
		content, err := listPage(page)
		if err != nil {
			return nil, err
		}
		entries, total, hasTotal, err := vccGrantRuleListPage(content)
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			if hasTotal && len(seenRuleIds) < total {
				return nil, fmt.Errorf("ListVccGrantRules returned an empty page %d after %d of %d items", page, len(seenRuleIds), total)
			}
			return matches, nil
		}
		added := 0
		for _, object := range entries {
			id, _ := object["GrantRuleId"].(string)
			if id == "" {
				continue
			}
			if _, ok := seenRuleIds[id]; ok {
				continue
			}
			seenRuleIds[id] = struct{}{}
			added++
			if v, _ := object["InstanceId"].(string); v != instanceId {
				continue
			}
			if v, _ := object["ErId"].(string); v != erId {
				continue
			}
			if v, _ := object["GrantTenantId"].(string); v != grantTenantId {
				continue
			}
			if _, ok := seenMatches[id]; !ok {
				seenMatches[id] = struct{}{}
				matches = append(matches, id)
			}
		}
		if hasTotal && len(seenRuleIds) >= total {
			return matches, nil
		}
		if added == 0 {
			if hasTotal {
				return nil, fmt.Errorf("ListVccGrantRules page %d returned %d entries without new GrantRuleId values while %d of %d unique rules were collected; the server did not advance the pagination", page, len(entries), len(seenRuleIds), total)
			}
			return nil, fmt.Errorf("ListVccGrantRules page %d returned %d entries without new GrantRuleId values after %d unique rules were collected; the server did not advance the pagination", page, len(entries), len(seenRuleIds))
		}
	}
	return nil, fmt.Errorf("ListVccGrantRules pagination did not complete after %d pages (%d unique rules collected)", vccGrantRuleReconcileMaxPages, len(seenRuleIds))
}

// vccGrantRuleFindByCreateKey reconciles a create whose response was unreadable
// or ambiguous. It filters ListVccGrantRules by the create key and accepts only
// a unique match, returning an error when multiple rules match. Every page
// shares the caller's single Create deadline; an exhausted budget starts no
// further requests.
func vccGrantRuleFindByCreateKey(ctx context.Context, client *tfclient.AliyunClient, instanceId, erId, grantTenantId string, deadline time.Time) (string, bool, error) {
	const action = "ListVccGrantRules"
	if ctx != nil && ctx.Err() != nil {
		return "", false, fmt.Errorf("%s reconciliation skipped, the create operation budget is exhausted: %w", action, ctx.Err())
	}
	if !deadline.IsZero() && time.Until(deadline) <= 0 {
		return "", false, fmt.Errorf("%s reconciliation skipped, the create operation budget is exhausted: %w", action, context.DeadlineExceeded)
	}
	matches, err := vccGrantRuleReconcileMatches(instanceId, erId, grantTenantId, func(page int) (map[string]interface{}, error) {
		request := map[string]interface{}{
			"RegionId":      client.RegionId,
			"InstanceId":    instanceId,
			"ErId":          erId,
			"GrantTenantId": grantTenantId,
			"EnablePage":    true,
			"PageNumber":    page,
			"PageSize":      vccGrantRuleReconcilePageSize,
		}
		response, rpcErr := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, vccGrantRuleProduct, vccGrantRuleVersion, action, nil, request)
		})
		logs.AddDebug(action, response, request)
		if rpcErr != nil {
			return nil, errs.WrapErrorf(rpcErr, errs.DefaultErrorMsg, instanceId, action, errs.AlibabaCloudSdkGoERROR)
		}
		content, ok := response["Content"].(map[string]interface{})
		if !ok || content == nil {
			return nil, fmt.Errorf("%s returned no Content: %v", action, response)
		}
		return content, nil
	})
	if err != nil {
		return "", false, err
	}
	switch len(matches) {
	case 0:
		return "", false, nil
	case 1:
		return matches[0], true, nil
	default:
		return "", false, fmt.Errorf("multiple grant rules match instance %s, ER %s and tenant %s: %v", instanceId, erId, grantTenantId, matches)
	}
}

func vccGrantRuleTotal(content map[string]interface{}) (int, bool) {
	switch v := content["Total"].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case json.Number:
		n, err := v.Int64()
		if err == nil {
			return int(n), true
		}
	}
	return 0, false
}

func vccGrantRuleRequiredWithFallback(object map[string]interface{}, field string, prior types.String) (types.String, error) {
	if v, ok := object[field].(string); ok && v != "" {
		return types.StringValue(v), nil
	}
	if !prior.IsNull() && !prior.IsUnknown() && prior.ValueString() != "" {
		return prior, nil
	}
	return types.StringNull(), fmt.Errorf("GetVccGrantRule response has no %s and no prior value is available to keep", field)
}

// Computed attributes are always mapped from the Get response alone. Keeping a
// prior value when the response omits or empties the field would hide remote
// drift behind a permanent ghost value in state.
func vccGrantRuleStringFromResponse(object map[string]interface{}, field string) types.String {
	if v, ok := object[field].(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

func vccGrantRuleBoolFromResponse(object map[string]interface{}, field string) types.Bool {
	if v, ok := object[field].(bool); ok {
		return types.BoolValue(v)
	}
	return types.BoolNull()
}

func vccGrantRuleCreateTimeFromResponse(object map[string]interface{}, field string) types.String {
	switch v := object[field].(type) {
	case string:
		if v != "" {
			return types.StringValue(v)
		}
	case float64:
		if v != 0 {
			return types.StringValue(strconv.FormatInt(int64(v), 10))
		}
	case int64:
		if v != 0 {
			return types.StringValue(strconv.FormatInt(v, 10))
		}
	case json.Number:
		if v.String() != "" {
			return types.StringValue(v.String())
		}
	}
	return types.StringNull()
}

func vccGrantRuleState(object map[string]interface{}, id string, prior vccGrantRuleResourceModel, expectedRegion string) (vccGrantRuleResourceModel, error) {
	instanceId, grantRuleId, err := vccGrantRuleParseId(id)
	if err != nil {
		return vccGrantRuleResourceModel{}, err
	}
	responseGrantRuleId, ok := object["GrantRuleId"].(string)
	if !ok || responseGrantRuleId == "" {
		return vccGrantRuleResourceModel{}, fmt.Errorf("GetVccGrantRule response has no GrantRuleId for %s", id)
	}
	if responseGrantRuleId != grantRuleId {
		return vccGrantRuleResourceModel{}, fmt.Errorf("GetVccGrantRule returned GrantRuleId %q for grant rule %q", responseGrantRuleId, grantRuleId)
	}
	erId, err := vccGrantRuleRequiredWithFallback(object, "ErId", prior.ErId)
	if err != nil {
		return vccGrantRuleResourceModel{}, err
	}
	grantTenantId, err := vccGrantRuleRequiredWithFallback(object, "GrantTenantId", prior.GrantTenantId)
	if err != nil {
		return vccGrantRuleResourceModel{}, err
	}
	if responseInstanceId, ok := object["InstanceId"].(string); ok && responseInstanceId != "" && responseInstanceId != instanceId {
		return vccGrantRuleResourceModel{}, fmt.Errorf("GetVccGrantRule returned InstanceId %q for grant rule %q of instance %q", responseInstanceId, grantRuleId, instanceId)
	}
	regionId := expectedRegion
	if responseRegionId, ok := object["RegionId"].(string); ok && responseRegionId != "" {
		if expectedRegion != "" && responseRegionId != expectedRegion {
			return vccGrantRuleResourceModel{}, fmt.Errorf("GetVccGrantRule returned RegionId %q, expected %q", responseRegionId, expectedRegion)
		}
		regionId = responseRegionId
	}
	if regionId == "" {
		return vccGrantRuleResourceModel{}, fmt.Errorf("GetVccGrantRule response has no RegionId and no region is known for %s", id)
	}
	return vccGrantRuleResourceModel{
		Id:            types.StringValue(id),
		InstanceId:    types.StringValue(instanceId),
		InstanceName:  vccGrantRuleStringFromResponse(object, "InstanceName"),
		TenantId:      vccGrantRuleStringFromResponse(object, "TenantId"),
		ErId:          erId,
		GrantTenantId: grantTenantId,
		GrantRuleId:   types.StringValue(grantRuleId),
		Used:          vccGrantRuleBoolFromResponse(object, "Used"),
		Product:       vccGrantRuleStringFromResponse(object, "Product"),
		CreateTime:    vccGrantRuleCreateTimeFromResponse(object, "CreateTime"),
		RegionId:      types.StringValue(regionId),
	}, nil
}
