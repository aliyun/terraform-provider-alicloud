package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	tea "github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

const detectionRuleTypeName = "alicloud_threat_detection_detection_rule"

var (
	_ resource.Resource                = &detectionRuleResource{}
	_ resource.ResourceWithImportState = &detectionRuleResource{}
)

func NewDetectionRuleResource() resource.Resource {
	return &detectionRuleResource{}
}

type detectionRuleResource struct {
	fwadapt.ResourceBase
}

type detectionRuleResourceModel struct {
	Id                           types.String            `tfsdk:"id"`
	Timeouts                     frameworktimeouts.Value `tfsdk:"timeouts"`
	DetectionRuleName            types.String            `tfsdk:"detection_rule_name"`
	DetectionRuleDescription     types.String            `tfsdk:"detection_rule_description"`
	DetectionRuleType            types.String            `tfsdk:"detection_rule_type"`
	DetectionRuleStatus          types.String            `tfsdk:"detection_rule_status"`
	DetectionExpressionType      types.String            `tfsdk:"detection_expression_type"`
	AlertType                    types.String            `tfsdk:"alert_type"`
	AlertLevel                   types.String            `tfsdk:"alert_level"`
	AlertThresholdPeriod         types.String            `tfsdk:"alert_threshold_period"`
	AlertThresholdCount          types.Int64             `tfsdk:"alert_threshold_count"`
	AlertThresholdGroup          types.String            `tfsdk:"alert_threshold_group"`
	AlertTypeMapping             types.String            `tfsdk:"alert_type_mapping"`
	AlertLevelMapping            types.String            `tfsdk:"alert_level_mapping"`
	AlertAttCkMapping            types.String            `tfsdk:"alert_att_ck_mapping"`
	ScheduleMaxRetries           types.Int64             `tfsdk:"schedule_max_retries"`
	ScheduleMaxTimeout           types.Int64             `tfsdk:"schedule_max_timeout"`
	DetectionRuleTemplateId      types.String            `tfsdk:"detection_rule_template_id"`
	DetectionRuleTemplateVersion types.String            `tfsdk:"detection_rule_template_version"`
}

func (r *detectionRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = detectionRuleTypeName
}

func (r *detectionRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection detection rule resource. The rule is created from a detection rule template and manages the rule metadata and alert settings that the service returns.",
		Blocks: map[string]schema.Block{
			"timeouts": frameworktimeouts.Block(ctx, frameworktimeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the detection rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"detection_rule_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the detection rule. The name is up to 128 characters long.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 128),
				},
			},
			"detection_rule_description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the detection rule. The description is up to 2000 characters long and must be non-empty when configured.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 2000),
				},
			},
			"detection_rule_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(detectionRuleTypeCustom),
				Description: "The type of the detection rule. Only `custom` is supported because rules are created from a custom rule template.",
				Validators: []validator.String{
					stringvalidator.OneOf(detectionRuleTypeCustom),
				},
			},
			"detection_rule_status": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The status of the detection rule. Valid values: `enabled`, `disabled`, `testing`. Rules are created disabled before the desired status is applied. Enabled rules are disabled for modification and restored afterward.",
				Validators: []validator.String{
					stringvalidator.OneOf("enabled", "disabled", "testing"),
				},
			},
			"detection_expression_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The expression type of the detection rule. Valid values: `sql`, `playbook`, `graphical`. The value is inherited from the rule template when omitted.",
				Validators: []validator.String{
					stringvalidator.OneOf("sql", "playbook", "graphical"),
				},
			},
			"alert_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The alert type of the detection rule, for example `WebShell`. It must be non-empty when configured. Removing this argument retains the current service value.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"alert_level": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The alert severity level. Valid values: `1` (informational), `2` (low), `3` (medium), `4` (high), `5` (critical). Removing this argument retains the current service value.",
				Validators: []validator.String{
					stringvalidator.OneOf("1", "2", "3", "4", "5"),
				},
			},
			"alert_threshold_period": schema.StringAttribute{
				Required:    true,
				Description: "The alert threshold period, for example `5m`.",
			},
			"alert_threshold_count": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The alert threshold count. The value is inherited from the rule template when available; otherwise it may be absent from read results.",
			},
			"alert_threshold_group": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The alert threshold fields as a JSON string array, for example `[\"alert_type\",\"ip\"]`. The value is inherited from the rule template when available; otherwise it may be absent from read results. It must be non-empty when configured.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"alert_type_mapping": schema.StringAttribute{
				Optional:    true,
				Description: "The alert type mapping of the detection rule. It must be non-empty when configured.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"alert_level_mapping": schema.StringAttribute{
				Optional:    true,
				Description: "The alert level mapping of the detection rule. It must be non-empty when configured.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"alert_att_ck_mapping": schema.StringAttribute{
				Optional:    true,
				Description: "The MITRE ATT&CK technique mapping of the detection rule. It must be non-empty when configured.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"schedule_max_retries": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The maximum number of retries of the scheduling task. Valid values: `1` to `100`. Removing this argument retains the current service value.",
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"schedule_max_timeout": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The timeout of the scheduling task, in seconds. Valid values: `60` to `1800`. Removing this argument retains the current service value.",
				Validators: []validator.Int64{
					int64validator.Between(60, 1800),
				},
			},
			"detection_rule_template_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the detection rule template the rule is created from, for example `apt_shell_execution`. Changing this attribute creates a new rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"detection_rule_template_version": schema.StringAttribute{
				Required:    true,
				Description: "The version of the detection rule template, for example `v1.0.0`. Changing this attribute creates a new rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *detectionRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan detectionRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	service := NewService(r.Meta())
	request := detectionRuleRequestBase(service.DetectionRuleRegion())
	request["DetectionRuleName"] = plan.DetectionRuleName.ValueString()
	request["DetectionRuleType"] = plan.DetectionRuleType.ValueString()
	request["DetectionRuleTemplateId"] = plan.DetectionRuleTemplateId.ValueString()
	request["DetectionRuleTemplateVersion"] = plan.DetectionRuleTemplateVersion.ValueString()
	request["AlertThresholdPeriod"] = plan.AlertThresholdPeriod.ValueString()
	detectionRulePutString(request, "DetectionRuleDescription", plan.DetectionRuleDescription)
	request["DetectionRuleStatus"] = "disabled"
	detectionRulePutString(request, "DetectionExpressionType", plan.DetectionExpressionType)
	detectionRulePutString(request, "AlertType", plan.AlertType)
	detectionRulePutString(request, "AlertLevel", plan.AlertLevel)
	detectionRulePutInt64(request, "AlertThresholdCount", plan.AlertThresholdCount)
	detectionRulePutString(request, "AlertThresholdGroup", plan.AlertThresholdGroup)
	detectionRulePutString(request, "AlertTypeMapping", plan.AlertTypeMapping)
	detectionRulePutString(request, "AlertLevelMapping", plan.AlertLevelMapping)
	detectionRulePutString(request, "AlertAttCkMapping", plan.AlertAttCkMapping)
	detectionRulePutInt64(request, "ScheduleMaxRetries", plan.ScheduleMaxRetries)
	detectionRulePutInt64(request, "ScheduleMaxTimeout", plan.ScheduleMaxTimeout)

	id, err := service.CreateDetectionRule(opCtx, request)
	if err != nil {
		if detectionRuleWriteOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateDetectionRule", detectionRuleTypeName),
				detectionRuleUnknownCreateDiagnostic(err, plan),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateDetectionRule", detectionRuleTypeName),
			err.Error(),
		)
		return
	}

	// Persist the allocated identity before the read-back so a timeout or
	// cancellation does not lose the rule that was already created.
	tracked := plan
	tracked.Id = types.StringValue(id)
	tracked.DetectionRuleStatus = types.StringValue("disabled")
	detectionRuleNullUnknown(&tracked)
	resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, diagnostics := detectionRuleWaitVisible(opCtx, service, id)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	state := detectionRuleState(rule)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	desiredStatus := plan.DetectionRuleStatus.ValueString()
	if desiredStatus != "" && desiredStatus != fmt.Sprint(rule["DetectionRuleStatus"]) {
		templateRule, err := service.DetectDetectionRuleTemplate(opCtx, plan.DetectionRuleTemplateId.ValueString(), plan.DetectionRuleTemplateVersion.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: reading the rule template for status transition", detectionRuleTypeName), err.Error())
			return
		}
		if templateRule == nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: reading the rule template for status transition", detectionRuleTypeName), "The detection rule template no longer exists")
			return
		}
		rule, err = detectionRuleTransitionStatus(opCtx, service, rule, templateRule, desiredStatus)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Creating %s: applying detection_rule_status", detectionRuleTypeName), err.Error())
			return
		}
		state = detectionRuleState(rule)
		state.Timeouts = plan.Timeouts
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	}
}

func detectionRuleTransitionStatus(ctx context.Context, service *Service, current, template map[string]interface{}, status string) (map[string]interface{}, error) {
	model := detectionRuleState(current)
	id := model.Id.ValueString()
	if id == "" {
		return nil, fmt.Errorf("cannot transition detection rule status without an ID")
	}
	request := detectionRuleRequestBase(service.DetectionRuleRegion())
	request["DetectionRuleId"] = id
	request["DetectionRuleType"] = model.DetectionRuleType.ValueString()
	request["DetectionRuleTemplateId"] = model.DetectionRuleTemplateId.ValueString()
	request["DetectionRuleTemplateVersion"] = model.DetectionRuleTemplateVersion.ValueString()
	request["DetectionRuleName"] = model.DetectionRuleName.ValueString()
	request["DetectionRuleStatus"] = status
	request["AlertThresholdPeriod"] = model.AlertThresholdPeriod.ValueString()
	detectionRulePutString(request, "DetectionRuleDescription", model.DetectionRuleDescription)
	detectionRulePutString(request, "DetectionExpressionType", model.DetectionExpressionType)
	detectionRulePutString(request, "AlertType", model.AlertType)
	detectionRulePutString(request, "AlertLevel", model.AlertLevel)
	detectionRulePutInt64(request, "AlertThresholdCount", model.AlertThresholdCount)
	detectionRulePutString(request, "AlertThresholdGroup", model.AlertThresholdGroup)
	detectionRulePutString(request, "AlertTypeMapping", model.AlertTypeMapping)
	detectionRulePutString(request, "AlertLevelMapping", model.AlertLevelMapping)
	detectionRulePutString(request, "AlertAttCkMapping", model.AlertAttCkMapping)
	detectionRulePutInt64(request, "ScheduleMaxRetries", model.ScheduleMaxRetries)
	detectionRulePutInt64(request, "ScheduleMaxTimeout", model.ScheduleMaxTimeout)

	managedRequest := detectionRuleCopyRequest(request)
	if err := detectionRulePreserveUpdateFields(request, current, template); err != nil {
		return nil, err
	}
	if err := service.UpdateDetectionRule(ctx, request); err != nil {
		return nil, err
	}
	rule, err := detectionRuleWaitUpdated(ctx, service, id, managedRequest)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, fmt.Errorf("detection rule %s is not visible after status transition", id)
	}
	return rule, nil
}

func detectionRuleRestoreStatus(ctx context.Context, service *Service, template map[string]interface{}, id, status string, timeout time.Duration) error {
	recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	current, err := service.DetectDetectionRule(recoveryCtx, id)
	if err != nil {
		return fmt.Errorf("reading the rule before status compensation: %w", err)
	}
	if current == nil {
		return fmt.Errorf("detection rule %s was not found during status compensation", id)
	}
	if fmt.Sprint(current["DetectionRuleStatus"]) == status {
		return nil
	}
	if _, err := detectionRuleTransitionStatus(recoveryCtx, service, current, template, status); err != nil {
		return fmt.Errorf("restoring detection rule %s to %s: %w", id, status, err)
	}
	return nil
}

func detectionRuleUnknownCreateDiagnostic(err error, plan detectionRuleResourceModel) string {
	return fmt.Sprintf("%s. The create outcome is unknown and no listed rule was adopted because a name/template match does not prove ownership. Use ListDetectionRules with name %q, template %q and version %q to identify the rule created by this operation; import that exact ID or delete it before retrying", err, plan.DetectionRuleName.ValueString(), plan.DetectionRuleTemplateId.ValueString(), plan.DetectionRuleTemplateVersion.ValueString())
}

// detectionRuleWriteOutcomeUnknown reports whether a create error leaves the
// remote outcome unknown. An explicit rejection (3xx/4xx answered by the
// service) proves the rule was not created; an undecodable response, a
// transport failure, an exhausted budget or a deadline may hide a created rule.
func detectionRuleWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	cause := detectionRuleErrorCause(err)
	if errors.Is(cause, client.ErrRpcRequestNotSent) {
		return false
	}
	if errors.Is(cause, client.ErrRpcRejectedResponse) {
		return false
	}
	if errors.Is(cause, client.ErrUnreadableResponse) {
		return true
	}
	var sdkErr *tea.SDKError
	if errors.As(cause, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode) >= 500
	}
	if errors.Is(cause, errDetectionRuleCreateIdentityMissing) {
		return true
	}
	var urlErr *url.Error
	if errors.As(cause, &urlErr) {
		return true
	}
	var timeoutErr *retry.TimeoutError
	if errors.As(cause, &timeoutErr) {
		return true
	}
	return errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded)
}

func detectionRuleErrorCause(err error) error {
	if complexErr, ok := err.(*errs.ComplexError); ok && complexErr.Cause != nil {
		return complexErr.Cause
	}
	return err
}

func (r *detectionRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state detectionRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing identity", detectionRuleTypeName),
			"The resource state carries no ID",
		)
		return
	}

	rule, err := NewService(r.Meta()).DetectDetectionRule(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListDetectionRules", detectionRuleTypeName),
			err.Error(),
		)
		return
	}
	if rule == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	refreshed := detectionRuleState(rule)
	refreshed.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func (r *detectionRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state detectionRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	id := state.Id.ValueString()
	service := NewService(r.Meta())
	currentRule, err := service.DetectDetectionRule(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the current rule", detectionRuleTypeName),
			err.Error(),
		)
		return
	}
	if currentRule == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the current rule", detectionRuleTypeName),
			fmt.Sprintf("The detection rule %s no longer exists", id),
		)
		return
	}
	templateRule, err := service.DetectDetectionRuleTemplate(opCtx, plan.DetectionRuleTemplateId.ValueString(), plan.DetectionRuleTemplateVersion.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the rule template", detectionRuleTypeName),
			err.Error(),
		)
		return
	}
	if templateRule == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the rule template", detectionRuleTypeName),
			fmt.Sprintf("The detection rule template %s version %s no longer exists", plan.DetectionRuleTemplateId.ValueString(), plan.DetectionRuleTemplateVersion.ValueString()),
		)
		return
	}
	originalStatus := detectionRuleString(currentRule, "DetectionRuleStatus").ValueString()
	desiredStatus := plan.DetectionRuleStatus.ValueString()
	if plan.DetectionRuleStatus.IsNull() || plan.DetectionRuleStatus.IsUnknown() {
		desiredStatus = originalStatus
	}
	compensationPending := false
	defer func() {
		if !compensationPending {
			return
		}
		remaining := detectionRuleCompensationTimeout(opCtx, updateTimeout)
		if remaining <= 0 {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: restoring the %s state after an update failure", detectionRuleTypeName, originalStatus),
				"The original update operation deadline was exhausted before status compensation could start",
			)
			return
		}
		if err := detectionRuleRestoreStatus(ctx, service, templateRule, id, originalStatus, remaining); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: restoring the %s state after an update failure", detectionRuleTypeName, originalStatus),
				err.Error(),
			)
		}
	}()
	requiresDisabledUpdate := originalStatus == "enabled" || originalStatus == "testing"
	if requiresDisabledUpdate {
		compensationPending = desiredStatus != "disabled"
		currentRule, err = detectionRuleTransitionStatus(opCtx, service, currentRule, templateRule, "disabled")
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: disabling the %s rule", detectionRuleTypeName, originalStatus), detectionRuleUpdateNotSentDetail(opCtx, err))
			return
		}
		intermediate := detectionRuleState(currentRule)
		intermediate.Timeouts = plan.Timeouts
		resp.Diagnostics.Append(resp.State.Set(ctx, intermediate)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	// Preserve current alert and scheduling values on removal; clear removed mappings with explicit empty strings.
	request := detectionRuleRequestBase(service.DetectionRuleRegion())
	request["DetectionRuleId"] = id
	request["DetectionRuleType"] = plan.DetectionRuleType.ValueString()
	request["DetectionRuleTemplateId"] = plan.DetectionRuleTemplateId.ValueString()
	request["DetectionRuleTemplateVersion"] = plan.DetectionRuleTemplateVersion.ValueString()
	request["DetectionRuleName"] = plan.DetectionRuleName.ValueString()
	request["AlertThresholdPeriod"] = plan.AlertThresholdPeriod.ValueString()
	detectionRulePutString(request, "DetectionRuleDescription", plan.DetectionRuleDescription)
	if plan.DetectionRuleDescription.IsNull() && !state.DetectionRuleDescription.IsNull() && !state.DetectionRuleDescription.IsUnknown() && state.DetectionRuleDescription.ValueString() != "" {
		request["DetectionRuleDescription"] = ""
	}
	detectionRulePutString(request, "DetectionRuleStatus", plan.DetectionRuleStatus)
	detectionRulePutString(request, "DetectionExpressionType", plan.DetectionExpressionType)
	detectionRulePutString(request, "AlertType", plan.AlertType)
	detectionRulePutString(request, "AlertLevel", plan.AlertLevel)
	detectionRulePutInt64(request, "AlertThresholdCount", plan.AlertThresholdCount)
	detectionRulePutString(request, "AlertThresholdGroup", plan.AlertThresholdGroup)
	detectionRulePutUpdateMapping(request, "AlertTypeMapping", plan.AlertTypeMapping, state.AlertTypeMapping)
	detectionRulePutUpdateMapping(request, "AlertLevelMapping", plan.AlertLevelMapping, state.AlertLevelMapping)
	detectionRulePutUpdateMapping(request, "AlertAttCkMapping", plan.AlertAttCkMapping, state.AlertAttCkMapping)
	detectionRulePutInt64(request, "ScheduleMaxRetries", plan.ScheduleMaxRetries)
	detectionRulePutInt64(request, "ScheduleMaxTimeout", plan.ScheduleMaxTimeout)

	managedRequest := detectionRuleCopyRequest(request)
	detectionRulePreserveRetainedString(request, managedRequest, currentRule, "AlertType", plan.AlertType)
	detectionRulePreserveRetainedString(request, managedRequest, currentRule, "AlertLevel", plan.AlertLevel)
	detectionRulePreserveRetainedInt64(request, managedRequest, currentRule, "ScheduleMaxRetries", plan.ScheduleMaxRetries)
	detectionRulePreserveRetainedInt64(request, managedRequest, currentRule, "ScheduleMaxTimeout", plan.ScheduleMaxTimeout)
	detectionRuleRestoreComputedDefaults(request, managedRequest, templateRule)
	if (plan.DetectionRuleStatus.IsNull() || plan.DetectionRuleStatus.IsUnknown()) && desiredStatus != "" {
		request["DetectionRuleStatus"] = desiredStatus
		managedRequest["DetectionRuleStatus"] = desiredStatus
	}
	if requiresDisabledUpdate && desiredStatus != "disabled" {
		request["DetectionRuleStatus"] = "disabled"
		managedRequest["DetectionRuleStatus"] = "disabled"
	}
	if err := detectionRulePreserveUpdateFields(request, currentRule, templateRule); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: preserving template fields", detectionRuleTypeName),
			err.Error(),
		)
		return
	}
	if err := service.UpdateDetectionRule(opCtx, request); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateDetectionRule", detectionRuleTypeName),
			err.Error(),
		)
		return
	}

	rule, err := detectionRuleWaitUpdated(opCtx, service, id, managedRequest)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListDetectionRules", detectionRuleTypeName),
			err.Error(),
		)
		return
	}
	if rule == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListDetectionRules", detectionRuleTypeName),
			fmt.Sprintf("The detection rule %s is not visible after the update", id),
		)
		return
	}
	if requiresDisabledUpdate && desiredStatus != "disabled" {
		intermediate := detectionRuleState(rule)
		intermediate.Timeouts = plan.Timeouts
		resp.Diagnostics.Append(resp.State.Set(ctx, intermediate)...)
		if resp.Diagnostics.HasError() {
			return
		}
		rule, err = detectionRuleTransitionStatus(opCtx, service, rule, templateRule, desiredStatus)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: restoring the updated rule to %s", detectionRuleTypeName, desiredStatus), err.Error())
			return
		}
		compensationPending = false
	}
	refreshed := detectionRuleState(rule)
	refreshed.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func detectionRuleCompensationTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return fallback
}

func detectionRuleUpdateNotSentDetail(ctx context.Context, err error) string {
	if ctx.Err() != nil {
		return fmt.Sprintf("%s; the main UpdateDetectionRule request was not sent", err)
	}
	return err.Error()
}

func detectionRuleCopyRequest(request map[string]interface{}) map[string]interface{} {
	copied := make(map[string]interface{}, len(request))
	for key, value := range request {
		copied[key] = value
	}
	return copied
}

func detectionRulePreserveRetainedString(request, managedRequest, current map[string]interface{}, key string, planned types.String) {
	if !planned.IsNull() && !planned.IsUnknown() {
		return
	}
	retained := detectionRuleString(current, key)
	if retained.IsNull() {
		return
	}
	request[key] = retained.ValueString()
	managedRequest[key] = retained.ValueString()
}

func detectionRulePreserveRetainedInt64(request, managedRequest, current map[string]interface{}, key string, planned types.Int64) {
	if !planned.IsNull() && !planned.IsUnknown() {
		return
	}
	retained := detectionRuleInt64(current, key)
	if retained.IsNull() {
		return
	}
	request[key] = retained.ValueInt64()
	managedRequest[key] = retained.ValueInt64()
}

func detectionRuleRestoreComputedDefaults(request, managedRequest, template map[string]interface{}) {
	for _, key := range []string{
		"DetectionRuleType", "DetectionRuleStatus", "DetectionExpressionType",
		"AlertThresholdCount", "AlertThresholdGroup",
	} {
		if _, sent := request[key]; sent {
			continue
		}
		value, ok := template[key]
		if !ok || value == nil {
			continue
		}
		request[key] = value
		managedRequest[key] = value
	}
}

func detectionRulePreserveUpdateFields(request, current, template map[string]interface{}) error {
	fields := []string{
		"DetectionExpressionContent", "LogCategoryId", "LogSchemaId", "AlertSchemaId",
		"AlertTacticId", "AlertAttCk", "ScheduleType", "ScheduleExpression",
		"ScheduleBeginTime", "ScheduleWindow", "IncidentAggregationType",
		"IncidentAggregationExpression", "PlaybookParameters", "PlaybookUuid",
		"EntityMappings", "AlertName", "AlertDescription",
	}
	for _, key := range fields {
		value, ok := current[key]
		if !ok || value == nil {
			value, ok = template[key]
		}
		if !ok || value == nil {
			continue
		}
		if key == "EntityMappings" {
			if _, ok := value.(string); !ok {
				encoded, err := json.Marshal(value)
				if err != nil {
					return fmt.Errorf("encoding EntityMappings for UpdateDetectionRule: %w", err)
				}
				value = string(encoded)
			}
		}
		request[key] = value
	}
	return nil
}

// detectionRuleWaitUpdated polls ListDetectionRules until the updated rule
// reflects the values sent by this update. A nil result after the service's
// completed absence recheck is an immediate error, not a pending state.
func detectionRuleWaitUpdated(ctx context.Context, service *Service, id string, request map[string]interface{}) (map[string]interface{}, error) {
	return detectionRuleWaitUpdatedWithFetch(ctx, id, request, func(ctx context.Context) (map[string]interface{}, error) {
		return service.DetectDetectionRule(ctx, id)
	}, detectionRuleVisibilityBudget(ctx, 30*time.Second), 2*time.Second)
}

func detectionRuleVisibilityBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return fallback
}

func detectionRuleWaitUpdatedWithFetch(ctx context.Context, id string, request map[string]interface{}, fetch func(context.Context) (map[string]interface{}, error), timeout, interval time.Duration) (map[string]interface{}, error) {
	refresh := func() (interface{}, string, error) {
		rule, err := fetch(ctx)
		if err != nil {
			return nil, "pending", err
		}
		if rule == nil {
			return nil, "pending", fmt.Errorf("detection rule %s is confirmed absent after the update readback recheck", id)
		}
		if detectionRuleRequestReflected(rule, request) && detectionRuleOptionalRemovalsReflected(rule, request) {
			return rule, "reflected", nil
		}
		return rule, "pending", nil
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"reflected"}, timeout, 0, refresh)
	stateConf.PollInterval = interval
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("detection rule %s did not reflect the update before the visibility deadline; the previous state was retained: %w", id, err)
	}
	rule, ok := result.(map[string]interface{})
	if !ok || rule == nil {
		return nil, fmt.Errorf("detection rule %s returned no usable object after the update wait", id)
	}
	return rule, nil
}

func detectionRuleOptionalRemovalsReflected(rule map[string]interface{}, request map[string]interface{}) bool {
	for _, key := range []string{
		"DetectionRuleDescription", "AlertTypeMapping", "AlertLevelMapping", "AlertAttCkMapping",
		"DetectionRuleType", "DetectionRuleStatus", "DetectionExpressionType",
		"AlertThresholdCount", "AlertThresholdGroup", "ScheduleMaxRetries", "ScheduleMaxTimeout",
	} {
		if _, sent := request[key]; sent {
			continue
		}
		value, present := rule[key]
		if !present || value == nil || value == "" {
			continue
		}
		if key == "ScheduleMaxRetries" && fmt.Sprint(value) == "3" {
			continue
		}
		if key == "ScheduleMaxTimeout" && fmt.Sprint(value) == "60" {
			continue
		}
		return false
	}
	return true
}

// detectionRuleRequestReflected compares only sent request keys; the service may
// represent an explicitly cleared mapping as either an empty string or an absent field.
func detectionRuleRequestReflected(rule map[string]interface{}, request map[string]interface{}) bool {
	for key, expected := range request {
		switch key {
		case "RegionId", "Lang", "PageNumber", "PageSize":
			continue
		}
		if expected == nil {
			continue
		}
		actual, present := rule[key]
		if !present || actual == nil {
			if expected == "" && (detectionRuleMappingField(key) || key == "DetectionRuleDescription") {
				continue
			}
			return false
		}
		if fmt.Sprint(actual) != fmt.Sprint(expected) {
			return false
		}
	}
	return true
}

func (r *detectionRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state detectionRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	id := state.Id.ValueString()
	service := NewService(r.Meta())
	currentRule, err := service.DetectDetectionRule(opCtx, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the current rule", detectionRuleTypeName),
			err.Error(),
		)
		return
	}
	if currentRule == nil {
		return
	}
	if currentStatus := fmt.Sprint(currentRule["DetectionRuleStatus"]); currentStatus == "enabled" || currentStatus == "testing" {
		if _, err = detectionRuleTransitionStatus(opCtx, service, currentRule, nil, "disabled"); err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s: disabling the %s rule", detectionRuleTypeName, currentStatus), err.Error())
			return
		}
	}
	if err := service.DeleteDetectionRule(opCtx, service.DetectionRuleRegion(), id); err != nil {
		// The delete is idempotent: ask the service whether the rule is gone
		// before the error is reported.
		rule, readErr := service.DetectDetectionRule(opCtx, id)
		if readErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteDetectionRule", detectionRuleTypeName),
				errs.WrapErrorf(err, "Deleting %s and checking whether it is gone failed: %s", detectionRuleTypeName, readErr).Error(),
			)
			return
		}
		if rule == nil {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteDetectionRule", detectionRuleTypeName),
			err.Error(),
		)
		return
	}

	refresh := func() (interface{}, string, error) {
		rule, err := service.DetectDetectionRule(opCtx, id)
		if err != nil {
			return nil, "present", err
		}
		if rule == nil {
			return nil, "", nil
		}
		return rule, "present", nil
	}
	stateConf := helper.BuildStateConf([]string{"present"}, []string{}, detectionRuleVisibilityBudget(opCtx, detectionRuleReadBudget), 0, refresh)
	stateConf.PollInterval = 2 * time.Second
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: confirming the rule is gone", detectionRuleTypeName),
			fmt.Sprintf("The detection rule %s was not confirmed absent after the delete call: %s", id, err),
		)
	}
}

func (r *detectionRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// detectionRuleWaitVisible polls ListDetectionRules until the rule created by
// this operation is visible. The rule is created synchronously, but the
// listing is eventually consistent right after creation.
func detectionRuleWaitVisible(ctx context.Context, service *Service, id string) (map[string]interface{}, diag.Diagnostics) {
	return detectionRuleWaitVisibleWithFetch(ctx, id, func(ctx context.Context) (map[string]interface{}, error) {
		return service.DetectDetectionRule(ctx, id)
	}, 2*time.Second)
}

func detectionRuleWaitVisibleWithFetch(ctx context.Context, id string, fetch func(context.Context) (map[string]interface{}, error), interval time.Duration) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	refresh := func() (interface{}, string, error) {
		rule, err := fetch(ctx)
		if err != nil {
			return nil, "pending", err
		}
		if rule != nil {
			return rule, "visible", nil
		}
		return rule, "pending", nil
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"visible"}, detectionRuleVisibilityBudget(ctx, detectionRuleReadBudget), 0, refresh)
	stateConf.PollInterval = interval
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("Creating %s: waiting for the rule to become visible", detectionRuleTypeName),
			fmt.Sprintf("The created detection rule %s could not be read back before the create timeout: %s", id, err),
		)
		return nil, diags
	}
	rule, ok := result.(map[string]interface{})
	if !ok || rule == nil {
		diags.AddError(
			fmt.Sprintf("Creating %s: waiting for the rule to become visible", detectionRuleTypeName),
			fmt.Sprintf("The created detection rule %s returned no usable object after the visibility wait", id),
		)
		return nil, diags
	}
	return rule, diags
}

func detectionRuleState(rule map[string]interface{}) detectionRuleResourceModel {
	return detectionRuleResourceModel{
		Id:                           detectionRuleString(rule, "DetectionRuleId"),
		DetectionRuleName:            detectionRuleRequiredString(rule, "DetectionRuleName"),
		DetectionRuleDescription:     detectionRuleString(rule, "DetectionRuleDescription"),
		DetectionRuleType:            detectionRuleString(rule, "DetectionRuleType"),
		DetectionRuleStatus:          detectionRuleString(rule, "DetectionRuleStatus"),
		DetectionExpressionType:      detectionRuleString(rule, "DetectionExpressionType"),
		AlertType:                    detectionRuleString(rule, "AlertType"),
		AlertLevel:                   detectionRuleString(rule, "AlertLevel"),
		AlertThresholdPeriod:         detectionRuleRequiredString(rule, "AlertThresholdPeriod"),
		AlertThresholdCount:          detectionRuleInt64(rule, "AlertThresholdCount"),
		AlertThresholdGroup:          detectionRuleString(rule, "AlertThresholdGroup"),
		AlertTypeMapping:             detectionRuleString(rule, "AlertTypeMapping"),
		AlertLevelMapping:            detectionRuleString(rule, "AlertLevelMapping"),
		AlertAttCkMapping:            detectionRuleString(rule, "AlertAttCkMapping"),
		ScheduleMaxRetries:           detectionRuleInt64(rule, "ScheduleMaxRetries"),
		ScheduleMaxTimeout:           detectionRuleInt64(rule, "ScheduleMaxTimeout"),
		DetectionRuleTemplateId:      detectionRuleRequiredString(rule, "DetectionRuleTemplateId"),
		DetectionRuleTemplateVersion: detectionRuleRequiredString(rule, "DetectionRuleTemplateVersion"),
	}
}

func detectionRuleString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func detectionRuleRequiredString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key].(string); ok {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func detectionRuleInt64(object map[string]interface{}, key string) types.Int64 {
	switch value := object[key].(type) {
	case float64:
		return types.Int64Value(int64(value))
	case int:
		return types.Int64Value(int64(value))
	case int64:
		return types.Int64Value(value)
	case json.Number:
		if number, err := value.Int64(); err == nil {
			return types.Int64Value(number)
		}
	case string:
		if number, err := strconv.ParseInt(value, 10, 64); err == nil {
			return types.Int64Value(number)
		}
	}
	return types.Int64Null()
}

func detectionRuleNullUnknown(model *detectionRuleResourceModel) {
	for _, attribute := range []*types.String{
		&model.DetectionRuleDescription,
		&model.DetectionRuleStatus,
		&model.DetectionExpressionType,
		&model.AlertType,
		&model.AlertLevel,
		&model.AlertThresholdGroup,
		&model.AlertTypeMapping,
		&model.AlertLevelMapping,
		&model.AlertAttCkMapping,
	} {
		if attribute.IsUnknown() {
			*attribute = types.StringNull()
		}
	}
	for _, attribute := range []*types.Int64{
		&model.AlertThresholdCount,
		&model.ScheduleMaxRetries,
		&model.ScheduleMaxTimeout,
	} {
		if attribute.IsUnknown() {
			*attribute = types.Int64Null()
		}
	}
}

func detectionRulePutString(request map[string]interface{}, key string, value types.String) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	request[key] = value.ValueString()
}

func detectionRulePutUpdateMapping(request map[string]interface{}, key string, plan, state types.String) {
	detectionRulePutString(request, key, plan)
	if plan.IsNull() && !state.IsNull() && !state.IsUnknown() && state.ValueString() != "" {
		request[key] = ""
	}
}

func detectionRuleMappingField(key string) bool {
	switch key {
	case "AlertTypeMapping", "AlertLevelMapping", "AlertAttCkMapping":
		return true
	default:
		return false
	}
}

func detectionRulePutInt64(request map[string]interface{}, key string, value types.Int64) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	request[key] = value.ValueInt64()
}
