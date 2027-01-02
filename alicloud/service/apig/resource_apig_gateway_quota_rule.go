package apig

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	gatewayQuotaRuleTypeName = "alicloud_apig_gateway_quota_rule"
	// gatewayQuotaRuleDefaultTimeout is the fallback for every operation when
	// the user leaves the corresponding timeouts block unset.
	gatewayQuotaRuleDefaultTimeout      = 5 * time.Minute
	gatewayQuotaRuleSubjectPageSize     = 100
	gatewayQuotaRulePeriodMultiplierMax = 106751
)

var (
	_ resource.Resource                = &gatewayQuotaRuleResource{}
	_ resource.ResourceWithImportState = &gatewayQuotaRuleResource{}
	_ resource.ResourceWithModifyPlan  = &gatewayQuotaRuleResource{}
)

func NewGatewayQuotaRuleResource() resource.Resource {
	return &gatewayQuotaRuleResource{}
}

type gatewayQuotaRuleResource struct {
	fwadapt.ResourceBase
}

type gatewayQuotaRuleResourceModel struct {
	Timeouts          timeouts.Value `tfsdk:"timeouts"`
	Id                types.String   `tfsdk:"id"`
	GatewayId         types.String   `tfsdk:"gateway_id"`
	RuleId            types.String   `tfsdk:"rule_id"`
	RuleName          types.String   `tfsdk:"rule_name"`
	QuotaDimension    types.String   `tfsdk:"quota_dimension"`
	QuotaLimit        types.Int64    `tfsdk:"quota_limit"`
	WindowAlignment   types.String   `tfsdk:"window_alignment"`
	PeriodType        types.String   `tfsdk:"period_type"`
	PeriodMultiplier  types.Int64    `tfsdk:"period_multiplier"`
	Timezone          types.String   `tfsdk:"timezone"`
	SubjectType       types.String   `tfsdk:"subject_type"`
	ConsumerIds       types.Set      `tfsdk:"consumer_ids"`
	ConsumerGroupIds  types.Set      `tfsdk:"consumer_group_ids"`
	RuleStatus        types.String   `tfsdk:"rule_status"`
	CurrentCycleReset types.String   `tfsdk:"current_cycle_reset_at"`
}

func (r *gatewayQuotaRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = gatewayQuotaRuleTypeName
}

func (r *gatewayQuotaRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a quota rule of an API Gateway (APIG) instance. The rule applies only to AI gateways whose engine version is greater than 2.1.21.",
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
				Description: "The ID of the quota rule, in the format `<gateway_id>:<rule_id>`.",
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
			"rule_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the quota rule, returned by the server.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"rule_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the quota rule.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"quota_dimension": schema.StringAttribute{
				Required:    true,
				Description: "The quota dimension. Valid values: `token`, `credit`. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("token", "credit"),
				},
			},
			"quota_limit": schema.Int64Attribute{
				Required:    true,
				Description: "The quota limit of the rule.",
			},
			"window_alignment": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The window alignment. Valid values: `calendar`, `epoch`. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("calendar", "epoch"),
				},
			},
			"period_type": schema.StringAttribute{
				Required:    true,
				Description: "The quota period type. Valid values: `day`, `week`, `month`. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("day", "week", "month"),
				},
			},
			"period_multiplier": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The multiplier of the quota period. Required by the server when `window_alignment` is `epoch`. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
					int64planmodifier.RequiresReplace(),
				},
			},
			"timezone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The time zone of the quota rule, for example `UTC+8`. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"subject_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The subject type of the rule. Valid values: `consumer`, `consumer_group`. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("consumer", "consumer_group"),
				},
			},
			"consumer_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The IDs of the consumers bound to the rule. Used when `subject_type` is `consumer`.",
			},
			"consumer_group_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The IDs of the consumer groups bound to the rule. Used when `subject_type` is `consumer_group`.",
			},
			"rule_status": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The status of the rule. Valid values: `enabled`, `disabled`. The status is changed through the rule status API instead of the rule update API.",
				Validators: []validator.String{
					stringvalidator.OneOf("enabled", "disabled"),
				},
			},
			"current_cycle_reset_at": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the current quota cycle is reset.",
			},
		},
	}
}

func (r *gatewayQuotaRuleResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan, config gatewayQuotaRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.SubjectType.IsNull() && plan.SubjectType.IsUnknown() {
		plan.SubjectType = types.StringValue("consumer")
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("subject_type"), plan.SubjectType)...)
	}

	if !plan.WindowAlignment.IsNull() && !plan.WindowAlignment.IsUnknown() && plan.WindowAlignment.ValueString() == "calendar" && config.PeriodMultiplier.IsNull() {
		if !plan.PeriodMultiplier.IsNull() && !plan.PeriodMultiplier.IsUnknown() {
			plan.PeriodMultiplier = types.Int64Null()
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("period_multiplier"), plan.PeriodMultiplier)...)
		}
	}

	if attribute, message := gatewayQuotaRuleSubjectConflict(plan.SubjectType, plan.ConsumerIds, plan.ConsumerGroupIds); attribute != "" {
		resp.Diagnostics.AddAttributeError(path.Root(attribute), "Invalid subject configuration", message)
	}

	if attribute, message := gatewayQuotaRulePeriodConflict(plan.WindowAlignment, plan.PeriodType, plan.PeriodMultiplier); attribute != "" {
		resp.Diagnostics.AddAttributeError(path.Root(attribute), "Invalid period configuration", message)
	}
}

func gatewayQuotaRuleSetHasValues(value types.Set) bool {
	return !value.IsNull() && !value.IsUnknown() && len(value.Elements()) > 0
}

func gatewayQuotaRuleSubjectConflict(subjectType types.String, consumerIds, consumerGroupIds types.Set) (string, string) {
	if subjectType.IsNull() || subjectType.IsUnknown() {
		return "", ""
	}
	switch subjectType.ValueString() {
	case "consumer":
		if gatewayQuotaRuleSetHasValues(consumerGroupIds) {
			return "consumer_group_ids", "`consumer_group_ids` cannot be set when `subject_type` is `consumer`."
		}
	case "consumer_group":
		if gatewayQuotaRuleSetHasValues(consumerIds) {
			return "consumer_ids", "`consumer_ids` cannot be set when `subject_type` is `consumer_group`."
		}
	}
	return "", ""
}

func gatewayQuotaRulePeriodConflict(windowAlignment, periodType types.String, periodMultiplier types.Int64) (string, string) {
	if windowAlignment.IsNull() || windowAlignment.IsUnknown() {
		return "", ""
	}
	switch windowAlignment.ValueString() {
	case "epoch":
		if !periodType.IsUnknown() && periodType.ValueString() != "day" {
			return "period_type", "`period_type` must be `day` when `window_alignment` is `epoch`."
		}
		switch {
		case periodMultiplier.IsUnknown(), periodMultiplier.IsNull():
			return "period_multiplier", "`period_multiplier` must be set when `window_alignment` is `epoch`."
		case periodMultiplier.ValueInt64() < 1 || periodMultiplier.ValueInt64() > gatewayQuotaRulePeriodMultiplierMax:
			return "period_multiplier", fmt.Sprintf("`period_multiplier` must be between 1 and %d when `window_alignment` is `epoch`.", gatewayQuotaRulePeriodMultiplierMax)
		}
	case "calendar":
		if !periodMultiplier.IsNull() && !periodMultiplier.IsUnknown() {
			return "period_multiplier", "`period_multiplier` is only valid when `window_alignment` is `epoch`."
		}
	}
	return "", ""
}

func (r *gatewayQuotaRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gatewayQuotaRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, gatewayQuotaRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	gatewayId := plan.GatewayId.ValueString()
	body, diags := gatewayQuotaRuleRequest(ctx, plan, nil)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	body["dryRun"] = false
	body["overwrite"] = false

	action := fmt.Sprintf("/v1/gateways/%s/quota-rules", gatewayId)
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling AddGatewayQuotaRule", gatewayQuotaRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, gatewayId, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	ruleId, diags := gatewayQuotaRuleAccepted(response, gatewayId, "AddGatewayQuotaRule")
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := gatewayQuotaRuleId(gatewayId, ruleId)
	model, found, diags := r.readGatewayQuotaRule(opCtx, gatewayId, ruleId, &plan, deadline)
	if diags.HasError() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		if note := gatewayQuotaRuleDisabledFallbackNote(plan.RuleStatus, types.StringNull(), true); note != "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: rule may remain enabled", gatewayQuotaRuleTypeName),
				fmt.Sprintf("Quota rule %s of gateway %s was created before reading it failed.%s", ruleId, gatewayId, note),
			)
		}
		resp.Diagnostics.Append(diags...)
		return
	}
	if !found {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the rule after creation", gatewayQuotaRuleTypeName),
			fmt.Sprintf("The quota rule %s of gateway %s is not readable after it was created.%s", ruleId, gatewayId, gatewayQuotaRuleDisabledFallbackNote(plan.RuleStatus, types.StringNull(), true)),
		)
		return
	}

	model, diags = r.applyGatewayQuotaRuleStatus(opCtx, gatewayId, ruleId, &plan, model, deadline)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		model.Timeouts = plan.Timeouts
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayQuotaRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gatewayQuotaRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, ruleId, err := parseGatewayQuotaRuleId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s: parsing the resource ID", gatewayQuotaRuleTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, gatewayQuotaRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	model, found, diags := r.readGatewayQuotaRule(opCtx, gatewayId, ruleId, &state, deadline)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayQuotaRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan gatewayQuotaRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state gatewayQuotaRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId := plan.GatewayId.ValueString()
	ruleId := state.RuleId.ValueString()

	body, diags := gatewayQuotaRuleRequest(ctx, plan, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	body["dryRun"] = false
	body["overwrite"] = false

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, gatewayQuotaRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	stateBody, stateDiags := gatewayQuotaRuleRequest(ctx, state, &state)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	stateBody["dryRun"] = false
	stateBody["overwrite"] = false
	if gatewayQuotaRuleRequestEqual(body, stateBody) {
		model, found, diags := r.readGatewayQuotaRule(opCtx, gatewayId, ruleId, &plan, deadline)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if !found {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading the rule", gatewayQuotaRuleTypeName),
				fmt.Sprintf("The quota rule %s of gateway %s is not readable.", ruleId, gatewayId),
			)
			return
		}
		model, diags = r.applyGatewayQuotaRuleStatus(opCtx, gatewayId, ruleId, &plan, model, deadline)
		resp.Diagnostics.Append(diags...)
		model.Timeouts = plan.Timeouts
		if resp.Diagnostics.HasError() {
			resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
		return
	}

	action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", gatewayId, ruleId)
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPut("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateGatewayQuotaRule", gatewayQuotaRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, ruleId, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	if _, diags := gatewayQuotaRuleAccepted(response, gatewayId, "UpdateGatewayQuotaRule"); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	model, found, diags := r.readGatewayQuotaRule(opCtx, gatewayId, ruleId, &plan, deadline)
	if diags.HasError() {
		if note := gatewayQuotaRuleDisabledFallbackNote(plan.RuleStatus, state.RuleStatus, false); note != "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: rule may remain enabled", gatewayQuotaRuleTypeName),
				fmt.Sprintf("Quota rule %s of gateway %s was updated before reading it failed.%s", ruleId, gatewayId, note),
			)
		}
		resp.Diagnostics.Append(diags...)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the rule after update", gatewayQuotaRuleTypeName),
			fmt.Sprintf("The quota rule %s of gateway %s is not readable after it was updated.%s", ruleId, gatewayId, gatewayQuotaRuleDisabledFallbackNote(plan.RuleStatus, state.RuleStatus, false)),
		)
		return
	}

	model, diags = r.applyGatewayQuotaRuleStatus(opCtx, gatewayId, ruleId, &plan, model, deadline)
	resp.Diagnostics.Append(diags...)
	model.Timeouts = plan.Timeouts
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *gatewayQuotaRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gatewayQuotaRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gatewayId, ruleId, err := parseGatewayQuotaRuleId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: parsing the resource ID", gatewayQuotaRuleTypeName), err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, gatewayQuotaRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", gatewayId, ruleId)
	response, err := helper.RetryWithPolicy(ctx, operationTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		response, callErr := r.Meta().RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, false)
		if gatewayQuotaRuleIsNotFound(callErr) {
			return response, nil
		}
		return response, callErr
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if gatewayQuotaRuleIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteGatewayQuotaRule", gatewayQuotaRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, ruleId, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if bodyErr := gatewayQuotaRuleResponseError(response); bodyErr != nil {
		if gatewayQuotaRuleIsNotFound(bodyErr) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteGatewayQuotaRule", gatewayQuotaRuleTypeName),
			errs.WrapErrorf(bodyErr, errs.DefaultErrorMsg, ruleId, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *gatewayQuotaRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	gatewayId, ruleId, err := parseGatewayQuotaRuleId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s: parsing the import ID", gatewayQuotaRuleTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(gatewayQuotaRuleId(gatewayId, ruleId)))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("gateway_id"), types.StringValue(gatewayId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("rule_id"), types.StringValue(ruleId))...)
}

// applyGatewayQuotaRuleStatus reconciles the requested rule_status through the
// dedicated status API, because UpdateGatewayQuotaRule does not carry it.
func (r *gatewayQuotaRuleResource) applyGatewayQuotaRuleStatus(ctx context.Context, gatewayId, ruleId string, plan *gatewayQuotaRuleResourceModel, model gatewayQuotaRuleResourceModel, deadline time.Time) (gatewayQuotaRuleResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	if plan.RuleStatus.IsNull() || plan.RuleStatus.IsUnknown() {
		return model, diags
	}
	desired := plan.RuleStatus.ValueString()
	if model.RuleStatus.ValueString() == desired {
		return model, diags
	}

	body := map[string]interface{}{
		"enable":       desired == "enabled",
		"clearHistory": false,
	}
	action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s/status", gatewayId, ruleId)
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Updating %s: calling UpdateGatewayQuotaRuleStatus", gatewayQuotaRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, ruleId, action, errs.AlibabaCloudSdkGoERROR).Error()+gatewayQuotaRuleDisabledFallbackNote(plan.RuleStatus, model.RuleStatus, false),
		)
		return model, diags
	}

	updated, found, readDiags := r.readGatewayQuotaRule(ctx, gatewayId, ruleId, plan, deadline)
	diags.Append(readDiags...)
	if diags.HasError() {
		return model, diags
	}
	if !found {
		diags.AddError(
			fmt.Sprintf("Updating %s: reading the rule after the status change", gatewayQuotaRuleTypeName),
			fmt.Sprintf("The quota rule %s of gateway %s is not readable after its status was changed.", ruleId, gatewayId),
		)
		return model, diags
	}
	return updated, diags
}

func gatewayQuotaRuleDisabledFallbackNote(desired, current types.String, createdUnverified bool) string {
	if desired.IsNull() || desired.IsUnknown() || desired.ValueString() != "disabled" {
		return ""
	}
	if createdUnverified {
		return " AddGatewayQuotaRule creates rules with rule_status=\"enabled\" by default, so the rule may already be active and enforcing its limit until a follow-up terraform apply converges it to \"disabled\"."
	}
	if current.IsNull() || current.IsUnknown() || current.ValueString() == "enabled" {
		return " The rule remains remotely with rule_status=\"enabled\" and continues enforcing its limit until a follow-up terraform apply converges it to \"disabled\"."
	}
	return ""
}

func (r *gatewayQuotaRuleResource) readGatewayQuotaRule(ctx context.Context, gatewayId, ruleId string, prior *gatewayQuotaRuleResourceModel, deadline time.Time) (gatewayQuotaRuleResourceModel, bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	data, found, err := r.fetchGatewayQuotaRule(ctx, gatewayId, ruleId, 1, deadline)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: calling GetGatewayQuotaRule", gatewayQuotaRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, ruleId, fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", gatewayId, ruleId), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return gatewayQuotaRuleResourceModel{}, false, diags
	}
	if !found {
		return gatewayQuotaRuleResourceModel{}, false, diags
	}

	model := gatewayQuotaRuleResourceModel{
		Id:                types.StringValue(gatewayQuotaRuleId(gatewayId, ruleId)),
		GatewayId:         types.StringValue(gatewayId),
		RuleId:            types.StringValue(ruleId),
		RuleName:          gatewayQuotaRuleString(data["ruleName"]),
		QuotaDimension:    gatewayQuotaRuleString(data["quotaDimension"]),
		QuotaLimit:        types.Int64Value(gatewayQuotaRuleInt64(data["quotaLimit"])),
		WindowAlignment:   gatewayQuotaRuleString(data["windowAlignment"]),
		PeriodType:        gatewayQuotaRuleString(data["periodType"]),
		Timezone:          gatewayQuotaRuleString(data["timezone"]),
		SubjectType:       gatewayQuotaRuleString(data["subjectType"]),
		RuleStatus:        gatewayQuotaRuleString(data["ruleStatus"]),
		CurrentCycleReset: gatewayQuotaRuleString(data["currentCycleResetAt"]),
	}
	if multiplier := gatewayQuotaRuleInt64(data["periodMultiplier"]); multiplier != 0 {
		model.PeriodMultiplier = types.Int64Value(multiplier)
	} else if !prior.PeriodMultiplier.IsNull() && !prior.PeriodMultiplier.IsUnknown() {
		model.PeriodMultiplier = types.Int64Value(0)
	} else {
		model.PeriodMultiplier = types.Int64Null()
	}

	priorHasBindings := gatewayQuotaRuleSetHasValues(prior.ConsumerIds) || gatewayQuotaRuleSetHasValues(prior.ConsumerGroupIds)
	consumerIds, consumerGroupIds, err := gatewayQuotaRuleCollectSubjectsForRead(func(page int) (map[string]interface{}, error) {
		return r.fetchGatewayQuotaRulePage(ctx, gatewayId, ruleId, page, deadline)
	}, data, gatewayId, ruleId, priorHasBindings)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Reading %s: expanding the bound subjects", gatewayQuotaRuleTypeName),
			err.Error(),
		)
		return gatewayQuotaRuleResourceModel{}, false, diags
	}
	consumerIdSet, d := gatewayQuotaRuleStringSet(ctx, consumerIds, prior.ConsumerIds)
	diags.Append(d...)
	model.ConsumerIds = consumerIdSet
	consumerGroupIdSet, d := gatewayQuotaRuleStringSet(ctx, consumerGroupIds, prior.ConsumerGroupIds)
	diags.Append(d...)
	model.ConsumerGroupIds = consumerGroupIdSet

	return model, true, diags
}

func (r *gatewayQuotaRuleResource) fetchGatewayQuotaRule(ctx context.Context, gatewayId, ruleId string, page int, deadline time.Time) (map[string]interface{}, bool, error) {
	query := map[string]*string{
		"withSubjects":       helper.StringPointer("true"),
		"consumerPageSize":   helper.StringPointer(strconv.Itoa(gatewayQuotaRuleSubjectPageSize)),
		"consumerPageNumber": helper.StringPointer(strconv.Itoa(page)),
	}
	action := fmt.Sprintf("/v1/gateways/%s/quota-rules/%s", gatewayId, ruleId)
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
	})
	logs.AddDebug(action, response, query)
	if err != nil {
		if gatewayQuotaRuleIsNotFound(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return gatewayQuotaRuleResponseData(response, gatewayId, ruleId)
}

func (r *gatewayQuotaRuleResource) fetchGatewayQuotaRulePage(ctx context.Context, gatewayId, ruleId string, page int, deadline time.Time) (map[string]interface{}, error) {
	data, found, err := r.fetchGatewayQuotaRule(ctx, gatewayId, ruleId, page, deadline)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("the quota rule %s of gateway %s is no longer readable while its bound subjects were expanded", ruleId, gatewayId)
	}
	return data, nil
}

// gatewayQuotaRuleResponseData validates the business code and the data object
// of a GetGatewayQuotaRule response. A 2xx body carrying a non-success code or
// no data object is an abnormal answer, not an absent rule: reporting it as
// absent would drop the state of a live rule or turn a failed delete into a
// success.
func gatewayQuotaRuleResponseData(response map[string]interface{}, gatewayId, ruleId string) (map[string]interface{}, bool, error) {
	code := operationResponseCode(response)
	if code != "" && !operationIsSuccessCode(code) {
		bodyError := &tea.SDKError{
			StatusCode: tea.Int(http.StatusOK),
			Code:       tea.String(code),
			Message:    tea.String(gatewayQuotaRuleResponseMessage(response)),
		}
		if gatewayQuotaRuleIsNotFound(bodyError) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("GetGatewayQuotaRule of rule %s on gateway %s answered code %q: %s", ruleId, gatewayId, code, gatewayQuotaRuleResponseMessage(response))
	}
	rawData, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, false, fmt.Errorf("the GetGatewayQuotaRule response of rule %s on gateway %s carried no data object: %v", ruleId, gatewayId, err)
	}
	data, ok := rawData.(map[string]interface{})
	if !ok || len(data) == 0 {
		return nil, false, fmt.Errorf("the GetGatewayQuotaRule response of rule %s on gateway %s carried an empty or malformed data object (%T)", ruleId, gatewayId, rawData)
	}
	return data, true, nil
}

func gatewayQuotaRuleResponseMessage(response map[string]interface{}) string {
	if message, ok := response["message"].(string); ok && message != "" {
		return message
	}
	if message, ok := response["Message"].(string); ok && message != "" {
		return message
	}
	return ""
}

// gatewayQuotaRuleCollectSubjects expands the bound subjects with the strict
// projection: a response that carries no subjects list is an error. The read
// path uses gatewayQuotaRuleCollectSubjectsForRead, because the public
// GetGatewayQuotaRule contract allows the list to be omitted when the rule has
// no bound subjects.
func gatewayQuotaRuleCollectSubjects(fetch func(page int) (map[string]interface{}, error), data map[string]interface{}, gatewayId, ruleId string) ([]string, []string, error) {
	return gatewayQuotaRuleCollectSubjectsForRead(fetch, data, gatewayId, ruleId, true)
}

// gatewayQuotaRuleCollectSubjectsForRead expands the bound subjects.
// GetGatewayQuotaRule pages the expansion with consumerPageNumber/consumerPageSize
// and reports the total in subjectCount, so the walk continues until the
// reported total is collected. A page that stops advancing before subjectCount
// is reached is an error: publishing a truncated set would silently drop
// bindings and corrupt the addIds/removeIds differences of later updates.
//
// An explicit subjectCount of zero is a valid empty binding even when the
// subjects list is omitted and the prior state still carries bindings: the
// bound subjects may have been removed outside Terraform, and projecting the
// empty answer lets the next plan detect the drift. A missing subjects list
// without a subjectCount is projected as empty only when the prior state
// carries no bindings; with configured bindings it is an error, because an
// incomplete projection must never overwrite the configured consumer_ids or
// consumer_group_ids. A positive total without a list and any malformed list or
// total are errors.
func gatewayQuotaRuleCollectSubjectsForRead(fetch func(page int) (map[string]interface{}, error), data map[string]interface{}, gatewayId, ruleId string, priorHasBindings bool) ([]string, []string, error) {
	consumerIds := make([]string, 0)
	consumerGroupIds := make([]string, 0)
	seen := make(map[string]struct{})
	collect := func(rawSubjects interface{}) int {
		added := 0
		subjects, ok := rawSubjects.([]interface{})
		if !ok {
			return 0
		}
		for _, rawSubject := range subjects {
			subject, ok := rawSubject.(map[string]interface{})
			if !ok {
				continue
			}
			subjectId, _ := subject["id"].(string)
			if subjectId == "" {
				continue
			}
			if _, ok := seen[subjectId]; ok {
				continue
			}
			seen[subjectId] = struct{}{}
			subjectType, _ := subject["subjectType"].(string)
			if subjectType == "consumer_group" {
				consumerGroupIds = append(consumerGroupIds, subjectId)
			} else {
				consumerIds = append(consumerIds, subjectId)
			}
			added++
		}
		return added
	}

	rawSubjects, hasSubjects := data["subjects"]
	rawCount, hasCount := data["subjectCount"]
	if !hasSubjects {
		if hasCount {
			count, ok := gatewayQuotaRuleSubjectCount(rawCount)
			if !ok {
				return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports a malformed subjectCount (%v)", ruleId, gatewayId, rawCount)
			}
			if count > 0 {
				return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports %d bound subjects but no subjects list", ruleId, gatewayId, count)
			}
			return consumerIds, consumerGroupIds, nil
		}
		if priorHasBindings {
			return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports no subjects list and no subjectCount while bindings are configured, so they cannot be projected as empty", ruleId, gatewayId)
		}
		return consumerIds, consumerGroupIds, nil
	}
	subjects, ok := rawSubjects.([]interface{})
	if !ok {
		return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports a malformed subjects list (%T), so its bindings cannot be projected as empty", ruleId, gatewayId, rawSubjects)
	}
	subjectCount := 0
	if hasCount {
		parsed, ok := gatewayQuotaRuleSubjectCount(rawCount)
		if !ok {
			return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports a malformed subjectCount (%v)", ruleId, gatewayId, rawCount)
		}
		subjectCount = parsed
	} else if len(subjects) > 0 {
		return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports %d bound subjects without a subjectCount, so the full binding cannot be read", ruleId, gatewayId, len(subjects))
	}

	collect(subjects)
	if subjectCount <= 0 || len(seen) >= subjectCount {
		return consumerIds, consumerGroupIds, nil
	}

	for page := 2; len(seen) < subjectCount; page++ {
		pageData, err := fetch(page)
		if err != nil {
			return nil, nil, err
		}
		if collect(pageData["subjects"]) == 0 {
			break
		}
	}
	if len(seen) < subjectCount {
		return nil, nil, fmt.Errorf("the quota rule %s of gateway %s reports %d bound subjects but only %d could be read", ruleId, gatewayId, subjectCount, len(seen))
	}

	return consumerIds, consumerGroupIds, nil
}

// gatewayQuotaRuleAccepted checks the accepted flag of AddGatewayQuotaRule and
// UpdateGatewayQuotaRule. A rejected write returns a diagnostic that carries
// the conflict preview, so the caller never treats it as a success.
func gatewayQuotaRuleAccepted(response map[string]interface{}, gatewayId, action string) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	rawAccepted, err := jsonpath.Get("$.data.accepted", response)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Calling %s: reading $.data.accepted", action),
			errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayId, "$.data.accepted", response).Error(),
		)
		return "", diags
	}
	accepted, _ := rawAccepted.(bool)
	if !accepted {
		preview, previewErr := jsonpath.Get("$.data.conflictPreview", response)
		detail := "The server rejected the write because of a quota conflict."
		if previewErr == nil && preview != nil {
			encoded, marshalErr := json.Marshal(preview)
			if marshalErr == nil {
				detail = fmt.Sprintf("The server rejected the write because of a quota conflict. Conflict preview: %s", string(encoded))
			}
		}
		diags.AddError(
			fmt.Sprintf("Calling %s: the rule write was not accepted", action),
			detail,
		)
		return "", diags
	}
	rawRuleId, err := jsonpath.Get("$.data.ruleId", response)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Calling %s: reading $.data.ruleId", action),
			errs.WrapErrorf(err, errs.FailedGetAttributeMsg, gatewayId, "$.data.ruleId", response).Error(),
		)
		return "", diags
	}
	ruleId := fmt.Sprint(rawRuleId)
	if ruleId == "" || ruleId == "<nil>" {
		diags.AddError(
			fmt.Sprintf("Calling %s: the response carries no ruleId", action),
			fmt.Sprintf("The %s response of gateway %s carries no usable ruleId (%v). The rule may have been created; inspect the gateway before applying again.", action, gatewayId, rawRuleId),
		)
		return "", diags
	}
	return ruleId, diags
}

// gatewayQuotaRuleRequest builds the Add/Update request. On update the subject
// bindings are turned into addIds/removeIds against the previous state, as the
// API requires.
func gatewayQuotaRuleRequest(ctx context.Context, plan gatewayQuotaRuleResourceModel, state *gatewayQuotaRuleResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	body := map[string]interface{}{
		"ruleName":   plan.RuleName.ValueString(),
		"quotaLimit": plan.QuotaLimit.ValueInt64(),
	}
	if !plan.WindowAlignment.IsNull() && !plan.WindowAlignment.IsUnknown() {
		body["windowAlignment"] = plan.WindowAlignment.ValueString()
	}
	if !plan.PeriodMultiplier.IsNull() && !plan.PeriodMultiplier.IsUnknown() {
		body["periodMultiplier"] = plan.PeriodMultiplier.ValueInt64()
	}
	if !plan.Timezone.IsNull() && !plan.Timezone.IsUnknown() {
		body["timezone"] = plan.Timezone.ValueString()
	}
	if !plan.SubjectType.IsNull() && !plan.SubjectType.IsUnknown() {
		body["subjectType"] = plan.SubjectType.ValueString()
	}

	planConsumerIds, d := gatewayQuotaRuleStringList(ctx, plan.ConsumerIds)
	diags.Append(d...)
	planConsumerGroupIds, d := gatewayQuotaRuleStringList(ctx, plan.ConsumerGroupIds)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	if state == nil {
		body["quotaDimension"] = plan.QuotaDimension.ValueString()
		body["periodType"] = plan.PeriodType.ValueString()
		if planConsumerIds != nil {
			body["consumerIds"] = planConsumerIds
		}
		if planConsumerGroupIds != nil {
			body["consumerGroupIds"] = planConsumerGroupIds
		}
		return body, diags
	}

	// UpdateGatewayQuotaRule accepts only ruleName, quotaLimit, addIds/removeIds,
	// so the immutable attributes must not be sent on the update path.
	delete(body, "windowAlignment")
	delete(body, "periodMultiplier")
	delete(body, "timezone")
	delete(body, "subjectType")

	stateConsumerIds, d := gatewayQuotaRuleStringList(ctx, state.ConsumerIds)
	diags.Append(d...)
	stateConsumerGroupIds, d := gatewayQuotaRuleStringList(ctx, state.ConsumerGroupIds)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	subjectType := plan.SubjectType.ValueString()
	planIds := planConsumerIds
	stateIds := stateConsumerIds
	if subjectType == "consumer_group" {
		planIds = planConsumerGroupIds
		stateIds = stateConsumerGroupIds
	}
	addIds := gatewayQuotaRuleDifference(planIds, stateIds)
	removeIds := gatewayQuotaRuleDifference(stateIds, planIds)
	if len(addIds) > 0 {
		body["addIds"] = addIds
	}
	if len(removeIds) > 0 {
		body["removeIds"] = removeIds
	}
	return body, diags
}

func gatewayQuotaRuleDifference(left, right []string) []string {
	rightSet := make(map[string]struct{}, len(right))
	for _, value := range right {
		rightSet[value] = struct{}{}
	}
	difference := make([]string, 0)
	for _, value := range left {
		if _, ok := rightSet[value]; !ok {
			difference = append(difference, value)
		}
	}
	return difference
}

func gatewayQuotaRuleRequestEqual(left, right map[string]interface{}) bool {
	return reflect.DeepEqual(left, right)
}

func gatewayQuotaRuleStringList(ctx context.Context, value types.Set) ([]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if value.IsNull() || value.IsUnknown() {
		return nil, diags
	}
	list := make([]string, 0, len(value.Elements()))
	diags.Append(value.ElementsAs(ctx, &list, false)...)
	return list, diags
}

// gatewayQuotaRuleStringSet keeps an explicit empty set empty when the prior
// value was a concrete set: the API returns an empty list for an empty binding,
// so projecting it to null would contradict the planned [] and produce an
// inconsistent result after apply.
func gatewayQuotaRuleStringSet(ctx context.Context, values []string, prior types.Set) (types.Set, diag.Diagnostics) {
	if len(values) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() {
			return types.SetValueMust(types.StringType, []attr.Value{}), nil
		}
		return types.SetNull(types.StringType), nil
	}
	return types.SetValueFrom(ctx, types.StringType, values)
}

func gatewayQuotaRuleString(value interface{}) types.String {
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

func gatewayQuotaRuleInt64(value interface{}) int64 {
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

func gatewayQuotaRuleSubjectCount(value interface{}) (int, bool) {
	switch v := value.(type) {
	case json.Number:
		parsed, err := v.Int64()
		if err != nil || parsed < 0 {
			return 0, false
		}
		return int(parsed), true
	case float64:
		if v < 0 || v != math.Trunc(v) {
			return 0, false
		}
		return int(v), true
	case int:
		if v < 0 {
			return 0, false
		}
		return v, true
	case int64:
		if v < 0 {
			return 0, false
		}
		return int(v), true
	case string:
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 0 {
			return 0, false
		}
		return parsed, true
	}
	return 0, false
}

func gatewayQuotaRuleId(gatewayId, ruleId string) string {
	return fmt.Sprintf("%s:%s", gatewayId, ruleId)
}

func parseGatewayQuotaRuleId(id string) (string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("expected the resource ID in the format <gateway_id>:<rule_id>, got %q", id)
	}
	return parts[0], parts[1], nil
}

func gatewayQuotaRuleResponseError(response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	code := operationResponseCode(response)
	if code == "" || operationIsSuccessCode(code) {
		return nil
	}
	return &tea.SDKError{
		StatusCode: tea.Int(http.StatusOK),
		Code:       tea.String(code),
		Message:    tea.String(gatewayQuotaRuleResponseMessage(response)),
	}
}

var gatewayQuotaRuleNotFoundCodes = []string{
	"NotFound.GatewayNotFound",
	"NotFound.RuleNotFound",
	"NotFound.QuotaRuleNotFound",
	"Conflict.GatewayIsDeleted",
	"DatabaseError.RecordNotFound",
	"404",
}

// gatewayQuotaRuleIsNotFound matches only the exact structured absence codes or
// a plain HTTP 404. A 409 Conflict, a 500 DatabaseError and a 403 whose message
// merely mentions NotFound are real errors, not an absent rule.
func gatewayQuotaRuleIsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if complexErr, ok := err.(*errs.ComplexError); ok {
		if complexErr.Err != nil && strings.HasPrefix(complexErr.Err.Error(), errs.ResourceNotfound) {
			return true
		}
		return gatewayQuotaRuleIsNotFound(complexErr.Cause)
	}
	if teaErr, ok := err.(*tea.SDKError); ok {
		code := tea.StringValue(teaErr.Code)
		for _, expected := range gatewayQuotaRuleNotFoundCodes {
			if code == expected {
				return true
			}
		}
		return tea.IntValue(teaErr.StatusCode) == http.StatusNotFound
	}
	return operationHTTPStatus(err) == http.StatusNotFound
}
