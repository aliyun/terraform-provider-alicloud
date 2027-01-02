package epg

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const egressProxyConfigurationRuleGroupAttachmentTypeName = "alicloud_epg_egress_proxy_configuration_rule_group_attachment"

const ruleGroupAlreadyAssociatedCode = "ResourceAlreadyAssociated.EgressProxyRuleGroup"

const (
	attachmentReconcilePending   = "Pending"
	attachmentReconcileConfirmed = "Confirmed"
	attachmentReconcileMismatch  = "Mismatch"
)

var (
	attachmentReconcileTimeout = 2 * time.Minute
	attachmentReconcileDelay   = time.Second
	attachmentReconcilePoll    = 2 * time.Second
)

var (
	_ resource.Resource                = &egressProxyConfigurationRuleGroupAttachmentResource{}
	_ resource.ResourceWithImportState = &egressProxyConfigurationRuleGroupAttachmentResource{}
	_ resource.ResourceWithModifyPlan  = &egressProxyConfigurationRuleGroupAttachmentResource{}
)

func NewEgressProxyConfigurationRuleGroupAttachmentResource() resource.Resource {
	return &egressProxyConfigurationRuleGroupAttachmentResource{}
}

type egressProxyConfigurationRuleGroupAttachmentResource struct {
	fwadapt.ResourceBase
}

type egressProxyConfigurationRuleGroupAttachmentModel struct {
	Id                         types.String   `tfsdk:"id"`
	Timeouts                   timeouts.Value `tfsdk:"timeouts"`
	EgressProxyConfigurationId types.String   `tfsdk:"egress_proxy_configuration_id"`
	EgressProxyRuleGroupId     types.String   `tfsdk:"egress_proxy_rule_group_id"`
	Priority                   types.Int64    `tfsdk:"priority"`
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = egressProxyConfigurationRuleGroupAttachmentTypeName
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an attachment between an Egress Proxy Configuration and an Egress Proxy Rule Group for the EPG product. The attachment is identified by the configuration ID and the rule group ID.",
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
				Description: "The ID of the attachment, formatted as `<egress_proxy_configuration_id>:<egress_proxy_rule_group_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_configuration_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the egress proxy configuration to attach the rule group to. It cannot be changed after creation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"egress_proxy_rule_group_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the egress proxy rule group to attach. It cannot be changed after creation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"priority": schema.Int64Attribute{
				Required:    true,
				Description: "The priority of the rule group in the configuration. Valid values: 1 to 1000. A smaller value means a higher priority; each rule group attached to the same configuration must use a unique priority. Changing it updates the priority of the attachment in place without detaching the rule group.",
				Validators: []validator.Int64{
					int64validator.Between(1, 1000),
				},
			},
		},
	}
}

func egressProxyConfigurationRuleGroupAttachmentId(configurationId, groupId string) string {
	return configurationId + ":" + groupId
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan egressProxyConfigurationRuleGroupAttachmentModel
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

	configurationId := plan.EgressProxyConfigurationId.ValueString()
	groupId := plan.EgressProxyRuleGroupId.ValueString()
	id := egressProxyConfigurationRuleGroupAttachmentId(configurationId, groupId)
	existingConfiguration, describeErr := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
	if describeErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling GetEgressProxyConfigurationAttribute", egressProxyConfigurationRuleGroupAttachmentTypeName),
			describeErr.Error(),
		)
		return
	}
	duplicateGroup, priorityConflictGroup := "", ""
	plannedPriority := plan.Priority.ValueInt64()
	if raw, ok := existingConfiguration["RuleGroups"].([]interface{}); ok {
		for _, item := range raw {
			group, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			existingGroupId := objectString(group, "EgressProxyRuleGroupId")
			if existingGroupId == "" {
				continue
			}
			if existingGroupId == groupId {
				duplicateGroup = existingGroupId
				break
			}
			if priorityConflictGroup == "" && intValue(group["Priority"]) == plannedPriority {
				priorityConflictGroup = existingGroupId
			}
		}
	}
	if duplicateGroup != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: rule group already attached", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The rule group %s is already attached to configuration %s; import the existing attachment instead of creating a duplicate resource", groupId, configurationId),
		)
		return
	}
	if priorityConflictGroup != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: priority already in use", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The priority %d is already used by rule group %s attached to configuration %s; each rule group attached to the same configuration must use a unique priority", plannedPriority, priorityConflictGroup, configurationId),
		)
		return
	}
	// Attach only the new rule group: the API rejects already-associated
	// groups (ResourceAlreadyAssociated guard) and keeps existing associations.
	attachGroups := []map[string]interface{}{
		{
			"EgressProxyRuleGroupId": groupId,
			"Priority":               plan.Priority.ValueInt64(),
		},
	}
	// Persist the full identity before the write so an ambiguous or failed
	// create remains trackable and can be cleaned up by Delete.
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_configuration_id"), types.StringValue(configurationId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_rule_group_id"), types.StringValue(groupId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("priority"), types.Int64Value(plan.Priority.ValueInt64()))...)
	request := map[string]interface{}{
		"EgressProxyConfigurationId": configurationId,
		"EgressProxyRuleGroups":      attachGroups,
		"ClientToken":                helper.BuildClientToken("AttachEgressProxyRuleGroupsToConfiguration"),
	}
	var object map[string]interface{}
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, "AttachEgressProxyRuleGroupsToConfiguration", request, true, configurationAttachTransientCodes...); err != nil {
		if isExactErrorCode(err, ruleGroupAlreadyAssociatedCode) {
			// Existing association is not ours: do not leave a tracked identity
			// whose destroy would detach a binding this create never made.
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: rule group already attached", egressProxyConfigurationRuleGroupAttachmentTypeName),
				fmt.Sprintf("The rule group %s is already attached to configuration %s; import the existing attachment instead of creating a duplicate resource. Details: %s", groupId, configurationId, err.Error()),
			)
			return
		}
		if !client.RpcWriteOutcomeUnknown(opCtx, err) {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling AttachEgressProxyRuleGroupsToConfiguration", egressProxyConfigurationRuleGroupAttachmentTypeName),
				err.Error(),
			)
			return
		}
		// The attach result is unknown (timeout, lost response or exhausted
		// transient retries), so the write may still be landing in the
		// background: Attach is asynchronous and the configuration can report
		// Configuring while the target group is not visible yet. Reconcile with
		// a bounded poll that treats absence while the operation may still be
		// running as pending, and decide ownership only after the planned
		// binding is confirmed or another binding for the group is observed.
		reconciled, reconcileErr := egressProxyConfigurationRuleGroupAttachmentReconcileAttach(ctx, r.Meta(), configurationId, groupId, plan.Priority.ValueInt64())
		if reconcileErr != nil {
			if errs.IsProviderNotFound(reconcileErr) {
				resp.State.RemoveResource(ctx)
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling AttachEgressProxyRuleGroupsToConfiguration", egressProxyConfigurationRuleGroupAttachmentTypeName),
					fmt.Sprintf("%s (the configuration %s no longer exists while reconciling the attachment; the tentative identity was discarded)", err.Error(), configurationId),
				)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: the attach outcome remains unconfirmed", egressProxyConfigurationRuleGroupAttachmentTypeName),
				fmt.Sprintf("%s (the attach result stayed unknown after the bounded %s reconciliation window: %s; the tentative identity %s is kept so a later refresh or destroy can reconcile or clean up the attachment)", err.Error(), attachmentReconcileTimeout, reconcileErr.Error(), id),
			)
			return
		}
		if priority, found := egressProxyConfigurationFindRuleGroup(reconciled, groupId); !found || priority != plan.Priority.ValueInt64() {
			// A different binding for the rule group was confirmed (or the group
			// is not attached as planned after convergence): this create does
			// not own the relationship, so drop the tentative identity and never
			// detach an association it did not make.
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling AttachEgressProxyRuleGroupsToConfiguration", egressProxyConfigurationRuleGroupAttachmentTypeName),
				fmt.Sprintf("%s (the rule group is attached with a different priority than the requested priority %d; the tentative identity was discarded)", err.Error(), plan.Priority.ValueInt64()),
			)
			return
		}
		object = reconciled
	} else {
		if err := egressProxyConfigurationRuleGroupAttachmentWaitAttached(opCtx, r.Meta(), configurationId, groupId, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: waiting for the rule group to be attached", egressProxyConfigurationRuleGroupAttachmentTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			return
		}
		var readErr error
		object, readErr = describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
		if readErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s after create", egressProxyConfigurationRuleGroupAttachmentTypeName),
				readErr.Error(),
			)
			return
		}
	}
	state, stateDiags := egressProxyConfigurationRuleGroupAttachmentStateFromObject(object, &plan, id, configurationId, groupId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The rule group %s is not present in the configuration %s after attach", groupId, configurationId),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func egressProxyConfigurationRuleGroupAttachmentWaitAttached(ctx context.Context, c *client.AliyunClient, configurationId, groupId string, deadline time.Time) error {
	stateConf := helper.BuildStateConf(
		[]string{"Attaching"},
		[]string{"Attached"},
		time.Until(deadline),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := describeEgressProxyConfiguration(ctx, c, egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return nil, "", fmt.Errorf("the egress proxy configuration %s is not found while waiting for the attachment", configurationId)
				}
				return nil, "", err
			}
			if _, found := egressProxyConfigurationFindRuleGroup(object, groupId); !found {
				return object, "Attaching", nil
			}
			status := objectString(object, "Status")
			if status == "" || status == "Available" {
				return object, "Attached", nil
			}
			return object, "Attaching", nil
		},
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func egressProxyConfigurationRuleGroupAttachmentReconcileAttach(ctx context.Context, c *client.AliyunClient, configurationId, groupId string, priority int64) (map[string]interface{}, error) {
	reconcileCtx, cancel := context.WithTimeout(ctx, attachmentReconcileTimeout)
	defer cancel()
	stateConf := helper.BuildStateConf(
		[]string{attachmentReconcilePending},
		[]string{attachmentReconcileConfirmed, attachmentReconcileMismatch},
		attachmentReconcileTimeout,
		attachmentReconcileDelay,
		func() (interface{}, string, error) {
			object, err := describeEgressProxyConfiguration(reconcileCtx, c, egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
			if err != nil {
				return nil, "", err
			}
			observedPriority, found := egressProxyConfigurationFindRuleGroup(object, groupId)
			if !found {
				return object, attachmentReconcilePending, nil
			}
			status := objectString(object, "Status")
			if status != "" && status != "Available" {
				return object, attachmentReconcilePending, nil
			}
			if observedPriority != priority {
				return object, attachmentReconcileMismatch, nil
			}
			return object, attachmentReconcileConfirmed, nil
		},
	)
	stateConf.PollInterval = attachmentReconcilePoll
	stateConf.MinTimeout = attachmentReconcilePoll
	result, err := stateConf.WaitForStateContext(reconcileCtx)
	if err != nil {
		return nil, err
	}
	object, ok := result.(map[string]interface{})
	if !ok || object == nil {
		return nil, fmt.Errorf("the configuration %s returned no readable state while reconciling the attachment", configurationId)
	}
	return object, nil
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state egressProxyConfigurationRuleGroupAttachmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	configurationId := state.EgressProxyConfigurationId.ValueString()
	groupId := state.EgressProxyRuleGroupId.ValueString()
	if configurationId == "" || groupId == "" {
		return
	}

	object, err := describeEgressProxyConfiguration(ctx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEgressProxyConfigurationAttribute", egressProxyConfigurationRuleGroupAttachmentTypeName),
			err.Error(),
		)
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = egressProxyConfigurationRuleGroupAttachmentId(configurationId, groupId)
	}
	next, stateDiags := egressProxyConfigurationRuleGroupAttachmentStateFromObject(object, &state, id, configurationId, groupId)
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

func (r *egressProxyConfigurationRuleGroupAttachmentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state egressProxyConfigurationRuleGroupAttachmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	configurationId := plan.EgressProxyConfigurationId.ValueString()
	groupId := plan.EgressProxyRuleGroupId.ValueString()
	priority := plan.Priority.ValueInt64()
	if configurationId == "" || groupId == "" {
		return
	}
	if plan.EgressProxyConfigurationId.Equal(state.EgressProxyConfigurationId) &&
		plan.EgressProxyRuleGroupId.Equal(state.EgressProxyRuleGroupId) &&
		plan.Priority.Equal(state.Priority) {
		return
	}
	object, err := describeEgressProxyConfiguration(ctx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Planning %s: checking rule group priorities", egressProxyConfigurationRuleGroupAttachmentTypeName),
			err.Error(),
		)
		return
	}
	sameBinding := plan.EgressProxyConfigurationId.Equal(state.EgressProxyConfigurationId) &&
		plan.EgressProxyRuleGroupId.Equal(state.EgressProxyRuleGroupId)
	if sameBinding {
		if _, attached := egressProxyConfigurationFindRuleGroup(object, groupId); !attached {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Planning %s: rule group is not attached", egressProxyConfigurationRuleGroupAttachmentTypeName),
				fmt.Sprintf("The rule group %s is not attached to configuration %s, so its priority cannot be updated in place; import or recreate the attachment", groupId, configurationId),
			)
			return
		}
		if conflictGroupId := egressProxyConfigurationFindPriorityConflict(object, groupId, "", priority); conflictGroupId != "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Planning %s: priority already in use", egressProxyConfigurationRuleGroupAttachmentTypeName),
				fmt.Sprintf("The priority %d is already used by rule group %s attached to configuration %s; each rule group attached to the same configuration must use a unique priority", priority, conflictGroupId, configurationId),
			)
		}
		return
	}
	if _, found := egressProxyConfigurationFindRuleGroup(object, groupId); found {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Planning %s: rule group already attached", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The rule group %s is already attached to configuration %s; import the existing attachment instead of replacing with a duplicate", groupId, configurationId),
		)
		return
	}
	replacingGroupId := ""
	if plan.EgressProxyConfigurationId.Equal(state.EgressProxyConfigurationId) {
		replacingGroupId = state.EgressProxyRuleGroupId.ValueString()
	}
	if conflictGroupId := egressProxyConfigurationFindPriorityConflict(object, groupId, replacingGroupId, priority); conflictGroupId != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Planning %s: priority already in use", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The priority %d is already used by rule group %s attached to configuration %s; each rule group attached to the same configuration must use a unique priority, and replacing the attachment would detach the existing binding before the conflicting priority fails", priority, conflictGroupId, configurationId),
		)
	}
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state egressProxyConfigurationRuleGroupAttachmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	configurationId := plan.EgressProxyConfigurationId.ValueString()
	groupId := plan.EgressProxyRuleGroupId.ValueString()
	if configurationId == "" || groupId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid identity", egressProxyConfigurationRuleGroupAttachmentTypeName),
			"The egress proxy configuration ID and rule group ID must not be empty.",
		)
		return
	}
	if !plan.EgressProxyConfigurationId.Equal(state.EgressProxyConfigurationId) || !plan.EgressProxyRuleGroupId.Equal(state.EgressProxyRuleGroupId) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: identity change requires replacement", egressProxyConfigurationRuleGroupAttachmentTypeName),
			"Changing egress_proxy_configuration_id or egress_proxy_rule_group_id must replace the attachment; it cannot be updated in place.",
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

	id := state.Id.ValueString()
	if id == "" {
		id = egressProxyConfigurationRuleGroupAttachmentId(configurationId, groupId)
	}
	currentObject, err := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling GetEgressProxyConfigurationAttribute", egressProxyConfigurationRuleGroupAttachmentTypeName),
			err.Error(),
		)
		return
	}
	currentPriority, attached := egressProxyConfigurationFindRuleGroup(currentObject, groupId)
	if !attached {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: rule group is not attached", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The rule group %s is not attached to configuration %s; the priority of an attachment can only be updated in place while it is attached", groupId, configurationId),
		)
		return
	}
	priority := plan.Priority.ValueInt64()
	if conflictGroupId := egressProxyConfigurationFindPriorityConflict(currentObject, groupId, "", priority); conflictGroupId != "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: priority already in use", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The priority %d is already used by rule group %s attached to configuration %s; each rule group attached to the same configuration must use a unique priority", priority, conflictGroupId, configurationId),
		)
		return
	}
	if currentPriority == priority {
		next, stateDiags := egressProxyConfigurationRuleGroupAttachmentStateFromObject(currentObject, &plan, id, configurationId, groupId)
		resp.Diagnostics.Append(stateDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		if next == nil {
			resp.State.RemoveResource(opCtx)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
		return
	}

	request := map[string]interface{}{
		"EgressProxyConfigurationId": configurationId,
		"ClientToken":                helper.BuildClientToken("UpdateEgressProxyConfigurationAttribute"),
		"EgressProxyRuleGroups": []map[string]interface{}{
			{
				"EgressProxyRuleGroupId": groupId,
				"Priority":               priority,
			},
		},
	}
	readBackAfterFailure := func(cause error, stage string) {
		readCtx, cancelRead := context.WithTimeout(context.WithoutCancel(opCtx), time.Minute)
		defer cancelRead()
		object, readErr := describeEgressProxyConfiguration(readCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
		if readErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: %s", egressProxyConfigurationRuleGroupAttachmentTypeName, stage),
				fmt.Sprintf("%s; reading the configuration after the failure also failed: %s", cause.Error(), readErr.Error()),
			)
			return
		}
		next, stateDiags := egressProxyConfigurationRuleGroupAttachmentStateFromObject(object, &plan, id, configurationId, groupId)
		resp.Diagnostics.Append(stateDiags...)
		if stateDiags.HasError() {
			return
		}
		if next == nil {
			resp.State.RemoveResource(readCtx)
		} else {
			resp.Diagnostics.Append(resp.State.Set(readCtx, next)...)
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: %s", egressProxyConfigurationRuleGroupAttachmentTypeName, stage), cause.Error())
	}
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, "UpdateEgressProxyConfigurationAttribute", request, true, configurationAttachTransientCodes...); err != nil {
		readBackAfterFailure(err, "calling UpdateEgressProxyConfigurationAttribute")
		return
	}
	if err := egressProxyConfigurationWaitAvailable(opCtx, r.Meta(), configurationId, deadline); err != nil {
		readBackAfterFailure(err, "waiting for status Available after updating the priority")
		return
	}
	object, err := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", egressProxyConfigurationRuleGroupAttachmentTypeName),
			err.Error(),
		)
		return
	}
	actualPriority, attached := egressProxyConfigurationFindRuleGroup(object, groupId)
	conflictGroupId := egressProxyConfigurationFindPriorityConflict(object, groupId, "", priority)
	if !attached || actualPriority != priority || conflictGroupId != "" {
		next, stateDiags := egressProxyConfigurationRuleGroupAttachmentStateFromObject(object, &plan, id, configurationId, groupId)
		resp.Diagnostics.Append(stateDiags...)
		if !stateDiags.HasError() {
			if next == nil {
				resp.State.RemoveResource(opCtx)
			} else {
				resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
			}
		}
		detail := fmt.Sprintf("the rule group %s is not attached with the planned priority %d after Available: got priority %d (attached=%t), full mapping %v", groupId, priority, actualPriority, attached, egressProxyConfigurationRuleGroupPriorityMap(object))
		if conflictGroupId != "" {
			detail = fmt.Sprintf("%s; the priority %d is also used by rule group %s", detail, priority, conflictGroupId)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: verifying the rule group priority after update", egressProxyConfigurationRuleGroupAttachmentTypeName),
			detail,
		)
		return
	}
	next, stateDiags := egressProxyConfigurationRuleGroupAttachmentStateFromObject(object, &plan, id, configurationId, groupId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if next == nil {
		resp.State.RemoveResource(opCtx)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", egressProxyConfigurationRuleGroupAttachmentTypeName),
			fmt.Sprintf("The rule group %s is not present in the configuration %s after update", groupId, configurationId),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state egressProxyConfigurationRuleGroupAttachmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	configurationId := state.EgressProxyConfigurationId.ValueString()
	groupId := state.EgressProxyRuleGroupId.ValueString()
	if configurationId == "" || groupId == "" {
		resp.State.RemoveResource(ctx)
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

	object, err := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling GetEgressProxyConfigurationAttribute", egressProxyConfigurationRuleGroupAttachmentTypeName),
			err.Error(),
		)
		return
	}
	if _, found := egressProxyConfigurationFindRuleGroup(object, groupId); !found {
		return
	}

	request := map[string]interface{}{
		"EgressProxyConfigurationId": configurationId,
		"EgressProxyRuleGroupIds":    []string{groupId},
		"ClientToken":                helper.BuildClientToken("DetachEgressProxyRuleGroupsFromConfiguration"),
	}
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, "DetachEgressProxyRuleGroupsFromConfiguration", request, true, configurationAttachTransientCodes...); err != nil {
		if !errs.IsProviderNotFound(err) && !isExactErrorCode(err, configurationNotFoundCode) && !isExactErrorCode(err, ruleGroupNotFoundCode) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DetachEgressProxyRuleGroupsFromConfiguration", egressProxyConfigurationRuleGroupAttachmentTypeName),
				err.Error(),
			)
			return
		}
	}

	stateConf := helper.BuildStateConf(
		[]string{"Detaching"},
		[]string{},
		time.Until(deadline),
		3*time.Second,
		func() (interface{}, string, error) {
			object, err := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationRuleGroupAttachmentTypeName, configurationId)
			if err != nil {
				if errs.IsProviderNotFound(err) {
					return nil, "", nil
				}
				return nil, "", err
			}
			if _, found := egressProxyConfigurationFindRuleGroup(object, groupId); !found {
				return nil, "", nil
			}
			return object, "Detaching", nil
		},
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the rule group to be detached", egressProxyConfigurationRuleGroupAttachmentTypeName),
			errs.WrapErrorf(err, errs.IdMsg, configurationId+":"+groupId).Error(),
		)
		return
	}
}

func (r *egressProxyConfigurationRuleGroupAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || strings.Contains(parts[1], ":") {
		resp.Diagnostics.AddError(
			"Invalid import ID for "+egressProxyConfigurationRuleGroupAttachmentTypeName,
			fmt.Sprintf("Expected `<egress_proxy_configuration_id>:<egress_proxy_rule_group_id>`, got %q.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(req.ID))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_configuration_id"), types.StringValue(parts[0]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_rule_group_id"), types.StringValue(parts[1]))...)
}

// egressProxyConfigurationFindRuleGroup returns the priority of a rule group in
// a configuration's Get response and whether the attachment is present.
func egressProxyConfigurationFindRuleGroup(object map[string]interface{}, groupId string) (int64, bool) {
	raw, ok := object["RuleGroups"].([]interface{})
	if !ok {
		return 0, false
	}
	for _, item := range raw {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if objectString(group, "EgressProxyRuleGroupId") == groupId {
			return intValue(group["Priority"]), true
		}
	}
	return 0, false
}

// egressProxyConfigurationFindPriorityConflict returns the ID of another rule
// group already attached to the configuration with the given priority. The
// plan's own group and a binding being replaced in the same configuration are
// excluded because only a replacement detaches the old binding before creating
// the new one.
func egressProxyConfigurationFindPriorityConflict(object map[string]interface{}, groupId, replacingGroupId string, priority int64) string {
	raw, ok := object["RuleGroups"].([]interface{})
	if !ok {
		return ""
	}
	for _, item := range raw {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		existingGroupId := objectString(group, "EgressProxyRuleGroupId")
		if existingGroupId == "" || existingGroupId == groupId || (replacingGroupId != "" && existingGroupId == replacingGroupId) {
			continue
		}
		if intValue(group["Priority"]) == priority {
			return existingGroupId
		}
	}
	return ""
}

func egressProxyConfigurationRuleGroupPriorityMap(object map[string]interface{}) map[string]int64 {
	priorities := make(map[string]int64)
	raw, ok := object["RuleGroups"].([]interface{})
	if !ok {
		return priorities
	}
	for _, item := range raw {
		group, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		existingGroupId := objectString(group, "EgressProxyRuleGroupId")
		if existingGroupId == "" {
			continue
		}
		priorities[existingGroupId] = intValue(group["Priority"])
	}
	return priorities
}

func egressProxyConfigurationRuleGroupAttachmentStateFromObject(object map[string]interface{}, prior *egressProxyConfigurationRuleGroupAttachmentModel, id, configurationId, groupId string) (*egressProxyConfigurationRuleGroupAttachmentModel, diag.Diagnostics) {
	priority, found := egressProxyConfigurationFindRuleGroup(object, groupId)
	if !found {
		return nil, nil
	}
	state := *prior
	state.Id = types.StringValue(id)
	state.EgressProxyConfigurationId = types.StringValue(configurationId)
	state.EgressProxyRuleGroupId = types.StringValue(groupId)
	state.Priority = types.Int64Value(priority)
	return &state, nil
}
