package threatdetection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"time"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
	responseRuleTypeName = "alicloud_threat_detection_response_rule"

	responseRuleDefaultTimeout = 5 * time.Minute

	// Private-state keys keep the raw JSON documents last read from the service
	// so an update can preserve members the schema does not model.
	responseRuleConditionDocumentKey = "response_execution_condition_document"
	responseRuleActionDocumentKey    = "response_action_config_document"

	// Multiple conditions inside a group and multiple groups inside a rule are
	// joined by AND or OR. The service stores the logical operator verbatim;
	// omitting it defaults to AND.
	responseRuleLogicAnd     = "AND"
	responseRuleLogicOr      = "OR"
	responseRuleDefaultLogic = responseRuleLogicAnd
)

// responseRuleConditionOperators lists the operator codes the service accepts
// in ResponseExecutionCondition, as returned by ListResponseRuleFields.
var responseRuleConditionOperators = []string{
	"equals", "notEquals",
	"containsString", "notContainsString",
	"inSet", "notInSet",
	"isEmpty", "notEmpty",
	"regexpMatches", "notRegexpMatches",
	"inDataset", "notInDataset",
	"inIpDataset", "notInIpDataset",
	"inCidr", "notInCidr",
	"gt", "gte", "lt", "lte",
	"allContainsString", "allEndsWith", "allEquals", "allNotContainsString", "allNotEndsWith", "allNotEquals", "allNotStartsWith", "allStartsWith",
	"anyContainsString", "anyEndsWith", "anyEquals", "anyNotContainsString", "anyNotEndsWith", "anyNotEquals", "anyNotStartsWith", "anyStartsWith",
}

// responseRuleOperatorsWithoutRightValue accept no right-hand operand. Every
// other operator needs a non-empty right_value.
var responseRuleOperatorsWithoutRightValue = map[string]struct{}{
	"isEmpty":  {},
	"notEmpty": {},
}

// responseRuleActionTypes lists the action types accepted by CreateResponseRule.
var responseRuleActionTypes = []string{
	"doPlaybook", "changeEventStatus", "changeThreatLevel", "addEventTag", "deleteEventTag", "alertWhitelist",
}

var (
	_ resource.Resource                   = &responseRuleResource{}
	_ resource.ResourceWithImportState    = &responseRuleResource{}
	_ resource.ResourceWithValidateConfig = &responseRuleResource{}
)

func NewResponseRuleResource() resource.Resource {
	return &responseRuleResource{}
}

type responseRuleResource struct {
	fwadapt.ResourceBase
}

type responseRuleResourceModel struct {
	Id                         types.String                 `tfsdk:"id"`
	Timeouts                   timeouts.Value               `tfsdk:"timeouts"`
	ResponseRuleName           types.String                 `tfsdk:"response_rule_name"`
	ResponseRulePriority       types.Int64                  `tfsdk:"response_rule_priority"`
	ResponseExecutionCondition []responseRuleConditionModel `tfsdk:"response_execution_condition"`
	ResponseActionType         types.String                 `tfsdk:"response_action_type"`
	ResponseTriggerType        types.String                 `tfsdk:"response_trigger_type"`
	ResponseActionConfig       []responseRuleActionModel    `tfsdk:"response_action_config"`
	ResponseRuleRemark         types.String                 `tfsdk:"response_rule_remark"`
	ResponseRuleStatus         types.Int64                  `tfsdk:"response_rule_status"`
	ResponseRuleType           types.String                 `tfsdk:"response_rule_type"`
}

// responseRuleConditionModel models the ResponseExecutionCondition JSON: a root
// object carrying the logical operator between the condition groups and the
// groups themselves.
type responseRuleConditionModel struct {
	Logic  types.String                      `tfsdk:"logic"`
	Groups []responseRuleConditionGroupModel `tfsdk:"groups"`
}

// responseRuleConditionGroupModel is one condition group: the logical operator
// between its conditions and the conditions themselves.
type responseRuleConditionGroupModel struct {
	Logic        types.String                     `tfsdk:"logic"`
	Conditions   []responseRuleConditionItemModel `tfsdk:"conditions"`
	NestedGroups types.String                     `tfsdk:"nested_groups"`
}

// responseRuleConditionItemModel is one condition: left.value, operator and the
// optional right.value.
type responseRuleConditionItemModel struct {
	LeftValue  types.String `tfsdk:"left_value"`
	Operator   types.String `tfsdk:"operator"`
	RightValue types.String `tfsdk:"right_value"`
}

// responseRuleActionModel is one entry of the ResponseActionConfig JSON array.
type responseRuleActionModel struct {
	ActionType   types.String                          `tfsdk:"action_type"`
	PlaybookName types.String                          `tfsdk:"playbook_name"`
	PlaybookUuid types.String                          `tfsdk:"playbook_uuid"`
	EntityType   types.String                          `tfsdk:"entity_type"`
	DisposeParam []responseRuleActionDisposeParamModel `tfsdk:"dispose_param"`
	Priority     types.Int64                           `tfsdk:"priority"`
	EventStatus  types.Int64                           `tfsdk:"event_status"`
	ThreatLevel  types.String                          `tfsdk:"threat_level"`
}

// responseRuleActionDisposeParamModel is the disposeParam object of a doPlaybook
// action.
type responseRuleActionDisposeParamModel struct {
	Period types.String `tfsdk:"period"`
}

// responseRuleBlockRequiredValidator rejects a missing nested block. Framework
// nested blocks have no Required field and the size validators skip a null
// value, so without this a configuration that omits the block would only be
// rejected later by ValidateConfig.
type responseRuleBlockRequiredValidator struct{}

func (v responseRuleBlockRequiredValidator) Description(context.Context) string {
	return "block must be configured"
}

func (v responseRuleBlockRequiredValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v responseRuleBlockRequiredValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() {
		resp.Diagnostics.AddAttributeError(req.Path, "Missing required block", req.Path.String()+" must be configured")
	}
}

// responseRuleJSONPlanModifier treats semantically equal JSON strings (same
// document, different whitespace or key order) as unchanged so a configured
// nested_groups value does not show a perpetual diff against the canonical
// JSON returned by the service.
type responseRuleJSONPlanModifier struct{}

func (m responseRuleJSONPlanModifier) Description(context.Context) string {
	return "suppresses differences between semantically equal JSON documents"
}

func (m responseRuleJSONPlanModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m responseRuleJSONPlanModifier) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	resp.PlanValue = req.PlanValue
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	if req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if responseRuleJSONSemanticallyEqual(req.StateValue.ValueString(), req.ConfigValue.ValueString()) {
		resp.PlanValue = req.StateValue
	}
}

// responseRuleJSONSemanticallyEqual reports whether two JSON documents decode
// to the same value, ignoring whitespace and object key order.
func responseRuleJSONSemanticallyEqual(a, b string) bool {
	var left, right interface{}
	leftDecoder := json.NewDecoder(strings.NewReader(a))
	leftDecoder.UseNumber()
	if err := leftDecoder.Decode(&left); err != nil {
		return false
	}
	rightDecoder := json.NewDecoder(strings.NewReader(b))
	rightDecoder.UseNumber()
	if err := rightDecoder.Decode(&right); err != nil {
		return false
	}
	return reflect.DeepEqual(left, right)
}

// responseRuleStoreRawDocuments records the raw condition and action JSON from
// a listed rule in the private state so a later update can merge members the
// structured schema does not model instead of silently dropping them.
func responseRuleStoreRawDocuments(ctx context.Context, private responseRulePrivateState, object map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics
	values := map[string]string{
		responseRuleConditionDocumentKey: "",
		responseRuleActionDocumentKey:    "",
	}
	if raw, ok := object["ResponseExecutionCondition"].(string); ok {
		values[responseRuleConditionDocumentKey] = raw
	}
	if raw, ok := object["ResponseActionConfig"].(string); ok {
		values[responseRuleActionDocumentKey] = raw
	}
	for key, value := range values {
		if value == "" {
			diags.Append(private.SetKey(ctx, key, nil)...)
		} else {
			diags.Append(private.SetKey(ctx, key, []byte(value))...)
		}
	}
	return diags
}

func responseRuleRawDocument(ctx context.Context, private responseRulePrivateState, key string) string {
	if private == nil {
		return ""
	}
	raw, diags := private.GetKey(ctx, key)
	if diags.HasError() || len(raw) == 0 {
		return ""
	}
	return string(raw)
}

// responseRuleMergeJSON overlays the members the schema models in current onto
// the raw document previously read from the service, keeping every member the
// schema does not model at the same position. Arrays are merged positionally up
// to the length of the new document, so an explicitly removed entry is not
// resurrected.
func responseRuleMergeJSON(current, prior string) string {
	if strings.TrimSpace(prior) == "" || strings.TrimSpace(current) == "" {
		return current
	}
	currentDecoder := json.NewDecoder(strings.NewReader(current))
	currentDecoder.UseNumber()
	var newValue interface{}
	if err := currentDecoder.Decode(&newValue); err != nil {
		return current
	}
	priorDecoder := json.NewDecoder(strings.NewReader(prior))
	priorDecoder.UseNumber()
	var oldValue interface{}
	if err := priorDecoder.Decode(&oldValue); err != nil {
		return current
	}
	merged := mergeResponseRuleJSONValue(newValue, oldValue)
	encoded, err := json.Marshal(merged)
	if err != nil {
		return current
	}
	return string(encoded)
}

// responseRuleModeledJSONKeys lists every JSON member the structured schema
// models. A modeled member missing from the new document was removed or changed
// by the configuration and must not be restored from the previous document;
// only unmodeled members are carried over.
var responseRuleModeledJSONKeys = map[string]struct{}{
	"left": {}, "operator": {}, "right": {}, "value": {},
	"logic": {}, "conditions": {},
	"actionType": {}, "playbookName": {}, "playbookUuid": {}, "entityType": {},
	"disposeParam": {}, "period": {}, "priority": {}, "eventStatus": {}, "threatLevel": {},
}

func mergeResponseRuleJSONValue(newValue, oldValue interface{}) interface{} {
	switch typed := newValue.(type) {
	case map[string]interface{}:
		oldMap, ok := oldValue.(map[string]interface{})
		if !ok {
			return newValue
		}
		for key, oldChild := range oldMap {
			if newChild, exists := typed[key]; exists {
				typed[key] = mergeResponseRuleJSONValue(newChild, oldChild)
			} else if _, modeled := responseRuleModeledJSONKeys[key]; !modeled {
				typed[key] = oldChild
			}
		}
		return typed
	case []interface{}:
		oldSlice, ok := oldValue.([]interface{})
		if !ok {
			return newValue
		}
		for index := 0; index < len(typed) && index < len(oldSlice); index++ {
			typed[index] = mergeResponseRuleJSONValue(typed[index], oldSlice[index])
		}
		return typed
	default:
		return newValue
	}
}

func responseRuleDecodeJSON(raw string) (interface{}, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value interface{}
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func responseRuleEncodeJSON(value interface{}, fallback string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fallback
	}
	return string(encoded)
}

// responseRuleConditionFlatArray converts a grouped ResponseExecutionCondition
// document back into the flat condition array preset rules use, when the
// document is a single default-logic root holding one default-logic group of
// plain conditions. The bool is false when the structure cannot be expressed
// as a flat array.
func responseRuleConditionFlatArray(root map[string]interface{}) ([]interface{}, bool) {
	rootLogic, err := responseRuleConditionObjectLogic(root)
	if err != nil || rootLogic != responseRuleLogicAnd {
		return nil, false
	}
	groups, ok := root["conditions"].([]interface{})
	if !ok || len(groups) != 1 {
		return nil, false
	}
	group, ok := groups[0].(map[string]interface{})
	if !ok {
		return nil, false
	}
	groupLogic, err := responseRuleConditionObjectLogic(group)
	if err != nil || groupLogic != responseRuleLogicAnd {
		return nil, false
	}
	items, ok := group["conditions"].([]interface{})
	if !ok {
		return nil, false
	}
	flat := make([]interface{}, 0, len(items))
	for _, item := range items {
		obj, ok := item.(map[string]interface{})
		if !ok || responseRuleIsConditionGroupObject(obj) {
			return nil, false
		}
		flat = append(flat, obj)
	}
	return flat, true
}

// responseRuleHasUnmodeledMembers reports whether a JSON document contains any
// member the structured schema does not model.
func responseRuleHasUnmodeledMembers(value interface{}) bool {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, child := range typed {
			if _, modeled := responseRuleModeledJSONKeys[key]; !modeled {
				return true
			}
			if responseRuleHasUnmodeledMembers(child) {
				return true
			}
		}
	case []interface{}:
		for _, child := range typed {
			if responseRuleHasUnmodeledMembers(child) {
				return true
			}
		}
	}
	return false
}

// responseRuleMergeExecutionConditionJSON overlays the condition document built
// from the configuration onto the raw document last read from the service. When
// the remote document is the flat condition array preset rules use and the new
// structure is still expressible in that form, the merged document keeps the
// flat array and every unmodeled member at its position. When the new structure
// can no longer be expressed as a flat array while the remote document holds
// unmodeled members, the update is rejected instead of silently dropping them.
func responseRuleMergeExecutionConditionJSON(current, prior string) (string, error) {
	if strings.TrimSpace(prior) == "" || strings.TrimSpace(current) == "" {
		return current, nil
	}
	currentValue, err := responseRuleDecodeJSON(current)
	if err != nil {
		return current, nil
	}
	priorValue, err := responseRuleDecodeJSON(prior)
	if err != nil {
		return current, nil
	}
	priorFlat, priorIsFlat := priorValue.([]interface{})
	if !priorIsFlat {
		return responseRuleEncodeJSON(mergeResponseRuleJSONValue(currentValue, priorValue), current), nil
	}
	if currentObject, ok := currentValue.(map[string]interface{}); ok {
		if flat, representable := responseRuleConditionFlatArray(currentObject); representable {
			return responseRuleEncodeJSON(mergeResponseRuleJSONValue(flat, priorFlat), current), nil
		}
	}
	if responseRuleHasUnmodeledMembers(priorFlat) {
		return "", fmt.Errorf("the remote ResponseExecutionCondition uses the flat condition array form with members this provider does not model, and the configured condition cannot be expressed in that form; refusing to rewrite the remote condition and drop those members")
	}
	return responseRuleEncodeJSON(mergeResponseRuleJSONValue(currentValue, priorValue), current), nil
}

func (r *responseRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = responseRuleTypeName
}

func (r *responseRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection automated response rule resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
			"response_execution_condition": schema.ListNestedBlock{
				Description: "The trigger condition of the response rule. Configure exactly one block.",
				Validators: []validator.List{
					responseRuleBlockRequiredValidator{},
					listvalidator.SizeAtLeast(1),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"logic": schema.StringAttribute{
							Optional:    true,
							Computed:    true,
							Description: "The logical operator combining the condition groups. Valid values: `AND` and `OR`. Defaults to `AND`.",
							Validators: []validator.String{
								stringvalidator.OneOf(responseRuleLogicAnd, responseRuleLogicOr),
							},
						},
					},
					Blocks: map[string]schema.Block{
						"groups": schema.ListNestedBlock{
							Description: "The condition groups. Configure at least one block.",
							Validators: []validator.List{
								responseRuleBlockRequiredValidator{},
								listvalidator.SizeAtLeast(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"logic": schema.StringAttribute{
										Optional:    true,
										Computed:    true,
										Description: "The logical operator combining the conditions inside the group. Valid values: `AND` and `OR`. Defaults to `AND`.",
										Validators: []validator.String{
											stringvalidator.OneOf(responseRuleLogicAnd, responseRuleLogicOr),
										},
									},
									"nested_groups": schema.StringAttribute{
										Optional:    true,
										Description: "Additional condition groups nested inside this group, as a JSON array of group objects with the same `logic` and `conditions` shape. Use it for structures nested deeper than the two structured levels (`groups` and their `conditions`); the nested groups are appended to the group's `conditions` array after the simple conditions when the request is serialized. The provider keeps the configured JSON text in state and treats semantically equal JSON documents as unchanged, so any valid JSON formatting is accepted. Empty or whitespace-only values are invalid; omit the argument to remove nested groups.",
										PlanModifiers: []planmodifier.String{
											responseRuleJSONPlanModifier{},
										},
									},
								},
								Blocks: map[string]schema.Block{
									"conditions": schema.ListNestedBlock{
										Description: "The conditions of the group. Configure at least one block, a non-empty `nested_groups` value, or both.",
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"left_value": schema.StringAttribute{
													Required:    true,
													Description: "The field name checked by the condition, stored as `left.value`.",
													Validators: []validator.String{
														stringvalidator.LengthAtLeast(1),
													},
												},
												"operator": schema.StringAttribute{
													Required:    true,
													Description: "The comparison operator, stored as `operator`.",
													Validators: []validator.String{
														stringvalidator.OneOf(responseRuleConditionOperators...),
													},
												},
												"right_value": schema.StringAttribute{
													Optional:    true,
													Description: "The comparison value, stored as `right.value`. Required unless the operator takes no right value (`isEmpty` and `notEmpty`); for those operators, omit this argument instead of configuring an empty string.",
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
			"response_action_config": schema.ListNestedBlock{
				Description: "The ordered actions of the response rule. Configure at least one block.",
				Validators: []validator.List{
					responseRuleBlockRequiredValidator{},
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"action_type": schema.StringAttribute{
							Required:    true,
							Description: "The action type, stored as `actionType`. Valid values: `doPlaybook`, `changeEventStatus`, `changeThreatLevel`, `addEventTag`, `deleteEventTag` and `alertWhitelist`.",
							Validators: []validator.String{
								stringvalidator.OneOf(responseRuleActionTypes...),
							},
						},
						"playbook_name": schema.StringAttribute{
							Optional:    true,
							Description: "The playbook name, stored as `playbookName` for a `doPlaybook` action.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"playbook_uuid": schema.StringAttribute{
							Optional:    true,
							Description: "The playbook UUID, stored as `playbookUuid`. Required for a `doPlaybook` action.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"entity_type": schema.StringAttribute{
							Optional:    true,
							Description: "The entity template the playbook operates on, stored as `entityType` (for example `template-ip`, `template-alert` or `template-incident`).",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
						"priority": schema.Int64Attribute{
							Optional:    true,
							Description: "The execution order of the action, stored as `priority`.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							},
						},
						"event_status": schema.Int64Attribute{
							Optional:    true,
							Description: "The target event status, stored as `eventStatus`. Required for a `changeEventStatus` action.",
							Validators: []validator.Int64{
								int64validator.AtLeast(0),
							},
						},
						"threat_level": schema.StringAttribute{
							Optional:    true,
							Description: "The target threat level, stored as `threatLevel`. Required for a `changeThreatLevel` action.",
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
						},
					},
					Blocks: map[string]schema.Block{
						"dispose_param": schema.ListNestedBlock{
							Description: "The disposal parameters of a `doPlaybook` action, stored as `disposeParam`. Configure at most one block.",
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"period": schema.StringAttribute{
										Optional:    true,
										Description: "The valid period of the disposal action, stored as `disposeParam.period`. For example `7d`.",
										Validators: []validator.String{
											stringvalidator.LengthAtLeast(1),
										},
									},
								},
							},
						},
					},
				},
			},
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the response rule, which is the ResponseRuleId returned by the API.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"response_rule_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the response rule.",
			},
			"response_rule_priority": schema.Int64Attribute{
				Required:    true,
				Description: "The execution priority of the response rule.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"response_action_type": schema.StringAttribute{
				Required:    true,
				Description: "The action type of the response rule. Valid values: `doPlaybook`, `changeEventStatus`, `changeThreatLevel`, `addEventTag`, `deleteEventTag` and `alertWhitelist`.",
				Validators: []validator.String{
					stringvalidator.OneOf(responseRuleActionTypes...),
				},
			},
			"response_trigger_type": schema.StringAttribute{
				Required:    true,
				Description: "The trigger type of the response rule. Valid values: `event`, `event_update` and `alert`.",
				Validators: []validator.String{
					stringvalidator.OneOf("event", "event_update", "alert"),
				},
			},
			"response_rule_remark": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The remark of the response rule. When omitted, the remark stored on the rule is kept and configuration updates do not clear it. An explicitly configured value, including an empty string, is sent to the API as is; an empty string clears the remark on the service.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// ResponseRuleStatus is only accepted by UpdateResponseRule; Create has
			// no such parameter. It is Optional+Computed so an omitted value keeps the
			// server value, and a value configured on create is applied by a follow-up
			// update (see Create) to keep the applied state consistent.
			"response_rule_status": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "The status of the response rule. Valid values: `0` (disabled) and `100` (enabled). The parameter is only accepted by the update API; a value configured at creation is applied by a follow-up update. When omitted, a create keeps the status assigned by the service, later configuration updates keep the previously observed status, and a rule disabled outside Terraform stays disabled. Configuration updates do not change the rule status; an explicitly configured status change is applied by a separate status-only update.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.OneOf(0, 100),
				},
			},
			"response_rule_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the response rule. Valid values: `preset` and `custom`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// ValidateConfig rejects incomplete or contradictory condition and action
// configurations at plan time, before any API call. The service validates
// trigger/action combinations, and the provider additionally checks the
// per-action configuration fields it models so a rule is never sent without the
// fields the action needs.
func (r *responseRuleResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config responseRuleResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if len(config.ResponseExecutionCondition) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("response_execution_condition"),
			"Missing response_execution_condition block",
			"Configure exactly one response_execution_condition block with at least one groups block and one conditions block.",
		)
	}
	for i, root := range config.ResponseExecutionCondition {
		rootPath := path.Root("response_execution_condition").AtListIndex(i)
		if len(root.Groups) == 0 {
			resp.Diagnostics.AddAttributeError(rootPath, "Missing groups block", "response_execution_condition must configure at least one groups block.")
		}
		for gi, group := range root.Groups {
			groupPath := rootPath.AtName("groups").AtListIndex(gi)
			hasNestedGroups := false
			if group.NestedGroups.IsUnknown() {
				hasNestedGroups = true
			} else if !group.NestedGroups.IsNull() {
				rawNestedGroups := group.NestedGroups.ValueString()
				if strings.TrimSpace(rawNestedGroups) == "" {
					resp.Diagnostics.AddAttributeError(groupPath.AtName("nested_groups"), "Invalid nested_groups", "nested_groups must not be empty or whitespace-only; omit the argument to remove nested groups.")
				} else {
					if _, err := responseRuleParseNestedGroupsJSON(rawNestedGroups); err != nil {
						resp.Diagnostics.AddAttributeError(groupPath.AtName("nested_groups"), "Invalid nested_groups", err.Error())
					}
					hasNestedGroups = true
				}
			}
			if len(group.Conditions) == 0 && !hasNestedGroups {
				resp.Diagnostics.AddAttributeError(groupPath, "Missing conditions block", "groups must configure at least one conditions block or a non-empty nested_groups value.")
			}
			for ci, condition := range group.Conditions {
				conditionPath := groupPath.AtName("conditions").AtListIndex(ci)
				if condition.Operator.IsNull() || condition.Operator.IsUnknown() {
					continue
				}
				operator := condition.Operator.ValueString()
				_, noRight := responseRuleOperatorsWithoutRightValue[operator]
				rightConfigured := !condition.RightValue.IsNull() && !condition.RightValue.IsUnknown()
				if noRight && rightConfigured {
					resp.Diagnostics.AddAttributeError(conditionPath.AtName("right_value"), "Invalid right_value", fmt.Sprintf("right_value must not be set for operator %q, including an explicit empty string", operator))
				}
				if !noRight && !condition.RightValue.IsUnknown() && (!rightConfigured || condition.RightValue.ValueString() == "") {
					resp.Diagnostics.AddAttributeError(conditionPath.AtName("right_value"), "Missing right_value", fmt.Sprintf("right_value is required for operator %q", operator))
				}
			}
		}
	}

	if len(config.ResponseActionConfig) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("response_action_config"),
			"Missing response_action_config block",
			"Configure at least one response_action_config block.",
		)
	}
	for i, action := range config.ResponseActionConfig {
		actionPath := path.Root("response_action_config").AtListIndex(i)
		if action.ActionType.IsNull() || action.ActionType.IsUnknown() {
			continue
		}
		actionType := action.ActionType.ValueString()
		switch actionType {
		case "doPlaybook":
			if action.PlaybookUuid.IsUnknown() {
				break
			}
			if action.PlaybookUuid.IsNull() || action.PlaybookUuid.ValueString() == "" {
				resp.Diagnostics.AddAttributeError(actionPath.AtName("playbook_uuid"), "Missing playbook_uuid", "A doPlaybook action requires playbook_uuid.")
			}
		case "changeEventStatus":
			if action.EventStatus.IsUnknown() {
				break
			}
			if action.EventStatus.IsNull() {
				resp.Diagnostics.AddAttributeError(actionPath.AtName("event_status"), "Missing event_status", "A changeEventStatus action requires event_status.")
			}
		case "changeThreatLevel":
			if action.ThreatLevel.IsUnknown() {
				break
			}
			if action.ThreatLevel.IsNull() || action.ThreatLevel.ValueString() == "" {
				resp.Diagnostics.AddAttributeError(actionPath.AtName("threat_level"), "Missing threat_level", "A changeThreatLevel action requires threat_level.")
			}
		}
	}
}

func (r *responseRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config responseRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conditionJSON, err := expandResponseRuleExecutionCondition(plan.ResponseExecutionCondition)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("response_execution_condition"), "Encoding response_execution_condition", err.Error())
		return
	}
	actionJSON, err := expandResponseRuleActionConfig(plan.ResponseActionConfig)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("response_action_config"), "Encoding response_action_config", err.Error())
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, responseRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := "CreateResponseRule"
	request := map[string]interface{}{
		"Lang":                       responseRuleLang,
		"ResponseRuleName":           plan.ResponseRuleName.ValueString(),
		"ResponseRulePriority":       strconv.FormatInt(plan.ResponseRulePriority.ValueInt64(), 10),
		"ResponseExecutionCondition": conditionJSON,
		"ResponseActionType":         plan.ResponseActionType.ValueString(),
		"ResponseTriggerType":        plan.ResponseTriggerType.ValueString(),
		"ResponseActionConfig":       actionJSON,
	}
	if !config.ResponseRuleRemark.IsNull() && !config.ResponseRuleRemark.IsUnknown() {
		request["ResponseRuleRemark"] = plan.ResponseRuleRemark.ValueString()
	}

	response, err := responseRuleCall(opCtx, r.Meta(), action, request, responseRuleTypeName, deadline, helper.NonIdempotentWritePolicy())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", responseRuleTypeName, action),
			err.Error()+responseRuleRecoveryHint(ctx, r.Meta(), plan.ResponseRuleName.ValueString()),
		)
		return
	}
	id := responseRuleString(response, "ResponseRuleId")
	if id.IsNull() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: parsing ResponseRuleId from %s response", responseRuleTypeName, action),
			fmt.Sprintf("the response contains no ResponseRuleId, response: %v%s", tfclient.RedactLogValue(response), responseRuleRecoveryHint(ctx, r.Meta(), plan.ResponseRuleName.ValueString())),
		)
		return
	}

	// Create has no ResponseRuleStatus parameter, so a configured status is applied
	// by a status-only update. UpdateResponseRule ignores every configuration field
	// whenever ResponseRuleStatus is present, so the request carries just the id and
	// the status.
	if !config.ResponseRuleStatus.IsNull() && !config.ResponseRuleStatus.IsUnknown() {
		if updateErr := responseRuleSetStatus(opCtx, r.Meta(), id.ValueString(), plan.ResponseRuleStatus.ValueInt64(), deadline); updateErr != nil {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id.ValueString())...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: applying response_rule_status", responseRuleTypeName),
				updateErr.Error(),
			)
			return
		}
	}

	object, err := r.waitResponseRule(opCtx, id.ValueString(), plan, deadline)
	if err != nil {
		// The rule exists remotely: keep the id so the resource stays trackable.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id.ValueString())...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", responseRuleTypeName),
			err.Error(),
		)
		return
	}

	state, err := responseRuleState(object, &plan)
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id.ValueString())...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: decoding the returned rule", responseRuleTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(responseRuleStoreRawDocuments(ctx, resp.Private, object)...)
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *responseRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state responseRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.State.RemoveResource(ctx)
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, responseRuleReadTimeout)
	defer cancel()
	deadline, _ := readCtx.Deadline()

	object, err := responseRuleDescribe(readCtx, r.Meta(), id, deadline)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListResponseRules", responseRuleTypeName),
			err.Error(),
		)
		return
	}

	model, err := responseRuleState(object, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: decoding the returned rule", responseRuleTypeName),
			err.Error(),
		)
		return
	}

	resp.Diagnostics.Append(responseRuleStoreRawDocuments(ctx, resp.Private, object)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *responseRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state responseRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, responseRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	id := state.Id.ValueString()
	desiredStatus := plan.ResponseRuleStatus
	currentStatus := state.ResponseRuleStatus
	configChanged := responseRuleConfigChanged(&plan, &state)

	// UpdateResponseRule ignores configuration fields whenever ResponseRuleStatus
	// is present. Send configuration without a status and only issue a separate
	// status-only request when the desired status actually differs.
	if configChanged {
		conditionJSON, err := expandResponseRuleExecutionCondition(plan.ResponseExecutionCondition)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("response_execution_condition"), "Encoding response_execution_condition", err.Error())
			return
		}
		conditionJSON, err = responseRuleMergeExecutionConditionJSON(conditionJSON, responseRuleRawDocument(ctx, req.Private, responseRuleConditionDocumentKey))
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("response_execution_condition"), "Merging response_execution_condition", err.Error())
			return
		}
		actionJSON, err := expandResponseRuleActionConfig(plan.ResponseActionConfig)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("response_action_config"), "Encoding response_action_config", err.Error())
			return
		}
		actionJSON = responseRuleMergeJSON(actionJSON, responseRuleRawDocument(ctx, req.Private, responseRuleActionDocumentKey))
		request := map[string]interface{}{
			"Lang":                       responseRuleLang,
			"ResponseRuleId":             id,
			"ResponseRuleName":           plan.ResponseRuleName.ValueString(),
			"ResponseRulePriority":       plan.ResponseRulePriority.ValueInt64(),
			"ResponseExecutionCondition": conditionJSON,
			"ResponseActionType":         plan.ResponseActionType.ValueString(),
			"ResponseTriggerType":        plan.ResponseTriggerType.ValueString(),
			"ResponseActionConfig":       actionJSON,
		}
		if !plan.ResponseRuleRemark.IsNull() && !plan.ResponseRuleRemark.IsUnknown() {
			request["ResponseRuleRemark"] = plan.ResponseRuleRemark.ValueString()
		}
		if _, err := responseRuleCall(opCtx, r.Meta(), "UpdateResponseRule", request, responseRuleTypeName, deadline, helper.DefaultWritePolicy()); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", responseRuleTypeName, "UpdateResponseRule"),
				err.Error(),
			)
			return
		}
	}
	if !desiredStatus.IsNull() && !desiredStatus.IsUnknown() && !currentStatus.Equal(desiredStatus) {
		if err := responseRuleSetStatus(opCtx, r.Meta(), id, desiredStatus.ValueInt64(), deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: changing response_rule_status", responseRuleTypeName),
				err.Error(),
			)
			return
		}
	}

	object, err := r.waitResponseRule(opCtx, state.Id.ValueString(), plan, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", responseRuleTypeName),
			err.Error(),
		)
		return
	}

	model, err := responseRuleState(object, &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: decoding the returned rule", responseRuleTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(responseRuleStoreRawDocuments(ctx, resp.Private, object)...)
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *responseRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state responseRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, responseRuleDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// DeleteResponseRule rejects a rule that is still enabled ("The response rule
	// enabled."), so stop an enabled rule before deleting it. Only a complete
	// listing without the id proves the rule is already gone: a 404 from the list
	// API is not proof, so it must not turn the destroy into a false success.
	existing, err := responseRuleDescribe(opCtx, r.Meta(), id, deadline)
	if err != nil {
		if responseRuleConfirmedAbsent(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the rule before deletion", responseRuleTypeName),
			err.Error(),
		)
		return
	}
	if status, err := convert.FormatInt(existing["ResponseRuleStatus"]); err == nil && status == 100 {
		if err := responseRuleSetStatus(opCtx, r.Meta(), id, 0, deadline); err != nil {
			if !responseRuleWriteNotFound(err) {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Deleting %s: stopping the rule before deletion", responseRuleTypeName),
					err.Error(),
				)
				return
			}
			// A not-found from the status update may mean the rule vanished; let
			// the delete call confirm it instead of reporting a finished delete.
		}
	}

	action := "DeleteResponseRule"
	request := map[string]interface{}{
		"Lang":           responseRuleLang,
		"ResponseRuleId": id,
	}
	if _, err := responseRuleCall(opCtx, r.Meta(), action, request, responseRuleTypeName, deadline, helper.DefaultWritePolicy()); err != nil {
		if responseRuleWriteNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", responseRuleTypeName, action),
			err.Error(),
		)
		return
	}

	// The delete can be asynchronous: return only once the list no longer reports
	// the rule. "Still exists" and incomplete page scans are pending states
	// bounded by the operation deadline; other errors stop immediately.
	stateConf := helper.BuildStateConf(
		[]string{"Exists", "Incomplete"},
		[]string{},
		time.Until(deadline),
		0,
		func() (interface{}, string, error) {
			if err := opCtx.Err(); err != nil {
				return nil, "", err
			}
			object, err := responseRuleDescribe(opCtx, r.Meta(), id, deadline)
			if err != nil {
				if responseRuleConfirmedAbsent(err) {
					return nil, "", nil
				}
				if responseRuleListingIncomplete(err) {
					return map[string]interface{}{"ResponseRuleId": id}, "Incomplete", nil
				}
				if ctxErr := opCtx.Err(); ctxErr != nil {
					return nil, "", ctxErr
				}
				return nil, "", err
			}
			return object, "Exists", nil
		},
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the rule to disappear", responseRuleTypeName),
			err.Error(),
		)
	}
}

func (r *responseRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// responseRuleListingIncompleteError marks a listing that could not prove the
// id absent, either because the page scan was truncated or because the returned
// pages contradict TotalCount. It is not a provider not-found: Read surfaces it
// as an error and waiters retry it instead of reporting a completed deletion.
type responseRuleListingIncompleteError struct {
	message string
}

func (e *responseRuleListingIncompleteError) Error() string {
	return e.message
}

func newResponseRuleListingIncompleteError(format string, args ...interface{}) error {
	return &responseRuleListingIncompleteError{message: fmt.Sprintf(format, args...)}
}

// responseRuleListingIncomplete reports whether err means the listing could not
// be proven complete, so a waiter can retry instead of failing immediately.
func responseRuleListingIncomplete(err error) bool {
	var target *responseRuleListingIncompleteError
	return errors.As(err, &target)
}

// waitResponseRule waits until the listing reflects every configured field of
// the rule or the shared operation deadline expires. ListResponseRules can
// serve a snapshot that still holds the pre-write values right after a create
// or update, so a single read is not proof the change was applied. A transient
// absence or truncated page is a pending state instead of a failure.
func (r *responseRuleResource) waitResponseRule(ctx context.Context, id string, plan responseRuleResourceModel, deadline time.Time) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf(
		[]string{"Mismatch", "NotFound"},
		[]string{"Match"},
		time.Until(deadline),
		0,
		func() (interface{}, string, error) {
			if err := ctx.Err(); err != nil {
				return nil, "", err
			}
			object, err := responseRuleDescribe(ctx, r.Meta(), id, deadline)
			if err != nil {
				if errs.IsProviderNotFound(err) || responseRuleListingIncomplete(err) {
					return map[string]interface{}{"ResponseRuleId": id}, "NotFound", nil
				}
				if ctxErr := ctx.Err(); ctxErr != nil {
					return nil, "", ctxErr
				}
				return nil, "", err
			}
			if responseRuleMatchesPlan(object, plan) {
				return object, "Match", nil
			}
			return object, "Mismatch", nil
		},
	)
	object, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("the response rule %s did not reflect the applied configuration: %w", id, err)
	}
	matched, ok := object.(map[string]interface{})
	if !ok || matched == nil {
		return nil, fmt.Errorf("the response rule %s did not return its converged state", id)
	}
	return matched, nil
}

// responseRuleMatchesPlan reports whether the listed rule already reflects every
// field the state is filled from, including the two JSON documents, the remark
// and the status. Without the full set a condition-only, remark-only or
// status-only update would be treated as applied on the first (possibly stale)
// read. The JSON documents are compared in the provider's canonical form so a
// legacy flat condition array and the grouped form still match.
func responseRuleMatchesPlan(object map[string]interface{}, plan responseRuleResourceModel) bool {
	if v, ok := object["ResponseRuleName"].(string); !ok || v != plan.ResponseRuleName.ValueString() {
		return false
	}
	if n, err := convert.FormatInt(object["ResponseRulePriority"]); err != nil || int64(n) != plan.ResponseRulePriority.ValueInt64() {
		return false
	}
	if v, ok := object["ResponseTriggerType"].(string); !ok || v != plan.ResponseTriggerType.ValueString() {
		return false
	}
	if v, ok := object["ResponseActionType"].(string); !ok || v != plan.ResponseActionType.ValueString() {
		return false
	}
	wantCondition, err := expandResponseRuleExecutionCondition(plan.ResponseExecutionCondition)
	if err != nil {
		return false
	}
	rawCondition, ok := object["ResponseExecutionCondition"].(string)
	if !ok {
		return false
	}
	gotConditionModel, err := flattenResponseRuleExecutionCondition(rawCondition, nil)
	if err != nil {
		return false
	}
	gotCondition, err := expandResponseRuleExecutionCondition(gotConditionModel)
	if err != nil || gotCondition != wantCondition {
		return false
	}
	wantAction, err := expandResponseRuleActionConfig(plan.ResponseActionConfig)
	if err != nil {
		return false
	}
	rawAction, ok := object["ResponseActionConfig"].(string)
	if !ok {
		return false
	}
	gotActionModel, err := flattenResponseRuleActionConfig(rawAction, nil)
	if err != nil {
		return false
	}
	gotAction, err := expandResponseRuleActionConfig(gotActionModel)
	if err != nil || gotAction != wantAction {
		return false
	}
	if !plan.ResponseRuleRemark.IsNull() && !plan.ResponseRuleRemark.IsUnknown() {
		planned := plan.ResponseRuleRemark.ValueString()
		raw, exists := object["ResponseRuleRemark"]
		if planned == "" {
			// A cleared remark may be returned as an empty string or omitted.
			if exists && raw != nil {
				if v, isString := raw.(string); !isString || v != "" {
					return false
				}
			}
		} else if v, isString := raw.(string); !isString || v != planned {
			return false
		}
	}
	if !plan.ResponseRuleStatus.IsNull() && !plan.ResponseRuleStatus.IsUnknown() {
		if n, err := convert.FormatInt(object["ResponseRuleStatus"]); err != nil || int64(n) != plan.ResponseRuleStatus.ValueInt64() {
			return false
		}
	}
	return true
}

// responseRuleState maps a ListResponseRules entry onto the resource model. The
// prior model supplies the timeouts and any value the response omits, so a
// required attribute configured by the user is never dropped from the state.
func responseRuleState(object map[string]interface{}, prior *responseRuleResourceModel) (responseRuleResourceModel, error) {
	var model responseRuleResourceModel
	var priorName, priorActionType, priorTriggerType types.String
	var priorPriority types.Int64
	var priorCondition []responseRuleConditionModel
	var priorAction []responseRuleActionModel
	if prior != nil {
		model.Timeouts = prior.Timeouts
		priorName = prior.ResponseRuleName
		priorPriority = prior.ResponseRulePriority
		priorActionType = prior.ResponseActionType
		priorTriggerType = prior.ResponseTriggerType
		priorCondition = prior.ResponseExecutionCondition
		priorAction = prior.ResponseActionConfig
	}
	model.Id = responseRuleString(object, "ResponseRuleId")
	model.ResponseRuleName = responseRuleKeepString(object, "ResponseRuleName", priorName)
	model.ResponseRulePriority = responseRuleKeepInt64(object, "ResponseRulePriority", priorPriority)
	model.ResponseActionType = responseRuleKeepString(object, "ResponseActionType", priorActionType)
	model.ResponseTriggerType = responseRuleKeepString(object, "ResponseTriggerType", priorTriggerType)
	rawCondition, _ := object["ResponseExecutionCondition"].(string)
	condition, err := flattenResponseRuleExecutionCondition(rawCondition, priorCondition)
	if err != nil {
		return model, err
	}
	responseRulePreserveNestedGroupsFormatting(condition, priorCondition)
	model.ResponseExecutionCondition = condition
	rawAction, _ := object["ResponseActionConfig"].(string)
	actionConfig, err := flattenResponseRuleActionConfig(rawAction, priorAction)
	if err != nil {
		return model, err
	}
	model.ResponseActionConfig = actionConfig
	model.ResponseRuleRemark = responseRuleRemarkState(object, prior)
	model.ResponseRuleStatus = responseRuleInt64(object, "ResponseRuleStatus")
	model.ResponseRuleType = responseRuleString(object, "ResponseRuleType")
	return model, nil
}

// responseRuleRemarkState reads the remark of a listed rule. A cleared remark
// may be omitted by the list response; in that case a known empty remark from
// the prior state is kept so an explicit empty configuration stays stable.
func responseRuleRemarkState(object map[string]interface{}, prior *responseRuleResourceModel) types.String {
	if v, ok := object["ResponseRuleRemark"].(string); ok {
		return types.StringValue(v)
	}
	if prior != nil && !prior.ResponseRuleRemark.IsNull() && !prior.ResponseRuleRemark.IsUnknown() && prior.ResponseRuleRemark.ValueString() == "" {
		return types.StringValue("")
	}
	return types.StringNull()
}

// responseRuleKeepString prefers the response value and falls back to the prior
// value for an omitted field, so a configured required attribute is never lost.
func responseRuleKeepString(object map[string]interface{}, key string, prior types.String) types.String {
	if v, ok := object[key].(string); ok {
		return types.StringValue(v)
	}
	return prior
}

func responseRuleKeepInt64(object map[string]interface{}, key string, prior types.Int64) types.Int64 {
	if raw, ok := object[key]; ok && raw != nil {
		if n, err := convert.FormatInt(raw); err == nil {
			return types.Int64Value(int64(n))
		}
	}
	return prior
}

// expandResponseRuleExecutionCondition serializes the structured condition
// blocks into the JSON document of the ResponseExecutionCondition parameter:
//
//	{"logic":"AND","conditions":[{"logic":"AND","conditions":[
//	  {"left":{"value":"threat_level"},"operator":"equals","right":{"value":"suspicious"}}
//	]}]}
func expandResponseRuleExecutionCondition(blocks []responseRuleConditionModel) (string, error) {
	if len(blocks) != 1 {
		return "", fmt.Errorf("response_execution_condition must contain exactly one block, got %d", len(blocks))
	}
	root := blocks[0]
	if len(root.Groups) == 0 {
		return "", fmt.Errorf("response_execution_condition requires at least one groups block")
	}
	groups := make([]responseRuleConditionWireGroup, 0, len(root.Groups))
	for gi, group := range root.Groups {
		items := make([]interface{}, 0, len(group.Conditions))
		for ci, condition := range group.Conditions {
			if condition.LeftValue.IsNull() || condition.LeftValue.IsUnknown() || condition.LeftValue.ValueString() == "" {
				return "", fmt.Errorf("response_execution_condition groups[%d] conditions[%d]: left_value is required", gi, ci)
			}
			if condition.Operator.IsNull() || condition.Operator.IsUnknown() || condition.Operator.ValueString() == "" {
				return "", fmt.Errorf("response_execution_condition groups[%d] conditions[%d]: operator is required", gi, ci)
			}
			right := ""
			if !condition.RightValue.IsNull() && !condition.RightValue.IsUnknown() {
				right = condition.RightValue.ValueString()
			}
			items = append(items, responseRuleConditionWireItem{
				Left:     responseRuleConditionWireOperand{Value: condition.LeftValue.ValueString()},
				Operator: condition.Operator.ValueString(),
				Right:    responseRuleConditionWireOperand{Value: right},
			})
		}
		if !group.NestedGroups.IsNull() && !group.NestedGroups.IsUnknown() {
			rawNestedGroups := group.NestedGroups.ValueString()
			if strings.TrimSpace(rawNestedGroups) == "" {
				return "", fmt.Errorf("response_execution_condition groups[%d].nested_groups must not be empty or whitespace-only", gi)
			}
			nested, err := responseRuleParseNestedGroupsJSON(rawNestedGroups)
			if err != nil {
				return "", fmt.Errorf("response_execution_condition groups[%d].nested_groups: %w", gi, err)
			}
			items = append(items, nested...)
		}
		if len(items) == 0 {
			return "", fmt.Errorf("response_execution_condition groups[%d] requires at least one conditions block or nested_groups value", gi)
		}
		groups = append(groups, responseRuleConditionWireGroup{
			Logic:      responseRuleLogicValue(group.Logic),
			Conditions: items,
		})
	}
	payload := responseRuleConditionWireRoot{
		Logic:      responseRuleLogicValue(root.Logic),
		Conditions: groups,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encoding ResponseExecutionCondition: %w", err)
	}
	return string(encoded), nil
}

// flattenResponseRuleExecutionCondition parses the ResponseExecutionCondition
// JSON document into the structured model. Both the flat array form returned by
// preset rules ([{left,operator,right}, ...]) and the grouped object form
// ({"logic":"AND","conditions":[...]}) are accepted, so a rule created outside
// this provider or by an earlier version of it can still be read and imported.
func flattenResponseRuleExecutionCondition(raw string, prior []responseRuleConditionModel) ([]responseRuleConditionModel, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return prior, nil
	}
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	var root interface{}
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("parsing ResponseExecutionCondition as JSON: %w", err)
	}
	switch typed := root.(type) {
	case []interface{}:
		items, err := responseRuleParseConditionItems(typed)
		if err != nil {
			return nil, err
		}
		logic := types.StringValue(responseRuleDefaultLogic)
		return []responseRuleConditionModel{{
			Logic:  logic,
			Groups: []responseRuleConditionGroupModel{{Logic: logic, Conditions: items, NestedGroups: types.StringNull()}},
		}}, nil
	case map[string]interface{}:
		logic, err := responseRuleConditionObjectLogic(typed)
		if err != nil {
			return nil, err
		}
		children, ok := typed["conditions"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("parsing ResponseExecutionCondition: the condition object has no conditions array")
		}
		hasGroup := false
		for _, child := range children {
			if obj, ok := child.(map[string]interface{}); ok && responseRuleIsConditionGroupObject(obj) {
				hasGroup = true
				break
			}
		}
		if !hasGroup {
			items, err := responseRuleParseConditionItems(children)
			if err != nil {
				return nil, err
			}
			logicValue := types.StringValue(logic)
			return []responseRuleConditionModel{{
				Logic:  logicValue,
				Groups: []responseRuleConditionGroupModel{{Logic: logicValue, Conditions: items, NestedGroups: types.StringNull()}},
			}}, nil
		}
		groups := make([]responseRuleConditionGroupModel, 0, len(children))
		for index, child := range children {
			obj, ok := child.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("parsing ResponseExecutionCondition: conditions[%d] is not an object", index)
			}
			if !responseRuleIsConditionGroupObject(obj) {
				item, err := responseRuleParseConditionItem(obj)
				if err != nil {
					return nil, err
				}
				groups = append(groups, responseRuleConditionGroupModel{
					Logic:        types.StringValue(logic),
					Conditions:   []responseRuleConditionItemModel{item},
					NestedGroups: types.StringNull(),
				})
				continue
			}
			groupModel, err := responseRuleParseConditionGroupObject(obj)
			if err != nil {
				return nil, err
			}
			groups = append(groups, groupModel)
		}
		return []responseRuleConditionModel{{
			Logic:  types.StringValue(logic),
			Groups: groups,
		}}, nil
	default:
		return nil, fmt.Errorf("parsing ResponseExecutionCondition: expected a JSON array or object")
	}
}

// responseRuleLogicValue reads an optional logic attribute, defaulting to AND
// when it is omitted or still unknown during apply.
func responseRuleLogicValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return responseRuleDefaultLogic
	}
	return value.ValueString()
}

func responseRuleIsConditionGroupObject(obj map[string]interface{}) bool {
	if _, hasLeft := obj["left"]; hasLeft {
		return false
	}
	_, hasConditions := obj["conditions"].([]interface{})
	return hasConditions
}

func responseRuleConditionObjectLogic(obj map[string]interface{}) (string, error) {
	raw, ok := obj["logic"]
	if !ok || raw == nil {
		return responseRuleDefaultLogic, nil
	}
	logic, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("parsing ResponseExecutionCondition: the logic value is not a string")
	}
	switch logic {
	case responseRuleLogicAnd, responseRuleLogicOr:
		return logic, nil
	case "":
		return responseRuleDefaultLogic, nil
	default:
		return "", fmt.Errorf("parsing ResponseExecutionCondition: unsupported logic value %q", logic)
	}
}

// responseRulePreserveNestedGroupsFormatting keeps the prior nested_groups JSON
// text in the state model when it is semantically equal to the nested groups
// read back from the service, so a configured JSON layout does not cause an
// inconsistent apply result or a perpetual plan diff.
func responseRulePreserveNestedGroupsFormatting(current, prior []responseRuleConditionModel) {
	if len(current) != 1 || len(prior) != 1 {
		return
	}
	if len(current[0].Groups) != len(prior[0].Groups) {
		return
	}
	for index := range current[0].Groups {
		cur := &current[0].Groups[index]
		if cur.NestedGroups.IsNull() || cur.NestedGroups.IsUnknown() {
			continue
		}
		prev := prior[0].Groups[index].NestedGroups
		if prev.IsNull() || prev.IsUnknown() {
			continue
		}
		if responseRuleJSONSemanticallyEqual(cur.NestedGroups.ValueString(), prev.ValueString()) {
			cur.NestedGroups = types.StringValue(prev.ValueString())
		}
	}
}

// responseRuleParseConditionGroupObject converts one group object into the
// structured model. Simple condition objects become conditions; group objects
// nested inside the group are kept losslessly in nested_groups as a canonical
// JSON array, so a rule accepted by the service with more than two group levels
// can still be read, imported and written back without loss.
func responseRuleParseConditionGroupObject(obj map[string]interface{}) (responseRuleConditionGroupModel, error) {
	var group responseRuleConditionGroupModel
	groupLogic, err := responseRuleConditionObjectLogic(obj)
	if err != nil {
		return group, err
	}
	children, ok := obj["conditions"].([]interface{})
	if !ok {
		return group, fmt.Errorf("parsing ResponseExecutionCondition: a condition group has no conditions array")
	}
	items := make([]responseRuleConditionItemModel, 0, len(children))
	nested := make([]interface{}, 0)
	for index, child := range children {
		childObj, ok := child.(map[string]interface{})
		if !ok {
			return group, fmt.Errorf("parsing ResponseExecutionCondition: conditions[%d] is not an object", index)
		}
		if responseRuleIsConditionGroupObject(childObj) {
			nested = append(nested, childObj)
			continue
		}
		item, err := responseRuleParseConditionItem(childObj)
		if err != nil {
			return group, err
		}
		items = append(items, item)
	}
	group.Logic = types.StringValue(groupLogic)
	group.Conditions = items
	group.NestedGroups = types.StringNull()
	if len(nested) > 0 {
		encoded, err := json.Marshal(nested)
		if err != nil {
			return group, fmt.Errorf("parsing ResponseExecutionCondition: encoding nested condition groups: %w", err)
		}
		group.NestedGroups = types.StringValue(string(encoded))
	}
	return group, nil
}

// responseRuleParseNestedGroupsJSON parses and validates the nested_groups JSON
// value: a non-empty JSON array of group objects, each with a valid logic and a
// conditions array of simple conditions and further groups.
func responseRuleParseNestedGroupsJSON(raw string) ([]interface{}, error) {
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var root interface{}
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("nested_groups must be a JSON array of condition groups: %w", err)
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("nested_groups must contain exactly one JSON document")
		}
		return nil, fmt.Errorf("nested_groups must contain exactly one JSON document: %w", err)
	}
	list, ok := root.([]interface{})
	if !ok {
		return nil, fmt.Errorf("nested_groups must be a JSON array of condition groups")
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("nested_groups must contain at least one condition group")
	}
	for index, element := range list {
		obj, ok := element.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("nested_groups[%d] is not a group object", index)
		}
		if _, hasLeft := obj["left"]; hasLeft {
			return nil, fmt.Errorf("nested_groups[%d] must be a condition group object, not a condition", index)
		}
		if err := responseRuleValidateConditionGroupObject(obj); err != nil {
			return nil, fmt.Errorf("nested_groups[%d]: %w", index, err)
		}
	}
	return list, nil
}

func responseRuleValidateConditionGroupObject(obj map[string]interface{}) error {
	if _, err := responseRuleConditionObjectLogic(obj); err != nil {
		return err
	}
	children, ok := obj["conditions"].([]interface{})
	if !ok {
		return fmt.Errorf("a condition group must contain a conditions array")
	}
	for index, child := range children {
		childObj, ok := child.(map[string]interface{})
		if !ok {
			return fmt.Errorf("conditions[%d] is not an object", index)
		}
		if responseRuleIsConditionGroupObject(childObj) {
			if err := responseRuleValidateConditionGroupObject(childObj); err != nil {
				return err
			}
			continue
		}
		if _, err := responseRuleParseConditionItem(childObj); err != nil {
			return err
		}
	}
	return nil
}

func responseRuleParseConditionItems(raw []interface{}) ([]responseRuleConditionItemModel, error) {
	items := make([]responseRuleConditionItemModel, 0, len(raw))
	for index, value := range raw {
		obj, ok := value.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("parsing ResponseExecutionCondition: conditions[%d] is not an object", index)
		}
		item, err := responseRuleParseConditionItem(obj)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func responseRuleParseConditionItem(obj map[string]interface{}) (responseRuleConditionItemModel, error) {
	var item responseRuleConditionItemModel
	left, ok := obj["left"].(map[string]interface{})
	if !ok {
		return item, fmt.Errorf("parsing ResponseExecutionCondition: a condition has no left object")
	}
	leftValue := responseRuleJSONScalarString(left["value"])
	operator := responseRuleJSONScalarString(obj["operator"])
	if leftValue == "" || operator == "" {
		return item, fmt.Errorf("parsing ResponseExecutionCondition: a condition is missing left.value or operator")
	}
	item.LeftValue = types.StringValue(leftValue)
	item.Operator = types.StringValue(operator)
	item.RightValue = types.StringNull()
	if right, ok := obj["right"].(map[string]interface{}); ok {
		if rightValue := responseRuleJSONScalarString(right["value"]); rightValue != "" {
			item.RightValue = types.StringValue(rightValue)
		}
	}
	return item, nil
}

// responseRuleJSONScalarString converts a JSON scalar to its string form; an
// absent or null value yields "".
func responseRuleJSONScalarString(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	case bool:
		return strconv.FormatBool(typed)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return fmt.Sprint(typed)
	}
}

func responseRuleJSONScalarInt64(value interface{}) types.Int64 {
	switch typed := value.(type) {
	case nil:
		return types.Int64Null()
	case json.Number:
		if n, err := strconv.ParseInt(typed.String(), 10, 64); err == nil {
			return types.Int64Value(n)
		}
		if f, err := typed.Float64(); err == nil {
			return types.Int64Value(int64(f))
		}
	case float64:
		return types.Int64Value(int64(typed))
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64); err == nil {
			return types.Int64Value(n)
		}
	}
	return types.Int64Null()
}

// expandResponseRuleActionConfig serializes the structured action blocks into
// the JSON array of the ResponseActionConfig parameter.
func expandResponseRuleActionConfig(blocks []responseRuleActionModel) (string, error) {
	if len(blocks) == 0 {
		return "", fmt.Errorf("response_action_config requires at least one block")
	}
	wires := make([]responseRuleActionWire, 0, len(blocks))
	for index, action := range blocks {
		if action.ActionType.IsNull() || action.ActionType.IsUnknown() || action.ActionType.ValueString() == "" {
			return "", fmt.Errorf("response_action_config[%d]: action_type is required", index)
		}
		wire := responseRuleActionWire{ActionType: action.ActionType.ValueString()}
		if !action.PlaybookName.IsNull() && !action.PlaybookName.IsUnknown() {
			wire.PlaybookName = action.PlaybookName.ValueString()
		}
		if !action.PlaybookUuid.IsNull() && !action.PlaybookUuid.IsUnknown() {
			wire.PlaybookUuid = action.PlaybookUuid.ValueString()
		}
		if !action.EntityType.IsNull() && !action.EntityType.IsUnknown() {
			wire.EntityType = action.EntityType.ValueString()
		}
		if !action.ThreatLevel.IsNull() && !action.ThreatLevel.IsUnknown() {
			wire.ThreatLevel = action.ThreatLevel.ValueString()
		}
		if !action.Priority.IsNull() && !action.Priority.IsUnknown() {
			priority := action.Priority.ValueInt64()
			wire.Priority = &priority
		}
		if !action.EventStatus.IsNull() && !action.EventStatus.IsUnknown() {
			eventStatus := action.EventStatus.ValueInt64()
			wire.EventStatus = &eventStatus
		}
		if len(action.DisposeParam) > 1 {
			return "", fmt.Errorf("response_action_config[%d]: dispose_param accepts at most one block", index)
		}
		if len(action.DisposeParam) == 1 {
			dispose := &responseRuleDisposeParamWire{}
			if !action.DisposeParam[0].Period.IsNull() && !action.DisposeParam[0].Period.IsUnknown() {
				dispose.Period = action.DisposeParam[0].Period.ValueString()
			}
			wire.DisposeParam = dispose
		}
		wires = append(wires, wire)
	}
	encoded, err := json.Marshal(wires)
	if err != nil {
		return "", fmt.Errorf("encoding ResponseActionConfig: %w", err)
	}
	return string(encoded), nil
}

// flattenResponseRuleActionConfig parses the ResponseActionConfig JSON array
// into the structured model. Fields the provider does not model are ignored.
func flattenResponseRuleActionConfig(raw string, prior []responseRuleActionModel) ([]responseRuleActionModel, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return prior, nil
	}
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	var root interface{}
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("parsing ResponseActionConfig as JSON: %w", err)
	}
	list, ok := root.([]interface{})
	if !ok {
		return nil, fmt.Errorf("parsing ResponseActionConfig: expected a JSON array")
	}
	actions := make([]responseRuleActionModel, 0, len(list))
	for index, element := range list {
		obj, ok := element.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("parsing ResponseActionConfig: element %d is not an object", index)
		}
		actionType := responseRuleJSONScalarString(obj["actionType"])
		if actionType == "" {
			return nil, fmt.Errorf("parsing ResponseActionConfig: element %d has no actionType", index)
		}
		action := responseRuleActionModel{
			ActionType:   types.StringValue(actionType),
			PlaybookName: responseRuleJSONOptionalString(obj["playbookName"]),
			PlaybookUuid: responseRuleJSONOptionalString(obj["playbookUuid"]),
			EntityType:   responseRuleJSONOptionalString(obj["entityType"]),
			Priority:     responseRuleJSONScalarInt64(obj["priority"]),
			EventStatus:  responseRuleJSONScalarInt64(obj["eventStatus"]),
			ThreatLevel:  responseRuleJSONOptionalString(obj["threatLevel"]),
		}
		if dispose, ok := obj["disposeParam"].(map[string]interface{}); ok {
			param := responseRuleActionDisposeParamModel{
				Period: responseRuleJSONOptionalString(dispose["period"]),
			}
			action.DisposeParam = []responseRuleActionDisposeParamModel{param}
		}
		actions = append(actions, action)
	}
	return actions, nil
}

func responseRuleJSONOptionalString(value interface{}) types.String {
	text := responseRuleJSONScalarString(value)
	if text == "" {
		return types.StringNull()
	}
	return types.StringValue(text)
}

type responseRuleConditionWireOperand struct {
	Value string `json:"value"`
}

type responseRuleConditionWireItem struct {
	Left     responseRuleConditionWireOperand `json:"left"`
	Operator string                           `json:"operator"`
	Right    responseRuleConditionWireOperand `json:"right"`
}

type responseRuleConditionWireGroup struct {
	Logic      string        `json:"logic"`
	Conditions []interface{} `json:"conditions"`
}

type responseRuleConditionWireRoot struct {
	Logic      string                           `json:"logic"`
	Conditions []responseRuleConditionWireGroup `json:"conditions"`
}

type responseRuleDisposeParamWire struct {
	Period string `json:"period,omitempty"`
}

type responseRuleActionWire struct {
	ActionType   string                        `json:"actionType"`
	PlaybookName string                        `json:"playbookName,omitempty"`
	PlaybookUuid string                        `json:"playbookUuid,omitempty"`
	EntityType   string                        `json:"entityType,omitempty"`
	DisposeParam *responseRuleDisposeParamWire `json:"disposeParam,omitempty"`
	Priority     *int64                        `json:"priority,omitempty"`
	EventStatus  *int64                        `json:"eventStatus,omitempty"`
	ThreatLevel  string                        `json:"threatLevel,omitempty"`
}

// responseRuleSetStatus applies only the status of an existing rule.
// UpdateResponseRule ignores the configuration fields whenever ResponseRuleStatus
// is present, so the request is deliberately limited to the id and the status.
func responseRuleSetStatus(ctx context.Context, client *tfclient.AliyunClient, id string, status int64, deadline time.Time) error {
	request := map[string]interface{}{
		"Lang":               responseRuleLang,
		"ResponseRuleId":     id,
		"ResponseRuleStatus": status,
	}
	_, err := responseRuleCall(ctx, client, "UpdateResponseRule", request, responseRuleTypeName, deadline, helper.DefaultWritePolicy())
	return err
}

// responseRuleConfigChanged reports whether the plan changes any field that
// UpdateResponseRule only applies when ResponseRuleStatus is absent.
func responseRuleConfigChanged(plan, state *responseRuleResourceModel) bool {
	if plan.ResponseRuleName.ValueString() != state.ResponseRuleName.ValueString() {
		return true
	}
	if plan.ResponseRulePriority.ValueInt64() != state.ResponseRulePriority.ValueInt64() {
		return true
	}
	if plan.ResponseActionType.ValueString() != state.ResponseActionType.ValueString() {
		return true
	}
	if plan.ResponseTriggerType.ValueString() != state.ResponseTriggerType.ValueString() {
		return true
	}
	planCondition, err := expandResponseRuleExecutionCondition(plan.ResponseExecutionCondition)
	if err != nil {
		return true
	}
	stateCondition, err := expandResponseRuleExecutionCondition(state.ResponseExecutionCondition)
	if err != nil || planCondition != stateCondition {
		return true
	}
	planAction, err := expandResponseRuleActionConfig(plan.ResponseActionConfig)
	if err != nil {
		return true
	}
	stateAction, err := expandResponseRuleActionConfig(state.ResponseActionConfig)
	if err != nil || planAction != stateAction {
		return true
	}
	return !plan.ResponseRuleRemark.Equal(state.ResponseRuleRemark)
}

// responseRulePrivateState is the subset of framework private state used to
// preserve raw service documents between lifecycle calls.
type responseRulePrivateState interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// responseRuleRecoveryHint lists rules carrying the configured name so an
// operator can verify and clean up a rule whose create outcome is unknown. The
// API has no client token, so the request cannot be replayed idempotently; the
// lookup is read-only and no candidate is adopted or deleted without ownership
// proof.
func responseRuleRecoveryHint(ctx context.Context, client *tfclient.AliyunClient, name string) string {
	if name == "" {
		return ""
	}
	recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	deadline, _ := recoveryCtx.Deadline()
	ids, err := responseRuleListIDsByName(recoveryCtx, client, name, deadline)
	if err != nil {
		return fmt.Sprintf("\nrecovery lookup for response rules named %q failed: %v", name, err)
	}
	if len(ids) == 0 {
		return fmt.Sprintf("\nno response rule named %q is currently listed, so the request most likely did not create one", name)
	}
	if len(ids) > 10 {
		ids = ids[:10]
	}
	return fmt.Sprintf("\npossible response rules left by this request (verify before reuse or clean up manually): %s", strings.Join(ids, ", "))
}

// responseRuleListIDsByName pages ListResponseRules filtered by name and returns
// the ids whose name matches exactly.
func responseRuleListIDsByName(ctx context.Context, client *tfclient.AliyunClient, name string, deadline time.Time) ([]string, error) {
	var ids []string
	for page := 1; page <= 20; page++ {
		request := map[string]interface{}{
			"Lang":             responseRuleLang,
			"PageNumber":       page,
			"PageSize":         responseRulePageSize,
			"ResponseRuleName": name,
		}
		response, err := responseRuleCall(ctx, client, "ListResponseRules", request, responseRuleTypeName, deadline, helper.DefaultReadPolicy())
		if err != nil {
			return nil, err
		}
		items := responseRuleItems(response)
		for _, item := range items {
			if itemName, _ := item["ResponseRuleName"].(string); itemName == name {
				if itemID, _ := item["ResponseRuleId"].(string); itemID != "" {
					ids = append(ids, itemID)
				}
			}
		}
		if total, ok := responseRuleTotalCount(response); ok && total > 0 && page*responseRulePageSize >= total {
			break
		}
		if len(items) < responseRulePageSize {
			break
		}
	}
	return ids, nil
}
