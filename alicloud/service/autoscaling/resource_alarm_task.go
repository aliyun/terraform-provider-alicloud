package autoscaling

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	alarmTaskTypeName    = "alicloud_auto_scaling_alarm_task"
	alarmTaskTimeout     = 10 * time.Minute
	alarmTaskReadTimeout = 1 * time.Minute

	// The system fills these dimensions itself; exposing them for configuration
	// would make every plan show a difference the user cannot control. The
	// DescribeAlarms response spells the account and application-group keys in
	// camelCase (userId, groupId), while the request side also documents the
	// snake_case spellings, so both forms are kept out of state and config.
	alarmTaskDimensionUserId       = "user_id"
	alarmTaskDimensionScalingGroup = "scaling_group"
	alarmTaskDimensionUserIdCamel  = "userId"
	alarmTaskDimensionGroupIdCamel = "groupId"
)

var alarmTaskSystemDimensions = []string{
	alarmTaskDimensionUserId,
	alarmTaskDimensionScalingGroup,
	alarmTaskDimensionUserIdCamel,
	alarmTaskDimensionGroupIdCamel,
}

var (
	_ resource.Resource                     = (*alarmTaskResource)(nil)
	_ resource.ResourceWithImportState      = (*alarmTaskResource)(nil)
	_ resource.ResourceWithModifyPlan       = (*alarmTaskResource)(nil)
	_ resource.ResourceWithConfigValidators = (*alarmTaskResource)(nil)
)

func NewAlarmTaskResource() resource.Resource {
	return &alarmTaskResource{}
}

type alarmTaskResource struct {
	fwadapt.ResourceBase
}

type alarmTaskResourceModel struct {
	Id                       types.String   `tfsdk:"id"`
	Timeouts                 timeouts.Value `tfsdk:"timeouts"`
	ScalingGroupId           types.String   `tfsdk:"scaling_group_id"`
	Name                     types.String   `tfsdk:"name"`
	Description              types.String   `tfsdk:"description"`
	MetricType               types.String   `tfsdk:"metric_type"`
	MetricName               types.String   `tfsdk:"metric_name"`
	Period                   types.Int64    `tfsdk:"period"`
	Statistics               types.String   `tfsdk:"statistics"`
	Threshold                types.Float64  `tfsdk:"threshold"`
	ComparisonOperator       types.String   `tfsdk:"comparison_operator"`
	EvaluationCount          types.Int64    `tfsdk:"evaluation_count"`
	GroupId                  types.Int64    `tfsdk:"group_id"`
	Effective                types.String   `tfsdk:"effective"`
	AlarmActions             types.Set      `tfsdk:"alarm_actions"`
	Dimensions               types.Map      `tfsdk:"dimensions"`
	Expressions              types.Set      `tfsdk:"expressions"`
	ExpressionsLogicOperator types.String   `tfsdk:"expressions_logic_operator"`
	Enable                   types.Bool     `tfsdk:"enable"`
	AlarmTriggerState        types.String   `tfsdk:"alarm_trigger_state"`
}

func (r *alarmTaskResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = alarmTaskTypeName
}

func (r *alarmTaskResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Auto Scaling (ESS) alarm task resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"expressions": schema.SetNestedBlock{
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"metric_name": schema.StringAttribute{
							Required:    true,
							Description: "The metric name of the multi-metric alarm rule.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"comparison_operator": schema.StringAttribute{
							Required:    true,
							Description: "The operator that compares the metric statistics with the threshold. Valid values: `>=`, `<=`, `>`, `<`.",
							Validators: []validator.String{
								stringvalidator.OneOf(">=", "<=", ">", "<"),
							},
						},
						"period": schema.Int64Attribute{
							Required:    true,
							Description: "The period in seconds over which the metric is aggregated. Valid values: `15`, `60`, `120`, `300`, `900`. The value `15` is supported only for ECS scaling groups that monitor Agent metrics.",
							Validators: []validator.Int64{
								int64validator.OneOf(15, 60, 120, 300, 900),
							},
						},
						"statistics": schema.StringAttribute{
							Required:    true,
							Description: "The statistic method. Valid values: `Average`, `Minimum`, `Maximum`.",
							Validators: []validator.String{
								stringvalidator.OneOf("Average", "Minimum", "Maximum"),
							},
						},
						"threshold": schema.Float64Attribute{
							Required:    true,
							Description: "The threshold of the metric.",
						},
					},
				},
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(2),
					setvalidator.SizeAtMost(10),
				},
				Description: "The conditions of a multi-metric alarm rule. Configure at least `2` and at most `10` expressions to create a multi-metric alarm task; for a single condition use the single-metric fields instead. Do not configure `metric_name`, `period`, `statistics`, `threshold` or `comparison_operator` together with this block. Removing this block from an existing alarm task, or converting an existing single-metric alarm task to a multi-metric alarm task in place, is rejected at plan time; destroy and recreate the alarm task to change the condition mode.",
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the alarm task. Same as `alarm_task_id` reported by the API.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"scaling_group_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the scaling group to which the alarm task belongs. Changing this value destroys and recreates the alarm task as a new task created from the configuration, so optional arguments omitted from the configuration take their service defaults.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the alarm task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The description of the alarm task. The service cannot clear an existing description, so removing this argument in an in-place update keeps the current value; an empty string is rejected.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"metric_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The type of the monitored metric. Valid values: `system`, `custom`. The service applies `system` when the alarm task is created without this argument; an in-place update keeps the current value, while a replacement creates the new task from the configuration (replacing a `custom` alarm task without configuring `metric_type` is rejected at plan time). Changing this value destroys and recreates the alarm task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("system", "custom"),
				},
			},
			"metric_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the monitored metric. Required together with `threshold` for a single-metric alarm task; omit it when `expressions` is configured for a multi-metric alarm task.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"period": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The period in seconds over which the metric is aggregated. Valid values: `15`, `60`, `120`, `300`, `900`. The value `15` is supported only for ECS scaling groups that monitor Agent metrics. The service applies `300` when omitted.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.OneOf(15, 60, 120, 300, 900),
				},
			},
			"statistics": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The statistic method. Valid values: `Average`, `Minimum`, `Maximum`. The service applies `Average` when omitted.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("Average", "Minimum", "Maximum"),
				},
			},
			"threshold": schema.Float64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The threshold that the metric statistics are compared against. Required together with `metric_name` for a single-metric alarm task.",
				PlanModifiers: []planmodifier.Float64{
					float64planmodifier.UseStateForUnknown(),
				},
			},
			"comparison_operator": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The operator that compares the metric statistics with the threshold. Valid values: `>=`, `<=`, `>`, `<`. The service applies `>=` when omitted.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(">=", "<=", ">", "<"),
				},
			},
			"evaluation_count": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The number of times the threshold expression must be met before the scaling rule is triggered. The service applies `3` when omitted.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"group_id": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the CloudMonitor application group that owns the custom metric. Required when `metric_type` is `custom`; configuring it for a new or changed `system` alarm task is rejected at plan time because the service derives the group from the scaling group, while an unchanged value imported from state is accepted. The value is read back from the `groupId` dimension, so it is populated by an import and removing the argument in an in-place update keeps the current value; configure it again when replacing a custom alarm task.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"effective": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The time period during which the alarm task takes effect, in Cron expression format. The service applies `* * * * * ?` when omitted. The value is read back from the `Effective` field of the alarm task (`DescribeAlarms`) response; when the response omits it, Terraform keeps the configured value and cannot detect out-of-band changes.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"alarm_actions": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The ARNs of the scaling rules that are triggered by the alarm task. The list contains `1` to `5` entries.",
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.SizeAtMost(5),
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"dimensions": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "The dimensions of the monitored metric, as a map from dimension key to dimension value. The keys `userId`, `groupId`, `user_id` and `scaling_group` are filled by the system and must not be configured; they are filtered from the state, so Terraform does not report them as differences. For `metric_type = custom`, configure the dimensions of the reported custom metric: at least one dimension is required and the keys must match the dimensions reported to CloudMonitor for that metric. The map contains at most `5` entries. Omitting this argument in an in-place update keeps the current value; removing a key that exists in state, including setting an empty map, is rejected at plan time because the service cannot clear existing dimensions.",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Map{
					mapvalidator.KeysAre(stringvalidator.NoneOf(alarmTaskSystemDimensions...)),
					mapvalidator.SizeAtMost(5),
					mapvalidator.NoNullValues(),
					mapvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"expressions_logic_operator": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The logical relationship between the conditions of a multi-metric alarm rule. Valid values: `&&` (all conditions must be met), `||` (any condition can trigger the alarm). The service applies `&&` when omitted. Configure it only together with the `expressions` block; setting a new or changed value without `expressions` is rejected at plan time, while an unchanged value imported from state is accepted.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("&&", "||"),
				},
			},
			"enable": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the alarm task is enabled. The service creates the alarm task enabled when this argument is omitted.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"alarm_trigger_state": schema.StringAttribute{
				Computed:    true,
				Description: "The trigger state of the alarm task. Valid values: `ALARM`, `OK`, `INSUFFICIENT_DATA`.",
			},
		},
	}
}

// ConfigValidators rejects a multi-metric configuration that also sets a
// single-metric field; the API rejects a ModifyAlarm that carries both.
func (r *alarmTaskResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	expressions := path.MatchRoot("expressions")
	return []resource.ConfigValidator{
		resourcevalidator.Conflicting(expressions, path.MatchRoot("metric_name")),
		resourcevalidator.Conflicting(expressions, path.MatchRoot("period")),
		resourcevalidator.Conflicting(expressions, path.MatchRoot("statistics")),
		resourcevalidator.Conflicting(expressions, path.MatchRoot("threshold")),
		resourcevalidator.Conflicting(expressions, path.MatchRoot("comparison_operator")),
		resourcevalidator.RequiredTogether(path.MatchRoot("metric_name"), path.MatchRoot("threshold")),
		resourcevalidator.AtLeastOneOf(expressions, path.MatchRoot("metric_name"), path.MatchRoot("threshold")),
	}
}

// ModifyPlan rejects removing the expressions block. ModifyAlarm accepts the
// Expressions list only when at least one expression is supplied, so a removal
// would be silently ignored and the next refresh would show the block again.
// Failing at plan time tells the user to recreate the alarm task instead.
func (r *alarmTaskResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan alarmTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config alarmTaskResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if req.State.Raw.IsNull() {
		createPlan := plan
		if config.MetricType.IsNull() {
			createPlan.MetricType = types.StringValue("system")
		} else if !config.MetricType.IsUnknown() {
			createPlan.MetricType = config.MetricType
		}
		alarmTaskValidateGroupIdPlan(&createPlan, resp)
		alarmTaskValidateGroupIdRequired(&createPlan, config.GroupId, resp)
		alarmTaskValidateCustomDimensionsRequired(&createPlan, config.Dimensions, resp)
		if plan.Expressions.IsNull() && !plan.ExpressionsLogicOperator.IsNull() && !plan.ExpressionsLogicOperator.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("expressions_logic_operator"),
				"expressions_logic_operator requires expressions",
				"The `expressions_logic_operator` argument is only valid together with the `expressions` block.",
			)
		}
		return
	}
	var state alarmTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A change to any RequiresReplace attribute (scaling_group_id or
	// metric_type) replaces the alarm task, so the new task is simply created
	// without expressions; only block in-place removal.
	replacement := !plan.ScalingGroupId.Equal(state.ScalingGroupId) || !plan.MetricType.Equal(state.MetricType)
	// A system alarm task derives group_id from its scaling group. On replacement
	// the prior value cannot be the plan for the new task, so mark it unknown and
	// let the read-back resolve it. A custom task keeps its configured value; a
	// replacement is planned again with an empty prior state, so the custom
	// replacement validation runs against the configuration.
	if replacement && alarmTaskResolvedMetricType(plan.MetricType) != "custom" {
		if config.GroupId.IsNull() {
			// The config does not set group_id, so the prior computed value cannot
			// be the plan for the new task; let the read-back resolve it.
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("group_id"), types.Int64Unknown())...)
			plan.GroupId = types.Int64Unknown()
		} else {
			alarmTaskValidateGroupIdPlan(&plan, resp)
		}
	}
	// A replacement starts a new alarm task. When the planned task is
	// single-metric, the prior multi-metric logic operator is not part of the
	// new configuration: reset it so a value carried from state is never sent
	// with CreateAlarm (the API rejects an operator without Expression).
	if replacement && plan.Expressions.IsNull() {
		if !config.ExpressionsLogicOperator.IsNull() && !config.ExpressionsLogicOperator.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("expressions_logic_operator"),
				"expressions_logic_operator requires expressions",
				"The `expressions_logic_operator` argument is only valid together with the `expressions` block.",
			)
		} else {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("expressions_logic_operator"), types.StringUnknown())...)
			plan.ExpressionsLogicOperator = types.StringUnknown()
		}
	}
	if !replacement && plan.Expressions.IsNull() && !state.Expressions.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("expressions"),
			"Removing expressions is not supported",
			"The alarm task API cannot clear the multi-metric expressions of an existing alarm task. Destroy and recreate the alarm task to remove them.",
		)
	}
	if !replacement && alarmTaskHasExpressions(plan.Expressions) && !alarmTaskHasExpressions(state.Expressions) {
		resp.Diagnostics.AddAttributeError(
			path.Root("expressions"),
			"Converting a single-metric alarm task to multi-metric is not supported",
			"An alarm task created with the single-metric arguments cannot be converted to a multi-metric alarm task in place. Destroy and recreate the alarm task to switch to `expressions`.",
		)
	}
	if !replacement && alarmTaskDimensionsRemoved(plan.Dimensions, state.Dimensions) {
		resp.Diagnostics.AddAttributeError(
			path.Root("dimensions"),
			"Removing dimensions is not supported",
			"The alarm task API cannot clear existing dimensions. Keep every dimension key that exists in state, or destroy and recreate the alarm task.",
		)
	}
	if !plan.GroupId.Equal(state.GroupId) {
		alarmTaskValidateGroupIdPlan(&plan, resp)
	}
	if replacement && config.MetricType.IsNull() && alarmTaskResolvedMetricType(state.MetricType) == "custom" {
		// A replacement is planned again with an empty prior state, where an
		// omitted metric_type falls back to the service default (system).
		resp.Diagnostics.AddAttributeError(
			path.Root("metric_type"),
			"metric_type is required when replacing a custom alarm task",
			"The `metric_type` argument must be configured when a custom metric alarm task is replaced; the replacement is created from the configuration and defaults to `system` when the argument is omitted.",
		)
	}
	if replacement {
		// A replacement is planned again with an empty prior state, so the new
		// task is created from the configuration and a custom task must set
		// group_id explicitly.
		alarmTaskValidateGroupIdRequired(&plan, config.GroupId, resp)
		alarmTaskValidateCustomDimensionsRequired(&plan, config.Dimensions, resp)
	} else {
		// An in-place update keeps the prior group_id when the argument is omitted.
		alarmTaskValidateGroupIdRequired(&plan, plan.GroupId, resp)
		alarmTaskValidateCustomDimensionsRequired(&plan, plan.Dimensions, resp)
	}
	if plan.Expressions.IsNull() && !plan.ExpressionsLogicOperator.IsNull() && !plan.ExpressionsLogicOperator.IsUnknown() &&
		!plan.ExpressionsLogicOperator.Equal(state.ExpressionsLogicOperator) {
		resp.Diagnostics.AddAttributeError(
			path.Root("expressions_logic_operator"),
			"expressions_logic_operator requires expressions",
			"The `expressions_logic_operator` argument is only valid together with the `expressions` block.",
		)
	}
}

// alarmTaskValidateGroupIdPlan rejects a planned group_id when the resolved
// metric type is not custom. It is evaluated on the plan rather than the
// configuration so that the service default (system) and the retained state
// value of an existing task are both honoured. An unknown metric type is left
// for Create to verify once the value is known.
func alarmTaskValidateGroupIdPlan(plan *alarmTaskResourceModel, resp *resource.ModifyPlanResponse) {
	if plan.GroupId.IsNull() || plan.GroupId.IsUnknown() || plan.MetricType.IsUnknown() {
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) != "custom" {
		resp.Diagnostics.AddAttributeError(
			path.Root("group_id"),
			"group_id requires metric_type = custom",
			"The `group_id` argument is only supported when `metric_type` is `custom`; a `system` alarm task derives its CloudMonitor application group from the scaling group.",
		)
	}
}

// alarmTaskValidateGroupIdRequired rejects a custom metric alarm task that
// leaves group_id unset: the API requires the CloudMonitor application group
// for custom metrics. An unknown value is deferred until apply resolves it.
func alarmTaskValidateGroupIdRequired(plan *alarmTaskResourceModel, groupId types.Int64, resp *resource.ModifyPlanResponse) {
	if plan.MetricType.IsUnknown() || groupId.IsUnknown() {
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) != "custom" {
		return
	}
	if groupId.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("group_id"),
			"group_id is required when metric_type is custom",
			"The `group_id` argument is required when `metric_type` is `custom`; set the CloudMonitor application group that owns the custom metric.",
		)
	}
}

// alarmTaskValidateCustomDimensionsRequired rejects a custom metric alarm task
// that configures no dimension: the service validates the metric against the
// configured dimensions. An unknown value is deferred until apply resolves it.
func alarmTaskValidateCustomDimensionsRequired(plan *alarmTaskResourceModel, dimensions types.Map, resp *resource.ModifyPlanResponse) {
	if plan.MetricType.IsUnknown() || dimensions.IsUnknown() {
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) != "custom" {
		return
	}
	if dimensions.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("dimensions"),
			"dimensions is required when metric_type is custom",
			"The `dimensions` argument must configure the dimensions of the reported custom metric when `metric_type` is `custom`.",
		)
		return
	}
	usable, hasUnknown := alarmTaskDimensionValueState(dimensions)
	if usable == 0 && !hasUnknown {
		resp.Diagnostics.AddAttributeError(
			path.Root("dimensions"),
			"dimensions is required when metric_type is custom",
			"The `dimensions` argument must configure at least one dimension of the reported custom metric when `metric_type` is `custom`.",
		)
	}
}

// alarmTaskDimensionValueState counts the known non-empty dimension values and
// reports whether an unknown value is still pending resolution.
func alarmTaskDimensionValueState(dimensions types.Map) (int, bool) {
	usable := 0
	hasUnknown := false
	for _, element := range dimensions.Elements() {
		value, ok := element.(types.String)
		if !ok || value.IsNull() {
			continue
		}
		if value.IsUnknown() {
			hasUnknown = true
			continue
		}
		if strings.TrimSpace(value.ValueString()) != "" {
			usable++
		}
	}
	return usable, hasUnknown
}

// alarmTaskMissingCustomDimensions reports whether an applied custom metric
// alarm task would send no usable dimension value.
func alarmTaskMissingCustomDimensions(dimensions types.Map) bool {
	if dimensions.IsNull() || dimensions.IsUnknown() {
		return true
	}
	usable, _ := alarmTaskDimensionValueState(dimensions)
	return usable == 0
}

// alarmTaskResolvedMetricType returns the effective metric type of a plan
// value, applying the service default (system) when the attribute is omitted.
func alarmTaskResolvedMetricType(metricType types.String) string {
	if metricType.IsNull() || metricType.IsUnknown() {
		return "system"
	}
	if value := metricType.ValueString(); value != "" {
		return value
	}
	return "system"
}

// alarmTaskHasExpressions reports whether value carries a known, non-empty
// multi-metric expression list.
func alarmTaskHasExpressions(value types.Set) bool {
	return !value.IsNull() && !value.IsUnknown() && len(value.Elements()) > 0
}

// alarmTaskDimensionsRemoved reports whether the plan drops a dimension key
// that exists in state. The service cannot clear dimensions, so such a change
// would never converge; the plan is rejected instead.
func alarmTaskDimensionsRemoved(plan, state types.Map) bool {
	if state.IsNull() || state.IsUnknown() || plan.IsUnknown() {
		return false
	}
	stateElements := state.Elements()
	if len(stateElements) == 0 {
		return false
	}
	planElements := map[string]attr.Value{}
	if !plan.IsNull() {
		planElements = plan.Elements()
	}
	for key := range stateElements {
		if _, ok := planElements[key]; !ok {
			return true
		}
	}
	return false
}

func (r *alarmTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan alarmTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, alarmTaskTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	if !plan.GroupId.IsNull() && !plan.GroupId.IsUnknown() && alarmTaskResolvedMetricType(plan.MetricType) != "custom" {
		resp.Diagnostics.AddAttributeError(
			path.Root("group_id"),
			"group_id requires metric_type = custom",
			"The `group_id` argument is only supported when `metric_type` is `custom`; a `system` alarm task derives its CloudMonitor application group from the scaling group.",
		)
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) == "custom" && plan.GroupId.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("group_id"),
			"group_id is required when metric_type is custom",
			"The `group_id` argument is required when `metric_type` is `custom`; set the CloudMonitor application group that owns the custom metric.",
		)
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) == "custom" && alarmTaskMissingCustomDimensions(plan.Dimensions) {
		resp.Diagnostics.AddAttributeError(
			path.Root("dimensions"),
			"dimensions is required when metric_type is custom",
			"The `dimensions` argument must configure the dimensions of the reported custom metric when `metric_type` is `custom`.",
		)
		return
	}

	service := NewService(r.Meta())
	createRequest := alarmTaskCreateRequest(plan)
	// CreateAlarm has no idempotency token. Snapshot the alarm tasks that
	// already exist before the call so a later reconciliation can never adopt a
	// pre-existing task, and only reconcile an outcome that is genuinely
	// unconfirmed (not a decoded service refusal or a request never sent).
	baselineIds, baselineKnown, baselineErr := alarmTaskBaselineIds(service, opCtx, createRequest)
	response, err := service.CreateAlarmTask(opCtx, createRequest)
	if err != nil {
		adopted := false
		if alarmTaskCreateUnconfirmed(err) {
			if baselineKnown {
				candidate, ambiguous, lookupErr := alarmTaskAdoptCreated(service, opCtx, createRequest, baselineIds)
				if lookupErr != nil {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Creating %s: calling CreateAlarm", alarmTaskTypeName),
						fmt.Sprintf("%v (the follow-up DescribeAlarms query to check whether the alarm task was created also failed: %v)", err, lookupErr),
					)
					return
				}
				if candidate != nil {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: adopted an alarm task after an unconfirmed CreateAlarm", alarmTaskTypeName),
						fmt.Sprintf("CreateAlarm failed with %v, but exactly one new alarm task %v matches the request and was adopted. If this is not the intended task, remove it from state and import the correct one.", err, candidate["AlarmTaskId"]),
					)
					response = candidate
					adopted = true
				} else if ambiguous {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: not adopting an alarm task after an unconfirmed CreateAlarm", alarmTaskTypeName),
						fmt.Sprintf("CreateAlarm failed with %v and more than one new alarm task matches the request, so none was adopted. Verify the alarm tasks of scaling group %v before retrying and remove any duplicate created by this attempt.", err, createRequest["ScalingGroupId"]),
					)
				} else {
					resp.Diagnostics.AddWarning(
						fmt.Sprintf("Creating %s: no alarm task adopted after an unconfirmed CreateAlarm", alarmTaskTypeName),
						fmt.Sprintf("CreateAlarm failed with %v and no new alarm task matched the request (or the reconciliation window ran out before a match). A task may still have been created; verify the alarm tasks of scaling group %v before retrying.", err, createRequest["ScalingGroupId"]),
					)
				}
			} else {
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Creating %s: alarm task reconciliation skipped after an unconfirmed CreateAlarm", alarmTaskTypeName),
					fmt.Sprintf("CreateAlarm failed with %v and the baseline DescribeAlarms snapshot could not be taken (%v), so the outcome could not be reconciled. A task may still have been created; verify the alarm tasks of scaling group %v before retrying.", err, baselineErr, createRequest["ScalingGroupId"]),
				)
			}
		}
		if !adopted {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateAlarm", alarmTaskTypeName),
				err.Error(),
			)
			return
		}
	}

	id, ok := response["AlarmTaskId"].(string)
	if !ok || id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading AlarmTaskId", alarmTaskTypeName),
			"CreateAlarm did not return a non-empty string AlarmTaskId, so the created alarm task cannot be tracked.",
		)
		return
	}
	// Persist the identity as soon as it is validated so every later failure path
	// leaves the created alarm task trackable (Terraform marks it as tainted).
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := service.WaitForAlarmTask(opCtx, id)
	if err != nil || object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the alarm task back", alarmTaskTypeName),
			fmt.Sprintf("CreateAlarm succeeded but DescribeAlarms did not return alarm task %s: %v", id, err),
		)
		return
	}

	// CreateAlarm creates an enabled alarm task; an adopted task may be in any
	// state, so reconcile the requested value only after the task is visible.
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		desired := plan.Enable.ValueBool()
		current := alarmTaskBool(object["Enable"])
		if current.IsNull() || current.IsUnknown() || current.ValueBool() != desired {
			if desired {
				_, err = service.EnableAlarmTask(opCtx, id)
			} else {
				_, err = service.DisableAlarmTask(opCtx, id)
			}
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: switching the alarm task state", alarmTaskTypeName),
					err.Error(),
				)
				return
			}
			object, err = service.WaitForAlarmTaskEnableState(opCtx, id, alarmTaskResolvedMetricType(plan.MetricType), desired)
			if err != nil || object == nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: waiting for the requested alarm task state", alarmTaskTypeName),
					fmt.Sprintf("Switching the enable state succeeded but the alarm task %s did not report the requested state: %v", id, err),
				)
				return
			}
		}
	}

	model, diags := alarmTaskState(ctx, object, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = types.StringValue(id)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *alarmTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state alarmTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, alarmTaskReadTimeout)
	defer cancel()

	service := NewService(r.Meta())
	object, err := service.DescribeAlarmTask(readCtx, id, alarmTaskKnownString(state.MetricType))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeAlarms", alarmTaskTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model, diags := alarmTaskState(ctx, object, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = state.Id
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *alarmTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan alarmTaskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state alarmTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A plan-time unknown dimensions map only resolves during apply; re-check
	// before any write so a resolved plan that drops an existing key is rejected
	// instead of sending a partial list that can never converge.
	if alarmTaskDimensionsRemoved(plan.Dimensions, state.Dimensions) {
		resp.Diagnostics.AddAttributeError(
			path.Root("dimensions"),
			"Removing dimensions is not supported",
			"The alarm task API cannot clear existing dimensions. Keep every dimension key that exists in state, or destroy and recreate the alarm task.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, alarmTaskTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	id := alarmTaskKnownString(plan.Id)
	if id == "" {
		id = alarmTaskKnownString(state.Id)
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing id", alarmTaskTypeName),
			"the alarm task cannot be updated without an id",
		)
		return
	}

	if !plan.GroupId.Equal(state.GroupId) && alarmTaskResolvedMetricType(plan.MetricType) != "custom" {
		resp.Diagnostics.AddAttributeError(
			path.Root("group_id"),
			"group_id requires metric_type = custom",
			"The `group_id` argument is only supported when `metric_type` is `custom`; a `system` alarm task derives its CloudMonitor application group from the scaling group.",
		)
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) == "custom" && plan.GroupId.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("group_id"),
			"group_id is required when metric_type is custom",
			"The `group_id` argument is required when `metric_type` is `custom`; set the CloudMonitor application group that owns the custom metric.",
		)
		return
	}
	if alarmTaskResolvedMetricType(plan.MetricType) == "custom" && alarmTaskMissingCustomDimensions(plan.Dimensions) {
		resp.Diagnostics.AddAttributeError(
			path.Root("dimensions"),
			"dimensions is required when metric_type is custom",
			"The `dimensions` argument must configure the dimensions of the reported custom metric when `metric_type` is `custom`.",
		)
		return
	}

	service := NewService(r.Meta())
	metricType := alarmTaskResolvedMetricType(plan.MetricType)
	modifyRequests := alarmTaskModifyRequests(id, plan, state)
	for _, request := range modifyRequests {
		request["AlarmTaskId"] = id
		if _, err := service.ModifyAlarmTask(opCtx, request); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ModifyAlarm", alarmTaskTypeName),
				err.Error(),
			)
			return
		}
	}

	var object map[string]interface{}
	var err error
	enableKnown := !plan.Enable.IsNull() && !plan.Enable.IsUnknown()
	enableChanged := enableKnown && !plan.Enable.Equal(state.Enable)
	if enableChanged {
		if plan.Enable.ValueBool() {
			_, err = service.EnableAlarmTask(opCtx, id)
		} else {
			_, err = service.DisableAlarmTask(opCtx, id)
		}
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: switching the alarm task state", alarmTaskTypeName),
				err.Error(),
			)
			return
		}
	}
	if len(modifyRequests) > 0 || enableChanged {
		// Wait for the read-back to reflect every applied write instead of reading
		// once immediately, which would write a stale object into state when the
		// service converges slightly later.
		object, err = service.WaitForAlarmTaskConverged(opCtx, id, metricType, func(candidate map[string]interface{}) bool {
			return alarmTaskObjectMatchesPlan(candidate, plan)
		})
	} else {
		object, err = service.DescribeAlarmTask(opCtx, id, metricType)
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling DescribeAlarms", alarmTaskTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: alarm task not found", alarmTaskTypeName),
			fmt.Sprintf("Alarm task %s no longer exists after the update; refresh the Terraform state to remove it.", id),
		)
		return
	}

	model, diags := alarmTaskState(ctx, object, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Id = plan.Id
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *alarmTaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state alarmTaskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := alarmTaskKnownString(state.Id)
	if id == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, alarmTaskTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	service := NewService(r.Meta())
	if _, err := service.DeleteAlarmTask(opCtx, id); err != nil {
		if alarmTaskIsExplicitNotFound(err) {
			return
		}
		// Without an explicit not-found response, treat the delete as successful
		// only after repeated paginated DescribeAlarms rounds confirm the task is
		// absent; any other outcome keeps the original error.
		absent, confirmErr := service.ConfirmAlarmTaskAbsent(opCtx, id, alarmTaskKnownString(state.MetricType))
		if confirmErr == nil && absent {
			return
		}
		if confirmErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteAlarm", alarmTaskTypeName),
				fmt.Sprintf("%v (confirming whether the alarm task still exists also failed: %v)", err, confirmErr),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteAlarm", alarmTaskTypeName),
			err.Error(),
		)
		return
	}

	if err := service.WaitForAlarmTaskDeleted(opCtx, id); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the alarm task to disappear", alarmTaskTypeName),
			err.Error(),
		)
	}
}

func (r *alarmTaskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func alarmTaskCreateRequest(plan alarmTaskResourceModel) map[string]interface{} {
	request := map[string]interface{}{}
	alarmTaskSetString(request, "ScalingGroupId", plan.ScalingGroupId)
	alarmTaskSetString(request, "Name", plan.Name)
	alarmTaskSetString(request, "Description", plan.Description)
	// The schema keeps metric_type computed instead of defaulting it, so an
	// imported alarm keeps its own type; a new alarm without the argument is a
	// system alarm.
	metricType := types.StringValue(alarmTaskResolvedMetricType(plan.MetricType))
	alarmTaskSetString(request, "MetricType", metricType)
	// A multi-metric alarm task is defined by expressions only; the API rejects
	// a request that also carries the single-metric fields.
	multiMetric := !plan.Expressions.IsNull() && !plan.Expressions.IsUnknown() && len(plan.Expressions.Elements()) > 0
	if !multiMetric {
		alarmTaskSetString(request, "MetricName", plan.MetricName)
		alarmTaskSetInt64(request, "Period", plan.Period)
		alarmTaskSetString(request, "Statistics", plan.Statistics)
		alarmTaskSetFloat64(request, "Threshold", plan.Threshold)
		alarmTaskSetString(request, "ComparisonOperator", plan.ComparisonOperator)
	}
	alarmTaskSetInt64(request, "EvaluationCount", plan.EvaluationCount)
	// GroupId only applies to custom metric alarm tasks; a system alarm derives
	// its application group from the scaling group, so a value carried over from
	// prior state during a replacement must not be sent.
	if alarmTaskResolvedMetricType(plan.MetricType) == "custom" {
		alarmTaskSetInt64(request, "GroupId", plan.GroupId)
	}
	alarmTaskSetString(request, "Effective", plan.Effective)
	if multiMetric {
		alarmTaskSetString(request, "ExpressionsLogicOperator", plan.ExpressionsLogicOperator)
	}
	request["AlarmAction"] = alarmTaskExpandStringSet(plan.AlarmActions)
	if !plan.Dimensions.IsNull() && !plan.Dimensions.IsUnknown() {
		request["Dimension"] = alarmTaskExpandDimensions(plan.Dimensions)
	}
	if !plan.Expressions.IsNull() && !plan.Expressions.IsUnknown() && len(plan.Expressions.Elements()) > 0 {
		request["Expression"] = alarmTaskExpandExpressions(plan.Expressions)
	}
	return request
}

// alarmTaskModifyRequests builds the 2014-08-28 ModifyAlarm requests from the
// fields that actually changed. ModifyAlarm keeps omitted parameters, so only
// changed values are sent and nothing is sent when no modifiable field changed.
// Expression and ExpressionsLogicOperator are combined in one request so a
// user-visible expressions change is submitted atomically.
func alarmTaskModifyRequests(id string, plan, state alarmTaskResourceModel) []map[string]interface{} {
	request := map[string]interface{}{"AlarmTaskId": id}
	if !plan.Name.Equal(state.Name) {
		alarmTaskSetString(request, "Name", plan.Name)
	}
	if !plan.Description.Equal(state.Description) {
		alarmTaskSetString(request, "Description", plan.Description)
	}
	multiMetric := !plan.Expressions.IsNull() && !plan.Expressions.IsUnknown() && len(plan.Expressions.Elements()) > 0
	if !multiMetric {
		if !plan.MetricName.Equal(state.MetricName) {
			alarmTaskSetString(request, "MetricName", plan.MetricName)
		}
		if !plan.Period.Equal(state.Period) {
			alarmTaskSetInt64(request, "Period", plan.Period)
		}
		if !plan.Statistics.Equal(state.Statistics) {
			alarmTaskSetString(request, "Statistics", plan.Statistics)
		}
		if !plan.Threshold.Equal(state.Threshold) {
			alarmTaskSetFloat64(request, "Threshold", plan.Threshold)
		}
		if !plan.ComparisonOperator.Equal(state.ComparisonOperator) {
			alarmTaskSetString(request, "ComparisonOperator", plan.ComparisonOperator)
		}
	}
	if !plan.EvaluationCount.Equal(state.EvaluationCount) {
		alarmTaskSetInt64(request, "EvaluationCount", plan.EvaluationCount)
	}
	groupChanged := !plan.GroupId.Equal(state.GroupId)
	if !plan.Effective.Equal(state.Effective) {
		alarmTaskSetString(request, "Effective", plan.Effective)
	}
	if !plan.AlarmActions.Equal(state.AlarmActions) {
		request["AlarmAction"] = alarmTaskExpandStringSet(plan.AlarmActions)
	}
	dimensionsChanged := !plan.Dimensions.Equal(state.Dimensions)
	expressionsChanged := !plan.Expressions.Equal(state.Expressions)
	if expressionsChanged && !plan.Expressions.IsNull() && !plan.Expressions.IsUnknown() && len(plan.Expressions.Elements()) > 0 {
		request["Expression"] = alarmTaskExpandExpressions(plan.Expressions)
	}
	if !plan.ExpressionsLogicOperator.Equal(state.ExpressionsLogicOperator) && multiMetric {
		alarmTaskSetString(request, "ExpressionsLogicOperator", plan.ExpressionsLogicOperator)
	} else if expressionsChanged && multiMetric && !plan.ExpressionsLogicOperator.IsNull() && !plan.ExpressionsLogicOperator.IsUnknown() {
		// Include the operator with the expression list when both are known so the
		// service receives the complete multi-metric definition in one write.
		alarmTaskSetString(request, "ExpressionsLogicOperator", plan.ExpressionsLogicOperator)
	}
	// A custom metric alarm task validates its metric against the application
	// group and configured dimensions on every ModifyAlarm, so both are also
	// sent for custom tasks when another field changed.
	if alarmTaskResolvedMetricType(plan.MetricType) == "custom" && !plan.GroupId.IsNull() && !plan.GroupId.IsUnknown() &&
		(groupChanged || dimensionsChanged || len(request) > 1) {
		alarmTaskSetInt64(request, "GroupId", plan.GroupId)
	}
	if !plan.Dimensions.IsNull() && !plan.Dimensions.IsUnknown() &&
		(dimensionsChanged || (alarmTaskResolvedMetricType(plan.MetricType) == "custom" && len(request) > 1)) {
		request["Dimension"] = alarmTaskExpandDimensions(plan.Dimensions)
	}
	if len(request) == 1 {
		return nil
	}
	// ModifyAlarm validates expressions against the monitored metric type; it is
	// a constant attribute and not a user-visible modification of its own.
	alarmTaskSetString(request, "MetricType", types.StringValue(alarmTaskResolvedMetricType(plan.MetricType)))
	return []map[string]interface{}{request}
}

// alarmTaskObjectMatchesPlan reports whether the read-back object reflects every
// planned attribute, so an update wait only completes once the service has
// converged to the applied values.
func alarmTaskObjectMatchesPlan(object map[string]interface{}, plan alarmTaskResourceModel) bool {
	multiMetric := alarmTaskHasExpressions(plan.Expressions)
	for _, field := range []struct {
		key   string
		value types.String
	}{
		{"Name", plan.Name},
		{"Description", plan.Description},
		{"Effective", plan.Effective},
		{"ExpressionsLogicOperator", plan.ExpressionsLogicOperator},
	} {
		if field.value.IsNull() || field.value.IsUnknown() {
			continue
		}
		// Effective is an optional response echo; a response that omits it cannot
		// prove the update has not converged, so the wait does not depend on it.
		if field.key == "Effective" && alarmTaskObjectString(object, "Effective", "") == "" {
			continue
		}
		if alarmTaskObjectString(object, field.key, "") != field.value.ValueString() {
			return false
		}
	}
	// A multi-metric alarm task does not send the single-metric fields and the
	// service may omit or synthesize their top-level copies, so only the fields
	// that belong to the planned condition mode are compared.
	if !multiMetric {
		for _, field := range []struct {
			key   string
			value types.String
		}{
			{"MetricName", plan.MetricName},
			{"Statistics", plan.Statistics},
			{"ComparisonOperator", plan.ComparisonOperator},
		} {
			if field.value.IsNull() || field.value.IsUnknown() {
				continue
			}
			if alarmTaskObjectString(object, field.key, "") != field.value.ValueString() {
				return false
			}
		}
		if !plan.Period.IsNull() && !plan.Period.IsUnknown() {
			actual, ok := alarmTaskNumber(object["Period"])
			if !ok || actual != float64(plan.Period.ValueInt64()) {
				return false
			}
		}
		if !plan.Threshold.IsNull() && !plan.Threshold.IsUnknown() {
			actual, ok := alarmTaskNumber(object["Threshold"])
			if !ok || actual != plan.Threshold.ValueFloat64() {
				return false
			}
		}
	}
	if !plan.EvaluationCount.IsNull() && !plan.EvaluationCount.IsUnknown() {
		actual, ok := alarmTaskNumber(object["EvaluationCount"])
		if !ok || actual != float64(plan.EvaluationCount.ValueInt64()) {
			return false
		}
	}
	if !plan.GroupId.IsNull() && !plan.GroupId.IsUnknown() {
		actual, ok := alarmTaskGroupIdRaw(object["Dimensions"])
		if !ok || actual != plan.GroupId.ValueInt64() {
			return false
		}
	}
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		current := alarmTaskBool(object["Enable"])
		if current.IsNull() || current.IsUnknown() || current.ValueBool() != plan.Enable.ValueBool() {
			return false
		}
	}
	if !plan.AlarmActions.IsNull() && !plan.AlarmActions.IsUnknown() {
		expected := make([]interface{}, 0, len(plan.AlarmActions.Elements()))
		for _, elem := range plan.AlarmActions.Elements() {
			if value, ok := elem.(types.String); ok && !value.IsNull() && !value.IsUnknown() {
				expected = append(expected, value.ValueString())
			}
		}
		if !alarmTaskSameStringSet(expected, object["AlarmActions"], "AlarmAction") {
			return false
		}
	}
	if !plan.Dimensions.IsNull() && !plan.Dimensions.IsUnknown() {
		actualMap := alarmTaskDimensionMap(object["Dimensions"])
		planElements := plan.Dimensions.Elements()
		if len(actualMap) != len(planElements) {
			return false
		}
		for key, elem := range planElements {
			value, ok := elem.(types.String)
			if !ok || value.IsNull() || value.IsUnknown() || actualMap[key] != value.ValueString() {
				return false
			}
		}
	}
	if !plan.Expressions.IsNull() && !plan.Expressions.IsUnknown() {
		if !alarmTaskSameExpressions(alarmTaskExpandExpressions(plan.Expressions), object["Expressions"]) {
			return false
		}
	}
	return true
}

// alarmTaskBaselineIds snapshots the alarm task ids that already exist for the
// scaling group and metric type before CreateAlarm runs. Adoption after an
// unconfirmed call only considers ids absent from this snapshot, so a task that
// existed before the call is never adopted. An omitted Name does not prevent
// the snapshot: the scaling group and metric type scope already identify the
// candidate set.
func alarmTaskBaselineIds(service *Service, ctx context.Context, request map[string]interface{}) (map[string]struct{}, bool, error) {
	scalingGroupId, _ := request["ScalingGroupId"].(string)
	if scalingGroupId == "" {
		return nil, false, fmt.Errorf("the CreateAlarm request has no ScalingGroupId")
	}
	metricType := requestStringValue(request["MetricType"])
	objects, err := service.ListAlarmTasks(ctx, scalingGroupId, metricType)
	if err != nil {
		return nil, false, err
	}
	ids := make(map[string]struct{}, len(objects))
	for _, object := range objects {
		if id, _ := object["AlarmTaskId"].(string); id != "" {
			ids[id] = struct{}{}
		}
	}
	return ids, true, nil
}

// alarmTaskCreateUnconfirmed reports whether a failed CreateAlarm may still
// have been applied. A decoded 4xx answer, a service rejection whose body could
// not be decoded, or a request that never reached the transport proves the
// create was refused; anything else leaves the outcome unknown.
func alarmTaskCreateUnconfirmed(err error) bool {
	if err == nil {
		return false
	}
	if alarmTaskErrorMatches(err, client.ErrRpcRejectedResponse) || alarmTaskErrorMatches(err, client.ErrRpcRequestNotSent) {
		return false
	}
	if sdkErr := alarmTaskSDKError(err); sdkErr != nil {
		status := tea.IntValue(sdkErr.StatusCode)
		if status >= 400 && status < 500 {
			return false
		}
		if status == 0 && strings.TrimSpace(tea.StringValue(sdkErr.Code)) != "" {
			return false
		}
	}
	return true
}

// alarmTaskErrorMatches reports whether target appears in the wrapped error
// chain, including the provider's ComplexError layers that carry their cause in
// a field instead of implementing Unwrap.
func alarmTaskErrorMatches(err error, target error) bool {
	for err != nil {
		if stderrors.Is(err, target) {
			return true
		}
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		return false
	}
	return false
}

// alarmTaskAdoptCreated looks up the alarm task an unconfirmed CreateAlarm may
// have left behind. Because a request abandoned at the retry window can still
// be committed by the service slightly later, the lookup is repeated within a
// bounded reconciliation window (capped by the remaining operation budget).
// Adoption requires exactly one new alarm task whose configuration matches the
// create request; a configured Name is compared, an omitted Name falls back to
// the scaling-group baseline and full configuration.
func alarmTaskAdoptCreated(service *Service, ctx context.Context, request map[string]interface{}, baselineIds map[string]struct{}) (map[string]interface{}, bool, error) {
	scalingGroupId, _ := request["ScalingGroupId"].(string)
	if scalingGroupId == "" {
		return nil, false, nil
	}
	metricType := requestStringValue(request["MetricType"])
	window := 20 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining < window {
			window = remaining
		}
	}
	if window <= 0 {
		return nil, false, nil
	}
	pollCtx, cancel := context.WithTimeout(ctx, window)
	defer cancel()
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"found", "give_up"}, window, 1*time.Second, func() (interface{}, string, error) {
		objects, err := service.ListAlarmTasks(pollCtx, scalingGroupId, metricType)
		if err != nil {
			return nil, "", err
		}
		match, ambiguous := alarmTaskFindAdoptable(objects, request, baselineIds)
		if ambiguous {
			return alarmTaskWaitMarker{}, "give_up", nil
		}
		if match != nil {
			return match, "found", nil
		}
		return alarmTaskWaitMarker{}, "pending", nil
	})
	raw, err := stateConf.WaitForStateContext(pollCtx)
	if err != nil {
		if pollCtx.Err() != nil {
			return nil, false, nil
		}
		return nil, false, err
	}
	if match, ok := raw.(map[string]interface{}); ok {
		return match, false, nil
	}
	// The only non-pending terminal state is give_up, reached on ambiguity.
	return nil, true, nil
}

// alarmTaskFindAdoptable returns the unique new alarm task matching the create
// request, or ambiguous=true when more than one candidate exists.
func alarmTaskFindAdoptable(objects []map[string]interface{}, request map[string]interface{}, baselineIds map[string]struct{}) (map[string]interface{}, bool) {
	var match map[string]interface{}
	seen := map[string]struct{}{}
	for _, object := range objects {
		id, _ := object["AlarmTaskId"].(string)
		if id == "" {
			continue
		}
		if _, existed := baselineIds[id]; existed {
			continue
		}
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		if !alarmTaskMatchesCreateRequest(object, request) {
			continue
		}
		seen[id] = struct{}{}
		if match != nil {
			return nil, true
		}
		match = object
	}
	return match, false
}

func alarmTaskMatchesCreateRequest(object, request map[string]interface{}) bool {
	if objectString, _ := object["ScalingGroupId"].(string); objectString != requestStringValue(request["ScalingGroupId"]) {
		return false
	}
	// Name is optional on CreateAlarm; only a configured name is compared, so a
	// nameless create can still be reconciled against its baseline snapshot.
	if expectedName := requestStringValue(request["Name"]); expectedName != "" {
		if objectString, _ := object["Name"].(string); objectString != expectedName {
			return false
		}
	}
	if alarmTaskObjectString(object, "MetricType", "system") != alarmTaskRequestString(request, "MetricType", "system") {
		return false
	}
	// Compare the request settings with their service defaults so a pre-existing
	// task with different defaults cannot match a minimal request. A multi-metric
	// request does not send the single-metric fields, and DescribeAlarms may omit
	// their top-level copies or synthesize different values, so they are not
	// compared in that mode.
	_, multiMetric := request["Expression"]
	stringFields := []struct{ key, def string }{
		{"Description", ""},
		{"Effective", "* * * * * ?"},
		{"ExpressionsLogicOperator", "&&"},
	}
	if !multiMetric {
		stringFields = append(stringFields,
			struct{ key, def string }{"Statistics", "Average"},
			struct{ key, def string }{"ComparisonOperator", ">="},
		)
	}
	for _, spec := range stringFields {
		// A response that omits Effective cannot distinguish the applied period
		// from the default, so the field is left out of the adoption match.
		if spec.key == "Effective" && alarmTaskObjectString(object, "Effective", "") == "" {
			continue
		}
		if alarmTaskObjectString(object, spec.key, spec.def) != alarmTaskRequestString(request, spec.key, spec.def) {
			return false
		}
	}
	if !multiMetric {
		expected := float64(300)
		if raw, ok := request["Period"]; ok {
			expected = float64(int64Value(raw))
		}
		if actual, ok := alarmTaskNumber(object["Period"]); !ok || actual != expected {
			return false
		}
	}
	// EvaluationCount is only compared when it was explicitly configured; the
	// service default is not echoed back for every request shape.
	if raw, ok := request["EvaluationCount"]; ok {
		actual, actualOK := alarmTaskNumber(object["EvaluationCount"])
		if !actualOK || actual != float64(int64Value(raw)) {
			return false
		}
	}
	if raw, ok := request["MetricName"]; ok {
		if alarmTaskObjectString(object, "MetricName", "") != requestStringValue(raw) {
			return false
		}
	}
	if expected, ok := request["Threshold"]; ok {
		actual, ok := alarmTaskNumber(object["Threshold"])
		expectedNumber, expectedOK := alarmTaskNumber(expected)
		if !ok || !expectedOK || actual != expectedNumber {
			return false
		}
	}
	if raw, ok := request["GroupId"]; ok {
		actual, found := alarmTaskGroupIdRaw(object["Dimensions"])
		expectedNumber, expectedOK := alarmTaskNumber(raw)
		if !found || !expectedOK || float64(actual) != expectedNumber {
			return false
		}
	}
	if expected, ok := request["AlarmAction"]; ok {
		if !alarmTaskSameStringSet(expected, object["AlarmActions"], "AlarmAction") {
			return false
		}
	}
	if expected, ok := request["Dimension"]; ok {
		if !alarmTaskSameDimensions(expected, object["Dimensions"]) {
			return false
		}
	}
	if expected, ok := request["Expression"]; ok {
		if !alarmTaskSameExpressions(expected, object["Expressions"]) {
			return false
		}
	}
	return true
}

func alarmTaskObjectString(object map[string]interface{}, key, def string) string {
	if value, _ := object[key].(string); strings.TrimSpace(value) != "" {
		return value
	}
	return def
}

func alarmTaskRequestString(request map[string]interface{}, key, def string) string {
	if value := requestStringValue(request[key]); strings.TrimSpace(value) != "" {
		return value
	}
	return def
}

func alarmTaskGroupIdRaw(raw interface{}) (int64, bool) {
	for _, item := range alarmTaskList(raw, "Dimension") {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if key, _ := entry["DimensionKey"].(string); key != alarmTaskDimensionGroupIdCamel {
			continue
		}
		value, _ := entry["DimensionValue"].(string)
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

func requestStringValue(raw interface{}) string {
	value, _ := raw.(string)
	return value
}

func int64Value(raw interface{}) int64 {
	switch value := raw.(type) {
	case int:
		return int64(value)
	case int64:
		return value
	case float64:
		return int64(value)
	}
	return 0
}

func alarmTaskSameStringSet(expected interface{}, raw interface{}, legacyKey string) bool {
	expectedList, ok := expected.([]interface{})
	if !ok {
		return false
	}
	actualList := alarmTaskList(raw, legacyKey)
	if len(expectedList) != len(actualList) {
		return false
	}
	remaining := map[string]int{}
	for _, item := range expectedList {
		remaining[fmt.Sprint(item)]++
	}
	for _, item := range actualList {
		key := fmt.Sprint(item)
		if remaining[key] == 0 {
			return false
		}
		remaining[key]--
	}
	return true
}

func alarmTaskSameDimensions(expected interface{}, raw interface{}) bool {
	expectedList, ok := expected.([]interface{})
	if !ok {
		return false
	}
	expectedMap := map[string]string{}
	for _, item := range expectedList {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := entry["DimensionKey"].(string)
		if key == "" || alarmTaskIsSystemDimension(key) {
			continue
		}
		value, _ := entry["DimensionValue"].(string)
		expectedMap[key] = value
	}
	actualMap := alarmTaskDimensionMap(raw)
	if len(expectedMap) != len(actualMap) {
		return false
	}
	for key, value := range expectedMap {
		if actualMap[key] != value {
			return false
		}
	}
	return true
}

func alarmTaskDimensionMap(raw interface{}) map[string]string {
	result := map[string]string{}
	for _, item := range alarmTaskList(raw, "Dimension") {
		entry, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := entry["DimensionKey"].(string)
		if key == "" || alarmTaskIsSystemDimension(key) {
			continue
		}
		value, _ := entry["DimensionValue"].(string)
		result[key] = value
	}
	return result
}

func alarmTaskSameExpressions(expected interface{}, raw interface{}) bool {
	expectedList, ok := expected.([]interface{})
	if !ok {
		return false
	}
	actualList := alarmTaskList(raw, "Expression")
	if len(expectedList) != len(actualList) {
		return false
	}
	remaining := map[string]int{}
	for _, item := range expectedList {
		entry, ok := item.(map[string]interface{})
		if !ok {
			return false
		}
		remaining[alarmTaskExpressionSignature(entry)]++
	}
	for _, item := range actualList {
		entry, ok := item.(map[string]interface{})
		if !ok {
			return false
		}
		key := alarmTaskExpressionSignature(entry)
		if remaining[key] == 0 {
			return false
		}
		remaining[key]--
	}
	return true
}

func alarmTaskExpressionSignature(entry map[string]interface{}) string {
	metricName, _ := entry["MetricName"].(string)
	operator, _ := entry["ComparisonOperator"].(string)
	statistics, _ := entry["Statistics"].(string)
	period, _ := alarmTaskNumber(entry["Period"])
	threshold, _ := alarmTaskNumber(entry["Threshold"])
	return fmt.Sprintf("%s|%s|%d|%s|%s", metricName, operator, int64(period), statistics, strconv.FormatFloat(threshold, 'f', -1, 64))
}
func alarmTaskSetString(request map[string]interface{}, key string, value types.String) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	if v := value.ValueString(); v != "" {
		request[key] = v
	}
}

func alarmTaskSetInt64(request map[string]interface{}, key string, value types.Int64) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	request[key] = value.ValueInt64()
}

func alarmTaskSetFloat64(request map[string]interface{}, key string, value types.Float64) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	request[key] = value.ValueFloat64()
}

func alarmTaskExpandStringSet(value types.Set) []interface{} {
	elems := value.Elements()
	result := make([]interface{}, 0, len(elems))
	for _, elem := range elems {
		if s, ok := elem.(types.String); ok && !s.IsNull() && !s.IsUnknown() && s.ValueString() != "" {
			result = append(result, s.ValueString())
		}
	}
	return result
}

func alarmTaskExpandDimensions(value types.Map) []interface{} {
	elems := value.Elements()
	keys := make([]string, 0, len(elems))
	for key := range elems {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]interface{}, 0, len(keys))
	for _, key := range keys {
		s, ok := elems[key].(types.String)
		if !ok || s.IsNull() || s.IsUnknown() {
			continue
		}
		result = append(result, map[string]interface{}{
			"DimensionKey":   key,
			"DimensionValue": s.ValueString(),
		})
	}
	return result
}

// alarmTaskExpandExpressions converts the expressions set to CreateAlarm /
// ModifyAlarm Expression entries. The threshold is sent as the shortest
// decimal string that round-trips to the configured float64, so create and
// update preserve the configured precision and the value read back matches
// the configuration.
func alarmTaskExpandExpressions(value types.Set) []interface{} {
	result := make([]interface{}, 0, len(value.Elements()))
	for _, elem := range value.Elements() {
		object, ok := elem.(types.Object)
		if !ok {
			continue
		}
		attrs := object.Attributes()
		item := map[string]interface{}{}
		if v, ok := attrs["metric_name"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
			item["MetricName"] = v.ValueString()
		}
		if v, ok := attrs["comparison_operator"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
			item["ComparisonOperator"] = v.ValueString()
		}
		if v, ok := attrs["period"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
			item["Period"] = v.ValueInt64()
		}
		if v, ok := attrs["statistics"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
			item["Statistics"] = v.ValueString()
		}
		if v, ok := attrs["threshold"].(types.Float64); ok && !v.IsNull() && !v.IsUnknown() {
			item["Threshold"] = strconv.FormatFloat(v.ValueFloat64(), 'f', -1, 64)
		}
		result = append(result, item)
	}
	return result
}

func alarmTaskExpressionAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"metric_name":         types.StringType,
		"comparison_operator": types.StringType,
		"period":              types.Int64Type,
		"statistics":          types.StringType,
		"threshold":           types.Float64Type,
	}
}

func alarmTaskState(ctx context.Context, object map[string]interface{}, prior alarmTaskResourceModel) (alarmTaskResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	id := alarmTaskUnknownString(object["AlarmTaskId"])
	model := alarmTaskResourceModel{
		Id:                       types.StringValue(id),
		ScalingGroupId:           alarmTaskString(object["ScalingGroupId"]),
		Name:                     alarmTaskString(object["Name"]),
		Description:              alarmTaskString(object["Description"]),
		MetricType:               alarmTaskString(object["MetricType"]),
		MetricName:               alarmTaskString(object["MetricName"]),
		Period:                   alarmTaskInt64(object["Period"]),
		Statistics:               alarmTaskString(object["Statistics"]),
		Threshold:                alarmTaskFloat64(object["Threshold"]),
		ComparisonOperator:       alarmTaskString(object["ComparisonOperator"]),
		EvaluationCount:          alarmTaskInt64(object["EvaluationCount"]),
		GroupId:                  alarmTaskGroupIdFromDimensions(object["Dimensions"]),
		Effective:                alarmTaskEchoedString(object["Effective"], prior.Effective),
		AlarmActions:             alarmTaskStringSet(object["AlarmActions"]),
		Dimensions:               alarmTaskDimensions(object["Dimensions"], prior.Dimensions),
		ExpressionsLogicOperator: alarmTaskString(object["ExpressionsLogicOperator"]),
		Enable:                   alarmTaskBool(object["Enable"]),
		AlarmTriggerState:        alarmTaskString(object["State"]),
		Timeouts:                 prior.Timeouts,
	}
	if model.Id.ValueString() == "" {
		model.Id = prior.Id
	}
	if model.ScalingGroupId.IsNull() {
		model.ScalingGroupId = prior.ScalingGroupId
	}

	configuredExpressions := !prior.Expressions.IsNull() && !prior.Expressions.IsUnknown() && len(prior.Expressions.Elements()) > 0
	expressions, expressionDiags := alarmTaskExpressionsFromAPI(ctx, object["Expressions"], object, configuredExpressions)
	diags.Append(expressionDiags...)
	if diags.HasError() {
		return model, diags
	}
	model.Expressions = expressions
	if !expressions.IsNull() {
		// A multi-metric alarm task keeps its conditions in expressions; the
		// single-metric fields are not part of its configuration and the API may
		// synthesize values for them. Keep the configured/prior values so the
		// state does not invent a conflicting single-metric configuration.
		model.MetricName = alarmTaskSettledString(prior.MetricName)
		model.Period = alarmTaskSettledInt64(prior.Period)
		model.Statistics = alarmTaskSettledString(prior.Statistics)
		model.Threshold = alarmTaskSettledFloat64(prior.Threshold)
		model.ComparisonOperator = alarmTaskSettledString(prior.ComparisonOperator)
	}
	return model, diags
}

func alarmTaskSettledString(value types.String) types.String {
	if value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

// alarmTaskEchoedString keeps the known prior value when an optional response
// field is absent, so a response that omits a restricted field never produces
// state that disagrees with the configuration.
func alarmTaskEchoedString(raw interface{}, prior types.String) types.String {
	if value := alarmTaskString(raw); !value.IsNull() {
		return value
	}
	return alarmTaskSettledString(prior)
}

func alarmTaskSettledInt64(value types.Int64) types.Int64 {
	if value.IsUnknown() {
		return types.Int64Null()
	}
	return value
}

func alarmTaskSettledFloat64(value types.Float64) types.Float64 {
	if value.IsUnknown() {
		return types.Float64Null()
	}
	return value
}

func alarmTaskExpressionsFromAPI(ctx context.Context, raw interface{}, top map[string]interface{}, configured bool) (types.Set, diag.Diagnostics) {
	var diags diag.Diagnostics
	objectType := types.ObjectType{AttrTypes: alarmTaskExpressionAttributeTypes()}
	list := alarmTaskList(raw, "Expression")
	// DescribeAlarms synthesizes one expression that mirrors the top-level
	// metric for a single-metric alarm task. That block was never configured,
	// so it must not appear in state; only a genuine multi-metric list is kept.
	if !configured && len(list) == 1 {
		if item, ok := list[0].(map[string]interface{}); ok && alarmTaskExpressionMirrorsTopMetric(item, top) {
			return types.SetNull(objectType), diags
		}
	}
	if len(list) == 0 {
		return types.SetNull(objectType), diags
	}
	elems := make([]attr.Value, 0, len(list))
	for _, item := range list {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		elems = append(elems, types.ObjectValueMust(objectType.AttrTypes, map[string]attr.Value{
			"metric_name":         alarmTaskString(object["MetricName"]),
			"comparison_operator": alarmTaskString(object["ComparisonOperator"]),
			"period":              alarmTaskInt64(object["Period"]),
			"statistics":          alarmTaskString(object["Statistics"]),
			"threshold":           alarmTaskFloat64(object["Threshold"]),
		}))
	}
	if len(elems) == 0 {
		return types.SetNull(objectType), diags
	}
	return types.SetValueMust(objectType, elems), diags
}

func alarmTaskDimensions(raw interface{}, prior types.Map) types.Map {
	list := alarmTaskList(raw, "Dimension")
	elems := make(map[string]attr.Value, len(list))
	for _, item := range list {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := object["DimensionKey"].(string)
		value, _ := object["DimensionValue"].(string)
		if key == "" || alarmTaskIsSystemDimension(key) {
			continue
		}
		elems[key] = types.StringValue(value)
	}
	if len(elems) == 0 {
		// Keep an explicitly configured empty map representable so a planned
		// empty map does not fight a null read-back.
		if !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) == 0 {
			return types.MapValueMust(types.StringType, map[string]attr.Value{})
		}
		return types.MapNull(types.StringType)
	}
	return types.MapValueMust(types.StringType, elems)
}

// alarmTaskGroupIdFromDimensions reads the application group id the service
// returns as the `groupId` dimension. DescribeAlarms does not expose it as a
// top-level field, so this is the only read-back source; when the dimension is
// absent the value is null rather than a silently retained prior value, so a
// configured group_id that did not take effect is reported as drift.
func alarmTaskGroupIdFromDimensions(raw interface{}) types.Int64 {
	for _, item := range alarmTaskList(raw, "Dimension") {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		key, _ := object["DimensionKey"].(string)
		if key != alarmTaskDimensionGroupIdCamel {
			continue
		}
		value, _ := object["DimensionValue"].(string)
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			return types.Int64Value(parsed)
		}
	}
	return types.Int64Null()
}

func alarmTaskIsSystemDimension(key string) bool {
	for _, dimension := range alarmTaskSystemDimensions {
		if key == dimension {
			return true
		}
	}
	return false
}

// alarmTaskExpressionMirrorsTopMetric reports whether expr is the single
// expression DescribeAlarms synthesizes from a single-metric alarm task.
func alarmTaskExpressionMirrorsTopMetric(expr, top map[string]interface{}) bool {
	name, _ := top["MetricName"].(string)
	if name == "" {
		return false
	}
	exprName, _ := expr["MetricName"].(string)
	if exprName != name {
		return false
	}
	for _, key := range []string{"Statistics", "ComparisonOperator"} {
		topValue, _ := top[key].(string)
		exprValue, _ := expr[key].(string)
		if topValue == "" || topValue != exprValue {
			return false
		}
	}
	for _, key := range []string{"Period", "Threshold"} {
		topValue, topOK := alarmTaskNumber(top[key])
		exprValue, exprOK := alarmTaskNumber(expr[key])
		if !topOK || !exprOK || topValue != exprValue {
			return false
		}
	}
	return true
}

func alarmTaskNumber(raw interface{}) (float64, bool) {
	switch v := raw.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case json.Number:
		parsed, err := v.Float64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseFloat(v, 64)
		return parsed, err == nil
	}
	return 0, false
}

func alarmTaskStringSet(raw interface{}) types.Set {
	list := alarmTaskList(raw, "AlarmAction")
	elems := make([]attr.Value, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok && s != "" {
			elems = append(elems, types.StringValue(s))
		}
	}
	return types.SetValueMust(types.StringType, elems)
}

func alarmTaskString(raw interface{}) types.String {
	s, ok := raw.(string)
	if !ok {
		return types.StringNull()
	}
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

func alarmTaskUnknownString(raw interface{}) string {
	s, _ := raw.(string)
	return s
}

func alarmTaskKnownString(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func alarmTaskInt64(raw interface{}) types.Int64 {
	switch v := raw.(type) {
	case nil:
		return types.Int64Null()
	case int:
		return types.Int64Value(int64(v))
	case int64:
		return types.Int64Value(v)
	case float64:
		return types.Int64Value(int64(v))
	case json.Number:
		if parsed, err := v.Int64(); err == nil {
			return types.Int64Value(parsed)
		}
	case string:
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			return types.Int64Value(parsed)
		}
	}
	return types.Int64Null()
}

func alarmTaskFloat64(raw interface{}) types.Float64 {
	switch v := raw.(type) {
	case nil:
		return types.Float64Null()
	case float64:
		return types.Float64Value(v)
	case float32:
		return types.Float64Value(float64(v))
	case int:
		return types.Float64Value(float64(v))
	case int64:
		return types.Float64Value(float64(v))
	case json.Number:
		if parsed, err := v.Float64(); err == nil {
			return types.Float64Value(parsed)
		}
	case string:
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
			return types.Float64Value(parsed)
		}
	}
	return types.Float64Null()
}

func alarmTaskBool(raw interface{}) types.Bool {
	switch v := raw.(type) {
	case bool:
		return types.BoolValue(v)
	case string:
		if parsed, err := strconv.ParseBool(v); err == nil {
			return types.BoolValue(parsed)
		}
	}
	return types.BoolNull()
}
