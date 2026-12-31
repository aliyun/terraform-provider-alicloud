package epg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const egressProxyConfigurationTypeName = "alicloud_epg_egress_proxy_configuration"

var (
	_ resource.Resource                   = &egressProxyConfigurationResource{}
	_ resource.ResourceWithImportState    = &egressProxyConfigurationResource{}
	_ resource.ResourceWithModifyPlan     = &egressProxyConfigurationResource{}
	_ resource.ResourceWithValidateConfig = &egressProxyConfigurationResource{}
)

func NewEgressProxyConfigurationResource() resource.Resource {
	return &egressProxyConfigurationResource{}
}

type egressProxyConfigurationResource struct {
	fwadapt.ResourceBase
}

type egressProxyConfigurationRuleGroupModel struct {
	EgressProxyRuleGroupId types.String `tfsdk:"egress_proxy_rule_group_id"`
	Priority               types.Int64  `tfsdk:"priority"`
}

var egressProxyConfigurationRuleGroupObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"egress_proxy_rule_group_id": types.StringType,
	"priority":                   types.Int64Type,
}}

var egressProxyConfigurationPhaseActionsAttrTypes = map[string]attr.Type{
	"pre_dns":       types.StringType,
	"pre_request":   types.StringType,
	"post_response": types.StringType,
}

var egressProxyConfigurationPhaseActionsObjectType = types.ObjectType{AttrTypes: egressProxyConfigurationPhaseActionsAttrTypes}

var egressProxyConfigurationPhaseFields = []struct {
	key  string
	wire string
}{
	{key: "pre_dns", wire: "PreDns"},
	{key: "pre_request", wire: "PreRequest"},
	{key: "post_response", wire: "PostResponse"},
}

type egressProxyConfigurationModel struct {
	Id                           types.String   `tfsdk:"id"`
	Timeouts                     timeouts.Value `tfsdk:"timeouts"`
	EgressProxyConfigurationId   types.String   `tfsdk:"egress_proxy_configuration_id"`
	EgressProxyConfigurationName types.String   `tfsdk:"egress_proxy_configuration_name"`
	Description                  types.String   `tfsdk:"description"`
	DefaultRulePhaseActions      types.Object   `tfsdk:"default_rule_phase_actions"`
	EgressProxyRuleGroups        types.Set      `tfsdk:"egress_proxy_rule_groups"`
	ResourceGroupId              types.String   `tfsdk:"resource_group_id"`
	Tags                         types.Map      `tfsdk:"tags"`
	Status                       types.String   `tfsdk:"status"`
	CreateTime                   types.String   `tfsdk:"create_time"`
	RegionId                     types.String   `tfsdk:"region_id"`
}

func (r *egressProxyConfigurationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = egressProxyConfigurationTypeName
}

func (r *egressProxyConfigurationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an Egress Proxy Configuration resource for the EPG product.",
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
				Description: "The ID of the resource. It equals the `egress_proxy_configuration_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_configuration_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the egress proxy configuration.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_configuration_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the egress proxy configuration. It is 2 to 128 characters long, must start with an ASCII letter or a Chinese character, and may contain ASCII letters, Chinese characters, digits, periods (.), underscores (_) and hyphens (-).",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the egress proxy configuration. A non-empty value is 2 to 256 characters long and may contain Chinese characters, ASCII letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_). Removing the argument sends an empty string to clear the description.",
			},
			"default_rule_phase_actions": schema.ObjectAttribute{
				Optional:       true,
				Computed:       true,
				AttributeTypes: egressProxyConfigurationPhaseActionsAttrTypes,
				Description:    "The default action executed by each rule phase when traffic matches no rule. Every phase accepts `Allow` and `Deny`; service support for `PostResponse=Deny` depends on the deployed service version. On create, an omitted or null phase uses the service default `Allow`. On update, omitting the whole object or setting a phase to null preserves its latest remote value. A partial update reads all current values and sends the complete object once.",
				PlanModifiers: []planmodifier.Object{
					objectplanmodifier.UseStateForUnknown(),
				},
			},
			"egress_proxy_rule_groups": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: egressProxyConfigurationRuleGroupObjectType,
				Description: "The rule groups referenced by the configuration, each with an `egress_proxy_rule_group_id` and a `priority` between 1 and 1000 (a smaller value means a higher priority). At most 10 rule groups are supported and priorities must be unique within the configuration. Priority changes on retained groups are updated in place. Removing the argument preserves current attachments; setting it to `[]` detaches all current rule groups.",
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The ID of the resource group. It must not be an empty string. When omitted on create, the service assigns the default resource group; removing the argument keeps the current resource group. Changing it moves the configuration to the target resource group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": schema.MapAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "A map of tags assigned to the configuration. Tag keys can contain at most 128 characters, cannot start with aliyun or acs:, and cannot contain http:// or https://. Tag values can contain at most 256 characters and cannot contain http:// or https://. Updating the map adds, changes or removes tags through the EPG tag APIs.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The status of the configuration. Valid values are `Provisioning`, `Available` and `Configuring`.",
			},
			"create_time": schema.StringAttribute{
				Computed:    true,
				Description: "The time the configuration was created, in UTC.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *egressProxyConfigurationResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config egressProxyConfigurationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateEgressProxyConfigurationPhaseActions(&config, &resp.Diagnostics)
	validateEgressProxyConfigurationDescription(&config, &resp.Diagnostics)
	validateEgressProxyConfigurationResourceGroupId(&config, &resp.Diagnostics)
	validateEgressProxyConfigurationRuleGroupsConfig(ctx, &config, &resp.Diagnostics)
	validateEgressProxyConfigurationName(&config, &resp.Diagnostics, true)
	validateEgressProxyConfigurationTags(&config, &resp.Diagnostics, true)
}

func validateEgressProxyConfigurationResourceGroupId(config *egressProxyConfigurationModel, diags *diag.Diagnostics) {
	resourceGroupId := config.ResourceGroupId
	if resourceGroupId.IsNull() || resourceGroupId.IsUnknown() {
		return
	}
	if resourceGroupId.ValueString() == "" {
		diags.AddAttributeError(path.Root("resource_group_id"), "Invalid resource_group_id", "resource_group_id must not be an empty string; omit the argument to retain the current resource group.")
	}
}

func validateEgressProxyConfigurationName(config *egressProxyConfigurationModel, diags *diag.Diagnostics, deferUnknown bool) {
	name := config.EgressProxyConfigurationName
	attributePath := path.Root("egress_proxy_configuration_name")
	if name.IsNull() {
		if !deferUnknown {
			diags.AddAttributeError(attributePath, "Invalid egress_proxy_configuration_name", "egress_proxy_configuration_name must be known before Create or Update.")
		}
		return
	}
	if name.IsUnknown() {
		if !deferUnknown {
			diags.AddAttributeError(attributePath, "Invalid egress_proxy_configuration_name", "egress_proxy_configuration_name must be known before Create or Update.")
		}
		return
	}
	value := name.ValueString()
	if length := utf8.RuneCountInString(value); length < 2 || length > 128 {
		diags.AddAttributeError(attributePath, "Invalid egress_proxy_configuration_name", "egress_proxy_configuration_name must contain 2 to 128 characters.")
		return
	}
	for index, character := range []rune(value) {
		valid := isEpgASCIILetterOrHan(character)
		if index > 0 {
			valid = valid || character >= '0' && character <= '9' || character == '.' || character == '_' || character == '-'
		}
		if !valid {
			diags.AddAttributeError(attributePath, "Invalid egress_proxy_configuration_name", "egress_proxy_configuration_name must start with an ASCII letter or Chinese character and contain only ASCII letters, Chinese characters, digits, periods (.), underscores (_) and hyphens (-).")
			return
		}
	}
}

func isEpgASCIILetterOrHan(character rune) bool {
	return character >= 'A' && character <= 'Z' || character >= 'a' && character <= 'z' || unicode.Is(unicode.Han, character)
}

func validateEgressProxyConfigurationTags(config *egressProxyConfigurationModel, diags *diag.Diagnostics, deferUnknown bool) {
	tags := config.Tags
	if tags.IsNull() {
		return
	}
	if tags.IsUnknown() {
		return
	}
	for key, element := range tags.Elements() {
		attributePath := path.Root("tags").AtMapKey(key)
		lowerKey := strings.ToLower(key)
		if key == "" {
			diags.AddAttributeError(attributePath, "Invalid tag key", "Tag keys must not be empty.")
		}
		if utf8.RuneCountInString(key) > 128 {
			diags.AddAttributeError(attributePath, "Invalid tag key", "Tag keys must contain at most 128 characters.")
		}
		if strings.HasPrefix(lowerKey, "aliyun") || strings.HasPrefix(lowerKey, "acs:") {
			diags.AddAttributeError(attributePath, "Invalid tag key", "Tag keys must not start with aliyun or acs:.")
		}
		if strings.Contains(lowerKey, "http://") || strings.Contains(lowerKey, "https://") {
			diags.AddAttributeError(attributePath, "Invalid tag key", "Tag keys must not contain http:// or https://.")
		}
		value := element.(types.String)
		if value.IsNull() {
			diags.AddAttributeError(attributePath, "Invalid tag value", "Tag values must not be null.")
			continue
		}
		if value.IsUnknown() {
			if !deferUnknown {
				diags.AddAttributeError(attributePath, "Invalid tag value", "Tag values must be known before Create or Update.")
			}
			continue
		}
		text := value.ValueString()
		if utf8.RuneCountInString(text) > 256 {
			diags.AddAttributeError(attributePath, "Invalid tag value", "Tag values must contain at most 256 characters.")
		}
		lowerValue := strings.ToLower(text)
		if strings.Contains(lowerValue, "http://") || strings.Contains(lowerValue, "https://") {
			diags.AddAttributeError(attributePath, "Invalid tag value", "Tag values must not contain http:// or https://.")
		}
	}
}

func validateEgressProxyConfigurationPhaseActions(config *egressProxyConfigurationModel, diags *diag.Diagnostics) {
	if config.DefaultRulePhaseActions.IsNull() || config.DefaultRulePhaseActions.IsUnknown() {
		return
	}
	for key, value := range config.DefaultRulePhaseActions.Attributes() {
		if value == nil || value.IsNull() || value.IsUnknown() {
			continue
		}
		text, ok := value.(types.String)
		if !ok || text.IsUnknown() {
			continue
		}
		attributePath := path.Root("default_rule_phase_actions").AtMapKey(key)
		switch text.ValueString() {
		case "Allow", "Deny":
		default:
			diags.AddAttributeError(attributePath, "Invalid default_rule_phase_actions value", fmt.Sprintf("%s must be `Allow` or `Deny`, got %q.", key, text.ValueString()))
		}
	}
}

func validateEgressProxyConfigurationDescription(config *egressProxyConfigurationModel, diags *diag.Diagnostics) {
	if config.Description.IsNull() || config.Description.IsUnknown() {
		return
	}
	value := config.Description.ValueString()
	if value == "" {
		return
	}
	attributePath := path.Root("description")
	if length := utf8.RuneCountInString(value); length < 2 || length > 256 {
		diags.AddAttributeError(attributePath, "Invalid description", "description must be empty when clearing it or contain 2 to 256 characters.")
		return
	}
	for _, character := range value {
		if !isEpgASCIILetterOrHan(character) && (character < '0' || character > '9') && character != '-' && character != '/' && character != '.' && character != '_' {
			diags.AddAttributeError(attributePath, "Invalid description", "description may contain only Chinese characters, ASCII letters, digits, hyphens (-), forward slashes (/), periods (.) and underscores (_).")
			return
		}
	}
}

func validateEgressProxyConfigurationRuleGroupsConfig(ctx context.Context, config *egressProxyConfigurationModel, diags *diag.Diagnostics) {
	if config.EgressProxyRuleGroups.IsNull() || config.EgressProxyRuleGroups.IsUnknown() {
		return
	}
	elements := config.EgressProxyRuleGroups.Elements()
	attributePath := path.Root("egress_proxy_rule_groups")
	if len(elements) > configurationMaxRuleGroups {
		diags.AddAttributeError(attributePath, "Invalid egress_proxy_rule_groups", fmt.Sprintf("egress_proxy_rule_groups supports at most %d entries, got %d.", configurationMaxRuleGroups, len(elements)))
		return
	}
	seen := make(map[string]struct{}, len(elements))
	seenPriorities := make(map[int64]string, len(elements))
	for i, element := range elements {
		object, ok := element.(types.Object)
		if !ok || object.IsNull() || object.IsUnknown() {
			continue
		}
		attributes := object.Attributes()
		idValue, idOk := attributes["egress_proxy_rule_group_id"]
		if idOk && idValue != nil && !idValue.IsNull() && !idValue.IsUnknown() {
			if idString, ok := idValue.(types.String); ok && idString.ValueString() != "" {
				if _, duplicate := seen[idString.ValueString()]; duplicate {
					diags.AddAttributeError(attributePath.AtListIndex(i), "Duplicate egress_proxy_rule_groups entry", fmt.Sprintf("egress_proxy_rule_groups contains duplicate egress_proxy_rule_group_id %q.", idString.ValueString()))
				}
				seen[idString.ValueString()] = struct{}{}
			} else {
				diags.AddAttributeError(attributePath.AtListIndex(i), "Invalid egress_proxy_rule_groups entry", "egress_proxy_rule_group_id must be a non-empty string.")
			}
		}
		priorityValue, priorityOk := attributes["priority"]
		if priorityOk && priorityValue != nil && priorityValue.IsUnknown() {
			continue
		}
		if priorityOk && priorityValue != nil && !priorityValue.IsNull() && !priorityValue.IsUnknown() {
			if priorityInt, ok := priorityValue.(types.Int64); ok {
				if priorityInt.ValueInt64() < 1 || priorityInt.ValueInt64() > 1000 {
					diags.AddAttributeError(attributePath.AtListIndex(i), "Invalid egress_proxy_rule_groups entry", fmt.Sprintf("priority must be between 1 and 1000, got %d.", priorityInt.ValueInt64()))
				} else if previous, duplicate := seenPriorities[priorityInt.ValueInt64()]; duplicate {
					diags.AddAttributeError(attributePath.AtListIndex(i), "Duplicate egress_proxy_rule_groups priority", fmt.Sprintf("priority %d is already used by egress_proxy_rule_group_id %q; priorities must be unique within the configuration.", priorityInt.ValueInt64(), previous))
				} else {
					idText := ""
					if idOk && idValue != nil && !idValue.IsNull() && !idValue.IsUnknown() {
						if idString, ok := idValue.(types.String); ok {
							idText = idString.ValueString()
						}
					}
					seenPriorities[priorityInt.ValueInt64()] = idText
				}
			}
		} else {
			diags.AddAttributeError(attributePath.AtListIndex(i), "Invalid egress_proxy_rule_groups entry", "priority must be a known integer between 1 and 1000.")
		}
	}
}

func (r *egressProxyConfigurationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan egressProxyConfigurationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateEgressProxyConfigurationName(&plan, &resp.Diagnostics, false)
	validateEgressProxyConfigurationDescription(&plan, &resp.Diagnostics)
	validateEgressProxyConfigurationResourceGroupId(&plan, &resp.Diagnostics)
	validateEgressProxyConfigurationTags(&plan, &resp.Diagnostics, false)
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

	desiredTags := make(map[string]string)
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &desiredTags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
	createTagEntries := tagEntries(desiredTags)
	tagsInCreate := make(map[string]string)
	if len(createTagEntries) > tagBatchSize {
		createTagEntries = createTagEntries[:tagBatchSize]
	}
	for _, entry := range createTagEntries {
		key, _ := entry["Key"].(string)
		value, _ := entry["Value"].(string)
		tagsInCreate[key] = value
	}

	request := map[string]interface{}{
		"EgressProxyConfigurationName": plan.EgressProxyConfigurationName.ValueString(),
		"ClientToken":                  helper.BuildClientToken("CreateEgressProxyConfiguration"),
	}
	if len(createTagEntries) > 0 {
		request["Tag"] = createTagEntries
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		request["Description"] = plan.Description.ValueString()
	}
	if !plan.DefaultRulePhaseActions.IsNull() && !plan.DefaultRulePhaseActions.IsUnknown() {
		if actions := egressProxyConfigurationPhaseActionsRequest(&plan); len(actions) > 0 {
			request["DefaultRulePhaseActions"] = actions
		}
	}
	if !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		request["ResourceGroupId"] = plan.ResourceGroupId.ValueString()
	}

	var plannedGroups []map[string]interface{}
	if !plan.EgressProxyRuleGroups.IsNull() && !plan.EgressProxyRuleGroups.IsUnknown() && len(plan.EgressProxyRuleGroups.Elements()) > 0 {
		groups, err := egressProxyConfigurationRuleGroupsRequest(opCtx, &plan)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("egress_proxy_rule_groups"), fmt.Sprintf("Creating %s: reading egress_proxy_rule_groups", egressProxyConfigurationTypeName), err.Error())
			return
		}
		plannedGroups = groups
	}

	response, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "CreateEgressProxyConfiguration", request, true)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateEgressProxyConfiguration", egressProxyConfigurationTypeName),
			egressProxyConfigurationCreateError(err, plan.EgressProxyConfigurationName.ValueString()).Error(),
		)
		return
	}

	id, _ := response["EgressProxyConfigurationId"].(string)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateEgressProxyConfiguration returned no usable EgressProxyConfigurationId", egressProxyConfigurationTypeName),
			egressProxyConfigurationCreateAmbiguousError(fmt.Errorf("the successful response did not carry EgressProxyConfigurationId: %v", response), plan.EgressProxyConfigurationName.ValueString()).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(opCtx, path.Root("egress_proxy_configuration_id"), types.StringValue(id))...)

	if err := egressProxyConfigurationWaitAvailable(opCtx, r.Meta(), id, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for status Available", egressProxyConfigurationTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}

	// CreateEgressProxyConfiguration does not accept rule groups; attach the
	// configured rule groups through the attach API once the configuration is
	// available so the create request reflects every configured argument.
	if len(plannedGroups) > 0 {
		attachRequest := map[string]interface{}{
			"EgressProxyConfigurationId": id,
			"EgressProxyRuleGroups":      plannedGroups,
			"ClientToken":                helper.BuildClientToken("AttachEgressProxyRuleGroupsToConfiguration"),
		}
		if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "AttachEgressProxyRuleGroupsToConfiguration", attachRequest, true, configurationAttachTransientCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: attaching egress_proxy_rule_groups", egressProxyConfigurationTypeName),
				err.Error(),
			)
			return
		}
		if err := egressProxyConfigurationWaitAvailable(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: waiting for status Available after attaching rule groups", egressProxyConfigurationTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			return
		}
	}

	if len(desiredTags) > len(tagsInCreate) {
		if err := updateTags(opCtx, r.Meta(), egressProxyConfigurationTypeName, configurationResourceType, id, tagsInCreate, desiredTags); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: writing tags", egressProxyConfigurationTypeName),
				err.Error(),
			)
			return
		}
	}

	object, err := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create", egressProxyConfigurationTypeName),
			err.Error(),
		)
		return
	}
	state, stateDiags := egressProxyConfigurationStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, state)...)
}

func egressProxyConfigurationCreateErrorIs(err error, target error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, target) {
		return true
	}
	if complexErr, ok := err.(*errs.ComplexError); ok && complexErr.Cause != nil && complexErr.Cause != err {
		return egressProxyConfigurationCreateErrorIs(complexErr.Cause, target)
	}
	return false
}

func egressProxyConfigurationCreateErrorHasURLCause(err error) bool {
	if err == nil {
		return false
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	if complexErr, ok := err.(*errs.ComplexError); ok && complexErr.Cause != nil && complexErr.Cause != err {
		return egressProxyConfigurationCreateErrorHasURLCause(complexErr.Cause)
	}
	return false
}

func egressProxyConfigurationCreateOutcomeUnknown(err error) bool {
	if err == nil || egressProxyConfigurationCreateErrorIs(err, tfclient.ErrRpcRequestNotSent) || egressProxyConfigurationCreateErrorIs(err, tfclient.ErrRpcRejectedResponse) {
		return false
	}
	if egressProxyConfigurationCreateErrorIs(err, errRequestOutcomeUnknown) || egressProxyConfigurationCreateErrorIs(err, tfclient.ErrUnreadableResponse) || egressProxyConfigurationCreateErrorIs(err, context.Canceled) || egressProxyConfigurationCreateErrorIs(err, context.DeadlineExceeded) || egressProxyConfigurationCreateErrorHasURLCause(err) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	default:
		return false
	}
}

// The API cannot look up a ClientToken and names are not contractual unique keys, so an unknown create is never adopted by name.
func egressProxyConfigurationCreateAmbiguousError(err error, name string) error {
	return errs.WrapErrorf(err, "CreateEgressProxyConfiguration ended ambiguously: configuration %q may have been created. Verify it in EPG and, if this apply created it, import it with `terraform import alicloud_epg_egress_proxy_configuration.<name> <configuration_id>` before retrying; the provider does not adopt a configuration by name.", name)
}

func egressProxyConfigurationCreateError(err error, name string) error {
	if egressProxyConfigurationCreateErrorIs(err, tfclient.ErrRpcRequestNotSent) {
		return errs.WrapErrorf(err, "CreateEgressProxyConfiguration was not sent, so no configuration was created for %q.", name)
	}
	if egressProxyConfigurationCreateErrorIs(err, tfclient.ErrRpcRejectedResponse) {
		return errs.WrapErrorf(err, "CreateEgressProxyConfiguration was explicitly rejected for %q; no existing configuration was adopted.", name)
	}
	if egressProxyConfigurationCreateOutcomeUnknown(err) {
		return egressProxyConfigurationCreateAmbiguousError(err, name)
	}
	return err
}

func egressProxyConfigurationWaitAvailable(ctx context.Context, client *tfclient.AliyunClient, id string, deadline time.Time) error {
	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Configuring", "Attaching", "Detaching"},
		[]string{"Available"},
		time.Until(deadline),
		3*time.Second,
		stateRefreshFunc(ctx, client, egressProxyConfigurationTypeName, id, describeEgressProxyConfiguration),
	)
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func (r *egressProxyConfigurationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state egressProxyConfigurationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
		id = state.EgressProxyConfigurationId.ValueString()
	}
	if id == "" {
		return
	}

	object, err := describeEgressProxyConfiguration(ctx, r.Meta(), egressProxyConfigurationTypeName, id)
	if err != nil {
		if errs.IsProviderNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEgressProxyConfigurationAttribute", egressProxyConfigurationTypeName),
			err.Error(),
		)
		return
	}

	next, stateDiags := egressProxyConfigurationStateFromObject(ctx, object, &state, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

func (r *egressProxyConfigurationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state egressProxyConfigurationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateEgressProxyConfigurationName(&plan, &resp.Diagnostics, false)
	validateEgressProxyConfigurationDescription(&plan, &resp.Diagnostics)
	validateEgressProxyConfigurationResourceGroupId(&plan, &resp.Diagnostics)
	validateEgressProxyConfigurationTags(&plan, &resp.Diagnostics, false)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", egressProxyConfigurationTypeName),
			"The ID of the configuration is empty.",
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

	newGroups, err := egressProxyConfigurationRuleGroupMap(opCtx, plan.EgressProxyRuleGroups)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("egress_proxy_rule_groups"), fmt.Sprintf("Updating %s: reading egress_proxy_rule_groups", egressProxyConfigurationTypeName), err.Error())
		return
	}
	phaseChanges := egressProxyConfigurationChangedPhaseActions(&plan, &state)
	ruleGroupsRequested := !plan.EgressProxyRuleGroups.IsNull() && !plan.EgressProxyRuleGroups.IsUnknown() && !plan.EgressProxyRuleGroups.Equal(state.EgressProxyRuleGroups)

	var currentObject map[string]interface{}
	toDetach := make([]string, 0)
	toAttach := make([]map[string]interface{}, 0)
	priorityUpdates := make([]map[string]interface{}, 0)
	if len(phaseChanges) > 0 || ruleGroupsRequested {
		currentObject, err = describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationTypeName, id)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading the latest configuration before update", egressProxyConfigurationTypeName),
				err.Error(),
			)
			return
		}
	}
	if ruleGroupsRequested {
		currentState, currentDiags := egressProxyConfigurationStateFromObject(opCtx, currentObject, &state, id, r.Meta().RegionId)
		resp.Diagnostics.Append(currentDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		currentGroups, err := egressProxyConfigurationRuleGroupMap(opCtx, currentState.EgressProxyRuleGroups)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("egress_proxy_rule_groups"), fmt.Sprintf("Updating %s: reading current remote rule groups", egressProxyConfigurationTypeName), err.Error())
			return
		}
		for groupId := range currentGroups {
			if _, ok := newGroups[groupId]; !ok {
				toDetach = append(toDetach, groupId)
			}
		}
		for groupId, newPriority := range newGroups {
			currentPriority, ok := currentGroups[groupId]
			if !ok {
				toAttach = append(toAttach, map[string]interface{}{
					"EgressProxyRuleGroupId": groupId,
					"Priority":               newPriority,
				})
				continue
			}
			if currentPriority != newPriority {
				priorityUpdates = append(priorityUpdates, map[string]interface{}{
					"EgressProxyRuleGroupId": groupId,
					"Priority":               newPriority,
				})
			}
		}
		if projectedCount := len(currentGroups) - len(toDetach) + len(toAttach); projectedCount > configurationMaxRuleGroups {
			resp.Diagnostics.AddAttributeError(path.Root("egress_proxy_rule_groups"), fmt.Sprintf("Updating %s: validating rule group quota", egressProxyConfigurationTypeName), fmt.Sprintf("the existing bindings plus additions would produce %d rule groups; at most %d are supported and the quota cannot be increased", projectedCount, configurationMaxRuleGroups))
			return
		}
	}
	sort.Strings(toDetach)
	sort.Slice(toAttach, func(i, j int) bool {
		return toAttach[i]["EgressProxyRuleGroupId"].(string) < toAttach[j]["EgressProxyRuleGroupId"].(string)
	})
	sort.Slice(priorityUpdates, func(i, j int) bool {
		return priorityUpdates[i]["EgressProxyRuleGroupId"].(string) < priorityUpdates[j]["EgressProxyRuleGroupId"].(string)
	})

	readBackAfterFailure := func() {
		// The write context may already be expired; recovery read-back gets one bounded request budget.
		readCtx, cancel := withRequestTimeout(context.WithoutCancel(opCtx))
		defer cancel()
		object, readErr := describeEgressProxyConfiguration(readCtx, r.Meta(), egressProxyConfigurationTypeName, id)
		if readErr != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after the failed update", egressProxyConfigurationTypeName), readErr.Error())
			return
		}
		next, stateDiags := egressProxyConfigurationStateFromObject(readCtx, object, &plan, id, r.Meta().RegionId)
		resp.Diagnostics.Append(stateDiags...)
		if !stateDiags.HasError() {
			resp.Diagnostics.Append(resp.State.Set(readCtx, next)...)
		}
	}

	var phaseActionsUpdate map[string]interface{}
	if len(phaseChanges) > 0 {
		actions, err := egressProxyConfigurationUpdatePhaseActionsRequest(currentObject, phaseChanges)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("default_rule_phase_actions"), fmt.Sprintf("Updating %s: preserving current phase actions", egressProxyConfigurationTypeName), err.Error())
			return
		}
		phaseActionsUpdate = actions
	}

	for start := 0; start < len(toDetach); start += listBatchSize {
		end := start + listBatchSize
		if end > len(toDetach) {
			end = len(toDetach)
		}
		detachRequest := map[string]interface{}{
			"EgressProxyConfigurationId": id,
			"EgressProxyRuleGroupIds":    toDetach[start:end],
			"ClientToken":                helper.BuildClientToken("DetachEgressProxyRuleGroupsFromConfiguration"),
		}
		if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "DetachEgressProxyRuleGroupsFromConfiguration", detachRequest, true, configurationTransientCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: detaching egress_proxy_rule_groups", egressProxyConfigurationTypeName),
				err.Error(),
			)
			readBackAfterFailure()
			return
		}
		if err := egressProxyConfigurationWaitAvailable(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for status Available after detaching rule groups", egressProxyConfigurationTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			readBackAfterFailure()
			return
		}
	}

	attributesChanged := !plan.EgressProxyConfigurationName.Equal(state.EgressProxyConfigurationName) ||
		!plan.Description.Equal(state.Description) ||
		len(phaseChanges) > 0 || len(priorityUpdates) > 0
	if attributesChanged {
		request := map[string]interface{}{
			"EgressProxyConfigurationId": id,
			"ClientToken":                helper.BuildClientToken("UpdateEgressProxyConfigurationAttribute"),
		}
		if !plan.EgressProxyConfigurationName.Equal(state.EgressProxyConfigurationName) {
			request["EgressProxyConfigurationName"] = plan.EgressProxyConfigurationName.ValueString()
		}
		if !plan.Description.Equal(state.Description) {
			if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
				request["Description"] = plan.Description.ValueString()
			} else if !state.Description.IsNull() && state.Description.ValueString() != "" {
				request["Description"] = ""
			}
		}
		if len(phaseChanges) > 0 {
			request["DefaultRulePhaseActions"] = phaseActionsUpdate
		}
		if len(priorityUpdates) > 0 {
			request["EgressProxyRuleGroups"] = priorityUpdates
		}
		if len(request) > 2 {
			if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "UpdateEgressProxyConfigurationAttribute", request, true, configurationTransientCodes...); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: calling UpdateEgressProxyConfigurationAttribute", egressProxyConfigurationTypeName),
					err.Error(),
				)
				readBackAfterFailure()
				return
			}

			stateConf := helper.BuildStateConf(
				[]string{"Provisioning", "Configuring", "Attaching", "Detaching"},
				[]string{"Available"},
				time.Until(deadline),
				3*time.Second,
				stateRefreshFunc(opCtx, r.Meta(), egressProxyConfigurationTypeName, id, describeEgressProxyConfiguration),
			)
			if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: waiting for status Available", egressProxyConfigurationTypeName),
					errs.WrapErrorf(err, errs.IdMsg, id).Error(),
				)
				readBackAfterFailure()
				return
			}
		}
	}

	if !plan.ResourceGroupId.Equal(state.ResourceGroupId) && !plan.ResourceGroupId.IsNull() && !plan.ResourceGroupId.IsUnknown() {
		moveRequest := map[string]interface{}{
			"ResourceType":       configurationResourceType,
			"ResourceId":         id,
			"NewResourceGroupId": plan.ResourceGroupId.ValueString(),
			"ClientToken":        helper.BuildClientToken("MoveResourceGroup"),
		}
		if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "MoveResourceGroup", moveRequest, true, configurationTransientCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling MoveResourceGroup", egressProxyConfigurationTypeName),
				err.Error(),
			)
			readBackAfterFailure()
			return
		}
	}

	for start := 0; start < len(toAttach); start += listBatchSize {
		end := start + listBatchSize
		if end > len(toAttach) {
			end = len(toAttach)
		}
		attachRequest := map[string]interface{}{
			"EgressProxyConfigurationId": id,
			"EgressProxyRuleGroups":      toAttach[start:end],
			"ClientToken":                helper.BuildClientToken("AttachEgressProxyRuleGroupsToConfiguration"),
		}
		if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "AttachEgressProxyRuleGroupsToConfiguration", attachRequest, true, configurationAttachTransientCodes...); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: attaching egress_proxy_rule_groups", egressProxyConfigurationTypeName),
				err.Error(),
			)
			readBackAfterFailure()
			return
		}
		if err := egressProxyConfigurationWaitAvailable(opCtx, r.Meta(), id, deadline); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: waiting for status Available after attaching rule groups", egressProxyConfigurationTypeName),
				errs.WrapErrorf(err, errs.IdMsg, id).Error(),
			)
			readBackAfterFailure()
			return
		}
	}
	oldTags := make(map[string]string)
	if !state.Tags.IsNull() && !state.Tags.IsUnknown() {
		resp.Diagnostics.Append(state.Tags.ElementsAs(opCtx, &oldTags, false)...)
	}
	newTags := make(map[string]string)
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(opCtx, &newTags, false)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if err := updateTags(opCtx, r.Meta(), egressProxyConfigurationTypeName, configurationResourceType, id, oldTags, newTags); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: writing tags", egressProxyConfigurationTypeName),
			err.Error(),
		)
		readBackAfterFailure()
		return
	}

	object, err := describeEgressProxyConfiguration(opCtx, r.Meta(), egressProxyConfigurationTypeName, id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update", egressProxyConfigurationTypeName),
			err.Error(),
		)
		return
	}
	next, stateDiags := egressProxyConfigurationStateFromObject(opCtx, object, &plan, id, r.Meta().RegionId)
	resp.Diagnostics.Append(stateDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if ruleGroupsRequested {
		actualGroups, err := egressProxyConfigurationRuleGroupMap(opCtx, next.EgressProxyRuleGroups)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("egress_proxy_rule_groups"), fmt.Sprintf("Updating %s: verifying the read-back rule groups", egressProxyConfigurationTypeName), err.Error())
			return
		}
		matches := len(actualGroups) == len(newGroups)
		if matches {
			for groupId, priority := range newGroups {
				if actualPriority, ok := actualGroups[groupId]; !ok || actualPriority != priority {
					matches = false
					break
				}
			}
		}
		if !matches {
			resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: verifying the read-back rule groups", egressProxyConfigurationTypeName),
				fmt.Sprintf("the full rule group ID/priority mapping after Available does not match the plan: got %v, want %v", actualGroups, newGroups),
			)
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(opCtx, next)...)
}

func (r *egressProxyConfigurationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state egressProxyConfigurationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := state.Id.ValueString()
	if id == "" {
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

	request := map[string]interface{}{
		"EgressProxyConfigurationId": id,
		"ClientToken":                helper.BuildClientToken("DeleteEgressProxyConfiguration"),
	}
	if _, err := rpcPost(opCtx, r.Meta(), egressProxyConfigurationTypeName, "DeleteEgressProxyConfiguration", request, true, configurationTransientCodes...); err != nil {
		if !errs.IsProviderNotFound(err) && !isExactErrorCode(err, configurationNotFoundCode) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: calling DeleteEgressProxyConfiguration", egressProxyConfigurationTypeName),
				err.Error(),
			)
			return
		}
	}

	stateConf := helper.BuildStateConf(
		[]string{"Provisioning", "Available", "Configuring", "Attaching", "Detaching"},
		[]string{},
		time.Until(deadline),
		3*time.Second,
		stateRefreshFunc(opCtx, r.Meta(), egressProxyConfigurationTypeName, id, describeEgressProxyConfiguration),
	)
	if _, err := stateConf.WaitForStateContext(opCtx); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the configuration to be deleted", egressProxyConfigurationTypeName),
			errs.WrapErrorf(err, errs.IdMsg, id).Error(),
		)
		return
	}
}

const egressProxyConfigurationImportedPhasesKey = "imported_default_rule_phase_actions"

func (r *egressProxyConfigurationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("egress_proxy_configuration_id"), types.StringValue(req.ID))...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, egressProxyConfigurationImportedPhasesKey, []byte(`["post_response","pre_dns","pre_request"]`))...)
}

func (r *egressProxyConfigurationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var config, state, plan egressProxyConfigurationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Tags.IsNull() {
		if egressProxyConfigurationEmptyTags(state.Tags) {
			if !plan.Tags.Equal(state.Tags) {
				resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("tags"), state.Tags)...)
			}
		} else {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("tags"), types.MapValueMust(types.StringType, map[string]attr.Value{}))...)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	preserveStatus := func() {
		var currentPlan egressProxyConfigurationModel
		resp.Diagnostics.Append(resp.Plan.Get(ctx, &currentPlan)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if currentPlan.Status.IsUnknown() && !state.Status.IsNull() && !state.Status.IsUnknown() && egressProxyConfigurationEqualExceptStatus(&currentPlan, &state) {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("status"), state.Status)...)
		}
	}
	preserveStatus()
	if resp.Diagnostics.HasError() {
		return
	}

	raw, privateDiags := req.Private.GetKey(ctx, egressProxyConfigurationImportedPhasesKey)
	resp.Diagnostics.Append(privateDiags...)
	if resp.Diagnostics.HasError() || len(raw) == 0 {
		return
	}
	var importedPhases []string
	if err := json.Unmarshal(raw, &importedPhases); err != nil {
		resp.Diagnostics.AddError("Reading imported default_rule_phase_actions metadata", err.Error())
		return
	}
	if config.DefaultRulePhaseActions.IsUnknown() {
		preserveStatus()
		return
	}
	if config.DefaultRulePhaseActions.IsNull() {
		if !state.DefaultRulePhaseActions.IsNull() && !state.DefaultRulePhaseActions.IsUnknown() && plan.DefaultRulePhaseActions.IsNull() {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("default_rule_phase_actions"), state.DefaultRulePhaseActions)...)
		}
		preserveStatus()
		return
	}
	if state.DefaultRulePhaseActions.IsNull() || state.DefaultRulePhaseActions.IsUnknown() || plan.DefaultRulePhaseActions.IsNull() || plan.DefaultRulePhaseActions.IsUnknown() {
		preserveStatus()
		return
	}

	configAttributes := config.DefaultRulePhaseActions.Attributes()
	stateAttributes := state.DefaultRulePhaseActions.Attributes()
	planAttributes := plan.DefaultRulePhaseActions.Attributes()
	remaining := make([]string, 0, len(importedPhases))
	hasExplicitPhaseChange := len(egressProxyConfigurationChangedPhaseActions(&config, &state)) > 0
	for _, phase := range importedPhases {
		configValue, ok := configAttributes[phase]
		if !ok || configValue == nil || configValue.IsUnknown() {
			remaining = append(remaining, phase)
			continue
		}
		if !configValue.IsNull() {
			continue
		}
		if hasExplicitPhaseChange {
			planAttributes[phase] = configValue
		} else if stateValue, ok := stateAttributes[phase]; ok && stateValue != nil {
			// An unchanged import uses prior remote values to remain empty and valid.
			planAttributes[phase] = stateValue
		}
		remaining = append(remaining, phase)
	}
	actions, actionDiags := types.ObjectValue(egressProxyConfigurationPhaseActionsObjectType.AttrTypes, planAttributes)
	resp.Diagnostics.Append(actionDiags...)
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("default_rule_phase_actions"), actions)...)
	if resp.Diagnostics.HasError() {
		return
	}
	preserveStatus()
	encoded, err := json.Marshal(remaining)
	if err != nil {
		resp.Diagnostics.AddError("Writing imported default_rule_phase_actions metadata", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, egressProxyConfigurationImportedPhasesKey, encoded)...)
}

func egressProxyConfigurationEqualExceptStatus(plan, state *egressProxyConfigurationModel) bool {
	return plan.Id.Equal(state.Id) &&
		plan.EgressProxyConfigurationId.Equal(state.EgressProxyConfigurationId) &&
		plan.EgressProxyConfigurationName.Equal(state.EgressProxyConfigurationName) &&
		plan.Description.Equal(state.Description) &&
		plan.DefaultRulePhaseActions.Equal(state.DefaultRulePhaseActions) &&
		plan.EgressProxyRuleGroups.Equal(state.EgressProxyRuleGroups) &&
		plan.ResourceGroupId.Equal(state.ResourceGroupId) &&
		plan.Tags.Equal(state.Tags) &&
		plan.CreateTime.Equal(state.CreateTime) &&
		plan.RegionId.Equal(state.RegionId) &&
		plan.Timeouts.Equal(state.Timeouts)
}

func egressProxyConfigurationEmptyTags(value types.Map) bool {
	return value.IsNull() || (!value.IsUnknown() && len(value.Elements()) == 0)
}

const epgPhaseActionDefault = "Allow"

func attrStringValue(value attr.Value) string {
	if value == nil || value.IsNull() || value.IsUnknown() {
		return ""
	}
	if s, ok := value.(types.String); ok {
		return s.ValueString()
	}
	return ""
}

func egressProxyConfigurationPhaseActionsRequest(plan *egressProxyConfigurationModel) map[string]interface{} {
	result := make(map[string]interface{})
	attributes := plan.DefaultRulePhaseActions.Attributes()
	for _, phase := range egressProxyConfigurationPhaseFields {
		if value, ok := attributes[phase.key]; ok && value != nil && !value.IsNull() && !value.IsUnknown() {
			if text := attrStringValue(value); text != "" {
				result[phase.wire] = text
			}
		}
	}
	return result
}

func egressProxyConfigurationChangedPhaseActions(plan, state *egressProxyConfigurationModel) map[string]string {
	if plan.DefaultRulePhaseActions.IsNull() || plan.DefaultRulePhaseActions.IsUnknown() {
		return nil
	}
	planAttributes := plan.DefaultRulePhaseActions.Attributes()
	var stateAttributes map[string]attr.Value
	if !state.DefaultRulePhaseActions.IsNull() && !state.DefaultRulePhaseActions.IsUnknown() {
		stateAttributes = state.DefaultRulePhaseActions.Attributes()
	}
	changes := make(map[string]string)
	for _, phase := range egressProxyConfigurationPhaseFields {
		planValue, ok := planAttributes[phase.key]
		if !ok || planValue == nil || planValue.IsNull() || planValue.IsUnknown() {
			continue
		}
		if stateValue, ok := stateAttributes[phase.key]; ok && stateValue != nil && planValue.Equal(stateValue) {
			continue
		}
		changes[phase.wire] = attrStringValue(planValue)
	}
	return changes
}

func egressProxyConfigurationUpdatePhaseActionsRequest(object map[string]interface{}, changes map[string]string) (map[string]interface{}, error) {
	current, ok := object["DefaultRulePhaseActions"].(map[string]interface{})
	if !ok || current == nil {
		return nil, fmt.Errorf("the latest GetEgressProxyConfigurationAttribute response is missing DefaultRulePhaseActions")
	}
	request := make(map[string]interface{}, len(egressProxyConfigurationPhaseFields))
	for _, phase := range egressProxyConfigurationPhaseFields {
		value := objectString(current, phase.wire)
		if value == "" {
			return nil, fmt.Errorf("the latest GetEgressProxyConfigurationAttribute response is missing the preserved %s value", phase.wire)
		}
		if changed, ok := changes[phase.wire]; ok {
			value = changed
		}
		request[phase.wire] = value
	}
	return request, nil
}

func egressProxyConfigurationRuleGroupsRequest(ctx context.Context, plan *egressProxyConfigurationModel) ([]map[string]interface{}, error) {
	var models []egressProxyConfigurationRuleGroupModel
	if diags := plan.EgressProxyRuleGroups.ElementsAs(ctx, &models, true); diags.HasError() {
		return nil, fmt.Errorf("egress_proxy_rule_groups is not a set of objects with egress_proxy_rule_group_id and priority: %s", diags.Errors()[0].Detail())
	}
	if len(models) > configurationMaxRuleGroups {
		return nil, fmt.Errorf("egress_proxy_rule_groups supports at most %d entries, got %d", configurationMaxRuleGroups, len(models))
	}
	result := make([]map[string]interface{}, 0, len(models))
	seen := make(map[string]struct{}, len(models))
	priorities := make(map[int64]struct{}, len(models))
	for i, model := range models {
		if model.EgressProxyRuleGroupId.IsNull() || model.EgressProxyRuleGroupId.IsUnknown() || model.EgressProxyRuleGroupId.ValueString() == "" {
			return nil, fmt.Errorf("egress_proxy_rule_groups[%d].egress_proxy_rule_group_id must be a known non-empty string", i)
		}
		if model.Priority.IsNull() || model.Priority.IsUnknown() || model.Priority.ValueInt64() < 1 || model.Priority.ValueInt64() > 1000 {
			return nil, fmt.Errorf("egress_proxy_rule_groups[%d].priority must be a known integer between 1 and 1000", i)
		}
		groupId := model.EgressProxyRuleGroupId.ValueString()
		if _, duplicate := seen[groupId]; duplicate {
			return nil, fmt.Errorf("egress_proxy_rule_groups contains duplicate egress_proxy_rule_group_id %q", groupId)
		}
		seen[groupId] = struct{}{}
		priority := model.Priority.ValueInt64()
		if _, duplicate := priorities[priority]; duplicate {
			return nil, fmt.Errorf("egress_proxy_rule_groups contains duplicate priority %d; priorities must be unique within the configuration", priority)
		}
		priorities[priority] = struct{}{}
		result = append(result, map[string]interface{}{
			"EgressProxyRuleGroupId": groupId,
			"Priority":               priority,
		})
	}
	return result, nil
}

func egressProxyConfigurationRuleGroupMap(ctx context.Context, set types.Set) (map[string]int64, error) {
	result := make(map[string]int64)
	if set.IsNull() || set.IsUnknown() {
		return result, nil
	}
	var models []egressProxyConfigurationRuleGroupModel
	if diags := set.ElementsAs(ctx, &models, false); diags.HasError() {
		return nil, fmt.Errorf("egress_proxy_rule_groups is not a set of objects with egress_proxy_rule_group_id and priority")
	}
	priorities := make(map[int64]struct{}, len(models))
	for i, model := range models {
		if model.EgressProxyRuleGroupId.IsNull() || model.EgressProxyRuleGroupId.IsUnknown() || model.EgressProxyRuleGroupId.ValueString() == "" {
			return nil, fmt.Errorf("egress_proxy_rule_groups[%d].egress_proxy_rule_group_id must be a known non-empty string", i)
		}
		if model.Priority.IsNull() || model.Priority.IsUnknown() || model.Priority.ValueInt64() < 1 || model.Priority.ValueInt64() > 1000 {
			return nil, fmt.Errorf("egress_proxy_rule_groups[%d].priority must be a known integer between 1 and 1000", i)
		}
		groupId := model.EgressProxyRuleGroupId.ValueString()
		if _, duplicate := result[groupId]; duplicate {
			return nil, fmt.Errorf("egress_proxy_rule_groups contains duplicate egress_proxy_rule_group_id %q", groupId)
		}
		priority := model.Priority.ValueInt64()
		if _, duplicate := priorities[priority]; duplicate {
			return nil, fmt.Errorf("egress_proxy_rule_groups contains duplicate priority %d; priorities must be unique within the configuration", priority)
		}
		priorities[priority] = struct{}{}
		result[groupId] = priority
	}
	if len(result) > configurationMaxRuleGroups {
		return nil, fmt.Errorf("egress_proxy_rule_groups supports at most %d entries, got %d", configurationMaxRuleGroups, len(result))
	}
	return result, nil
}

func egressProxyConfigurationStateFromObject(ctx context.Context, object map[string]interface{}, prior *egressProxyConfigurationModel, id, regionId string) (*egressProxyConfigurationModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	state := *prior
	state.Id = types.StringValue(id)
	state.EgressProxyConfigurationId = types.StringValue(id)
	state.EgressProxyConfigurationName = types.StringValue(objectString(object, "EgressProxyConfigurationName"))
	state.Description = stringState(objectString(object, "Description"), prior.Description)
	state.ResourceGroupId = stringState(objectString(object, "ResourceGroupId"), prior.ResourceGroupId)
	state.Status = types.StringValue(objectString(object, "Status"))
	state.CreateTime = types.StringValue(timeString(object, "CreateTime"))
	state.RegionId = types.StringValue(regionId)

	if raw, ok := object["DefaultRulePhaseActions"].(map[string]interface{}); ok && raw != nil {
		unmanagedPhases := map[string]bool{}
		if !prior.DefaultRulePhaseActions.IsNull() && !prior.DefaultRulePhaseActions.IsUnknown() {
			for key, value := range prior.DefaultRulePhaseActions.Attributes() {
				if value == nil || value.IsNull() {
					unmanagedPhases[key] = true
				}
			}
		}
		phaseValue := func(key, wire string) attr.Value {
			if unmanagedPhases[key] {
				// A null phase in the plan means the default is not managed here;
				// keeping null avoids an inconsistent plan/state pair.
				return types.StringNull()
			}
			return types.StringValue(epgPhaseActionOrDefault(objectString(raw, wire)))
		}
		actions, actionDiags := types.ObjectValue(egressProxyConfigurationPhaseActionsObjectType.AttrTypes, map[string]attr.Value{
			"pre_dns":       phaseValue("pre_dns", "PreDns"),
			"pre_request":   phaseValue("pre_request", "PreRequest"),
			"post_response": phaseValue("post_response", "PostResponse"),
		})
		diags.Append(actionDiags...)
		state.DefaultRulePhaseActions = actions
	} else {
		state.DefaultRulePhaseActions = types.ObjectNull(egressProxyConfigurationPhaseActionsObjectType.AttrTypes)
	}

	groups := make([]egressProxyConfigurationRuleGroupModel, 0)
	if raw, ok := object["RuleGroups"].([]interface{}); ok {
		for _, item := range raw {
			group, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			groups = append(groups, egressProxyConfigurationRuleGroupModel{
				EgressProxyRuleGroupId: types.StringValue(objectString(group, "EgressProxyRuleGroupId")),
				Priority:               types.Int64Value(intValue(group["Priority"])),
			})
		}
	}
	groupList, groupDiags := types.SetValueFrom(ctx, egressProxyConfigurationRuleGroupObjectType, groups)
	diags.Append(groupDiags...)
	state.EgressProxyRuleGroups = groupList

	tags, tagDiags := mapState(ctx, tagsFromObject(object), prior.Tags)
	diags.Append(tagDiags...)
	if tags.IsNull() {
		tags = types.MapValueMust(types.StringType, map[string]attr.Value{})
	}
	state.Tags = tags
	return &state, diags
}

func epgPhaseActionOrDefault(value string) string {
	if value == "" {
		return epgPhaseActionDefault
	}
	return value
}
