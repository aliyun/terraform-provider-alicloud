package rkvstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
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

const (
	parameterGroupTypeName = "alicloud_kvstore_parameter_group"
	// parameterGroupAPIService and parameterGroupAPIVersion identify the R-kvstore RPC
	// endpoint shared by the parameter group actions.
	parameterGroupAPIService = "R-kvstore"
	parameterGroupAPIVersion = "2015-01-01"
	// parameterGroupDefaultTimeout bounds Create and Update when the configuration carries
	// no timeouts block; a configured timeouts block overrides it.
	parameterGroupDefaultTimeout = 5 * time.Minute
	// parameterGroupReadTimeout bounds one Read / data source operation when the caller did
	// not resolve a shorter timeout.
	parameterGroupReadTimeout = 5 * time.Minute
	// parameterGroupDeleteTimeout bounds Delete; the resource schema exposes no Delete timeout.
	parameterGroupDeleteTimeout = 5 * time.Minute
	// parameterGroupReconcileTimeout is the bounded recovery budget for reconciling a create
	// whose outcome is unknown. It is derived from the lifecycle context after the create call
	// ends, so the lookup still runs when the create consumed the operation deadline.
	parameterGroupReconcileTimeout = 1 * time.Minute
	// parameterGroupVisibilityTimeout bounds the visibility wait when the create operation
	// deadline was already consumed before the new group could be confirmed visible (for
	// example after the create outcome was reconciled). It is derived from the lifecycle
	// context, so a cancelled parent still aborts the wait.
	parameterGroupVisibilityTimeout = 1 * time.Minute
	// parameterGroupPollInterval is the delay between DescribeParameterGroup polls while a
	// parameter group is becoming visible or converging.
	parameterGroupPollInterval = 3 * time.Second
)

// Per-operation retry policies. Reads are idempotent, Modify/Delete overwrite or delete the
// same state and may be retried on generic transient answers, while CreateParameterGroup has
// no idempotency token, so a retried 5xx or transport failure could create a duplicate group.
var (
	parameterGroupReadPolicy   = helper.DefaultReadPolicy()
	parameterGroupWritePolicy  = helper.DefaultWritePolicy()
	parameterGroupCreatePolicy = helper.NonIdempotentWritePolicy()
)

// errParameterGroupNotListedYet is the sentinel that keeps the create-reconciliation poll
// going while the group the service may have created is not visible in the list yet.
var errParameterGroupNotListedYet = errors.New("the parameter group is not listed yet")

var (
	_ resource.Resource                = &parameterGroupResource{}
	_ resource.ResourceWithImportState = &parameterGroupResource{}
)

func NewParameterGroupResource() resource.Resource {
	return &parameterGroupResource{}
}

type parameterGroupResource struct {
	fwadapt.ResourceBase
}

type parameterGroupResourceModel struct {
	Id                 types.String   `tfsdk:"id"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
	Category           types.String   `tfsdk:"category"`
	EngineType         types.String   `tfsdk:"engine_type"`
	EngineVersion      types.String   `tfsdk:"engine_version"`
	ParameterGroupName types.String   `tfsdk:"parameter_group_name"`
	ParameterGroupDesc types.String   `tfsdk:"parameter_group_desc"`
	Parameters         types.Map      `tfsdk:"parameters"`
	Created            types.String   `tfsdk:"created"`
	Modified           types.String   `tfsdk:"modified"`
}

func (r *parameterGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = parameterGroupTypeName
}

func (r *parameterGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a KVStore (Redis) parameter group resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the parameter group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"category": schema.StringAttribute{
				Required: true,
				Description: "The category of the parameter group. Valid values: `standard` (Redis open source edition) and `enterprise` (Tair enterprise edition). " +
					"The API reports the category back as an integer, which the provider maps onto these values. " +
					"ModifyParameterGroup accepts the category but does not move an existing group between categories, so changing this argument forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("standard", "enterprise"),
				},
			},
			"engine_type": schema.StringAttribute{
				Required: true,
				Description: "The engine type of the parameter group. Valid values: `redis` (Redis open source edition or Tair memory edition), " +
					"`tair_pena` (Tair persistent memory edition) and `tair_pdb` (Tair disk edition, ESSD/SSD).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("redis", "tair_pena", "tair_pdb"),
				},
			},
			"engine_version": schema.StringAttribute{
				Required: true,
				Description: "The engine version of the parameter group. Valid values: `5.0`, `6.0`, `7.0` for `redis` (and Tair memory edition); " +
					"`1.0` for `tair_pena`; `1.0` for `tair_pdb` ESSD and `2.0` for `tair_pdb` SSD.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("1.0", "2.0", "5.0", "6.0", "7.0"),
				},
			},
			"parameter_group_name": schema.StringAttribute{
				Required: true,
				Description: "The name of the parameter group. The name must be 8 to 64 characters in length, can contain only letters, digits and underscores (_), " +
					"and must start with a letter.",
			},
			"parameter_group_desc": schema.StringAttribute{
				Optional: true,
				Description: "The description of the parameter group. The description can be 0 to 200 characters in length. Removing it clears the description on the API side, " +
					"and an explicitly configured empty value behaves the same as removing it.",
			},
			"parameters": schema.MapAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The parameter names and values of the parameter group. The API receives them as one JSON document, and an update overwrites the previous parameter set. " +
					"The parameters available for each engine version are subject to the console.",
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the parameter group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"modified": schema.StringAttribute{
				Computed:    true,
				Description: "The most recent modification time of the parameter group.",
				// No UseStateForUnknown: ModifyParameterGroup bumps the timestamp, so the
				// planned state value can never survive an apply.
			},
		},
	}
}

func (r *parameterGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan parameterGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, parameterGroupDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	parameters, err := parameterGroupRequestParameters(plan.Parameters)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: encoding parameters", parameterGroupTypeName),
			err.Error(),
		)
		return
	}

	request := map[string]interface{}{
		"RegionId":           r.Meta().RegionId,
		"Category":           plan.Category.ValueString(),
		"EngineType":         plan.EngineType.ValueString(),
		"EngineVersion":      canonicalEngineVersion(plan.EngineVersion.ValueString()),
		"ParameterGroupName": plan.ParameterGroupName.ValueString(),
		"Parameters":         parameters,
	}
	if description := parameterGroupDescString(plan.ParameterGroupDesc); description != "" {
		request["ParameterGroupDesc"] = description
	}

	response, createErr := callParameterGroupAPI(opCtx, r.Meta(), parameterGroupCreatePolicy, time.Until(deadline), "CreateParameterGroup", request)
	var paramGroupId string
	if createErr == nil {
		paramGroupId, _ = response["ParamGroupId"].(string)
	}
	// The reconciliation path recovers the identity after the create call was considered
	// failed, so it cannot rely on the original operation budget for the visibility wait.
	recoveredCreate := false
	if paramGroupId == "" {
		if createErr != nil && !parameterGroupCreateOutcomeUncertain(createErr) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateParameterGroup", parameterGroupTypeName),
				errs.WrapErrorf(createErr, "Creating %s: calling CreateParameterGroup", parameterGroupTypeName).Error(),
			)
			return
		}
		// The service may have created the group even though its response was lost or
		// undecodable. Reconcile it by name instead of returning an error that leaves an
		// unmanaged orphan whose next apply would create a duplicate. The reconciliation
		// runs on its own bounded budget derived from the lifecycle context, so it can still
		// look the group up when the create call consumed the whole operation deadline.
		if ctx.Err() != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reconciling the CreateParameterGroup outcome", parameterGroupTypeName),
				fmt.Sprintf("%s; the operation context ended before the created parameter group could be reconciled, check DescribeParameterGroups for a group named %q and import it if it exists", parameterGroupCreateFailure(createErr, response), plan.ParameterGroupName.ValueString()),
			)
			return
		}
		reconciled, reconcileErr := reconcileCreatedParameterGroup(ctx, r.Meta(), &plan, parameterGroupReconcileTimeout)
		if reconcileErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reconciling the CreateParameterGroup outcome", parameterGroupTypeName),
				fmt.Sprintf("%s; reconciling by name failed: %s; check DescribeParameterGroups for a group named %q and import it if it exists", parameterGroupCreateFailure(createErr, response), reconcileErr, plan.ParameterGroupName.ValueString()),
			)
			return
		}
		if reconciled == nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateParameterGroup", parameterGroupTypeName),
				fmt.Sprintf("%s; no parameter group named %q was found while reconciling the create outcome", parameterGroupCreateFailure(createErr, response), plan.ParameterGroupName.ValueString()),
			)
			return
		}
		paramGroupId = parameterGroupString(reconciled, "ParamGroupId")
		if paramGroupId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reconciling the CreateParameterGroup outcome", parameterGroupTypeName),
				fmt.Sprintf("the reconciled parameter group named %q carries no ParamGroupId", plan.ParameterGroupName.ValueString()),
			)
			return
		}
		recoveredCreate = true
	}

	// Persist the allocated identity before the visibility wait: when the wait
	// fails, the created group stays managed by this state instead of becoming
	// an orphan that a retried create would duplicate.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(paramGroupId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A recovered create may have consumed the whole operation deadline (or the deadline
	// may have expired while polling); give the visibility confirmation its own bounded
	// budget derived from the lifecycle context so a recovered group is never failed by an
	// already-expired or nearly exhausted operation context.
	waitCtx := opCtx
	if recoveredCreate || opCtx.Err() != nil || time.Until(deadline) <= 0 {
		var cancelWait context.CancelFunc
		waitCtx, cancelWait = context.WithTimeout(ctx, parameterGroupVisibilityTimeout)
		defer cancelWait()
	}
	object, err := waitParameterGroupVisible(waitCtx, r.Meta(), paramGroupId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for DescribeParameterGroup to report the new parameter group", parameterGroupTypeName),
			errs.WrapErrorf(err, "Creating %s: waiting for the parameter group %s to become visible", parameterGroupTypeName, paramGroupId).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, parameterGroupState(object, &plan))...)
}

func (r *parameterGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state parameterGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, parameterGroupReadTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	object, err := describeParameterGroup(opCtx, r.Meta(), state.Id.ValueString(), time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeParameterGroup", parameterGroupTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeParameterGroup", parameterGroupTypeName).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, parameterGroupState(object, &state))...)
}

func (r *parameterGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state parameterGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, parameterGroupDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if !plan.Category.Equal(state.Category) ||
		!plan.Parameters.Equal(state.Parameters) ||
		!plan.ParameterGroupName.Equal(state.ParameterGroupName) ||
		!plan.ParameterGroupDesc.Equal(state.ParameterGroupDesc) {
		parameters, err := parameterGroupRequestParameters(plan.Parameters)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: encoding parameters", parameterGroupTypeName),
				err.Error(),
			)
			return
		}

		// Category and Parameters are required by ModifyParameterGroup, so the call
		// carries them from the plan even when only the name or description changed.
		// Category cannot change on an existing group (it forces a replacement), so the
		// planned value always equals the current one here.
		request := map[string]interface{}{
			"RegionId":           r.Meta().RegionId,
			"ParameterGroupId":   state.Id.ValueString(),
			"Category":           plan.Category.ValueString(),
			"Parameters":         parameters,
			"ParameterGroupName": plan.ParameterGroupName.ValueString(),
		}
		// A removed description is cleared by sending an empty value, matching the
		// other optional string arguments of this API family.
		request["ParameterGroupDesc"] = parameterGroupDescString(plan.ParameterGroupDesc)

		if _, err := callParameterGroupAPI(opCtx, r.Meta(), parameterGroupWritePolicy, time.Until(deadline), "ModifyParameterGroup", request); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ModifyParameterGroup", parameterGroupTypeName),
				errs.WrapErrorf(err, "Updating %s: calling ModifyParameterGroup", parameterGroupTypeName).Error(),
			)
			return
		}

		// Wait for the read-back to report every planned value before writing it to
		// state: writing a stale response would apply successfully while leaving a
		// permanent diff that triggers another update on every plan.
		object, err := waitParameterGroupConverged(opCtx, r.Meta(), state.Id.ValueString(), &plan)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for ModifyParameterGroup to converge", parameterGroupTypeName),
				errs.WrapErrorf(err, "Updating %s: waiting for the parameter group %s to reflect the modification", parameterGroupTypeName, state.Id.ValueString()).Error(),
			)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, parameterGroupState(object, &plan))...)
		return
	}

	object, err := describeParameterGroup(opCtx, r.Meta(), state.Id.ValueString(), time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeParameterGroup", parameterGroupTypeName),
			errs.WrapErrorf(err, "Reading %s: calling DescribeParameterGroup", parameterGroupTypeName).Error(),
		)
		return
	}
	if object == nil {
		// Removing the resource from state inside Update makes the framework fail with
		// "Missing Resource State After Update"; report an actionable error and let a
		// refresh remove/recreate the out-of-band deleted group instead.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: the parameter group %s no longer exists", parameterGroupTypeName, state.Id.ValueString()),
			"The parameter group was deleted outside Terraform. Run a refresh-only apply so the resource is removed and recreated on the next apply, or remove it from the configuration.",
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, parameterGroupState(object, &plan))...)
}

func (r *parameterGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state parameterGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, parameterGroupDeleteTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// DeleteParameterGroup addresses the group by ID alone; the region is only
	// used for endpoint resolution, so no RegionId is part of the request.
	_, err := callParameterGroupAPI(opCtx, r.Meta(), parameterGroupWritePolicy, time.Until(deadline), "DeleteParameterGroup", map[string]interface{}{
		"ParameterGroupId": state.Id.ValueString(),
	})
	if err != nil && !isParameterGroupNotExist(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteParameterGroup", parameterGroupTypeName),
			errs.WrapErrorf(err, "Deleting %s: calling DeleteParameterGroup", parameterGroupTypeName).Error(),
		)
		return
	}
}

func (r *parameterGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// callParameterGroupAPI runs one R-kvstore parameter group action through the shared
// context-aware retry executor. The HTTP round trip carries the lifecycle context and issues
// a single attempt, so helper.RetryWithPolicy is the only retry owner and cancelling the
// Terraform operation aborts the request instead of leaving it running in the background.
func callParameterGroupAPI(ctx context.Context, client *tfclient.AliyunClient, policy helper.RetryPolicy, timeout time.Duration, action string, request map[string]interface{}) (map[string]interface{}, error) {
	return helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPostWithContext(ctx, parameterGroupAPIService, parameterGroupAPIVersion, action, nil, request)
	})
}

// parameterGroupCreateOutcomeUncertain reports whether a failed CreateParameterGroup call
// cannot prove that the group was not created. An explicit rejection, a throttled refusal
// and a request that was never sent are definite failures; an unreadable response, a
// transport error, a timeout and a transient or 5xx answer leave the outcome unknown.
func parameterGroupCreateOutcomeUncertain(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, tfclient.ErrUnreadableResponse) {
		return true
	}
	if errors.Is(err, tfclient.ErrRpcRejectedResponse) || errors.Is(err, tfclient.ErrRpcRequestNotSent) {
		return false
	}
	if errors.Is(err, context.Canceled) {
		// A cancellation that lands while the request is in flight leaves the outcome unknown;
		// only RpcPostWithContext's pre-send ErrRpcRequestNotSent proves nothing was sent.
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx, helper.RetryClassCustom:
		return true
	}
	return false
}

// parameterGroupCreateFailure describes why a create produced no usable ParamGroupId.
func parameterGroupCreateFailure(err error, response map[string]interface{}) string {
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("the CreateParameterGroup response carried no ParamGroupId: %v", response)
}

// parameterGroupIdentityMatches reports whether a group in the list shares every creation
// identity field of the plan: name, engine type, engine version and category. Category is
// included because the API allows groups that share name, engine and version with a
// different category to coexist.
func parameterGroupIdentityMatches(object map[string]interface{}, plan *parameterGroupResourceModel) bool {
	if parameterGroupString(object, "ParameterGroupName") != plan.ParameterGroupName.ValueString() {
		return false
	}
	if parameterGroupString(object, "Engine") != plan.EngineType.ValueString() {
		return false
	}
	if !engineVersionsEqual(parameterGroupString(object, "EngineVersion"), plan.EngineVersion.ValueString()) {
		return false
	}
	return parameterGroupCategoryString(object["Category"]) == plan.Category.ValueString()
}

// reconcileCreatedParameterGroup looks up the parameter group a create with an unknown
// outcome may have created, matching on the identity fields sent by the create and on the
// planned mutable fields. The timeout is its own bounded recovery budget derived from the
// lifecycle context, so the lookup still runs after the create consumed the operation
// deadline. It polls because a freshly created group can take a moment to appear in the
// list, and returns nil when no group matching the plan exists.
func reconcileCreatedParameterGroup(ctx context.Context, client *tfclient.AliyunClient, plan *parameterGroupResourceModel, timeout time.Duration) (map[string]interface{}, error) {
	reconcileCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := reconcileCtx.Deadline()

	var found map[string]interface{}
	var conflictingIds []string
	policy := parameterGroupReadPolicy.WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errParameterGroupNotListedYet)
	})
	err := helper.Retry(reconcileCtx, time.Until(deadline), policy, func() error {
		if err := reconcileCtx.Err(); err != nil {
			return err
		}
		// The sentinel retry below is the single retry owner for this lookup: each attempt
		// issues one request instead of nesting a second RetryWithPolicy inside it.
		response, err := client.RpcPostWithContext(reconcileCtx, parameterGroupAPIService, parameterGroupAPIVersion, "DescribeParameterGroups", nil, map[string]interface{}{
			"RegionId": client.RegionId,
			"DbType":   plan.EngineType.ValueString(),
		})
		if err != nil {
			return err
		}
		objects, err := parameterGroupObjects(response)
		if err != nil {
			return err
		}
		matches := make([]map[string]interface{}, 0, 1)
		conflictingIds = nil
		for _, object := range objects {
			if !parameterGroupIdentityMatches(object, plan) {
				continue
			}
			paramGroupId := parameterGroupString(object, "ParamGroupId")
			if paramGroupId == "" {
				continue
			}
			// Identity alone cannot prove the group was created by this call: a group
			// sharing name, engine, version and category may pre-exist with another
			// description or parameter set. Adopt only a candidate whose full remote
			// state matches the plan, like the update convergence check does.
			detail, err := describeParameterGroup(reconcileCtx, client, paramGroupId, time.Until(deadline))
			if err != nil {
				return err
			}
			if detail == nil {
				continue
			}
			converged, err := parameterGroupMatchesPlan(detail, plan)
			if err != nil {
				return err
			}
			if !converged {
				conflictingIds = append(conflictingIds, paramGroupId)
				continue
			}
			matches = append(matches, detail)
		}
		switch len(matches) {
		case 0:
			return errParameterGroupNotListedYet
		case 1:
			found = matches[0]
			return nil
		default:
			candidateIds := make([]string, 0, len(matches))
			for _, object := range matches {
				candidateIds = append(candidateIds, parameterGroupString(object, "ParamGroupId"))
			}
			return fmt.Errorf(
				"found %d parameter groups matching name %q, engine %q, version %q and category %q while reconciling the create response: %v; import the created group by its candidate ID",
				len(matches), plan.ParameterGroupName.ValueString(), plan.EngineType.ValueString(), plan.EngineVersion.ValueString(), plan.Category.ValueString(), candidateIds,
			)
		}
	})
	if err != nil {
		if errors.Is(err, errParameterGroupNotListedYet) {
			if len(conflictingIds) > 0 {
				return nil, fmt.Errorf(
					"found parameter group(s) %v matching name %q, engine %q, version %q and category %q whose description or parameters differ from the plan; refusing to adopt them as the created group",
					conflictingIds, plan.ParameterGroupName.ValueString(), plan.EngineType.ValueString(), plan.EngineVersion.ValueString(), plan.Category.ValueString(),
				)
			}
			return nil, nil
		}
		return nil, err
	}
	return found, nil
}

// waitParameterGroupVisible polls DescribeParameterGroup until the parameter group reports
// itself, bounded by the operation deadline on ctx. CreateParameterGroup and
// DescribeParameterGroup are eventually consistent: a freshly created group can be
// reported as not found for a short while, so the create path polls instead of failing on
// the first not-found response.
func waitParameterGroupVisible(ctx context.Context, client *tfclient.AliyunClient, paramGroupId string) (map[string]interface{}, error) {
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf(
		[]string{"Missing"},
		[]string{"Visible"},
		time.Until(deadline),
		parameterGroupPollInterval,
		func() (interface{}, string, error) {
			object, err := describeParameterGroup(ctx, client, paramGroupId, time.Until(deadline))
			if err != nil {
				return nil, "", err
			}
			if object == nil {
				return nil, "Missing", nil
			}
			return object, "Visible", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

// waitParameterGroupConverged polls DescribeParameterGroup until every planned value is
// reported back, bounded by the operation deadline on ctx. A stale response is kept pending
// instead of being written to state.
func waitParameterGroupConverged(ctx context.Context, client *tfclient.AliyunClient, paramGroupId string, plan *parameterGroupResourceModel) (map[string]interface{}, error) {
	deadline, _ := ctx.Deadline()
	stateConf := helper.BuildStateConf(
		[]string{"Pending"},
		[]string{"Converged"},
		time.Until(deadline),
		parameterGroupPollInterval,
		func() (interface{}, string, error) {
			object, err := describeParameterGroup(ctx, client, paramGroupId, time.Until(deadline))
			if err != nil {
				return nil, "", err
			}
			if object == nil {
				return nil, "", fmt.Errorf("the parameter group %s disappeared while waiting for the modification to converge", paramGroupId)
			}
			converged, err := parameterGroupMatchesPlan(object, plan)
			if err != nil {
				return nil, "", err
			}
			if converged {
				return object, "Converged", nil
			}
			return object, "Pending", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	if object == nil {
		return nil, fmt.Errorf("the parameter group %s reported no state while waiting for the modification to converge", paramGroupId)
	}
	return object, nil
}

// describeParameterGroup queries DescribeParameterGroup and returns the ParameterGroup
// object of the response, or nil when the parameter group no longer exists.
func describeParameterGroup(ctx context.Context, client *tfclient.AliyunClient, paramGroupId string, timeout time.Duration) (map[string]interface{}, error) {
	response, err := callParameterGroupAPI(ctx, client, parameterGroupReadPolicy, timeout, "DescribeParameterGroup", map[string]interface{}{
		"RegionId":         client.RegionId,
		"ParameterGroupId": paramGroupId,
	})
	if err != nil {
		if isParameterGroupNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	raw, ok := response["ParameterGroup"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("the DescribeParameterGroup response carried no ParameterGroup object for %s", paramGroupId)
	}
	object, ok := raw.(map[string]interface{})
	if !ok || object == nil {
		return nil, fmt.Errorf("the DescribeParameterGroup ParameterGroup for %s is %T, want an object", paramGroupId, raw)
	}
	return object, nil
}

// parameterGroupObjects extracts the ParameterGroups array of a DescribeParameterGroups
// response. A missing or mistyped array or element is an error instead of a silently empty
// or truncated result.
func parameterGroupObjects(response map[string]interface{}) ([]map[string]interface{}, error) {
	if response == nil {
		return nil, fmt.Errorf("the DescribeParameterGroups response is empty")
	}
	raw, ok := response["ParameterGroups"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("the DescribeParameterGroups response carried no ParameterGroups array")
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("the DescribeParameterGroups ParameterGroups is %T, want an array", raw)
	}
	objects := make([]map[string]interface{}, 0, len(list))
	for i, v := range list {
		item, ok := v.(map[string]interface{})
		if !ok || item == nil {
			return nil, fmt.Errorf("the DescribeParameterGroups ParameterGroups[%d] is %T, want an object", i, v)
		}
		objects = append(objects, item)
	}
	return objects, nil
}

// parameterGroupMatchesPlan reports whether a DescribeParameterGroup object reports every
// value the plan asks for. A response without parameter details cannot confirm the
// parameters and stays not converged.
func parameterGroupMatchesPlan(object map[string]interface{}, plan *parameterGroupResourceModel) (bool, error) {
	if parameterGroupCategoryString(object["Category"]) != plan.Category.ValueString() {
		return false, nil
	}
	if parameterGroupString(object, "Engine") != plan.EngineType.ValueString() {
		return false, nil
	}
	if !engineVersionsEqual(parameterGroupString(object, "EngineVersion"), plan.EngineVersion.ValueString()) {
		return false, nil
	}
	if parameterGroupString(object, "ParameterGroupName") != plan.ParameterGroupName.ValueString() {
		return false, nil
	}
	if parameterGroupString(object, "ParameterGroupDesc") != parameterGroupDescString(plan.ParameterGroupDesc) {
		return false, nil
	}
	expected, err := parameterGroupParameterMap(plan.Parameters)
	if err != nil {
		return false, err
	}
	actual, ok := parameterGroupDetailsMap(object)
	if !ok {
		return false, nil
	}
	if len(actual) != len(expected) {
		return false, nil
	}
	for name, value := range expected {
		if actual[name] != value {
			return false, nil
		}
	}
	return true, nil
}

// parameterGroupEngineVersion maps the EngineVersion of a DescribeParameterGroup object
// onto the canonical request form, keeping an absent value null.
func parameterGroupEngineVersion(object map[string]interface{}) types.String {
	version := canonicalEngineVersion(parameterGroupString(object, "EngineVersion"))
	if version == "" {
		return types.StringNull()
	}
	return types.StringValue(version)
}

// parameterGroupState maps the ParameterGroup object of a DescribeParameterGroup
// response onto the resource model. The timeouts block is carried over from the
// prior plan or state.
func parameterGroupState(object map[string]interface{}, prior *parameterGroupResourceModel) parameterGroupResourceModel {
	// The values go through convert.Interface2String so a response that decodes
	// a scalar into another Go type still maps onto the string state instead of
	// silently turning a Required attribute null.
	str := func(key string) types.String {
		if v, ok := object[key]; ok && v != nil {
			if s := convert.Interface2String(v); s != "" {
				return types.StringValue(s)
			}
		}
		return types.StringNull()
	}
	m := parameterGroupResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
		})},
		Id:                 str("ParamGroupId"),
		Category:           types.StringValue(parameterGroupCategoryString(object["Category"])),
		EngineType:         str("Engine"),
		EngineVersion:      parameterGroupEngineVersion(object),
		ParameterGroupName: str("ParameterGroupName"),
		ParameterGroupDesc: parameterGroupDescState(object, prior),
		Created:            str("Created"),
		Modified:           str("Modified"),
		Parameters:         types.MapNull(types.StringType),
	}
	// The parameter map is rebuilt from ParamGroupsDetails. A response that
	// carries no details keeps the prior value instead of null, so a transiently
	// empty detail list does not drift the Required attribute to null.
	if details, ok := parameterGroupDetailsMap(object); ok {
		elements := make(map[string]attr.Value, len(details))
		for name, value := range details {
			elements[name] = types.StringValue(value)
		}
		if parameters, diags := types.MapValue(types.StringType, elements); !diags.HasError() {
			m.Parameters = parameters
		}
	} else if prior != nil && !prior.Parameters.IsNull() {
		m.Parameters = prior.Parameters
	}
	if prior != nil {
		m.Timeouts = prior.Timeouts
	}
	return m
}

// parameterGroupDetailsMap maps the ParamGroupsDetails array of a DescribeParameterGroup
// object onto a name/value map. The second result is false when the response carries no
// usable parameter detail list.
func parameterGroupDetailsMap(object map[string]interface{}) (map[string]string, bool) {
	rawDetails, ok := object["ParamGroupsDetails"].([]interface{})
	if !ok || len(rawDetails) == 0 {
		return nil, false
	}
	details := make(map[string]string, len(rawDetails))
	for _, v := range rawDetails {
		detail, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		name := parameterGroupString(detail, "ParamName")
		if name == "" {
			continue
		}
		details[name] = parameterGroupString(detail, "ParamValue")
	}
	if len(details) == 0 {
		return nil, false
	}
	return details, true
}

// parameterGroupParameterMap converts the parameters map of the plan or state onto a
// name/value map.
func parameterGroupParameterMap(parameters types.Map) (map[string]string, error) {
	elements := make(map[string]string, len(parameters.Elements()))
	for name, value := range parameters.Elements() {
		v, ok := value.(types.String)
		if !ok {
			return nil, fmt.Errorf("the value of parameter %q is not a string", name)
		}
		elements[name] = v.ValueString()
	}
	return elements, nil
}

// parameterGroupRequestParameters encodes the parameters map as the JSON text
// the Create and Modify APIs expect.
func parameterGroupRequestParameters(parameters types.Map) (string, error) {
	elements, err := parameterGroupParameterMap(parameters)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(elements)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// parameterGroupDescString normalizes a configured description onto the API string: an
// unset description is the empty string the API expects to clear it.
func parameterGroupDescString(description types.String) string {
	if description.IsNull() || description.IsUnknown() {
		return ""
	}
	return description.ValueString()
}

// parameterGroupDescState maps the API description onto the configured form while keeping
// an explicitly configured empty string distinct from an omitted (null) value, so both
// configurations round-trip through state without a permanent diff. A non-empty remote
// description is reported as-is so an out-of-band change still shows up as drift.
func parameterGroupDescState(object map[string]interface{}, prior *parameterGroupResourceModel) types.String {
	value := parameterGroupString(object, "ParameterGroupDesc")
	if value != "" {
		return types.StringValue(value)
	}
	if prior != nil && !prior.ParameterGroupDesc.IsNull() && !prior.ParameterGroupDesc.IsUnknown() && prior.ParameterGroupDesc.ValueString() == "" {
		return types.StringValue("")
	}
	return types.StringNull()
}

// parameterGroupCategoryString maps the integer category the APIs report back
// onto the string values the requests accept. The response body decodes
// numbers as float64 (or json.Number), so the raw value is compared through
// its canonical string form instead of a single concrete Go type.
func parameterGroupCategoryString(category interface{}) string {
	if category != nil && convert.Interface2String(category) == "1" {
		return "enterprise"
	}
	return "standard"
}

// parameterGroupString reads a string field of an API object, mapping a missing or nil
// value onto the empty string instead of convert.Interface2String's "<nil>".
func parameterGroupString(object map[string]interface{}, key string) string {
	if v, ok := object[key]; ok && v != nil {
		return convert.Interface2String(v)
	}
	return ""
}

// canonicalEngineVersion maps an API engine version onto the request form: the list API
// can report `5` where CreateParameterGroup and DescribeParameterGroup use `5.0`.
func canonicalEngineVersion(version string) string {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" {
		return ""
	}
	if !strings.Contains(trimmed, ".") {
		return trimmed + ".0"
	}
	return trimmed
}

// engineVersionsEqual compares engine versions across the response and configuration forms.
func engineVersionsEqual(left, right string) bool {
	return canonicalEngineVersion(left) == canonicalEngineVersion(right)
}

// isParameterGroupNotExist reports whether err is the parameter group not-found error.
// DescribeParameterGroup and DeleteParameterGroup answer a removed or unknown group with
// the ParamGroupsNotExist code (verified on the live API); unrelated not-found texts
// (region, endpoint) stay errors instead of being classified as a deleted group.
func isParameterGroupNotExist(err error) bool {
	if err == nil {
		return false
	}
	return errs.IsExpectedErrors(err, []string{"ParamGroupsNotExist"})
}
