package cms

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	logs "github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	resourcevalidator "github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const subscriptionTypeName = "alicloud_cms_subscription"

const subscriptionDefaultTimeout = 5 * time.Minute

// subscriptionDefaultEnable is the documented default of the optional enable
// attribute. A read with no confirmed value, such as the first read after an
// import, falls back to it when the response omits the switch.
const subscriptionDefaultEnable = true

var (
	_ resource.Resource                     = &subscriptionResource{}
	_ resource.ResourceWithImportState      = &subscriptionResource{}
	_ resource.ResourceWithConfigValidators = &subscriptionResource{}
)

func NewSubscriptionResource() resource.Resource {
	return &subscriptionResource{}
}

type subscriptionResource struct {
	fwadapt.ResourceBase
}

type subscriptionResourceModel struct {
	Id                     types.String                       `tfsdk:"id"`
	SubscriptionName       types.String                       `tfsdk:"subscription_name"`
	Description            types.String                       `tfsdk:"description"`
	Workspace              types.String                       `tfsdk:"workspace"`
	NotifyStrategyId       types.String                       `tfsdk:"notify_strategy_id"`
	Timeouts               timeouts.Value                     `tfsdk:"timeouts"`
	Enable                 types.Bool                         `tfsdk:"enable"`
	SubscribeLegacyEvent   types.Bool                         `tfsdk:"subscribe_legacy_event"`
	FilterSetting          []subscriptionFilterSettingModel   `tfsdk:"filter_setting"`
	PushingSetting         []subscriptionPushingSettingModel  `tfsdk:"pushing_setting"`
	WorkspaceFilterSetting []subscriptionWorkspaceFilterModel `tfsdk:"workspace_filter_setting"`
	AgentConfig            []subscriptionAgentConfigModel     `tfsdk:"agent_config"`
	UserId                 types.String                       `tfsdk:"user_id"`
	SubscriptionType       types.String                       `tfsdk:"subscription_type"`
	RegionId               types.String                       `tfsdk:"region_id"`
	CreateTime             types.String                       `tfsdk:"create_time"`
	UpdateTime             types.String                       `tfsdk:"update_time"`
}

type subscriptionFilterSettingModel struct {
	Conditions []subscriptionConditionModel `tfsdk:"conditions"`
	Expression types.String                 `tfsdk:"expression"`
	Relation   types.String                 `tfsdk:"relation"`
}

type subscriptionConditionModel struct {
	Field types.String `tfsdk:"field"`
	Op    types.String `tfsdk:"op"`
	Value types.String `tfsdk:"value"`
}

type subscriptionPushingSettingModel struct {
	AlertActionIds   types.List   `tfsdk:"alert_action_ids"`
	RestoreActionIds types.List   `tfsdk:"restore_action_ids"`
	TemplateUuid     types.String `tfsdk:"template_uuid"`
	ResponsePlanId   types.String `tfsdk:"response_plan_id"`
}

type subscriptionWorkspaceFilterModel struct {
	WorkspaceUuids types.List `tfsdk:"workspace_uuids"`
}

type subscriptionAgentConfigModel struct {
	AgentUuid types.String                  `tfsdk:"agent_uuid"`
	Routes    []subscriptionAgentRouteModel `tfsdk:"routes"`
}

type subscriptionAgentRouteModel struct {
	Channels        []subscriptionAgentChannelModel         `tfsdk:"channels"`
	EffectTimeRange []subscriptionAgentEffectTimeRangeModel `tfsdk:"effect_time_range"`
}

type subscriptionAgentChannelModel struct {
	ChannelType        types.String `tfsdk:"channel_type"`
	Receivers          types.List   `tfsdk:"receivers"`
	EnabledSubChannels types.List   `tfsdk:"enabled_sub_channels"`
}

type subscriptionAgentEffectTimeRangeModel struct {
	TimeZone          types.String `tfsdk:"time_zone"`
	DayInWeek         types.List   `tfsdk:"day_in_week"`
	StartTimeInMinute types.Int64  `tfsdk:"start_time_in_minute"`
	EndTimeInMinute   types.Int64  `tfsdk:"end_time_in_minute"`
}

func (r *subscriptionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = subscriptionTypeName
}

func (r *subscriptionResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		subscriptionChannelValidator{},
		subscriptionBlockValidator{},
		// expression and relation are mutually exclusive; the framework skips
		// the check while either value is still unknown, and the write-path
		// validation rejects a pair that only resolves at apply time.
		resourcevalidator.Conflicting(
			path.MatchRoot("filter_setting").AtListIndex(0).AtName("expression"),
			path.MatchRoot("filter_setting").AtListIndex(0).AtName("relation"),
		),
	}
}

func (r *subscriptionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subscription_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"workspace": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"notify_strategy_id": schema.StringAttribute{
				Computed: true,
			},
			"enable": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(subscriptionDefaultEnable),
			},
			"subscribe_legacy_event": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
			},
			"user_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// The type is derived by the service from the agent binding: it is
			// absent from both write models, and `agent_config` is updatable, so
			// the value may change during an update. Copying the prior state
			// would then fail the apply with an inconsistent planned value, so
			// the plan keeps it unknown and the read fills it in.
			"subscription_type": schema.StringAttribute{
				Computed: true,
			},
			"region_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"create_time": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"update_time": schema.StringAttribute{
				Computed: true,
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.BlockAll(ctx),
			"filter_setting": schema.ListNestedBlock{
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"expression": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"relation": schema.StringAttribute{
							// The service defaults the relation to AND and echoes it even
							// when the configuration uses expression instead.
							Optional: true,
							Computed: true,
							Validators: []validator.String{
								stringvalidator.OneOf("AND", "OR"),
							},
						},
					},
					Blocks: map[string]schema.Block{
						"conditions": schema.ListNestedBlock{
							Validators: []validator.List{
								listvalidator.SizeAtMost(100),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"field": schema.StringAttribute{
										Required: true,
									},
									"op": schema.StringAttribute{
										Required: true,
										Validators: []validator.String{
											stringvalidator.OneOf("IN", "CONTAIN", "EQ"),
										},
									},
									"value": schema.StringAttribute{
										Required: true,
									},
								},
							},
						},
					},
				},
			},
			"pushing_setting": schema.ListNestedBlock{
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"alert_action_ids": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Validators: []validator.List{
								listvalidator.SizeAtLeast(1),
								subscriptionListElementsValidator{},
							},
						},
						"restore_action_ids": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Validators: []validator.List{
								listvalidator.SizeAtLeast(1),
								subscriptionListElementsValidator{},
							},
						},
						"template_uuid": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"response_plan_id": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
				},
			},
			"workspace_filter_setting": schema.ListNestedBlock{
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"workspace_uuids": schema.ListAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Validators: []validator.List{
								listvalidator.SizeAtLeast(1),
								subscriptionListElementsValidator{},
							},
						},
					},
				},
			},
			"agent_config": schema.ListNestedBlock{
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"agent_uuid": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
					Blocks: map[string]schema.Block{
						"routes": schema.ListNestedBlock{
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									"channels": schema.ListNestedBlock{
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"channel_type": schema.StringAttribute{
													Optional: true,
													Validators: []validator.String{
														stringvalidator.LengthAtLeast(1),
													},
												},
												"receivers": schema.ListAttribute{
													Optional:    true,
													ElementType: types.StringType,
													Validators: []validator.List{
														listvalidator.SizeAtLeast(1),
														subscriptionListElementsValidator{},
													},
												},
												"enabled_sub_channels": schema.ListAttribute{
													Optional:    true,
													ElementType: types.StringType,
													Validators: []validator.List{
														listvalidator.SizeAtLeast(1),
														subscriptionListElementsValidator{},
													},
												},
											},
										},
									},
									"effect_time_range": schema.ListNestedBlock{
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"time_zone": schema.StringAttribute{
													Optional: true,
													Validators: []validator.String{
														stringvalidator.LengthAtLeast(1),
													},
												},
												"day_in_week": schema.ListAttribute{
													Optional:    true,
													ElementType: types.Int64Type,
													Validators: []validator.List{
														listvalidator.SizeAtLeast(1),
														listvalidator.ValueInt64sAre(int64validator.Between(0, 6)),
														subscriptionListElementsValidator{},
													},
												},
												"start_time_in_minute": schema.Int64Attribute{
													Optional: true,
												},
												"end_time_in_minute": schema.Int64Attribute{
													Optional: true,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *subscriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan subscriptionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Values that only resolve after plan are validated here, before any request
	// is built: the framework validates the configuration before plan and skips
	// an unknown value, so an invalid resolved combination would otherwise reach
	// the service.
	resp.Diagnostics.Append(r.validateSubscriptionWrite(ctx, req.Config, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, subscriptionDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	action := "/subscriptions"
	request := expandSubscriptionRequest(plan)
	response, err := r.roaCall(ctx, action, request, false, func() (map[string]interface{}, error) {
		// Every attempt runs inside the operation context, so cancelling the
		// operation or reaching its deadline aborts the HTTP exchange, and no
		// automatic retry is issued: every retry goes through roaCall, which
		// observes the context before the next attempt. CreateSubscription is not
		// replayed, because the API has no idempotency token: a request that
		// already created the subscription would otherwise create a second,
		// orphaned one.
		return r.Meta().RoaWithContext(ctx, "POST", "Cms", "2024-03-30", action, subscriptionQuery(plan.Workspace), nil, request)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateSubscription", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()+
				subscriptionUnknownWriteSuffix(ctx, err, fmt.Sprintf(" Check the workspace for a subscription named %q before retrying: a request whose response was lost may already have created it.", plan.SubscriptionName.ValueString())),
		)
		return
	}

	id, _ := response["subscriptionId"].(string)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateSubscription", subscriptionTypeName),
			"CreateSubscription returned an empty subscriptionId; the subscription was created but cannot be tracked in state.",
		)
		return
	}

	// Persist the identity as soon as it is known: every later step can fail,
	// and without it the created subscription could neither be refreshed nor destroyed.
	identity := subscriptionIdentityState(plan, id)
	resp.Diagnostics.Append(resp.State.Set(ctx, identity)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := ctx.Err(); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: after CreateSubscription", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()+
				" The confirmed subscription ID has been retained in state so the subscription can be refreshed or destroyed.",
		)
		return
	}

	// A created subscription is enabled by default, but the switch is reported
	// asynchronously. Both the default and an explicit true must be confirmed
	// before the response is written to state: a lagging read that still omits
	// the switch, or still reports it as false, is not success.
	enable := true
	if !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		enable = plan.Enable.ValueBool()
	}

	var object map[string]interface{}
	if !enable {
		// The switch is changed only once the created subscription is readable.
		if _, err := r.waitSubscriptionReadable(ctx, id, plan.Workspace, request, nil); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, "/subscriptions/"+id, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		if err := r.setSubscriptionEnable(ctx, id, plan.Workspace, false); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling DisableSubscription", subscriptionTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, "/subscriptions/"+id+"/disable", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// The disable operation returns before the change is visible, and a
	// response that only carries the switch can still hold a partially applied
	// body. Wait for the requested configuration and the target switch together
	// instead of accepting the first read that reports the switch.
	object, err = r.waitSubscriptionUpdate(ctx, id, plan.Workspace, request, nil, &enable)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the subscription state", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, "/subscriptions/"+id, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	state, err := subscriptionState(object, identity, plan, r.Meta().RegionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *subscriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state subscriptionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, subscriptionDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// The state id is the composite <workspace>:<subscription_id> that also
	// feeds terraform import. GetSubscription requires the workspace query, so
	// the workspace travels with the id instead of relying on the attribute
	// alone. A value without the separator is still honored as a bare
	// subscription id next to the workspace attribute, which keeps unit
	// fixtures readable; every state this provider writes is composite.
	workspace := state.Workspace.ValueString()
	subscriptionId := state.Id.ValueString()
	if parsedWorkspace, parsedId, ok := subscriptionSplitID(subscriptionId); ok {
		workspace, subscriptionId = parsedWorkspace, parsedId
	}
	object, err := NewSubscriptionService(r.Meta()).DescribeSubscription(ctx, subscriptionId, workspace)
	if err != nil {
		if subscriptionNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, "/subscriptions/"+subscriptionId, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	next, err := subscriptionState(object, state, state, r.Meta().RegionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *subscriptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state subscriptionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(r.validateSubscriptionWrite(ctx, req.Config, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, subscriptionDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// The state id is the composite <workspace>:<subscription_id>; only the
	// subscription part appears in the request path and the waiter loops.
	id := state.Id.ValueString()
	if _, parsedId, ok := subscriptionSplitID(id); ok {
		id = parsedId
	}
	var object map[string]interface{}
	var err error
	var expectedEnable *bool

	if !plan.Enable.Equal(state.Enable) && !plan.Enable.IsNull() && !plan.Enable.IsUnknown() {
		enable := plan.Enable.ValueBool()
		expectedEnable = &enable
		suffix := "enable"
		if !enable {
			suffix = "disable"
		}
		if err := r.setSubscriptionEnable(ctx, id, state.Workspace, enable); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling /%s", subscriptionTypeName, suffix),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, "/subscriptions/"+id+"/"+suffix, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	action := fmt.Sprintf("/subscriptions/%s", subscriptionPathID(id))
	request := subscriptionRequestForConfig(plan, state)
	removed := subscriptionRemovedPaths(plan, state)
	if len(removed) == 0 && subscriptionRequestsEqual(expandSubscriptionRequest(state), request) {
		// Only the enable/disable state changed: the body is untouched, so no
		// body update is sent. The state is still rebuilt from a read that
		// confirms the stored configuration together with the requested switch:
		// a partial response that carries only the name and the switch must not
		// overwrite the description and the filter blocks already in state.
		object, err := r.waitSubscriptionUpdate(ctx, id, state.Workspace, expandSubscriptionRequest(state), nil, expectedEnable)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		next, err := subscriptionState(object, state, plan, r.Meta().RegionId)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
				err.Error(),
			)
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
		return
	}

	_, err = r.roaCall(ctx, action, request, true, func() (map[string]interface{}, error) {
		return r.Meta().RoaWithContext(ctx, "PUT", "Cms", "2024-03-30", action, subscriptionQuery(state.Workspace), nil, request)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateSubscription", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	object, err = r.waitSubscriptionUpdate(ctx, id, state.Workspace, request, removed, expectedEnable)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	next, err := subscriptionState(object, state, plan, r.Meta().RegionId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetSubscription", subscriptionTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *subscriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state subscriptionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, subscriptionDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// The state id is the composite <workspace>:<subscription_id>; only the
	// subscription part appears in the request path.
	subscriptionId := state.Id.ValueString()
	if _, parsedId, ok := subscriptionSplitID(subscriptionId); ok {
		subscriptionId = parsedId
	}
	action := fmt.Sprintf("/subscriptions/%s", subscriptionPathID(subscriptionId))
	var rawErr error
	_, err := r.roaCall(ctx, action, subscriptionQuery(state.Workspace), true, func() (map[string]interface{}, error) {
		response, callErr := r.Meta().RoaWithContext(ctx, "DELETE", "Cms", "2024-03-30", action, subscriptionQuery(state.Workspace), nil, nil)
		rawErr = callErr
		return response, callErr
	})
	if err != nil {
		if subscriptionIsResourceNotFound(rawErr) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteSubscription", subscriptionTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, subscriptionTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
	}
}

// ImportState accepts <workspace>:<subscription_id>. Each component uses URL-path
// percent-encoding when needed, so encoded colons cannot shift the object identity.
// The composite value is stored in the state id verbatim, so the import block that
// tooling regenerates from the state id round-trips. A bare subscription id is
// rejected: GetSubscription answers a request without the workspace query with
// InvalidParameterValue (the workspace is required in practice), so the id alone
// cannot resolve the object and the workspace has to be part of the import.
func (r *subscriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	workspace, subscriptionId, ok := subscriptionSplitID(req.ID)
	if !ok {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			fmt.Sprintf("Expected an import ID in the form <workspace>:<subscription_id> with URL-path-encoded components, got %q. A bare subscription id is not accepted because the workspace is required to read the subscription.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), subscriptionJoinID(workspace, subscriptionId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace"), workspace)...)
}

// roaCall runs one Cms write with a bounded retry loop. The loop runs in the
// caller's goroutine instead of retry.RetryContext, whose callback goroutine may
// outlive the cancelled call and race with the caller on the response value.
// The caller's context is checked before every attempt and every backoff, so no
// request is issued after the deadline; each request runs inside the operation
// context, so a cancellation or the deadline aborts the HTTP exchange and a
// response that does arrive is returned to the caller.
// replay reports whether the verb is safe to resend: PUT and DELETE are applied
// at most once for the same payload, while CreateSubscription has no idempotency
// token and is therefore sent exactly once. A throttling rejection is not proof
// that the service never processed the request: the first attempt may already
// have been accepted before the gateway throttled a later one, so a non-replayable
// Create is never resent, and its outcome is reported as unknown instead.
func (r *subscriptionResource) roaCall(ctx context.Context, action string, logPayload interface{}, replay bool, call func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	wait := subscriptionBackoff(ctx)
	for {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		response, err := call()
		if err == nil {
			logs.AddDebug(action, response, logPayload)
			return response, nil
		}
		// Retry throttling only for idempotent reads or replayable writes within
		// the same operation context, including bare 429 responses without a
		// Throttling code: helper.NeedRetry only inspects the code and message, so
		// subscriptionThrottled must join the classification here. A non-replayable
		// Create is never resent because its server-side outcome is unknown.
		throttled := subscriptionThrottled(err)
		if !(subscriptionRetryable(err) || throttled) || !replay {
			logs.AddDebug(action, response, logPayload)
			return response, err
		}
		if !wait() {
			// The retry window closed with the last attempt still failing.
			// ctx.Err() alone would bury the last server answer and its
			// RequestId, so the last error rides along for diagnosis; both stay
			// wrapped for errors.Is and errors.As, and callers that classify by
			// context still see the deadline first.
			return nil, fmt.Errorf("%w; the retry window closed after the last attempt failed: %w", ctx.Err(), err)
		}
	}
}

func (r *subscriptionResource) setSubscriptionEnable(ctx context.Context, id string, workspace types.String, enable bool) error {
	suffix := "enable"
	if !enable {
		suffix = "disable"
	}
	action := fmt.Sprintf("/subscriptions/%s/%s", subscriptionPathID(id), suffix)

	_, err := r.roaCall(ctx, action, action, true, func() (map[string]interface{}, error) {
		return r.Meta().RoaWithContext(ctx, "PUT", "Cms", "2024-03-30", action, subscriptionQuery(workspace), nil, nil)
	})
	return err
}

// waitSubscriptionReadable polls GetSubscription until the freshly created
// subscription is visible on the read path and reflects the requested
// configuration. Creation is asynchronous, so an immediate read can still
// report the subscription as not found or return a partially applied object.
func (r *subscriptionResource) waitSubscriptionReadable(ctx context.Context, id string, workspace types.String, request map[string]interface{}, removed []subscriptionRemoval) (map[string]interface{}, error) {
	for {
		object, err := NewSubscriptionService(r.Meta()).DescribeSubscription(ctx, id, workspace.ValueString())
		if err == nil {
			if cleared, clearErr := subscriptionRemovalsCleared(object, removed); clearErr != nil {
				return nil, clearErr
			} else if cleared && subscriptionRequestVisible(object, request) {
				return object, nil
			}
		} else if !subscriptionNotFound(err) {
			return nil, err
		}
		if err := subscriptionSleep(ctx, 3*time.Second); err != nil {
			return nil, err
		}
	}
}

// waitSubscriptionUpdate polls GetSubscription until the configuration sent
// to UpdateSubscription is visible on the read path, every removed key is
// gone and, when the same update also toggled the subscription, the enabled
// switch reports the requested value. The Cms event subscription reads are
// eventually consistent, so an immediate read can return the values from
// before the update.
func (r *subscriptionResource) waitSubscriptionUpdate(ctx context.Context, id string, workspace types.String, request map[string]interface{}, removed []subscriptionRemoval, enable *bool) (map[string]interface{}, error) {
	for {
		object, err := NewSubscriptionService(r.Meta()).DescribeSubscription(ctx, id, workspace.ValueString())
		if err == nil {
			if cleared, clearErr := subscriptionRemovalsCleared(object, removed); clearErr != nil {
				return nil, clearErr
			} else if cleared && subscriptionRequestVisible(object, request) && subscriptionEnableMatches(object, enable) {
				return object, nil
			}
		} else if !subscriptionNotFound(err) {
			return nil, err
		}
		if err := subscriptionSleep(ctx, 3*time.Second); err != nil {
			return nil, err
		}
	}
}

// subscriptionEnableMatches reports whether the read object carries the
// requested enabled state. A missing switch is not a match: the combined
// update must not be accepted on a response that does not confirm it.
func subscriptionEnableMatches(object map[string]interface{}, enable *bool) bool {
	if enable == nil {
		return true
	}
	current, ok := object["enable"].(bool)
	return ok && current == *enable
}

// subscriptionUnorderedKeys lists the wire members whose order the Cms contract
// does not define. They are compared as multisets, so a service-side reorder
// cannot stall a legitimate update. `conditions` is deliberately absent: the
// expression references conditions by position, so their order is semantic.
var subscriptionUnorderedKeys = map[string]bool{
	"alertActionIds":     true,
	"restoreActionIds":   true,
	"workspaceUuids":     true,
	"receivers":          true,
	"enabledSubChannels": true,
	"dayInWeek":          true,
	"routes":             true,
	"channels":           true,
}

// subscriptionRequestVisible reports whether every value sent to the API is
// already reflected by the read response. It is a subset comparison so fields
// the service adds on its own (ids, timestamps, defaults) do not block
// convergence, while every managed member, list element and nested block does.
// Ordered lists (conditions) are compared position by position; the members in
// subscriptionUnorderedKeys are compared as multisets.
func subscriptionRequestVisible(object, request map[string]interface{}) bool {
	for key, want := range request {
		if key == "filterSetting" {
			if !subscriptionFilterVisible(object[key], want) {
				return false
			}
			continue
		}
		if !subscriptionValueVisible(object[key], want, subscriptionUnorderedKeys[key]) {
			return false
		}
	}
	return true
}

// subscriptionFilterVisible compares the filter except relation when an
// expression is configured: the service ignores relation in that case, so the
// value it stores is not the requested one and demanding it back could never
// converge. Every other member keeps the full comparison.
func subscriptionFilterVisible(actual, want interface{}) bool {
	wantMap, ok := want.(map[string]interface{})
	if !ok {
		return subscriptionValueVisible(actual, want, false)
	}
	actualMap, ok := actual.(map[string]interface{})
	if !ok {
		return false
	}
	expression, _ := wantMap["expression"].(string)
	for key, value := range wantMap {
		if key == "relation" && expression != "" {
			continue
		}
		if !subscriptionValueVisible(actualMap[key], value, subscriptionUnorderedKeys[key]) {
			return false
		}
	}
	return true
}

func subscriptionValueVisible(actual, want interface{}, unordered bool) bool {
	switch wantValue := want.(type) {
	case map[string]interface{}:
		actualMap, ok := actual.(map[string]interface{})
		if !ok {
			return false
		}
		for key, value := range wantValue {
			if !subscriptionValueVisible(actualMap[key], value, subscriptionUnorderedKeys[key]) {
				return false
			}
		}
		return true
	case []map[string]interface{}:
		actualItems, ok := subscriptionJSONItems(actual)
		if !ok {
			return false
		}
		if unordered {
			return subscriptionUnorderedObjectsEqual(actualItems, wantValue)
		}
		if len(actualItems) != len(wantValue) {
			return false
		}
		for index, wantItem := range wantValue {
			actualItem, ok := actualItems[index].(map[string]interface{})
			if !ok || !subscriptionValueVisible(actualItem, wantItem, false) {
				return false
			}
		}
		return true
	case []string:
		actualItems, ok := subscriptionJSONItems(actual)
		if !ok {
			return false
		}
		if unordered {
			return subscriptionUnorderedStringsEqual(actualItems, wantValue)
		}
		if len(actualItems) != len(wantValue) {
			return false
		}
		for index, wantItem := range wantValue {
			got, ok := actualItems[index].(string)
			if !ok || got != wantItem {
				return false
			}
		}
		return true
	case []int64:
		actualItems, ok := subscriptionJSONItems(actual)
		if !ok {
			return false
		}
		if unordered {
			return subscriptionUnorderedInt64Equal(actualItems, wantValue)
		}
		if len(actualItems) != len(wantValue) {
			return false
		}
		for index, wantItem := range wantValue {
			got, ok := subscriptionJSONInt64(actualItems[index])
			if !ok || got != wantItem {
				return false
			}
		}
		return true
	case string:
		if wantValue == "" {
			// The service may drop empty strings from the response.
			return subscriptionValueEmpty(actual)
		}
		got, ok := actual.(string)
		return ok && got == wantValue
	case bool:
		got, ok := actual.(bool)
		if ok {
			return got == wantValue
		}
		// subscribeLegacyEvent documents false and null as equivalent.
		return !wantValue
	case int64:
		got, ok := subscriptionJSONInt64(actual)
		return ok && got == wantValue
	case nil:
		return subscriptionValueEmpty(actual)
	}
	return false
}

// subscriptionUnorderedStringsEqual compares two string lists as multisets.
func subscriptionUnorderedStringsEqual(actual []interface{}, want []string) bool {
	if len(actual) != len(want) {
		return false
	}
	normalized := make([]string, 0, len(actual))
	for _, item := range actual {
		value, ok := item.(string)
		if !ok {
			return false
		}
		normalized = append(normalized, value)
	}
	sortedWant := append([]string(nil), want...)
	sort.Strings(normalized)
	sort.Strings(sortedWant)
	for index := range sortedWant {
		if normalized[index] != sortedWant[index] {
			return false
		}
	}
	return true
}

// subscriptionUnorderedInt64Equal compares two number lists as multisets.
func subscriptionUnorderedInt64Equal(actual []interface{}, want []int64) bool {
	if len(actual) != len(want) {
		return false
	}
	normalized := make([]int64, 0, len(actual))
	for _, item := range actual {
		value, ok := subscriptionJSONInt64(item)
		if !ok {
			return false
		}
		normalized = append(normalized, value)
	}
	sortedWant := append([]int64(nil), want...)
	sort.Slice(normalized, func(i, j int) bool { return normalized[i] < normalized[j] })
	sort.Slice(sortedWant, func(i, j int) bool { return sortedWant[i] < sortedWant[j] })
	for index := range sortedWant {
		if normalized[index] != sortedWant[index] {
			return false
		}
	}
	return true
}

// subscriptionUnorderedObjectsEqual matches every requested object to a
// distinct response object with the same values. Each object keeps the subset
// comparison, so fields the service adds do not prevent a match, and a
// reordered route or channel still converges. The assignment uses augmenting
// paths instead of a greedy first-fit: one simple request object can be a
// subset of several response objects, and only a backtracking match proves
// that a one-to-one assignment exists.
func subscriptionUnorderedObjectsEqual(actual []interface{}, want []map[string]interface{}) bool {
	if len(actual) != len(want) {
		return false
	}
	objects := make([]map[string]interface{}, len(actual))
	for index, actualItem := range actual {
		object, ok := actualItem.(map[string]interface{})
		if !ok {
			return false
		}
		objects[index] = object
	}
	assigned := make([]int, len(objects))
	for index := range assigned {
		assigned[index] = -1
	}
	var assign func(wantIndex int, visited []bool) bool
	assign = func(wantIndex int, visited []bool) bool {
		for actualIndex, object := range objects {
			if visited[actualIndex] || !subscriptionValueVisible(object, want[wantIndex], false) {
				continue
			}
			visited[actualIndex] = true
			if assigned[actualIndex] == -1 || assign(assigned[actualIndex], visited) {
				assigned[actualIndex] = wantIndex
				return true
			}
		}
		return false
	}
	for wantIndex := range want {
		if !assign(wantIndex, make([]bool, len(objects))) {
			return false
		}
	}
	return true
}

// subscriptionJSONItems returns a list as interface elements. It accepts both
// the decoded response shape and the typed slices the request builder emits, so
// the same comparison works against a read response and against a request.
func subscriptionJSONItems(actual interface{}) ([]interface{}, bool) {
	switch items := actual.(type) {
	case nil:
		return nil, true
	case []interface{}:
		return items, true
	case []map[string]interface{}:
		result := make([]interface{}, 0, len(items))
		for _, item := range items {
			result = append(result, item)
		}
		return result, true
	case []string:
		result := make([]interface{}, 0, len(items))
		for _, item := range items {
			result = append(result, item)
		}
		return result, true
	case []int64:
		result := make([]interface{}, 0, len(items))
		for _, item := range items {
			result = append(result, item)
		}
		return result, true
	}
	return nil, false
}

func subscriptionJSONInt64(v interface{}) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
	case float64:
		return int64(n), true
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}

func subscriptionValueEmpty(v interface{}) bool {
	switch value := v.(type) {
	case nil:
		return true
	case string:
		return value == ""
	case bool:
		return !value
	case []interface{}:
		return len(value) == 0
	case []map[string]interface{}:
		return len(value) == 0
	case []string:
		return len(value) == 0
	case map[string]interface{}:
		return len(value) == 0
	}
	return false
}

// subscriptionPath is one location inside the API request and response. String
// elements address object members, index elements address ordered list members.
type subscriptionPath []subscriptionPathElement

type subscriptionPathElement struct {
	key     string
	index   int
	isIndex bool
}

func (p subscriptionPath) describe(length int) string {
	var builder strings.Builder
	for _, element := range p[:length] {
		if element.isIndex {
			fmt.Fprintf(&builder, "[%d]", element.index)
			continue
		}
		if builder.Len() > 0 {
			builder.WriteString(".")
		}
		builder.WriteString(element.key)
	}
	return builder.String()
}

// subscriptionContainerKeys narrows a container path to its map keys. Every
// unordered list the resource manages is addressed through map keys only, so an
// index element here would mean the collector ran on an ordered list, which the
// removal set never does.
func subscriptionContainerKeys(prefix subscriptionPath) []string {
	keys := make([]string, 0, len(prefix))
	for _, element := range prefix {
		keys = append(keys, element.key)
	}
	return keys
}

// subscriptionRemoval is one value the new configuration no longer wants. Map
// members and ordered-list positions keep their path. A member of an unordered
// list is matched by content instead: the service may reorder the list, so the
// old index does not identify the member that changed. Every unordered list the
// resource manages sits under map keys only, so its container is a key path.
type subscriptionRemoval struct {
	path      subscriptionPath       // map or ordered-list location
	container []string               // map-key path to the unordered list
	member    map[string]interface{} // removed object-list member, matched by content
	element   string                 // removed element of a string list
	allowed   int                    // matching values the new request still carries
}

// subscriptionRemovalsCleared reports whether every value removed from the
// configuration no longer appears on the read path. A wrong container shape is
// an error, not an empty value: a malformed response must not be mistaken for a
// cleared member.
func subscriptionRemovalsCleared(object map[string]interface{}, removals []subscriptionRemoval) (bool, error) {
	for _, removal := range removals {
		if removal.member != nil || removal.element != "" {
			items, present, err := subscriptionItemsAt(object, removal.container)
			if err != nil {
				return false, err
			}
			if !present {
				continue
			}
			remaining := 0
			for _, item := range items {
				if removal.member != nil {
					if actual, ok := item.(map[string]interface{}); ok && subscriptionValueVisible(actual, removal.member, false) {
						remaining++
					}
					continue
				}
				if value, ok := item.(string); ok && value == removal.element {
					remaining++
				}
			}
			if remaining > removal.allowed {
				return false, nil
			}
			continue
		}
		cleared, err := subscriptionPathCleared(object, removal.path)
		if err != nil {
			return false, err
		}
		if !cleared {
			return false, nil
		}
	}
	return true, nil
}

// subscriptionItemsAt resolves a container path of map keys. Removals inside an
// unordered list are collected at the outer container instead of an index
// inside it, and no managed unordered list is nested under an ordered list.
func subscriptionItemsAt(object map[string]interface{}, container []string) ([]interface{}, bool, error) {
	var current interface{} = object
	for position, key := range container {
		containerValue, ok := current.(map[string]interface{})
		if !ok {
			return nil, false, fmt.Errorf("the response value at %s is not an object", strings.Join(container[:position], "."))
		}
		value, exists := containerValue[key]
		if !exists {
			return nil, false, nil
		}
		current = value
	}
	items, ok := subscriptionJSONItems(current)
	if !ok {
		return nil, false, fmt.Errorf("the response value at %s is not a list", strings.Join(container, "."))
	}
	return items, true, nil
}

func subscriptionPathCleared(object map[string]interface{}, fieldPath subscriptionPath) (bool, error) {
	var current interface{} = object
	for position, element := range fieldPath {
		if element.isIndex {
			items, ok := subscriptionJSONItems(current)
			if !ok {
				return false, fmt.Errorf("the response value at %s is not a list", fieldPath.describe(position))
			}
			if element.index >= len(items) {
				return true, nil
			}
			current = items[element.index]
			continue
		}
		container, ok := current.(map[string]interface{})
		if !ok {
			return false, fmt.Errorf("the response value at %s is not an object", fieldPath.describe(position))
		}
		value, exists := container[element.key]
		if !exists {
			return true, nil
		}
		current = value
	}
	return subscriptionValueEmpty(current), nil
}

// subscriptionIntent resolves the plan for the request comparison: the service
// echoes a relation even when the configuration omits it, so an unknown
// computed relation falls back to the value already in state and does not look
// like a body change.
func subscriptionIntent(plan, state subscriptionResourceModel) subscriptionResourceModel {
	resolved := plan
	if plan.NotifyStrategyId.IsUnknown() {
		resolved.NotifyStrategyId = state.NotifyStrategyId
	}
	if len(plan.FilterSetting) > 0 && len(state.FilterSetting) > 0 {
		if plan.FilterSetting[0].Relation.IsUnknown() {
			resolved.FilterSetting = append([]subscriptionFilterSettingModel(nil), plan.FilterSetting...)
			resolved.FilterSetting[0].Relation = state.FilterSetting[0].Relation
		}
	}
	return resolved
}

func subscriptionRequestForConfig(plan, state subscriptionResourceModel) map[string]interface{} {
	return expandSubscriptionRequest(subscriptionIntent(plan, state))
}

// subscriptionRemovedPaths lists the request values that were present in state
// and are absent from the new plan, so the update waiter can require them to be
// cleared instead of accepting a stale response. Ordered lists keep their
// positions; unordered lists are compared by content, because the service may
// return their members in any order.
func subscriptionRemovedPaths(plan, state subscriptionResourceModel) []subscriptionRemoval {
	before := expandSubscriptionRequest(state)
	after := subscriptionRequestForConfig(plan, state)
	var removals []subscriptionRemoval
	subscriptionCollectRemoved(before, after, nil, false, &removals)
	return removals
}

func subscriptionCollectRemoved(before, after interface{}, prefix subscriptionPath, unordered bool, out *[]subscriptionRemoval) {
	switch beforeValue := before.(type) {
	case map[string]interface{}:
		afterMap, ok := after.(map[string]interface{})
		if !ok {
			return
		}
		for key, value := range beforeValue {
			keyPath := append(append(subscriptionPath{}, prefix...), subscriptionPathElement{key: key})
			next, exists := afterMap[key]
			if !exists {
				*out = append(*out, subscriptionRemoval{path: keyPath})
				continue
			}
			subscriptionCollectRemoved(value, next, keyPath, subscriptionUnorderedKeys[key], out)
		}
	case []map[string]interface{}:
		afterItems, ok := after.([]map[string]interface{})
		if !ok {
			return
		}
		if unordered {
			subscriptionCollectRemovedObjects(beforeValue, afterItems, prefix, out)
			return
		}
		for index := range beforeValue {
			memberPath := append(append(subscriptionPath{}, prefix...), subscriptionPathElement{index: index, isIndex: true})
			if index >= len(afterItems) {
				*out = append(*out, subscriptionRemoval{path: memberPath})
				continue
			}
			subscriptionCollectRemoved(beforeValue[index], afterItems[index], memberPath, false, out)
		}
	case []string:
		afterItems, ok := after.([]string)
		if !ok {
			return
		}
		// Every managed string list is unordered; the only ordered list the
		// resource manages is `conditions`, whose members are objects.
		subscriptionCollectRemovedStrings(beforeValue, afterItems, prefix, out)
	}
}

// subscriptionCollectRemovedObjects counts the old members that the new request
// no longer keeps. The waiter then requires the read path to carry no more
// matching members than the new request does, so a service-side reorder cannot
// point the check at another member.
func subscriptionCollectRemovedObjects(before, after []map[string]interface{}, prefix subscriptionPath, out *[]subscriptionRemoval) {
	for index, member := range before {
		if subscriptionDuplicateObject(before[:index], member) {
			continue
		}
		beforeCount := 0
		for _, candidate := range before {
			if reflect.DeepEqual(candidate, member) {
				beforeCount++
			}
		}
		afterCount := 0
		for _, candidate := range after {
			if subscriptionValueVisible(candidate, member, false) {
				afterCount++
			}
		}
		if beforeCount > afterCount {
			*out = append(*out, subscriptionRemoval{container: subscriptionContainerKeys(prefix), member: member, allowed: afterCount})
		}
	}
}

func subscriptionDuplicateObject(previous []map[string]interface{}, member map[string]interface{}) bool {
	for _, candidate := range previous {
		if reflect.DeepEqual(candidate, member) {
			return true
		}
	}
	return false
}

func subscriptionCollectRemovedStrings(before, after []string, prefix subscriptionPath, out *[]subscriptionRemoval) {
	for index, element := range before {
		duplicate := false
		for previous := 0; previous < index; previous++ {
			if before[previous] == element {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		beforeCount := 0
		for _, candidate := range before {
			if candidate == element {
				beforeCount++
			}
		}
		afterCount := 0
		for _, candidate := range after {
			if candidate == element {
				afterCount++
			}
		}
		if beforeCount > afterCount {
			*out = append(*out, subscriptionRemoval{container: subscriptionContainerKeys(prefix), element: element, allowed: afterCount})
		}
	}
}

func subscriptionRequestsEqual(left, right map[string]interface{}) bool {
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON)
}

func subscriptionQuery(workspace types.String) map[string]*string {
	query := make(map[string]*string)
	if !workspace.IsNull() && !workspace.IsUnknown() && workspace.ValueString() != "" {
		query["workspace"] = helper.StringPointer(workspace.ValueString())
	}
	return query
}

// expandSubscriptionRequest always returns the complete body: UpdateSubscription
// replaces the stored configuration, so unchanged attributes must be re-sent.
// Values that are configured but empty ("", [] or false) are sent explicitly so
// the service can clear them instead of keeping the previous value.
func expandSubscriptionRequest(plan subscriptionResourceModel) map[string]interface{} {
	request := map[string]interface{}{
		"subscriptionName": plan.SubscriptionName.ValueString(),
	}
	if !plan.NotifyStrategyId.IsNull() && !plan.NotifyStrategyId.IsUnknown() && plan.NotifyStrategyId.ValueString() != "" {
		request["notifyStrategyId"] = plan.NotifyStrategyId.ValueString()
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["description"] = plan.Description.ValueString()
	}
	if !plan.SubscribeLegacyEvent.IsNull() && !plan.SubscribeLegacyEvent.IsUnknown() {
		request["subscribeLegacyEvent"] = plan.SubscribeLegacyEvent.ValueBool()
	}
	if v := expandSubscriptionFilterSetting(plan.FilterSetting); v != nil {
		request["filterSetting"] = v
	}
	if v := expandSubscriptionPushingSetting(plan.PushingSetting); v != nil {
		request["pushingSetting"] = v
	}
	if v := expandSubscriptionWorkspaceFilterSetting(plan.WorkspaceFilterSetting); v != nil {
		request["workspaceFilterSetting"] = v
	}
	if v := expandSubscriptionAgentConfig(plan.AgentConfig); v != nil {
		request["agentConfig"] = v
	}
	return request
}

func expandSubscriptionFilterSetting(blocks []subscriptionFilterSettingModel) map[string]interface{} {
	if len(blocks) == 0 {
		return nil
	}
	block := blocks[0]
	result := map[string]interface{}{}
	if !block.Expression.IsNull() && !block.Expression.IsUnknown() {
		result["expression"] = block.Expression.ValueString()
	}
	if len(block.Conditions) > 0 {
		conditions := make([]map[string]interface{}, 0, len(block.Conditions))
		for _, condition := range block.Conditions {
			conditions = append(conditions, map[string]interface{}{
				"field": subscriptionValueString(condition.Field),
				"op":    subscriptionValueString(condition.Op),
				"value": subscriptionValueString(condition.Value),
			})
		}
		result["conditions"] = conditions
	}
	switch {
	case !block.Relation.IsNull() && !block.Relation.IsUnknown():
		// relation is always sent: the service keeps the filter only when it is
		// present, even alongside an expression, although it then ignores the
		// value for the matching logic.
		result["relation"] = block.Relation.ValueString()
	case len(result) > 0:
		// A configuration that omits relation leaves the computed value unknown
		// at plan time, and the contract documents AND as the service default.
		// Sending it keeps the filter instead of dropping it.
		result["relation"] = "AND"
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func expandSubscriptionPushingSetting(blocks []subscriptionPushingSettingModel) map[string]interface{} {
	if len(blocks) == 0 {
		return nil
	}
	block := blocks[0]
	result := map[string]interface{}{}
	if !block.AlertActionIds.IsNull() && !block.AlertActionIds.IsUnknown() {
		result["alertActionIds"] = subscriptionValueStringList(block.AlertActionIds)
	}
	if !block.RestoreActionIds.IsNull() && !block.RestoreActionIds.IsUnknown() {
		result["restoreActionIds"] = subscriptionValueStringList(block.RestoreActionIds)
	}
	if !block.TemplateUuid.IsNull() && !block.TemplateUuid.IsUnknown() {
		result["templateUuid"] = block.TemplateUuid.ValueString()
	}
	if !block.ResponsePlanId.IsNull() && !block.ResponsePlanId.IsUnknown() {
		result["responsePlanId"] = block.ResponsePlanId.ValueString()
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func expandSubscriptionWorkspaceFilterSetting(blocks []subscriptionWorkspaceFilterModel) map[string]interface{} {
	if len(blocks) == 0 {
		return nil
	}
	result := map[string]interface{}{}
	if !blocks[0].WorkspaceUuids.IsNull() && !blocks[0].WorkspaceUuids.IsUnknown() {
		result["workspaceUuids"] = subscriptionValueStringList(blocks[0].WorkspaceUuids)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func expandSubscriptionAgentConfig(blocks []subscriptionAgentConfigModel) map[string]interface{} {
	if len(blocks) == 0 {
		return nil
	}
	block := blocks[0]
	result := map[string]interface{}{}
	if !block.AgentUuid.IsNull() && !block.AgentUuid.IsUnknown() {
		result["agentUuid"] = block.AgentUuid.ValueString()
	}
	if len(block.Routes) > 0 {
		routes := make([]map[string]interface{}, 0, len(block.Routes))
		for _, route := range block.Routes {
			routeItem := map[string]interface{}{}
			if route.Channels != nil {
				channels := make([]map[string]interface{}, 0, len(route.Channels))
				for _, channel := range route.Channels {
					channelItem := map[string]interface{}{}
					if !channel.ChannelType.IsNull() && !channel.ChannelType.IsUnknown() {
						channelItem["channelType"] = channel.ChannelType.ValueString()
					}
					if !channel.Receivers.IsNull() && !channel.Receivers.IsUnknown() {
						channelItem["receivers"] = subscriptionValueStringList(channel.Receivers)
					}
					if !channel.EnabledSubChannels.IsNull() && !channel.EnabledSubChannels.IsUnknown() {
						channelItem["enabledSubChannels"] = subscriptionValueStringList(channel.EnabledSubChannels)
					}
					channels = append(channels, channelItem)
				}
				routeItem["channels"] = channels
			}
			if len(route.EffectTimeRange) > 0 {
				effectTimeRange := route.EffectTimeRange[0]
				rangeItem := map[string]interface{}{}
				if !effectTimeRange.TimeZone.IsNull() && !effectTimeRange.TimeZone.IsUnknown() {
					rangeItem["timeZone"] = effectTimeRange.TimeZone.ValueString()
				}
				if !effectTimeRange.DayInWeek.IsNull() && !effectTimeRange.DayInWeek.IsUnknown() {
					rangeItem["dayInWeek"] = subscriptionValueInt64List(effectTimeRange.DayInWeek)
				}
				if v, ok := subscriptionValueInt64(effectTimeRange.StartTimeInMinute); ok {
					rangeItem["startTimeInMinute"] = v
				}
				if v, ok := subscriptionValueInt64(effectTimeRange.EndTimeInMinute); ok {
					rangeItem["endTimeInMinute"] = v
				}
				routeItem["effectTimeRange"] = rangeItem
			}
			routes = append(routes, routeItem)
		}
		result["routes"] = routes
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// subscriptionIdentityState resolves the planned value into a persistable state
// that carries the created id. The id is the composite
// <workspace>:<subscription_id>, so the workspace required by every
// GetSubscription call travels with the id and the state id round-trips
// through terraform import. Unknown values, including nested ones, become
// null so a failed apply never returns a state with unknown members.
func subscriptionIdentityState(plan subscriptionResourceModel, id string) subscriptionResourceModel {
	state := plan
	if workspace := plan.Workspace.ValueString(); workspace != "" {
		state.Id = types.StringValue(subscriptionJoinID(workspace, id))
	} else {
		state.Id = types.StringValue(id)
	}
	state.NotifyStrategyId = types.StringNull()
	state.Description = subscriptionKnownString(plan.Description)
	state.Enable = subscriptionKnownBool(plan.Enable)
	state.SubscribeLegacyEvent = subscriptionKnownBool(plan.SubscribeLegacyEvent)
	state.FilterSetting = subscriptionKnownFilterSetting(plan.FilterSetting)
	state.PushingSetting = subscriptionKnownPushingSetting(plan.PushingSetting)
	state.WorkspaceFilterSetting = subscriptionKnownWorkspaceFilterSetting(plan.WorkspaceFilterSetting)
	state.AgentConfig = subscriptionKnownAgentConfig(plan.AgentConfig)
	state.UserId = types.StringNull()
	state.SubscriptionType = types.StringNull()
	state.RegionId = types.StringNull()
	state.CreateTime = types.StringNull()
	state.UpdateTime = types.StringNull()
	return state
}

func subscriptionKnownString(v types.String) types.String {
	if v.IsUnknown() {
		return types.StringNull()
	}
	return v
}

func subscriptionKnownBool(v types.Bool) types.Bool {
	if v.IsUnknown() {
		return types.BoolNull()
	}
	return v
}

func subscriptionKnownStringList(v types.List) types.List {
	if v.IsUnknown() {
		return types.ListNull(types.StringType)
	}
	return v
}

func subscriptionKnownInt64List(v types.List) types.List {
	if v.IsUnknown() {
		return types.ListNull(types.Int64Type)
	}
	return v
}

func subscriptionKnownInt64(v types.Int64) types.Int64 {
	if v.IsUnknown() {
		return types.Int64Null()
	}
	return v
}

func subscriptionKnownFilterSetting(blocks []subscriptionFilterSettingModel) []subscriptionFilterSettingModel {
	if len(blocks) == 0 {
		return nil
	}
	result := make([]subscriptionFilterSettingModel, 0, len(blocks))
	for _, block := range blocks {
		conditions := make([]subscriptionConditionModel, 0, len(block.Conditions))
		for _, condition := range block.Conditions {
			conditions = append(conditions, subscriptionConditionModel{
				Field: subscriptionKnownString(condition.Field),
				Op:    subscriptionKnownString(condition.Op),
				Value: subscriptionKnownString(condition.Value),
			})
		}
		result = append(result, subscriptionFilterSettingModel{
			Expression: subscriptionKnownString(block.Expression),
			Relation:   subscriptionKnownString(block.Relation),
			Conditions: conditions,
		})
	}
	return result
}

func subscriptionKnownPushingSetting(blocks []subscriptionPushingSettingModel) []subscriptionPushingSettingModel {
	if len(blocks) == 0 {
		return nil
	}
	result := make([]subscriptionPushingSettingModel, 0, len(blocks))
	for _, block := range blocks {
		result = append(result, subscriptionPushingSettingModel{
			AlertActionIds:   subscriptionKnownStringList(block.AlertActionIds),
			RestoreActionIds: subscriptionKnownStringList(block.RestoreActionIds),
			TemplateUuid:     subscriptionKnownString(block.TemplateUuid),
			ResponsePlanId:   subscriptionKnownString(block.ResponsePlanId),
		})
	}
	return result
}

func subscriptionKnownWorkspaceFilterSetting(blocks []subscriptionWorkspaceFilterModel) []subscriptionWorkspaceFilterModel {
	if len(blocks) == 0 {
		return nil
	}
	result := make([]subscriptionWorkspaceFilterModel, 0, len(blocks))
	for _, block := range blocks {
		result = append(result, subscriptionWorkspaceFilterModel{
			WorkspaceUuids: subscriptionKnownStringList(block.WorkspaceUuids),
		})
	}
	return result
}

func subscriptionKnownAgentConfig(blocks []subscriptionAgentConfigModel) []subscriptionAgentConfigModel {
	if len(blocks) == 0 {
		return nil
	}
	result := make([]subscriptionAgentConfigModel, 0, len(blocks))
	for _, block := range blocks {
		routes := make([]subscriptionAgentRouteModel, 0, len(block.Routes))
		for _, route := range block.Routes {
			channels := make([]subscriptionAgentChannelModel, 0, len(route.Channels))
			for _, channel := range route.Channels {
				channels = append(channels, subscriptionAgentChannelModel{
					ChannelType:        subscriptionKnownString(channel.ChannelType),
					Receivers:          subscriptionKnownStringList(channel.Receivers),
					EnabledSubChannels: subscriptionKnownStringList(channel.EnabledSubChannels),
				})
			}
			effectTimeRange := make([]subscriptionAgentEffectTimeRangeModel, 0, len(route.EffectTimeRange))
			for _, window := range route.EffectTimeRange {
				effectTimeRange = append(effectTimeRange, subscriptionAgentEffectTimeRangeModel{
					TimeZone:          subscriptionKnownString(window.TimeZone),
					DayInWeek:         subscriptionKnownInt64List(window.DayInWeek),
					StartTimeInMinute: subscriptionKnownInt64(window.StartTimeInMinute),
					EndTimeInMinute:   subscriptionKnownInt64(window.EndTimeInMinute),
				})
			}
			routes = append(routes, subscriptionAgentRouteModel{
				Channels:        channels,
				EffectTimeRange: effectTimeRange,
			})
		}
		result = append(result, subscriptionAgentConfigModel{
			AgentUuid: subscriptionKnownString(block.AgentUuid),
			Routes:    routes,
		})
	}
	return result
}

// subscriptionState converts one GetSubscription response into state. The
// confirmed identity is authoritative: a response that omits it keeps the
// confirmed value, and a response that disagrees is an error rather than a
// silent overwrite. Every block and optional value is rebuilt from the response
// only, so Refresh and an Import produce the same state for the same
// response. The state id is the composite <workspace>:<subscription_id>; the
// identity is compared and reported with its bare subscription component.
func subscriptionState(object map[string]interface{}, identity, reference subscriptionResourceModel, regionId string) (subscriptionResourceModel, error) {
	if err := validateSubscriptionResponseShape(object); err != nil {
		// A member with the wrong type is a protocol error: flattening it would
		// turn it into an empty default and could clear valid state.
		return subscriptionResourceModel{}, err
	}
	expectedId := subscriptionValueString(identity.Id)
	// The state id carries the composite <workspace>:<subscription_id>. A
	// composite value splits into its workspace and bare subscription parts; a
	// value without the separator is a bare subscription id, as written by
	// unit fixtures and by an import state before the composite form.
	if workspace, subscriptionId, ok := subscriptionSplitID(expectedId); ok {
		expectedId = subscriptionId
		if subscriptionValueString(identity.Workspace) == "" {
			identity.Workspace = types.StringValue(workspace)
		}
	}
	actualId := subscriptionJSONString(object["subscriptionId"])
	if actualId == "" {
		actualId = expectedId
	}
	if actualId == "" {
		return subscriptionResourceModel{}, fmt.Errorf("the response does not contain the subscription id and none was confirmed")
	}
	if expectedId != "" && actualId != expectedId {
		return subscriptionResourceModel{}, fmt.Errorf("the response reports subscription id %q but %q was requested", actualId, expectedId)
	}

	expectedWorkspace := subscriptionValueString(identity.Workspace)
	actualWorkspace := subscriptionJSONString(object["workspace"])
	if actualWorkspace == "" {
		actualWorkspace = expectedWorkspace
	}
	if actualWorkspace == "" {
		return subscriptionResourceModel{}, fmt.Errorf("the response does not contain the workspace and none was configured")
	}
	if expectedWorkspace != "" && actualWorkspace != expectedWorkspace {
		return subscriptionResourceModel{}, fmt.Errorf("the response reports workspace %q but %q was requested", actualWorkspace, expectedWorkspace)
	}

	filterSetting, err := flattenSubscriptionFilterSetting(object["filterSetting"])
	if err != nil {
		return subscriptionResourceModel{}, err
	}
	pushingSetting, err := flattenSubscriptionPushingSetting(object["pushingSetting"])
	if err != nil {
		return subscriptionResourceModel{}, err
	}
	workspaceFilterSetting, err := flattenSubscriptionWorkspaceFilterSetting(object["workspaceFilterSetting"])
	if err != nil {
		return subscriptionResourceModel{}, err
	}
	agentConfig, err := flattenSubscriptionAgentConfig(object["agentConfig"])
	if err != nil {
		return subscriptionResourceModel{}, err
	}

	// The switch is optional in the contract. A response that omits it does not
	// prove either state, so the confirmed value is kept; the create path still
	// waits for the target switch before it succeeds. An import state has no
	// confirmed value: it adopts the schema default instead of failing, which
	// would make such a subscription impossible to import at all.
	enable := subscriptionJSONBoolValue(object["enable"])
	if enable.IsNull() {
		if identity.Enable.IsNull() || identity.Enable.IsUnknown() {
			enable = types.BoolValue(subscriptionDefaultEnable)
		} else {
			enable = identity.Enable
		}
	}

	next := subscriptionResourceModel{
		Id:                     types.StringValue(subscriptionJoinID(actualWorkspace, actualId)),
		SubscriptionName:       subscriptionStringStateValue(object["subscriptionName"]),
		Description:            subscriptionStringStateValue(object["description"]),
		Workspace:              types.StringValue(actualWorkspace),
		NotifyStrategyId:       subscriptionStringStateValue(object["notifyStrategyId"]),
		Timeouts:               reference.Timeouts,
		Enable:                 enable,
		SubscribeLegacyEvent:   subscriptionBoolStateValue(object["subscribeLegacyEvent"]),
		FilterSetting:          filterSetting,
		PushingSetting:         pushingSetting,
		WorkspaceFilterSetting: workspaceFilterSetting,
		AgentConfig:            agentConfig,
		UserId:                 subscriptionStringStateValue(object["userId"]),
		SubscriptionType:       subscriptionStringStateValue(object["subscriptionType"]),
		RegionId:               types.StringValue(regionId),
		CreateTime:             subscriptionStringStateValue(object["createTime"]),
		UpdateTime:             subscriptionStringStateValue(object["updateTime"]),
	}
	return subscriptionReorderToReference(next, reference), nil
}

// subscriptionReorderToReference restores the reference (planned or prior) order
// of the members whose order the Cms contract does not define. Values always
// come from the response; only their order follows the reference, so a
// service-side reorder cannot leave the state with an order Terraform never
// planned. `conditions` is deliberately untouched: an expression references its
// conditions by position.
func subscriptionReorderToReference(next, reference subscriptionResourceModel) subscriptionResourceModel {
	if len(next.PushingSetting) > 0 && len(reference.PushingSetting) > 0 {
		next.PushingSetting[0].AlertActionIds = subscriptionReorderValueList(next.PushingSetting[0].AlertActionIds, reference.PushingSetting[0].AlertActionIds, types.StringType)
		next.PushingSetting[0].RestoreActionIds = subscriptionReorderValueList(next.PushingSetting[0].RestoreActionIds, reference.PushingSetting[0].RestoreActionIds, types.StringType)
	}
	if len(next.WorkspaceFilterSetting) > 0 && len(reference.WorkspaceFilterSetting) > 0 {
		next.WorkspaceFilterSetting[0].WorkspaceUuids = subscriptionReorderValueList(next.WorkspaceFilterSetting[0].WorkspaceUuids, reference.WorkspaceFilterSetting[0].WorkspaceUuids, types.StringType)
	}
	if len(next.AgentConfig) > 0 && len(reference.AgentConfig) > 0 {
		next.AgentConfig[0].Routes = subscriptionReorderRoutes(next.AgentConfig[0].Routes, reference.AgentConfig[0].Routes)
	}
	return next
}

// subscriptionReorderValueList keeps the response values and applies the
// reference order; values absent from the reference keep the response order and
// are appended. Null and unknown lists are left untouched.
func subscriptionReorderValueList(next, reference types.List, elem attr.Type) types.List {
	if next.IsNull() || next.IsUnknown() || reference.IsNull() || reference.IsUnknown() {
		return next
	}
	values := next.Elements()
	used := make([]bool, len(values))
	ordered := make([]attr.Value, 0, len(values))
	for _, want := range reference.Elements() {
		for i, value := range values {
			if !used[i] && value.Equal(want) {
				ordered = append(ordered, value)
				used[i] = true
				break
			}
		}
	}
	for i, value := range values {
		if !used[i] {
			ordered = append(ordered, value)
		}
	}
	return types.ListValueMust(elem, ordered)
}

func subscriptionReorderRoutes(next, reference []subscriptionAgentRouteModel) []subscriptionAgentRouteModel {
	if len(next) < 2 && len(reference) == 0 {
		return next
	}
	referenceBySignature := make(map[string]subscriptionAgentRouteModel, len(reference))
	for _, route := range reference {
		if _, ok := referenceBySignature[subscriptionRouteSignature(route)]; !ok {
			referenceBySignature[subscriptionRouteSignature(route)] = route
		}
	}
	for i := range next {
		want, ok := referenceBySignature[subscriptionRouteSignature(next[i])]
		if !ok {
			continue
		}
		next[i].Channels = subscriptionReorderChannels(next[i].Channels, want.Channels)
		if len(next[i].EffectTimeRange) > 0 && len(want.EffectTimeRange) > 0 {
			next[i].EffectTimeRange[0].DayInWeek = subscriptionReorderValueList(next[i].EffectTimeRange[0].DayInWeek, want.EffectTimeRange[0].DayInWeek, types.Int64Type)
		}
	}
	return subscriptionReorderBySignature(next, reference, subscriptionRouteSignature)
}

func subscriptionReorderChannels(next, reference []subscriptionAgentChannelModel) []subscriptionAgentChannelModel {
	referenceBySignature := make(map[string]subscriptionAgentChannelModel, len(reference))
	for _, channel := range reference {
		if _, ok := referenceBySignature[subscriptionChannelSignature(channel)]; !ok {
			referenceBySignature[subscriptionChannelSignature(channel)] = channel
		}
	}
	for i := range next {
		want, ok := referenceBySignature[subscriptionChannelSignature(next[i])]
		if !ok {
			continue
		}
		next[i].Receivers = subscriptionReorderValueList(next[i].Receivers, want.Receivers, types.StringType)
		next[i].EnabledSubChannels = subscriptionReorderValueList(next[i].EnabledSubChannels, want.EnabledSubChannels, types.StringType)
	}
	return subscriptionReorderBySignature(next, reference, subscriptionChannelSignature)
}

func subscriptionReorderBySignature[T any](next, reference []T, signature func(T) string) []T {
	if len(next) < 2 || len(reference) == 0 {
		return next
	}
	used := make([]bool, len(next))
	ordered := make([]T, 0, len(next))
	for _, want := range reference {
		for i := range next {
			if !used[i] && signature(next[i]) == signature(want) {
				ordered = append(ordered, next[i])
				used[i] = true
				break
			}
		}
	}
	for i := range next {
		if !used[i] {
			ordered = append(ordered, next[i])
		}
	}
	return ordered
}

// subscriptionChannelSignature identifies a channel independently of the order
// of its members, so a response element can be matched to its planned element.
func subscriptionChannelSignature(channel subscriptionAgentChannelModel) string {
	return subscriptionValueString(channel.ChannelType) + "|" +
		subscriptionListSignature(channel.Receivers) + "|" +
		subscriptionListSignature(channel.EnabledSubChannels)
}

func subscriptionRouteSignature(route subscriptionAgentRouteModel) string {
	channels := make([]string, 0, len(route.Channels))
	for _, channel := range route.Channels {
		channels = append(channels, subscriptionChannelSignature(channel))
	}
	sort.Strings(channels)
	effect := ""
	if len(route.EffectTimeRange) > 0 {
		window := route.EffectTimeRange[0]
		start, _ := subscriptionValueInt64(window.StartTimeInMinute)
		end, _ := subscriptionValueInt64(window.EndTimeInMinute)
		effect = subscriptionValueString(window.TimeZone) + "|" +
			subscriptionListSignature(window.DayInWeek) + "|" +
			fmt.Sprint(start) + "|" + fmt.Sprint(end)
	}
	return strings.Join(channels, ";") + "|" + effect
}

func subscriptionListSignature(value types.List) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	items := make([]string, 0)
	for _, element := range value.Elements() {
		items = append(items, element.String())
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

// validateSubscriptionResponseShape rejects a response whose members carry the
// wrong JSON type. A wrong type means the payload does not follow the contract,
// and flattening it would turn the value into an empty default that can clear
// valid state. The caller keeps the current state and reports a diagnostic
// instead. An absent member (nil) is a documented cleared value and is allowed.
func validateSubscriptionResponseShape(object map[string]interface{}) error {
	for _, field := range []string{
		"subscriptionId", "workspace", "subscriptionName", "description", "notifyStrategyId",
		"userId", "subscriptionType", "createTime", "updateTime",
	} {
		if raw, present := object[field]; present && raw != nil {
			if _, ok := raw.(string); !ok {
				return subscriptionResponseTypeError(field, raw, "string")
			}
		}
	}
	for _, field := range []string{"enable", "subscribeLegacyEvent"} {
		if raw, present := object[field]; present && raw != nil {
			if _, ok := raw.(bool); !ok {
				return subscriptionResponseTypeError(field, raw, "bool")
			}
		}
	}
	if err := subscriptionValidateOptionalObject(object, "filterSetting", func(setting map[string]interface{}) error {
		for _, field := range []string{"expression", "relation"} {
			if raw, present := setting[field]; present && raw != nil {
				if _, ok := raw.(string); !ok {
					return subscriptionResponseTypeError("filterSetting."+field, raw, "string")
				}
			}
		}
		if raw, present := setting["conditions"]; present && raw != nil {
			items, ok := subscriptionJSONItems(raw)
			if !ok {
				return subscriptionResponseTypeError("filterSetting.conditions", raw, "array")
			}
			for index, item := range items {
				condition, ok := item.(map[string]interface{})
				if !ok {
					return subscriptionResponseTypeError(fmt.Sprintf("filterSetting.conditions[%d]", index), item, "object")
				}
				for _, field := range []string{"field", "op", "value"} {
					value, ok := condition[field].(string)
					if !ok || value == "" {
						return fmt.Errorf("the response value of $.filterSetting.conditions[%d].%s must be a non-empty string", index, field)
					}
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err := subscriptionValidateOptionalObject(object, "pushingSetting", func(setting map[string]interface{}) error {
		for _, field := range []string{"alertActionIds", "restoreActionIds"} {
			if raw, present := setting[field]; present && raw != nil {
				if err := subscriptionValidateStringArray("pushingSetting."+field, raw); err != nil {
					return err
				}
			}
		}
		for _, field := range []string{"templateUuid", "responsePlanId"} {
			if raw, present := setting[field]; present && raw != nil {
				if _, ok := raw.(string); !ok {
					return subscriptionResponseTypeError("pushingSetting."+field, raw, "string")
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err := subscriptionValidateOptionalObject(object, "workspaceFilterSetting", func(setting map[string]interface{}) error {
		if raw, present := setting["workspaceUuids"]; present && raw != nil {
			return subscriptionValidateStringArray("workspaceFilterSetting.workspaceUuids", raw)
		}
		return nil
	}); err != nil {
		return err
	}
	return subscriptionValidateOptionalObject(object, "agentConfig", func(agent map[string]interface{}) error {
		if raw, present := agent["agentUuid"]; present && raw != nil {
			if _, ok := raw.(string); !ok {
				return subscriptionResponseTypeError("agentConfig.agentUuid", raw, "string")
			}
		}
		rawRoutes, present := agent["routes"]
		if !present || rawRoutes == nil {
			return nil
		}
		routes, ok := subscriptionJSONItems(rawRoutes)
		if !ok {
			return subscriptionResponseTypeError("agentConfig.routes", rawRoutes, "array")
		}
		for routeIndex, routeItem := range routes {
			route, ok := routeItem.(map[string]interface{})
			if !ok {
				return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d]", routeIndex), routeItem, "object")
			}
			if rawChannels, present := route["channels"]; present && rawChannels != nil {
				channels, ok := subscriptionJSONItems(rawChannels)
				if !ok {
					return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].channels", routeIndex), rawChannels, "array")
				}
				for channelIndex, channelItem := range channels {
					channel, ok := channelItem.(map[string]interface{})
					if !ok {
						return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].channels[%d]", routeIndex, channelIndex), channelItem, "object")
					}
					if raw, present := channel["channelType"]; present && raw != nil {
						if _, ok := raw.(string); !ok {
							return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].channels[%d].channelType", routeIndex, channelIndex), raw, "string")
						}
					}
					for _, field := range []string{"receivers", "enabledSubChannels"} {
						if raw, present := channel[field]; present && raw != nil {
							if err := subscriptionValidateStringArray(fmt.Sprintf("agentConfig.routes[%d].channels[%d].%s", routeIndex, channelIndex, field), raw); err != nil {
								return err
							}
						}
					}
				}
			}
			if rawWindow, present := route["effectTimeRange"]; present && rawWindow != nil {
				window, ok := rawWindow.(map[string]interface{})
				if !ok {
					return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].effectTimeRange", routeIndex), rawWindow, "object")
				}
				if raw, present := window["timeZone"]; present && raw != nil {
					if _, ok := raw.(string); !ok {
						return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].effectTimeRange.timeZone", routeIndex), raw, "string")
					}
				}
				if raw, present := window["dayInWeek"]; present && raw != nil {
					items, ok := subscriptionJSONItems(raw)
					if !ok {
						return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].effectTimeRange.dayInWeek", routeIndex), raw, "array")
					}
					for index, item := range items {
						if _, ok := subscriptionJSONInt64(item); !ok {
							return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].effectTimeRange.dayInWeek[%d]", routeIndex, index), item, "number")
						}
					}
				}
				for _, field := range []string{"startTimeInMinute", "endTimeInMinute"} {
					if raw, present := window[field]; present && raw != nil {
						if _, ok := subscriptionJSONInt64(raw); !ok {
							return subscriptionResponseTypeError(fmt.Sprintf("agentConfig.routes[%d].effectTimeRange.%s", routeIndex, field), raw, "number")
						}
					}
				}
			}
		}
		return nil
	})
}

func subscriptionResponseTypeError(field string, raw interface{}, want string) error {
	return fmt.Errorf("the response value of $.%s has unexpected type %T, want %s", field, raw, want)
}

// subscriptionValidateOptionalObject runs check when the member is an object.
// An absent member is a documented cleared value and is skipped.
func subscriptionValidateOptionalObject(object map[string]interface{}, field string, check func(map[string]interface{}) error) error {
	raw, present := object[field]
	if !present || raw == nil {
		return nil
	}
	value, ok := raw.(map[string]interface{})
	if !ok {
		return subscriptionResponseTypeError(field, raw, "object")
	}
	return check(value)
}

// subscriptionValidateStringArray accepts only an array whose members are
// strings. Any other type is a protocol shape error.
func subscriptionValidateStringArray(field string, raw interface{}) error {
	items, ok := subscriptionJSONItems(raw)
	if !ok {
		return subscriptionResponseTypeError(field, raw, "array")
	}
	for index, item := range items {
		if _, ok := item.(string); !ok {
			return subscriptionResponseTypeError(fmt.Sprintf("%s[%d]", field, index), item, "string")
		}
	}
	return nil
}

// validateSubscriptionWrite applies the configuration rules to the values that
// were resolved for this write. The framework validates the configuration
// before plan, when a dynamic value can still be unknown; a value that resolves
// after plan is validated here as well, before any request is built, so an
// invalid resolved configuration produces no HTTP call.
func (r *subscriptionResource) validateSubscriptionWrite(ctx context.Context, config tfsdk.Config, plan subscriptionResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	configured := plan
	configKnown := false
	if config.Schema != nil {
		var fromConfig subscriptionResourceModel
		if configDiags := config.Get(ctx, &fromConfig); !configDiags.HasError() {
			configured = fromConfig
			configKnown = true
		}
	}

	if description := plan.Description; !description.IsNull() && !description.IsUnknown() && description.ValueString() == "" {
		diags.AddAttributeError(path.Root("description"), "Empty description",
			"description must not be set to an empty string; omit it to clear the value.")
	}

	if len(plan.FilterSetting) > 1 {
		diags.AddAttributeError(path.Root("filter_setting"), "Too many filter_setting blocks",
			"filter_setting supports at most one block.")
	}
	if len(plan.FilterSetting) == 1 {
		block := plan.FilterSetting[0]
		expressionKnown := subscriptionResolvedString(block.Expression)
		relationKnown := subscriptionResolvedString(block.Relation)
		if expressionKnown && relationKnown {
			// Only an explicitly configured pair is a conflict: a relation the
			// service computes and stores is not a configuration the user wrote.
			configuredConflict := true
			if configKnown {
				configuredConflict = len(configured.FilterSetting) == 1 &&
					!configured.FilterSetting[0].Expression.IsNull() &&
					!configured.FilterSetting[0].Relation.IsNull()
			}
			if configuredConflict {
				diags.AddAttributeError(path.Root("filter_setting").AtListIndex(0).AtName("relation"),
					"Conflicting filter_setting members",
					"relation must not be set when expression is set: the service ignores relation in that case.")
			}
		}
		if block.Expression.IsNull() && block.Relation.IsNull() && len(block.Conditions) == 0 {
			diags.AddAttributeError(path.Root("filter_setting").AtListIndex(0), "Empty filter_setting block",
				"filter_setting must configure expression, relation or at least one conditions block.")
		}
		for index, condition := range block.Conditions {
			for name, value := range map[string]types.String{
				"field": condition.Field,
				"op":    condition.Op,
				"value": condition.Value,
			} {
				if value.IsNull() || (!value.IsUnknown() && value.ValueString() == "") {
					diags.AddAttributeError(path.Root("filter_setting").AtListIndex(0).
						AtName("conditions").AtListIndex(index).AtName(name),
						"Empty condition member",
						fmt.Sprintf("conditions.%s must be a non-empty string resolved before the write.", name))
				}
			}
		}
	}

	if len(plan.PushingSetting) > 1 {
		diags.AddAttributeError(path.Root("pushing_setting"), "Too many pushing_setting blocks",
			"pushing_setting supports at most one block.")
	}
	if len(plan.PushingSetting) == 1 {
		block := plan.PushingSetting[0]
		diags.Append(subscriptionValidateResolvedStringList(path.Root("pushing_setting").AtListIndex(0).AtName("alert_action_ids"), block.AlertActionIds)...)
		diags.Append(subscriptionValidateResolvedStringList(path.Root("pushing_setting").AtListIndex(0).AtName("restore_action_ids"), block.RestoreActionIds)...)
		for name, value := range map[string]types.String{
			"template_uuid":    block.TemplateUuid,
			"response_plan_id": block.ResponsePlanId,
		} {
			if !value.IsNull() && !value.IsUnknown() && value.ValueString() == "" {
				diags.AddAttributeError(path.Root("pushing_setting").AtListIndex(0).AtName(name), "Empty pushing_setting member",
					fmt.Sprintf("%s must not be set to an empty string; omit it instead.", name))
			}
		}
		if block.AlertActionIds.IsNull() && block.RestoreActionIds.IsNull() &&
			block.TemplateUuid.IsNull() && block.ResponsePlanId.IsNull() {
			diags.AddAttributeError(path.Root("pushing_setting").AtListIndex(0), "Empty pushing_setting block",
				"pushing_setting must configure at least one member: alert_action_ids, restore_action_ids, template_uuid or response_plan_id.")
		}
	}

	if len(plan.WorkspaceFilterSetting) > 1 {
		diags.AddAttributeError(path.Root("workspace_filter_setting"), "Too many workspace_filter_setting blocks",
			"workspace_filter_setting supports at most one block.")
	}
	if len(plan.WorkspaceFilterSetting) == 1 {
		block := plan.WorkspaceFilterSetting[0]
		diags.Append(subscriptionValidateResolvedStringList(path.Root("workspace_filter_setting").AtListIndex(0).AtName("workspace_uuids"), block.WorkspaceUuids)...)
		if block.WorkspaceUuids.IsNull() || (!block.WorkspaceUuids.IsUnknown() && len(block.WorkspaceUuids.Elements()) == 0) {
			diags.AddAttributeError(path.Root("workspace_filter_setting").AtListIndex(0), "Empty workspace_filter_setting block",
				"workspace_filter_setting must configure at least one workspace name.")
		}
	}

	if len(plan.AgentConfig) > 1 {
		diags.AddAttributeError(path.Root("agent_config"), "Too many agent_config blocks",
			"agent_config supports at most one block.")
	}
	if len(plan.AgentConfig) == 1 {
		block := plan.AgentConfig[0]
		if block.AgentUuid.IsNull() && len(block.Routes) == 0 {
			diags.AddAttributeError(path.Root("agent_config").AtListIndex(0), "Empty agent_config block",
				"agent_config must configure agent_uuid or at least one routes block.")
		}
		for routeIndex, route := range block.Routes {
			routePath := path.Root("agent_config").AtListIndex(0).AtName("routes").AtListIndex(routeIndex)
			if len(route.Channels) == 0 && len(route.EffectTimeRange) == 0 {
				diags.AddAttributeError(routePath, "Empty routes block",
					"routes must configure at least one channels or effect_time_range block.")
			}
			for channelIndex, channel := range route.Channels {
				channelPath := routePath.AtName("channels").AtListIndex(channelIndex)
				if channel.ChannelType.IsNull() && channel.Receivers.IsNull() && channel.EnabledSubChannels.IsNull() {
					diags.AddAttributeError(channelPath, "Empty channels block",
						"channels must configure channel_type, receivers or enabled_sub_channels.")
				}
				diags.Append(subscriptionValidateResolvedStringList(channelPath.AtName("receivers"), channel.Receivers)...)
				diags.Append(subscriptionValidateResolvedStringList(channelPath.AtName("enabled_sub_channels"), channel.EnabledSubChannels)...)
				switch {
				case !channel.ChannelType.IsNull() && !channel.ChannelType.IsUnknown() &&
					(channel.ChannelType.ValueString() == "CONTACT" || channel.ChannelType.ValueString() == "GROUP" || channel.ChannelType.ValueString() == "DUTY"):
					if channel.EnabledSubChannels.IsNull() || (!channel.EnabledSubChannels.IsUnknown() && len(channel.EnabledSubChannels.Elements()) == 0) {
						diags.AddAttributeError(channelPath.AtName("enabled_sub_channels"), "Missing enabled_sub_channels",
							fmt.Sprintf("enabled_sub_channels must contain at least one value when channel_type is %s.", channel.ChannelType.ValueString()))
					}
				}
			}
			for windowIndex, window := range route.EffectTimeRange {
				windowPath := routePath.AtName("effect_time_range").AtListIndex(windowIndex)
				if window.TimeZone.IsNull() && window.DayInWeek.IsNull() &&
					window.StartTimeInMinute.IsNull() && window.EndTimeInMinute.IsNull() {
					diags.AddAttributeError(windowPath, "Empty effect_time_range block",
						"effect_time_range must configure at least one member.")
				}
				if !window.TimeZone.IsNull() && !window.TimeZone.IsUnknown() && window.TimeZone.ValueString() == "" {
					diags.AddAttributeError(windowPath.AtName("time_zone"), "Empty time_zone",
						"time_zone must not be set to an empty string; omit it instead.")
				}
			}
		}
	}

	return diags
}

// subscriptionResolvedString reports whether a resolved value is a non-empty
// string. An unknown value cannot be written and is reported by the caller.
func subscriptionResolvedString(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown() && value.ValueString() != ""
}

// subscriptionValidateResolvedStringList rejects a resolved list with an empty
// member. A null or unknown list is left to the block check.
func subscriptionValidateResolvedStringList(attributePath path.Path, list types.List) diag.Diagnostics {
	var diags diag.Diagnostics
	if list.IsNull() || list.IsUnknown() {
		return diags
	}
	for index, element := range list.Elements() {
		value, ok := element.(types.String)
		if !ok || value.IsNull() || (!value.IsUnknown() && value.ValueString() == "") {
			diags.AddAttributeError(attributePath.AtListIndex(index), "Empty list member",
				"list members must be non-empty strings resolved before the write.")
		}
	}
	return diags
}

func subscriptionObjectValue(raw interface{}, attribute string) (map[string]interface{}, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	value, ok := raw.(map[string]interface{})
	if !ok {
		return nil, false, fmt.Errorf("the response value of $.%s has unexpected type %T", attribute, raw)
	}
	if len(value) == 0 {
		return nil, false, nil
	}
	return value, true, nil
}

// flattenSubscriptionFilterSetting rebuilds the block from the response only.
// An absent block means the subscription has no filter; the prior state is not
// reused, so Refresh and Import see the same remote configuration.
func flattenSubscriptionFilterSetting(raw interface{}) ([]subscriptionFilterSettingModel, error) {
	setting, present, err := subscriptionObjectValue(raw, "filterSetting")
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, nil
	}
	conditions, err := flattenSubscriptionConditions(setting["conditions"])
	if err != nil {
		return nil, err
	}
	block := subscriptionFilterSettingModel{
		Expression: subscriptionStringStateValue(setting["expression"]),
		Relation:   subscriptionStringStateValue(setting["relation"]),
		Conditions: conditions,
	}
	// A block whose members are all empty carries no configuration: keeping it
	// would show a block in state that the configuration does not declare.
	if block.Expression.IsNull() && block.Relation.IsNull() && len(block.Conditions) == 0 {
		return nil, nil
	}
	return []subscriptionFilterSettingModel{block}, nil
}

func flattenSubscriptionConditions(raw interface{}) ([]subscriptionConditionModel, error) {
	items, ok := subscriptionJSONItems(raw)
	if !ok {
		return nil, fmt.Errorf("the response value of $.filterSetting.conditions has unexpected type %T", raw)
	}
	conditions := make([]subscriptionConditionModel, 0, len(items))
	for index, item := range items {
		condition, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("the response value of $.filterSetting.conditions[%d] has unexpected type %T", index, item)
		}
		conditions = append(conditions, subscriptionConditionModel{
			Field: subscriptionStringStateValue(condition["field"]),
			Op:    subscriptionStringStateValue(condition["op"]),
			Value: subscriptionStringStateValue(condition["value"]),
		})
	}
	return conditions, nil
}

func flattenSubscriptionPushingSetting(raw interface{}) ([]subscriptionPushingSettingModel, error) {
	setting, present, err := subscriptionObjectValue(raw, "pushingSetting")
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, nil
	}
	block := subscriptionPushingSettingModel{
		AlertActionIds:   subscriptionJSONStringList(setting["alertActionIds"]),
		RestoreActionIds: subscriptionJSONStringList(setting["restoreActionIds"]),
		TemplateUuid:     subscriptionStringStateValue(setting["templateUuid"]),
		ResponsePlanId:   subscriptionStringStateValue(setting["responsePlanId"]),
	}
	if block.AlertActionIds.IsNull() && block.RestoreActionIds.IsNull() &&
		block.TemplateUuid.IsNull() && block.ResponsePlanId.IsNull() {
		return nil, nil
	}
	return []subscriptionPushingSettingModel{block}, nil
}

func flattenSubscriptionWorkspaceFilterSetting(raw interface{}) ([]subscriptionWorkspaceFilterModel, error) {
	setting, present, err := subscriptionObjectValue(raw, "workspaceFilterSetting")
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, nil
	}
	block := subscriptionWorkspaceFilterModel{
		WorkspaceUuids: subscriptionJSONStringList(setting["workspaceUuids"]),
	}
	if block.WorkspaceUuids.IsNull() {
		return nil, nil
	}
	return []subscriptionWorkspaceFilterModel{block}, nil
}

func flattenSubscriptionAgentConfig(raw interface{}) ([]subscriptionAgentConfigModel, error) {
	config, present, err := subscriptionObjectValue(raw, "agentConfig")
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, nil
	}
	routes, err := flattenSubscriptionAgentRoutes(config["routes"])
	if err != nil {
		return nil, err
	}
	block := subscriptionAgentConfigModel{
		AgentUuid: subscriptionStringStateValue(config["agentUuid"]),
		Routes:    routes,
	}
	if block.AgentUuid.IsNull() && len(block.Routes) == 0 {
		return nil, nil
	}
	return []subscriptionAgentConfigModel{block}, nil
}

func flattenSubscriptionAgentRoutes(raw interface{}) ([]subscriptionAgentRouteModel, error) {
	items, ok := subscriptionJSONItems(raw)
	if !ok {
		return nil, fmt.Errorf("the response value of $.agentConfig.routes has unexpected type %T", raw)
	}
	routes := make([]subscriptionAgentRouteModel, 0, len(items))
	for index, item := range items {
		route, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("the response value of $.agentConfig.routes[%d] has unexpected type %T", index, item)
		}
		channels, err := flattenSubscriptionAgentChannels(route["channels"])
		if err != nil {
			return nil, err
		}
		effectTimeRange, err := flattenSubscriptionAgentEffectTimeRange(route["effectTimeRange"])
		if err != nil {
			return nil, err
		}
		if len(channels) == 0 && len(effectTimeRange) == 0 {
			// A route with no usable member is not a configured block.
			continue
		}
		routes = append(routes, subscriptionAgentRouteModel{
			Channels:        channels,
			EffectTimeRange: effectTimeRange,
		})
	}
	return routes, nil
}

func flattenSubscriptionAgentChannels(raw interface{}) ([]subscriptionAgentChannelModel, error) {
	items, ok := subscriptionJSONItems(raw)
	if !ok {
		return nil, fmt.Errorf("the response value of $.agentConfig.routes.channels has unexpected type %T", raw)
	}
	channels := make([]subscriptionAgentChannelModel, 0, len(items))
	for index, item := range items {
		channel, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("the response value of $.agentConfig.routes.channels[%d] has unexpected type %T", index, item)
		}
		block := subscriptionAgentChannelModel{
			ChannelType:        subscriptionStringStateValue(channel["channelType"]),
			Receivers:          subscriptionJSONStringList(channel["receivers"]),
			EnabledSubChannels: subscriptionJSONStringList(channel["enabledSubChannels"]),
		}
		if block.ChannelType.IsNull() && block.Receivers.IsNull() && block.EnabledSubChannels.IsNull() {
			continue
		}
		channels = append(channels, block)
	}
	return channels, nil
}

func flattenSubscriptionAgentEffectTimeRange(raw interface{}) ([]subscriptionAgentEffectTimeRangeModel, error) {
	window, present, err := subscriptionObjectValue(raw, "effectTimeRange")
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, nil
	}
	block := subscriptionAgentEffectTimeRangeModel{
		TimeZone:          subscriptionStringStateValue(window["timeZone"]),
		DayInWeek:         subscriptionJSONInt64List(window["dayInWeek"]),
		StartTimeInMinute: subscriptionJSONInt64Value(window["startTimeInMinute"]),
		EndTimeInMinute:   subscriptionJSONInt64Value(window["endTimeInMinute"]),
	}
	if block.TimeZone.IsNull() && block.DayInWeek.IsNull() &&
		block.StartTimeInMinute.IsNull() && block.EndTimeInMinute.IsNull() {
		return nil, nil
	}
	return []subscriptionAgentEffectTimeRangeModel{block}, nil
}

func subscriptionValueString(v types.String) string {
	if !v.IsNull() && !v.IsUnknown() {
		return v.ValueString()
	}
	return ""
}

func subscriptionValueStringList(v types.List) []string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	values := make([]string, 0, len(v.Elements()))
	for _, element := range v.Elements() {
		if s, ok := element.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
			values = append(values, s.ValueString())
		}
	}
	return values
}

func subscriptionValueInt64(v types.Int64) (int64, bool) {
	if !v.IsNull() && !v.IsUnknown() {
		return v.ValueInt64(), true
	}
	return 0, false
}

func subscriptionValueInt64List(v types.List) []int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	values := make([]int64, 0, len(v.Elements()))
	for _, element := range v.Elements() {
		if i, ok := element.(types.Int64); ok && !i.IsNull() && !i.IsUnknown() {
			values = append(values, i.ValueInt64())
		}
	}
	return values
}

func subscriptionJSONString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// subscriptionStringStateValue defines one representation for every string:
// the service drops a cleared value from the response, and an explicit empty
// string is rejected by validation, so an absent or empty member always reads
// back as null. Refresh and Import therefore produce the same state for
// the same GET response.
func subscriptionStringStateValue(v interface{}) types.String {
	if s := subscriptionJSONString(v); s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}

func subscriptionJSONBoolValue(v interface{}) types.Bool {
	if b, ok := v.(bool); ok {
		return types.BoolValue(b)
	}
	return types.BoolNull()
}

func subscriptionBoolStateValue(v interface{}) types.Bool {
	if b, ok := v.(bool); ok {
		return types.BoolValue(b)
	}
	// The contract states that null and false both mean "not subscribed", so an
	// omitted response materializes the service default instead of a null that
	// would differ between apply and import.
	return types.BoolValue(false)
}

// subscriptionJSONStringList defines one representation for every optional
// list: an omitted, empty or unusable member reads back as null, including an
// empty string member, which the configuration cannot express. The response
// alone decides the value, never the previous state, so Refresh and Import of
// the same response produce the same state and a configuration that
// omits the argument plans no change.
func subscriptionJSONStringList(v interface{}) types.List {
	items, ok := subscriptionJSONItems(v)
	if !ok {
		return types.ListNull(types.StringType)
	}
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok && s != "" {
			values = append(values, types.StringValue(s))
		}
	}
	if len(values) == 0 {
		return types.ListNull(types.StringType)
	}
	return types.ListValueMust(types.StringType, values)
}

func subscriptionJSONInt64List(v interface{}) types.List {
	items, ok := subscriptionJSONItems(v)
	if !ok {
		return types.ListNull(types.Int64Type)
	}
	values := make([]attr.Value, 0, len(items))
	for _, item := range items {
		value := subscriptionJSONInt64Value(item)
		if !value.IsNull() {
			values = append(values, value)
		}
	}
	if len(values) == 0 {
		return types.ListNull(types.Int64Type)
	}
	return types.ListValueMust(types.Int64Type, values)
}

func subscriptionJSONInt64Value(v interface{}) types.Int64 {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return types.Int64Value(i)
		}
	case float64:
		return types.Int64Value(int64(n))
	case int:
		return types.Int64Value(int64(n))
	case int64:
		return types.Int64Value(n)
	}
	return types.Int64Null()
}

// subscriptionBlockValidator rejects blocks that declare no member. A block
// with no configured member is omitted from the request, dropped from the read
// response and therefore cannot round-trip through apply. A member that is only
// known after apply counts as declared, and an unknown nested collection cannot
// be judged before apply, so neither is rejected here. The expression/relation
// exclusivity is declared through resourcevalidator.Conflicting; a pair that
// only resolves at apply time is rejected by validateSubscriptionWrite before
// any request is sent.
type subscriptionBlockValidator struct{}

func (v subscriptionBlockValidator) Description(ctx context.Context) string {
	return "a declared block must configure at least one member"
}

func (v subscriptionBlockValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v subscriptionBlockValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	for i, element := range subscriptionConfigBlockElements(ctx, req.Config, path.Root("filter_setting")) {
		attributes, ok := subscriptionConfigObjectAttributes(element)
		if !ok {
			continue
		}
		if subscriptionMemberDeclared(attributes, "expression") || subscriptionMemberDeclared(attributes, "relation") ||
			subscriptionNestedBlockDeclared(attributes, "conditions") {
			continue
		}
		resp.Diagnostics.AddAttributeError(
			path.Root("filter_setting").AtListIndex(i),
			"Empty filter_setting block",
			"filter_setting must configure expression, relation or at least one conditions block.",
		)
	}

	for i, element := range subscriptionConfigBlockElements(ctx, req.Config, path.Root("pushing_setting")) {
		attributes, ok := subscriptionConfigObjectAttributes(element)
		if !ok {
			continue
		}
		if subscriptionMemberDeclared(attributes, "alert_action_ids") || subscriptionMemberDeclared(attributes, "restore_action_ids") ||
			subscriptionMemberDeclared(attributes, "template_uuid") || subscriptionMemberDeclared(attributes, "response_plan_id") {
			continue
		}
		resp.Diagnostics.AddAttributeError(
			path.Root("pushing_setting").AtListIndex(i),
			"Empty pushing_setting block",
			"pushing_setting must configure at least one member: alert_action_ids, restore_action_ids, template_uuid or response_plan_id.",
		)
	}

	for i, element := range subscriptionConfigBlockElements(ctx, req.Config, path.Root("workspace_filter_setting")) {
		attributes, ok := subscriptionConfigObjectAttributes(element)
		if !ok {
			continue
		}
		if subscriptionMemberDeclared(attributes, "workspace_uuids") {
			continue
		}
		resp.Diagnostics.AddAttributeError(
			path.Root("workspace_filter_setting").AtListIndex(i),
			"Empty workspace_filter_setting block",
			"workspace_filter_setting must configure workspace_uuids.",
		)
	}

	for i, element := range subscriptionConfigBlockElements(ctx, req.Config, path.Root("agent_config")) {
		attributes, ok := subscriptionConfigObjectAttributes(element)
		if !ok {
			continue
		}
		agentPath := path.Root("agent_config").AtListIndex(i)
		if !subscriptionMemberDeclared(attributes, "agent_uuid") && !subscriptionNestedBlockDeclared(attributes, "routes") {
			resp.Diagnostics.AddAttributeError(
				agentPath,
				"Empty agent_config block",
				"agent_config must configure agent_uuid or at least one routes block.",
			)
		}
		for j, routeElement := range subscriptionConfigNestedBlockElements(attributes, "routes") {
			routeAttributes, ok := subscriptionConfigObjectAttributes(routeElement)
			if !ok {
				continue
			}
			routePath := agentPath.AtName("routes").AtListIndex(j)
			if !subscriptionNestedBlockDeclared(routeAttributes, "channels") && !subscriptionNestedBlockDeclared(routeAttributes, "effect_time_range") {
				resp.Diagnostics.AddAttributeError(routePath, "Empty routes block", "routes must configure at least one channels or effect_time_range block.")
			}
			for k, channelElement := range subscriptionConfigNestedBlockElements(routeAttributes, "channels") {
				channelAttributes, ok := subscriptionConfigObjectAttributes(channelElement)
				if !ok {
					continue
				}
				if subscriptionMemberDeclared(channelAttributes, "channel_type") || subscriptionMemberDeclared(channelAttributes, "receivers") ||
					subscriptionMemberDeclared(channelAttributes, "enabled_sub_channels") {
					continue
				}
				resp.Diagnostics.AddAttributeError(routePath.AtName("channels").AtListIndex(k), "Empty channels block", "channels must configure channel_type, receivers or enabled_sub_channels.")
			}
			for k, windowElement := range subscriptionConfigNestedBlockElements(routeAttributes, "effect_time_range") {
				windowAttributes, ok := subscriptionConfigObjectAttributes(windowElement)
				if !ok {
					continue
				}
				if subscriptionMemberDeclared(windowAttributes, "time_zone") || subscriptionMemberDeclared(windowAttributes, "day_in_week") ||
					subscriptionMemberDeclared(windowAttributes, "start_time_in_minute") || subscriptionMemberDeclared(windowAttributes, "end_time_in_minute") {
					continue
				}
				resp.Diagnostics.AddAttributeError(routePath.AtName("effect_time_range").AtListIndex(k), "Empty effect_time_range block", "effect_time_range must configure at least one member.")
			}
		}
	}
}

// subscriptionConfigBlockElements reads one nested block list from the
// configuration. A null or unknown list is not judged: the block is either
// absent or its value is only known once the plan is applied.
func subscriptionConfigBlockElements(ctx context.Context, config tfsdk.Config, blockPath path.Path) []attr.Value {
	var blocks types.List
	if diags := config.GetAttribute(ctx, blockPath, &blocks); diags.HasError() {
		return nil
	}
	return subscriptionKnownListElements(blocks)
}

func subscriptionConfigNestedBlockElements(attributes map[string]attr.Value, name string) []attr.Value {
	value, ok := attributes[name]
	if !ok {
		return nil
	}
	list, ok := value.(types.List)
	if !ok {
		return nil
	}
	return subscriptionKnownListElements(list)
}

func subscriptionKnownListElements(list types.List) []attr.Value {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	return list.Elements()
}

// subscriptionConfigObjectAttributes returns the members of one known block
// element. A null or unknown element cannot be judged before apply and is
// skipped.
func subscriptionConfigObjectAttributes(element attr.Value) (map[string]attr.Value, bool) {
	object, ok := element.(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return nil, false
	}
	return object.Attributes(), true
}

// subscriptionMemberDeclared reports whether an attribute was declared.
// Unknown counts as declared: a dynamic value is resolved before apply and must
// not be mistaken for an empty block.
func subscriptionMemberDeclared(attributes map[string]attr.Value, name string) bool {
	value, ok := attributes[name]
	return ok && !value.IsNull()
}

// subscriptionNestedBlockDeclared reports whether a nested block list is
// unknown or carries at least one element.
func subscriptionNestedBlockDeclared(attributes map[string]attr.Value, name string) bool {
	value, ok := attributes[name]
	if !ok || value.IsNull() {
		return false
	}
	if value.IsUnknown() {
		return true
	}
	list, ok := value.(types.List)
	return ok && len(list.Elements()) > 0
}

// subscriptionListElementsValidator rejects a null or empty member. A null
// member satisfies the size validator but is dropped when the request is built,
// so the value on the wire would differ from the configuration and the read
// path could not round-trip it. An unknown member is resolved before apply and
// is accepted here.
type subscriptionListElementsValidator struct{}

func (v subscriptionListElementsValidator) Description(ctx context.Context) string {
	return "every list member must be a known, non-empty value"
}

func (v subscriptionListElementsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v subscriptionListElementsValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	for index, element := range req.ConfigValue.Elements() {
		if element.IsUnknown() {
			continue
		}
		if element.IsNull() {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Null list member",
				"The list members must not be null: remove the member or provide a value.",
			)
			continue
		}
		if text, ok := element.(types.String); ok && text.ValueString() == "" {
			resp.Diagnostics.AddAttributeError(
				req.Path.AtListIndex(index),
				"Empty list member",
				"The list members must not be empty strings: remove the member to unset it.",
			)
		}
	}
}

type subscriptionChannelValidator struct{}

func (v subscriptionChannelValidator) Description(ctx context.Context) string {
	return "enabled_sub_channels is required when channel_type is CONTACT, GROUP or DUTY"
}

func (v subscriptionChannelValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v subscriptionChannelValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	for i, agentElement := range subscriptionConfigBlockElements(ctx, req.Config, path.Root("agent_config")) {
		agentAttributes, ok := subscriptionConfigObjectAttributes(agentElement)
		if !ok {
			continue
		}
		for j, routeElement := range subscriptionConfigNestedBlockElements(agentAttributes, "routes") {
			routeAttributes, ok := subscriptionConfigObjectAttributes(routeElement)
			if !ok {
				continue
			}
			for k, channelElement := range subscriptionConfigNestedBlockElements(routeAttributes, "channels") {
				channelAttributes, ok := subscriptionConfigObjectAttributes(channelElement)
				if !ok {
					continue
				}
				channelType, ok := channelAttributes["channel_type"].(types.String)
				if !ok || channelType.IsNull() || channelType.IsUnknown() {
					continue
				}
				switch channelType.ValueString() {
				case "CONTACT", "GROUP", "DUTY":
					enabledSubChannels, declared := channelAttributes["enabled_sub_channels"].(types.List)
					if declared && enabledSubChannels.IsUnknown() {
						// The value is only known after apply; validation runs again
						// once it is known.
						continue
					}
					if !declared || enabledSubChannels.IsNull() || len(enabledSubChannels.Elements()) == 0 {
						resp.Diagnostics.AddAttributeError(
							path.Root("agent_config").AtListIndex(i).
								AtName("routes").AtListIndex(j).
								AtName("channels").AtListIndex(k).
								AtName("enabled_sub_channels"),
							"Missing enabled_sub_channels",
							fmt.Sprintf("enabled_sub_channels must contain at least one value when channel_type is %s.", channelType.ValueString()),
						)
					}
				}
			}
		}
	}
}
