// Package esa. This file is generated automatically. Please do not modify it manually, thank you!
// Protocol 5: every attribute is a plain attribute or block behind the
// provider's tf5muxserver (see the error_pages_redirect schema comment).
package esa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const errorPagesRedirectRuleTypeName = "alicloud_esa_error_pages_redirect_rule"

// errorPagesRedirectRuleErrorPagesRedirectAttrTypes declares the nested element
// fields of error_pages_redirect as a package-level var next to the schema (the
// data_source_site_environments idiom), so the docs consistency checker can
// resolve the element object type from this file alone; the runtime value
// builder in service_error_pages_redirect_rule.go shares the same declaration.
var errorPagesRedirectRuleErrorPagesRedirectAttrTypes = map[string]attr.Type{
	"target_url":  types.StringType,
	"status_code": types.StringType,
}

// errorPagesRedirectRuleReadTimeout bounds the Read-path Get retry loop. The
// timeouts block only declares create/update/delete, so Read has no caller
// timeout to reuse; this matches the 5m default the v1 esa family applies.
const errorPagesRedirectRuleReadTimeout = 5 * time.Minute

// errorPagesRedirectStatusCodes is the documented status_code enum of the
// error_pages_redirect element (website docs and the schema description).
var errorPagesRedirectStatusCodes = map[string]bool{
	"400": true, "403": true, "404": true, "405": true, "414": true, "416": true,
	"500": true, "501": true, "502": true, "503": true, "504": true,
}

var (
	_ resource.Resource                     = &errorPagesRedirectRuleResource{}
	_ resource.ResourceWithImportState      = &errorPagesRedirectRuleResource{}
	_ resource.ResourceWithConfigValidators = &errorPagesRedirectRuleResource{}
)

func NewErrorPagesRedirectRuleResource() resource.Resource {
	return &errorPagesRedirectRuleResource{}
}

type errorPagesRedirectRuleResource struct {
	fwadapt.ResourceBase
}

type errorPagesRedirectRuleResourceModel struct {
	Id                 types.String   `tfsdk:"id"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
	ConfigId           types.Int64    `tfsdk:"config_id"`
	ConfigType         types.String   `tfsdk:"config_type"`
	ErrorPagesRedirect types.List     `tfsdk:"error_pages_redirect"`
	Rule               types.String   `tfsdk:"rule"`
	RuleEnable         types.String   `tfsdk:"rule_enable"`
	RuleName           types.String   `tfsdk:"rule_name"`
	Sequence           types.Int64    `tfsdk:"sequence"`
	SiteId             types.Int64    `tfsdk:"site_id"`
	SiteVersion        types.Int64    `tfsdk:"site_version"`
}

func (r *errorPagesRedirectRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = errorPagesRedirectRuleTypeName
}

func (r *errorPagesRedirectRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Update: true, Delete: true})},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"config_id": schema.Int64Attribute{
				Computed:    true,
				Description: "Configuration ID.",
			},
			"config_type": schema.StringAttribute{
				Computed:    true,
				Description: "Configuration type. Valid values:\n- `global`: Query global configuration.\n- `rule`: Query rule-based configuration.",
			},
			// A plain list attribute with an object element type (not a
			// ListNestedAttribute): this provider serves every half behind one
			// protocol 5 server (tf5muxserver + NewProtocol5), which cannot
			// express nested attributes. The element object type is shared with
			// the runtime value builder in service.go.
			"error_pages_redirect": schema.ListAttribute{
				ElementType: types.ObjectType{AttrTypes: errorPagesRedirectRuleErrorPagesRedirectAttrTypes},
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				Required:    true,
				Description: "Error code redirection. Each element is an object with a required `target_url` (the redirect destination) and a required `status_code` (one of 400, 403, 404, 405, 414, 416, 500, 501, 502, 503, 504).",
			},
			// MR review 262907867 (round 2): the rule-less "global
			// configuration" the API docs describe is real and supported.
			// A create whose payload omits the trio creates a site-level
			// global configuration (config_type reads back "global"), and
			// GetErrorPagesRedirectRule does not return the three fields
			// for it, so they settle to null in state. The round-1 probe
			// conclusion that such a create is rejected (400
			// InvalidParameter.Configs) does not reproduce
			// with the key-omitting payload this provider sends: the real
			// ACC lifecycle (globalConfig12504) creates, refreshes,
			// imports, updates and destroys the global configuration
			// cleanly. Optional+Computed stays (the family v1 sibling
			// alicloud_esa_cache_rule declares the trio Optional, and
			// Computed is what lets a config that drops the trio after
			// creation retain the current values instead of planning a
			// change); the descriptions below state that contract.
			"rule": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Rule content, which uses conditional expressions to match user requests. Set `rule`, `rule_name` and `rule_enable` together to create a rule-based configuration; omitting all three creates a site-level global configuration and this attribute reads back null. Omitting the attributes after creation retains the current values. There are two usage scenarios:\n- Match all incoming requests: Set the value to `true`.\n- Match specific requests: Set the value to a custom expression, such as `(http.host eq \"video.example.com\")`.",
			},
			"rule_enable": schema.StringAttribute{
				Validators: []validator.String{
					stringvalidator.OneOf("on", "off"),
				},
				Optional:    true,
				Computed:    true,
				Description: "Rule switch. Set `rule`, `rule_name` and `rule_enable` together to create a rule-based configuration; omitting all three creates a site-level global configuration and this attribute reads back null. Omitting the attributes after creation retains the current values. Valid values:\n- `on`: Enable.\n- `off`: Disable.",
			},
			"rule_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Rule name. Set `rule`, `rule_name` and `rule_enable` together to create a rule-based configuration; omitting all three creates a site-level global configuration and this attribute reads back null. Omitting the attributes after creation retains the current values.",
			},
			"sequence": schema.Int64Attribute{
				// gap#12: CreateErrorPagesRedirectRule ignores a requested
				// Sequence and auto-assigns it by creation order (probe:
				// requested 5, GetErrorPagesRedirectRule returned 3 on the
				// third rule), while UpdateErrorPagesRedirectRule honors it.
				// RequiresReplaceIfConfigured therefore broke every sequence
				// change: the recreate ignored the new value, state kept the
				// auto-assigned one and apply failed with "inconsistent
				// result". Plain in-place update matches the real contract;
				// FV-05 wired the Update change gate below so that a
				// sequence-only config change actually reaches
				// UpdateErrorPagesRedirectRule.
				//
				// F-01: a create carrying a configured sequence hit the same
				// "inconsistent result" crash from the other side — the plan
				// held the configured value while the post-create Get wrote
				// back the creation-assigned rank. Create now reconciles the
				// divergence with an immediate UpdateErrorPagesRedirectRule
				// call and a re-read (see the reconcile block in Create), so
				// an in-range requested rank converges in the same apply and
				// a rank the site cannot hold fails with an explicit error.
				// The Update tail enforces the same contract: the service
				// reports success for an unreachable rank but keeps the
				// current one, so the post-update Get is compared with the
				// planned sequence and a divergence writes the truthful state
				// before failing with the explicit error (instead of the
				// generic inconsistent-result crash).
				Optional:    true,
				Computed:    true,
				Description: "Rule execution order. Rules with smaller values take higher priority. The service assigns this value on creation (by creation order); when the configuration requests a different rank, the provider reconciles it with an immediate update, so an in-range rank converges in the same apply. Changing it updates the rule in place. The value is the rule's effective rank (1..N) among the site's rules and is normalized by the service, so only a rank the rule can hold converges: a rank the rule cannot hold is left unchanged by the service and fails the apply with an explicit error.",
			},
			"site_id": schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
				Description: "The site ID, which can be obtained by calling the [ListSites](https://help.aliyun.com/document_detail/2850189.html) operation.",
			},
			"site_version": schema.Int64Attribute{
				// gap#13: site_version is a request-scoped routing hint for
				// sites with configuration version management and is
				// create-only in the wire contract: CreateErrorPagesRedirectRule
				// accepts it, while the UpdateErrorPagesRedirectRule parameter
				// table (7 parameters, no SiteVersion) cannot carry it, so a
				// changed value can only converge through a recreate. FV-06
				// removed the in-place description that promised an update
				// capability the API does not have and restored the
				// replacement semantics of the family alicloud_esa_cache_rule
				// (site_version ForceNew). On regular sites only the default 0
				// is accepted (probe: Create with SiteVersion=1 returned
				// VersionNotValid), so changing the value to a non-zero one
				// surfaces that API error at the recreate. Computed is kept so
				// that removing the attribute from the config retains the
				// state value instead of planning a replace; the
				// RequiresReplaceIfConfigured guard makes that removal
				// behavior explicit instead of relying on the framework's
				// implicit Optional+Computed planning (candidate review
				// RD3-A1), matching the round-1 modifier and the repo
				// pattern of gad_instance's Optional+Computed attributes.
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplaceIfConfigured(),
				},
				Description: "The version number of the site configuration. For sites with configuration version management enabled, you can use this parameter to specify the site version for which the configuration takes effect. The default value is version 0. Changing this value forces the resource to be recreated.",
			},
		},
	}
}

// ConfigValidators enforces the per-element contract of error_pages_redirect at
// plan time. The element is a bare types.ObjectType under the provider's protocol
// 5 server (see the schema comment), so nested-attribute validators cannot
// express it; the resource-level validator walks the configured elements and
// reports each problem on the offending element's attribute path instead of
// failing at apply with an API error that has no attribute location.
func (r *errorPagesRedirectRuleResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{errorPagesRedirectRuleElementsValidator{}}
}

type errorPagesRedirectRuleElementsValidator struct{}

func (errorPagesRedirectRuleElementsValidator) Description(context.Context) string {
	return "Validates each error_pages_redirect element: target_url and status_code are required, and status_code belongs to the documented set."
}

func (v errorPagesRedirectRuleElementsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (errorPagesRedirectRuleElementsValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config errorPagesRedirectRuleResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.ErrorPagesRedirect.IsNull() || config.ErrorPagesRedirect.IsUnknown() {
		return
	}
	for index, element := range config.ErrorPagesRedirect.Elements() {
		for _, problem := range errorPagesRedirectElementProblems(element) {
			resp.Diagnostics.AddAttributeError(
				path.Root("error_pages_redirect").AtListIndex(index).AtMapKey(problem.Field),
				"Invalid error_pages_redirect element",
				problem.Message,
			)
		}
	}
}

// The timeouts block is the official terraform-plugin-framework-timeouts
// module's timeouts.Block (already a direct go.mod dependency), matching the
// in-tree Framework resources (governance service_activation, privatezone
// inbound_endpoint, realtimecompute vvp_namespace, tag created_by): the
// module's duration validation and timeouts.Value accessors replace the
// private block/validator/duration helpers this file carried before.
type errorPagesRedirectElementProblem struct {
	Field   string
	Message string
}

// errorPagesRedirectElementProblems checks one error_pages_redirect element:
// target_url must be a non-empty absolute URL and status_code must be one of the
// documented codes. Null or unknown values (still being resolved from
// expressions) are reported as missing required fields only when the final
// config carries them as null; unknown values are left for apply time.
func errorPagesRedirectElementProblems(element attr.Value) []errorPagesRedirectElementProblem {
	object, ok := element.(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return nil
	}
	var problems []errorPagesRedirectElementProblem
	attributes := object.Attributes()
	targetURL, _ := attributes["target_url"].(types.String)
	if targetURL.IsNull() {
		problems = append(problems, errorPagesRedirectElementProblem{Field: "target_url", Message: "target_url is required in every error_pages_redirect element."})
	} else if !targetURL.IsUnknown() {
		value := targetURL.ValueString()
		if value == "" {
			problems = append(problems, errorPagesRedirectElementProblem{Field: "target_url", Message: "target_url must not be empty."})
		} else if parsed, err := url.Parse(value); err != nil || parsed.Scheme == "" || parsed.Host == "" {
			problems = append(problems, errorPagesRedirectElementProblem{Field: "target_url", Message: fmt.Sprintf("target_url %q must be an absolute URL, for example https://example.com/notfound.", value)})
		}
	}
	statusCode, _ := attributes["status_code"].(types.String)
	if statusCode.IsNull() {
		problems = append(problems, errorPagesRedirectElementProblem{Field: "status_code", Message: "status_code is required in every error_pages_redirect element."})
	} else if !statusCode.IsUnknown() && !errorPagesRedirectStatusCodes[statusCode.ValueString()] {
		problems = append(problems, errorPagesRedirectElementProblem{Field: "status_code", Message: fmt.Sprintf("status_code %q is invalid: valid values are 400, 403, 404, 405, 414, 416, 500, 501, 502, 503 and 504.", statusCode.ValueString())})
	}
	return problems
}

func (r *errorPagesRedirectRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan errorPagesRedirectRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// FV-01: ClientToken removed from Create/Update/Delete requests; ESA 2024-09-10
	// Create/Update/DeleteErrorPagesRedirectRule contract parameter tables contain no
	// ClientToken parameter (verified via OpenAPI metadata, found=false complete=true),
	// so no gateway idempotency guarantee is documented for this API family.
	request := map[string]interface{}{}
	// gap#9: RPC APIs require RegionId as a request param (separate from endpoint resolution);
	// the SDK RpcPost resolves the endpoint by region but does NOT inject RegionId into query/body.
	// v1 sets request["RegionId"] = client.RegionId authoritatively (provider region wins).
	request["RegionId"] = r.Meta().RegionId
	createValues := map[string]interface{}{"RegionId": r.Meta().RegionId}
	if !plan.ConfigId.IsNull() && !plan.ConfigId.IsUnknown() {
		createValues["ConfigId"] = fwValueToInterface(plan.ConfigId, map[string]fwWireField{}, false)
	}
	if !plan.ConfigType.IsNull() && !plan.ConfigType.IsUnknown() {
		createValues["ConfigType"] = fwValueToInterface(plan.ConfigType, map[string]fwWireField{}, false)
	}
	if !plan.ErrorPagesRedirect.IsNull() && !plan.ErrorPagesRedirect.IsUnknown() {
		createValues["ErrorPagesRedirect"] = fwValueToInterface(plan.ErrorPagesRedirect, map[string]fwWireField{"target_url": {Name: "TargetURL", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}, "status_code": {Name: "StatusCode", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}}, false)
	}
	if !plan.Rule.IsNull() && !plan.Rule.IsUnknown() {
		createValues["Rule"] = fwValueToInterface(plan.Rule, map[string]fwWireField{}, false)
	}
	if !plan.RuleEnable.IsNull() && !plan.RuleEnable.IsUnknown() {
		createValues["RuleEnable"] = fwValueToInterface(plan.RuleEnable, map[string]fwWireField{}, false)
	}
	if !plan.RuleName.IsNull() && !plan.RuleName.IsUnknown() {
		createValues["RuleName"] = fwValueToInterface(plan.RuleName, map[string]fwWireField{}, false)
	}
	if !plan.Sequence.IsNull() && !plan.Sequence.IsUnknown() {
		createValues["Sequence"] = fwValueToInterface(plan.Sequence, map[string]fwWireField{}, false)
	}
	if !plan.SiteId.IsNull() && !plan.SiteId.IsUnknown() {
		createValues["SiteId"] = fwValueToInterface(plan.SiteId, map[string]fwWireField{}, false)
	}
	if !plan.SiteVersion.IsNull() && !plan.SiteVersion.IsUnknown() {
		createValues["SiteVersion"] = fwValueToInterface(plan.SiteVersion, map[string]fwWireField{}, false)
	}
	if err := fwApplyMappings(request, createValues, []fwMapping{
		{Source: "$.Sequence", Target: "Sequence", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.SiteVersion", Target: "SiteVersion", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.SiteId", Target: "SiteId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ErrorPagesRedirect[*].StatusCode", Target: "ErrorPagesRedirect[*].StatusCode", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.ErrorPagesRedirect[*].TargetURL", Target: "ErrorPagesRedirect[*].TargetURL", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.RuleEnable", Target: "RuleEnable", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.RuleName", Target: "RuleName", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.Rule", Target: "Rule", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
	}, false); err != nil {
		resp.Diagnostics.AddError("Building create request", err.Error())
		return
	}

	response, err := retryRpcPost(ctx, r.Meta(), errorPagesRedirectRuleCreatePolicy, "ESA", "2024-09-10", "CreateErrorPagesRedirectRule", request, operationTimeout)
	if err != nil {
		// The raw RPC rejection is the whole diagnostic. A rule-less
		// create is a legal site-level global configuration (the real ACC
		// lifecycle in globalConfig12504 creates, refreshes, imports,
		// updates and destroys one), so a failed create is a genuine
		// service-side rejection and no trio-shaped contract hint applies.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateErrorPagesRedirectRule", errorPagesRedirectRuleTypeName),
			errs.WrapErrorf(err, "Creating %s: calling CreateErrorPagesRedirectRule", errorPagesRedirectRuleTypeName).Error(),
		)
		return
	}

	identityParts := []string{}
	identityValues0 := fwWalkMappedPath(request, fwMappingPath("SiteId"), nil)
	if len(identityValues0) == 0 || identityValues0[0].Value == nil || fwExactString(identityValues0[0].Value) == "" {
		resp.Diagnostics.AddError("Creating alicloud_esa_error_pages_redirect_rule: missing identity", "The create operation did not return or accept every identity component")
		return
	}
	identityParts = append(identityParts, fwExactString(identityValues0[0].Value))
	identityValues1 := fwWalkMappedPath(response, fwMappingPath("$.ConfigId"), nil)
	if len(identityValues1) == 0 || identityValues1[0].Value == nil || fwExactString(identityValues1[0].Value) == "" {
		resp.Diagnostics.AddError("Creating alicloud_esa_error_pages_redirect_rule: missing identity", "The create operation did not return or accept every identity component")
		return
	}
	identityParts = append(identityParts, fwExactString(identityValues1[0].Value))
	id := strings.Join(identityParts, ":")

	// Persist the allocated identity before any asynchronous or configuration stage.
	trackedPlan := plan
	trackedPlan.Id = types.StringValue(id)
	trackedPlan.ConfigId = fwKnownValue(trackedPlan.ConfigId).(types.Int64)
	trackedPlan.ConfigType = fwKnownValue(trackedPlan.ConfigType).(types.String)
	trackedPlan.ErrorPagesRedirect = fwKnownValue(trackedPlan.ErrorPagesRedirect).(types.List)
	trackedPlan.Rule = fwKnownValue(trackedPlan.Rule).(types.String)
	trackedPlan.RuleEnable = fwKnownValue(trackedPlan.RuleEnable).(types.String)
	trackedPlan.RuleName = fwKnownValue(trackedPlan.RuleName).(types.String)
	trackedPlan.Sequence = fwKnownValue(trackedPlan.Sequence).(types.Int64)
	trackedPlan.SiteId = fwKnownValue(trackedPlan.SiteId).(types.Int64)
	trackedPlan.SiteVersion = fwKnownValue(trackedPlan.SiteVersion).(types.Int64)
	resp.Diagnostics.Append(resp.State.Set(ctx, trackedPlan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := DescribeErrorPagesRedirectRule(ctx, r.Meta(), id, operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading after create", errorPagesRedirectRuleTypeName),
			errs.WrapErrorf(err, "Creating %s: reading after create (%s)", errorPagesRedirectRuleTypeName, id).Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: after create", errorPagesRedirectRuleTypeName),
			fmt.Sprintf("The resource %s is not visible via GetErrorPagesRedirectRule right after creation", id),
		)
		return
	}

	// F-01: CreateErrorPagesRedirectRule ignores a requested Sequence and
	// auto-assigns the rank by creation order (gap#12), so a plan carrying a
	// known sequence v that differs from the assigned rank r wrote back a
	// state whose sequence (r) disagreed with the plan (v): Core failed the
	// apply with "Provider produced inconsistent result after apply",
	// tainted the resource, and the unchanged config kept proposing a
	// recreate. UpdateErrorPagesRedirectRule honors in-range sequence
	// values (FV-05), so the create path reconciles the divergence
	// immediately: when the plan's sequence is known and differs from what
	// Get just read back, drive the same changed-field mapping the Update
	// path uses (sequence plus the required identity set, diffed against
	// the freshly created object) and re-read. An in-range requested rank
	// converges in this single apply; a rank the site's rule set cannot
	// hold is a service no-op, reported with the actual rank as an
	// explicit, actionable error instead of the inconsistent-result crash.
	if !plan.Sequence.IsNull() && !plan.Sequence.IsUnknown() {
		plannedSequence := plan.Sequence.ValueInt64()
		assignedSequence, sequencePresent := errorPagesRedirectRuleSequenceOf(object)
		if !sequencePresent || assignedSequence != plannedSequence {
			reconcileValues := map[string]interface{}{"RegionId": r.Meta().RegionId}
			if !plan.ErrorPagesRedirect.IsNull() && !plan.ErrorPagesRedirect.IsUnknown() {
				reconcileValues["ErrorPagesRedirect"] = fwValueToInterface(plan.ErrorPagesRedirect, map[string]fwWireField{"target_url": {Name: "TargetURL", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}, "status_code": {Name: "StatusCode", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}}, false)
			}
			if !plan.Rule.IsNull() && !plan.Rule.IsUnknown() {
				reconcileValues["Rule"] = fwValueToInterface(plan.Rule, map[string]fwWireField{}, false)
			}
			if !plan.RuleEnable.IsNull() && !plan.RuleEnable.IsUnknown() {
				reconcileValues["RuleEnable"] = fwValueToInterface(plan.RuleEnable, map[string]fwWireField{}, false)
			}
			if !plan.RuleName.IsNull() && !plan.RuleName.IsUnknown() {
				reconcileValues["RuleName"] = fwValueToInterface(plan.RuleName, map[string]fwWireField{}, false)
			}
			reconcileValues["Sequence"] = fwValueToInterface(plan.Sequence, map[string]fwWireField{}, false)
			if !plan.SiteId.IsNull() && !plan.SiteId.IsUnknown() {
				reconcileValues["SiteId"] = fwValueToInterface(plan.SiteId, map[string]fwWireField{}, false)
			}
			request1 := map[string]interface{}{
				"SiteId": id,
			}
			parts1 := strings.Split(id, ":")
			if len(parts1) > 0 {
				request1["SiteId"] = parts1[0]
			}
			if len(parts1) > 1 {
				request1["ConfigId"] = parts1[1]
			}
			request1["RegionId"] = r.Meta().RegionId
			if err := fwApplyMappings(request1, reconcileValues, fwChangedUpdateMappings([]fwMapping{
				{Source: "$.ConfigId", Target: "ConfigId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.Sequence", Target: "Sequence", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.SiteId", Target: "SiteId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.ErrorPagesRedirect[*].StatusCode", Target: "ErrorPagesRedirect[*].StatusCode", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.ErrorPagesRedirect[*].TargetURL", Target: "ErrorPagesRedirect[*].TargetURL", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.RuleEnable", Target: "RuleEnable", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.RuleName", Target: "RuleName", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
				{Source: "$.Rule", Target: "Rule", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			}, reconcileValues, object, []string{"$.SiteId", "$.ConfigId", "$.ErrorPagesRedirect[*].StatusCode", "$.ErrorPagesRedirect[*].TargetURL"}), false); err != nil {
				resp.Diagnostics.AddError("Building UpdateErrorPagesRedirectRule request", err.Error())
				return
			}
			if _, err := retryRpcPost(ctx, r.Meta(), errorPagesRedirectRuleWritePolicy, "ESA", "2024-09-10", "UpdateErrorPagesRedirectRule", request1, operationTimeout); err != nil {
				resp.Diagnostics.AddError("Reconciling alicloud_esa_error_pages_redirect_rule sequence: UpdateErrorPagesRedirectRule", err.Error())
				return
			}
			object, err = DescribeErrorPagesRedirectRule(ctx, r.Meta(), id, operationTimeout)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: reading after sequence reconcile", errorPagesRedirectRuleTypeName),
					errs.WrapErrorf(err, "Creating %s: reading after sequence reconcile (%s)", errorPagesRedirectRuleTypeName, id).Error(),
				)
				return
			}
			if object == nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: after sequence reconcile", errorPagesRedirectRuleTypeName),
					fmt.Sprintf("The resource %s is not visible via GetErrorPagesRedirectRule after the sequence reconcile", id),
				)
				return
			}
			finalSequence, finalPresent := errorPagesRedirectRuleSequenceOf(object)
			if !finalPresent || finalSequence != plannedSequence {
				// Persist the truthful remote state first so the tainted
				// resource stays tracked and destroyable, then fail with
				// the contract error the user can act on.
				resp.Diagnostics.Append(resp.State.Set(ctx, errorPagesRedirectRuleState(object, &plan))...)
				rank := "unknown"
				if finalPresent {
					rank = fmt.Sprintf("%d", finalSequence)
				}
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: sequence %d is not achievable", errorPagesRedirectRuleTypeName, plannedSequence),
					fmt.Sprintf("CreateErrorPagesRedirectRule assigned the rule rank %s and UpdateErrorPagesRedirectRule did not move it to the requested sequence %d; the service normalizes sequence to a rank between 1 and the number of the site's rules. Adjust or remove sequence in the configuration and apply again.", rank, plannedSequence),
				)
				return
			}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, errorPagesRedirectRuleState(object, &plan))...)
}

func (r *errorPagesRedirectRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state errorPagesRedirectRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Read has no operation timeout of its own (the timeouts block declares
	// create/update/delete), so the Get retry loop uses the family default the
	// v1 esa resources apply (schema.DefaultTimeout(5m), e.g. cache_rule).
	object, err := DescribeErrorPagesRedirectRule(ctx, r.Meta(), state.Id.ValueString(), errorPagesRedirectRuleReadTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetErrorPagesRedirectRule", errorPagesRedirectRuleTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetErrorPagesRedirectRule", errorPagesRedirectRuleTypeName).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, errorPagesRedirectRuleState(object, &state))...)
}

func (r *errorPagesRedirectRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.State = req.State
	var plan, state errorPagesRedirectRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	planValues := map[string]interface{}{"RegionId": r.Meta().RegionId}
	if !plan.ConfigId.IsNull() && !plan.ConfigId.IsUnknown() {
		planValues["ConfigId"] = fwValueToInterface(plan.ConfigId, map[string]fwWireField{}, false)
	}
	if !plan.ConfigType.IsNull() && !plan.ConfigType.IsUnknown() {
		planValues["ConfigType"] = fwValueToInterface(plan.ConfigType, map[string]fwWireField{}, false)
	}
	if !plan.ErrorPagesRedirect.IsNull() && !plan.ErrorPagesRedirect.IsUnknown() {
		planValues["ErrorPagesRedirect"] = fwValueToInterface(plan.ErrorPagesRedirect, map[string]fwWireField{"target_url": {Name: "TargetURL", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}, "status_code": {Name: "StatusCode", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}}, false)
	}
	if !plan.Rule.IsNull() && !plan.Rule.IsUnknown() {
		planValues["Rule"] = fwValueToInterface(plan.Rule, map[string]fwWireField{}, false)
	}
	if !plan.RuleEnable.IsNull() && !plan.RuleEnable.IsUnknown() {
		planValues["RuleEnable"] = fwValueToInterface(plan.RuleEnable, map[string]fwWireField{}, false)
	}
	if !plan.RuleName.IsNull() && !plan.RuleName.IsUnknown() {
		planValues["RuleName"] = fwValueToInterface(plan.RuleName, map[string]fwWireField{}, false)
	}
	if !plan.Sequence.IsNull() && !plan.Sequence.IsUnknown() {
		planValues["Sequence"] = fwValueToInterface(plan.Sequence, map[string]fwWireField{}, false)
	}
	if !plan.SiteId.IsNull() && !plan.SiteId.IsUnknown() {
		planValues["SiteId"] = fwValueToInterface(plan.SiteId, map[string]fwWireField{}, false)
	}
	if !plan.SiteVersion.IsNull() && !plan.SiteVersion.IsUnknown() {
		planValues["SiteVersion"] = fwValueToInterface(plan.SiteVersion, map[string]fwWireField{}, false)
	}
	stateValues := map[string]interface{}{"RegionId": r.Meta().RegionId}
	if !state.ConfigId.IsNull() && !state.ConfigId.IsUnknown() {
		stateValues["ConfigId"] = fwValueToInterface(state.ConfigId, map[string]fwWireField{}, false)
	}
	if !state.ConfigType.IsNull() && !state.ConfigType.IsUnknown() {
		stateValues["ConfigType"] = fwValueToInterface(state.ConfigType, map[string]fwWireField{}, false)
	}
	if !state.ErrorPagesRedirect.IsNull() && !state.ErrorPagesRedirect.IsUnknown() {
		stateValues["ErrorPagesRedirect"] = fwValueToInterface(state.ErrorPagesRedirect, map[string]fwWireField{"target_url": {Name: "TargetURL", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}, "status_code": {Name: "StatusCode", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}}, false)
	}
	if !state.Rule.IsNull() && !state.Rule.IsUnknown() {
		stateValues["Rule"] = fwValueToInterface(state.Rule, map[string]fwWireField{}, false)
	}
	if !state.RuleEnable.IsNull() && !state.RuleEnable.IsUnknown() {
		stateValues["RuleEnable"] = fwValueToInterface(state.RuleEnable, map[string]fwWireField{}, false)
	}
	if !state.RuleName.IsNull() && !state.RuleName.IsUnknown() {
		stateValues["RuleName"] = fwValueToInterface(state.RuleName, map[string]fwWireField{}, false)
	}
	if !state.Sequence.IsNull() && !state.Sequence.IsUnknown() {
		stateValues["Sequence"] = fwValueToInterface(state.Sequence, map[string]fwWireField{}, false)
	}
	if !state.SiteId.IsNull() && !state.SiteId.IsUnknown() {
		stateValues["SiteId"] = fwValueToInterface(state.SiteId, map[string]fwWireField{}, false)
	}
	if !state.SiteVersion.IsNull() && !state.SiteVersion.IsUnknown() {
		stateValues["SiteVersion"] = fwValueToInterface(state.SiteVersion, map[string]fwWireField{}, false)
	}
	updated0 := false
	if fwPlannedChanged(plan.ErrorPagesRedirect, state.ErrorPagesRedirect) {
		updated0 = true
	}
	if fwPlannedChanged(plan.RuleEnable, state.RuleEnable) {
		updated0 = true
	}
	if fwPlannedChanged(plan.RuleName, state.RuleName) {
		updated0 = true
	}
	if fwPlannedChanged(plan.Rule, state.Rule) {
		updated0 = true
	}
	// FV-05: Sequence is part of the UpdateErrorPagesRedirectRule
	// parameter table, so a sequence-only config change must reach the
	// update RPC. Without this gate entry the apply skips the call and the
	// post-apply GetErrorPagesRedirectRule read disagrees with the plan
	// ("Provider produced inconsistent result after apply").
	if fwPlannedChanged(plan.Sequence, state.Sequence) {
		updated0 = true
	}
	if updated0 {
		operationValues0 := planValues
		request0 := map[string]interface{}{
			"SiteId": state.Id.ValueString(),
		}
		parts0 := strings.Split(state.Id.ValueString(), ":")
		if len(parts0) > 0 {
			request0["SiteId"] = parts0[0]
		}
		if len(parts0) > 1 {
			request0["ConfigId"] = parts0[1]
		}
		request0["RegionId"] = r.Meta().RegionId
		if err := fwApplyMappings(request0, operationValues0, fwChangedUpdateMappings([]fwMapping{
			{Source: "$.ConfigId", Target: "ConfigId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.Sequence", Target: "Sequence", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.SiteId", Target: "SiteId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.ErrorPagesRedirect[*].StatusCode", Target: "ErrorPagesRedirect[*].StatusCode", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.ErrorPagesRedirect[*].TargetURL", Target: "ErrorPagesRedirect[*].TargetURL", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.RuleEnable", Target: "RuleEnable", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.RuleName", Target: "RuleName", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
			{Source: "$.Rule", Target: "Rule", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		}, operationValues0, stateValues, []string{"$.SiteId", "$.ConfigId", "$.ErrorPagesRedirect[*].StatusCode", "$.ErrorPagesRedirect[*].TargetURL"}), false); err != nil {
			resp.Diagnostics.AddError("Building UpdateErrorPagesRedirectRule request", err.Error())
			return
		}
		if _, err := retryRpcPost(ctx, r.Meta(), errorPagesRedirectRuleWritePolicy, "ESA", "2024-09-10", "UpdateErrorPagesRedirectRule", request0, operationTimeout); err != nil {
			resp.Diagnostics.AddError("Updating alicloud_esa_error_pages_redirect_rule: UpdateErrorPagesRedirectRule", err.Error())
			return
		}
	}
	object, err := DescribeErrorPagesRedirectRule(ctx, r.Meta(), state.Id.ValueString(), operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetErrorPagesRedirectRule", errorPagesRedirectRuleTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetErrorPagesRedirectRule", errorPagesRedirectRuleTypeName).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	// F-01 (update path): UpdateErrorPagesRedirectRule reports success even
	// when the requested rank is one the rule cannot hold — the service
	// keeps the current rank (probe: single-rule site, sequence 1→2, HTTP
	// 200 and the follow-up Get still returned 1). Writing that Get result
	// straight back diverged from the plan, so Core failed the apply with
	// the generic "Provider produced inconsistent result after apply" and
	// every re-apply of the same config failed the same way. Mirror the
	// Create tail instead: persist the truthful remote state first, then
	// fail with the explicit, actionable contract error the sequence
	// description already promises.
	if !plan.Sequence.IsNull() && !plan.Sequence.IsUnknown() {
		plannedSequence := plan.Sequence.ValueInt64()
		finalSequence, finalPresent := errorPagesRedirectRuleSequenceOf(object)
		if !finalPresent || finalSequence != plannedSequence {
			resp.Diagnostics.Append(resp.State.Set(ctx, errorPagesRedirectRuleState(object, &plan))...)
			rank := "unknown"
			if finalPresent {
				rank = fmt.Sprintf("%d", finalSequence)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: sequence %d is not achievable", errorPagesRedirectRuleTypeName, plannedSequence),
				fmt.Sprintf("UpdateErrorPagesRedirectRule reported success but kept the rule rank %s instead of the requested sequence %d; the service normalizes sequence to a rank between 1 and the number of the site's rules. Adjust or remove sequence in the configuration and apply again.", rank, plannedSequence),
			)
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, errorPagesRedirectRuleState(object, &plan))...)
}

func (r *errorPagesRedirectRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state errorPagesRedirectRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteValues := map[string]interface{}{"RegionId": r.Meta().RegionId}
	if !state.ConfigId.IsNull() && !state.ConfigId.IsUnknown() {
		deleteValues["ConfigId"] = fwValueToInterface(state.ConfigId, map[string]fwWireField{}, false)
	}
	if !state.ConfigType.IsNull() && !state.ConfigType.IsUnknown() {
		deleteValues["ConfigType"] = fwValueToInterface(state.ConfigType, map[string]fwWireField{}, false)
	}
	if !state.ErrorPagesRedirect.IsNull() && !state.ErrorPagesRedirect.IsUnknown() {
		deleteValues["ErrorPagesRedirect"] = fwValueToInterface(state.ErrorPagesRedirect, map[string]fwWireField{"target_url": {Name: "TargetURL", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}, "status_code": {Name: "StatusCode", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}}, false)
	}
	if !state.Rule.IsNull() && !state.Rule.IsUnknown() {
		deleteValues["Rule"] = fwValueToInterface(state.Rule, map[string]fwWireField{}, false)
	}
	if !state.RuleEnable.IsNull() && !state.RuleEnable.IsUnknown() {
		deleteValues["RuleEnable"] = fwValueToInterface(state.RuleEnable, map[string]fwWireField{}, false)
	}
	if !state.RuleName.IsNull() && !state.RuleName.IsUnknown() {
		deleteValues["RuleName"] = fwValueToInterface(state.RuleName, map[string]fwWireField{}, false)
	}
	if !state.Sequence.IsNull() && !state.Sequence.IsUnknown() {
		deleteValues["Sequence"] = fwValueToInterface(state.Sequence, map[string]fwWireField{}, false)
	}
	if !state.SiteId.IsNull() && !state.SiteId.IsUnknown() {
		deleteValues["SiteId"] = fwValueToInterface(state.SiteId, map[string]fwWireField{}, false)
	}
	if !state.SiteVersion.IsNull() && !state.SiteVersion.IsUnknown() {
		deleteValues["SiteVersion"] = fwValueToInterface(state.SiteVersion, map[string]fwWireField{}, false)
	}
	identityParts := strings.Split(state.Id.ValueString(), ":")
	if len(identityParts) > 0 {
		deleteValues["SiteId"] = identityParts[0]
	}
	if len(identityParts) > 1 {
		deleteValues["ConfigId"] = identityParts[1]
	}
	// The generated deletion-operation selector was scaffolding for
	// condition-gated delete calls, but it degenerated to a constant-true
	// guard: the only registered call carries an empty condition set, whose
	// eligible check can never fail, so the surrounding branches were
	// unreachable. The delete request is therefore built and sent
	// unconditionally (the one real operation) — DeleteErrorPagesRedirectRule
	// only needs the identity pair.
	request0 := map[string]interface{}{}
	request0["RegionId"] = r.Meta().RegionId
	if err := fwApplyMappings(request0, deleteValues, []fwMapping{
		{Source: "$.ConfigId", Target: "ConfigId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
		{Source: "$.SiteId", Target: "SiteId", Encoding: "", Constant: "", Repeat: false, Values: map[string]string{}},
	}, false); err != nil {
		resp.Diagnostics.AddError("Building DeleteErrorPagesRedirectRule request", err.Error())
		return
	}
	if _, err := retryRpcPost(ctx, r.Meta(), errorPagesRedirectRuleWritePolicy, "ESA", "2024-09-10", "DeleteErrorPagesRedirectRule", request0, operationTimeout); err != nil && !errorPagesRedirectRuleNotExist(err) {
		resp.Diagnostics.AddError("Deleting alicloud_esa_error_pages_redirect_rule: DeleteErrorPagesRedirectRule", err.Error())
		return
	}
}

func (r *errorPagesRedirectRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// errorPagesRedirectRuleSequenceOf reads the Sequence rank from a normalized
// GetErrorPagesRedirectRule response object (the same tolerances the state
// mapper's intVal applies: float64/int/int64/json.Number/string). The second
// return is false when the response carries no sequence at all, which the
// F-01 create-path reconcile treats as a divergence to reconcile.
func errorPagesRedirectRuleSequenceOf(object map[string]interface{}) (int64, bool) {
	raw, ok := object["Sequence"]
	if !ok || raw == nil {
		return 0, false
	}
	switch v := raw.(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int64:
		return v, true
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n, true
		}
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

// errorPagesRedirectRuleState maps the Get response object onto the resource model. Fields present in the
// response are read via their responseKey (e.g. status -> ListenerStatus). When the response omits a
// scalar attribute, a KNOWN prior value is kept instead of writing null: a plan-known value landing as
// null triggers Terraform core's "inconsistent result after apply" error on Create/Update and a permanent
// diff on Read. An unknown prior must NOT be copied into the final state — Create and Update pass the
// raw plan, whose Optional+Computed attributes are unknown when the create config omits them, and an
// unknown in the final state replays the same core error from the other side (MR review 262907867) — so
// that combination stays a legal null. Present-empty strings still round-trip as "" (gap#7c).
// Request-only nested members are preserved by fwPreserveRequestValues (already unknown-safe).
func errorPagesRedirectRuleState(object map[string]interface{}, prior *errorPagesRedirectRuleResourceModel) errorPagesRedirectRuleResourceModel {
	// Get has already merged and normalized every response mapping.
	str := func(key string) types.String {
		cur := interface{}(object)
		for _, seg := range strings.Split(key, ".") {
			m, ok := cur.(map[string]interface{})
			if !ok {
				return types.StringNull()
			}
			cur, ok = m[seg]
			if !ok {
				return types.StringNull()
			}
		}
		// gap#7c: present-but-empty strings must return ValueString(""), not Null.
		// v1 d.Set(field, "") treats empty as set (not absence); TestCheckResourceAttrSet
		// expects a non-null value for API-returned "" (e.g. DhcpOptionsSetId when VPC has
		// no DHCP set). The earlier && v != "" collapsed present-empty to Null, failing Set
		// checks. Absent fields still return Null via the !ok branches above.
		if v, ok := cur.(string); ok {
			return types.StringValue(v)
		}
		return types.StringNull()
	}
	intVal := func(key string) types.Int64 {
		cur := interface{}(object)
		for _, seg := range strings.Split(key, ".") {
			m, ok := cur.(map[string]interface{})
			if !ok {
				return types.Int64Null()
			}
			cur, ok = m[seg]
			if !ok {
				return types.Int64Null()
			}
		}
		switch v := cur.(type) {
		case float64:
			return types.Int64Value(int64(v))
		case int:
			return types.Int64Value(int64(v))
		case int64:
			return types.Int64Value(v)
		case json.Number:
			if n, err := v.Int64(); err == nil {
				return types.Int64Value(n)
			}
		case string:
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				return types.Int64Value(n)
			}
		}
		return types.Int64Null()
	}
	// lookup traverses a dotted responseKey (e.g. "RegionStatuses.RegionStatus") segment by segment
	// from the Get response object, returning the raw value (array/map/scalar) or nil. gap#5: array
	// fields' responseKey is the array's true path from the read-tree [*] child, which may be a
	// two-level unwrap (object["RegionStatuses"]["RegionStatus"]) that a literal object[key] lookup
	// cannot reach. Single-segment keys (e.g. "IpWhiteList") traverse one step == object[key].
	lookup := func(key string) interface{} {
		cur := interface{}(object)
		for _, seg := range strings.Split(key, ".") {
			m, ok := cur.(map[string]interface{})
			if !ok {
				return nil
			}
			cur, ok = m[seg]
			if !ok {
				return nil
			}
		}
		return cur
	}
	// gap#11: composite-ID resource — build the id from all composite fields in the response,
	// joined by ":" (e.g. AccessGroupName:FileSystemType). The Get response carries every
	// part, so the state id round-trips through Read/Delete correctly (otherwise Read would
	// lose FileSystemType and DescribeAccessGroups would query the wrong namespace → 404).
	_cidParts := []string{
		str("SiteId").ValueString(),
		str("ConfigId").ValueString(),
	}
	m := errorPagesRedirectRuleResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
			"update": types.StringType,
			"delete": types.StringType,
		})},
		Id:                 types.StringValue(strings.Join(_cidParts, ":")),
		ConfigId:           intVal("ConfigId"),
		ConfigType:         str("ConfigType"),
		ErrorPagesRedirect: errorPagesRedirectRuleErrorPagesRedirectToTypeList(lookup("ErrorPagesRedirect")),
		Rule:               str("Rule"),
		RuleEnable:         str("RuleEnable"),
		RuleName:           str("RuleName"),
		Sequence:           intVal("Sequence"),
		SiteId:             intVal("SiteId"),
		SiteVersion:        intVal("SiteVersion"),
	}
	if prior != nil {
		// The prior passed by Create/Update is the raw plan, whose Optional+Computed
		// attributes are UNKNOWN when the create config omits them. Every fallback
		// below therefore copies the prior only when it is known: an omitted response
		// key with an unknown prior stays a legal null instead of copying the unknown
		// into the final state (MR review 262907867). The timeouts block declares
		// all attributes Optional, so plan.Timeouts is never unknown in practice;
		// the guard is the same contract kept defensively.
		if !prior.Timeouts.IsUnknown() {
			m.Timeouts = prior.Timeouts
		}
		// Response-omitted scalars keep a KNOWN prior value (see the function
		// comment): only IsNull (absent) triggers the fallback, present-empty
		// strings still round-trip as "".
		if m.ConfigId.IsNull() && !prior.ConfigId.IsUnknown() {
			m.ConfigId = prior.ConfigId
		}
		if m.ConfigType.IsNull() && !prior.ConfigType.IsUnknown() {
			m.ConfigType = prior.ConfigType
		}
		if m.Rule.IsNull() && !prior.Rule.IsUnknown() {
			m.Rule = prior.Rule
		}
		if m.RuleEnable.IsNull() && !prior.RuleEnable.IsUnknown() {
			m.RuleEnable = prior.RuleEnable
		}
		if m.RuleName.IsNull() && !prior.RuleName.IsUnknown() {
			m.RuleName = prior.RuleName
		}
		if m.Sequence.IsNull() && !prior.Sequence.IsUnknown() {
			m.Sequence = prior.Sequence
		}
		if m.SiteId.IsNull() && !prior.SiteId.IsUnknown() {
			m.SiteId = prior.SiteId
		}
		if m.SiteVersion.IsNull() && !prior.SiteVersion.IsUnknown() {
			m.SiteVersion = prior.SiteVersion
		}
		m.ErrorPagesRedirect = fwPreserveRequestValues(m.ErrorPagesRedirect, prior.ErrorPagesRedirect, map[string]fwWireField{"target_url": {Name: "TargetURL", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}, "status_code": {Name: "StatusCode", Single: false, Read: true, Input: true, Fields: map[string]fwWireField{}}}).(types.List)
	}
	return m
}
