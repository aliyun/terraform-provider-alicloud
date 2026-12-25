package epg

import (
	"context"
	stderrors "errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const egressProxyRuleTypeName = "alicloud_epg_egress_proxy_rule"

var (
	_ resource.Resource                = &egressProxyRuleResource{}
	_ resource.ResourceWithImportState = &egressProxyRuleResource{}
)

func NewEgressProxyRuleResource() resource.Resource {
	return &egressProxyRuleResource{}
}

type egressProxyRuleResource struct {
	fwadapt.ResourceBase
}

type egressProxyRuleConditionModel struct {
	ConditionKey      types.String `tfsdk:"condition_key"`
	ConditionOperator types.String `tfsdk:"condition_operator"`
	ConditionValues   types.Set    `tfsdk:"condition_values"`
}

var egressProxyRuleConditionObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"condition_key":      types.StringType,
	"condition_operator": types.StringType,
	"condition_values":   types.SetType{ElemType: types.StringType},
}}

type egressProxyRuleModel struct {
	Id                     types.String   `tfsdk:"id"`
	Timeouts               timeouts.Value `tfsdk:"timeouts"`
	EgressProxyRuleId      types.String   `tfsdk:"egress_proxy_rule_id"`
	EgressProxyRuleGroupId types.String   `tfsdk:"egress_proxy_rule_group_id"`
	EgressProxyRuleName    types.String   `tfsdk:"egress_proxy_rule_name"`
	Description            types.String   `tfsdk:"description"`
	Priority               types.Int64    `tfsdk:"priority"`
	Phase                  types.String   `tfsdk:"phase"`
	Action                 types.String   `tfsdk:"action"`
	Conditions             types.Set      `tfsdk:"conditions"`
	CreateTime             types.String   `tfsdk:"create_time"`
}

func (r *egressProxyRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = egressProxyRuleTypeName
}

func (r *egressProxyRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Egress Proxy Rule resource for the EPG product. Rules belong to an egress proxy rule group and take effect in one phase (`PreDns`, `PreRequest` or `PostResponse`).",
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
				Description: "The ID of the resource in the format `<egress_proxy_rule_group_id>:<egress_proxy_rule_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_rule_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the egress proxy rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_rule_group_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the egress proxy rule group that owns the rule. It cannot be changed after creation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"egress_proxy_rule_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the egress proxy rule. It is 2 to 128 characters long, must start with a letter or a Chinese character, and may contain digits, periods (.), underscores (_) and hyphens (-).",
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(2, 128),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the egress proxy rule. It is 2 to 256 characters long and may contain Chinese characters, letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_). When omitted, the existing description is kept.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(2, 256),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"priority": schema.Int64Attribute{
				Required:    true,
				Description: "The priority of the rule within its phase. Valid values: 1 to 1000. A smaller value means a higher priority; priorities must be unique within a phase of the same rule group.",
				Validators: []validator.Int64{
					int64validator.Between(1, 1000),
				},
			},
			"phase": schema.StringAttribute{
				Required:    true,
				Description: "The phase in which the rule takes effect. Valid values: `PreDns`, `PreRequest` and `PostResponse`. It cannot be changed after creation.",
				Validators: []validator.String{
					stringvalidator.OneOf(rulePhasePreDns, rulePhasePreRequest, rulePhasePostResponse),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"action": schema.StringAttribute{
				Required:    true,
				Description: "The action performed when the rule matches. Valid values: `Allow` and `Deny`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Allow", "Deny"),
				},
			},
			"conditions": schema.SetAttribute{
				Required:    true,
				ElementType: egressProxyRuleConditionObjectType,
				Description: "The match conditions of the rule. A rule supports 1 to 20 conditions, and each `condition_values` is an unordered set. See [`conditions`](#conditions) below.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the rule was created, in UTC.",
			},
		},
	}
}

func (r *egressProxyRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan egressProxyRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	conditions, err := egressProxyRuleConditionsRequest(opCtx, plan.Conditions)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("conditions"), fmt.Sprintf("Creating %s: reading conditions", egressProxyRuleTypeName), err.Error())
		return
	}
	ruleEntry := map[string]interface{}{
		"EgressProxyRuleName": plan.EgressProxyRuleName.ValueString(),
		"Priority":            plan.Priority.ValueInt64(),
		"Action":              plan.Action.ValueString(),
		"Conditions":          conditions,
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() && plan.Description.ValueString() != "" {
		ruleEntry["Description"] = plan.Description.ValueString()
	}
	phase := plan.Phase.ValueString()
	groupId := plan.EgressProxyRuleGroupId.ValueString()
	request := map[string]interface{}{
		"EgressProxyRuleGroupId": groupId,
		"EgressProxyRules": map[string]interface{}{
			phase: []map[string]interface{}{ruleEntry},
		},
		"ClientToken": helper.BuildClientToken("CreateEgressProxyRules"),
	}

	// Capture the rules that already exist before the write so an uncertain
	// create can never adopt a pre-existing rule, even one created in the same
	// second as this call. The snapshot shares the single operation deadline.
	preExistingIDs := make(map[string]struct{})
	var preSnapshotErr error
	if snapshot, snapshotErr := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleTypeName, groupId); snapshotErr != nil {
		preSnapshotErr = snapshotErr
	} else {
		preExistingIDs, preSnapshotErr = egressProxyRuleGroupRuleIDs(snapshot)
	}

	createStart := time.Now()
	response, createErr := rpcPost(opCtx, r.Meta(), egressProxyRuleTypeName, "CreateEgressProxyRules", request, true, ruleCreateTransientCodes...)
	uncertainOutcome := createErr == nil || egressProxyRuleWriteOutcomeUncertain(createErr)
	id := ""
	var extractErr error
	if createErr == nil {
		id, extractErr = egressProxyRuleIdFromCreate(response, phase, plan.Priority.ValueInt64(), plan.EgressProxyRuleName.ValueString(), plan.Action.ValueString(), conditions, preExistingIDs)
	}
	var replayErr, replayExtractErr error
	if id == "" && uncertainOutcome {
		// The write may have been applied even though the response did not
		// carry the rule ID, its shape was malformed, or the call timed out or
		// failed transiently. Replay the identical request with the same
		// ClientToken: the API documents ClientToken as an idempotency token,
		// so a replay returns the same rule ID when the first attempt took
		// effect.
		if replay, err := rpcPost(opCtx, r.Meta(), egressProxyRuleTypeName, "CreateEgressProxyRules", request, true, ruleCreateTransientCodes...); err != nil {
			replayErr = err
		} else {
			id, replayExtractErr = egressProxyRuleIdFromCreate(replay, phase, plan.Priority.ValueInt64(), plan.EgressProxyRuleName.ValueString(), plan.Action.ValueString(), conditions, preExistingIDs)
		}
		if id == "" && replayErr != nil {
			replayCause := egressProxyRuleErrorCause(replayErr)
			replayNotSent := stderrors.Is(replayCause, client.ErrRpcRequestNotSent)
			if !egressProxyRuleWriteOutcomeUncertain(replayErr) && !replayNotSent {
				// The idempotent replay received a deterministic rejection,
				// which proves this create did not take effect; surface that
				// error. A replay that was never sent leaves the original
				// outcome uncertain.
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling CreateEgressProxyRules (idempotent replay)", egressProxyRuleTypeName),
					replayErr.Error(),
				)
				return
			}
		}
	}
	if id == "" && uncertainOutcome {
		// Reconcile against the rule group before deciding the outcome.
		if preSnapshotErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reconciling the uncertain create result", egressProxyRuleTypeName),
				fmt.Sprintf("The create result is uncertain, and the pre-create rule set could not be read to prove ownership: %v", preSnapshotErr),
			)
			return
		}
		var reconcileErr error
		id, reconcileErr = egressProxyRuleReconcileCreatedId(opCtx, r.Meta(), groupId, phase, plan.Priority.ValueInt64(), plan.EgressProxyRuleName.ValueString(), plan.Action.ValueString(), conditions, preExistingIDs, createStart, deadline)
		if reconcileErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reconciling the uncertain create result", egressProxyRuleTypeName),
				reconcileErr.Error(),
			)
			return
		}
	}
	if id == "" {
		detail := fmt.Sprintf("The rule was requested in phase %s with priority %d but no rule ID could be resolved from the response or the rule group within the operation timeout. The write outcome is uncertain: check the rule group for an untracked rule before retrying.", phase, plan.Priority.ValueInt64())
		if createErr != nil {
			detail = fmt.Sprintf("%s Original create error: %v", detail, createErr)
		}
		if extractErr != nil {
			detail = fmt.Sprintf("%s Create response error: %v", detail, extractErr)
		}
		if replayErr != nil {
			detail = fmt.Sprintf("%s Idempotent replay error: %v", detail, replayErr)
		}
		if replayExtractErr != nil {
			detail = fmt.Sprintf("%s Replay response error: %v", detail, replayExtractErr)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateEgressProxyRules returned no usable EgressProxyRuleId", egressProxyRuleTypeName),
			detail,
		)
		return
	}
	// Persist the resolved identity before waiting or reading back so a later
	// failure still leaves the remote rule trackable for refresh and destroy.
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("id"), types.StringValue(groupId+":"+id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_rule_id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_rule_group_id"), types.StringValue(groupId))...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := egressProxyRuleWaitGroupAvailable(opCtx, r.Meta(), groupId, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the rule group to become Available", egressProxyRuleTypeName),
			errs.WrapErrorf(err, errs.IdMsg, groupId).Error(),
		)
		return
	}

	object, err := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleTypeName, groupId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyRuleTypeName),
			err.Error(),
		)
		return
	}
	rule, actualPhase, found, findErr := findProxyRule(object, id)
	if findErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyRuleTypeName),
			findErr.Error(),
		)
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyRuleTypeName),
			fmt.Sprintf("The rule %s was created but is not present in the rule group", id),
		)
		return
	}
	if actualPhase != phase ||
		objectString(rule, "EgressProxyRuleName") != plan.EgressProxyRuleName.ValueString() ||
		intValue(rule["Priority"]) != plan.Priority.ValueInt64() ||
		objectString(rule, "Action") != plan.Action.ValueString() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyRuleTypeName),
			fmt.Sprintf("The created rule %s does not match the planned name, priority, phase or action", id),
		)
		return
	}
	state, stateDiags := egressProxyRuleStateFromGroupObject(opCtx, object, &plan, id)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyRuleTypeName),
			fmt.Sprintf("The rule %s was created but is not present in the rule group", id),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, state)...)
}

func (r *egressProxyRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state egressProxyRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := egressProxyRuleIdFromState(state)
	groupId := state.EgressProxyRuleGroupId.ValueString()
	if id == "" && groupId == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	if id == "" || groupId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource identity", egressProxyRuleTypeName),
			"The rule ID or rule group ID is empty; the rule cannot be looked up in its rule group.",
		)
		return
	}

	object, err := describeEgressProxyRuleGroup(ctx, r.Meta(), egressProxyRuleTypeName, groupId)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEgressProxyRuleGroupAttribute", egressProxyRuleTypeName),
			err.Error(),
		)
		return
	}

	next, stateDiags := egressProxyRuleStateFromGroupObject(ctx, object, &state, id)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if next == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *egressProxyRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state egressProxyRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := egressProxyRuleIdFromState(state)
	groupId := state.EgressProxyRuleGroupId.ValueString()
	if id == "" || groupId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource identity", egressProxyRuleTypeName),
			"The rule ID or rule group ID is empty.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	targetConditions, err := egressProxyRuleConditionsRequest(opCtx, plan.Conditions)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("conditions"), fmt.Sprintf("Updating %s: reading conditions", egressProxyRuleTypeName), err.Error())
		return
	}

	baseEntry := map[string]interface{}{
		"EgressProxyRuleId":   id,
		"EgressProxyRuleName": plan.EgressProxyRuleName.ValueString(),
		"Priority":            plan.Priority.ValueInt64(),
		"Action":              plan.Action.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() && plan.Description.ValueString() != "" {
		// Always send the configured description so remote drift converges to
		// the plan instead of leaving the wait predicate unreachable.
		baseEntry["Description"] = plan.Description.ValueString()
	}
	applyEntry := func(entry map[string]interface{}) error {
		request := map[string]interface{}{
			"EgressProxyRuleGroupId": groupId,
			"EgressProxyRules":       []map[string]interface{}{entry},
			"ClientToken":            helper.BuildClientToken("UpdateEgressProxyRulesAttribute"),
		}
		_, err := rpcPost(opCtx, r.Meta(), egressProxyRuleTypeName, "UpdateEgressProxyRulesAttribute", request, true, ruleUpdateTransientCodes...)
		return err
	}

	readRule := func() (map[string]interface{}, map[string]interface{}, error) {
		object, err := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleTypeName, groupId)
		if err != nil {
			return nil, nil, err
		}
		rule, _, found, findErr := findProxyRule(object, id)
		if findErr != nil {
			return nil, nil, findErr
		}
		if !found {
			return nil, nil, fmt.Errorf("the rule %s is not present in the rule group during update", id)
		}
		return object, rule, nil
	}

	if err := applyEntry(baseEntry); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateEgressProxyRulesAttribute", egressProxyRuleTypeName),
			err.Error(),
		)
		return
	}
	expectedDescription := ""
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() && plan.Description.ValueString() != "" {
		expectedDescription = plan.Description.ValueString()
	}
	object, rule, err := waitForUpdatedRule(opCtx, r.Meta(), groupId, id, deadline, func(rule map[string]interface{}) (bool, error) {
		if objectString(rule, "EgressProxyRuleName") != plan.EgressProxyRuleName.ValueString() {
			return false, nil
		}
		if intValue(rule["Priority"]) != plan.Priority.ValueInt64() {
			return false, nil
		}
		if objectString(rule, "Action") != plan.Action.ValueString() {
			return false, nil
		}
		if expectedDescription != "" && objectString(rule, "Description") != expectedDescription {
			return false, nil
		}
		return true, nil
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for the rule attributes to converge", egressProxyRuleTypeName),
			err.Error(),
		)
		return
	}

	actualConditions, conditionsVisible, conditionsErr := egressProxyRuleConditionsFromRule(rule)
	if conditionsErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading conditions from the rule group response", egressProxyRuleTypeName),
			conditionsErr.Error(),
		)
		return
	}
	if conditionsVisible {
		if !egressProxyRuleConditionsEqual(actualConditions, targetConditions) {
			const maxConditionRounds = 4
			for round := 0; round < maxConditionRounds; round++ {
				actualConditions, conditionsVisible, conditionsErr = egressProxyRuleConditionsFromRule(rule)
				if conditionsErr != nil {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Updating %s: reading conditions from the rule group response", egressProxyRuleTypeName),
						conditionsErr.Error(),
					)
					return
				}
				if !conditionsVisible || egressProxyRuleConditionsEqual(actualConditions, targetConditions) {
					break
				}
				added, removed := egressProxyRuleConditionDiff(actualConditions, targetConditions)
				if len(removed) == 0 && len(added) == 0 {
					break
				}
				updateEntry := cloneRuleUpdateEntry(baseEntry)
				if len(removed) > 0 {
					updateEntry["RemoveConditions"] = removed
				}
				if len(added) > 0 {
					updateEntry["AddConditions"] = added
				}
				if err := applyEntry(updateEntry); err != nil {
					if !isExactErrorCode(err, ruleRemoveConditionsNotFoundCode) && !isExactErrorCode(err, ruleAddConditionsExistCode) {
						resp.Diagnostics.AddError(
							fmt.Sprintf("Updating %s: updating conditions", egressProxyRuleTypeName),
							err.Error(),
						)
						return
					}
					object, rule, err = readRule()
					if err != nil {
						resp.Diagnostics.AddError(
							fmt.Sprintf("Updating %s: reading the rule after updating conditions", egressProxyRuleTypeName),
							err.Error(),
						)
						return
					}
					continue
				}
				object, rule, err = waitForUpdatedRule(opCtx, r.Meta(), groupId, id, deadline, func(rule map[string]interface{}) (bool, error) {
					actual, present, parseErr := egressProxyRuleConditionsFromRule(rule)
					if parseErr != nil {
						return false, parseErr
					}
					if !present {
						return false, nil
					}
					if len(removed) > 0 && !egressProxyRuleConditionsDisjoint(actual, removed) {
						return false, nil
					}
					if len(added) > 0 && !egressProxyRuleConditionsSubset(actual, added) {
						return false, nil
					}
					return true, nil
				})
				if err != nil {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Updating %s: waiting for updated conditions to converge", egressProxyRuleTypeName),
						err.Error(),
					)
					return
				}
			}
		}
		actualConditions, conditionsVisible, conditionsErr = egressProxyRuleConditionsFromRule(rule)
		if conditionsErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading conditions from the rule group response", egressProxyRuleTypeName),
				conditionsErr.Error(),
			)
			return
		}
		if !conditionsVisible {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: verifying conditions", egressProxyRuleTypeName),
				"The rule group response stopped returning the rule conditions, so the condition update could not be verified.",
			)
			return
		}
		if !egressProxyRuleConditionsEqual(actualConditions, targetConditions) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: conditions did not converge", egressProxyRuleTypeName),
				fmt.Sprintf("The remote conditions of rule %s still differ from the configuration after %d reconciliation rounds", id, 4),
			)
			return
		}
	} else {
		// The API returns the rule conditions; when a response omits them, fall
		// back to a single pass driven by the prior state and never swallow an
		// AddConditions conflict, because it cannot be verified as applied.
		priorConditions := make([]map[string]interface{}, 0)
		if !state.Conditions.IsNull() && !state.Conditions.IsUnknown() && len(state.Conditions.Elements()) > 0 {
			parsedPrior, err := egressProxyRuleConditionsRequest(opCtx, state.Conditions)
			if err != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: reading state conditions", egressProxyRuleTypeName), err.Error())
				return
			}
			priorConditions = parsedPrior
		}
		added, removed := egressProxyRuleConditionDiff(priorConditions, targetConditions)
		if len(removed) > 0 {
			removeEntry := cloneRuleUpdateEntry(baseEntry)
			removeEntry["RemoveConditions"] = removed
			if err := applyEntry(removeEntry); err != nil && !isExactErrorCode(err, ruleRemoveConditionsNotFoundCode) {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: removing conditions", egressProxyRuleTypeName),
					err.Error(),
				)
				return
			}
			if err := egressProxyRuleWaitGroupAvailable(opCtx, r.Meta(), groupId, deadline); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: waiting after removing conditions", egressProxyRuleTypeName),
					err.Error(),
				)
				return
			}
		}
		if len(added) > 0 {
			addEntry := cloneRuleUpdateEntry(baseEntry)
			addEntry["AddConditions"] = added
			if err := applyEntry(addEntry); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: adding conditions", egressProxyRuleTypeName),
					err.Error(),
				)
				return
			}
			if err := egressProxyRuleWaitGroupAvailable(opCtx, r.Meta(), groupId, deadline); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: waiting after adding conditions", egressProxyRuleTypeName),
					err.Error(),
				)
				return
			}
		}
		object, rule, err = readRule()
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading the rule after update", egressProxyRuleTypeName),
				err.Error(),
			)
			return
		}
	}

	next, stateDiags := egressProxyRuleStateFromGroupObject(opCtx, object, &plan, id)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if next == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", egressProxyRuleTypeName),
			fmt.Sprintf("The rule %s is not present in the rule group after update", id),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
}

func (r *egressProxyRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state egressProxyRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := egressProxyRuleIdFromState(state)
	groupId := state.EgressProxyRuleGroupId.ValueString()
	if id == "" && groupId == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	if id == "" || groupId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource identity", egressProxyRuleTypeName),
			"The rule ID or rule group ID is empty; the remote rule cannot be deleted.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if _, describeErr := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleTypeName, groupId); describeErr != nil {
		if errs.IsProviderNotFound(describeErr) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling GetEgressProxyRuleGroupAttribute", egressProxyRuleTypeName),
			describeErr.Error(),
		)
		return
	}
	request := map[string]interface{}{
		"EgressProxyRuleGroupId": groupId,
		"EgressProxyRuleIds":     []string{id},
		"ClientToken":            helper.BuildClientToken("DeleteEgressProxyRules"),
	}
	var deleteErr error
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyRuleTypeName, "DeleteEgressProxyRules", request, true, ruleDeleteTransientCodes...); err != nil {
		deleteErr = err
		if !egressProxyRuleDeleteResultDeferred(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteEgressProxyRules", egressProxyRuleTypeName),
				err.Error(),
			)
			return
		}
	}

	stateConf := helper.BuildStateConf(
		[]string{"Present"},
		[]string{},
		time.Until(deadline),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := describeEgressProxyRuleGroup(opCtx, r.Meta(), egressProxyRuleTypeName, groupId)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return nil, "", nil
				}
				return nil, "", err
			}
			_, _, found, findErr := findProxyRule(object, id)
			if findErr != nil {
				return nil, "", findErr
			}
			if !found {
				return nil, "", nil
			}
			return object, "Present", nil
		},
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		detail := errs.WrapErrorf(err, errs.IdMsg, id).Error()
		if deleteErr != nil {
			detail = fmt.Sprintf("DeleteEgressProxyRules returned an uncertain result (%v); waiting for the rule to be deleted: %s", deleteErr, detail)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the rule to be deleted", egressProxyRuleTypeName),
			detail,
		)
		return
	}
}

func (r *egressProxyRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid import ID for "+egressProxyRuleTypeName,
			fmt.Sprintf("Expected `<egress_proxy_rule_group_id>:<egress_proxy_rule_id>`, got %q. The rule group ID is required because an egress proxy rule has no standalone read API.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(parts[0]+":"+parts[1]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_rule_id"), types.StringValue(parts[1]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_rule_group_id"), types.StringValue(parts[0]))...)
}

func egressProxyRuleWaitGroupAvailable(ctx context.Context, client *client.AliyunClient, groupId string, deadline time.Time) error {
	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Configuring", "Attaching", "Detaching"},
		[]string{"Available"},
		time.Until(deadline),
		3*time.Second,
		stateRefreshFunc(ctx, client, egressProxyRuleTypeName, groupId, describeEgressProxyRuleGroup),
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

type ruleUpdateWaitResult struct {
	object map[string]interface{}
	rule   map[string]interface{}
}

func waitForUpdatedRule(ctx context.Context, c *client.AliyunClient, groupId, id string, deadline time.Time, predicate func(rule map[string]interface{}) (bool, error)) (map[string]interface{}, map[string]interface{}, error) {
	stateConf := helper.BuildStateConf(
		[]string{"Pending"},
		[]string{"Ready"},
		time.Until(deadline),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := describeEgressProxyRuleGroup(ctx, c, egressProxyRuleTypeName, groupId)
			if err != nil {
				return nil, "", err
			}
			if status, _ := object["Status"].(string); status != "" && status != "Available" {
				return object, "Pending", nil
			}
			rule, _, found, findErr := findProxyRule(object, id)
			if findErr != nil {
				return nil, "", findErr
			}
			if !found {
				return object, "Pending", nil
			}
			matched, predicateErr := predicate(rule)
			if predicateErr != nil {
				return nil, "", predicateErr
			}
			if matched {
				return ruleUpdateWaitResult{object: object, rule: rule}, "Ready", nil
			}
			return object, "Pending", nil
		},
	)
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, nil, err
	}
	waitResult, ok := result.(ruleUpdateWaitResult)
	if !ok {
		return nil, nil, fmt.Errorf("unexpected update wait result %T", result)
	}
	return waitResult.object, waitResult.rule, nil
}

func egressProxyRuleConditionsSubset(actual, required []map[string]interface{}) bool {
	actualSet := egressProxyRuleConditionSet(actual)
	for _, condition := range required {
		if _, ok := actualSet[egressProxyRuleConditionKey(condition)]; !ok {
			return false
		}
	}
	return true
}

func egressProxyRuleConditionsDisjoint(actual, removed []map[string]interface{}) bool {
	actualSet := egressProxyRuleConditionSet(actual)
	for _, condition := range removed {
		if _, ok := actualSet[egressProxyRuleConditionKey(condition)]; ok {
			return false
		}
	}
	return true
}

func cloneRuleUpdateEntry(source map[string]interface{}) map[string]interface{} {
	cloned := make(map[string]interface{}, len(source)+1)
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}

func egressProxyRuleConditionsRequest(ctx context.Context, set types.Set) ([]map[string]interface{}, error) {
	if set.IsNull() || set.IsUnknown() {
		return nil, fmt.Errorf("conditions must be a known set")
	}
	var models []egressProxyRuleConditionModel
	if diags := set.ElementsAs(ctx, &models, false); diags.HasError() {
		return nil, fmt.Errorf("conditions is not a set of objects with condition_key, condition_operator and condition_values")
	}
	if len(models) == 0 {
		return nil, fmt.Errorf("at least one condition is required")
	}
	if len(models) > 20 {
		return nil, fmt.Errorf("at most 20 conditions are supported, got %d", len(models))
	}
	result := make([]map[string]interface{}, 0, len(models))
	seen := make(map[string]struct{})
	for i, model := range models {
		key := model.ConditionKey.ValueString()
		operator := model.ConditionOperator.ValueString()
		if key == "" || operator == "" {
			return nil, fmt.Errorf("conditions[%d] requires a non-empty condition_key and condition_operator", i)
		}
		values := make([]string, 0)
		if !model.ConditionValues.IsNull() && !model.ConditionValues.IsUnknown() {
			for _, element := range model.ConditionValues.Elements() {
				value, ok := element.(types.String)
				if !ok || value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
					return nil, fmt.Errorf("conditions[%d].condition_values entries must be known non-empty strings", i)
				}
				values = append(values, value.ValueString())
			}
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("conditions[%d].condition_values must contain at least one value", i)
		}
		identity := key + "\x00" + operator
		if _, duplicate := seen[identity]; duplicate {
			return nil, fmt.Errorf("the condition key %q and operator %q may appear only once per rule", key, operator)
		}
		seen[identity] = struct{}{}
		result = append(result, map[string]interface{}{
			"ConditionKey":      key,
			"ConditionOperator": operator,
			"ConditionValues":   values,
		})
	}
	return result, nil
}

func egressProxyRuleConditionKey(condition map[string]interface{}) string {
	key, _ := condition["ConditionKey"].(string)
	operator, _ := condition["ConditionOperator"].(string)
	values := make([]string, 0)
	switch raw := condition["ConditionValues"].(type) {
	case []interface{}:
		for _, item := range raw {
			if value, ok := item.(string); ok {
				values = append(values, value)
			}
		}
	case []string:
		values = append(values, raw...)
	}
	sort.Strings(values)
	return key + "\x00" + operator + "\x00" + strings.Join(values, "\x01")
}

func egressProxyRuleConditionSet(conditions []map[string]interface{}) map[string]struct{} {
	set := make(map[string]struct{}, len(conditions))
	for _, condition := range conditions {
		set[egressProxyRuleConditionKey(condition)] = struct{}{}
	}
	return set
}

func egressProxyRuleConditionsEqual(left, right []map[string]interface{}) bool {
	leftSet := egressProxyRuleConditionSet(left)
	rightSet := egressProxyRuleConditionSet(right)
	if len(leftSet) != len(rightSet) {
		return false
	}
	for identity := range leftSet {
		if _, ok := rightSet[identity]; !ok {
			return false
		}
	}
	return true
}

func egressProxyRuleConditionsFromRule(rule map[string]interface{}) ([]map[string]interface{}, bool, error) {
	raw, present := rule["Conditions"]
	if !present || raw == nil {
		return nil, false, nil
	}
	list, ok := raw.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("Conditions is %T, not a list", raw)
	}
	conditions := make([]map[string]interface{}, 0, len(list))
	for index, item := range list {
		condition, ok := item.(map[string]interface{})
		if !ok {
			return nil, false, fmt.Errorf("Conditions[%d] is %T, not an object", index, item)
		}
		key, ok := condition["ConditionKey"].(string)
		if !ok || key == "" {
			return nil, false, fmt.Errorf("Conditions[%d].ConditionKey is missing or not a non-empty string", index)
		}
		operator, ok := condition["ConditionOperator"].(string)
		if !ok || operator == "" {
			return nil, false, fmt.Errorf("Conditions[%d].ConditionOperator is missing or not a non-empty string", index)
		}
		rawValues, present := condition["ConditionValues"]
		if !present || rawValues == nil {
			return nil, false, fmt.Errorf("Conditions[%d].ConditionValues is missing", index)
		}
		values := make([]string, 0)
		switch typed := rawValues.(type) {
		case []interface{}:
			for valueIndex, rawValue := range typed {
				value, ok := rawValue.(string)
				if !ok || value == "" {
					return nil, false, fmt.Errorf("Conditions[%d].ConditionValues[%d] is not a non-empty string", index, valueIndex)
				}
				values = append(values, value)
			}
		case []string:
			for valueIndex, value := range typed {
				if value == "" {
					return nil, false, fmt.Errorf("Conditions[%d].ConditionValues[%d] is empty", index, valueIndex)
				}
				values = append(values, value)
			}
		default:
			return nil, false, fmt.Errorf("Conditions[%d].ConditionValues is %T, not a list", index, rawValues)
		}
		if len(values) == 0 {
			return nil, false, fmt.Errorf("Conditions[%d].ConditionValues must contain at least one value", index)
		}
		conditions = append(conditions, map[string]interface{}{
			"ConditionKey":      key,
			"ConditionOperator": operator,
			"ConditionValues":   values,
		})
	}
	return conditions, true, nil
}

func egressProxyRuleConditionDiff(oldConditions, newConditions []map[string]interface{}) ([]map[string]interface{}, []map[string]interface{}) {
	oldByKey := make(map[string]map[string]interface{}, len(oldConditions))
	for _, condition := range oldConditions {
		oldByKey[egressProxyRuleConditionKey(condition)] = condition
	}
	newByKey := make(map[string]map[string]interface{}, len(newConditions))
	for _, condition := range newConditions {
		newByKey[egressProxyRuleConditionKey(condition)] = condition
	}
	added := make([]map[string]interface{}, 0)
	for key, condition := range newByKey {
		if _, ok := oldByKey[key]; !ok {
			added = append(added, condition)
		}
	}
	removed := make([]map[string]interface{}, 0)
	for key, condition := range oldByKey {
		if _, ok := newByKey[key]; !ok {
			removed = append(removed, condition)
		}
	}
	return added, removed
}

func egressProxyRuleIdFromCreate(response map[string]interface{}, phase string, priority int64, name, action string, conditions []map[string]interface{}, preExisting map[string]struct{}) (string, error) {
	rawRules, present := response["EgressProxyRules"]
	if !present || rawRules == nil {
		return "", nil
	}
	rules, ok := rawRules.(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("EgressProxyRules is %T, not an object", rawRules)
	}
	rawPayload, present := rules[phase]
	if !present || rawPayload == nil {
		return "", nil
	}
	raw, ok := rawPayload.([]interface{})
	if !ok {
		return "", fmt.Errorf("EgressProxyRules.%s is %T, not a list", phase, rawPayload)
	}
	for index, item := range raw {
		rule, ok := item.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("EgressProxyRules.%s[%d] is %T, not an object", phase, index, item)
		}
		id := objectString(rule, "EgressProxyRuleId")
		if id == "" {
			continue
		}
		if _, existed := preExisting[id]; existed {
			continue
		}
		if intValue(rule["Priority"]) != priority {
			continue
		}
		if got := objectString(rule, "EgressProxyRuleName"); got != "" && got != name {
			continue
		}
		if got := objectString(rule, "Action"); got != "" && got != action {
			continue
		}
		actualConditions, conditionsPresent, conditionsErr := egressProxyRuleConditionsFromRule(rule)
		if conditionsErr != nil {
			return "", fmt.Errorf("EgressProxyRules.%s[%d].Conditions: %w", phase, index, conditionsErr)
		}
		// The create response may omit Conditions; when it exposes them they
		// must match the plan, while ownership still relies on the pre-create
		// baseline exclusion above.
		if conditionsPresent && !egressProxyRuleConditionsEqual(actualConditions, conditions) {
			continue
		}
		return id, nil
	}
	return "", nil
}

func egressProxyRuleFindMatchingId(object map[string]interface{}, phase string, priority int64, name, action string, conditions []map[string]interface{}, preExisting map[string]struct{}, earliestCreate time.Time) (string, error) {
	rules, err := phaseRulesChecked(object, phase)
	if err != nil {
		return "", err
	}
	var matchedIDs []string
	for _, rule := range rules {
		id := objectString(rule, "EgressProxyRuleId")
		if id == "" {
			continue
		}
		if _, existed := preExisting[id]; existed {
			// A rule that already existed before the create call cannot be
			// this call's result, regardless of its attributes or timestamp.
			continue
		}
		if intValue(rule["Priority"]) != priority || objectString(rule, "EgressProxyRuleName") != name || objectString(rule, "Action") != action {
			continue
		}
		if !earliestCreate.IsZero() {
			if created := egressProxyRuleCreateTime(rule); !created.IsZero() && created.Before(earliestCreate) {
				// A parseable CreateTime older than the create call proves the
				// rule pre-existed this operation. A missing timestamp is not
				// treated as proof either way; ownership relies on the
				// pre-create snapshot and unique semantic match.
				continue
			}
		}
		// The rule identity cannot be confirmed when the response does not
		// expose its conditions: a pre-existing rule with the same name,
		// priority and action must not be claimed as this create's result.
		actual, present, parseErr := egressProxyRuleConditionsFromRule(rule)
		if parseErr != nil {
			return "", parseErr
		}
		if !present || !egressProxyRuleConditionsEqual(actual, conditions) {
			continue
		}
		matchedIDs = append(matchedIDs, id)
	}
	if len(matchedIDs) != 1 {
		return "", nil
	}
	return matchedIDs[0], nil
}

func egressProxyRuleGroupRuleIDs(object map[string]interface{}) (map[string]struct{}, error) {
	ids := make(map[string]struct{})
	for _, phase := range []string{rulePhasePreDns, rulePhasePreRequest, rulePhasePostResponse} {
		rules, err := phaseRulesChecked(object, phase)
		if err != nil {
			return nil, err
		}
		for _, rule := range rules {
			if id := objectString(rule, "EgressProxyRuleId"); id != "" {
				ids[id] = struct{}{}
			}
		}
	}
	return ids, nil
}

// egressProxyRuleDeleteResultDeferred reports whether a DeleteEgressProxyRules
// error does not prove that the rule is still present. An absent rule or an
// uncertain outcome (timeout, transient/5xx error, undecodable response body)
// is settled by the existence waiter instead of failing immediately.
func egressProxyRuleDeleteResultDeferred(err error) bool {
	if err == nil {
		return true
	}
	if errs.IsProviderNotFound(err) || isExactErrorCode(err, ruleNotFoundCode) || isExactErrorCode(err, ruleGroupNotFoundCode) {
		return true
	}
	return egressProxyRuleWriteOutcomeUncertain(err)
}

func egressProxyRuleWriteOutcomeUncertain(err error) bool {
	if err == nil {
		return false
	}
	cause := egressProxyRuleErrorCause(err)
	if stderrors.Is(cause, client.ErrRpcRejectedResponse) || stderrors.Is(cause, client.ErrRpcRequestNotSent) {
		return false
	}
	if stderrors.Is(cause, context.DeadlineExceeded) {
		return true
	}
	if stderrors.Is(cause, client.ErrUnreadableResponse) {
		return true
	}
	class := helper.ClassifyRetryError(err, nil)
	return class == helper.RetryClassTransientInfra || class == helper.RetryClassServer5xx
}

func egressProxyRuleErrorCause(err error) error {
	cause := err
	for {
		complex, ok := cause.(*errs.ComplexError)
		if !ok || complex.Cause == nil {
			return cause
		}
		cause = complex.Cause
	}
}

func egressProxyRuleReconcileCreatedId(ctx context.Context, c *client.AliyunClient, groupId, phase string, priority int64, name, action string, conditions []map[string]interface{}, preExisting map[string]struct{}, createStart, deadline time.Time) (string, error) {
	// The pre-create snapshot is the primary ownership proof. CreateTime is
	// reported with second precision and only acts as a stale guard: a
	// parseable CreateTime earlier than this call excludes a rule, while a
	// missing timestamp can only match a baseline-excluded rule with unique
	// semantic identity and equal visible conditions.
	earliestCreate := createStart.Truncate(time.Second)
	timeout := time.Until(deadline)
	if timeout <= 0 {
		return "", nil
	}
	stateConf := helper.BuildStateConf(
		[]string{"Pending"},
		[]string{"Found"},
		timeout,
		3*time.Second,
		func() (interface{}, string, error) {
			refreshed, err := describeEgressProxyRuleGroup(ctx, c, egressProxyRuleTypeName, groupId)
			if err != nil {
				return nil, "", err
			}
			id, matchErr := egressProxyRuleFindMatchingId(refreshed, phase, priority, name, action, conditions, preExisting, earliestCreate)
			if matchErr != nil {
				return nil, "", matchErr
			}
			if id != "" {
				return id, "Found", nil
			}
			// Return a non-nil token while waiting so the SDK waiter does not
			// count the poll as a not-found result and stop after 20 checks
			// before the bounded reconciliation window elapses.
			return refreshed, "Pending", nil
		},
	)
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		var timeoutErr *retry.TimeoutError
		if stderrors.As(err, &timeoutErr) {
			if timeoutErr.LastError != nil {
				return "", timeoutErr.LastError
			}
			return "", nil
		}
		if stderrors.Is(err, context.DeadlineExceeded) {
			// Bounded waiting ended without a match; this is not a read or
			// parse failure and the caller reports the unresolved outcome.
			return "", nil
		}
		return "", err
	}
	id, _ := result.(string)
	return id, nil
}

// egressProxyRuleStateFromGroupObject maps the rule found in the rule group's
// Get response. It returns a nil model when the rule is not present, which the
// caller treats as a deleted object.
func egressProxyRuleStateFromGroupObject(ctx context.Context, object map[string]interface{}, prior *egressProxyRuleModel, id string) (*egressProxyRuleModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	rule, phase, found, findErr := findProxyRule(object, id)
	if findErr != nil {
		diags.AddError(fmt.Sprintf("Reading %s: unexpected rule group response", egressProxyRuleTypeName), findErr.Error())
		return nil, diags
	}
	if !found {
		return nil, diags
	}
	state := *prior
	state.EgressProxyRuleId = types.StringValue(id)
	groupId := objectString(object, "EgressProxyRuleGroupId")
	if groupId == "" {
		groupId = prior.EgressProxyRuleGroupId.ValueString()
	}
	state.EgressProxyRuleGroupId = types.StringValue(groupId)
	if groupId != "" {
		state.Id = types.StringValue(groupId + ":" + id)
	} else {
		state.Id = types.StringValue(id)
	}
	state.EgressProxyRuleName = types.StringValue(objectString(rule, "EgressProxyRuleName"))
	state.Description = stringState(objectString(rule, "Description"), prior.Description)
	state.Priority = types.Int64Value(intValue(rule["Priority"]))
	state.Phase = types.StringValue(phase)
	state.Action = types.StringValue(objectString(rule, "Action"))
	state.CreateTime = types.StringValue(timeString(rule, "CreateTime"))

	conditions, visible, conditionsErr := egressProxyRuleConditionsFromRule(rule)
	if conditionsErr != nil {
		diags.AddError(fmt.Sprintf("Reading %s: unexpected conditions in the rule group response", egressProxyRuleTypeName), conditionsErr.Error())
		return nil, diags
	}
	if visible {
		// A present Conditions list is authoritative, including an empty one:
		// an empty list means the remote rule currently has no conditions and
		// must surface as drift instead of being masked by the prior state.
		models := make([]egressProxyRuleConditionModel, 0, len(conditions))
		for _, condition := range conditions {
			values, _ := condition["ConditionValues"].([]string)
			valueSet, valueDiags := types.SetValueFrom(ctx, types.StringType, values)
			diags.Append(valueDiags...)
			models = append(models, egressProxyRuleConditionModel{
				ConditionKey:      types.StringValue(objectString(condition, "ConditionKey")),
				ConditionOperator: types.StringValue(objectString(condition, "ConditionOperator")),
				ConditionValues:   valueSet,
			})
		}
		conditionSet, conditionDiags := types.SetValueFrom(ctx, egressProxyRuleConditionObjectType, models)
		diags.Append(conditionDiags...)
		state.Conditions = conditionSet
	} else {
		// Keep the planned/prior conditions only when the response omits the
		// Conditions member entirely.
		state.Conditions = prior.Conditions
	}
	return &state, diags
}

func egressProxyRuleIdFromState(state egressProxyRuleModel) string {
	if id := state.EgressProxyRuleId.ValueString(); id != "" {
		return id
	}
	id := state.Id.ValueString()
	if index := strings.LastIndex(id, ":"); index >= 0 && index+1 < len(id) {
		return id[index+1:]
	}
	return id
}

func egressProxyRuleCreateTime(rule map[string]interface{}) time.Time {
	formatted := timeString(rule, "CreateTime")
	if formatted == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(time.RFC3339, formatted)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func findProxyRule(object map[string]interface{}, ruleId string) (map[string]interface{}, string, bool, error) {
	for _, phase := range []string{rulePhasePreDns, rulePhasePreRequest, rulePhasePostResponse} {
		rules, err := phaseRulesChecked(object, phase)
		if err != nil {
			return nil, "", false, err
		}
		for _, rule := range rules {
			if objectString(rule, "EgressProxyRuleId") == ruleId {
				return rule, phase, true, nil
			}
		}
	}
	return nil, "", false, nil
}

func phaseRulesChecked(object map[string]interface{}, phase string) ([]map[string]interface{}, error) {
	result := make([]map[string]interface{}, 0)
	rawRules, present := object["EgressProxyRules"]
	if !present || rawRules == nil {
		return result, nil
	}
	rules, ok := rawRules.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("EgressProxyRules is %T, not an object", rawRules)
	}
	rawPhase, present := rules[phase]
	if !present || rawPhase == nil {
		return result, nil
	}
	raw, ok := rawPhase.([]interface{})
	if !ok {
		return nil, fmt.Errorf("EgressProxyRules.%s is %T, not a list", phase, rawPhase)
	}
	for index, item := range raw {
		rule, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("EgressProxyRules.%s[%d] is %T, not an object", phase, index, item)
		}
		result = append(result, rule)
	}
	return result, nil
}

func intValue(value interface{}) int64 {
	switch typed := value.(type) {
	case float64:
		return int64(typed)
	case int64:
		return typed
	case int:
		return int64(typed)
	case int32:
		return int64(typed)
	}
	return 0
}
