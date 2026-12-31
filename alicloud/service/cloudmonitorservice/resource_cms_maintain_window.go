package cloudmonitorservice

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	maintainWindowTypeName   = "alicloud_cms_maintain_window"
	maintainWindowProduct    = "Cms"
	maintainWindowAPIVersion = "2024-03-30"
	maintainWindowTimeout    = 5 * time.Minute
	// maintainWindowCollection is the CMS 2.0 ROA collection path; an item is
	// addressed by appending the escaped maintainWindowId.
	maintainWindowCollection = "/maintainWindows"
	// maintainWindowListPageSize and maintainWindowListMaxPages bound the
	// ListMaintainWindows walk used to recover a created id. Maintain window
	// quotas are far below that bound, so hitting it means the endpoint kept
	// returning a nextToken cursor and the scan is incomplete.
	maintainWindowListPageSize = 100
	maintainWindowListMaxPages = 100
	// maintainWindowCreateBaselineTimeout bounds the pre-create name lookup that
	// records which windows already exist, so recovery after an uncertain create
	// never adopts a pre-existing same-name window.
	maintainWindowCreateBaselineTimeout = 30 * time.Second
	// maintainWindowCreateTimeTolerance absorbs the service's second-granularity
	// createTime (the millisecond field is always 000 on the live service) plus
	// bounded host/service clock skew, so a window created by this call is not
	// rejected as foreign. It is the minimum one second: the ownership check
	// still rejects any window created more than about two seconds before the
	// call, so a pre-existing foreign same-name window is never adopted.
	maintainWindowCreateTimeTolerance = time.Second
)

// maintainWindowNotVisibleYet is the retry signal used while polling
// ListMaintainWindows after a create whose id still has to be resolved.
var maintainWindowNotVisibleYet = errors.New("maintain window is not visible in the workspace yet")

// maintainWindowNotConvergedYet is the retry signal used while polling
// GetMaintainWindow after an accepted write until the read-back reports the
// window and the values that were requested.
var maintainWindowNotConvergedYet = errors.New("maintain window read-back has not converged to the applied values yet")

// maintainWindowEmptyResponseErr marks a GetMaintainWindow 2xx response whose
// envelope carried no maintainWindow object; convergence and delete
// verification treat it like a not-yet-readable answer and keep polling.
var maintainWindowEmptyResponseErr = errors.New("GetMaintainWindow response did not contain maintainWindow")

// maintainWindowRetryCodes lists the CMS error codes retried on top of the shared
// retry policies: the CMS 417 FrequencyLimit rejection is neither 429 nor a
// "Throttling" substring, so a maintain window write or read that trips the
// account-level rate limit would otherwise fail hard instead of waiting.
var maintainWindowRetryCodes = []string{"FrequencyLimit"}

var (
	_ resource.Resource                     = (*maintainWindowResource)(nil)
	_ resource.ResourceWithImportState      = (*maintainWindowResource)(nil)
	_ resource.ResourceWithConfigValidators = (*maintainWindowResource)(nil)
	_ resource.ResourceWithModifyPlan       = (*maintainWindowResource)(nil)

	maintainWindowConditionAttrTypes = map[string]attr.Type{
		"field": types.StringType,
		"op":    types.StringType,
		"value": types.StringType,
	}

	maintainWindowFilterSettingAttrTypes = map[string]attr.Type{
		"expression": types.StringType,
		"relation":   types.StringType,
		"conditions": types.ListType{ElemType: types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}},
	}

	maintainWindowEffectTimeRangeAttrTypes = map[string]attr.Type{
		"day_in_week":          types.ListType{ElemType: types.Int64Type},
		"start_time_in_minute": types.Int64Type,
		"end_time_in_minute":   types.Int64Type,
	}

	maintainWindowEffectTimeRangeObjectType = types.ObjectType{AttrTypes: maintainWindowEffectTimeRangeAttrTypes}
)

// NewMaintainWindowResource returns the CMS 2.0 maintain window resource.
func NewMaintainWindowResource() resource.Resource {
	return &maintainWindowResource{}
}

type maintainWindowResource struct {
	fwadapt.ResourceBase
}

type maintainWindowResourceModel struct {
	Id                 types.String   `tfsdk:"id"`
	MaintainWindowId   types.String   `tfsdk:"maintain_window_id"`
	MaintainWindowName types.String   `tfsdk:"maintain_window_name"`
	Description        types.String   `tfsdk:"description"`
	Effective          types.String   `tfsdk:"effective"`
	StartTime          types.String   `tfsdk:"start_time"`
	EndTime            types.String   `tfsdk:"end_time"`
	EffectTimeRange    types.List     `tfsdk:"effect_time_range"`
	FilterSetting      types.Object   `tfsdk:"filter_setting"`
	Workspace          types.String   `tfsdk:"workspace"`
	RegionId           types.String   `tfsdk:"region_id"`
	Enable             types.Bool     `tfsdk:"enable"`
	UserId             types.String   `tfsdk:"user_id"`
	CreateTime         types.String   `tfsdk:"create_time"`
	UpdateTime         types.String   `tfsdk:"update_time"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
}

func (r *maintainWindowResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = maintainWindowTypeName
}

func (r *maintainWindowResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Cloud Monitor (CMS) 2.0 maintain window resource. At least one of `start_time`, `end_time`, `effective` or `effect_time_range` is required; CreateMaintainWindow and UpdateMaintainWindow reject a request that configures or leaves none of them.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.BlockAll(ctx),
			// filter_setting is a block rather than a nested attribute: the
			// provider serves native Framework resources at protocol v5, where
			// top-level nested attributes are rejected while blocks are accepted.
			"filter_setting": schema.SingleNestedBlock{
				Description: "The event filter of the maintain window. It is required on create and must contain at least one `conditions` entry.",
				Attributes: map[string]schema.Attribute{
					"expression": schema.StringAttribute{
						Optional: true,
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
						},
						Description: "The filter expression that combines the conditions, for example `1 and 2 or 3`. It takes precedence over `relation` when not empty. Removing the argument clears the stored expression on update, so the filter falls back to `relation`.",
					},
					"relation": schema.StringAttribute{
						Optional: true,
						Computed: true,
						Default:  stringdefault.StaticString("AND"),
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
						},
						Description: "The logical relationship between the conditions. Valid values: `AND`, `OR`. It is used only when `expression` is empty; the API defaults it to `AND`, and removing the argument restores the default `AND` on update.",
					},
				},
				Blocks: map[string]schema.Block{
					"conditions": schema.ListNestedBlock{
						Description: "The conditions that decide whether an event matches the maintain window. At least one condition is required.",
						NestedObject: schema.NestedBlockObject{
							Attributes: map[string]schema.Attribute{
								"field": schema.StringAttribute{
									Required: true,
									Validators: []validator.String{
										stringvalidator.LengthAtLeast(1),
									},
									Description: "The event field to match, expressed as a JSON path such as `labels.alertname`.",
								},
								"op": schema.StringAttribute{
									Required: true,
									Validators: []validator.String{
										stringvalidator.LengthAtLeast(1),
									},
									Description: "The comparison operator, such as `EQ`, `IN` or `CONTAIN`.",
								},
								"value": schema.StringAttribute{
									Required: true,
									Validators: []validator.String{
										stringvalidator.LengthAtLeast(1),
									},
									Description: "The value to compare the event field against. Several `IN` values are separated by commas.",
								},
							},
						},
						Validators: []validator.List{
							maintainWindowConditionsRequiredValidator{},
							listvalidator.SizeAtLeast(1),
							listvalidator.SizeAtMost(100),
						},
					},
				},
				Validators: []validator.Object{
					maintainWindowFilterSettingRequiredValidator{},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the resource, in the form `<maintain_window_id>:<workspace>`, with each component URL-path encoded (colons percent-encoded).",
			},
			"maintain_window_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the maintain window, returned by CreateMaintainWindow.",
			},
			"maintain_window_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 120),
				},
				Description: "The name of the maintain window. It must be unique within the workspace and cannot exceed 120 characters.",
			},
			"description": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 120),
				},
				Description: "The description of the maintain window. It cannot exceed 120 characters. Removing the argument clears the stored description on update.",
			},
			"effective": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The crontab expression that controls when the maintain window takes effect, such as `* * 14-18 ? * *`. When it is configured, at least one of `start_time`, `end_time` or `effect_time_range` must also be present. Removing the argument clears the stored expression on update.",
			},
			"start_time": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The start time of the one-time effective range, expressed as epoch milliseconds (a string), such as `1796868000000`. Removing the argument clears the stored value on update.",
			},
			"end_time": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The end time of the one-time effective range, expressed as epoch milliseconds (a string), such as `1796875200000`. Removing the argument clears the stored value on update.",
			},
			"effect_time_range": schema.ListAttribute{
				ElementType: maintainWindowEffectTimeRangeObjectType,
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.List{
					maintainWindowRetainedListPlanModifier{},
				},
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				Description: "The periodic time range in which the maintain window takes effect, as a single element list. Each element must set `day_in_week`, `start_time_in_minute` and `end_time_in_minute`: the resource is served at protocol v5, where object-type list elements carry no optional fields. `day_in_week` must be in ascending order without duplicates and the range must stay within one day. The window takes effect in this range on each configured `day_in_week`. Removing the argument keeps the stored range on update because `UpdateMaintainWindow` keeps an omitted `effectTimeRange` and rejects an empty object; configure a new range to change it.",
			},
			"workspace": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The name of the CMS workspace the maintain window belongs to. It is required by the backend and immutable after creation.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region of the maintain window.",
			},
			"enable": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the maintain window is enabled. The enable state is managed outside Terraform through the EnableMaintainWindow and DisableMaintainWindow APIs.",
			},
			"user_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the user that created the maintain window.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The creation time of the maintain window.",
			},
			"update_time": schema.StringAttribute{
				Computed:    true,
				Description: "The last update time of the maintain window.",
			},
		},
	}
}

// maintainWindowFilterSettingRequiredValidator rejects a missing filter_setting
// block. SingleNestedBlock has no Required field and the child size validators
// skip a null value, so without this a config that omits the block reaches
// Create without the contract-required FilterSetting.
type maintainWindowFilterSettingRequiredValidator struct{}

func (v maintainWindowFilterSettingRequiredValidator) Description(context.Context) string {
	return "filter_setting must be configured with at least one condition."
}

func (v maintainWindowFilterSettingRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v maintainWindowFilterSettingRequiredValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() {
		resp.Diagnostics.AddAttributeError(req.Path, "Missing required block",
			"filter_setting must be configured with at least one condition.")
	}
}

// maintainWindowConditionsRequiredValidator rejects a missing conditions block
// for the same reason as maintainWindowFilterSettingRequiredValidator: the
// size validators skip a null list, so the contract-required presence is
// enforced explicitly.
type maintainWindowConditionsRequiredValidator struct{}

func (v maintainWindowConditionsRequiredValidator) Description(context.Context) string {
	return "filter_setting.conditions must be configured with at least one condition."
}

func (v maintainWindowConditionsRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v maintainWindowConditionsRequiredValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() {
		resp.Diagnostics.AddAttributeError(req.Path, "Missing required block",
			"filter_setting.conditions must be configured with at least one condition.")
	}
}

// maintainWindowRetainedListPlanModifier keeps the prior state value in the
// plan when effect_time_range is removed: UpdateMaintainWindow keeps an omitted
// effectTimeRange and rejects an empty object, so the stored range cannot be
// cleared and must stay in the plan. The other removable attributes are cleared
// explicitly by sending an empty string or the default relation instead.
type maintainWindowRetainedListPlanModifier struct{}

func (m maintainWindowRetainedListPlanModifier) Description(context.Context) string {
	return "Retains the value of the state when the attribute is not configured, and settles an unreported value to null."
}

func (m maintainWindowRetainedListPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m maintainWindowRetainedListPlanModifier) PlanModifyList(ctx context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if !resp.PlanValue.IsUnknown() || !req.ConfigValue.IsNull() {
		return
	}
	if req.State.Raw.IsNull() {
		return
	}
	if req.StateValue.IsNull() {
		resp.PlanValue = types.ListNull(req.StateValue.ElementType(ctx))
		return
	}
	resp.PlanValue = req.StateValue
}

// ConfigValidators enforces the effect_time_range element ranges, which the
// protocol 5 schema cannot express: effect_time_range is a ListAttribute of
// ObjectType, so its element fields carry no schema validators.
func (r *maintainWindowResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		maintainWindowEffectTimeRangeValidator{},
	}
}

// ModifyPlan enforces the effective time-range requirement with the planned
// values instead of the configuration alone. Both CreateMaintainWindow and
// UpdateMaintainWindow reject a request without any of effective, start_time,
// end_time or effect_time_range, and effective additionally requires a time
// range. A replacement (a workspace change or terraform's -replace) plans a new
// object whose removed time arguments are null, so the plan is rejected here
// before the old maintain window is destroyed and Create is called without any
// time range. effect_time_range is still retained from the prior state by its
// plan modifier; the cleared strings are planned as null.
func (r *maintainWindowResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var config, plan maintainWindowResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if maintainWindowEffectiveRangePlanned(plan) {
		return
	}
	if !config.StartTime.IsNull() || !config.EndTime.IsNull() || !config.EffectTimeRange.IsNull() {
		// A configured time range whose value is only known after apply still
		// satisfies the requirement; Create re-checks the resolved value.
		return
	}
	effective := plan.Effective
	if effective.IsNull() || effective.IsUnknown() {
		effective = config.Effective
	}
	if !effective.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("effective"),
			"Missing effective time range",
			"effective requires at least one of start_time, end_time or effect_time_range to be configured.",
		)
		return
	}
	resp.Diagnostics.AddError(
		"Missing effective time range",
		"Maintain windows require at least one of start_time, end_time, effective or effect_time_range to be configured; CreateMaintainWindow and UpdateMaintainWindow reject a request without any of them.",
	)
}

type maintainWindowEffectTimeRangeValidator struct{}

func (v maintainWindowEffectTimeRangeValidator) Description(context.Context) string {
	return "Validates effect_time_range elements: day_in_week is an ascending duplicate-free list of 0 to 6, start_time_in_minute is 0 to 1438 and end_time_in_minute is 0 to 1439."
}

func (v maintainWindowEffectTimeRangeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v maintainWindowEffectTimeRangeValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config maintainWindowResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.EffectTimeRange.IsNull() || config.EffectTimeRange.IsUnknown() {
		return
	}
	for index, element := range config.EffectTimeRange.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		attrs := object.Attributes()
		dayPath := path.Root("effect_time_range").AtListIndex(index).AtMapKey("day_in_week")
		if value, ok := attrs["day_in_week"].(types.List); !ok || value.IsNull() {
			resp.Diagnostics.AddAttributeError(
				dayPath,
				"Missing effect_time_range field",
				"Each effect_time_range element must specify day_in_week, start_time_in_minute and end_time_in_minute.",
			)
		} else if !value.IsUnknown() {
			elements := value.Elements()
			if len(elements) == 0 {
				resp.Diagnostics.AddAttributeError(
					dayPath,
					"Invalid day_in_week",
					"day_in_week must contain at least one day between 0 and 6.",
				)
			}
			for itemIndex, item := range elements {
				day, ok := item.(types.Int64)
				if !ok || day.IsNull() {
					resp.Diagnostics.AddAttributeError(
						dayPath.AtListIndex(itemIndex),
						"Invalid day_in_week",
						"day_in_week entries must be integers between 0 and 6.",
					)
					continue
				}
				if day.IsUnknown() {
					continue
				}
				if day.ValueInt64() < 0 || day.ValueInt64() > 6 {
					resp.Diagnostics.AddAttributeError(
						dayPath.AtListIndex(itemIndex),
						"Invalid day_in_week",
						fmt.Sprintf("day_in_week must be between 0 and 6, got %d.", day.ValueInt64()),
					)
					continue
				}
				if itemIndex > 0 {
					if previous, ok := elements[itemIndex-1].(types.Int64); ok && !previous.IsNull() && !previous.IsUnknown() && day.ValueInt64() <= previous.ValueInt64() {
						resp.Diagnostics.AddAttributeError(
							dayPath.AtListIndex(itemIndex),
							"Invalid day_in_week",
							"day_in_week must be sorted in ascending order without duplicates so the list round-trips consistently.",
						)
					}
				}
			}
		}
		startPath := path.Root("effect_time_range").AtListIndex(index).AtMapKey("start_time_in_minute")
		startValue, startOK := attrs["start_time_in_minute"].(types.Int64)
		startKnown := false
		var startMinute int64
		if !startOK || startValue.IsNull() {
			resp.Diagnostics.AddAttributeError(
				startPath,
				"Missing effect_time_range field",
				"Each effect_time_range element must specify day_in_week, start_time_in_minute and end_time_in_minute.",
			)
		} else if !startValue.IsUnknown() {
			startKnown = true
			startMinute = startValue.ValueInt64()
			if startMinute < 0 || startMinute > 1438 {
				resp.Diagnostics.AddAttributeError(
					startPath,
					"Invalid start_time_in_minute",
					fmt.Sprintf("start_time_in_minute must be between 0 and 1438, got %d.", startMinute),
				)
			}
		}
		endPath := path.Root("effect_time_range").AtListIndex(index).AtMapKey("end_time_in_minute")
		endValue, endOK := attrs["end_time_in_minute"].(types.Int64)
		endKnown := false
		var endMinute int64
		if !endOK || endValue.IsNull() {
			resp.Diagnostics.AddAttributeError(
				endPath,
				"Missing effect_time_range field",
				"Each effect_time_range element must specify day_in_week, start_time_in_minute and end_time_in_minute.",
			)
		} else if !endValue.IsUnknown() {
			endKnown = true
			endMinute = endValue.ValueInt64()
			if endMinute < 0 || endMinute > 1439 {
				resp.Diagnostics.AddAttributeError(
					endPath,
					"Invalid end_time_in_minute",
					fmt.Sprintf("end_time_in_minute must be between 0 and 1439, got %d.", endMinute),
				)
			}
		}
		if startKnown && endKnown && startMinute >= endMinute {
			resp.Diagnostics.AddAttributeError(
				endPath,
				"Invalid effect_time_range",
				fmt.Sprintf("start_time_in_minute must be less than end_time_in_minute; the effective range cannot cross days (got %d and %d).", startMinute, endMinute),
			)
		}
	}
}

func (r *maintainWindowResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config maintainWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateMaintainWindow rejects a request without any effective time field,
	// so report the missing configuration before calling the write API. The
	// configuration is checked first because effect_time_range is
	// Optional+Computed and unknown when not configured; a plan that already
	// carries known values (retained from the prior state on an update, or
	// configured explicitly for a replacement) is accepted and sent as planned.
	// ModifyPlan rejects plans whose time arguments leave no effective time
	// before any replacement destroy happens.
	if !maintainWindowTimeRangeConfigured(config) && !maintainWindowTimeRangePlanned(plan) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: missing effective time", maintainWindowTypeName),
			"CreateMaintainWindow requires at least one of start_time, end_time, effective or effect_time_range to be configured.",
		)
		return
	}

	workspace := plan.Workspace.ValueString()
	windowName := plan.MaintainWindowName.ValueString()
	body, diags := maintainWindowRequestBody(plan, nil)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(maintainWindowValidateWriteTimeRange(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, maintainWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, opCancel := context.WithTimeout(ctx, operationTimeout)
	defer opCancel()
	deadline, _ := opCtx.Deadline()

	// Snapshot the maintain windows already carrying this name before the write
	// is attempted. A workspace rejects duplicate names, and an uncertain
	// create must never adopt a window that existed before this call.
	existingIDs, baselineKnown, baselineErr := r.maintainWindowExistingNameIDs(opCtx, deadline, workspace, windowName)
	if !baselineKnown {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: pre-create maintain window lookup failed", maintainWindowTypeName),
			fmt.Sprintf("Listing maintain windows named %q in workspace %q before the create failed, so recovering an uncertain create by name is disabled for this call: %v", windowName, workspace, baselineErr),
		)
	}

	query := map[string]*string{"workspace": helper.StringPointer(workspace)}
	// CreateMaintainWindow has no idempotency token, so it is sent at most once:
	// a retried POST after a throttling answer could create a second window or
	// hit a duplicate-name conflict for a window the first attempt already
	// created. Like the sibling subscription Create, no retry budget is allowed;
	// a throttling failure is treated as an uncertain outcome and resolved by
	// name under the same guardrails instead of being resent.
	createPolicy := helper.NonIdempotentWritePolicy()
	createPolicy.MaxThrottlingRetries = 0
	// createdAfter bounds which same-name window an uncertain create may adopt:
	// a window whose createTime predates this create call belongs to someone
	// else even if the pre-create list snapshot missed it. The bound is floored
	// to the service's second-granularity createTime and reduced by the minimum
	// precision/skew tolerance so this call's own window is not misclassified
	// as foreign, while older same-name windows still stay rejected.
	createStartedAt := time.Now()
	createdAfter := createStartedAt.Truncate(time.Second).Add(-maintainWindowCreateTimeTolerance)
	var requestAttempted atomic.Bool
	response, err := helper.RetryWithPolicy(opCtx, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout),
		createPolicy,
		func() (map[string]interface{}, error) {
			// Record that this attempt reached the send boundary before any
			// context check: a cancellation observed afterwards interrupted a
			// request that may already have been committed server-side.
			requestAttempted.Store(true)
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaWithContext(opCtx, "POST", maintainWindowProduct, maintainWindowAPIVersion, maintainWindowCollection, query, nil, body)
		})
	if logs.DebugOn() {
		logs.AddDebug("CreateMaintainWindow", response, body)
	}
	var id string
	if err != nil {
		// The non-idempotent create may have been committed by the server even
		// though the call ended with an error, including a throttling answer
		// that does not prove the POST was unprocessed. Only adopt a window
		// resolved by its workspace-unique name when the failure may have
		// happened after the request reached the server and the name did not
		// exist before this call; an explicit rejection or pre-request failure
		// stays an error, and a throttled create is never resent.
		if !maintainWindowCreateOutcomeUncertain(err, requestAttempted.Load()) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateMaintainWindow", maintainWindowTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, maintainWindowTypeName, maintainWindowCollection, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		if !baselineKnown || len(existingIDs) > 0 {
			detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, maintainWindowTypeName, maintainWindowCollection, errs.AlibabaCloudSdkGoERROR).Error()
			if !baselineKnown {
				detail += fmt.Sprintf(" The pre-create name lookup failed, so an existing maintain window named %q is not adopted; check the workspace for an unmanaged window before retrying.", windowName)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateMaintainWindow", maintainWindowTypeName),
				detail,
			)
			return
		}
		resolved, resolveErr := r.maintainWindowResolveCreatedID(opCtx, workspace, windowName, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout), existingIDs, createdAfter)
		if resolveErr != nil || resolved == "" {
			detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, maintainWindowTypeName, maintainWindowCollection, errs.AlibabaCloudSdkGoERROR).Error()
			detail += fmt.Sprintf(" The create outcome is uncertain and no maintain window named %q became visible in workspace %q; check the workspace for an unmanaged window before retrying.", windowName, workspace)
			if resolveErr != nil {
				detail += fmt.Sprintf(" Resolving it through ListMaintainWindows failed: %v.", resolveErr)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateMaintainWindow", maintainWindowTypeName),
				detail,
			)
			return
		}
		id = resolved
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: CreateMaintainWindow returned an error but the maintain window exists", maintainWindowTypeName),
			fmt.Sprintf("CreateMaintainWindow failed with %v, but a maintain window named %q exists in workspace %q with id %q. Its identity is saved to state so it is not left unmanaged; verify the maintain window before retrying.", err, windowName, workspace, id),
		)
	} else {
		var ok bool
		id, ok = maintainWindowStringID(response["maintainWindowId"])
		if !ok {
			// The create was accepted, so a response without an id must not lose
			// the created window. Resolve it by its workspace-unique name only
			// when the pre-create baseline proved the name absent, so an existing
			// same-name window is never adopted.
			if !baselineKnown {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: reading maintainWindowId", maintainWindowTypeName),
					fmt.Sprintf("CreateMaintainWindow did not return a non-empty string maintainWindowId. The pre-create name lookup also failed, so the created maintain window cannot be resolved by name; check workspace %q for an unmanaged maintain window named %q. Response: %v", workspace, windowName, response),
				)
				return
			}
			if len(existingIDs) > 0 {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: reading maintainWindowId", maintainWindowTypeName),
					fmt.Sprintf("CreateMaintainWindow did not return a non-empty string maintainWindowId, and maintain windows named %q already existed in workspace %q before this call, so the created window cannot be resolved by name; check the workspace for an unmanaged maintain window. Response: %v", windowName, workspace, response),
				)
				return
			}
			resolved, resolveErr := r.maintainWindowResolveCreatedID(opCtx, workspace, windowName, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout), existingIDs, createdAfter)
			if resolveErr != nil || resolved == "" {
				detail := "CreateMaintainWindow did not return a non-empty string maintainWindowId."
				if resolveErr != nil {
					detail += fmt.Sprintf(" Resolving it through ListMaintainWindows failed: %v.", resolveErr)
				} else {
					detail += " No maintain window with the configured name is visible in the workspace, so the created window could not be resolved; check the workspace for an orphaned maintain window."
				}
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: reading maintainWindowId", maintainWindowTypeName),
					fmt.Sprintf("%s Response: %v", detail, response),
				)
				return
			}
			id = resolved
		}
	}

	object, err := r.maintainWindowWaitForConvergedReadBack(opCtx, id, workspace, body, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout))
	if err != nil {
		// Keep the created identity in state so the maintain window stays
		// trackable when the read-back does not converge; Terraform marks the
		// resource as tainted and reports the non-convergence as an error.
		maintainWindowPersistPlanIdentity(&plan, id, workspace, r.Meta().RegionId)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: maintain window %s did not converge after CreateMaintainWindow", maintainWindowTypeName, id),
			fmt.Sprintf("CreateMaintainWindow was accepted but reading the window back did not converge to the applied values: %v. The maintain window identity was saved to state; check the window before retrying.", err),
		)
		return
	}

	model := maintainWindowStateFromObject(object, id, workspace, r.Meta().RegionId, &plan, nil)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *maintainWindowResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state maintainWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, workspace := maintainWindowSplitID(state.Id.ValueString())
	if id == "" {
		id = state.MaintainWindowId.ValueString()
	}
	if workspace == "" {
		workspace = state.Workspace.ValueString()
	}
	if id == "" || workspace == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid state", maintainWindowTypeName),
			fmt.Sprintf("state carries neither a composite id nor maintain_window_id with workspace (id=%q). Re-import with `<maintain_window_id>:<workspace>`.", state.Id.ValueString()),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, maintainWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, opCancel := context.WithTimeout(ctx, operationTimeout)
	defer opCancel()
	object, err := r.maintainWindowFind(opCtx, id, workspace, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetMaintainWindow", maintainWindowTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, maintainWindowItemPath(id), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model := maintainWindowStateFromObject(object, id, workspace, r.Meta().RegionId, nil, nil)
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *maintainWindowResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state maintainWindowResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// workspace is ForceNew, so the planned value still equals the stored one;
	// the identity is taken from the id to survive an imported state whose
	// separate attributes are only populated by Read.
	id, workspace := maintainWindowSplitID(plan.Id.ValueString())
	if id == "" {
		id = plan.MaintainWindowId.ValueString()
	}
	if workspace == "" {
		workspace = plan.Workspace.ValueString()
	}
	if id == "" || workspace == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing identity", maintainWindowTypeName),
			"cannot update the maintain window without maintain_window_id and workspace",
		)
		return
	}

	body, diags := maintainWindowRequestBody(plan, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(maintainWindowValidateWriteTimeRange(plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := map[string]*string{"workspace": helper.StringPointer(workspace)}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, maintainWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, opCancel := context.WithTimeout(ctx, operationTimeout)
	defer opCancel()
	// UpdateMaintainWindow targets one maintain window by id, so the idempotent
	// DefaultWritePolicy governs retries.
	response, err := helper.RetryWithPolicy(opCtx, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout),
		helper.DefaultWritePolicy().WithExtraCodes(maintainWindowRetryCodes...),
		func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaWithContext(opCtx, "PUT", maintainWindowProduct, maintainWindowAPIVersion, maintainWindowItemPath(id), query, nil, body)
		})
	if logs.DebugOn() {
		logs.AddDebug("UpdateMaintainWindow", response, body)
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateMaintainWindow", maintainWindowTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, maintainWindowItemPath(id), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err := r.maintainWindowWaitForConvergedReadBack(opCtx, id, workspace, body, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout))
	if err != nil {
		// A failed update must not persist the planned values as if they had
		// been applied: keeping the prior state leaves the difference visible to
		// the next plan so the update is retried instead of silently converged.
		maintainWindowPersistPlanIdentity(&state, id, workspace, r.Meta().RegionId)
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: maintain window %s did not converge after UpdateMaintainWindow", maintainWindowTypeName, id),
			fmt.Sprintf("UpdateMaintainWindow was accepted but reading the window back did not converge to the applied values: %v. The previous state is kept so the next apply retries the update; run terraform refresh to observe the remote values.", err),
		)
		return
	}

	model := maintainWindowStateFromObject(object, id, workspace, r.Meta().RegionId, &plan, &state)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *maintainWindowResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state maintainWindowResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, workspace := maintainWindowSplitID(state.Id.ValueString())
	if id == "" {
		id = state.MaintainWindowId.ValueString()
	}
	if workspace == "" {
		workspace = state.Workspace.ValueString()
	}
	if id == "" || workspace == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid state", maintainWindowTypeName),
			fmt.Sprintf("state carries neither a composite id nor maintain_window_id with workspace (id=%q). Fix the state or remove it before retrying destroy.", state.Id.ValueString()),
		)
		return
	}

	query := map[string]*string{"workspace": helper.StringPointer(workspace)}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, maintainWindowTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, opCancel := context.WithTimeout(ctx, operationTimeout)
	defer opCancel()
	deadline, _ := opCtx.Deadline()
	// DeleteMaintainWindow is idempotent by id; a not-found response means the
	// target is already gone and is treated as success.
	_, err := helper.RetryWithPolicy(opCtx, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout),
		helper.DefaultWritePolicy().WithExtraCodes(maintainWindowRetryCodes...),
		func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaWithContext(opCtx, "DELETE", maintainWindowProduct, maintainWindowAPIVersion, maintainWindowItemPath(id), query, nil, nil)
		})
	if err != nil {
		if maintainWindowAbsent(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteMaintainWindow", maintainWindowTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, maintainWindowItemPath(id), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Deletion refreshes the runtime cache asynchronously; wait with the shared
	// state helper for a read to report the record gone so a later CheckDestroy
	// does not observe a transiently visible window. Verification shares the
	// delete operation's deadline (no fresh budget) and reuses the same retry
	// policy as every other read (transient errors and the CMS FrequencyLimit
	// throttle are retried inside the remaining operation budget); a failure or
	// timeout is a delete error because the window is not confirmed gone and
	// the state must not be dropped silently.
	stateConf := helper.BuildStateConf(
		[]string{"Exists"},
		[]string{"Deleted"},
		time.Until(deadline),
		3*time.Second,
		func() (interface{}, string, error) {
			object, findErr := r.maintainWindowFind(opCtx, id, workspace, maintainWindowRemainingBudget(opCtx, maintainWindowTimeout))
			if findErr != nil {
				if errors.Is(findErr, maintainWindowEmptyResponseErr) {
					// A 2xx envelope without maintainWindow is not proof the
					// window is gone; keep waiting within the verification budget.
					return map[string]interface{}{"state": "Exists"}, "Exists", nil
				}
				return nil, "", findErr
			}
			if object == nil {
				return map[string]interface{}{"state": "Deleted"}, "Deleted", nil
			}
			return object, "Exists", nil
		},
	)
	if _, waitErr := stateConf.WaitForStateContext(opCtx); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: verifying maintain window %s is gone", maintainWindowTypeName, id),
			fmt.Sprintf("DeleteMaintainWindow succeeded but verifying the maintain window is gone did not finish: %v. Run terraform refresh or retry destroy to reconcile the state.", waitErr),
		)
	}
}

func (r *maintainWindowResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The composite ID carries the workspace the API needs for every read and
	// delete, so reject an import that omits it instead of leaving a state the
	// later read cannot refresh.
	id, workspace := maintainWindowSplitID(req.ID)
	if id == "" || workspace == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Invalid import ID for %s", maintainWindowTypeName),
			fmt.Sprintf("Import %s with the composite ID `<maintain_window_id>:<workspace>` (each component URL-path encoded, colons as %%3A), got %q.", maintainWindowTypeName, req.ID),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// maintainWindowFind reads one maintain window. A nil object with a nil error
// means the API reported it as not found.
func (r *maintainWindowResource) maintainWindowFind(ctx context.Context, id, workspace string, timeout time.Duration) (map[string]interface{}, error) {
	query := map[string]*string{"workspace": helper.StringPointer(workspace)}
	response, err := helper.RetryWithPolicy(ctx, timeout,
		helper.DefaultReadPolicy().WithExtraCodes(maintainWindowRetryCodes...),
		func() (map[string]interface{}, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return r.Meta().RoaWithContext(ctx, "GET", maintainWindowProduct, maintainWindowAPIVersion, maintainWindowItemPath(id), query, nil, nil)
		})
	if logs.DebugOn() {
		logs.AddDebug("GetMaintainWindow", response, nil)
	}
	if err != nil {
		if maintainWindowAbsent(err) {
			return nil, nil
		}
		return nil, err
	}
	object, ok := response["maintainWindow"].(map[string]interface{})
	if !ok || object == nil {
		return nil, fmt.Errorf("%w: %v", maintainWindowEmptyResponseErr, response)
	}
	return object, nil
}

// maintainWindowRemainingBudget returns the time left before the operation
// context's deadline; a bounded helper may only shorten it, never restart it.
func maintainWindowRemainingBudget(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return fallback
}

// maintainWindowExistingNameIDs snapshots the ids of maintain windows already
// carrying name before a create call. baselineKnown=false means the lookup
// failed and an uncertain create must not adopt anything by name. The lookup
// budget is the shorter of the remaining create budget and the baseline cap,
// derived from the operation context.
func (r *maintainWindowResource) maintainWindowExistingNameIDs(ctx context.Context, deadline time.Time, workspace, name string) (map[string]bool, bool, error) {
	budget := time.Until(deadline)
	if budget > maintainWindowCreateBaselineTimeout {
		budget = maintainWindowCreateBaselineTimeout
	}
	baselineCtx := ctx
	var cancel context.CancelFunc
	if budget > 0 {
		baselineCtx, cancel = context.WithTimeout(ctx, budget)
		defer cancel()
	}
	ids, err := helper.RetryWithPolicy(baselineCtx, budget,
		helper.DefaultReadPolicy().WithExtraCodes(maintainWindowRetryCodes...),
		func() ([]string, error) {
			if err := baselineCtx.Err(); err != nil {
				return nil, err
			}
			return r.maintainWindowScanExactNameIDs(baselineCtx, workspace, name)
		})
	if err != nil {
		return nil, false, err
	}
	existing := make(map[string]bool, len(ids))
	for _, id := range ids {
		existing[id] = true
	}
	return existing, true, nil
}

// maintainWindowListedWindow is one exact-name ListMaintainWindows entry: its
// id and createTime, used to decide whether a recovered window was created by
// the current call rather than pre-existing.
type maintainWindowListedWindow struct {
	ID         string
	CreateTime string
}

// maintainWindowScanExactNameIDs lists every maintain window in workspace whose
// maintainWindowName exactly equals name across all ListMaintainWindows pages.
func (r *maintainWindowResource) maintainWindowScanExactNameIDs(ctx context.Context, workspace, name string) ([]string, error) {
	matches, err := r.maintainWindowScanExactNameMatches(ctx, workspace, name)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(matches))
	for _, match := range matches {
		ids = append(ids, match.ID)
	}
	return ids, nil
}

// maintainWindowScanExactNameMatches lists every maintain window in workspace
// whose maintainWindowName exactly equals name across all ListMaintainWindows
// pages. The list API filters names by substring, so the exact match is decided
// here.
func (r *maintainWindowResource) maintainWindowScanExactNameMatches(ctx context.Context, workspace, name string) ([]maintainWindowListedWindow, error) {
	query := map[string]*string{
		"workspace":          helper.StringPointer(workspace),
		"maintainWindowName": helper.StringPointer(name),
		"maxResults":         helper.StringPointer(strconv.Itoa(maintainWindowListPageSize)),
	}
	matches := make([]maintainWindowListedWindow, 0, 1)
	for page := 0; page < maintainWindowListMaxPages; page++ {
		response, err := r.Meta().RoaWithContext(ctx, "GET", maintainWindowProduct, maintainWindowAPIVersion, maintainWindowCollection, query, nil, nil)
		if logs.DebugOn() {
			logs.AddDebug("ListMaintainWindows", response, nil)
		}
		if err != nil {
			return nil, err
		}
		listValue, ok := response["maintainWindowList"]
		if !ok {
			return nil, fmt.Errorf("ListMaintainWindows response did not contain maintainWindowList: %v", response)
		}
		list, ok := listValue.([]interface{})
		if !ok {
			return nil, fmt.Errorf("ListMaintainWindows maintainWindowList has unexpected type %T: %v", listValue, response)
		}
		matches = append(matches, maintainWindowExactNameMatchesFromList(list, name)...)
		// The last page may omit nextToken (or report it as null); a missing or
		// empty cursor ends pagination, and only a non-empty string token
		// continues the walk.
		tokenValue, ok := response["nextToken"]
		if !ok || tokenValue == nil {
			return matches, nil
		}
		nextToken, ok := tokenValue.(string)
		if !ok {
			return nil, fmt.Errorf("ListMaintainWindows nextToken has unexpected type %T: %v", tokenValue, response)
		}
		if nextToken == "" {
			return matches, nil
		}
		query["nextToken"] = helper.StringPointer(nextToken)
	}
	return nil, fmt.Errorf("ListMaintainWindows pagination did not finish within %d pages", maintainWindowListMaxPages)
}

// maintainWindowExactNameMatchesFromList returns the list entries whose
// maintainWindowName exactly matches name and whose maintainWindowId is usable;
// entries whose name matches without a usable id are skipped.
func maintainWindowExactNameMatchesFromList(list []interface{}, name string) []maintainWindowListedWindow {
	matches := make([]maintainWindowListedWindow, 0, 1)
	for _, item := range list {
		object, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if maintainWindowString(object["maintainWindowName"]).ValueString() != name {
			continue
		}
		id, ok := maintainWindowStringID(object["maintainWindowId"])
		if !ok {
			continue
		}
		createTime, _ := maintainWindowResponseScalarString(object["createTime"])
		matches = append(matches, maintainWindowListedWindow{ID: id, CreateTime: createTime})
	}
	return matches
}

// maintainWindowResolveCreatedID finds the maintain window created by a
// CreateMaintainWindow call whose response omitted maintainWindowId or ended
// with an uncertain error. The name is unique within a workspace; to avoid
// adopting a foreign window missed by an eventually consistent pre-create list
// snapshot, the resolved candidate must be the only new exact-name window and
// its createTime must not predate this create call. The lookup polls
// ListMaintainWindows inside the caller's operation context (never a fresh
// deadline); an empty id with a nil error means no new window became visible
// in time.
func (r *maintainWindowResource) maintainWindowResolveCreatedID(ctx context.Context, workspace, name string, timeout time.Duration, exclude map[string]bool, createdAfter time.Time) (string, error) {
	policy := helper.DefaultReadPolicy().
		WithExtraCodes(maintainWindowRetryCodes...).
		WithExtraRetryable(func(err error) bool {
			return errors.Is(err, maintainWindowNotVisibleYet)
		})
	resolved, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (string, error) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		matches, scanErr := r.maintainWindowScanExactNameMatches(ctx, workspace, name)
		if scanErr != nil {
			return "", scanErr
		}
		candidates := make([]maintainWindowListedWindow, 0, len(matches))
		for _, match := range matches {
			if !exclude[match.ID] {
				candidates = append(candidates, match)
			}
		}
		if len(candidates) == 0 {
			return "", maintainWindowNotVisibleYet
		}
		if len(candidates) > 1 {
			return "", fmt.Errorf("found %d new maintain windows named %q that were not in the pre-create snapshot; refusing to adopt any of them", len(candidates), name)
		}
		candidate := candidates[0]
		if !maintainWindowCreatedAtOrAfter(candidate.CreateTime, createdAfter) {
			return "", fmt.Errorf("maintain window %q named %q reports createTime %q that predates this create; refusing to adopt it", candidate.ID, name, candidate.CreateTime)
		}
		return candidate.ID, nil
	})
	if err != nil {
		if errors.Is(err, maintainWindowNotVisibleYet) || errors.Is(err, context.DeadlineExceeded) {
			return "", nil
		}
		return "", err
	}
	return resolved, nil
}

// maintainWindowCreatedAtOrAfter reports whether a createTime string proves the
// window was created no earlier than notBefore. An absent or unparseable
// createTime cannot prove ownership and is rejected.
func maintainWindowCreatedAtOrAfter(raw string, notBefore time.Time) bool {
	parsed, ok := maintainWindowParseCreateTime(raw)
	if !ok {
		return false
	}
	return !parsed.Before(notBefore)
}

func maintainWindowParseCreateTime(raw string) (time.Time, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return time.Time{}, false
	}
	if n, err := strconv.ParseInt(value, 10, 64); err == nil {
		if n >= 100000000000 {
			return time.UnixMilli(n), true
		}
		return time.Unix(n, 0), true
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		if f >= 100000000000 {
			return time.UnixMilli(int64(f)), true
		}
		return time.Unix(int64(f), 0), true
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// maintainWindowWaitForConvergedReadBack polls GetMaintainWindow after an
// accepted write until the window is readable and (when target is non-nil)
// reports the values that were requested. A window that is not found yet or
// still reports stale values is not treated as success: it is retried inside
// the caller's operation context (never a fresh deadline), and the last state
// is returned as an error when the budget ends.
func (r *maintainWindowResource) maintainWindowWaitForConvergedReadBack(ctx context.Context, id, workspace string, target map[string]interface{}, timeout time.Duration) (map[string]interface{}, error) {
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, maintainWindowNotConvergedYet)
	})
	object, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		found, findErr := r.maintainWindowFind(ctx, id, workspace, maintainWindowRemainingBudget(ctx, timeout))
		if findErr != nil {
			if errors.Is(findErr, maintainWindowEmptyResponseErr) {
				return nil, fmt.Errorf("%w: GetMaintainWindow returned a 2xx envelope without maintainWindow", maintainWindowNotConvergedYet)
			}
			return nil, findErr
		}
		if found == nil {
			return nil, fmt.Errorf("%w: GetMaintainWindow reports maintain window %s as not found", maintainWindowNotConvergedYet, id)
		}
		if target != nil && !maintainWindowReadBackMatches(found, target) {
			return nil, fmt.Errorf("%w: GetMaintainWindow still reports values that differ from the applied request", maintainWindowNotConvergedYet)
		}
		return found, nil
	})
	if err != nil {
		return nil, err
	}
	return object, nil
}

// maintainWindowReadBackMatches reports whether a GetMaintainWindow object
// reflects every field the applied request body sets. Only keys present in the
// body are compared, so server-defaulted values such as an omitted
// filter_setting.relation do not block convergence.
func maintainWindowReadBackMatches(object, body map[string]interface{}) bool {
	if object == nil || body == nil {
		return false
	}
	if want, ok := body["maintainWindowName"].(string); ok {
		if got, _ := maintainWindowResponseScalarString(object["maintainWindowName"]); got != want {
			return false
		}
	}
	for _, key := range []string{"description", "effective", "startTime", "endTime"} {
		want, ok := body[key].(string)
		if !ok {
			continue
		}
		if got, _ := maintainWindowResponseScalarString(object[key]); got != want {
			return false
		}
	}
	if want, ok := body["effectTimeRange"].(map[string]interface{}); ok {
		got, ok := object["effectTimeRange"].(map[string]interface{})
		if !ok || !maintainWindowRangeMatches(got, want) {
			return false
		}
	}
	if want, ok := body["filterSetting"].(map[string]interface{}); ok {
		got, ok := object["filterSetting"].(map[string]interface{})
		if !ok || !maintainWindowFilterSettingMatches(got, want) {
			return false
		}
	}
	return true
}

func maintainWindowFilterSettingMatches(got, want map[string]interface{}) bool {
	for _, key := range []string{"expression", "relation"} {
		expected, ok := want[key].(string)
		if !ok {
			continue
		}
		actual, _ := maintainWindowResponseScalarString(got[key])
		if actual != expected {
			return false
		}
	}
	expectedConditions, ok := want["conditions"].([]interface{})
	if !ok {
		return true
	}
	actualConditions, ok := got["conditions"].([]interface{})
	if !ok || len(actualConditions) != len(expectedConditions) {
		return false
	}
	for index, expected := range expectedConditions {
		wantCondition, ok := expected.(map[string]interface{})
		if !ok {
			continue
		}
		gotCondition, ok := actualConditions[index].(map[string]interface{})
		if !ok {
			return false
		}
		for _, key := range []string{"field", "op", "value"} {
			if value, ok := wantCondition[key].(string); ok {
				if actual, _ := maintainWindowResponseScalarString(gotCondition[key]); actual != value {
					return false
				}
			}
		}
	}
	return true
}

func maintainWindowRangeMatches(got, want map[string]interface{}) bool {
	if wantDays, ok := want["dayInWeek"]; ok {
		if !maintainWindowInt64SlicesEqual(maintainWindowInt64Slice(got["dayInWeek"]), maintainWindowInt64Slice(wantDays)) {
			return false
		}
	}
	for _, key := range []string{"startTimeInMinute", "endTimeInMinute"} {
		wantValue, ok := want[key].(int64)
		if !ok {
			continue
		}
		gotValue := maintainWindowInt64(got[key])
		if gotValue.IsNull() || gotValue.IsUnknown() || gotValue.ValueInt64() != wantValue {
			return false
		}
	}
	return true
}

func maintainWindowResponseScalarString(raw interface{}) (string, bool) {
	switch value := raw.(type) {
	case string:
		return value, true
	case json.Number:
		return value.String(), true
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64), true
	case float32:
		return strconv.FormatFloat(float64(value), 'f', -1, 32), true
	case int:
		return strconv.Itoa(value), true
	case int32:
		return strconv.FormatInt(int64(value), 10), true
	case int64:
		return strconv.FormatInt(value, 10), true
	}
	return "", false
}

func maintainWindowInt64Slice(raw interface{}) []int64 {
	switch value := raw.(type) {
	case []interface{}:
		out := make([]int64, 0, len(value))
		for _, item := range value {
			parsed := maintainWindowInt64(item)
			if parsed.IsNull() || parsed.IsUnknown() {
				return nil
			}
			out = append(out, parsed.ValueInt64())
		}
		return out
	case []int64:
		return append([]int64(nil), value...)
	case []int:
		out := make([]int64, 0, len(value))
		for _, item := range value {
			out = append(out, int64(item))
		}
		return out
	}
	return nil
}

func maintainWindowInt64SlicesEqual(a, b []int64) bool {
	canonicalA := maintainWindowCanonicalInt64Slice(a)
	canonicalB := maintainWindowCanonicalInt64Slice(b)
	if len(canonicalA) == 0 || len(canonicalA) != len(canonicalB) {
		return false
	}
	for i := range canonicalA {
		if canonicalA[i] != canonicalB[i] {
			return false
		}
	}
	return true
}

// maintainWindowCanonicalInt64Slice sorts and deduplicates a day list so the
// convergence comparison matches the canonical state mapping.
func maintainWindowCanonicalInt64Slice(in []int64) []int64 {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(in))
	out := make([]int64, 0, len(in))
	for _, value := range in {
		if seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// maintainWindowCreateOutcomeUncertain reports whether a failed
// CreateMaintainWindow call may have been committed by the server. Only
// failures that can happen after the request was sent and accepted for
// processing are uncertain; failures before any request reached the server
// (request configuration, DNS, dial, TLS, connection refused), explicit 4xx
// rejections and 408 timeouts did not create anything and are surfaced as-is.
// requestAttempted reports whether the attempt crossed the send boundary, so an
// in-flight cancellation stays uncertain while a cancellation observed before
// any attempt is a definite failure.
func maintainWindowCreateOutcomeUncertain(err error, requestAttempted bool) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return requestAttempted
	}
	// dara replaces a request interrupted by context expiry with the bare
	// context error, and the ROA wrapper wraps that in RoaRequestConfigError,
	// so a deadline expiry may have aborted an in-flight create and stays
	// uncertain even though it arrives inside the request-config wrapper.
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var configErr *client.RoaRequestConfigError
	if errors.As(err, &configErr) {
		return false
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return false
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && (opErr.Op == "dial" || opErr.Op == "proxyconnect") {
		return false
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return false
	}
	var recordErr tls.RecordHeaderError
	if errors.As(err, &recordErr) {
		return false
	}
	var certVerifyErr *tls.CertificateVerificationError
	if errors.As(err, &certVerifyErr) {
		return false
	}
	var unknownCA x509.UnknownAuthorityError
	if errors.As(err, &unknownCA) {
		return false
	}
	var hostErr x509.HostnameError
	if errors.As(err, &hostErr) {
		return false
	}
	var invalidErr x509.CertificateInvalidError
	if errors.As(err, &invalidErr) {
		return false
	}
	var decodeErr *client.RoaResponseDecodeError
	if errors.As(err, &decodeErr) {
		// A 429 throttling response does not prove the non-idempotent request
		// was not processed; other 4xx responses are explicit rejections even
		// when the body is not JSON. 2xx/5xx/unknown statuses stay uncertain.
		if decodeErr.StatusCode == http.StatusTooManyRequests {
			return true
		}
		if decodeErr.StatusCode >= 400 && decodeErr.StatusCode < 500 {
			return false
		}
		return true
	}
	var transportErr *client.RoaTransportError
	if errors.As(err, &transportErr) {
		return true
	}
	if maintainWindowThrottled(err) {
		return true
	}
	var teaErr *tea.SDKError
	if errors.As(err, &teaErr) {
		status := tea.IntValue(teaErr.StatusCode)
		if status == 408 {
			return false
		}
		// An unfollowed 3xx redirect does not prove the request was rejected:
		// the server may have accepted it before redirecting, so the outcome
		// stays unknown like the decode branch classification.
		if status >= 300 && status <= 399 {
			return true
		}
		if status >= 500 && status <= 599 {
			return true
		}
		switch helper.ClassifyRetryError(teaErr, nil) {
		case helper.RetryClassServer5xx, helper.RetryClassTransientInfra:
			return true
		}
		return false
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra, helper.RetryClassThrottling:
		return true
	default:
		return false
	}
}

// maintainWindowThrottled reports whether the service rejected the request for
// rate limiting. A throttling answer does not prove a non-idempotent Create was
// not processed, so Create never resends the POST and treats it like every
// other uncertain outcome, resolving the window by name under the create
// baseline guardrails.
func maintainWindowThrottled(err error) bool {
	if err == nil {
		return false
	}
	var decodeErr *client.RoaResponseDecodeError
	if errors.As(err, &decodeErr) && decodeErr.StatusCode == http.StatusTooManyRequests {
		return true
	}
	var teaErr *tea.SDKError
	if errors.As(err, &teaErr) {
		if tea.IntValue(teaErr.StatusCode) == http.StatusTooManyRequests {
			return true
		}
		switch tea.StringValue(teaErr.Code) {
		case "Rejected.Throttling", "Throttling", "FrequencyLimit":
			return true
		}
	}
	return helper.ClassifyRetryError(err, nil) == helper.RetryClassThrottling
}

// maintainWindowAbsent reports a missing maintain window. The Cms 2024-03-30
// contract signals absence with an HTTP status (404 or 400) plus a business
// absence code: ResourceNotFound/NotFound/"404", Workspace.NotFound,
// Environment.NotFound, MaintainWindowNotExists or WorkspaceNotExist (served
// with 400). An arbitrary 404/400 without an absence code, a 401/403, a 3xx, a
// 2xx error envelope, a 5xx or a message that merely contains "NotFound" stays
// an error and never removes state or makes Delete succeed silently.
func maintainWindowAbsent(err error) bool {
	if err == nil {
		return false
	}
	code := ""
	status := 0
	var teaErr *tea.SDKError
	var sdkErr interface{ ErrorCode() string }
	var daraErr interface{ GetCode() *string }
	var statusErr interface{ HTTPStatusCode() int }
	switch {
	case errors.As(err, &teaErr):
		code = tea.StringValue(teaErr.Code)
		status = tea.IntValue(teaErr.StatusCode)
	case errors.As(err, &sdkErr):
		code = sdkErr.ErrorCode()
		if httpErr, ok := sdkErr.(interface{ HttpStatus() int }); ok {
			status = httpErr.HttpStatus()
		}
	case errors.As(err, &daraErr):
		code = tea.StringValue(daraErr.GetCode())
	}
	if status == 0 && errors.As(err, &statusErr) {
		status = statusErr.HTTPStatusCode()
	}
	if status != http.StatusNotFound && status != http.StatusBadRequest {
		return false
	}
	return maintainWindowAbsenceCode(code)
}

// maintainWindowAbsenceCodes lists the business error codes the Cms 2024-03-30
// contract classifies as absence for the maintain window operations. Only
// these declared codes are matched, exactly: a suffix heuristic would turn an
// unrelated 400/404 business code (for example TaskNotExist or Something.NotFound)
// into absence and drop a live window from state.
var maintainWindowAbsenceCodes = map[string]bool{
	"404":                     true,
	"NotFound":                true,
	"ResourceNotFound":        true,
	"MaintainWindowNotExists": true,
	"MaintainWindowNotExist":  true,
	"MaintainWindow.NotFound": true,
	"WorkspaceNotExist":       true,
	"Workspace.NotFound":      true,
	"EnvironmentNotExist":     true,
	"Environment.NotFound":    true,
}

func maintainWindowAbsenceCode(code string) bool {
	if code == "" {
		return false
	}
	return maintainWindowAbsenceCodes[code]
}

// maintainWindowPathID URL-path encodes one component of a request path or the
// composite resource ID with colons percent-encoded, so a separator inside an
// id or workspace name cannot shift the composite split.
func maintainWindowPathID(value string) string {
	return strings.ReplaceAll(url.PathEscape(value), ":", "%3A")
}

func maintainWindowItemPath(id string) string {
	return fmt.Sprintf("%s/%s", maintainWindowCollection, maintainWindowPathID(id))
}

// maintainWindowJoinID builds the composite resource ID `<id>:<workspace>`.
// Both components are URL-path encoded with colons percent-encoded, so neither
// component can carry the raw separator and shift the split.
func maintainWindowJoinID(id, workspace string) string {
	return maintainWindowPathID(id) + ":" + maintainWindowPathID(workspace)
}

// maintainWindowSplitID decodes the composite resource ID built by
// maintainWindowJoinID. It returns empty parts when the value has no
// separator, a component is empty, or a component is not valid URL-path
// encoding, so callers fall back to the stored identity attributes or reject an
// invalid import instead of addressing a truncated window.
func maintainWindowSplitID(value string) (string, string) {
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", ""
	}
	id, idErr := url.PathUnescape(parts[0])
	workspace, workspaceErr := url.PathUnescape(parts[1])
	if idErr != nil || workspaceErr != nil || id == "" || workspace == "" {
		return "", ""
	}
	return id, workspace
}

// maintainWindowRequestBody maps the configured model to the
// MaintainWindowForModify body. The live service keeps a string field that is
// omitted from an update and clears it only when it is sent explicitly empty
// (observed for description, effective, startTime and endTime); removing those
// arguments from the configuration therefore sends an explicit empty string to
// clear the stored value. effect_time_range is retained in the plan and resent
// because UpdateMaintainWindow keeps an omitted effectTimeRange and rejects an
// empty object. filter_setting.expression is cleared with an explicit empty
// string when removed, while an omitted relation falls back to the server
// default AND. prior is the state the update starts from, nil for create.
func maintainWindowRequestBody(model maintainWindowResourceModel, prior *maintainWindowResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics

	priorModel := maintainWindowResourceModel{}
	if prior != nil {
		priorModel = *prior
	}
	body := map[string]interface{}{
		"maintainWindowName": model.MaintainWindowName.ValueString(),
	}
	maintainWindowBodyClearableString(body, "description", model.Description, priorModel.Description)
	maintainWindowBodyClearableString(body, "effective", model.Effective, priorModel.Effective)
	maintainWindowBodyClearableString(body, "startTime", model.StartTime, priorModel.StartTime)
	maintainWindowBodyClearableString(body, "endTime", model.EndTime, priorModel.EndTime)

	if !model.EffectTimeRange.IsNull() && !model.EffectTimeRange.IsUnknown() {
		elements := model.EffectTimeRange.Elements()
		if len(elements) > 0 {
			if object, ok := elements[0].(types.Object); ok && !object.IsNull() && !object.IsUnknown() {
				attrs := object.Attributes()
				effectTimeRange, rangeDiags := maintainWindowEffectTimeRangeBody(attrs)
				diags.Append(rangeDiags...)
				if !rangeDiags.HasError() {
					body["effectTimeRange"] = effectTimeRange
				}
			}
		}
	}

	if !model.FilterSetting.IsNull() && !model.FilterSetting.IsUnknown() {
		attrs := model.FilterSetting.Attributes()
		filterSetting := map[string]interface{}{}
		if value, ok := attrs["expression"].(types.String); ok {
			if !value.IsNull() && !value.IsUnknown() {
				filterSetting["expression"] = value.ValueString()
			} else if maintainWindowStateExpression(prior) != "" {
				// Send an explicit empty expression to clear a stored one so
				// relation takes effect.
				filterSetting["expression"] = ""
			}
		}
		if value, ok := attrs["relation"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
			filterSetting["relation"] = value.ValueString()
		}
		if value, ok := attrs["conditions"].(types.List); ok && !value.IsNull() && !value.IsUnknown() {
			conditions := make([]interface{}, 0, len(value.Elements()))
			for _, element := range value.Elements() {
				condition, ok := element.(types.Object)
				if !ok || condition.IsNull() || condition.IsUnknown() {
					diags.AddError(
						"Invalid filter_setting.conditions",
						"each filter_setting.conditions entry must be a known object",
					)
					continue
				}
				conditionAttrs := condition.Attributes()
				item := map[string]interface{}{}
				if v, ok := conditionAttrs["field"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
					item["field"] = v.ValueString()
				}
				if v, ok := conditionAttrs["op"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
					item["op"] = v.ValueString()
				}
				if v, ok := conditionAttrs["value"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
					item["value"] = v.ValueString()
				}
				conditions = append(conditions, item)
			}
			filterSetting["conditions"] = conditions
		}
		body["filterSetting"] = filterSetting
	}

	return body, diags
}

// maintainWindowBodyClearableString sends a known planned value, and sends an
// explicit empty string when the attribute was removed from the configuration
// but the prior state still stores a value: the service keeps an omitted
// string and only clears it on an explicit empty value.
func maintainWindowBodyClearableString(body map[string]interface{}, key string, planned, prior types.String) {
	if !planned.IsNull() && !planned.IsUnknown() {
		body[key] = planned.ValueString()
		return
	}
	if planned.IsUnknown() {
		return
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		body[key] = ""
	}
}

// maintainWindowEffectTimeRangeBody builds the effectTimeRange request body
// from resolved attribute values. It re-checks completeness and the in-day
// range after apply resolves values the plan-time validator saw as unknown.
func maintainWindowEffectTimeRangeBody(attrs map[string]attr.Value) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	effectTimeRange := map[string]interface{}{}
	dayList, ok := attrs["day_in_week"].(types.List)
	if !ok || dayList.IsNull() || dayList.IsUnknown() {
		diags.AddError("Invalid effect_time_range", "effect_time_range.day_in_week must be a known list with at least one day between 0 and 6.")
	} else if len(dayList.Elements()) == 0 {
		diags.AddError("Invalid effect_time_range", "day_in_week must contain at least one day between 0 and 6.")
	} else {
		days := make([]interface{}, 0, len(dayList.Elements()))
		var previousDay int64 = -1
		for _, item := range dayList.Elements() {
			day, ok := item.(types.Int64)
			if !ok || day.IsNull() || day.IsUnknown() {
				diags.AddError("Invalid effect_time_range", "effect_time_range.day_in_week entries must be known integers between 0 and 6.")
				continue
			}
			if day.ValueInt64() < 0 || day.ValueInt64() > 6 {
				diags.AddError("Invalid day_in_week", fmt.Sprintf("day_in_week must be between 0 and 6, got %d.", day.ValueInt64()))
				continue
			}
			if day.ValueInt64() <= previousDay {
				diags.AddError("Invalid day_in_week", "day_in_week must be sorted in ascending order without duplicates so the list round-trips consistently.")
				continue
			}
			previousDay = day.ValueInt64()
			days = append(days, day.ValueInt64())
		}
		if len(days) == len(dayList.Elements()) {
			effectTimeRange["dayInWeek"] = days
		}
	}
	start, startOK := maintainWindowKnownMinute(attrs["start_time_in_minute"])
	if !startOK {
		diags.AddError("Invalid effect_time_range", "effect_time_range.start_time_in_minute must be a known value between 0 and 1438.")
	} else if start < 0 || start > 1438 {
		diags.AddError("Invalid start_time_in_minute", fmt.Sprintf("start_time_in_minute must be between 0 and 1438, got %d.", start))
	} else {
		effectTimeRange["startTimeInMinute"] = start
	}
	end, endOK := maintainWindowKnownMinute(attrs["end_time_in_minute"])
	if !endOK {
		diags.AddError("Invalid effect_time_range", "effect_time_range.end_time_in_minute must be a known value between 0 and 1439.")
	} else if end < 0 || end > 1439 {
		diags.AddError("Invalid end_time_in_minute", fmt.Sprintf("end_time_in_minute must be between 0 and 1439, got %d.", end))
	} else {
		effectTimeRange["endTimeInMinute"] = end
	}
	if startOK && endOK && start >= end {
		diags.AddError("Invalid effect_time_range", fmt.Sprintf("start_time_in_minute must be less than end_time_in_minute; the effective range cannot cross days (got %d and %d).", start, end))
	}
	return effectTimeRange, diags
}

func maintainWindowKnownMinute(raw attr.Value) (int64, bool) {
	value, ok := raw.(types.Int64)
	if !ok || value.IsNull() || value.IsUnknown() {
		return 0, false
	}
	return value.ValueInt64(), true
}

// maintainWindowValidateWriteTimeRange rejects a write whose resolved values
// still miss the effective time requirement after apply resolves plan values:
// effective must be paired with at least one of the time range fields, and a
// write must carry at least one effective time field before it reaches the API
// (the live service rejects both Create and Update without any of them).
func maintainWindowValidateWriteTimeRange(model maintainWindowResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	hasEffective := !model.Effective.IsNull() && !model.Effective.IsUnknown()
	hasRange := maintainWindowEffectiveRangeInBody(model)
	if hasEffective && !hasRange {
		diags.AddAttributeError(
			path.Root("effective"),
			"Missing effective time range",
			"effective requires at least one of start_time, end_time or effect_time_range to be configured.",
		)
		return diags
	}
	if !hasEffective && !hasRange {
		diags.AddError(
			"Missing effective time range",
			"Maintain windows require at least one of start_time, end_time, effective or effect_time_range to be configured.",
		)
	}
	return diags
}

// maintainWindowEffectiveRangeInBody reports whether the write body carries a
// known value for at least one of the API-required time range fields.
func maintainWindowEffectiveRangeInBody(model maintainWindowResourceModel) bool {
	if !model.StartTime.IsNull() && !model.StartTime.IsUnknown() {
		return true
	}
	if !model.EndTime.IsNull() && !model.EndTime.IsUnknown() {
		return true
	}
	if model.EffectTimeRange.IsNull() || model.EffectTimeRange.IsUnknown() {
		return false
	}
	elements := model.EffectTimeRange.Elements()
	if len(elements) == 0 {
		return false
	}
	object, ok := elements[0].(types.Object)
	return ok && !object.IsNull() && !object.IsUnknown()
}

// maintainWindowTimeRangeConfigured reports whether the configuration sets at
// least one effective time field; a value not yet known still counts as set.
func maintainWindowTimeRangeConfigured(model maintainWindowResourceModel) bool {
	return !model.Effective.IsNull() || !model.StartTime.IsNull() || !model.EndTime.IsNull() || !model.EffectTimeRange.IsNull()
}

// maintainWindowTimeRangePlanned reports whether the plan carries a known
// effective time value, for example a configured value or an effect_time_range
// retained from the prior state.
func maintainWindowTimeRangePlanned(model maintainWindowResourceModel) bool {
	if !model.Effective.IsNull() && !model.Effective.IsUnknown() {
		return true
	}
	return maintainWindowEffectiveRangePlanned(model)
}

// maintainWindowEffectiveRangePlanned reports whether the plan carries a known
// value for at least one of the API-required time range fields: start_time,
// end_time or effect_time_range. A known effective alone does not satisfy the
// time range requirement.
func maintainWindowEffectiveRangePlanned(model maintainWindowResourceModel) bool {
	if !model.StartTime.IsNull() && !model.StartTime.IsUnknown() {
		return true
	}
	if !model.EndTime.IsNull() && !model.EndTime.IsUnknown() {
		return true
	}
	return !model.EffectTimeRange.IsNull() && !model.EffectTimeRange.IsUnknown()
}

// maintainWindowStateExpression returns the filter expression recorded in the
// prior state, or an empty string when none is stored.
func maintainWindowStateExpression(prior *maintainWindowResourceModel) string {
	if prior == nil || prior.FilterSetting.IsNull() || prior.FilterSetting.IsUnknown() {
		return ""
	}
	value, ok := prior.FilterSetting.Attributes()["expression"].(types.String)
	if !ok || value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

// maintainWindowStateFromObject maps one GetMaintainWindow result into the
// resource model. The identity is taken from the request (id and workspace)
// so the state keeps the configured identity; every data attribute comes from
// the API response.
func maintainWindowStateFromObject(object map[string]interface{}, id, workspace, regionId string, plan, prior *maintainWindowResourceModel) maintainWindowResourceModel {
	// The API normally echoes every field it was sent. A key the response omits
	// keeps the value the apply already settled (the planned value, or the prior
	// state for computed attributes the plan cannot know) so the persisted state
	// matches the apply instead of producing an
	// inconsistent-result-after-apply error. A key the response reports as an
	// explicit empty string or null clears the stored value instead of falling
	// back to the planned value.
	fallback := maintainWindowStateFallback(plan, prior)
	filterSetting := maintainWindowFilterSettingState(object["filterSetting"], &fallback)
	effectTimeRange := maintainWindowEffectTimeRangeState(object["effectTimeRange"], &fallback)
	return maintainWindowResourceModel{
		Id:                 types.StringValue(maintainWindowJoinID(id, workspace)),
		MaintainWindowId:   types.StringValue(id),
		MaintainWindowName: maintainWindowStateString(object, "maintainWindowName", fallback.MaintainWindowName),
		Description:        maintainWindowStateString(object, "description", fallback.Description),
		Effective:          maintainWindowStateString(object, "effective", fallback.Effective),
		StartTime:          maintainWindowStateString(object, "startTime", fallback.StartTime),
		EndTime:            maintainWindowStateString(object, "endTime", fallback.EndTime),
		EffectTimeRange:    effectTimeRange,
		FilterSetting:      filterSetting,
		Workspace:          maintainWindowStringOr(object["workspace"], workspace),
		RegionId:           types.StringValue(regionId),
		Enable:             maintainWindowBoolOrFallback(object["enable"], fallback.Enable),
		UserId:             maintainWindowStateString(object, "userId", fallback.UserId),
		CreateTime:         maintainWindowStateString(object, "createTime", fallback.CreateTime),
		UpdateTime:         maintainWindowStateString(object, "updateTime", fallback.UpdateTime),
	}
}

// maintainWindowResponseString maps one response key to its state string. The
// second return reports whether the key exists in the response: an explicit
// null or empty string is present and clears the stored value, so only a key
// the response omitted falls back to the planned or prior value.
func maintainWindowResponseString(object map[string]interface{}, key string) (types.String, bool) {
	raw, present := object[key]
	if !present {
		return types.StringNull(), false
	}
	if value, ok := maintainWindowResponseScalarString(raw); ok && value != "" {
		return types.StringValue(value), true
	}
	return types.StringNull(), true
}

func maintainWindowStateString(object map[string]interface{}, key string, fallback types.String) types.String {
	if value, present := maintainWindowResponseString(object, key); present {
		return value
	}
	if !fallback.IsNull() && !fallback.IsUnknown() {
		return fallback
	}
	return types.StringNull()
}

// maintainWindowStateFallback merges the planned model with the prior state so
// a read-back that omits a key keeps the value the apply already settled. The
// plan owns the clearable optional strings: a planned null means the value was
// cleared, so a prior value must not be resurrected when the response omits an
// empty key (UpdateMaintainWindow omits cleared startTime/endTime). The prior
// state fills only the computed attributes the plan carries as unknown.
func maintainWindowStateFallback(plan, prior *maintainWindowResourceModel) maintainWindowResourceModel {
	fallback := maintainWindowResourceModel{}
	if prior != nil {
		fallback = *prior
	}
	if plan == nil {
		return fallback
	}
	fallback.MaintainWindowName = maintainWindowFirstKnownString(plan.MaintainWindowName, fallback.MaintainWindowName)
	fallback.Description = plan.Description
	fallback.Effective = plan.Effective
	fallback.StartTime = plan.StartTime
	fallback.EndTime = plan.EndTime
	fallback.UserId = maintainWindowFirstKnownString(plan.UserId, fallback.UserId)
	fallback.CreateTime = maintainWindowFirstKnownString(plan.CreateTime, fallback.CreateTime)
	fallback.UpdateTime = maintainWindowFirstKnownString(plan.UpdateTime, fallback.UpdateTime)
	if !plan.EffectTimeRange.IsNull() && !plan.EffectTimeRange.IsUnknown() {
		fallback.EffectTimeRange = plan.EffectTimeRange
	}
	if !plan.FilterSetting.IsNull() && !plan.FilterSetting.IsUnknown() {
		fallback.FilterSetting = plan.FilterSetting
	}
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		fallback.Enable = plan.Enable
	}
	return fallback
}

func maintainWindowFirstKnownString(values ...types.String) types.String {
	for _, value := range values {
		if !value.IsNull() && !value.IsUnknown() {
			return value
		}
	}
	return types.StringNull()
}

func maintainWindowBoolOrFallback(raw interface{}, fallback types.Bool) types.Bool {
	if value := maintainWindowBool(raw); !value.IsNull() {
		return value
	}
	if !fallback.IsNull() && !fallback.IsUnknown() {
		return fallback
	}
	return types.BoolNull()
}

func maintainWindowEffectTimeRangeState(raw interface{}, fallback *maintainWindowResourceModel) types.List {
	attrs := map[string]attr.Value{
		"day_in_week":          types.ListNull(types.Int64Type),
		"start_time_in_minute": types.Int64Null(),
		"end_time_in_minute":   types.Int64Null(),
	}
	present := map[string]bool{}
	if object, ok := raw.(map[string]interface{}); ok {
		if _, ok := object["dayInWeek"]; ok {
			present["day_in_week"] = true
			attrs["day_in_week"] = maintainWindowInt64List(object["dayInWeek"])
		}
		if _, ok := object["startTimeInMinute"]; ok {
			present["start_time_in_minute"] = true
			attrs["start_time_in_minute"] = maintainWindowInt64(object["startTimeInMinute"])
		}
		if _, ok := object["endTimeInMinute"]; ok {
			present["end_time_in_minute"] = true
			attrs["end_time_in_minute"] = maintainWindowInt64(object["endTimeInMinute"])
		}
	}
	if fallback != nil && !fallback.EffectTimeRange.IsNull() && !fallback.EffectTimeRange.IsUnknown() {
		if elements := fallback.EffectTimeRange.Elements(); len(elements) > 0 {
			if planned, ok := elements[0].(types.Object); ok && !planned.IsNull() && !planned.IsUnknown() {
				plannedAttrs := planned.Attributes()
				for _, key := range []string{"day_in_week", "start_time_in_minute", "end_time_in_minute"} {
					if present[key] {
						continue
					}
					if value, ok := plannedAttrs[key]; ok && !value.IsNull() && !value.IsUnknown() {
						attrs[key] = value
					}
				}
			}
		}
	}
	if maintainWindowObjectIsEmpty(attrs) {
		return types.ListNull(maintainWindowEffectTimeRangeObjectType)
	}
	return types.ListValueMust(maintainWindowEffectTimeRangeObjectType, []attr.Value{
		types.ObjectValueMust(maintainWindowEffectTimeRangeAttrTypes, attrs),
	})
}

func maintainWindowFilterSettingState(raw interface{}, fallback *maintainWindowResourceModel) types.Object {
	object, ok := raw.(map[string]interface{})
	if !ok {
		if fallback != nil && !fallback.FilterSetting.IsNull() && !fallback.FilterSetting.IsUnknown() {
			return fwKnownValue(fallback.FilterSetting).(types.Object)
		}
		return types.ObjectNull(maintainWindowFilterSettingAttrTypes)
	}
	attrs := map[string]attr.Value{
		"expression": types.StringNull(),
		"relation":   types.StringNull(),
		"conditions": types.ListNull(types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}),
	}
	_, expressionPresent := object["expression"]
	if value, present := maintainWindowResponseString(object, "expression"); present {
		attrs["expression"] = value
	}
	_, relationPresent := object["relation"]
	if value, present := maintainWindowResponseString(object, "relation"); present {
		attrs["relation"] = value
	}
	_, conditionsPresent := object["conditions"]
	if conditionsPresent {
		attrs["conditions"] = maintainWindowConditionState(object["conditions"])
	}
	if fallback != nil && !fallback.FilterSetting.IsNull() && !fallback.FilterSetting.IsUnknown() {
		plannedAttrs := fallback.FilterSetting.Attributes()
		if !expressionPresent {
			if value, ok := plannedAttrs["expression"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
				attrs["expression"] = value
			}
		}
		if !relationPresent {
			if value, ok := plannedAttrs["relation"].(types.String); ok && !value.IsNull() && !value.IsUnknown() {
				attrs["relation"] = value
			}
		}
		if !conditionsPresent {
			if value, ok := plannedAttrs["conditions"].(types.List); ok && !value.IsNull() && !value.IsUnknown() {
				attrs["conditions"] = fwKnownValue(value).(types.List)
			}
		}
	}
	if maintainWindowObjectIsEmpty(attrs) {
		return types.ObjectNull(maintainWindowFilterSettingAttrTypes)
	}
	return types.ObjectValueMust(maintainWindowFilterSettingAttrTypes, attrs)
}

func maintainWindowConditionState(raw interface{}) types.List {
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
		return types.ListNull(types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes})
	}
	elementType := types.ObjectType{AttrTypes: maintainWindowConditionAttrTypes}
	elements := make([]attr.Value, 0, len(list))
	for _, item := range list {
		condition, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		elements = append(elements, types.ObjectValueMust(maintainWindowConditionAttrTypes, map[string]attr.Value{
			"field": maintainWindowString(condition["field"]),
			"op":    maintainWindowString(condition["op"]),
			"value": maintainWindowString(condition["value"]),
		}))
	}
	if len(elements) == 0 {
		return types.ListNull(elementType)
	}
	return types.ListValueMust(elementType, elements)
}

func maintainWindowObjectIsEmpty(attrs map[string]attr.Value) bool {
	for _, value := range attrs {
		if value != nil && !value.IsNull() && !value.IsUnknown() {
			return false
		}
	}
	return true
}

func maintainWindowString(raw interface{}) types.String {
	if value, ok := raw.(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

func maintainWindowStringOr(raw interface{}, fallback string) types.String {
	if value, ok := raw.(string); ok && value != "" {
		return types.StringValue(value)
	}
	if fallback != "" {
		return types.StringValue(fallback)
	}
	return types.StringNull()
}

func maintainWindowBool(raw interface{}) types.Bool {
	if value, ok := raw.(bool); ok {
		return types.BoolValue(value)
	}
	return types.BoolNull()
}

func maintainWindowInt64(raw interface{}) types.Int64 {
	switch value := raw.(type) {
	case json.Number:
		if i, err := value.Int64(); err == nil {
			return types.Int64Value(i)
		}
		if f, err := value.Float64(); err == nil {
			return types.Int64Value(int64(f))
		}
	case float64:
		return types.Int64Value(int64(value))
	case float32:
		return types.Int64Value(int64(value))
	case int:
		return types.Int64Value(int64(value))
	case int32:
		return types.Int64Value(int64(value))
	case int64:
		return types.Int64Value(value)
	case string:
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return types.Int64Null()
		}
		if i, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			return types.Int64Value(i)
		}
		if f, err := strconv.ParseFloat(trimmed, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return types.Int64Value(int64(f))
		}
	}
	return types.Int64Null()
}

// maintainWindowInt64List maps a response number list to state, keeping a
// canonical ascending unique order so the state matches the convergence
// comparison's set semantics and the next plan stays stable.
func maintainWindowInt64List(raw interface{}) types.List {
	list, ok := raw.([]interface{})
	if !ok || len(list) == 0 {
		return types.ListNull(types.Int64Type)
	}
	values := make([]int64, 0, len(list))
	seen := make(map[int64]bool, len(list))
	for _, item := range list {
		number := maintainWindowInt64(item)
		if number.IsNull() || number.IsUnknown() {
			continue
		}
		if seen[number.ValueInt64()] {
			continue
		}
		seen[number.ValueInt64()] = true
		values = append(values, number.ValueInt64())
	}
	if len(values) == 0 {
		return types.ListNull(types.Int64Type)
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.Int64Value(value))
	}
	return types.ListValueMust(types.Int64Type, elements)
}

func maintainWindowStringID(raw interface{}) (string, bool) {
	value, ok := raw.(string)
	if !ok || value == "" {
		return "", false
	}
	return value, true
}

// maintainWindowPersistPlanIdentity fills the identity attributes of a plan or
// prior state that is persisted without a read-back and settles the remaining
// unknown computed attributes so the stored model is fully known.
func maintainWindowPersistPlanIdentity(model *maintainWindowResourceModel, id, workspace, regionId string) {
	model.Id = types.StringValue(maintainWindowJoinID(id, workspace))
	model.MaintainWindowId = types.StringValue(id)
	model.Workspace = types.StringValue(workspace)
	model.RegionId = types.StringValue(regionId)
	model.EffectTimeRange = fwKnownValue(model.EffectTimeRange).(types.List)
	model.FilterSetting = fwKnownValue(model.FilterSetting).(types.Object)
	model.Description = fwKnownValue(model.Description).(types.String)
	model.Effective = fwKnownValue(model.Effective).(types.String)
	model.StartTime = fwKnownValue(model.StartTime).(types.String)
	model.EndTime = fwKnownValue(model.EndTime).(types.String)
	model.Enable = fwKnownValue(model.Enable).(types.Bool)
	model.UserId = fwKnownValue(model.UserId).(types.String)
	model.CreateTime = fwKnownValue(model.CreateTime).(types.String)
	model.UpdateTime = fwKnownValue(model.UpdateTime).(types.String)
}
