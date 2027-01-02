package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	gatewayElasticPolicyTypeName = "alicloud_apig_gateway_elastic_policy"
	// gatewayElasticPolicyDefaultTimeout is the fallback for every operation
	// when the user leaves the corresponding timeouts block unset.
	gatewayElasticPolicyDefaultTimeout = 5 * time.Minute
	gatewayElasticPolicyPollInterval   = 5 * time.Second
)

var (
	_ resource.Resource                = &gatewayElasticPolicyResource{}
	_ resource.ResourceWithImportState = &gatewayElasticPolicyResource{}
)

func NewGatewayElasticPolicyResource() resource.Resource {
	return &gatewayElasticPolicyResource{}
}

type gatewayElasticPolicyResource struct {
	fwadapt.ResourceBase
}

type gatewayElasticPolicyResourceModel struct {
	Timeouts                  timeouts.Value `tfsdk:"timeouts"`
	Id                        types.String   `tfsdk:"id"`
	GatewayId                 types.String   `tfsdk:"gateway_id"`
	ElasticEnabled            types.Bool     `tfsdk:"elastic_enabled"`
	ElasticType               types.String   `tfsdk:"elastic_type"`
	TimePolicyList            types.List     `tfsdk:"time_policy_list"`
	MaxUnits                  types.Int64    `tfsdk:"max_units"`
	LoadWarningThreshold      types.Bool     `tfsdk:"load_warning_threshold"`
	EnableScaleTimePolicyList types.List     `tfsdk:"enable_scale_time_policy_list"`
	ElasticStrategyId         types.String   `tfsdk:"elastic_strategy_id"`
	DisableScaleTimePolicy    types.List     `tfsdk:"disable_scale_time_policy_list"`
}

var gatewayElasticTimePolicyAttrTypes = map[string]attr.Type{
	"units":      types.Int64Type,
	"start_time": types.StringType,
	"end_time":   types.StringType,
}

var gatewayElasticScaleTimePolicyAttrTypes = map[string]attr.Type{
	"start_time": types.StringType,
	"end_time":   types.StringType,
}

type gatewayElasticTimePolicyModel struct {
	Units     types.Int64  `tfsdk:"units"`
	StartTime types.String `tfsdk:"start_time"`
	EndTime   types.String `tfsdk:"end_time"`
}

type gatewayElasticScaleTimePolicyModel struct {
	StartTime types.String `tfsdk:"start_time"`
	EndTime   types.String `tfsdk:"end_time"`
}

func (r *gatewayElasticPolicyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = gatewayElasticPolicyTypeName
}

func (r *gatewayElasticPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides the elastic policy of an API Gateway (APIG) instance.",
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
				Description: "The ID of the elastic policy. The value is the gateway ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the gateway. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"elastic_enabled": schema.BoolAttribute{
				Required:    true,
				Description: "Whether the elastic policy is enabled. Setting it to `false` disables scaling; the other attributes are not validated by the server in that case.",
			},
			"elastic_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The elastic policy type, such as `CronHPA` or `AutoHPA`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"time_policy_list": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes},
				Description: "The scheduled scaling policies. Each element contains `units`, `start_time` and `end_time`.",
			},
			"max_units": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The maximum number of replicas. Required by the server when `elastic_type` is `AutoHPA`.",
			},
			"load_warning_threshold": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the AutoHPA load warning threshold is enabled.",
			},
			"enable_scale_time_policy_list": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes},
				Description: "The time windows in which AutoHPA is allowed to scale out. Each element contains `start_time` and `end_time`.",
			},
			"elastic_strategy_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the elastic strategy, returned by the server.",
			},
			"disable_scale_time_policy_list": schema.ListAttribute{
				Computed:    true,
				ElementType: types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes},
				Description: "The time windows in which AutoHPA is not allowed to scale out. This attribute is returned by the `GetGatewayElasticPolicy` API only and is not managed by this resource.",
			},
		},
	}
}

func (r *gatewayElasticPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gatewayElasticPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, gatewayElasticPolicyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	gatewayId := plan.GatewayId.ValueString()
	body, diags := gatewayElasticPolicyRequest(ctx, plan, nil)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.updateGatewayElasticPolicy(opCtx, gatewayId, body, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling UpdateGatewayElasticPolicy", gatewayElasticPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	data, err := gatewayElasticPolicyWaitMatched(opCtx, r.elasticPolicyFetch(gatewayId), &plan, deadline, gatewayElasticPolicyPollInterval)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(gatewayId))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the policy to converge", gatewayElasticPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, modelDiags := gatewayElasticPolicyModelFromData(gatewayId, data, &plan)
	resp.Diagnostics.Append(modelDiags...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(gatewayId))...)
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayElasticPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gatewayElasticPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	gatewayId := state.Id.ValueString()
	if gatewayId == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, gatewayElasticPolicyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(operationTimeout)

	data, err := r.describeGatewayElasticPolicy(ctx, gatewayId, deadline)
	if err != nil {
		if gatewayElasticPolicyIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetGatewayElasticPolicy", gatewayElasticPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	model, diags := gatewayElasticPolicyModelFromData(gatewayId, data, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayElasticPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan gatewayElasticPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state gatewayElasticPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, gatewayElasticPolicyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	gatewayId := plan.GatewayId.ValueString()
	body, diags := gatewayElasticPolicyRequest(ctx, plan, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	stateBody, stateDiags := gatewayElasticPolicyRequest(ctx, state, &state)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !reflect.DeepEqual(body, stateBody) {
		if err := r.updateGatewayElasticPolicy(opCtx, gatewayId, body, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateGatewayElasticPolicy", gatewayElasticPolicyTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	data, err := gatewayElasticPolicyWaitMatched(opCtx, r.elasticPolicyFetch(gatewayId), &plan, deadline, gatewayElasticPolicyPollInterval)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for the policy to converge", gatewayElasticPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	mergedPrior := gatewayElasticPolicyMergePrior(plan, state)
	model, modelDiags := gatewayElasticPolicyModelFromData(gatewayId, data, &mergedPrior)
	resp.Diagnostics.Append(modelDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayElasticPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gatewayElasticPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	gatewayId := state.Id.ValueString()

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, gatewayElasticPolicyDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	body := map[string]interface{}{
		"elasticPolicy": map[string]interface{}{
			"elasticEnabled": false,
		},
	}
	if err := r.updateGatewayElasticPolicy(opCtx, gatewayId, body, deadline); err != nil {
		if gatewayElasticPolicyIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling UpdateGatewayElasticPolicy", gatewayElasticPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	fetch := r.elasticPolicyFetch(gatewayId)
	stateConf := helper.BuildStateConf([]string{"true"}, []string{"false"}, time.Until(deadline), gatewayElasticPolicyPollInterval, func() (interface{}, string, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, "", ctxErr
		}
		data, err := fetch(opCtx, deadline)
		if err != nil {
			if gatewayElasticPolicyIsNotFound(err) {
				return map[string]interface{}{}, "false", nil
			}
			return nil, "", err
		}
		state, err := gatewayElasticPolicyEnabledState(data)
		if err != nil {
			return nil, "", err
		}
		return data, state, nil
	})
	stateConf.NotFoundChecks = 1 << 30
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		if gatewayElasticPolicyIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the elastic policy to be disabled", gatewayElasticPolicyTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, gatewayElasticPolicyAction(gatewayId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *gatewayElasticPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), types.StringValue(req.ID))...)
}

// gatewayElasticPolicyWaitMatched polls GetGatewayElasticPolicy until the
// policy reports the planned enabled state and every planned writable field,
// so a stale or partially applied read is never written back as state. The
// matched read is returned to the caller instead of being fetched again.
func gatewayElasticPolicyWaitMatched(ctx context.Context, fetch func(context.Context, time.Time) (map[string]interface{}, error), plan *gatewayElasticPolicyResourceModel, deadline time.Time, interval time.Duration) (map[string]interface{}, error) {
	check := func() (map[string]interface{}, bool, error) {
		data, err := fetch(ctx, deadline)
		if err != nil {
			return nil, false, err
		}
		matched, err := gatewayElasticPolicyObjectMatchesPlan(ctx, data, plan)
		if err != nil {
			return nil, false, err
		}
		return data, matched, nil
	}

	if data, matched, err := check(); err != nil {
		return nil, err
	} else if matched {
		return data, nil
	}

	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"matched"}, time.Until(deadline), interval, func() (interface{}, string, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, "", ctxErr
		}
		data, matched, err := check()
		if err != nil {
			return nil, "", err
		}
		if matched {
			return data, "matched", nil
		}
		return data, "pending", nil
	})
	// A temporary read that does not carry the planned fields yet is a pending
	// convergence, not a disappeared resource; the operation deadline is the
	// only bound.
	stateConf.NotFoundChecks = 1 << 30
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	data, ok := raw.(map[string]interface{})
	if !ok || data == nil {
		return nil, fmt.Errorf("the elastic policy of gateway %s did not converge", plan.GatewayId.ValueString())
	}
	return data, nil
}

func (r *gatewayElasticPolicyResource) elasticPolicyFetch(gatewayId string) func(context.Context, time.Time) (map[string]interface{}, error) {
	return func(ctx context.Context, deadline time.Time) (map[string]interface{}, error) {
		return r.describeGatewayElasticPolicy(ctx, gatewayId, deadline)
	}
}

func (r *gatewayElasticPolicyResource) describeGatewayElasticPolicy(ctx context.Context, gatewayId string, deadline time.Time) (map[string]interface{}, error) {
	action := gatewayElasticPolicyAction(gatewayId)
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if gatewayElasticPolicyIsNotFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Gateway", gatewayId), errs.NotFoundMsg, err)
		}
		return nil, err
	}
	if err := gatewayElasticPolicyResponseError(response); err != nil {
		if gatewayElasticPolicyIsNotFound(err) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("Gateway", gatewayId), errs.NotFoundMsg, err)
		}
		return nil, err
	}
	rawData, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayId, "$.data", response)
	}
	// GetGatewayElasticPolicy answers data: null (or an empty object) when the
	// gateway has no elastic policy, which is the disabled state.
	if rawData == nil {
		return map[string]interface{}{}, nil
	}
	data, ok := rawData.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("the GetGatewayElasticPolicy response of gateway %s carried a malformed data object (%T)", gatewayId, rawData)
	}
	return data, nil
}

func (r *gatewayElasticPolicyResource) updateGatewayElasticPolicy(ctx context.Context, gatewayId string, body map[string]interface{}, deadline time.Time) error {
	action := gatewayElasticPolicyAction(gatewayId)
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		return err
	}
	return gatewayElasticPolicyResponseError(response)
}

// gatewayElasticPolicyObjectMatchesPlan reports whether a GetGatewayElasticPolicy
// object carries the planned enabled state and every planned writable field.
// Members that are unset or unknown in the plan are skipped, so a partial plan
// can never assert a value the server was asked to keep.
func gatewayElasticPolicyObjectMatchesPlan(ctx context.Context, data map[string]interface{}, plan *gatewayElasticPolicyResourceModel) (bool, error) {
	enabled, err := gatewayElasticPolicyEnabledValue(data)
	if err != nil {
		return false, err
	}
	if enabled != plan.ElasticEnabled.ValueBool() {
		return false, nil
	}
	if !enabled {
		return true, nil
	}
	policy, err := gatewayElasticPolicyObject(data)
	if err != nil {
		return false, err
	}
	if policy == nil {
		return false, nil
	}
	if !plan.ElasticType.IsNull() && !plan.ElasticType.IsUnknown() {
		actualType := gatewayElasticPolicyString(policy["elasticType"])
		if actualType.IsNull() {
			actualType = gatewayElasticPolicyString(data["elasticType"])
		}
		if actualType.IsNull() || actualType.ValueString() != plan.ElasticType.ValueString() {
			return false, nil
		}
	}
	if !plan.MaxUnits.IsNull() && !plan.MaxUnits.IsUnknown() {
		if gatewayElasticPolicyInt64(policy["maxUnits"]) != plan.MaxUnits.ValueInt64() {
			return false, nil
		}
	}
	if !plan.LoadWarningThreshold.IsNull() && !plan.LoadWarningThreshold.IsUnknown() {
		actualThreshold, hasThreshold := gatewayElasticPolicyBoolValue(policy["loadWarningThreshold"])
		if !hasThreshold || actualThreshold != plan.LoadWarningThreshold.ValueBool() {
			return false, nil
		}
	}
	if !plan.TimePolicyList.IsNull() && !plan.TimePolicyList.IsUnknown() {
		if !gatewayElasticPolicyTimePolicyMatches(ctx, policy["timePolicyList"], plan.TimePolicyList) {
			return false, nil
		}
	}
	if !plan.EnableScaleTimePolicyList.IsNull() && !plan.EnableScaleTimePolicyList.IsUnknown() {
		if !gatewayElasticPolicyScaleTimePolicyMatches(ctx, policy["enableScaleTimePolicyList"], plan.EnableScaleTimePolicyList) {
			return false, nil
		}
	}
	return true, nil
}

func gatewayElasticPolicyTimePolicyMatches(ctx context.Context, raw interface{}, planned types.List) bool {
	plannedKeys := make(map[string]struct{}, len(planned.Elements()))
	for _, element := range planned.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			return false
		}
		attributes := object.Attributes()
		units, _ := attributes["units"].(types.Int64)
		startTime, _ := attributes["start_time"].(types.String)
		endTime, _ := attributes["end_time"].(types.String)
		plannedKeys[fmt.Sprintf("%d|%s|%s", units.ValueInt64(), startTime.ValueString(), endTime.ValueString())] = struct{}{}
	}
	actualKeys := make(map[string]struct{})
	if items, ok := raw.([]interface{}); ok {
		for _, rawItem := range items {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				continue
			}
			actualKeys[fmt.Sprintf("%d|%s|%s", gatewayElasticPolicyInt64(item["units"]), gatewayElasticPolicyRawString(item["startTime"]), gatewayElasticPolicyRawString(item["endTime"]))] = struct{}{}
		}
	}
	return gatewayElasticPolicyKeySetsEqual(plannedKeys, actualKeys)
}

func gatewayElasticPolicyScaleTimePolicyMatches(ctx context.Context, raw interface{}, planned types.List) bool {
	plannedKeys := make(map[string]struct{}, len(planned.Elements()))
	for _, element := range planned.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			return false
		}
		attributes := object.Attributes()
		startTime, _ := attributes["start_time"].(types.String)
		endTime, _ := attributes["end_time"].(types.String)
		plannedKeys[fmt.Sprintf("%s|%s", startTime.ValueString(), endTime.ValueString())] = struct{}{}
	}
	actualKeys := make(map[string]struct{})
	if items, ok := raw.([]interface{}); ok {
		for _, rawItem := range items {
			item, ok := rawItem.(map[string]interface{})
			if !ok {
				continue
			}
			actualKeys[fmt.Sprintf("%s|%s", gatewayElasticPolicyRawString(item["startTime"]), gatewayElasticPolicyRawString(item["endTime"]))] = struct{}{}
		}
	}
	return gatewayElasticPolicyKeySetsEqual(plannedKeys, actualKeys)
}

func gatewayElasticPolicyKeySetsEqual(left, right map[string]struct{}) bool {
	if len(left) != len(right) {
		return false
	}
	for key := range left {
		if _, ok := right[key]; !ok {
			return false
		}
	}
	return true
}

func gatewayElasticPolicyRawString(value interface{}) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

// gatewayElasticPolicyPreferPriorTimeList keeps the planned element order when
// the server returns the same set in another order, so an apply never reports
// an inconsistent list result for a reordered but semantically equal value.
func gatewayElasticPolicyPreferPriorTimeList(server, prior types.List) types.List {
	if server.IsNull() || prior.IsNull() || prior.IsUnknown() || len(server.Elements()) != len(prior.Elements()) {
		return server
	}
	if gatewayElasticPolicyKeySetsEqual(gatewayElasticPolicyTimeListKeys(server), gatewayElasticPolicyTimeListKeys(prior)) {
		return prior
	}
	return server
}

func gatewayElasticPolicyPreferPriorScaleList(server, prior types.List) types.List {
	if server.IsNull() || prior.IsNull() || prior.IsUnknown() || len(server.Elements()) != len(prior.Elements()) {
		return server
	}
	if gatewayElasticPolicyKeySetsEqual(gatewayElasticPolicyScaleListKeys(server), gatewayElasticPolicyScaleListKeys(prior)) {
		return prior
	}
	return server
}

func gatewayElasticPolicyTimeListKeys(list types.List) map[string]struct{} {
	keys := make(map[string]struct{}, len(list.Elements()))
	for _, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		attributes := object.Attributes()
		units, _ := attributes["units"].(types.Int64)
		startTime, _ := attributes["start_time"].(types.String)
		endTime, _ := attributes["end_time"].(types.String)
		keys[fmt.Sprintf("%d|%s|%s", units.ValueInt64(), startTime.ValueString(), endTime.ValueString())] = struct{}{}
	}
	return keys
}

func gatewayElasticPolicyScaleListKeys(list types.List) map[string]struct{} {
	keys := make(map[string]struct{}, len(list.Elements()))
	for _, element := range list.Elements() {
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		attributes := object.Attributes()
		startTime, _ := attributes["start_time"].(types.String)
		endTime, _ := attributes["end_time"].(types.String)
		keys[fmt.Sprintf("%s|%s", startTime.ValueString(), endTime.ValueString())] = struct{}{}
	}
	return keys
}

func gatewayElasticPolicyMergePrior(plan, state gatewayElasticPolicyResourceModel) gatewayElasticPolicyResourceModel {
	merged := plan
	if merged.ElasticType.IsNull() || merged.ElasticType.IsUnknown() {
		merged.ElasticType = state.ElasticType
	}
	if merged.MaxUnits.IsNull() || merged.MaxUnits.IsUnknown() {
		merged.MaxUnits = state.MaxUnits
	}
	if merged.LoadWarningThreshold.IsNull() || merged.LoadWarningThreshold.IsUnknown() {
		merged.LoadWarningThreshold = state.LoadWarningThreshold
	}
	if merged.TimePolicyList.IsNull() || merged.TimePolicyList.IsUnknown() {
		merged.TimePolicyList = state.TimePolicyList
	}
	if merged.EnableScaleTimePolicyList.IsNull() || merged.EnableScaleTimePolicyList.IsUnknown() {
		merged.EnableScaleTimePolicyList = state.EnableScaleTimePolicyList
	}
	if merged.DisableScaleTimePolicy.IsNull() || merged.DisableScaleTimePolicy.IsUnknown() {
		merged.DisableScaleTimePolicy = state.DisableScaleTimePolicy
	}
	return merged
}

func gatewayElasticPolicyModelFromData(gatewayId string, data map[string]interface{}, prior *gatewayElasticPolicyResourceModel) (gatewayElasticPolicyResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	enabled, err := gatewayElasticPolicyEnabledValue(data)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: parsing the policy", gatewayElasticPolicyTypeName),
			fmt.Sprintf("The GetGatewayElasticPolicy response of gateway %s is invalid: %v", gatewayId, err),
		)
		return gatewayElasticPolicyResourceModel{}, diags
	}
	policy, err := gatewayElasticPolicyObject(data)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: parsing the policy", gatewayElasticPolicyTypeName),
			fmt.Sprintf("The GetGatewayElasticPolicy response of gateway %s is invalid: %v", gatewayId, err),
		)
		return gatewayElasticPolicyResourceModel{}, diags
	}

	model := gatewayElasticPolicyResourceModel{
		Id:                types.StringValue(gatewayId),
		GatewayId:         types.StringValue(gatewayId),
		ElasticEnabled:    types.BoolValue(enabled),
		ElasticStrategyId: gatewayElasticPolicyString(data["elasticStrategyId"]),
	}

	if !enabled {
		// The server does not validate or echo the policy fields of a disabled
		// policy, so the configured values stay in state instead of being reset.
		model.ElasticType = gatewayElasticPolicyKnownString(prior.ElasticType)
		model.MaxUnits = gatewayElasticPolicyKnownInt64(prior.MaxUnits)
		model.LoadWarningThreshold = gatewayElasticPolicyKnownBool(prior.LoadWarningThreshold)
		model.TimePolicyList = gatewayElasticPolicyKnownList(prior.TimePolicyList, gatewayElasticTimePolicyObjectType())
		model.EnableScaleTimePolicyList = gatewayElasticPolicyKnownList(prior.EnableScaleTimePolicyList, gatewayElasticScaleTimePolicyObjectType())
		disableScaleTimePolicyList, d := gatewayElasticPolicyScaleTimePolicyList(policy["disableScaleTimePolicyList"])
		diags.Append(d...)
		model.DisableScaleTimePolicy = gatewayElasticPolicyPreserveEmptyList(disableScaleTimePolicyList, prior.DisableScaleTimePolicy, gatewayElasticScaleTimePolicyObjectType())
		return model, diags
	}

	model.ElasticType = gatewayElasticPolicyString(policy["elasticType"])
	if model.ElasticType.IsNull() {
		model.ElasticType = gatewayElasticPolicyString(data["elasticType"])
	}
	maxUnits := gatewayElasticPolicyInt64(policy["maxUnits"])
	if maxUnits == 0 && (prior.MaxUnits.IsNull() || prior.MaxUnits.IsUnknown()) {
		model.MaxUnits = types.Int64Null()
	} else {
		model.MaxUnits = types.Int64Value(maxUnits)
	}
	loadWarningThreshold, hasLoadWarningThreshold := gatewayElasticPolicyBoolValue(policy["loadWarningThreshold"])
	if hasLoadWarningThreshold {
		model.LoadWarningThreshold = types.BoolValue(loadWarningThreshold)
	} else {
		model.LoadWarningThreshold = types.BoolNull()
	}
	timePolicyList, d := gatewayElasticPolicyTimePolicyList(policy["timePolicyList"])
	diags.Append(d...)
	model.TimePolicyList = gatewayElasticPolicyPreferPriorTimeList(gatewayElasticPolicyPreserveEmptyList(timePolicyList, prior.TimePolicyList, gatewayElasticTimePolicyObjectType()), prior.TimePolicyList)
	enableScaleTimePolicyList, d := gatewayElasticPolicyScaleTimePolicyList(policy["enableScaleTimePolicyList"])
	diags.Append(d...)
	model.EnableScaleTimePolicyList = gatewayElasticPolicyPreferPriorScaleList(gatewayElasticPolicyPreserveEmptyList(enableScaleTimePolicyList, prior.EnableScaleTimePolicyList, gatewayElasticScaleTimePolicyObjectType()), prior.EnableScaleTimePolicyList)
	disableScaleTimePolicyList, d := gatewayElasticPolicyScaleTimePolicyList(policy["disableScaleTimePolicyList"])
	diags.Append(d...)
	model.DisableScaleTimePolicy = gatewayElasticPolicyPreserveEmptyList(disableScaleTimePolicyList, prior.DisableScaleTimePolicy, gatewayElasticScaleTimePolicyObjectType())

	return model, diags
}

func gatewayElasticTimePolicyObjectType() attr.Type {
	return types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}
}

func gatewayElasticScaleTimePolicyObjectType() attr.Type {
	return types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}
}

func gatewayElasticPolicyKnownString(value types.String) types.String {
	if value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

func gatewayElasticPolicyKnownInt64(value types.Int64) types.Int64 {
	if value.IsUnknown() {
		return types.Int64Null()
	}
	return value
}

func gatewayElasticPolicyKnownBool(value types.Bool) types.Bool {
	if value.IsUnknown() {
		return types.BoolNull()
	}
	return value
}

func gatewayElasticPolicyKnownList(value types.List, elementType attr.Type) types.List {
	if value.IsUnknown() {
		return types.ListNull(elementType)
	}
	return value
}

func gatewayElasticPolicyPreserveEmptyList(value types.List, prior types.List, elementType attr.Type) types.List {
	if !value.IsNull() {
		return value
	}
	if prior.IsNull() || prior.IsUnknown() || len(prior.Elements()) > 0 {
		return value
	}
	return types.ListValueMust(elementType, []attr.Value{})
}

func gatewayElasticPolicyRequest(ctx context.Context, plan gatewayElasticPolicyResourceModel, state *gatewayElasticPolicyResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	policy := map[string]interface{}{
		"elasticEnabled": plan.ElasticEnabled.ValueBool(),
	}

	elasticType := plan.ElasticType
	if (elasticType.IsNull() || elasticType.IsUnknown()) && state != nil {
		elasticType = state.ElasticType
	}
	if !elasticType.IsNull() && !elasticType.IsUnknown() {
		policy["elasticType"] = elasticType.ValueString()
	}
	maxUnits := plan.MaxUnits
	if (maxUnits.IsNull() || maxUnits.IsUnknown()) && state != nil {
		maxUnits = state.MaxUnits
	}
	if !maxUnits.IsNull() && !maxUnits.IsUnknown() {
		policy["maxUnits"] = maxUnits.ValueInt64()
	}
	loadWarningThreshold := plan.LoadWarningThreshold
	if (loadWarningThreshold.IsNull() || loadWarningThreshold.IsUnknown()) && state != nil {
		loadWarningThreshold = state.LoadWarningThreshold
	}
	if !loadWarningThreshold.IsNull() && !loadWarningThreshold.IsUnknown() {
		policy["loadWarningThreshold"] = loadWarningThreshold.ValueBool()
	}

	timePolicyList := plan.TimePolicyList
	if (timePolicyList.IsNull() || timePolicyList.IsUnknown()) && state != nil {
		timePolicyList = state.TimePolicyList
	}
	if !timePolicyList.IsNull() && !timePolicyList.IsUnknown() {
		var items []gatewayElasticTimePolicyModel
		diags.Append(timePolicyList.ElementsAs(ctx, &items, false)...)
		if diags.HasError() {
			return nil, diags
		}
		values := make([]map[string]interface{}, 0, len(items))
		for _, item := range items {
			values = append(values, map[string]interface{}{
				"units":     item.Units.ValueInt64(),
				"startTime": item.StartTime.ValueString(),
				"endTime":   item.EndTime.ValueString(),
			})
		}
		policy["timePolicyList"] = values
	}

	enableScaleTimePolicyList := plan.EnableScaleTimePolicyList
	if (enableScaleTimePolicyList.IsNull() || enableScaleTimePolicyList.IsUnknown()) && state != nil {
		enableScaleTimePolicyList = state.EnableScaleTimePolicyList
	}
	if !enableScaleTimePolicyList.IsNull() && !enableScaleTimePolicyList.IsUnknown() {
		var items []gatewayElasticScaleTimePolicyModel
		diags.Append(enableScaleTimePolicyList.ElementsAs(ctx, &items, false)...)
		if diags.HasError() {
			return nil, diags
		}
		values := make([]map[string]interface{}, 0, len(items))
		for _, item := range items {
			values = append(values, map[string]interface{}{
				"startTime": item.StartTime.ValueString(),
				"endTime":   item.EndTime.ValueString(),
			})
		}
		policy["enableScaleTimePolicyList"] = values
	}

	return map[string]interface{}{"elasticPolicy": policy}, diags
}

func gatewayElasticPolicyEnabledState(data map[string]interface{}) (string, error) {
	enabled, err := gatewayElasticPolicyEnabledValue(data)
	if err != nil {
		return "", err
	}
	if enabled {
		return "true", nil
	}
	return "false", nil
}

func gatewayElasticPolicyEnabledValue(data map[string]interface{}) (bool, error) {
	policy, err := gatewayElasticPolicyObject(data)
	if err != nil {
		return false, err
	}
	if policy == nil {
		return false, nil
	}
	enabled, ok := gatewayElasticPolicyBoolValue(policy["elasticEnabled"])
	if !ok {
		return false, fmt.Errorf("elasticPolicy.elasticEnabled is missing or not a boolean")
	}
	return enabled, nil
}

func gatewayElasticPolicyObject(data map[string]interface{}) (map[string]interface{}, error) {
	rawPolicy, exists := data["elasticPolicy"]
	if !exists || rawPolicy == nil {
		return nil, nil
	}
	policy, ok := rawPolicy.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("elasticPolicy is %T, not an object", rawPolicy)
	}
	return policy, nil
}

func gatewayElasticPolicyResponseError(response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	code := operationResponseCode(response)
	if code == "" || operationIsSuccessCode(code) {
		return nil
	}
	message := ""
	if value, ok := response["message"].(string); ok && value != "" {
		message = value
	} else if value, ok := response["Message"].(string); ok {
		message = value
	}
	return &tea.SDKError{
		StatusCode: tea.Int(http.StatusOK),
		Code:       tea.String(code),
		Message:    tea.String(message),
	}
}

func gatewayElasticPolicyAction(gatewayId string) string {
	return fmt.Sprintf("/v1/gateways/%s/elastic-policy", gatewayId)
}

func gatewayElasticPolicyString(value interface{}) types.String {
	if value == nil {
		return types.StringNull()
	}
	if v, ok := value.(string); ok {
		if v == "" {
			return types.StringNull()
		}
		return types.StringValue(v)
	}
	return types.StringValue(fmt.Sprint(value))
}

func gatewayElasticPolicyBoolValue(value interface{}) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case string:
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return false, false
		}
		return parsed, true
	}
	return false, false
}

func gatewayElasticPolicyInt64(value interface{}) int64 {
	switch v := value.(type) {
	case json.Number:
		parsed, err := v.Int64()
		if err == nil {
			return parsed
		}
	case float64:
		return int64(v)
	case int:
		return int64(v)
	case int64:
		return v
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return parsed
		}
	}
	return 0
}

func gatewayElasticPolicyTimePolicyList(value interface{}) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	items, ok := value.([]interface{})
	if !ok || len(items) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}), diags
	}
	values := make([]attr.Value, 0, len(items))
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		values = append(values, types.ObjectValueMust(gatewayElasticTimePolicyAttrTypes, map[string]attr.Value{
			"units":      types.Int64Value(gatewayElasticPolicyInt64(item["units"])),
			"start_time": gatewayElasticPolicyString(item["startTime"]),
			"end_time":   gatewayElasticPolicyString(item["endTime"]),
		}))
	}
	if len(values) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}), diags
	}
	list, d := types.ListValue(types.ObjectType{AttrTypes: gatewayElasticTimePolicyAttrTypes}, values)
	diags.Append(d...)
	return list, diags
}

func gatewayElasticPolicyScaleTimePolicyList(value interface{}) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	items, ok := value.([]interface{})
	if !ok || len(items) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}), diags
	}
	values := make([]attr.Value, 0, len(items))
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]interface{})
		if !ok {
			continue
		}
		values = append(values, types.ObjectValueMust(gatewayElasticScaleTimePolicyAttrTypes, map[string]attr.Value{
			"start_time": gatewayElasticPolicyString(item["startTime"]),
			"end_time":   gatewayElasticPolicyString(item["endTime"]),
		}))
	}
	if len(values) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}), diags
	}
	list, d := types.ListValue(types.ObjectType{AttrTypes: gatewayElasticScaleTimePolicyAttrTypes}, values)
	diags.Append(d...)
	return list, diags
}

var gatewayElasticPolicyNotFoundCodes = []string{
	"NotFound.GatewayNotFound",
	"Conflict.GatewayIsDeleted",
}

// gatewayElasticPolicyIsNotFound matches only the exact structured gateway
// absence codes or a plain HTTP 404. A 409 Conflict, a 400 NotFound and a 403
// whose message merely mentions NotFound stay real errors.
func gatewayElasticPolicyIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if complexErr, ok := err.(*errs.ComplexError); ok {
		if complexErr.Err != nil && strings.HasPrefix(complexErr.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return gatewayElasticPolicyIsNotFound(complexErr.Cause)
	}
	if teaErr, ok := err.(*tea.SDKError); ok {
		code := tea.StringValue(teaErr.Code)
		for _, expected := range gatewayElasticPolicyNotFoundCodes {
			if code == expected {
				return true
			}
		}
		return tea.IntValue(teaErr.StatusCode) == http.StatusNotFound
	}
	return operationHTTPStatus(err) == http.StatusNotFound
}
