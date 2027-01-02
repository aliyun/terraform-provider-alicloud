package apig

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	consumerAuthorizationRuleTypeName = "alicloud_apig_consumer_authorization_rule"
	// consumerAuthorizationRuleTimeout is the create/read/update/delete
	// fallback used when the user leaves the timeouts block unset; the same
	// value replaces the SDKv2 resource-level defaults (5 minutes each).
	consumerAuthorizationRuleTimeout = 5 * time.Minute
	// consumerAuthorizationRuleContractNotFoundCode is the absence business
	// code the published contract lists for a missing authorization rule:
	// NotFound.ConsumerAuthorizationRule (270232692). A contract code need
	// not arrive as the typed SDK 404 — the service can answer 2xx with a
	// body carrying Code/Message, which the client synthesizes into an
	// SDKError with the default status 200 — so the not-found mapping
	// accepts the code whatever envelope delivers it.
	consumerAuthorizationRuleContractNotFoundCode = "NotFound.ConsumerAuthorizationRule"
	// consumerAuthorizationRuleNotFoundCode is the suffixed spelling the
	// implementation recorded before the contract text was verified; kept so
	// an endpoint that spells the code either way still maps to absence.
	consumerAuthorizationRuleNotFoundCode = "NotFound.ConsumerAuthorizationRuleNotFound"
	// consumerAuthorizationRuleRecordNotFoundCode is the code the deployed
	// service actually answers with for a missing authorization rule: the
	// observed 404s carry DatabaseError.RecordNotFound (verified against the
	// live service on
	// the sibling consumer resource, whose absence answers with the same
	// code), while NotFound.ConsumerAuthorizationRuleNotFound has never been
	// observed from the listing endpoint. The mapping accepts the contract
	// and observed codes so it matches the contract as published and as
	// deployed.
	consumerAuthorizationRuleRecordNotFoundCode = "DatabaseError.RecordNotFound"
	// consumerAuthorizationRuleExpireModeLongTerm is the only expire mode the
	// deployed service accepts on CreateConsumerAuthorizationRules: the APIG
	// contract lists LongTerm as the sole valid value, and a create carrying
	// ShortTerm fails with InvalidParameter.WithValue.
	consumerAuthorizationRuleExpireModeLongTerm = "LongTerm"
	// consumerAuthorizationRulesScanLimitPages is the absolute ceiling shared
	// by the resource's single-rule lookup and the consumer-facing data
	// source's listing. The bound is 1000 pages x 50 rules = 50,000 rules,
	// above the largest published per-instance quota (large.x4: 42,500 rules,
	// expandable), so an honest listing that obeys the short-page terminal
	// signal never reaches it. A listing that is still full at page 1000 is
	// at the boundary: the 1001st page is requested as the terminator
	// (R-ERR-03/F-05) — a short or empty page 1001 completes a listing of
	// exactly 50,000 rules, while a full page 1001 proves the listing is
	// beyond the bound and unscannable, and both sides fail with an explicit
	// error instead of searching further, silently truncating, or reporting
	// a deletion.
	consumerAuthorizationRulesScanLimitPages = 1000
	// consumerAuthorizationRuleUnresolvedId is the rule-id segment of the
	// composite id a create writes when the server confirmed the commit (the
	// 2xx) but neither the response nor the recovery walk could name the
	// rule (OP-ORPHAN/F-10): the id is written as <consumerId>:unresolved
	// alongside the business-key attributes, so Read, Update and Delete
	// resolve the real rule by walking the listing with that key instead of
	// leaving a server-side orphan no state names. The failed apply taints
	// the recorded resource, so the next apply destroys and recreates it.
	consumerAuthorizationRuleUnresolvedId = "unresolved"
	// consumerAuthorizationRuleCreateEvidenceSkew is the clock-skew allowance
	// the create-recovery takeover gate compares the found rule's
	// createTimestamp against the apply's dispatch time with (R-ERR-03/F-07):
	// a rule whose createTimestamp falls before dispatchStart minus the skew
	// existed before this apply and is not taken over.
	consumerAuthorizationRuleCreateEvidenceSkew = time.Minute
	// consumerAuthorizationRuleRefreshRechecks bounds how many times the
	// refresh and the update read-back re-run a listing walk that completed
	// without the rule. The listing filters by principal, so it can lag
	// behind a fresh write; one re-check rides out that window while keeping
	// the cost of confirming a genuinely deleted rule at two completed walks
	// — the read budget alone would keep re-walking a large listing for its
	// whole duration (the five minute default) before removing the state.
	consumerAuthorizationRuleRefreshRechecks = 1
	// consumerAuthorizationRuleApiNotFoundRechecks bounds how many times the
	// refresh, the update read-back and the create recovery re-ask an
	// API-level not-found verdict — the typed 404 or a business not-found
	// code the listing endpoint answered with. The re-check rides out the
	// endpoint lagging behind a just-created or just-deleted rule, while the
	// bound keeps a consumer deleted outside Terraform from keeping a
	// refresh — `terraform plan` — walking for the whole read budget (the
	// five minute default) before the state is removed (271065902).
	consumerAuthorizationRuleApiNotFoundRechecks = 2
)

// consumerAuthorizationRuleTimeoutAttrTypes mirrors the attributes of the
// timeouts block declared in the schema.
var consumerAuthorizationRuleTimeoutAttrTypes = map[string]attr.Type{
	"create": types.StringType,
	"read":   types.StringType,
	"update": types.StringType,
	"delete": types.StringType,
}

var (
	_ resource.Resource                = &consumerAuthorizationRuleResource{}
	_ resource.ResourceWithImportState = &consumerAuthorizationRuleResource{}
	_ resource.ResourceWithModifyPlan  = &consumerAuthorizationRuleResource{}
)

// NewConsumerAuthorizationRuleResource is referenced from the ServicePackage
// registration.
func NewConsumerAuthorizationRuleResource() resource.Resource {
	return &consumerAuthorizationRuleResource{}
}

type consumerAuthorizationRuleResource struct {
	fwadapt.ResourceBase
}

// consumerAuthorizationRuleResourceModel maps one authorization rule of the
// QueryConsumerAuthorizationRules response family: a terraform resource holds
// exactly one rule, created as the single entry of the authorizationRules
// array, with the composite id <consumerId>:<ruleId>.
type consumerAuthorizationRuleResourceModel struct {
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
	Id               types.String   `tfsdk:"id"`
	ConsumerId       types.String   `tfsdk:"consumer_id"`
	ConsumerGroupId  types.String   `tfsdk:"consumer_group_id"`
	PrincipalType    types.String   `tfsdk:"principal_type"`
	ResourceType     types.String   `tfsdk:"resource_type"`
	ResourceId       types.String   `tfsdk:"resource_id"`
	EnvironmentId    types.String   `tfsdk:"environment_id"`
	ParentResourceId types.String   `tfsdk:"parent_resource_id"`
	Resources        types.Set      `tfsdk:"resources"`
	ExpireMode       types.String   `tfsdk:"expire_mode"`
	ExpireTimestamp  types.Int64    `tfsdk:"expire_timestamp"`
	ExpireStatus     types.String   `tfsdk:"expire_status"`
	DeployStatus     types.String   `tfsdk:"deploy_status"`
	CreateTimestamp  types.Int64    `tfsdk:"create_timestamp"`
	UpdateTimestamp  types.Int64    `tfsdk:"update_timestamp"`
}

func (r *consumerAuthorizationRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = consumerAuthorizationRuleTypeName
}

func (r *consumerAuthorizationRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// The provider serves Framework resources through the protocol version 5
	// mux (see provider/factory.go), so the schema keeps plain attributes:
	// resources is a SetAttribute with a primitive element type, which
	// protocol 5 can load. The attribute is a set rather than a list because
	// the server treats the authorized resources as an unordered collection:
	// it reorders and deduplicates the echo of the same request, and a list
	// would turn that normalization into a permanent plan diff that re-sent
	// the same PUT on every apply (271378030); a set compares by membership,
	// so the read-back converges.
	resp.Schema = schema.Schema{
		Description: "Provides an API Gateway (APIG) Consumer Authorization Rule resource.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The rule ID prefixed by `<consumer_id>:` for consumers or `group:<consumer_group_id>:` for consumer groups.",
			},
			"consumer_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the individual consumer. Specify exactly one of `consumer_id` and `consumer_group_id`. Changes trigger replacement.",
				Validators: []validator.String{
					stringvalidator.ExactlyOneOf(path.MatchRoot("consumer_group_id")),
					consumerGroupConsumerIdentifierValidator{},
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"consumer_group_id": schema.StringAttribute{
				Optional:      true,
				Description:   "ID of the consumer group to authorize. Mutually exclusive with `consumer_id`. Changes trigger replacement.",
				Validators:    []validator.String{consumerGroupConsumerIdentifierValidator{}},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"principal_type": schema.StringAttribute{
				Computed:    true,
				Description: "The principal type of the authorization rule. Valid values: `Consumer`, `ConsumerGroup`.",
			},
			"resource_type": schema.StringAttribute{
				Required: true,
				Description: "The type of the authorized resource, such as `HttpApiRoute`. The deployed service " +
					"rejects `HttpApi` with InvalidParameter.WithValue even though the API enum lists it, so an " +
					"HTTP API is authorized through one of its routes together with `parent_resource_id`. " +
					"Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resource_id": schema.StringAttribute{
				Required: true,
				Description: "The ID of the authorized resource; the ID prefix must match the resource type, " +
					"for example an `hr-***` route ID for `HttpApiRoute`. Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "The ID of the environment that the resource is authorized in. An explicit empty " +
					"string is not a valid value: leave the attribute unset to have the server derive it. " +
					"It is only sent on creation and is recovered from the rule's environment info on " +
					"refresh; when the rule carries no environment info the JSON import form restores it " +
					"explicitly. Changes to this field trigger replacement.",
				Validators: []validator.String{
					// The create-body guard used to silently swallow an explicit
					// empty string — omitting environmentId from the request —
					// so the server derived one and the read-back disagreed with
					// the plan ("inconsistent result after apply"). LengthAtLeast
					// skips null and unknown, so leaving the attribute unset keeps
					// the server-derivation path while the explicit empty form
					// fails configuration validation before any request is sent.
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					// An omitted Optional+Computed ForceNew attribute is planned
					// as unknown; carrying the prior state over keeps the update
					// in place instead of replacing the rule.
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"parent_resource_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "The ID of the parent resource, for example the HTTP API that a route belongs to. " +
					"An explicit empty string is not a valid value: leave the attribute unset to have the " +
					"server derive it. It is only sent on creation and is recovered from the rule on " +
					"refresh; a response that omits it keeps the configured value, and the JSON import " +
					"form restores it when the response of the adopted rule omits it. When left unset the " +
					"server derives the parent resource and echoes it back, so the attribute absorbs that " +
					"value instead of forcing a replacement. Changes to this field trigger replacement.",
				Validators: []validator.String{
					// Same shape as environment_id: the explicit empty string used
					// to be swallowed by the create-body guard and the derived
					// read-back value then disagreed with the plan. The validator
					// skips null and unknown, so omission keeps the
					// server-derivation path.
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					// An omitted Optional+Computed ForceNew attribute is planned
					// as unknown; carrying the prior state over keeps the update
					// in place instead of replacing the rule.
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"resources": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "The set of authorized resources; in the MCP Tool scenario this is the set of tool " +
					"names. It is the only updatable attribute: changes dispatch UpdateAuthorizationRule. " +
					"An explicit empty set is not a valid value — creation and update both reject it " +
					"with a diagnostic; leave the attribute unset to have the server derive the " +
					"authorized set. The set is recovered from the rule on refresh; a " +
					"response that omits it keeps the configured value. When left unset the server derives " +
					"the authorized set and echoes it back, so the attribute absorbs that value instead of " +
					"planning a clearing update.",
				PlanModifiers: []planmodifier.Set{
					// An omitted Optional+Computed attribute is planned as
					// unknown; carrying the prior state over keeps the update
					// from trying to clear the server-assigned set.
					setplanmodifier.UseStateForUnknown(),
				},
			},
			"expire_mode": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "The expiration mode of the authorization rule. Valid values: `LongTerm` (the only " +
					"mode currently supported). An explicit empty string is not a valid value: leave the " +
					"attribute unset and the server assigns the default mode. Changes to this field " +
					"trigger replacement.",
				Validators: []validator.String{
					// An explicit empty expireMode used to be swallowed by the
					// create-body guard, but the server rejects the omission of
					// the field itself with InvalidParameter, so the empty form
					// only ever produced a remote error. The validator skips null
					// and unknown, so omission keeps its semantics.
					stringvalidator.LengthAtLeast(1),
					// LongTerm is the only mode the deployed service accepts:
					// the APIG contract marks it the sole valid expire mode, and
					// a create carrying ShortTerm fails with
					// InvalidParameter.WithValue. Validators only see the
					// configured value, so the create-side guard below still
					// catches a prior-state value a refresh backfilled from a
					// rule created with an unsupported mode.
					stringvalidator.OneOf("LongTerm"),
				},
				PlanModifiers: []planmodifier.String{
					// An omitted Optional+Computed ForceNew attribute is planned
					// as unknown; carrying the prior state over keeps the update
					// in place instead of replacing the rule.
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			// expire_timestamp is Computed-only: the deployed service does not
			// honor a client-sent expireTimestamp for LongTerm rules — it
			// stamps its own far-future sentinel (roughly now + 100 years) on
			// the rule and returns that value from
			// QueryConsumerAuthorizationRules (observed in ACC 106321), so an
			// Optional attribute whose explicit configuration disagreed with
			// the stamped value failed apply with "Provider produced
			// inconsistent result after apply", and RequiresReplace then
			// re-sent the same ignored value on every apply without
			// converging (R-REQ-04). Reading the value only — the server owns
			// it — keeps the read-back authoritative, and UseStateForUnknown
			// carries the stamped value over update plans so the rule updates
			// resources in place instead of being replaced (ACC 43611).
			"expire_timestamp": schema.Int64Attribute{
				Computed: true,
				Description: "The expiration time of the authorization rule, in milliseconds, as stamped by the " +
					"server: a LongTerm rule carries a far-future timestamp the service assigns itself, and a " +
					"client-sent value is not honored while only `LongTerm` is a valid expire_mode.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"expire_status": schema.StringAttribute{
				Computed:    true,
				Description: "The expiration status of the authorization rule.",
			},
			"deploy_status": schema.StringAttribute{
				Computed:    true,
				Description: "The deployment status of the API in the current environment.",
			},
			"create_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation timestamp of the authorization rule, in milliseconds.",
			},
			"update_timestamp": schema.Int64Attribute{
				Computed:    true,
				Description: "The update timestamp of the authorization rule, in milliseconds.",
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

// ModifyPlan keeps a replacement from replaying the old rule's derived
// context onto the new rule (the F-07 line). The Optional+Computed write
// attributes — environment_id, parent_resource_id, resources and expire_mode
// — carry UseStateForUnknown, which copies the prior state
// into every plan, a replacement plan included: a rule replaced because any
// RequiresReplace attribute changed — the identity triple principal/
// resource_type/resource_id, or environment_id, parent_resource_id or
// expire_mode — would then carry the old rule's derived
// environment into the CreateConsumerAuthorizationRules body, and the
// mismatch answers InvalidParameter.WithValue (observed: requestId
// 01A29DF6-8C76-582C-85DD-58DF26ABE2DD) whose operator remedy — delete and
// recreate — drops the authorization in between. Attribute plan modifiers
// have already run by the time this hook sees the plan, so resetting an
// attribute here is the last word on its planned value: an attribute the
// configuration leaves unset goes back to unknown, the create body omits it
// and the server derives it for the new rule; a configured value is never
// touched, and without a replacement the carried state still spares the
// rule an unnecessary reset.
func (r *consumerAuthorizationRuleResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// On create there is no prior state to copy: an omitted attribute stays
	// unknown and Create already omits it from the request body.
	if req.State.Raw.IsNull() {
		return
	}
	// On destroy the plan is null; there is nothing to modify and reading a
	// null plan into the model raises a Value Conversion Error.
	if req.Plan.Raw.IsNull() {
		return
	}

	var plan, state, config consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reset, changed := consumerAuthorizationRuleResetDerivedForReplacement(config, plan, state)
	if !changed {
		return
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, reset)...)
}

// consumerAuthorizationRuleResetDerivedForReplacement resets the
// service-derived attributes the configuration leaves unset when any of the
// schema's RequiresReplace attributes — consumer_id, consumer_group_id, resource_type,
// resource_id, environment_id, parent_resource_id or expire_mode — changes
// between the plan and the state, which is what triggers the replacement.
// The identity triple alone is not the whole trigger: a replacement raised
// by an environment_id change with the identity unchanged destroys the old
// rule just as surely, so the carried derived context is just as stale.
// The derived values of the old rule describe the old rule's
// context; the new rule's context is what the server derives them from.
// expire_timestamp is Computed-only, so it never triggers a replacement and
// has no configured value to reset. It is a pure function of its inputs so
// the reset semantics stay unit-testable without a client.
func consumerAuthorizationRuleResetDerivedForReplacement(config, plan, state consumerAuthorizationRuleResourceModel) (consumerAuthorizationRuleResourceModel, bool) {
	if plan.ConsumerId.IsNull() == state.ConsumerId.IsNull() &&
		plan.ConsumerGroupId.IsNull() == state.ConsumerGroupId.IsNull() &&
		!consumerAuthorizationRuleAttrReplaced(config.ConsumerId, plan.ConsumerId, state.ConsumerId) &&
		!consumerAuthorizationRuleAttrReplaced(config.ConsumerGroupId, plan.ConsumerGroupId, state.ConsumerGroupId) &&
		!consumerAuthorizationRuleAttrReplaced(config.ResourceType, plan.ResourceType, state.ResourceType) &&
		!consumerAuthorizationRuleAttrReplaced(config.ResourceId, plan.ResourceId, state.ResourceId) &&
		!consumerAuthorizationRuleAttrReplaced(config.EnvironmentId, plan.EnvironmentId, state.EnvironmentId) &&
		!consumerAuthorizationRuleAttrReplaced(config.ParentResourceId, plan.ParentResourceId, state.ParentResourceId) &&
		!consumerAuthorizationRuleAttrReplaced(config.ExpireMode, plan.ExpireMode, state.ExpireMode) {
		return plan, false
	}
	changed := false
	if config.EnvironmentId.IsNull() {
		plan.EnvironmentId = types.StringUnknown()
		changed = true
	}
	if config.ParentResourceId.IsNull() {
		plan.ParentResourceId = types.StringUnknown()
		changed = true
	}
	if config.Resources.IsNull() {
		plan.Resources = types.SetUnknown(types.StringType)
		changed = true
	}
	if config.ExpireMode.IsNull() {
		plan.ExpireMode = types.StringUnknown()
		changed = true
	}
	return plan, changed
}

// consumerAuthorizationRuleAttrReplaced reports whether a planned value marks
// the plan for replacement the way an attribute-level RequiresReplace does.
// The plain shape is a known, non-null planned value that differs from the
// state — a change the configuration states always produces a known planned
// value. The second shape is a configured attribute whose planned value is
// still unknown because the referenced resource is itself being replaced —
// an upstream alicloud_apig_route or alicloud_apig_consumer replacement
// leaves resource_id or consumer_id (known after apply) — which trips
// RequiresReplace against a known prior value just the same; the old shape
// returned false there, so the derived attributes kept the old rule's
// carried state values through the replacement plan instead of planning
// (known after apply) (271065976). An attribute the configuration leaves
// unset plans as the prior state value (UseStateForUnknown) or as unknown
// when the state itself is null, and neither of those is a change.
func consumerAuthorizationRuleAttrReplaced(config, plan, state attr.Value) bool {
	if plan == nil || plan.IsNull() {
		return false
	}
	if !plan.IsUnknown() {
		return !plan.Equal(state)
	}
	return config != nil && !config.IsNull() &&
		state != nil && !state.IsNull() && !state.IsUnknown()
}

func (r *consumerAuthorizationRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A write attribute the configuration declares but whose planned value is
	// still unknown at apply time cannot be carried by the create request:
	// the body would omit it and the server would derive a value the
	// configuration never asked for, so the apply fails with every
	// unresolved field named — the Update path holds the same line for the
	// resources set, the only updatable attribute. A null configuration
	// legitimately leaves the value unknown: that is the server-derivation
	// path Create relies on.
	var config consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(consumerAuthorizationRuleConfiguredWriteUnknownDiags(config, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The Update path already rejects clearing the resources set with a
	// diagnostic (UpdateAuthorizationRule answers an empty request array with
	// ErrInvalidParameterWithEmpty); Create holds the same line: an explicit
	// empty set is a configuration error, not a request for the server to
	// derive the authorized values — that is what leaving the attribute unset
	// means. The create-body guard below used to treat the empty set as an
	// omission, so the server derived the resources and the read-back then
	// disagreed with the plan.
	planResources, resourcesDiags := consumerAuthorizationRuleResourcesValues(ctx, plan.Resources)
	resp.Diagnostics.Append(resourcesDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.Resources.IsNull() && !plan.Resources.IsUnknown() && len(planResources) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: empty resources", consumerAuthorizationRuleTypeName),
			"CreateConsumerAuthorizationRules rejects an explicitly empty resources set; leave resources unset so the server derives the authorized values, or provide at least one resource id.",
		)
		return
	}
	// The schema's OneOf validator rejects an explicitly configured
	// non-LongTerm expire_mode at plan time, but it only sees the configured
	// value: a refresh can backfill an unsupported mode (for example
	// ShortTerm) into the state of a rule that predates this provider, and
	// UseStateForUnknown then carries it into a replacement plan. Sending
	// that mode to CreateConsumerAuthorizationRules would only produce a
	// remote InvalidParameter.WithValue, so the create fails locally with
	// an actionable diagnostic instead.
	if v := plan.ExpireMode; !v.IsNull() && !v.IsUnknown() && v.ValueString() != consumerAuthorizationRuleExpireModeLongTerm {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: unsupported expire_mode", consumerAuthorizationRuleTypeName),
			fmt.Sprintf("CreateConsumerAuthorizationRules only accepts expire_mode %q, got %q. If the value came from the state of an imported rule, the rule was created with an expire mode this provider does not support.", consumerAuthorizationRuleExpireModeLongTerm, v.ValueString()),
		)
		return
	}

	principal, err := newAuthorizationPrincipal(plan.ConsumerId.ValueString(), plan.ConsumerGroupId.ValueString())
	if err != nil || plan.ConsumerId.IsUnknown() || plan.ConsumerGroupId.IsUnknown() {
		resp.Diagnostics.AddError("Invalid authorization principal", "Exactly one of consumer_id and consumer_group_id must be known and non-empty at apply.")
		return
	}

	// CreateConsumerAuthorizationRules posts an array of rules; one terraform
	// resource maps to a single entry of that array.
	identifier := map[string]interface{}{
		"resourceId": plan.ResourceId.ValueString(),
	}
	if v := plan.EnvironmentId; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		identifier["environmentId"] = v.ValueString()
	}
	if v := plan.ParentResourceId; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		identifier["parentResourceId"] = v.ValueString()
	}
	if len(planResources) > 0 {
		identifier["resources"] = planResources
	}
	rule := map[string]interface{}{
		principal.apiKey():   principal.id,
		"principalType":      principal.kind(),
		"resourceType":       plan.ResourceType.ValueString(),
		"resourceIdentifier": identifier,
	}
	if v := plan.ExpireMode; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		rule["expireMode"] = v.ValueString()
	}
	// expireTimestamp is deliberately absent from the create body: the
	// deployed service does not honor a client-sent value for LongTerm rules
	// (R-REQ-04), and the attribute is Computed-only so the plan never
	// carries one anyway.
	body := map[string]interface{}{
		"authorizationRules": []interface{}{rule},
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, consumerAuthorizationRuleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One operation deadline spans the create's three phases — the POST, the
	// id recovery and the read-back — so the whole apply stays inside a
	// single create timeout instead of each phase spending its own; the old
	// shape let a create run up to three times the budget in the worst case
	// (271065902). The derived context also reaches the listing walk through
	// recoverConsumerAuthorizationRuleId and describeConsumerAuthorizationRule:
	// RetryWithPolicy runs each closure in its own goroutine and abandons an
	// attempt that outlives the budget without cancelling the context it was
	// handed, so a walk that only ever saw the uncanceled outer context kept
	// paging in the background after the caller had already returned — the
	// data source already derives a scan context for exactly this reason, and
	// the resource side now holds the same line.
	opCtx, cancelOp := context.WithTimeout(ctx, operationTimeout)
	defer cancelOp()

	action := "/v1/authorization-rules"
	// dispatchStart bounds the window in which a rule the recovery walk
	// finds could have been committed by this apply: a found rule whose
	// createTimestamp predates the dispatch of the first POST (beyond a
	// small clock-skew allowance) existed before this apply, so the takeover
	// gate below refuses to adopt it (R-ERR-03).
	dispatchStart := time.Now()
	// The closures record whether any attempt of this retry loop dispatched
	// its request, and whether any attempt ended with an unknown write
	// outcome. RetryWithPolicy awaits each attempt before launching the
	// next, so the flags are written by at most one goroutine at a time; the
	// atomics keep the records race-clean for an attempt that is abandoned
	// at the deadline and completes after the loop has returned (a late true
	// only widens the takeover to a write that may have committed, which is
	// the side the flags guard).
	var requestAttempted atomic.Bool
	var unknownOutcomeAttempt atomic.Bool
	createPolicy := consumerAuthorizationRuleCreatePolicy
	if principal.group {
		// No client token identifies the creator of a group rule. Do not replay
		// ambiguous writes or infer ownership from a concurrent grant.
		createPolicy = helper.NonIdempotentWritePolicy()
	}
	response, err := helper.RetryWithPolicy(opCtx, r.Meta().GetRetryTimeout(operationTimeout), createPolicy, func() (map[string]interface{}, error) {
		// The context check runs before the dispatch flag is stored, so a
		// loop-top context error observes requestAttempted=false — the
		// classifier reads that as a definite never-dispatched failure.
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		requestAttempted.Store(true)
		resp, callErr := r.Meta().RoaWithContext(opCtx, "POST", "APIG", "2024-03-27", action, nil, nil, body)
		// The call was dispatched, so this attempt's error is classified
		// with requestAttempted=true.
		if callErr != nil && consumerAuthorizationRuleIsWriteOutcomeUnknown(callErr, true) {
			unknownOutcomeAttempt.Store(true)
		}
		return resp, callErr
	})
	logs.AddDebug(action, response, body)
	if principal.group && err == nil {
		err = consumerGroupConsumerResponseError(response, action)
	}
	if principal.group && err != nil {
		resp.Diagnostics.AddError("Creating consumer group authorization rule", fmt.Sprintf("CreateConsumerAuthorizationRules failed: %s. Check the group rules before retrying. To adopt an existing rule use terraform import with %s:<rule_id>.", err, principal))
		return
	}
	ruleId := ""
	// The typed 409 the deployed service answers a duplicate create with —
	// the consumer is already authorized for the resource. Most often it is
	// the committed write of an earlier attempt of this very resource whose
	// response was lost (a 5xx the write budget replayed, a transport
	// failure, a crashed apply): those applies ended with no state, so every
	// later create of the same rule would meet the conflict forever. The
	// takeover below resolves it by the business key instead.
	conflict := err != nil && consumerAuthorizationRuleIsConflict(err)
	// A 409 answered without any unknown-outcome attempt behind it is the
	// very first POST being rejected: the rule existed before this apply —
	// created manually or managed by another state — because no attempt of
	// this apply could have committed it (271065876). Taking such a rule
	// over silently would leave it dual-managed: a later destroy or replace
	// of this resource would remove a rule this apply never created. The
	// takeover below stays reserved for the 409 that follows an
	// unknown-outcome attempt — the replayed write this apply itself may
	// have committed — so the first-POST conflict fails with the import hint
	// instead.
	if conflict && !unknownOutcomeAttempt.Load() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: conflicting consumer authorization rule", consumerAuthorizationRuleTypeName),
			fmt.Sprintf("CreateConsumerAuthorizationRules was rejected with the conflict the service answers when the consumer is already authorized for the resource, and no attempt of this apply had an unknown write outcome, so the conflicting rule already existed before this apply: nothing was changed. Remove the conflicting rule on the server, or adopt the existing rule into this resource's state with terraform import (see the import section; the JSON import form restores context the response omits) and apply again. Original error: %s",
				err.Error()),
		)
		return
	}
	// A definite rejection — a 4xx the server answered with, or a failure
	// from before the request was dispatched — proves nothing was committed,
	// so the create fails as-is. Every other terminal error (a 5xx the write
	// budget exhausted, a transport failure, a timeout, an abandoned attempt)
	// leaves the write outcome unknown: the server may have committed the
	// rule while the response was lost, so the create walks the id recovery
	// below before deciding failure instead of leaving an untracked rule
	// behind (270211498). A committed rule is also what the next apply's
	// create would meet as a 409, so the recovery doubles as the takeover of
	// the same lost write.
	writeOutcomeUnknown := err != nil && !conflict && consumerAuthorizationRuleIsWriteOutcomeUnknown(err, requestAttempted.Load())
	// R-ERR-02 (F-08): the retry loop's history matters as much as its final
	// error. The write policy replays the POST, so an earlier attempt can
	// have ended with an unknown outcome (a 5xx) while the final error is a
	// definite 4xx rejection — yet the earlier attempt may still have
	// committed the rule. The recovery scan must therefore run whenever any
	// attempt of the loop ended unknown, not only when the final error did,
	// or the committed write of the earlier attempt stays untracked (the
	// old code skipped the scan entirely for that shape and reported only
	// the definite 4xx).
	recoverEarlierUnknown := err != nil && !conflict && !writeOutcomeUnknown && unknownOutcomeAttempt.Load()
	if err != nil && !conflict && !writeOutcomeUnknown && !recoverEarlierUnknown {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateConsumerAuthorizationRules", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, consumerAuthorizationRuleTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// The contract declares data.consumerAuthorizationRuleIds as an array of
	// created ids; the switch accepts a plain string as well so a contract
	// drift degrades into a readable diagnostic instead of a panic.
	var rawRuleIds interface{}
	var jsonpathErr error
	if err == nil {
		rawRuleIds, jsonpathErr = jsonpath.Get("$.data.consumerAuthorizationRuleIds", response)
		if jsonpathErr == nil {
			switch v := rawRuleIds.(type) {
			case []interface{}:
				if principal.group {
					if len(v) == 1 {
						ruleId, _ = v[0].(string)
					}
				} else if len(v) > 0 {
					ruleId = fmt.Sprint(v[0])
				}
			case string:
				ruleId = v
			}
		}
	}
	if principal.group && (consumerGroupConsumerIdentifierError(ruleId) != nil || ruleId == "<nil>" || ruleId == consumerAuthorizationRuleUnresolvedId) {
		resp.Diagnostics.AddError("Unconfirmed consumer group authorization rule", fmt.Sprintf("CreateConsumerAuthorizationRules returned no usable rule ID. Check the group rules and import any grant created using %s:<rule_id>.", principal))
		return
	}
	if ruleId == "" || ruleId == "<nil>" {
		// A create that ends without a usable id must not orphan the rule it
		// describes: without a SetId the apply ends with no state while the
		// rule exists remotely, and the next apply's create can leave an
		// untracked duplicate behind (269456750). This covers three shapes —
		// a 2xx create whose id cannot be read, the 409 conflict of a rule
		// that already exists, and a terminal write error whose outcome is
		// unknown (270211498): the server may have committed the rule while
		// the response was lost. The rule stays recoverable — the create
		// body's resourceType and identifier are what the service keys the
		// rule by — so the completed listing walk can match the rule and
		// restore its id, mirroring the consumer_group create-id recovery.
		// The recovery polls inside the create timeout to cover the same
		// eventual-consistency window as the read-back below, and the re-asks
		// are bounded like Read's refresh (consumerAuthorizationRuleNotFoundBudget):
		// a real 5xx or a transport failure would otherwise re-walk the whole
		// listing for the entire create budget when no rule can appear
		// (271065876); a recovery that fails surfaces the original outcome so
		// the apply stays diagnosable. The walk runs under the operation
		// context so the deadline spans the POST, this recovery and the
		// read-back below as one budget (271065902).
		recoverBudget := consumerAuthorizationRuleNotFoundBudget{}
		recoverDeadline := time.Now().Add(operationTimeout)
		// The recovery returns the matched listing entry as well: its
		// createTimestamp is the commit evidence the takeover gate below
		// demands, so a pre-existing rule with the same business key is not
		// silently adopted (R-ERR-03).
		recoveredResult, recoverErr := helper.RetryWithPolicy(opCtx, operationTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
			return recoverBudget.retryable(err, recoverDeadline)
		}), func() (consumerAuthorizationRuleResolved, error) {
			recovered, object, recoverErr := r.recoverConsumerAuthorizationRuleId(opCtx, principal, rule["resourceType"].(string), identifier)
			recoverBudget.record(recoverErr)
			return consumerAuthorizationRuleResolved{ruleId: recovered, object: object}, recoverErr
		})
		recovered, recoveredObject := recoveredResult.ruleId, recoveredResult.object
		if recoverErr == nil && recovered != "" && recovered != "<nil>" {
			ruleId = recovered
			if conflict {
				// The same commit-evidence gate the unknown-outcome branch
				// applies below (271383492): a 409 by itself does not say this
				// apply created the conflicting rule — the consumer may
				// already have been authorized for the resource by a rule
				// created manually or managed by another state, and a replayed
				// create whose first attempt never reached the server can hit
				// a conflict against such a pre-existing rule. The takeover
				// demands the found rule's createTimestamp inside this
				// apply's dispatch window; without that evidence the apply
				// errors and nothing is tracked, mirroring the first-POST
				// conflict refusal above.
				if consumerAuthorizationRuleCreatedDuringApply(recoveredObject, dispatchStart) {
					resp.Diagnostics.Append(diag.NewWarningDiagnostic(
						fmt.Sprintf("Creating %s: taking over the conflicting consumer authorization rule", consumerAuthorizationRuleTypeName),
						fmt.Sprintf("CreateConsumerAuthorizationRules was rejected with the conflict the service answers when the consumer is already authorized for the resource — most often the committed write of an earlier create attempt whose response was lost; the id %q was recovered from QueryConsumerAuthorizationRules by matching the create identifier %v of resourceType %s, and its createTimestamp falls inside this apply's dispatch window, so this resource takes the existing rule over and tracks it with the composite id %s:%s.",
							recovered, identifier, rule["resourceType"], principal, recovered),
					))
				} else {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Creating %s: refusing to take over a pre-existing consumer authorization rule", consumerAuthorizationRuleTypeName),
						fmt.Sprintf("CreateConsumerAuthorizationRules was rejected with the conflict the service answers when the consumer is already authorized for the resource, and a rule matching the create identifier %v of resourceType %s was found in QueryConsumerAuthorizationRules, but its createTimestamp shows the rule existed before this apply was dispatched, so this apply did not create it and the rule is not taken over: nothing was changed; remove the rule on the server, or adopt it into this resource's state with terraform import using the composite id %s:%s (see the import section) and apply again. Original error: %s",
							identifier, rule["resourceType"], principal, recovered, err.Error()),
					)
					return
				}
			} else if writeOutcomeUnknown || recoverEarlierUnknown {
				// R-ERR-03 (F-07): a matching rule alone does not prove this
				// apply created it — the listing may already have contained a
				// rule with the same business key (created manually or managed
				// by another state). The takeover requires commit evidence:
				// the found rule's createTimestamp must fall inside this
				// apply's dispatch window, with a small clock-skew allowance.
				if consumerAuthorizationRuleCreatedDuringApply(recoveredObject, dispatchStart) {
					resp.Diagnostics.Append(diag.NewWarningDiagnostic(
						fmt.Sprintf("Creating %s: taking over the rule committed by the failed write", consumerAuthorizationRuleTypeName),
						fmt.Sprintf("CreateConsumerAuthorizationRules ended with %s while an attempt of this apply had an unknown write outcome, and a rule matching the create identifier %v of resourceType %s was found in QueryConsumerAuthorizationRules with a createTimestamp inside this apply's dispatch window, so the rule that attempt committed is taken over and tracked with the composite id %s:%s instead of being left untracked.",
							err.Error(), identifier, rule["resourceType"], principal, recovered),
					))
				} else {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Creating %s: refusing to take over a pre-existing consumer authorization rule", consumerAuthorizationRuleTypeName),
						fmt.Sprintf("CreateConsumerAuthorizationRules ended with %s while an attempt of this apply had an unknown write outcome, and QueryConsumerAuthorizationRules found a rule matching the create identifier %v of resourceType %s, but its createTimestamp shows the rule existed before this apply was dispatched, so this apply may not have created it and the rule is not taken over: nothing was tracked. Remove the rule on the server, or adopt it into this resource's state with terraform import using the composite id %s:%s (see the import section) and apply again. Original error: %s",
							err.Error(), identifier, rule["resourceType"], principal, recovered, err.Error()),
					)
					return
				}
			} else {
				resp.Diagnostics.Append(diag.NewWarningDiagnostic(
					fmt.Sprintf("Creating %s: recovering the consumer authorization rule id", consumerAuthorizationRuleTypeName),
					fmt.Sprintf("The CreateConsumerAuthorizationRules response carried no usable consumerAuthorizationRuleId (got %v); the id %q was recovered from QueryConsumerAuthorizationRules by matching the create identifier %v of resourceType %s, so the rule is tracked with the composite id %s:%s and stays manageable.",
						rawRuleIds, recovered, identifier, rule["resourceType"], principal, recovered),
				))
			}
		} else {
			if recoverErr != nil {
				logs.AddDebug("recovering the consumer authorization rule id", nil, map[string]interface{}{"error": recoverErr.Error()})
			}
			if conflict {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: resolving the conflicting consumer authorization rule", consumerAuthorizationRuleTypeName),
					fmt.Sprintf("CreateConsumerAuthorizationRules was rejected with the conflict the service answers when the consumer is already authorized for the resource, and no rule matching the create identifier %v of resourceType %s was found in QueryConsumerAuthorizationRules, so the existing rule cannot be taken over: nothing was changed; remove the conflicting rule on the server or import it once its id is known, then apply again. Original error: %s",
						identifier, rule["resourceType"], err.Error()),
				)
				return
			}
			if writeOutcomeUnknown {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: confirming the consumer authorization rule after the failed write", consumerAuthorizationRuleTypeName),
					fmt.Sprintf("CreateConsumerAuthorizationRules failed with an error whose write outcome is unknown (%s), and no rule matching the create identifier %v of resourceType %s was found in QueryConsumerAuthorizationRules within the create budget, so nothing was tracked: if the server had committed the rule, the next apply's create is rejected with the conflict the import hint names — import the rule once its id is known (see the import section), or remove it on the server, then apply again. Original error: %s",
						err.Error(), identifier, rule["resourceType"], err.Error()),
				)
				return
			}
			if recoverEarlierUnknown {
				// R-ERR-02 (F-08): the loop ended with a definite rejection,
				// but an earlier attempt ended unknown, so the report carries
				// the definite error the caller needs to see while naming the
				// earlier unknown attempt's unresolved commit risk.
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling CreateConsumerAuthorizationRules", consumerAuthorizationRuleTypeName),
					fmt.Sprintf("CreateConsumerAuthorizationRules was rejected with a definite error (%s) after an earlier attempt of the same apply ended with an unknown write outcome, and no rule matching the create identifier %v of resourceType %s was found in QueryConsumerAuthorizationRules within the create budget, so nothing was tracked: if that earlier attempt had committed the rule, the next apply's create is rejected with the conflict the import hint names — import the rule once its id is known (see the import section), or remove it on the server, then apply again. Original error: %s",
						err.Error(), identifier, rule["resourceType"], err.Error()),
				)
				return
			}
			// F-10 (OP-ORPHAN): the 2xx confirmed the commit, but neither the
			// response nor the recovery walk named the rule. The state keeps
			// a recoverable identity instead of nothing: the composite id
			// carries the unresolved sentinel and the business key — the
			// consumer, resourceType, resourceId and the known create
			// context — is written alongside it, so Read, Update and Delete
			// resolve the real rule by walking the listing with that key
			// instead of leaving an untracked orphan. The error diagnostic
			// fails the apply, and Terraform taints the recorded resource:
			// the next apply destroys it (Delete resolves the sentinel and
			// removes the rule) and recreates in place.
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(fmt.Sprintf("%s:%s", principal, consumerAuthorizationRuleUnresolvedId)))...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("consumer_id"), plan.ConsumerId)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_type"), plan.ResourceType)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_id"), plan.ResourceId)...)
			if v := plan.EnvironmentId; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("environment_id"), v)...)
			}
			if v := plan.ParentResourceId; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("parent_resource_id"), v)...)
			}
			if v := plan.ExpireMode; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("expire_mode"), v)...)
			}
			if !plan.Resources.IsNull() && !plan.Resources.IsUnknown() {
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resources"), plan.Resources)...)
			}
			readErr := jsonpathErr
			if readErr == nil {
				readErr = fmt.Errorf("consumerAuthorizationRuleIds is missing or empty in the CreateConsumerAuthorizationRules response, got %v", rawRuleIds)
			}
			// The recovery's own failure — a broken listing entry, an
			// unscannable listing — is why the id could not be restored, so it
			// rides along instead of staying in the debug log: the operator
			// sees the actual blocker of the retry the diagnostic suggests.
			if recoverErr != nil {
				readErr = fmt.Errorf("%s; the id recovery by the create identifier also failed: %s", readErr.Error(), recoverErr.Error())
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading $.data.consumerAuthorizationRuleIds", consumerAuthorizationRuleTypeName),
				errs.WrapErrorf(readErr, errs.FailedGetAttributeMsg, consumerAuthorizationRuleTypeName, "$.data.consumerAuthorizationRuleIds", response).Error(),
			)
			return
		}
	}
	id := fmt.Sprintf("%s:%s", principal, ruleId)

	// The read-back walks a listing filtered by principal, so a freshly
	// created rule can be absent from it for a while (eventual consistency) —
	// unlike the sibling consumer_group read, which GETs the id directly. A
	// plain not-found here would taint a rule that exists remotely, and the
	// next apply's destroy+create could then leave an untracked duplicate
	// behind. DefaultReadPolicy does not retry NotFound, so the extra
	// predicate makes only the not-found class retryable inside the create
	// timeout — bounded like Read's refresh (consumerAuthorizationRuleNotFoundBudget)
	// and under the same operation context so the create budget spans the
	// POST, the id recovery and this read-back as one deadline (271065902);
	// every other error still fails immediately.
	readBackBudget := consumerAuthorizationRuleNotFoundBudget{}
	readBackDeadline := time.Now().Add(operationTimeout)
	object, err := helper.RetryWithPolicy(opCtx, operationTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
		return readBackBudget.retryable(err, readBackDeadline)
	}), func() (map[string]interface{}, error) {
		object, walkErr := r.describeConsumerAuthorizationRule(opCtx, principal, ruleId)
		readBackBudget.record(walkErr)
		return object, walkErr
	})
	if err != nil {
		// Keep the created ID in state so the rule stays trackable even when
		// the read-back fails; Terraform marks the resource as tainted.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling QueryConsumerAuthorizationRules", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := consumerAuthorizationRuleState(ctx, object, principal, ruleId, &plan)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		// The rule already exists remotely: keep the composite id in state so it
		// stays trackable (Terraform marks it tainted) instead of being orphaned,
		// mirroring the read-back failure path above.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return
	}
	// resources is write-only in the published contract, and the read-back
	// happens immediately after the create echoed the request: the plan's
	// known configured list is what the server was just asked to store, so it
	// stays authoritative for the applied state (write-what-you-planned) — a
	// listing that lags or a response that omits the array cannot rewrite the
	// attribute behind the plan and fail the apply with an
	// inconsistent-result error. The Read/refresh path is untouched: there
	// the response is the only source.
	if !plan.Resources.IsNull() && !plan.Resources.IsUnknown() {
		model.Resources = plan.Resources
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerAuthorizationRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	principal, ruleId, err := consumerAuthorizationRuleParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing id", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	// The refresh deserves bounded patience (269456735): the listing filters
	// by principal, so it can lag behind a just-created or
	// just-deleted rule, and a single un-retried miss would remove the state
	// of a rule that exists remotely. The re-check is bounded three over
	// (consumerAuthorizationRuleNotFoundBudget): the API-level not-found is
	// re-asked at most consumerAuthorizationRuleApiNotFoundRechecks times —
	// a consumer deleted outside Terraform would otherwise keep the refresh
	// (terraform plan) retrying the not-found for the whole read budget — the
	// completed-walk miss is re-asked at most consumerAuthorizationRuleRefreshRechecks
	// times — the budget check alone would re-walk a large listing for the
	// whole five minute default before removing the state of a genuinely
	// deleted rule — and the re-ask only happens while the remaining budget
	// covers the read policy's first backoff; every other error — an
	// unscannable listing, a 4xx/5xx — fails the refresh as-is, and the
	// sentinel that survives the bounds still removes the state. The walk
	// runs under a scan context with the same deadline, so a refresh whose
	// budget expires stops walking pages in the background instead of
	// leaking a goroutine that keeps paging (271065902).
	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, consumerAuthorizationRuleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancelOp := context.WithTimeout(ctx, readTimeout)
	defer cancelOp()
	readDeadline := time.Now().Add(readTimeout)
	// A create that committed the rule but could not name it leaves the
	// sentinel composite id in state (OP-ORPHAN/F-10): the refresh resolves
	// it by walking the listing with the business key stored alongside the
	// sentinel, under the same bounded not-found budget as the plain read —
	// a just-committed rule can be absent from the listing for a while, and
	// removing the state of a rule that exists remotely would break the
	// destroy-and-recreate convergence the sentinel exists for. A completed
	// walk without a match removes the state: the rule is gone, so the next
	// apply recreates it.
	if ruleId == consumerAuthorizationRuleUnresolvedId {
		resolveBudget := consumerAuthorizationRuleNotFoundBudget{}
		resolvedResult, resolveErr := helper.RetryWithPolicy(opCtx, readTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
			return resolveBudget.retryable(err, readDeadline)
		}), func() (consumerAuthorizationRuleResolved, error) {
			resolvedId, object, resolveErr := r.resolveUnresolvedConsumerAuthorizationRuleId(opCtx, state, principal)
			resolveBudget.record(resolveErr)
			return consumerAuthorizationRuleResolved{ruleId: resolvedId, object: object}, resolveErr
		})
		if resolveErr != nil {
			if consumerAuthorizationRuleIsNotFound(resolveErr) {
				resp.State.RemoveResource(ctx)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: resolving the unresolved rule id", consumerAuthorizationRuleTypeName),
				errs.WrapErrorf(resolveErr, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		ruleId = resolvedResult.ruleId
		model, diags := consumerAuthorizationRuleState(ctx, resolvedResult.object, principal, ruleId, &state)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
		return
	}
	readBudget := consumerAuthorizationRuleNotFoundBudget{}
	object, err := helper.RetryWithPolicy(opCtx, readTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
		return readBudget.retryable(err, readDeadline)
	}), func() (map[string]interface{}, error) {
		object, walkErr := r.describeConsumerAuthorizationRule(opCtx, principal, ruleId)
		readBudget.record(walkErr)
		return object, walkErr
	})
	if err != nil {
		if consumerAuthorizationRuleIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling QueryConsumerAuthorizationRules", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Build and validate the complete model before writing state: a
	// contract-drifted response must fail the refresh instead of replacing the
	// configured ForceNew values with empty ones.
	model, diags := consumerAuthorizationRuleState(ctx, object, principal, ruleId, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerAuthorizationRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// The configuration decides what an unknown planned resources value means
	// (271378029): a configuration that declares resources while its value is
	// still unknown is a genuinely unresolved reference, while a configuration
	// that omits the attribute leaves the plan to UseStateForUnknown — an
	// unknown value there means the prior state carried no value either, so
	// the update has no resources change to send and must not fail before the
	// read-back (a timeouts-only change used to die on this gate).
	var config consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	principal, ruleId, err := consumerAuthorizationRuleParseId(id)
	if err != nil {
		// The framework persists the planned state when an update errors, and
		// the plan's pure Computed attributes normalize to null; the prior
		// state is what keeps the rule trackable, mirroring the read-back's
		// not-found path (271378035).
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing id", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "UpdateAuthorizationRule", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// UpdateAuthorizationRule only accepts the resources set; every other
	// attribute is create-only and modelled as RequiresReplace. Clearing the
	// set is rejected by the API itself (ErrInvalidParameterWithEmpty), so it
	// fails with an explicit diagnostic instead of a remote error. The guard
	// matches Create's: an explicit known empty set is a configuration error
	// regardless of the prior state — when state.Resources is also empty the
	// old state-dependent form let the update through as a silent no-op that
	// reported success without touching the remote rule. An unset attribute,
	// by contrast, carries its prior value into the plan (UseStateForUnknown),
	// so it never reaches this branch.
	planResources, resourcesDiags := consumerAuthorizationRuleResourcesValues(ctx, plan.Resources)
	resp.Diagnostics.Append(resourcesDiags...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}
	if !plan.Resources.IsNull() && !plan.Resources.IsUnknown() && len(planResources) == 0 {
		// Restoring the prior state keeps the recorded rule on the values the
		// server still holds: the framework would otherwise persist the
		// planned (empty) value and the next apply would treat the rule as
		// already cleared (271378035).
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: clearing resources", consumerAuthorizationRuleTypeName),
			"UpdateAuthorizationRule rejects an empty resources set (ErrInvalidParameterWithEmpty); remove the rule and recreate it instead of clearing resources.",
		)
		return
	}
	// resources is the only attribute UpdateAuthorizationRule accepts, so an
	// update plan whose declared resources are still unknown cannot be sent:
	// the old shape fell through the len(planResources) > 0 branch, skipped
	// the PUT entirely and reported success without touching the remote rule.
	// UseStateForUnknown carries the prior state into the plan whenever the
	// configuration omits the attribute, and Terraform resolves cross-resource
	// references before the apply reaches this resource, so an unknown value
	// behind a declared configuration genuinely could not be resolved — a
	// failure with an explicit diagnostic, not a silent no-op. An unknown
	// value behind an omitted configuration is the no-change case above: the
	// PUT is skipped and the read-back still refreshes the rule (271378029).
	if plan.Resources.IsUnknown() && !config.Resources.IsNull() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unresolved resources", consumerAuthorizationRuleTypeName),
			"the planned resources set is still unknown at apply time, and UpdateAuthorizationRule only accepts the resources set, so the update cannot be dispatched without it; resolve the referenced value or set resources explicitly.",
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, consumerAuthorizationRuleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}
	// The PUT and the read-back share one operation-level deadline, the
	// mirror of Create's: RetryWithPolicy abandons an attempt at its own
	// budget without cancelling the context the closure holds, so a read-back
	// walk launched on the outer ctx would keep paging in the background
	// after the update budget expires (271065902). The scan context carries
	// the deadline into walkConsumerAuthorizationRules, whose per-page
	// attempts and retries all observe it.
	opCtx, cancelOp := context.WithTimeout(ctx, operationTimeout)
	defer cancelOp()

	// A tainted create can leave the sentinel composite id in state
	// (OP-ORPHAN/F-10): resolve it before dispatching so the PUT and the
	// read-back address the real rule, under the same bounded not-found
	// budget as the read-back — the rule was committed before the create
	// failed, so the listing can simply lag. A completed walk without a
	// match means the rule is gone; the update keeps the prior state and
	// fails with an explicit diagnostic, and the next refresh removes the
	// state so the apply can recreate.
	if ruleId == consumerAuthorizationRuleUnresolvedId {
		resolveBudget := consumerAuthorizationRuleNotFoundBudget{}
		resolveDeadline := time.Now().Add(operationTimeout)
		resolvedResult, resolveErr := helper.RetryWithPolicy(opCtx, operationTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
			return resolveBudget.retryable(err, resolveDeadline)
		}), func() (consumerAuthorizationRuleResolved, error) {
			// The guard keeps the resolver from dispatching a walk on an
			// operation context the caller already cancelled (the PUT this
			// resolution paves the way for must not be attempted either way).
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return consumerAuthorizationRuleResolved{}, ctxErr
			}
			resolvedId, object, resolveErr := r.resolveUnresolvedConsumerAuthorizationRuleId(opCtx, state, principal)
			resolveBudget.record(resolveErr)
			return consumerAuthorizationRuleResolved{ruleId: resolvedId, object: object}, resolveErr
		})
		if resolveErr != nil {
			if consumerAuthorizationRuleIsNotFound(resolveErr) {
				resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: unresolved rule not found", consumerAuthorizationRuleTypeName),
					fmt.Sprintf("The rule of consumer %s recorded by the failed create (id %s) is no longer found in QueryConsumerAuthorizationRules, so the update cannot address it; the prior state is kept and the next refresh removes it once Read confirms it is gone.",
						principal, id),
				)
				return
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: resolving the unresolved rule id", consumerAuthorizationRuleTypeName),
				errs.WrapErrorf(resolveErr, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		ruleId = resolvedResult.ruleId
		id = fmt.Sprintf("%s:%s", principal, ruleId)
	}

	// The PUT is dispatched on an actual change, not on the plan merely
	// holding elements (271378029): a plan whose resources equal the prior
	// state — the shape every timeouts-only update produces, since
	// UseStateForUnknown copies the prior value into an omitted attribute —
	// must not re-send a content-identical PUT the server would answer with
	// success while nothing changed. Set equality is by membership, matching
	// the attribute's semantics. A plan that is null (attribute omitted, no
	// prior value) or still unknown (omitted above) is likewise not a change.
	resourcesChanged := !plan.Resources.IsNull() && !plan.Resources.IsUnknown() && !plan.Resources.Equal(state.Resources)
	if resourcesChanged {
		action := fmt.Sprintf("/v1/authorization-rules/%s", url.PathEscape(ruleId))
		// UpdateAuthorizationRule is idempotent, so the default write policy
		// applies and the SDK autoRetry stays off: the policy — not the SDK —
		// owns the retry decision.
		body := map[string]interface{}{"resources": planResources}
		response, err := helper.RetryWithPolicy(opCtx, r.Meta().GetRetryTimeout(operationTimeout), consumerAuthorizationRuleWritePolicy, func() (map[string]interface{}, error) {
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return r.Meta().RoaWithContext(opCtx, "PUT", "APIG", "2024-03-27", action, nil, nil, body)
		})
		logs.AddDebug(action, response, body)
		if err != nil {
			// The prior state is restored: the plan's Computed attributes
			// normalize to null when an update errors, and a half-answered PUT
			// must not leave the rule recorded with less than it had
			// (271378035).
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateAuthorizationRule", consumerAuthorizationRuleTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// The read-back holds the same bounded patience as Create's and Read's
	// (269456735): a listing that lags behind the just-written rule must be
	// retried inside the update timeout before the update is failed. Like
	// Read's refresh, the re-check is bounded three over
	// (consumerAuthorizationRuleNotFoundBudget): the API-level not-found is
	// re-asked at most consumerAuthorizationRuleApiNotFoundRechecks times, the
	// completed-walk miss is re-asked at most
	// consumerAuthorizationRuleRefreshRechecks times, and only while the
	// remaining update budget covers the read policy's first backoff; every
	// other error — an unscannable listing, a 4xx/5xx — fails the read-back
	// as-is.
	updateDeadline := time.Now().Add(operationTimeout)
	updateBudget := consumerAuthorizationRuleNotFoundBudget{}
	object, err := helper.RetryWithPolicy(opCtx, operationTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
		return updateBudget.retryable(err, updateDeadline)
	}), func() (map[string]interface{}, error) {
		object, walkErr := r.describeConsumerAuthorizationRule(opCtx, principal, ruleId)
		updateBudget.record(walkErr)
		return object, walkErr
	})
	if err != nil {
		if consumerAuthorizationRuleIsNotFound(err) {
			// The framework pre-populates resp.State with the planned state,
			// and a returned error would persist that plan: the pure Computed
			// attributes are unknown in an update plan and normalize to null.
			// Setting the prior state explicitly is what actually keeps the
			// rule trackable — Update must never remove the resource from
			// state — and the next refresh confirms the absence through the
			// normal Read path instead.
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: rule not found during read-back", consumerAuthorizationRuleTypeName),
				fmt.Sprintf("UpdateAuthorizationRule succeeded for rule %s of consumer %s (id %s), but the follow-up QueryConsumerAuthorizationRules no longer finds the rule; it may have been deleted concurrently. The prior state is kept so the rule stays trackable, and the next refresh will remove it once Read confirms it is gone.",
					ruleId, principal, id),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after update: calling QueryConsumerAuthorizationRules", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// The prior state — not the plan — is the fallback source for the pure
	// Computed attributes (principal_type, expire_status, deploy_status, the
	// timestamps): without UseStateForUnknown they stay unknown in an update
	// plan, so a plan-sourced fallback would never fire and those attributes
	// would normalize to null whenever the response omits them (271065976).
	model, diags := consumerAuthorizationRuleState(ctx, object, principal, ruleId, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Same as Create's read-back: the update just wrote the planned set (or
	// intentionally sent nothing because the plan matched the prior state), so
	// a known planned resources value stays authoritative for the applied
	// state instead of being rewritten by a lagging listing response. The
	// Read/refresh path is untouched: there the response is the only source.
	if !plan.Resources.IsNull() && !plan.Resources.IsUnknown() {
		model.Resources = plan.Resources
	}
	// R-FW-04 (F-13): an update plan with no timeouts block in the
	// configuration leaves the object known-but-empty (UseStateForUnknown
	// does not carry a block the configuration dropped), so the plan value
	// stays authoritative whenever it is known — the old null-and-unknown
	// gate skipped it, and consumerAuthorizationRuleState's state-sourced
	// backfill re-added the prior block, which the framework then rejected
	// as an inconsistent result (.timeouts: was absent, but now present).
	if !plan.Timeouts.IsUnknown() {
		model.Timeouts = plan.Timeouts
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *consumerAuthorizationRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state consumerAuthorizationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}
	// RemoveConsumerAuthorizationRule addresses the rule directly rather than
	// through the consumer-scoped path.
	principal, ruleId, err := consumerAuthorizationRuleParseId(id)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing id", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "RemoveConsumerAuthorizationRule", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, consumerAuthorizationRuleTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A tainted create can leave the sentinel composite id in state
	// (OP-ORPHAN/F-10): resolve it before dispatching so the
	// RemoveConsumerAuthorizationRule addresses the real rule, walking the
	// listing with the stored business key. A completed walk without a match
	// means the rule is already gone — the delete succeeds, which is exactly
	// the destroy-and-recreate convergence the sentinel exists for. The
	// resolution holds the same bounded patience as Read's refresh, Update's
	// sentinel resolution and Create's recovery walk (271378023): the rule the
	// sentinel stands for was committed before the create failed, so the
	// listing can simply lag behind it, and a single completed walk is no
	// more proof of a stable absence here than there — without the re-walk a
	// lagging listing made the delete report success while the remote rule
	// survived as an orphan. The re-asks stay bounded by
	// consumerAuthorizationRuleNotFoundBudget within the delete timeout, so a
	// real 5xx or transport failure still fails the delete as-is instead of
	// re-walking the listing for the whole budget.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	if ruleId == consumerAuthorizationRuleUnresolvedId {
		resolveBudget := consumerAuthorizationRuleNotFoundBudget{}
		resolvedResult, resolveErr := helper.RetryWithPolicy(opCtx, operationTimeout, consumerAuthorizationRuleReadPolicy.WithExtraRetryable(func(err error) bool {
			return resolveBudget.retryable(err, deadline)
		}), func() (consumerAuthorizationRuleResolved, error) {
			// The guard keeps the resolver from dispatching a walk on a
			// context the caller already cancelled (the delete it paves the
			// way for must not be attempted either way).
			if ctxErr := opCtx.Err(); ctxErr != nil {
				return consumerAuthorizationRuleResolved{}, ctxErr
			}
			resolvedId, object, resolveErr := r.resolveUnresolvedConsumerAuthorizationRuleId(opCtx, state, principal)
			resolveBudget.record(resolveErr)
			return consumerAuthorizationRuleResolved{ruleId: resolvedId, object: object}, resolveErr
		})
		if resolveErr != nil {
			if consumerAuthorizationRuleIsNotFound(resolveErr) {
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: resolving the unresolved rule id", consumerAuthorizationRuleTypeName),
				errs.WrapErrorf(resolveErr, errs.DefaultErrorMsg, id, "QueryConsumerAuthorizationRules", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		ruleId = resolvedResult.ruleId
	}

	action := fmt.Sprintf("/v1/authorization-rules/%s", url.PathEscape(ruleId))
	// RemoveConsumerAuthorizationRule is idempotent; a NotFound verdict — the
	// typed 404 or either business code the not-found mapping accepts — means
	// the rule is already gone, so the closure maps it to success and the
	// delete finishes without dispatching further requests. The listing walk
	// otherwise only backs the read side and the sentinel resolution above.
	response, err := helper.RetryWithPolicy(opCtx, r.Meta().GetRetryTimeout(time.Until(deadline)), consumerAuthorizationRuleWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		resp, callErr := r.Meta().RoaWithContext(opCtx, "DELETE", "APIG", "2024-03-27", action, nil, nil, nil)
		if consumerAuthorizationRuleIsNotFound(callErr) {
			// The authorization rule is already gone: treat the delete as done.
			return resp, nil
		}
		return resp, callErr
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if consumerAuthorizationRuleIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling RemoveConsumerAuthorizationRule", consumerAuthorizationRuleTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

// ImportState accepts two forms.
//
// The plain form is `<consumerId>:<ruleId>` or `group:<consumerGroupId>:<ruleId>`. The post-import refresh recovers environment_id, parent_resource_id and resources from the QueryConsumerAuthorizationRules response, so a configuration that then sets those ForceNew fields keeps the adopted rule in place.
//
// The JSON form restores context that the response omits explicitly:
//
//	{"consumer_id":"...","rule_id":"...","environment_id":"...","parent_resource_id":"...","resources":["..."]}
//
// One principal ID and rule_id are required; the remaining keys are optional. Every key is validated — unknown keys are rejected so a typo cannot silently drop context, string keys must be strings and resources must be a list of strings without duplicates, matching the set semantics of the attribute. The rule's existence is still verified by the post-import refresh, and the refresh keeps the environmentId the API returns ahead of the imported one.
func (r *consumerAuthorizationRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.HasPrefix(strings.TrimSpace(req.ID), "{") {
		importInfo, importDiags := consumerAuthorizationRuleImportInfoFromID(req.ID)
		resp.Diagnostics.Append(importDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
		principal, err := newAuthorizationPrincipal(importInfo.ConsumerId, importInfo.ConsumerGroupId)
		if err != nil || consumerGroupConsumerIdentifierError(importInfo.RuleId) != nil || importInfo.RuleId == consumerAuthorizationRuleUnresolvedId {
			resp.Diagnostics.AddError("Invalid authorization rule import", "Specify a valid consumer_id or consumer_group_id and a valid rule_id.")
			return
		}
		id := fmt.Sprintf("%s:%s", principal, importInfo.RuleId)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
		if resp.Diagnostics.HasError() {
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(principal.attribute()), principal.id)...)
		if importInfo.EnvironmentId != "" {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("environment_id"), importInfo.EnvironmentId)...)
		}
		if importInfo.ParentResourceId != "" {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("parent_resource_id"), importInfo.ParentResourceId)...)
		}
		if len(importInfo.Resources) > 0 {
			elements := make([]attr.Value, 0, len(importInfo.Resources))
			seen := make(map[string]struct{}, len(importInfo.Resources))
			for _, value := range importInfo.Resources {
				if _, duplicate := seen[value]; duplicate {
					resp.Diagnostics.AddError(
						fmt.Sprintf("Importing %s", consumerAuthorizationRuleTypeName),
						fmt.Sprintf("resources contains the duplicate element %q; the attribute is a set, so an element may appear only once", value),
					)
					return
				}
				seen[value] = struct{}{}
				elements = append(elements, types.StringValue(value))
			}
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resources"), types.SetValueMust(types.StringType, elements))...)
		}
		return
	}
	// The plain form validates the composite id here so a malformed import id
	// fails at the boundary instead of inside the first refresh.
	principal, ruleId, err := consumerAuthorizationRuleParseId(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s", consumerAuthorizationRuleTypeName),
			err.Error(),
		)
		return
	}
	if ruleId == consumerAuthorizationRuleUnresolvedId {
		resp.Diagnostics.AddError("Invalid authorization rule import", "The internal unresolved marker is not a rule ID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), fmt.Sprintf("%s:%s", principal, ruleId))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(principal.attribute()), principal.id)...)
}

// consumerAuthorizationRuleWalkNotFound is the sentinel a completed listing
// walk reports when no item matches: only a short terminal page completes a
// walk, so the miss is what the listing currently says about the rule. The
// not-found mapping recognizes the sentinel by type, and the retry wrappers
// of the update read-back, the create-id recovery and the refresh make it
// retryable inside the caller's budget to ride out eventual consistency —
// the listing lags behind a just-created or just-deleted rule regardless of
// how many pages the walk visited, so a completed multi-page walk is no more
// proof of a stable absence than a single-page one; only the budget bounds
// how long the caller keeps re-asking. The walk's other failures — the scan
// limit, a stuck pagination — are plain errors so they never masquerade as
// absence.
type consumerAuthorizationRuleWalkNotFound struct {
	consumerId string
	target     string
}

func (e *consumerAuthorizationRuleWalkNotFound) Error() string {
	return fmt.Sprintf("no authorization rule of consumer %s matches %s in the completed authorization rules listing", e.consumerId, e.target)
}

// walkConsumerAuthorizationRules walks the QueryConsumerAuthorizationRules
// pages of the consumer and returns the first item match accepts. The read
// filters by principal — not by resourceId or resourceType — so the
// returned item also backs the drift detection of the ForceNew attributes.
//
// The scan distinguishes proof from absence of proof. A short page is the
// server's terminal signal that the listing is complete, so a rule missing
// from every page of a completed walk is reported through the
// consumerAuthorizationRuleWalkNotFound sentinel, which the not-found mapping
// recognizes. A walk that cannot complete — a full page holding no rule the
// scan has not already seen, a listing still full at the terminator page
// (page consumerAuthorizationRulesScanLimitPages+1, R-ERR-03/F-05), or a
// broken data.items entry
// (not an object, or carrying no usable consumerAuthorizationRuleId) — proves
// nothing about the rule's existence: exhausted pages are NOT evidence of
// deletion, so those outcomes
// surface as explicit errors and the caller fails the refresh (or the update
// read-back) instead of removing the state. The consumer-facing data source
// walks the same pagination under the same shared bounds and the same
// terminal rule: only a short page completes a walk, a full page of pure
// repeats fails the read with an explicit error, and a listing that stays
// full past the scan limit fails it too — an unscannable listing fails both
// sides, so the data source never returns a partial result as the whole list,
// exactly as this lookup never reports a live rule as deleted.
func (r *consumerAuthorizationRuleResource) walkConsumerAuthorizationRules(ctx context.Context, principal authorizationPrincipal, target string, match func(item map[string]interface{}) bool) (map[string]interface{}, error) {
	action := "/v1/authorization-rules"
	deadline, _ := ctx.Deadline()
	// The walk stays bounded: a server that ignores pageSize or keeps
	// returning full pages cannot turn the lookup into an infinite loop, but
	// reaching the bound fails the lookup instead of reporting the rule as
	// deleted.
	seen := make(map[string]bool)
	for pageNumber := 1; ; pageNumber++ {
		// Page 1001 is requested as the terminator (R-ERR-03/F-05): a listing
		// of exactly 1000 full pages holds exactly 50,000 rules — the
		// published bound — and judging it over-limit without asking page
		// 1001 would refuse a scannable listing. A short or empty page 1001
		// completes the walk below; only a page 1001 that is itself full
		// proves the listing spans more than the bound and is unscannable.
		if pageNumber > consumerAuthorizationRulesScanLimitPages+1 {
			return nil, fmt.Errorf("the authorization rules of consumer %s span more than %d pages of %d rules (page %d was still full), which is beyond the scan limit, so the existence of %s cannot be confirmed and the scan refuses to report it as deleted",
				principal, consumerAuthorizationRulesScanLimitPages, consumerAuthorizationRulesPageSize, consumerAuthorizationRulesScanLimitPages+1, target)
		}
		query := map[string]*string{
			principal.apiKey(): helper.StringPointer(principal.id),
			"pageNumber":       helper.StringPointer(strconv.Itoa(pageNumber)),
			"pageSize":         helper.StringPointer(strconv.Itoa(consumerAuthorizationRulesPageSize)),
		}
		query["principalType"] = helper.StringPointer(principal.kind())
		// Each page dispatches through RoaWithContext so the shared read policy —
		// not the SDK — owns the retry decision, and the page response is
		// returned by the closure instead of leaking through a shared variable.
		response, err := helper.RetryWithPolicy(ctx, r.Meta().GetRetryTimeout(time.Until(deadline)), consumerAuthorizationRuleReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return r.Meta().RoaWithContext(ctx, "GET", "APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			return nil, err
		}
		pageItems, err := consumerAuthorizationRulesPageItems(response)
		if err != nil {
			return nil, err
		}
		// A rule is matched the first time the scan meets it: a server that
		// repeats pages cannot turn one missing rule into a deletion, and a
		// full page of pure repeats proves the pagination is stuck.
		//
		// A broken entry — not an object, or carrying no usable
		// consumerAuthorizationRuleId — is not evidence the target is absent
		// either: the entry the scan cannot identify may be the target itself,
		// so the walk fails the lookup instead of letting a completed listing
		// stand as a deletion proof, mirroring the data source's per-entry
		// contract validation (270211503). The refresh then reports the error
		// and keeps the state, and the create-id recovery fails with a
		// diagnostic the next apply can retry once the listing is healthy.
		fresh := 0
		for index, raw := range pageItems {
			object, ok := raw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("data.items entry %d of the authorization rules of consumer %s is not an object (%T), so the listing contract is broken and the scan refuses to treat %s as deleted",
					index, principal, raw, target)
			}
			pageRuleId := fmt.Sprint(object["consumerAuthorizationRuleId"])
			if pageRuleId == "" || pageRuleId == "<nil>" {
				return nil, fmt.Errorf("data.items entry %d of the authorization rules of consumer %s carries no usable consumerAuthorizationRuleId (got %v), so the rule cannot be identified and the scan refuses to treat %s as deleted",
					index, principal, object["consumerAuthorizationRuleId"], target)
			}
			if seen[pageRuleId] {
				continue
			}
			seen[pageRuleId] = true
			fresh++
			if match(object) {
				if !principal.matches(object) {
					return nil, fmt.Errorf("QueryConsumerAuthorizationRules returned rule %s outside the requested principal %s", pageRuleId, principal)
				}
				return object, nil
			}
		}
		// A short page is the server's terminal signal: the listing is
		// complete, so the miss is reported through the sentinel.
		if len(pageItems) < consumerAuthorizationRulesPageSize {
			break
		}
		// A full page without a single rule the scan has not already seen: the
		// pagination is not advancing, so the listing cannot be completed.
		if fresh == 0 {
			return nil, fmt.Errorf("the server pagination for the authorization rules of consumer %s is not advancing: page %d is full yet holds no rule the scan has not already seen, so the existence of %s cannot be confirmed and the scan refuses to report it as deleted",
				principal, pageNumber, target)
		}
	}
	return nil, &consumerAuthorizationRuleWalkNotFound{consumerId: principal.String(), target: target}
}

// describeConsumerAuthorizationRule walks the consumer's authorization rules
// and returns the item whose consumerAuthorizationRuleId matches. A completed
// walk without the rule reports the shared not-found sentinel.
func (r *consumerAuthorizationRuleResource) describeConsumerAuthorizationRule(ctx context.Context, principal authorizationPrincipal, ruleId string) (map[string]interface{}, error) {
	return r.walkConsumerAuthorizationRules(ctx, principal, fmt.Sprintf("rule id %s", ruleId), func(item map[string]interface{}) bool {
		return fmt.Sprint(item["consumerAuthorizationRuleId"]) == ruleId
	})
}

// recoverConsumerAuthorizationRuleId walks the consumer's authorization rules
// and returns the id and the listing item of the rule that matches the create
// body's resourceType and resource identifier. It backs the create-id recovery
// (269456750): a 2xx CreateConsumerAuthorizationRules response that carries no
// usable consumerAuthorizationRuleId must not orphan the rule the server just
// created, and the create identifier is what the service keys the rule by, so
// the completed listing can restore the id exactly the way the plain refresh
// recovers the ForceNew context from the item. The item itself is returned so
// the caller can gate the takeover on the rule's createTimestamp — a matching
// rule alone does not prove this apply created it (R-ERR-03/F-07).
func (r *consumerAuthorizationRuleResource) recoverConsumerAuthorizationRuleId(ctx context.Context, principal authorizationPrincipal, resourceType string, identifier map[string]interface{}) (string, map[string]interface{}, error) {
	object, err := r.walkConsumerAuthorizationRules(ctx, principal,
		fmt.Sprintf("the create identifier %v of resourceType %s", identifier, resourceType),
		func(item map[string]interface{}) bool {
			return consumerAuthorizationRuleMatchesIdentifier(item, resourceType, identifier)
		})
	if err != nil {
		return "", nil, err
	}
	ruleId := fmt.Sprint(object["consumerAuthorizationRuleId"])
	if ruleId == "" || ruleId == "<nil>" {
		return "", nil, fmt.Errorf("the authorization rule of consumer %s matching the create identifier %v carries no usable consumerAuthorizationRuleId (got %v)",
			principal, identifier, object["consumerAuthorizationRuleId"])
	}
	return ruleId, object, nil
}

// consumerAuthorizationRuleResolved is the pair the id recovery and the
// sentinel resolution produce — the matched rule's id and the listing entry
// it was matched from. helper.RetryWithPolicy only accepts a single value
// besides the error, so the pair travels through the retry loop as this
// struct.
type consumerAuthorizationRuleResolved struct {
	ruleId string
	object map[string]interface{}
}

// resolveUnresolvedConsumerAuthorizationRuleId resolves the sentinel composite
// id a committed-but-unnamed create left in state (OP-ORPHAN/F-10): it walks
// the consumer's authorization rules with the business key stored alongside
// the sentinel and returns the matched rule's id and item. A completed walk
// without a match reports the shared walk not-found sentinel, which Read maps
// to state removal and Delete maps to success.
func (r *consumerAuthorizationRuleResource) resolveUnresolvedConsumerAuthorizationRuleId(ctx context.Context, state consumerAuthorizationRuleResourceModel, principal authorizationPrincipal) (string, map[string]interface{}, error) {
	var resources []string
	if !state.Resources.IsNull() && !state.Resources.IsUnknown() {
		elements, diags := consumerAuthorizationRuleResourcesValues(ctx, state.Resources)
		if diags.HasError() {
			return "", nil, fmt.Errorf("the stored resources of the unresolved authorization rule of consumer %s cannot be read back", principal)
		}
		resources = elements
	}
	identifier := map[string]interface{}{
		"resourceId": state.ResourceId.ValueString(),
	}
	if v := state.EnvironmentId; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		identifier["environmentId"] = v.ValueString()
	}
	if v := state.ParentResourceId; !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		identifier["parentResourceId"] = v.ValueString()
	}
	if len(resources) > 0 {
		identifier["resources"] = resources
	}
	resourceType := state.ResourceType.ValueString()
	return r.recoverConsumerAuthorizationRuleId(ctx, principal, resourceType, identifier)
}

// consumerAuthorizationRuleMatchesIdentifier reports whether one listing item
// is the rule the create body described. The resourceType and resourceId are
// exact matches — they are required in the create body. The remaining fields
// are write-only request context the deployed service echoes on the item, so
// each is compared only when the item actually carries it: an item that
// echoes a different environment, parent resource or resources set is
// demonstrably a different rule, while an item that omits them gives no
// evidence either way and stays a candidate.
func consumerAuthorizationRuleMatchesIdentifier(item map[string]interface{}, resourceType string, identifier map[string]interface{}) bool {
	itemResourceType := consumerAuthorizationRuleString(item["resourceType"])
	if itemResourceType.IsNull() || itemResourceType.ValueString() != resourceType {
		return false
	}
	itemResourceId := consumerAuthorizationRuleString(item["resourceId"])
	if itemResourceId.IsNull() || itemResourceId.ValueString() != identifier["resourceId"] {
		return false
	}
	if identifierEnvironmentId, ok := identifier["environmentId"].(string); ok && identifierEnvironmentId != "" {
		if itemEnvironmentId := consumerAuthorizationRuleItemEnvironmentId(item); itemEnvironmentId != "" && itemEnvironmentId != identifierEnvironmentId {
			return false
		}
	}
	if identifierParentResourceId, ok := identifier["parentResourceId"].(string); ok && identifierParentResourceId != "" {
		if itemParentResourceId := consumerAuthorizationRuleString(item["parentResourceId"]); !itemParentResourceId.IsNull() && itemParentResourceId.ValueString() != identifierParentResourceId {
			return false
		}
	}
	if identifierResources, ok := identifier["resources"].([]string); ok && len(identifierResources) > 0 {
		if raw, present := item["resources"]; present && raw != nil {
			elements, ok := raw.([]interface{})
			if !ok {
				return false
			}
			itemResources := make([]string, 0, len(elements))
			for _, element := range elements {
				value, ok := element.(string)
				if !ok {
					return false
				}
				itemResources = append(itemResources, value)
			}
			if !consumerAuthorizationRuleSameElements(identifierResources, itemResources) {
				return false
			}
		}
	}
	return true
}

// consumerAuthorizationRuleItemEnvironmentId reads the environmentId a
// listing item carries, through the same three-level fallback the state
// mapping uses: the item's environmentInfo, the top-level echo of the create
// identifier, and the environment of the route the item authorizes.
func consumerAuthorizationRuleItemEnvironmentId(item map[string]interface{}) string {
	if environmentInfo, ok := item["environmentInfo"].(map[string]interface{}); ok {
		if v := consumerAuthorizationRuleString(environmentInfo["environmentId"]); !v.IsNull() {
			return v.ValueString()
		}
	}
	if v := consumerAuthorizationRuleString(item["environmentId"]); !v.IsNull() {
		return v.ValueString()
	}
	return consumerAuthorizationRuleRouteEnvironmentId(item).ValueString()
}

// consumerAuthorizationRuleSameElements compares two string slices as
// multisets, so a reordered resources echo still matches the create body.
func consumerAuthorizationRuleSameElements(want, got []string) bool {
	if len(want) != len(got) {
		return false
	}
	counts := make(map[string]int, len(want))
	for _, value := range want {
		counts[value]++
	}
	for _, value := range got {
		counts[value]--
		if counts[value] < 0 {
			return false
		}
	}
	return true
}

// Preserve <consumer_id>:<rule_id> for existing state. The explicit group
// tag also identifies the query scope on import and after a failed read-back.
type authorizationPrincipal struct {
	id    string
	group bool
}

func newAuthorizationPrincipal(consumerID, groupID string) (authorizationPrincipal, error) {
	if (consumerID == "") == (groupID == "") {
		return authorizationPrincipal{}, fmt.Errorf("specify exactly one of consumer_id and consumer_group_id")
	}
	p := authorizationPrincipal{id: consumerID}
	if groupID != "" {
		p = authorizationPrincipal{id: groupID, group: true}
	}
	return p, consumerGroupConsumerIdentifierError(p.id)
}

func (p authorizationPrincipal) String() string {
	if p.group {
		return "group:" + p.id
	}
	return p.id
}

func (p authorizationPrincipal) apiKey() string {
	if p.group {
		return "consumerGroupId"
	}
	return "consumerId"
}

func (p authorizationPrincipal) attribute() string {
	if p.group {
		return "consumer_group_id"
	}
	return "consumer_id"
}

func (p authorizationPrincipal) kind() string {
	if p.group {
		return "ConsumerGroup"
	}
	return "Consumer"
}

func (p authorizationPrincipal) matches(item map[string]interface{}) bool {
	if kind, _ := item["principalType"].(string); kind != "" && kind != p.kind() {
		return false
	}
	// QueryConsumerAuthorizationRules can return the principal only in
	// consumerGroupInfo or consumerInfo. Never let a nested ID override a
	// conflicting top-level ID, including during individual grant recovery.
	group, _ := item["consumerGroupInfo"].(map[string]interface{})
	groupID, _ := item["consumerGroupId"].(string)
	nestedGroupID, _ := group["consumerGroupId"].(string)
	if p.group {
		return (groupID == p.id || nestedGroupID == p.id) &&
			(groupID == "" || groupID == p.id) && (nestedGroupID == "" || nestedGroupID == p.id)
	}
	// Older individual listings may omit the consumer identity entirely.
	consumer, _ := item["consumerInfo"].(map[string]interface{})
	id, _ := item["consumerId"].(string)
	nestedID, _ := consumer["consumerId"].(string)
	return groupID == "" && nestedGroupID == "" && (id == "" || id == p.id) && (nestedID == "" || nestedID == p.id)
}

func consumerAuthorizationRuleParseId(id string) (authorizationPrincipal, string, error) {
	parts := strings.Split(id, ":")
	var p authorizationPrincipal
	var ruleID string
	switch {
	case len(parts) == 2:
		p.id, ruleID = parts[0], parts[1]
	case len(parts) == 3 && parts[0] == "group":
		p, ruleID = authorizationPrincipal{id: parts[1], group: true}, parts[2]
	}
	if consumerGroupConsumerIdentifierError(p.id) != nil || consumerGroupConsumerIdentifierError(ruleID) != nil || (p.group && ruleID == consumerAuthorizationRuleUnresolvedId) {
		return authorizationPrincipal{}, "", fmt.Errorf("invalid ConsumerAuthorizationRule id %q, expected <consumer_id>:<rule_id> or group:<consumer_group_id>:<rule_id>", id)
	}
	return p, ruleID, nil
}

// consumerAuthorizationRuleImportInfo carries the import context of the JSON
// form: context that a QueryConsumerAuthorizationRules response omitted and
// that the configuration still needs — the write-only parentResourceId and
// resources set, or the environmentId of a rule that carries no environment
// info. Empty optional fields mean "not supplied"; the import leaves them out
// of the state.
type consumerAuthorizationRuleImportInfo struct {
	ConsumerId       string
	ConsumerGroupId  string
	RuleId           string
	EnvironmentId    string
	ParentResourceId string
	Resources        []string
}

// consumerAuthorizationRuleImportKeys bounds the accepted JSON import keys;
// any other key is rejected so a typo cannot silently drop import context.
var consumerAuthorizationRuleImportKeys = map[string]struct{}{
	"consumer_id":        {},
	"consumer_group_id":  {},
	"rule_id":            {},
	"environment_id":     {},
	"parent_resource_id": {},
	"resources":          {},
}

// consumerAuthorizationRuleImportInfoFromID parses and validates the JSON
// import form. It is pure so the validation matrix is unit-testable without a
// provider or cloud account.
func consumerAuthorizationRuleImportInfoFromID(id string) (consumerAuthorizationRuleImportInfo, diag.Diagnostics) {
	var info consumerAuthorizationRuleImportInfo
	var diags diag.Diagnostics

	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(id), &raw); err != nil {
		return info, append(diags, consumerAuthorizationRuleImportErrorDiagf("the import id is not valid JSON: %s", err))
	}
	for key := range raw {
		if _, ok := consumerAuthorizationRuleImportKeys[key]; !ok {
			return info, append(diags, consumerAuthorizationRuleImportErrorDiagf(
				"unknown import key %q; expected consumer_id, consumer_group_id, rule_id, environment_id, parent_resource_id or resources", key))
		}
	}

	_, group := raw["consumer_group_id"]
	if _, consumer := raw["consumer_id"]; group && consumer {
		return info, append(diags, consumerAuthorizationRuleImportErrorDiagf("specify exactly one of consumer_id and consumer_group_id"))
	}
	if group {
		info.ConsumerGroupId = consumerAuthorizationRuleImportString(raw, "consumer_group_id", true, &diags)
	} else {
		info.ConsumerId = consumerAuthorizationRuleImportString(raw, "consumer_id", true, &diags)
	}
	info.RuleId = consumerAuthorizationRuleImportString(raw, "rule_id", true, &diags)
	if diags.HasError() {
		return info, diags
	}

	// The remaining keys are optional: an absent, null or empty value leaves
	// the corresponding field unset instead of failing the import.
	info.EnvironmentId = consumerAuthorizationRuleImportString(raw, "environment_id", false, &diags)
	info.ParentResourceId = consumerAuthorizationRuleImportString(raw, "parent_resource_id", false, &diags)
	if rawResources, ok := raw["resources"]; ok && rawResources != nil {
		elements, ok := rawResources.([]interface{})
		if !ok {
			return info, append(diags, consumerAuthorizationRuleImportErrorDiagf(
				"resources must be a list of strings, got %T", rawResources))
		}
		for _, element := range elements {
			value, ok := element.(string)
			if !ok {
				return info, append(diags, consumerAuthorizationRuleImportErrorDiagf(
					"resources must be a list of strings, got a %T element", element))
			}
			info.Resources = append(info.Resources, value)
		}
	}
	return info, diags
}

// consumerAuthorizationRuleImportString extracts one string import key.
// One principal ID and rule_id are required and must not be empty; the optional
// keys accept absent, null or empty values, all of which read as unset.
func consumerAuthorizationRuleImportString(raw map[string]interface{}, key string, required bool, diags *diag.Diagnostics) string {
	value, ok := raw[key]
	if !ok || value == nil {
		if required {
			*diags = append(*diags, consumerAuthorizationRuleImportErrorDiagf("%s is required in the JSON import form", key))
		}
		return ""
	}
	text, ok := value.(string)
	if !ok {
		*diags = append(*diags, consumerAuthorizationRuleImportErrorDiagf("%s must be a string, got %T", key, value))
		return ""
	}
	if required && text == "" {
		*diags = append(*diags, consumerAuthorizationRuleImportErrorDiagf("%s must not be empty", key))
		return ""
	}
	return text
}

// consumerAuthorizationRuleImportErrorDiagf builds a diagnostic for an invalid
// JSON import form.
func consumerAuthorizationRuleImportErrorDiagf(format string, args ...interface{}) diag.Diagnostic {
	return diag.NewErrorDiagnostic(
		fmt.Sprintf("Importing %s", consumerAuthorizationRuleTypeName),
		fmt.Sprintf(format, args...),
	)
}

// consumerAuthorizationRuleIsNotFound recognizes exactly the shapes that
// prove this rule is absent: the business codes that name this rule missing —
// the contract's NotFound.ConsumerAuthorizationRule (270232692; delivered
// however the envelope carries it, including a 2xx body with Code/Message the
// client synthesizes into an SDKError at the default status 200), the
// suffixed NotFound.ConsumerAuthorizationRuleNotFound spelling the
// implementation recorded, and the deployed service's
// DatabaseError.RecordNotFound, verified against the live listing endpoint —
// the typed SDK 404 when the code is absent or the literal "404" (the shape
// the deployed listing endpoint answers a missing rule with), and the
// sentinel the completed listing walk reports (269456721). Anything else
// fails the call as-is — another entity's NotFound.* even on an HTTP 404
// (IsTypedNotFound matches any 404 status regardless of Code, so the code is
// consulted first; 271065927), a plain 4xx/5xx or a message that merely
// contains "not found" establishes nothing about this rule, and treating it
// as absence would remove live state or report successful deletes for rules
// whose fate is unknown. The ComplexError chain is walked manually because
// ComplexError does not implement Unwrap.
func consumerAuthorizationRuleIsNotFound(err error) bool {
	for err != nil {
		var walkErr *consumerAuthorizationRuleWalkNotFound
		if stderrors.As(err, &walkErr) {
			return true
		}
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			code := tea.StringValue(sdkErr.Code)
			switch code {
			case consumerAuthorizationRuleContractNotFoundCode,
				consumerAuthorizationRuleNotFoundCode,
				consumerAuthorizationRuleRecordNotFoundCode:
				return true
			}
			// A code that names another entity — a route 404, a consumer or
			// gateway NotFound.* — stays that entity's error even when the
			// transport answered HTTP 404: errs.IsTypedNotFound matches any
			// 404 status regardless of Code, so consulting it first would
			// short-circuit the whitelist above and let other entities'
			// absences masquerade as this rule's absence (271065927). Only a
			// code-less verdict — or the literal "404" — falls back to the
			// status, which is the shape the deployed listing endpoint
			// actually answers a missing rule with.
			if code == "" || code == "404" {
				return errs.IsTypedNotFound(err)
			}
			return false
		}
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = e.Cause
	}
	return false
}

// consumerAuthorizationRuleIsWalkNotFound reports whether err carries the
// sentinel of a completed listing walk that did not contain the rule. The
// ComplexError chain is walked manually because ComplexError does not
// implement Unwrap.
func consumerAuthorizationRuleIsWalkNotFound(err error) bool {
	for err != nil {
		var walkErr *consumerAuthorizationRuleWalkNotFound
		if stderrors.As(err, &walkErr) {
			return true
		}
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = e.Cause
	}
	return false
}

// consumerAuthorizationRuleRefreshRetryable decides which not-found verdicts
// the refresh, the update read-back and the create recovery re-check inside
// their budget. A typed API-level not-found — the listing endpoint lagging
// behind a just-created or just-deleted rule — is re-asked, but at most
// consumerAuthorizationRuleApiNotFoundRechecks times: a consumer deleted
// outside Terraform would otherwise keep the refresh — `terraform plan` —
// retrying the not-found for the whole read budget (271065902). The sentinel
// of a completed walk is re-checked as well, but under two bounds:
// completedMisses — the number of completed walks that already missed the
// rule — may not exceed consumerAuthorizationRuleRefreshRechecks, and the
// remaining budget must still cover the read policy's first backoff. The
// listing filters by principal, so it can lag behind a fresh write no
// matter how many pages the completed walk visited, and a single un-retried
// miss would remove the state of a rule that exists remotely; but the
// re-check budget alone would keep re-walking a large listing for the whole
// read timeout — the five minute default — before removing the state of a
// genuinely deleted rule, so the walk count bounds the cost as well. A
// sentinel that survives both bounds still removes the state. Everything
// else — the scan limit, a stuck pagination, any other error — is left to
// its own class.
func consumerAuthorizationRuleRefreshRetryable(err error, deadline time.Time, completedMisses, apiNotFoundChecks int) bool {
	if consumerAuthorizationRuleIsWalkNotFound(err) {
		return completedMisses <= consumerAuthorizationRuleRefreshRechecks &&
			time.Until(deadline) >= consumerAuthorizationRuleReadPolicy.InitialBackoff
	}
	if consumerAuthorizationRuleIsNotFound(err) {
		return apiNotFoundChecks <= consumerAuthorizationRuleApiNotFoundRechecks
	}
	return false
}

// consumerAuthorizationRuleNotFoundBudget tracks how many not-found verdicts
// a bounded retry loop has already seen, split by class: the sentinel of a
// completed listing walk that missed the rule, and the API-level not-found
// the listing endpoint answered directly. The loop calls record after every
// failed attempt and retryable for every candidate error, so the caps in
// consumerAuthorizationRuleRefreshRetryable count completed attempts — a cap
// of N permits N+1 total attempts, the first one that answers not-found plus
// N re-asks (271065876, 271065902).
type consumerAuthorizationRuleNotFoundBudget struct {
	completedMisses   int
	apiNotFoundChecks int
}

// record accounts for one attempt's failure by its not-found class. Callers
// run inside the RetryWithPolicy closure; a completed attempt's write is
// published to the retry decision through the channel hand-off, so plain
// counters stay race-free for every attempt the loop actually awaits.
func (b *consumerAuthorizationRuleNotFoundBudget) record(err error) {
	if consumerAuthorizationRuleIsWalkNotFound(err) {
		b.completedMisses++
	} else if consumerAuthorizationRuleIsNotFound(err) {
		b.apiNotFoundChecks++
	}
}

// retryable reports whether one more attempt may answer the same question,
// under the caps and the remaining-budget backoff check.
func (b *consumerAuthorizationRuleNotFoundBudget) retryable(err error, deadline time.Time) bool {
	return consumerAuthorizationRuleRefreshRetryable(err, deadline, b.completedMisses, b.apiNotFoundChecks)
}

// consumerAuthorizationRuleCreatePolicy guards CreateConsumerAuthorizationRules,
// a POST without a client token. The duplicate a retried create could leave
// is closed by the takeover paths in Create instead of by failing the apply
// with no state: a create whose response is lost or carries no usable id is
// recovered from the listing by its business key, and a duplicate the server
// already committed answers the retry with the 409 conflict the same
// recovery resolves, so the standard write budget applies — throttling is
// retried while the timeout lasts, transient transport failures up to three
// times, and a generic 500 once (the loop-history line: a single 5xx used to
// fail the create after one attempt, and an apply whose server-side write had
// committed was left with no state and a create that could never succeed
// again — the replay is also why the create examines the whole loop's
// outcome history, not only the final error, when deciding whether the
// recovery scan must run).
var consumerAuthorizationRuleCreatePolicy = helper.DefaultWritePolicy()

// consumerAuthorizationRuleIsConflict reports whether err is the typed SDK
// 409 the deployed service answers a duplicate CreateConsumerAuthorizationRules
// with — the consumer is already authorized for the resource. The published contract
// documents no error code for the conflict, so the check is the typed status
// (or the literal "409" code) alone; every other error keeps its own class.
// The ComplexError chain is walked manually because ComplexError does not
// implement Unwrap.
func consumerAuthorizationRuleIsConflict(err error) bool {
	for err != nil {
		var sdkErr *tea.SDKError
		if stderrors.As(err, &sdkErr) {
			return tea.IntValue(sdkErr.StatusCode) == 409 || tea.StringValue(sdkErr.Code) == "409"
		}
		e, ok := err.(*errs.ComplexError)
		if !ok {
			return false
		}
		err = e.Cause
	}
	return false
}

// consumerAuthorizationRuleCreatedDuringApply is the commit-evidence gate of
// the create-recovery takeover (R-ERR-03/F-07): it reports whether a listing
// item found by the recovery carries a createTimestamp that falls inside this
// apply's dispatch window, with consumerAuthorizationRuleCreateEvidenceSkew as
// the clock-skew allowance. A rule whose createTimestamp predates the dispatch
// existed before this apply — created manually or managed by another state —
// so a create whose own write failed or went unknown must not take it over. A
// missing or unparseable createTimestamp carries no evidence either way, so it
// does not authorize the takeover.
func consumerAuthorizationRuleCreatedDuringApply(object map[string]interface{}, dispatchStart time.Time) bool {
	created, diags := consumerAuthorizationRuleInt64(object["createTimestamp"], "createTimestamp")
	if diags.HasError() || created.IsNull() || created.ValueInt64() <= 0 {
		return false
	}
	return time.UnixMilli(created.ValueInt64()).After(dispatchStart.Add(-consumerAuthorizationRuleCreateEvidenceSkew))
}

// consumerAuthorizationRuleErrorChain returns the links of err's error chain
// in order. errs.ComplexError does not implement Unwrap, so the chain is
// walked link by link through its Cause field; the walk stops at the first
// link that is not a ComplexError — deeper wrapped causes of that link are
// reached through stderrors.Is/As, which traverse Unwrap chains natively.
func consumerAuthorizationRuleErrorChain(err error) []error {
	chain := make([]error, 0, 4)
	for err != nil {
		chain = append(chain, err)
		e, ok := err.(*errs.ComplexError)
		if !ok {
			break
		}
		err = e.Cause
	}
	return chain
}

// consumerAuthorizationRuleChainIs reports whether any link of err's chain
// matches target under stderrors.Is.
func consumerAuthorizationRuleChainIs(err, target error) bool {
	for _, link := range consumerAuthorizationRuleErrorChain(err) {
		if stderrors.Is(link, target) {
			return true
		}
	}
	return false
}

// consumerAuthorizationRuleChainAs reports whether any link of err's chain
// matches target under stderrors.As.
func consumerAuthorizationRuleChainAs(err error, target interface{}) bool {
	for _, link := range consumerAuthorizationRuleErrorChain(err) {
		if stderrors.As(link, target) {
			return true
		}
	}
	return false
}

// consumerAuthorizationRuleTransportFailureMarkers are the message fragments
// the write-outcome classifier matches when a transport failure surfaces as a
// plain error instead of a typed one: the plain RoaPost path reports a lost
// exchange as a plain error whose text carries the kernel's wording for a
// reset or half-closed connection. Those conditions can only be observed on a
// connection that was established — the request was already in flight — so a
// matching error leaves the write outcome unknown. No marker can describe a
// pre-send failure: the preflight, request-config, dial, certificate and
// TLS-handshake checks run before this fallback, and none of their texts
// (endpoint resolution, credential lookup, dial refused, certificate errors,
// handshake failures) collides with these.
var consumerAuthorizationRuleTransportFailureMarkers = []string{
	"connection reset by peer",
	"broken pipe",
	"unexpected EOF",
}

// consumerAuthorizationRuleHandshakeFailureMarkers are the message fragments
// that identify a TLS handshake-stage failure surfacing as a plain error: a
// timeout while the handshake was still in progress, a peer answering a TLS
// request with a plaintext HTTP response, the record-header mismatch of a
// non-TLS endpoint, and the handshake alerts a refusing peer sends. All of
// them prove the request was never dispatched — the handshake never
// completed — so they classify as a definite failure, not an unknown write
// outcome (271378026). They are checked after the typed certificate errors
// (which carry the same stage) and before the transport-failure markers:
// nothing here can describe a post-send condition, so the two sets cannot
// collide.
var consumerAuthorizationRuleHandshakeFailureMarkers = []string{
	"TLS handshake timeout",
	"tls: handshake timeout",
	"server gave HTTP response to HTTPS client",
	"first record does not look like a TLS handshake",
	"remote error: tls: handshake failure",
}

// consumerAuthorizationRuleChainContainsText reports whether the text of any
// link of err's chain — or of a cause a link carries natively through Unwrap —
// contains one of the markers. The ComplexError links are enumerated by
// consumerAuthorizationRuleErrorChain; each link's deeper non-ComplexError
// causes are reached through stderrors.Unwrap, which returns nil on a
// ComplexError and so naturally stops that link's walk.
func consumerAuthorizationRuleChainContainsText(err error, markers ...string) bool {
	for _, link := range consumerAuthorizationRuleErrorChain(err) {
		for probe := link; probe != nil; probe = stderrors.Unwrap(probe) {
			for _, marker := range markers {
				if strings.Contains(probe.Error(), marker) {
					return true
				}
			}
		}
	}
	return false
}

// consumerAuthorizationRuleIsWriteOutcomeUnknown reports whether a terminal
// CreateConsumerAuthorizationRules error leaves the write outcome unknown —
// the server may have committed the rule while the response was lost — given
// whether the failed attempt had dispatched its request (requestAttempted,
// recorded by the retry closure immediately before the call). A 4xx the
// server answered with (the typed 400 of a rejected body, a 401/403) is a
// definite rejection: the rule was not created, so the create fails without
// spending its budget on a recovery scan. A 2xx the client turned into an
// error is a definite outcome as well — formatError synthesizes an SDKError
// at the default status 200 for a 2xx body that carries a business error, so
// without this exclusion such a rejection would be classified as an unknown
// outcome and send the create into the recovery scan or the conflict
// takeover (271065876).
//
// A failure that proves the request was never dispatched is definite no
// matter its shape: an endpoint, credential or client-initialization failure
// (the preflight and request-config markers of the ROA client), an
// unresolvable host, a refused or proxied dial, a broken TLS record or an
// untrusted certificate — the server never saw the request, so the write
// cannot have committed and the create fails as-is instead of running the
// recovery scan (a credential-stage failure was previously
// classified unknown and dragging the create through the recovery walk).
// This resource calls the plain RoaPost, whose pre-send failures carry no
// marker at all — they are plain errors — so the final fallback is what
// actually classifies them: ClassifyRetryError sorts a plain pre-send error
// as NonRetryable, which this predicate reads as a definite failure.
//
// Everything else — a 5xx the write budget exhausted, a transport failure
// after the request was sent, an aborted in-flight exchange, a timeout —
// cannot prove the write did not commit (270211498), so the create attempts
// the listing recovery before deciding failure. A cancellation or deadline
// the caller observed is unknown only when a request was actually in
// flight: the retry closure checks the operation context before dispatching
// and stores requestAttempted just before the call, so a loop-top context
// error with requestAttempted=false is a definite (never-dispatched)
// failure. The ComplexError chain is walked manually because ComplexError
// does not implement Unwrap.
func consumerAuthorizationRuleIsWriteOutcomeUnknown(err error, requestAttempted bool) bool {
	// No error at all is a definite (successful) outcome, not an unknown one:
	// the call sites treat a nil error before consulting this predicate, but
	// the classifier stays correct on its own for the unit table.
	if err == nil {
		return false
	}
	// A caller-initiated cancellation or an expired deadline only left the
	// outcome unknown when a request was actually dispatched: an exchange
	// aborted in flight may have reached the server and committed, while a
	// context error observed at the loop top — before the call, with
	// requestAttempted still false — proves the request never left.
	if consumerAuthorizationRuleChainIs(err, context.Canceled) {
		return requestAttempted
	}
	if consumerAuthorizationRuleChainIs(err, context.DeadlineExceeded) {
		return requestAttempted
	}
	// Pre-send markers of the ROA client: endpoint resolution, credential
	// lookup or request setup failed before any HTTP exchange. The preflight
	// marker always proves the request was not sent; the request-config
	// marker proves the same for its own failure class (a context error it
	// carries from an in-flight exchange is caught by the checks above,
	// which run first).
	var preflightErr *client.RoaPreflightError
	if consumerAuthorizationRuleChainAs(err, &preflightErr) {
		return false
	}
	var requestConfigErr *client.RoaRequestConfigError
	if consumerAuthorizationRuleChainAs(err, &requestConfigErr) {
		return false
	}
	// Connection setup failures: the server was never reached.
	var dnsErr *net.DNSError
	if consumerAuthorizationRuleChainAs(err, &dnsErr) {
		return false
	}
	var opErr *net.OpError
	if consumerAuthorizationRuleChainAs(err, &opErr) && (opErr.Op == "dial" || opErr.Op == "proxyconnect") {
		return false
	}
	if consumerAuthorizationRuleChainIs(err, syscall.ECONNREFUSED) {
		return false
	}
	var recordHeaderErr tls.RecordHeaderError
	if consumerAuthorizationRuleChainAs(err, &recordHeaderErr) {
		return false
	}
	var certVerifyErr *tls.CertificateVerificationError
	if consumerAuthorizationRuleChainAs(err, &certVerifyErr) {
		return false
	}
	var unknownAuthorityErr x509.UnknownAuthorityError
	if consumerAuthorizationRuleChainAs(err, &unknownAuthorityErr) {
		return false
	}
	var hostnameErr x509.HostnameError
	if consumerAuthorizationRuleChainAs(err, &hostnameErr) {
		return false
	}
	var certInvalidErr x509.CertificateInvalidError
	if consumerAuthorizationRuleChainAs(err, &certInvalidErr) {
		return false
	}
	// The TLS handshake itself can also fail as a plain error — a timeout
	// waiting for the handshake, a peer that answers TLS with a plaintext
	// HTTP response, or a handshake alert the peer sends — and none of those
	// carry a typed error the checks above can match (271378026). They are as
	// pre-send as the dial and certificate failures: the request was never
	// dispatched, so the outcome is definite. Without this check the final
	// ClassifyRetryError fallback would read their timeout/transport wording
	// as TransientInfra and send the create into the recovery scan or the
	// conflict takeover for a request the server never saw.
	if consumerAuthorizationRuleChainContainsText(err, consumerAuthorizationRuleHandshakeFailureMarkers...) {
		return false
	}
	// A response that arrived but could not be decoded: the exchange
	// happened, so the status decides. A 4xx body the client could not parse
	// into the typed SDK error is still an explicit rejection; 429 throttling
	// does not prove the write was not processed, and every other status
	// (2xx, 3xx, 5xx, unknown) stays unknown.
	var decodeErr *client.RoaResponseDecodeError
	if consumerAuthorizationRuleChainAs(err, &decodeErr) {
		if decodeErr.StatusCode >= 400 && decodeErr.StatusCode < 500 && decodeErr.StatusCode != 429 {
			return false
		}
		return true
	}
	// A transport failure marks a failure after the request was sent: the
	// outcome is unknown. The typed marker is checked first; the plain-text
	// fallback right after catches the same failures surfacing as plain
	// errors (see consumerAuthorizationRuleTransportFailureMarkers).
	var transportErr *client.RoaTransportError
	if consumerAuthorizationRuleChainAs(err, &transportErr) {
		return true
	}
	if consumerAuthorizationRuleChainContainsText(err, consumerAuthorizationRuleTransportFailureMarkers...) {
		return true
	}
	var sdkErr *tea.SDKError
	if consumerAuthorizationRuleChainAs(err, &sdkErr) {
		status := tea.IntValue(sdkErr.StatusCode)
		if status >= 200 && status < 300 {
			return false
		}
		return !(status >= 400 && status < 500)
	}
	// A plain error with no typed marker and no transport-failure text — this
	// is the shape the plain RoaPost returns for pre-send failures, so the
	// shared retry classifier gets the last word: its
	// transient/server/throttling classes are the ones whose write outcome
	// stays unknown; a NonRetryable plain error is a definite pre-send
	// failure.
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassServer5xx, helper.RetryClassTransientInfra, helper.RetryClassThrottling:
		return true
	default:
		return false
	}
}

// consumerAuthorizationRuleConfiguredWriteUnknownDiags names the write
// attributes the configuration declares whose planned value is still unknown
// at apply time — an unresolved reference. Sending the create without them
// would let the server derive values the plan did not ask for — the silent
// omission this diagnostic replaces — so every unresolved field is reported
// at once, mirroring the Update path's rejection of an unresolved resources
// set.
func consumerAuthorizationRuleConfiguredWriteUnknownDiags(config, plan consumerAuthorizationRuleResourceModel) diag.Diagnostics {
	var unknown []string
	if !config.EnvironmentId.IsNull() && plan.EnvironmentId.IsUnknown() {
		unknown = append(unknown, "environment_id")
	}
	if !config.ParentResourceId.IsNull() && plan.ParentResourceId.IsUnknown() {
		unknown = append(unknown, "parent_resource_id")
	}
	if !config.Resources.IsNull() && plan.Resources.IsUnknown() {
		unknown = append(unknown, "resources")
	}
	if !config.ExpireMode.IsNull() && plan.ExpireMode.IsUnknown() {
		unknown = append(unknown, "expire_mode")
	}
	if len(unknown) == 0 {
		return nil
	}
	return diag.Diagnostics{diag.NewErrorDiagnostic(
		fmt.Sprintf("Creating %s: unresolved attributes", consumerAuthorizationRuleTypeName),
		fmt.Sprintf("these attributes are configured but not known until apply, so the create request cannot carry them: %s. Make the referenced values known before applying, for example by depending on the resource that produces them",
			strings.Join(unknown, ", ")),
	)}
}

// consumerAuthorizationRuleWritePolicy is the retry policy of the idempotent
// consumer authorization rule write calls (UpdateAuthorizationRule and
// RemoveConsumerAuthorizationRule).
var consumerAuthorizationRuleWritePolicy = helper.DefaultWritePolicy()

// consumerAuthorizationRuleReadPolicy is the retry policy of the consumer
// authorization rule read calls (the QueryConsumerAuthorizationRules walks).
var consumerAuthorizationRuleReadPolicy = helper.DefaultReadPolicy()

// consumerAuthorizationRuleResourcesValues flattens the resources set into a
// string slice; a null, unknown or empty set yields nil. ElementsAs
// diagnostics are returned to the caller: folding a conversion failure — for
// example a null element coming from a nullable variable — into "empty"
// would misreport it as a deliberate configuration choice and let Update
// succeed as a silent no-op.
func consumerAuthorizationRuleResourcesValues(ctx context.Context, set types.Set) ([]string, diag.Diagnostics) {
	if set.IsNull() || set.IsUnknown() {
		return nil, nil
	}
	var values []string
	diags := set.ElementsAs(ctx, &values, false)
	if diags.HasError() {
		return nil, diags
	}
	return values, diags
}

// consumerAuthorizationRuleResponseResources maps the resources array of a
// QueryConsumerAuthorizationRules item to the model set. The array is
// optional on the response: an absent, null or empty array reads as null so
// the configured value can carry over; a non-string element — or a non-nil
// value of any other type, which is a contract drift rather than an omitted
// field — is a response-contract error. The attribute is a set because the
// server normalizes the collection it echoes — reordering and deduplicating
// the same request's elements — so the response order is not preserved
// either (271378030); the create body itself still sends the configured
// slice, whose order the write side never interprets.
func consumerAuthorizationRuleResponseResources(raw interface{}) (types.Set, diag.Diagnostics) {
	if raw == nil {
		return types.SetNull(types.StringType), nil
	}
	elements, ok := raw.([]interface{})
	if !ok {
		return types.SetNull(types.StringType), append(diag.Diagnostics{}, consumerAuthorizationRuleErrorDiagf(
			"resources has unexpected type %T in the QueryConsumerAuthorizationRules response", raw))
	}
	values := make([]attr.Value, 0, len(elements))
	for _, element := range elements {
		value, ok := element.(string)
		if !ok {
			return types.SetNull(types.StringType), append(diag.Diagnostics{}, consumerAuthorizationRuleErrorDiagf(
				"resources has unexpected type %T in the QueryConsumerAuthorizationRules response", element))
		}
		values = append(values, types.StringValue(value))
	}
	if len(values) == 0 {
		return types.SetNull(types.StringType), nil
	}
	set, diags := types.SetValue(types.StringType, values)
	if diags.HasError() {
		return types.SetNull(types.StringType), diags
	}
	return set, nil
}

// consumerAuthorizationRuleState maps one QueryConsumerAuthorizationRules item
// to the resource model. The environmentId is recovered from the item's
// environmentInfo object, from the top-level environmentId the deployed
// service echoes next to the write-only request context — parentResourceId and
// the resources array — which the item returns beyond the published contract,
// or from the environmentInfo of the route the item nests under resourceInfo.
// A
// response that omits any of them falls back to the value
// already in state (or plan) instead of resetting it to null: normalizing it
// away would plan a diff on every refresh, and a plain import — whose state
// carries none of that context — would plan a replacement of the adopted
// rule. A zero expireTimestamp means "no expiry" and is preserved as the
// state value, matching the data source's output, so an explicit
// expire_timestamp = 0 configuration plans no replacement of an imported
// LongTerm rule. The pure Computed status and timestamp fields fall back to
// the value already in the fallback source as well: without UseStateForUnknown
// they stay unknown in an update plan, so Update passes the prior state — not
// the plan — as the fallback source, and a response that omits them must not
// null them out — that would fail the apply with an inconsistent-result
// error (271065976).
func consumerAuthorizationRuleState(ctx context.Context, object map[string]interface{}, principal authorizationPrincipal, ruleId string, source *consumerAuthorizationRuleResourceModel) (consumerAuthorizationRuleResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	resourceType := consumerAuthorizationRuleString(object["resourceType"])
	if resourceType.IsNull() {
		return consumerAuthorizationRuleResourceModel{}, append(diags, consumerAuthorizationRuleErrorDiagf(
			"resourceType is required in the QueryConsumerAuthorizationRules response, got %T %v", object["resourceType"], object["resourceType"]))
	}
	resourceId := consumerAuthorizationRuleString(object["resourceId"])
	if resourceId.IsNull() {
		return consumerAuthorizationRuleResourceModel{}, append(diags, consumerAuthorizationRuleErrorDiagf(
			"resourceId is required in the QueryConsumerAuthorizationRules response, got %T %v", object["resourceId"], object["resourceId"]))
	}

	model := consumerAuthorizationRuleResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(consumerAuthorizationRuleTimeoutAttrTypes)},
		Id:       types.StringValue(fmt.Sprintf("%s:%s", principal, ruleId)),

		ResourceType: resourceType,
		ResourceId:   resourceId,
	}
	if source != nil {
		model.Timeouts = source.Timeouts
	}

	if principal.group {
		model.ConsumerGroupId = types.StringValue(principal.id)
	} else {
		model.ConsumerId = types.StringValue(principal.id)
	}
	model.PrincipalType = consumerAuthorizationRuleString(object["principalType"])
	if principal.group && model.PrincipalType.IsNull() {
		model.PrincipalType = types.StringValue(principal.kind())
	}
	if model.PrincipalType.IsNull() && source != nil && !source.PrincipalType.IsNull() && !source.PrincipalType.IsUnknown() {
		model.PrincipalType = source.PrincipalType
	}
	model.ExpireStatus = consumerAuthorizationRuleString(object["expireStatus"])
	if model.ExpireStatus.IsNull() && source != nil && !source.ExpireStatus.IsNull() && !source.ExpireStatus.IsUnknown() {
		model.ExpireStatus = source.ExpireStatus
	}
	model.DeployStatus = consumerAuthorizationRuleString(object["deployStatus"])
	if model.DeployStatus.IsNull() && source != nil && !source.DeployStatus.IsNull() && !source.DeployStatus.IsUnknown() {
		model.DeployStatus = source.DeployStatus
	}

	model.EnvironmentId = types.StringNull()
	if environmentInfo, ok := object["environmentInfo"].(map[string]interface{}); ok {
		model.EnvironmentId = consumerAuthorizationRuleString(environmentInfo["environmentId"])
	}
	// The deployed service also echoes the create identifier's environmentId
	// at the top level of the rule item, next to parentResourceId and the
	// resources array; the published contract only documents the nested
	// environmentInfo form. Reading both keeps a plain import recovering the
	// environment from whichever shape the response carries.
	if model.EnvironmentId.IsNull() {
		model.EnvironmentId = consumerAuthorizationRuleString(object["environmentId"])
	}
	// A rule item that carries no environment of its own still names the
	// resource it authorizes: the response nests the route under
	// resourceInfo, and the route's environmentInfo — the environment the
	// route is in, per the published contract — is the environment the rule
	// lives in.
	if model.EnvironmentId.IsNull() {
		model.EnvironmentId = consumerAuthorizationRuleRouteEnvironmentId(object)
	}
	if model.EnvironmentId.IsNull() && source != nil && !source.EnvironmentId.IsNull() && !source.EnvironmentId.IsUnknown() {
		model.EnvironmentId = source.EnvironmentId
	}

	// parentResourceId and the resources array are write-only in the request
	// contract, but the deployed service returns them on the rule item next
	// to environmentInfo. Recovering them here keeps a plain import — whose
	// state carries only the composite id — from planning a replacement of
	// the adopted rule; a response that omits them falls back to the
	// configured value so a normal refresh plans no diff.
	model.ParentResourceId = consumerAuthorizationRuleString(object["parentResourceId"])
	if model.ParentResourceId.IsNull() && source != nil && !source.ParentResourceId.IsNull() && !source.ParentResourceId.IsUnknown() {
		model.ParentResourceId = source.ParentResourceId
	}

	responseResources, d := consumerAuthorizationRuleResponseResources(object["resources"])
	diags = append(diags, d...)
	model.Resources = responseResources
	if model.Resources.IsNull() && source != nil && !source.Resources.IsNull() && !source.Resources.IsUnknown() {
		model.Resources = source.Resources
	}

	model.ExpireMode = consumerAuthorizationRuleString(object["expireMode"])
	if model.ExpireMode.IsNull() && source != nil && !source.ExpireMode.IsNull() && !source.ExpireMode.IsUnknown() {
		model.ExpireMode = source.ExpireMode
	}
	expireTimestamp, d := consumerAuthorizationRuleInt64(object["expireTimestamp"], "expireTimestamp")
	diags = append(diags, d...)
	// A zero expireTimestamp means "no expiry" and is preserved as the state
	// value, not normalized to null (270227099): the schema documents 0 as the
	// no-expiry sentinel and the data source keeps the same value in its
	// output, while RequiresReplace pairs the attribute with the
	// configuration — normalizing 0 away makes an explicit
	// expire_timestamp = 0 configuration plan a replacement of an imported
	// LongTerm rule on every apply, and a null configuration never diffs
	// against the preserved state because UseStateForUnknown copies it into
	// the plan.
	model.ExpireTimestamp = expireTimestamp
	if model.ExpireTimestamp.IsNull() && source != nil && !source.ExpireTimestamp.IsNull() && !source.ExpireTimestamp.IsUnknown() {
		model.ExpireTimestamp = source.ExpireTimestamp
	}

	createTimestamp, d := consumerAuthorizationRuleInt64(object["createTimestamp"], "createTimestamp")
	diags = append(diags, d...)
	if createTimestamp.IsNull() && source != nil && !source.CreateTimestamp.IsNull() && !source.CreateTimestamp.IsUnknown() {
		createTimestamp = source.CreateTimestamp
	}
	model.CreateTimestamp = createTimestamp
	updateTimestamp, d := consumerAuthorizationRuleInt64(object["updateTimestamp"], "updateTimestamp")
	diags = append(diags, d...)
	if updateTimestamp.IsNull() && source != nil && !source.UpdateTimestamp.IsNull() && !source.UpdateTimestamp.IsUnknown() {
		updateTimestamp = source.UpdateTimestamp
	}
	model.UpdateTimestamp = updateTimestamp

	return model, diags
}

// consumerAuthorizationRuleErrorDiagf builds a validation diagnostic for
// contract-drifted QueryConsumerAuthorizationRules responses.
func consumerAuthorizationRuleErrorDiagf(format string, args ...interface{}) diag.Diagnostic {
	return diag.NewErrorDiagnostic(
		fmt.Sprintf("Reading %s response", consumerAuthorizationRuleTypeName),
		fmt.Sprintf(format, args...),
	)
}

func consumerAuthorizationRuleString(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// consumerAuthorizationRuleRouteEnvironmentId reads the environmentId from
// the route the response nests under the item's resourceInfo. The published
// contract documents the route's environmentInfo as the environment the route
// is in; a rule attached to that route lives in that same environment.
func consumerAuthorizationRuleRouteEnvironmentId(object map[string]interface{}) types.String {
	resourceInfo, ok := object["resourceInfo"].(map[string]interface{})
	if !ok {
		return types.StringNull()
	}
	route, ok := resourceInfo["route"].(map[string]interface{})
	if !ok {
		return types.StringNull()
	}
	environmentInfo, ok := route["environmentInfo"].(map[string]interface{})
	if !ok {
		return types.StringNull()
	}
	return consumerAuthorizationRuleString(environmentInfo["environmentId"])
}

// consumerAuthorizationRuleInt64 accepts the json.Number encoding used by the
// ROA client.
func consumerAuthorizationRuleInt64(raw interface{}, field string) (types.Int64, diag.Diagnostics) {
	switch v := raw.(type) {
	case nil:
		return types.Int64Null(), nil
	case json.Number:
		parsed, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return types.Int64Null(), append(diag.Diagnostics{}, consumerAuthorizationRuleErrorDiagf("%s is not a valid int64: %v", field, raw))
		}
		return types.Int64Value(parsed), nil
	case float64:
		return types.Int64Value(int64(v)), nil
	default:
		return types.Int64Null(), append(diag.Diagnostics{}, consumerAuthorizationRuleErrorDiagf("%s has unexpected type %T", field, raw))
	}
}
