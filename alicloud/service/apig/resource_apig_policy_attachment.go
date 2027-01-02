package apig

import (
	"context"
	stderrors "errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/convert"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	policyAttachmentTypeName = "alicloud_apig_policy_attachment"
	// policyAttachmentTimeout is the create/delete fallback used when the user
	// leaves the timeouts block unset; the same value replaces the SDKv2
	// resource-level defaults (5 minutes each).
	policyAttachmentTimeout = 5 * time.Minute
	// policyAttachmentWildcardEnvironment is the environmentId ListPolicies
	// reports on attachment entries whose mount is not environment-scoped:
	// such an attachment covers every environment of the gateway.
	policyAttachmentWildcardEnvironment = "*"
)

// policyAttachmentTimeoutAttrTypes mirrors the attributes of the timeouts
// block declared in the schema.
var policyAttachmentTimeoutAttrTypes = map[string]attr.Type{
	"create": types.StringType,
	"delete": types.StringType,
}

var (
	_ resource.Resource                = &policyAttachmentResource{}
	_ resource.ResourceWithImportState = &policyAttachmentResource{}
	_ resource.ResourceWithModifyPlan  = &policyAttachmentResource{}
)

// NewPolicyAttachmentResource is referenced from the ServicePackage registration.
func NewPolicyAttachmentResource() resource.Resource {
	return &policyAttachmentResource{}
}

type policyAttachmentResource struct {
	fwadapt.ResourceBase
}

type policyAttachmentResourceModel struct {
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
	Id                 types.String   `tfsdk:"id"`
	PolicyId           types.String   `tfsdk:"policy_id"`
	GatewayId          types.String   `tfsdk:"gateway_id"`
	EnvironmentId      types.String   `tfsdk:"environment_id"`
	AttachResourceId   types.String   `tfsdk:"attach_resource_id"`
	AttachResourceType types.String   `tfsdk:"attach_resource_type"`
	Config             types.String   `tfsdk:"config"`
}

func (r *policyAttachmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = policyAttachmentTypeName
}

func (r *policyAttachmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an API Gateway (APIG) Policy Attachment resource.",
		Blocks: map[string]schema.Block{
			// Create and Delete are the only long-running operations: every
			// writable attribute is ForceNew and Update never calls the API.
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the Policy Attachment. The value is the policy attachment ID.",
			},
			"policy_id": schema.StringAttribute{
				Required:    true,
				Description: "The policy ID. Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"gateway_id": schema.StringAttribute{
				Required:    true,
				Description: "The gateway ID. Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"environment_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "The environment ID. Omit this argument when creating an environment-independent mount (for example a whole Gateway): the create request then carries no environmentId, the service assigns the mount scope, and the value it reports is recorded in the state. " +
					"On an existing attachment the omitted argument keeps the recorded value while the attachment is not replaced; when another change replaces the attachment, the create request again omits environmentId and the service assigns the new mount scope. A changed value triggers replacement.",
				PlanModifiers: []planmodifier.String{
					// An omitted Optional+Computed value plans as unknown on update;
					// carrying the recorded scope over keeps a timeouts-only change
					// in place instead of tripping RequiresReplace.
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"attach_resource_id": schema.StringAttribute{
				Required: true,
				Description: "The ID of the single resource to which the policy is attached. The value is sent to CreatePolicyAttachment verbatim, and that API accepts exactly one resource ID; " +
					"a comma-separated value is therefore rejected at plan time. An attachment record that covers several resources — one created by alicloud_apig_policy with attach_resource_ids or outside Terraform — " +
					"is not managed by this resource. Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					// CreatePolicyAttachment accepts exactly one resource ID; the
					// comma is the separator the server itself uses when it
					// reports a record that covers several resources, so a value
					// carrying one declares a scope this resource does not model.
					stringvalidator.RegexMatches(regexp.MustCompile(`^[^,]+$`),
						"must be the ID of a single resource: the CreatePolicyAttachment API accepts exactly one attach resource ID, and attachment records that cover several resources are not managed by this resource; use alicloud_apig_policy with attach_resource_ids to attach a policy to several resources in one step"),
				},
			},
			"attach_resource_type": schema.StringAttribute{
				Required: true,
				Description: "The type of the resource to which the policy is attached. Common values accepted by `CreatePolicyAttachment` are " +
					"`Domain`, `Gateway`, `GatewayRoute`, `GatewayService`, `HttpApi`, `Operation`, `Route`, `Service`, `ServicePort`, `LLMApi`; " +
					"the API also accepts and returns other values such as `AgentApi`, so the field is not restricted at plan time. " +
					"Changes to this field trigger replacement.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"config": schema.StringAttribute{
				Computed:    true,
				Description: "The attachment configuration of the policy, in JSON string format.",
			},
		},
	}
}

func (r *policyAttachmentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	var plan, state, config policyAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	reset, changed := policyAttachmentResetEnvironmentForReplacement(config, plan, state)
	if !changed {
		return
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, reset)...)
}

// policyAttachmentResetEnvironmentForReplacement resets the omitted
// environment_id to unknown when another RequiresReplace attribute triggers a
// replacement: UseStateForUnknown otherwise carries the old mount scope into
// the replacement plan, and Create would send it as the declared environment
// instead of omitting environmentId for the server to assign.
func policyAttachmentResetEnvironmentForReplacement(config, plan, state policyAttachmentResourceModel) (policyAttachmentResourceModel, bool) {
	if !policyAttachmentAttrReplaced(config.PolicyId, plan.PolicyId, state.PolicyId) &&
		!policyAttachmentAttrReplaced(config.GatewayId, plan.GatewayId, state.GatewayId) &&
		!policyAttachmentAttrReplaced(config.EnvironmentId, plan.EnvironmentId, state.EnvironmentId) &&
		!policyAttachmentAttrReplaced(config.AttachResourceId, plan.AttachResourceId, state.AttachResourceId) &&
		!policyAttachmentAttrReplaced(config.AttachResourceType, plan.AttachResourceType, state.AttachResourceType) {
		return plan, false
	}
	if !config.EnvironmentId.IsNull() {
		return plan, false
	}
	plan.EnvironmentId = types.StringUnknown()
	return plan, true
}

func policyAttachmentAttrReplaced(config, plan, state types.String) bool {
	if plan.IsNull() {
		return false
	}
	if !plan.IsUnknown() {
		return !plan.Equal(state)
	}
	return !config.IsNull() && !state.IsNull() && !state.IsUnknown()
}

func (r *policyAttachmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan policyAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := map[string]interface{}{
		"policyId":           plan.PolicyId.ValueString(),
		"gatewayId":          plan.GatewayId.ValueString(),
		"attachResourceId":   plan.AttachResourceId.ValueString(),
		"attachResourceType": plan.AttachResourceType.ValueString(),
	}
	// environmentId is deprecated and optional in CreatePolicyAttachment: an
	// omitted environment_id must be left out of the request so the service
	// assigns the mount scope (an environment-independent target such as a
	// Gateway is then mounted across every environment).
	if environment := policyAttachmentDeclaredEnvironment(plan.EnvironmentId); environment != "" {
		body["environmentId"] = environment
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, policyAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := "/v1/policy-attachments"
	// createResponseLost records whether a dispatched create request lost its
	// response before the client could read the server's verdict. It never
	// authorizes taking over a conflicting attachment — a lost response proves
	// the request was dispatched, not that the server applied it — it only
	// picks the honest wording of the create errors: a conflict or an unknown
	// write result that may involve a request of this apply is explained as
	// unattributable, while one whose every dispatched request carried an
	// explicit server verdict is reported as a pre-existing conflict or the
	// plain error. See policyAttachmentCreateResponseLost.
	// RetryWithPolicy runs the closure on its own goroutine and abandons an
	// attempt still in flight at the deadline, so the flag's write can land
	// after Create has already read it: it is an atomic.Bool. The verdict
	// branch below also treats the bare context error of an abandoned
	// in-flight create — and of a deadline hit between retries, which the
	// resource layer cannot tell apart — as an unknown write result through
	// policyAttachmentIsCtxError.
	var createResponseLost atomic.Bool
	// The ROA client has no request-level context, so the closure entry check
	// is what keeps a cancelled Create from dispatching further writes: once
	// the context is done no new CreatePolicyAttachment request is sent, and a
	// call that already returned reports the response or rejection of the last
	// dispatched request instead of a bare context error.
	// The SDK-layer autoRetry is disabled for the same reason: with it on, a
	// create whose first request was applied but whose response was lost is
	// retried inside the SDK, and the retried attempt that meets
	// Conflict.PolicyAttachConflict returns only that verdict — the transport
	// error that marks the unknown write result never reaches this closure,
	// responseLost is never set, and the error then misreports the write as
	// one whose every request carried an explicit server verdict. With
	// autoRetry off, the transport error is returned here, the lost response
	// is recorded, and RetryWithPolicy's classification decides the retry, so
	// a conflict a later attempt meets is reported with the honest provenance
	// instead of a bare conflict verdict.
	response, err := helper.RetryWithPolicy(ctx, operationTimeout, policyAttachmentWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		resp, callErr := r.Meta().RoaPost("APIG", "2024-03-27", action, map[string]*string{}, nil, body, false)
		if callErr != nil && policyAttachmentCreateResponseLost(callErr) {
			createResponseLost.Store(true)
		}
		return resp, callErr
	})
	logs.AddDebug(action, response, body)
	if err != nil {
		if !policyAttachmentIsConflict(err) {
			// The final error is not the conflict a repeat of this create
			// would meet. When every dispatched request carried an explicit
			// server verdict — throttling rejections, ServiceUnavailable,
			// other 5xx — this apply demonstrably created nothing and the
			// plain error is accurate. When a dispatched request lost its
			// response, or the retry budget ended with a create still in
			// flight — the bare context error the helper returns covers
			// both, and an abandoned request may be applied by the server
			// after the caller stopped waiting — the write result stays
			// unknown: the attachment may exist on the server while this
			// call failed with a later transient verdict. Resolve what
			// ListPolicies withAttachments reports so the error can name
			// the candidate id, but record nothing in the state: a lost
			// response proves the request was dispatched, not that this
			// apply owns the attachment — the candidate may pre-date the
			// apply exactly as it may have been created by its lost
			// request, and nothing server-verifiable distinguishes the
			// two. See policyAttachmentUnresolvedLookupNote.
			if createResponseLost.Load() || policyAttachmentIsCtxError(err) {
				lookup, lookupErr := r.lookupPolicyAttachmentConflict(ctx, &plan, operationTimeout)
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling CreatePolicyAttachment", policyAttachmentTypeName),
					fmt.Sprintf("%s; a create request of this apply lost its response and the final error is not the conflict a repeat meets, so the write result is unknown: %s; apply again so the conflict a repeat meets fails with the conflicting attachment id to import or remove, or resolve the attachment on the server once its id is known",
						errs.WrapErrorf(err, errs.DefaultErrorMsg, policyAttachmentTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
						policyAttachmentUnresolvedLookupNote(lookup, lookupErr)),
				)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreatePolicyAttachment", policyAttachmentTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, policyAttachmentTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		// A conflict means the same attach point already holds this policy.
		// The conflicting attachment is never adopted, whether or not a
		// create request of this apply lost its response: a lost response
		// proves the request was dispatched, not that the server applied it,
		// and the service offers no server-verifiable attribution —
		// CreatePolicyAttachment carries no idempotency token, and neither
		// GetPolicyAttachment nor the ListPolicies attachment entries report
		// a creation timestamp — so an exact-match candidate may pre-date
		// this apply exactly as it may have been created by its lost
		// request. Taking it over would put its lifecycle under this
		// resource, and a later destroy would remove policy bindings this
		// configuration never declared, so every conflict fails with an
		// identifiable error that names the conflicting attachment id (when
		// the lookup resolved one) and directs the user to import or remove
		// it; whether a create request lost its response only picks the
		// honest wording of that error. Shapes that do not cover exactly
		// the declared scope fail the same way. See
		// policyAttachmentResolveConflict.
		lookup, lookupErr := r.lookupPolicyAttachmentConflict(ctx, &plan, operationTimeout)
		resp.Diagnostics.Append(policyAttachmentResolveConflict(&plan, lookup, lookupErr, createResponseLost.Load())...)
		return
	}
	rawId, pathErr := jsonpath.Get("$.data.policyAttachmentId", response)
	var id string
	if pathErr == nil {
		id = fmt.Sprint(rawId)
	} else {
		// The server accepted the write but the success response carries
		// no attachment id, which would leave the created attachment
		// outside the state: resolve the id through ListPolicies
		// withAttachments, which reports the attachments of the policy.
		// This lookup is attribution-safe — the server's success verdict
		// for this request is what created the attachment, and the attach
		// point is the uniqueness key the conflict verdict enforces — so a
		// resolved id is recorded; even a lookup that fails still
		// converges, because the next apply meets
		// Conflict.PolicyAttachConflict and its error names the
		// conflicting attachment id so the attachment can be imported or
		// removed.
		lookup, lookupErr := r.lookupPolicyAttachmentConflict(ctx, &plan, operationTimeout)
		if lookupErr != nil || lookup.adoptableId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading $.data.policyAttachmentId", policyAttachmentTypeName),
				fmt.Sprintf("%s, and the create request was already accepted by the server, so the attachment exists on the server but resolving its id failed: %s; apply again so the conflict the retry meets fails with the conflicting attachment id to import or remove, or remove the attachment on the server once its id is known",
					errs.WrapErrorf(pathErr, errs.FailedGetAttributeMsg, policyAttachmentTypeName, "$.data.policyAttachmentId", response).Error(),
					policyAttachmentUnresolvedLookupNote(lookup, lookupErr)),
			)
			return
		}
		id = lookup.adoptableId
	}

	object, err := r.describePolicyAttachment(ctx, id, operationTimeout)
	if err != nil {
		// Keep the created ID in state so the attachment stays trackable even
		// when the read-back fails; Terraform marks the resource as tainted.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s after create: calling GetPolicyAttachment", policyAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetPolicyAttachment", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := policyAttachmentState(object, id, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		// Keep the created ID in state so the attachment stays trackable
		// when the read-back response fails validation, mirroring the
		// read-error branch above; Terraform marks the resource as tainted
		// instead of orphaning the remote attachment (a later apply would
		// hit Conflict.PolicyAttachConflict).
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		return
	}
	if policyAttachmentWildcardReadback(model.EnvironmentId.ValueString(), policyAttachmentDeclaredEnvironment(plan.EnvironmentId)) {
		// Writing the server-reported mount into the state would diverge from
		// the concrete environment the configuration declared and leave the
		// apply inconsistent ("provider produced inconsistent result after
		// apply"), while writing the declared value would diverge from the
		// server. Keep the created ID trackable like the read-error branches
		// above and fail with an explicit error: the resource is tainted, so
		// removing environment_id from the configuration and applying again
		// destroys and recreates it with the environment-independent scope
		// the server reports.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: the created attachment reads back environment-independent", policyAttachmentTypeName),
			fmt.Sprintf("the attachment of policy %s to %s %s on gateway %s was created with environment %s (id %s), but GetPolicyAttachment reports its environmentId as %q, which ListPolicies documents as an environment-independent mount covering every environment; %s models a single environment, so recording the declared environment would diverge from the server while recording the server-reported mount would report a replacement on the next plan, and neither keeps the apply consistent; the created attachment stays recorded in the state and the resource is tainted, so remove environment_id from the configuration and apply again to destroy and recreate the attachment with the environment-independent scope the server reports, or remove the attachment on the server and attach the policy to a target whose attachment reports the declared environment",
				plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
				plan.GatewayId.ValueString(), plan.EnvironmentId.ValueString(), id,
				policyAttachmentWildcardEnvironment, policyAttachmentTypeName),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *policyAttachmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state policyAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	object, err := r.describePolicyAttachment(ctx, id, policyAttachmentTimeout)
	if err != nil {
		if policyAttachmentIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetPolicyAttachment", policyAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetPolicyAttachment", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// Build and validate the complete model before writing state: a
	// contract-drifted response must fail the refresh instead of replacing the
	// configured ForceNew values with empty ones.
	model, diags := policyAttachmentState(object, id, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// The APIG service exposes no UpdatePolicyAttachment API: every writable
// attribute is RequiresReplace and the framework plans a destroy/recreate on
// any change. The only reachable in-place update is a timeouts-only change,
// and even then the plan carries the Computed-only config as an unknown
// value: copying the plan verbatim would persist that unknown into the state
// and fail the apply with an invalid result object. Update therefore writes
// the state from a fresh GetPolicyAttachment read-back, so every attribute is
// known and matches the remote attachment (the timeouts block is restored
// from the plan, whose change is the only thing this update can carry).
func (r *policyAttachmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan policyAttachmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state policyAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	if id == "" {
		id = plan.Id.ValueString()
	}
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: resolving the attachment id", policyAttachmentTypeName),
			"neither the prior state nor the plan carries the policy attachment id, so the remote attachment cannot be read back after the update",
		)
		return
	}

	object, err := r.describePolicyAttachment(ctx, id, policyAttachmentTimeout)
	if err != nil {
		if policyAttachmentIsNotFound(err) {
			// The attachment is gone: drop it from the state so the next
			// plan recreates it instead of trusting a stale read.
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling GetPolicyAttachment", policyAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "GetPolicyAttachment", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model, diags := policyAttachmentState(object, id, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *policyAttachmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state policyAttachmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, policyAttachmentTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	action := fmt.Sprintf("/v1/policy-attachments/%s", id)
	// Same protection as Create: no further delete requests once the context
	// is done, and the delete's SDK autoRetry stays off so the policy — not
	// the SDK — owns the retry decision and the last dispatched request's
	// verdict is what this call reports.
	response, err := helper.RetryWithPolicy(ctx, operationTimeout, policyAttachmentWritePolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		resp, callErr := r.Meta().RoaDelete("APIG", "2024-03-27", action, map[string]*string{}, nil, nil, false)
		if policyAttachmentIsNotFound(callErr) {
			// The attachment is already gone: treat the delete as done.
			return resp, nil
		}
		return resp, callErr
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		if policyAttachmentIsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeletePolicyAttachment", policyAttachmentTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, id, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
}

func (r *policyAttachmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// describePolicyAttachment calls GetPolicyAttachment and returns the object
// under $.data. It is shared by the Create/Read read-backs; Create passes its
// own operation budget so the read-back spends from the user's create timeout.
func (r *policyAttachmentResource) describePolicyAttachment(ctx context.Context, id string, timeout time.Duration) (map[string]interface{}, error) {
	action := fmt.Sprintf("/v1/policy-attachments/%s", id)
	// Same protection as Create: no further read requests once the context is
	// done, and the read dispatches through RoaGetNoRetry so the policy — not
	// the SDK — owns the retry decision.
	response, err := helper.RetryWithPolicy(ctx, timeout, policyAttachmentReadPolicy, func() (map[string]interface{}, error) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, map[string]*string{}, nil, nil)
	})
	logs.AddDebug(action, response, nil)
	if err != nil {
		return nil, err
	}

	object, err := jsonpath.Get("$.data", response)
	if err != nil {
		return nil, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	item, ok := object.(map[string]interface{})
	if !ok {
		return nil, errs.WrapErrorf(fmt.Errorf("got %T", object), errs.FailedGetAttributeMsg, id, "$.data", response)
	}
	return item, nil
}

// policyAttachmentIsNotFound matches the documented deletion error code and
// the generic SDK 404 detection.
func policyAttachmentIsNotFound(err error) bool {
	return errs.IsExpectedErrors(err, []string{"NotFound.PolicyAttachmentNotFound"}) || errs.NotFoundError(err)
}

// policyAttachmentIsConflict matches the duplicate-attach conflict the
// server returns when the same policy is already attached to the same
// target, including the retried create whose first request was accepted
// but whose response was lost to a timeout.
func policyAttachmentIsConflict(err error) bool {
	return errs.IsExpectedErrors(err, []string{"Conflict.PolicyAttachConflict"})
}

// policyAttachmentCreateResponseLost reports whether a failed
// CreatePolicyAttachment call lost its response before the client could
// read the server's verdict: a transport-level post failure, a plain
// client timeout, or an SDK Client.Timeout. Only for those can the request
// have created the attachment on the server while the caller saw an error,
// so the create errors that follow explain the write result as unknown and
// any conflicting attachment as unattributable to this apply. Errors the
// server did answer — throttling rejections, ServiceUnavailable and other
// 5xx responses — carry an explicit verdict that this request did not
// succeed, so a conflict following them refers to an attachment that
// pre-existed the Create call. The flag never authorizes taking such an
// attachment over: only a server-verifiable request attribution could, and
// the service offers none.
func policyAttachmentCreateResponseLost(err error) bool {
	if err == nil {
		return false
	}
	// Transport-level post failure: the request may have reached the server
	// and been applied while the response never came back.
	if strings.HasPrefix(err.Error(), "Post https://") || strings.HasPrefix(err.Error(), `Post "https://`) {
		return true
	}
	// Client-side timeout of the plain SDK client: the request may have
	// been applied while the caller gave up waiting for the response.
	if e, ok := err.(*errors.ClientError); ok && e.ErrorCode() == errors.TimeoutErrorCode {
		return true
	}
	// Client.Timeout of the tea client: the same lost-response shape.
	if e, ok := err.(*tea.SDKError); ok && strings.Contains(*e.Message, "Client.Timeout") {
		return true
	}
	return false
}

// policyAttachmentIsCtxError reports whether err is the bare context error
// RetryWithPolicy returns when its deadline ends with a create still in
// flight — the abandoned attempt's response, success or failure, arrives
// after Create has already failed — or between retries. The resource layer
// cannot tell the two apart, and an abandoned in-flight create may have
// been applied by the server after the caller stopped waiting, so both
// take the unknown-write-result branch — the conservative direction: the
// honest error only resolves and reports, it never records state or adopts
// a candidate attachment.
func policyAttachmentIsCtxError(err error) bool {
	return stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled)
}

// policyAttachmentWritePolicy is the retry policy of the policy-attachment
// write calls (create and delete): the shared write budgets — unbounded
// throttling retries, a bounded set of transient-infrastructure/transport
// retries, a single 5xx retry — plus Conflict.DomainIsProcessing, the verdict
// the APIG control plane returns while the gateway's policy state is
// converging, for the same reason the policy resource of this package retries
// it. The transport budget is what lets a create whose response was lost be
// retried: the create is guarded by the attach point itself, a repeat meets
// Conflict.PolicyAttachConflict, and that verdict is deliberately not
// retryable — it is a server verdict Create resolves through the
// conflict-resolution error that names the conflicting attachment, not a
// transient error to retry.
var policyAttachmentWritePolicy = helper.DefaultWritePolicy().WithExtraCodes("Conflict.DomainIsProcessing")

// policyAttachmentReadPolicy is the retry policy of the policy-attachment
// read calls (GetPolicyAttachment read-backs and the ListPolicies
// withAttachments walk): the shared read budgets plus the same
// Conflict.DomainIsProcessing extra code, so a read that lands while the
// gateway's policy state is converging retries until the operation completes
// instead of failing the create/read-back that dispatched it.
var policyAttachmentReadPolicy = helper.DefaultReadPolicy().WithExtraCodes("Conflict.DomainIsProcessing")

// policyAttachmentConflict carries what the ListPolicies withAttachments
// walk found for the conflicting attach point of a Create that returned
// Conflict.PolicyAttachConflict.
type policyAttachmentConflict struct {
	// adoptableId is the id of the attachment covering exactly the planned
	// attach point, or empty when no entry does. The name predates the
	// removal of automatic takeover: the id is only a candidate the Create
	// errors name for an explicit import or removal — it is never adopted
	// into the state — except on the attribution-safe path where the server
	// accepted this apply's create and the response carries no id, in which
	// case the attach-point uniqueness makes the candidate the id of this
	// very attachment.
	adoptableId string
	// environmentIndependent reports that the conflict comes from an
	// attachment whose ListPolicies environmentId is the wildcard documented
	// as environment-independent; environmentIndependentId holds that
	// entry's id when ListPolicies reports it, so the explicit error can
	// name the conflicting attachment.
	environmentIndependent   bool
	environmentIndependentId string
	// scopeMismatch reports that the conflict comes from an attachment that
	// targets the plan resource in the planned environment without covering
	// exactly the one resource the plan declares; scopeMismatchId holds that
	// entry's id when ListPolicies reports it, so the explicit error can
	// name the conflicting attachment.
	scopeMismatch   bool
	scopeMismatchId string
	// environmentScoped reports that the plan omits environment_id and the
	// conflict comes from an attachment that covers exactly the planned
	// resource in a concrete environment: the server-assigned scope cannot
	// be compared locally, so the entry is named in the unresolved errors
	// instead of being adopted, keeping its id and environment so the user
	// can import or remove it.
	environmentScoped            bool
	environmentScopedId          string
	environmentScopedEnvironment string
}

// policyAttachmentEntryId returns the policyAttachmentId a ListPolicies
// attachment entry reports, or empty when the entry carries none: the ids
// are only used to name a conflicting attachment in an error, so a
// contract-drifted entry without an id degrades to the error that could
// not resolve it instead of surfacing a placeholder.
func policyAttachmentEntryId(attachment map[string]interface{}) string {
	if v, ok := attachment["policyAttachmentId"].(string); ok && v != "" {
		return v
	}
	return ""
}

// policyAttachmentConflictIdNote renders the id of a conflicting
// attachment for the non-adoption errors, or the fact that ListPolicies
// did not report one.
func policyAttachmentConflictIdNote(id string) string {
	if id != "" {
		return fmt.Sprintf("id %s", id)
	}
	return "an id ListPolicies did not report"
}

// policyAttachmentResolveConflict renders the error Create fails a
// Conflict.PolicyAttachConflict with, from what the ListPolicies lookup
// found (lookup, lookupErr) and whether a dispatched create request of
// this very Create call lost its response (createResponseLost). The
// conflicting attachment is never adopted:
//
//   - an attachment that does not cover exactly the declared scope — a
//     wildcard environment entry, a scope mismatch, or an entry that covers
//     exactly the declared resource in a concrete environment while the
//     plan omits environment_id — would let a later destroy remove bindings
//     this configuration never declared or never converge, so it fails with
//     its explicit error, regardless of the create response provenance;
//   - an exact-match attachment fails too, whether or not a create request
//     of this apply lost its response: a lost response proves the request
//     was dispatched, not that the server applied it, and the service
//     offers no server-verifiable attribution — CreatePolicyAttachment
//     carries no idempotency token, and neither GetPolicyAttachment nor
//     the ListPolicies attachment entries report a creation timestamp —
//     so the exact-match candidate may pre-date this apply as easily as
//     it may have been created by its lost request. createResponseLost
//     only picks the honest wording: with it the error explains the
//     unknown write result and the unattributable candidate; without it
//     every dispatched request carried an explicit server verdict, so the
//     conflict proves the attachment already existed. Both wordings
//     direct the user to import the attachment or remove it on the
//     server, leaving the remote attachment untouched.
//
// It is a pure function of its inputs so the discrimination semantics stay
// unit-testable without a client.
func policyAttachmentResolveConflict(plan *policyAttachmentResourceModel, lookup policyAttachmentConflict, lookupErr error, createResponseLost bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if lookupErr != nil {
		diags.AddError(
			fmt.Sprintf("Creating %s: resolving the conflicting attachment", policyAttachmentTypeName),
			errs.WrapErrorf(lookupErr, "creating the attachment of policy %s to %s %s (gateway %s, environment %s) was rejected by a conflicting attachment on the server, but resolving the existing attachment id failed; the remote attachment was left untouched, remove it on the server or import it before retrying",
				plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
				plan.GatewayId.ValueString(), policyAttachmentPlanEnvironment(plan)).Error(),
		)
		return diags
	}
	if lookup.adoptableId == "" {
		if lookup.environmentIndependent {
			diags.AddError(
				fmt.Sprintf("Creating %s: resolving the conflicting attachment", policyAttachmentTypeName),
				fmt.Sprintf("the policy %s is already attached to %s %s on gateway %s by an environment-independent attachment (%s): ListPolicies reports its environmentId as %q, which the service documents as covering every environment, so it also conflicts with the requested environment %s; GetPolicyAttachment does not document what such an attachment reads back, so it cannot be adopted into %s, which models a single environment; the remote attachment was left untouched, remove it on the server or manage it with a resource whose environment_id matches its actual scope, then retry",
					plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
					plan.GatewayId.ValueString(), policyAttachmentConflictIdNote(lookup.environmentIndependentId), policyAttachmentWildcardEnvironment, policyAttachmentPlanEnvironment(plan), policyAttachmentTypeName),
			)
			return diags
		}
		if lookup.scopeMismatch {
			diags.AddError(
				fmt.Sprintf("Creating %s: resolving the conflicting attachment", policyAttachmentTypeName),
				fmt.Sprintf("the policy %s is already attached to %s %s on gateway %s (environment %s) by an attachment (%s) that covers a different set of resources than the declared attach_resource_id %q: DeletePolicyAttachment removes the whole attachment, so managing it here would remove the policy bindings of every resource the attachment covers instead of only the declared ones, and the GetPolicyAttachment read-back would report an attach_resource_id the plan does not declare; the remote attachment was left untouched, remove it on the server or import it into a resource whose attach_resource_id matches its full scope, then retry",
					plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
					plan.GatewayId.ValueString(), policyAttachmentPlanEnvironment(plan), policyAttachmentConflictIdNote(lookup.scopeMismatchId), plan.AttachResourceId.ValueString()),
			)
			return diags
		}
		if lookup.environmentScoped {
			recovery := "the remote attachment was left untouched: remove it on the server, then apply again, or import it once its id is known"
			if lookup.environmentScopedId != "" {
				recovery = fmt.Sprintf("the remote attachment was left untouched: import it with `terraform import %s.<name> %s` to manage it in this configuration, or remove it on the server, then apply again",
					policyAttachmentTypeName, lookup.environmentScopedId)
			}
			diags.AddError(
				fmt.Sprintf("Creating %s: resolving the conflicting attachment", policyAttachmentTypeName),
				fmt.Sprintf("the policy %s is already attached to %s %s on gateway %s by an attachment (%s) scoped to environment %q, and this plan omits environment_id, so the mount scope is the server's to assign and cannot be compared with that attachment's environment; %s",
					plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
					plan.GatewayId.ValueString(), policyAttachmentConflictIdNote(lookup.environmentScopedId), lookup.environmentScopedEnvironment,
					recovery),
			)
			return diags
		}
		diags.AddError(
			fmt.Sprintf("Creating %s: resolving the conflicting attachment", policyAttachmentTypeName),
			fmt.Sprintf("creating the attachment of policy %s to %s %s (gateway %s, environment %s) was rejected by a conflicting attachment on the server, but its id could not be resolved: ListPolicies withAttachments returned no attachment matching the requested attach point; the remote attachment was left untouched, remove it on the server or import it once its id is known, then retry",
				plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
				plan.GatewayId.ValueString(), policyAttachmentPlanEnvironment(plan)),
		)
		return diags
	}
	if createResponseLost {
		// A dispatched create request of this apply lost its response, so
		// the write result is unknown and nothing server-verifiable ties
		// the exact-match candidate to this apply: it may have been created
		// by the lost request or may have pre-existed it. Do not adopt it —
		// taking it over would put its lifecycle under this resource and a
		// later destroy would remove policy bindings this configuration
		// never declared.
		diags.AddError(
			fmt.Sprintf("Creating %s: the conflicting attachment cannot be attributed to this apply", policyAttachmentTypeName),
			fmt.Sprintf("creating the attachment of policy %s to %s %s (gateway %s, environment %s) was rejected by a conflicting attachment (id %s) that ListPolicies withAttachments reports as covering exactly the declared attach point, and a create request of this apply lost its response, so the write result is unknown: the attachment may have been created by that lost request or may have pre-existed it, and the service offers no way to tell — CreatePolicyAttachment carries no idempotency token and the attachment entries report no creation timestamp or request attribution — so %s does not take it over automatically: adopting an attachment this apply did not create would put its lifecycle under this resource and a later destroy would remove policy bindings this configuration never declared; the remote attachment was left untouched: import it with `terraform import %s.<name> %s` to manage it in this configuration, or remove it on the server, then apply again",
				plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
				plan.GatewayId.ValueString(), policyAttachmentPlanEnvironment(plan), lookup.adoptableId, policyAttachmentTypeName, policyAttachmentTypeName, lookup.adoptableId),
		)
		return diags
	}
	// No dispatched create request lost its response, so every request of
	// this apply carried an explicit server verdict and the conflicting
	// attachment already existed on the server. Do not adopt it — taking it
	// over silently would put its lifecycle under this resource and a later
	// destroy would remove policy bindings this configuration never
	// declared.
	diags.AddError(
		fmt.Sprintf("Creating %s: the attachment already exists", policyAttachmentTypeName),
		fmt.Sprintf("creating the attachment of policy %s to %s %s (gateway %s, environment %s) failed with Conflict.PolicyAttachConflict, and no create request of this apply lost its response, so the conflicting attachment (id %s) already existed on the server and was not created by this apply; %s does not take over pre-existing attachments because a later destroy of an adopted attachment would remove policy bindings this configuration never declared; the remote attachment was left untouched: import it with `terraform import %s.<name> %s` to manage it in this configuration, or remove it on the server, then apply again",
			plan.PolicyId.ValueString(), plan.AttachResourceType.ValueString(), plan.AttachResourceId.ValueString(),
			plan.GatewayId.ValueString(), policyAttachmentPlanEnvironment(plan), lookup.adoptableId, policyAttachmentTypeName, policyAttachmentTypeName, lookup.adoptableId),
	)
	return diags
}

// policyAttachmentUnresolvedLookupNote renders why a Create whose dispatched
// create request lost its response — and whose final error is not the
// conflict a repeat would meet — cannot name the id the state should
// recover by: an exact-match entry, which is deliberately left out of the
// state (a lost response proves the request was dispatched, not that this
// apply owns the attachment, and the service offers no way to tell, so the
// note points at the entry instead and keeps the write result unknown); a
// lookup failure; an entry that does not cover exactly the declared scope;
// or no matching entry at all. The Create error that embeds this note
// records nothing in the state.
func policyAttachmentUnresolvedLookupNote(lookup policyAttachmentConflict, lookupErr error) string {
	if lookupErr != nil {
		return errs.WrapErrorf(lookupErr, "calling ListPolicies withAttachments failed").Error()
	}
	if lookup.adoptableId != "" {
		return fmt.Sprintf("ListPolicies withAttachments resolved an attachment covering exactly the declared attach point (id %s), but it is not recorded in the state: a lost create response proves the request was dispatched, not that this apply owns the attachment, and the service offers no way to tell — CreatePolicyAttachment carries no idempotency token and the attachment entries report no creation timestamp or request attribution — so import it with `terraform import %s.<name> %s` to manage it in this configuration, or remove it on the server, then apply again",
			lookup.adoptableId, policyAttachmentTypeName, lookup.adoptableId)
	}
	switch {
	case lookup.environmentIndependent:
		return fmt.Sprintf("ListPolicies withAttachments reports the attachment (%s) as environment-independent (environmentId %q), which covers every environment instead of exactly the declared attach point",
			policyAttachmentConflictIdNote(lookup.environmentIndependentId), policyAttachmentWildcardEnvironment)
	case lookup.scopeMismatch:
		return fmt.Sprintf("ListPolicies withAttachments reports the attachment (%s) as covering a different set of resources than the declared attach point",
			policyAttachmentConflictIdNote(lookup.scopeMismatchId))
	case lookup.environmentScoped:
		return fmt.Sprintf("ListPolicies withAttachments reports the attachment (%s) scoped to environment %q, and this plan omits environment_id, so the server-assigned mount scope cannot be compared with that attachment's environment",
			policyAttachmentConflictIdNote(lookup.environmentScopedId), lookup.environmentScopedEnvironment)
	}
	return "ListPolicies withAttachments returned no attachment covering exactly the declared attach point"
}

// lookupPolicyAttachmentConflict resolves what ListPolicies withAttachments
// reports for the attach point of a Create that returned
// Conflict.PolicyAttachConflict. APIG has no ListPolicyAttachments API, so
// the entries are read through ListPolicies with withAttachments=true and
// matched locally on the full attach point, mirroring the policy
// attachments data source. The returned conflict carries the id of an
// attachment covering exactly the planned attach point when one exists;
// otherwise it classifies the conflicting entry as environment-independent
// (ListPolicies environmentId is the wildcard), as a scope mismatch (the
// entry targets the plan resource in the planned environment without
// covering exactly the declared resource), or as environment-scoped (the
// plan omits environment_id and the entry covers exactly the declared
// resource in a concrete environment), keeping the entry's id so the Create
// error can name the conflicting attachment. None of these shapes is
// adopted (see policyAttachmentMatchesPlan), and an attach point nothing
// matches leaves every classification unset, so Create can explain the
// conflict accurately instead of guessing an attach scope.
func (r *policyAttachmentResource) lookupPolicyAttachmentConflict(ctx context.Context, plan *policyAttachmentResourceModel, timeout time.Duration) (policyAttachmentConflict, error) {
	query := map[string]*string{
		"withAttachments": helper.StringPointer("true"),
		"gatewayId":       helper.StringPointer(plan.GatewayId.ValueString()),
		// Request an explicit page size so the walk termination compares
		// against a value this lookup chose, not the undocumented server
		// default.
		"pageSize": helper.StringPointer(strconv.Itoa(helper.PageSizeLarge)),
	}
	action := "/v1/policies"
	var conflict policyAttachmentConflict
	for pageNumber := 1; ; pageNumber++ {
		query["pageNumber"] = helper.StringPointer(strconv.Itoa(pageNumber))
		// Same protection as Create: no further list requests once the context
		// is done, and the list dispatches through RoaGetNoRetry so the policy
		// — not the SDK — owns the retry decision.
		response, err := helper.RetryWithPolicy(ctx, timeout, policyAttachmentReadPolicy, func() (map[string]interface{}, error) {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", action, query, nil, nil)
		})
		logs.AddDebug(action, response, query)
		if err != nil {
			return policyAttachmentConflict{}, err
		}
		pageRaw, err := jsonpath.Get("$.data.items[*]", response)
		if err != nil {
			return policyAttachmentConflict{}, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, policyAttachmentTypeName, "$.data.items[*]", response)
		}
		page := convert.ConvertToInterfaceArray(pageRaw)
		plannedEnvironment := policyAttachmentDeclaredEnvironment(plan.EnvironmentId)
		for _, raw := range page {
			object, ok := raw.(map[string]interface{})
			if !ok || fmt.Sprint(object["policyId"]) != plan.PolicyId.ValueString() {
				continue
			}
			for _, attachmentRaw := range convert.ConvertToInterfaceArray(object["attachments"]) {
				attachment, ok := attachmentRaw.(map[string]interface{})
				if !ok {
					continue
				}
				if policyAttachmentMatchesPlan(attachment, plan) {
					conflict.adoptableId = fmt.Sprint(attachment["policyAttachmentId"])
					return conflict, nil
				}
				environment, hasEnvironment := attachment["environmentId"].(string)
				switch {
				case hasEnvironment && environment == policyAttachmentWildcardEnvironment &&
					policyAttachmentTargetsPlanResource(attachment, plan):
					// The exact match above missed. When the plan declares a
					// concrete environment this entry conflicts without
					// covering exactly the declared attach point; when the
					// plan omits the environment the wildcard scope agrees
					// with the server-assigned environment, so the mismatch
					// is the covered resource set. Either way keep walking in
					// case a later page still holds an exact match, which
					// wins over this entry. Keep the entry's id so the error
					// can name the attachment.
					if plannedEnvironment == "" {
						conflict.scopeMismatch = true
						if conflict.scopeMismatchId == "" {
							conflict.scopeMismatchId = policyAttachmentEntryId(attachment)
						}
						continue
					}
					conflict.environmentIndependent = true
					if conflict.environmentIndependentId == "" {
						conflict.environmentIndependentId = policyAttachmentEntryId(attachment)
					}
				case hasEnvironment && plannedEnvironment != "" && environment == plannedEnvironment &&
					policyAttachmentTargetsPlanResource(attachment, plan):
					// The entry mounts the policy on the planned resource in
					// the planned environment, but does not cover exactly
					// the one resource the plan declares (it also covers
					// others, or covers the declared one alongside them);
					// keep walking in case a later page still holds an exact
					// match, which wins over the mismatching entry. Keep the
					// entry's id so the error can name the attachment.
					conflict.scopeMismatch = true
					if conflict.scopeMismatchId == "" {
						conflict.scopeMismatchId = policyAttachmentEntryId(attachment)
					}
				case hasEnvironment && plannedEnvironment == "" &&
					policyAttachmentTargetsPlanResource(attachment, plan):
					// The plan omits environment_id, so the server assigns
					// the mount scope and the entry's environment cannot be
					// compared locally. An entry covering exactly the
					// planned resource is the attachment this create
					// conflicts with; an entry that also covers other
					// resources is a scope mismatch. Keep the entry's id
					// (and environment) for the unresolved error; neither is
					// adopted.
					if policyAttachmentCoversPlanResources(attachment, plan) {
						conflict.environmentScoped = true
						if conflict.environmentScopedId == "" {
							conflict.environmentScopedId = policyAttachmentEntryId(attachment)
							conflict.environmentScopedEnvironment = environment
						}
					} else {
						conflict.scopeMismatch = true
						if conflict.scopeMismatchId == "" {
							conflict.scopeMismatchId = policyAttachmentEntryId(attachment)
						}
					}
				}
			}
		}
		if len(page) < helper.PageSizeLarge {
			return conflict, nil
		}
	}
}

// policyAttachmentDeclaredEnvironment returns the environment the
// configuration declares, or empty when the plan leaves the mount scope to
// the API: environment_id is Optional+Computed, so an omitted value reaches
// Create as null or unknown.
func policyAttachmentDeclaredEnvironment(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

// policyAttachmentPlanEnvironment renders the environment a failure message
// names for the planned scope, covering the omitted (server-assigned) case.
func policyAttachmentPlanEnvironment(plan *policyAttachmentResourceModel) string {
	if environment := policyAttachmentDeclaredEnvironment(plan.EnvironmentId); environment != "" {
		return environment
	}
	return "assigned by the service"
}

// policyAttachmentWildcardReadback reports whether a GetPolicyAttachment
// read-back reports the environment-independent wildcard while the plan
// declared a concrete environment. Recording such an attachment is not
// possible without diverging from one side: writing the declared environment
// leaves the apply inconsistent, writing the server-reported mount reports a
// replacement on the next plan. An omitted environment_id (empty planned
// value) accepts the server-assigned mount, a plan that itself declares the
// wildcard is unaffected, and so is a read-back that confirms the declared
// environment; the Create read-back fails explicitly on this case instead of
// writing an inconsistent state.
func policyAttachmentWildcardReadback(readbackEnvironment, plannedEnvironment string) bool {
	return readbackEnvironment == policyAttachmentWildcardEnvironment &&
		plannedEnvironment != "" &&
		plannedEnvironment != policyAttachmentWildcardEnvironment
}

// policyAttachmentMatchesPlan reports whether a ListPolicies attachment
// entry covers exactly the planned attach point (gateway, environment,
// attached resource id and type) and nothing beyond it. Fields missing from
// the entry never match, so a contract-drifted projection is reported
// rather than silently adopted.
//
// A declared environment is compared for exact equality. When the plan
// omits environment_id the mount scope is the server's to assign, so an
// environment-independent entry (ListPolicies environmentId "*", documented
// as covering every environment) is the entry the corresponding create
// produces and matches; a concrete-environment entry does not. The match is
// only used to name a candidate or the conflicting attachment in an error,
// never to take an attachment over. Conflicts that do not match exactly fall
// back to the explicit error in Create instead of being adopted here.
//
// The attach scope must also match exactly. The resource models a single
// binding — CreatePolicyAttachment accepts exactly one attach resource ID,
// and the schema validator rejects a comma-joined value at plan time — so
// the plan declares one resource and only an entry that covers that
// resource and no others matches. An attachment created outside
// Terraform, or through the create-and-attach mode of alicloud_apig_policy,
// can cover several resources, which the server reports with a
// comma-joined attachResourceId or an attachResourceIds list.
// DeletePolicyAttachment removes the whole attachment, so adopting an entry
// that does not cover exactly the declared resource would remove the policy
// bindings of the undeclared resources on destroy (wider entry) or never
// converge (narrower entry, whose GetPolicyAttachment read-back reports an
// attachResourceId the plan does not declare). Scope-mismatching conflicts
// therefore fall back to the explicit error in Create instead of being
// adopted here.
func policyAttachmentMatchesPlan(attachment map[string]interface{}, plan *policyAttachmentResourceModel) bool {
	environment, ok := attachment["environmentId"].(string)
	if !ok || environment == "" {
		return false
	}
	if planned := policyAttachmentDeclaredEnvironment(plan.EnvironmentId); planned != "" {
		if environment != planned {
			return false
		}
	} else if environment != policyAttachmentWildcardEnvironment {
		return false
	}
	return policyAttachmentCoversPlanResources(attachment, plan)
}

// policyAttachmentCoversPlanResources reports whether the attachment entry
// covers exactly the one resource the plan declares in attach_resource_id
// and no others. The resource models a single binding: CreatePolicyAttachment
// accepts exactly one attach resource ID, and the plan value reaching this
// comparison is already validated to carry no comma. The entry side is still
// compared as a set, because an entry that covers several resources reports
// them as a comma-joined attachResourceId or an attachResourceIds list — and
// one that repeats the declared resource in both forms (or within one) still
// covers only that resource.
func policyAttachmentCoversPlanResources(attachment map[string]interface{}, plan *policyAttachmentResourceModel) bool {
	for field, want := range map[string]string{
		"gatewayId":          plan.GatewayId.ValueString(),
		"attachResourceType": plan.AttachResourceType.ValueString(),
	} {
		v, ok := attachment[field].(string)
		if !ok || v == "" || v != want {
			return false
		}
	}
	covered, ok := policyAttachmentResourceIdSet(attachment)
	if !ok {
		return false
	}
	declared := plan.AttachResourceId.ValueString()
	if declared == "" {
		return false
	}
	_, coveredDeclared := covered[declared]
	return len(covered) == 1 && coveredDeclared
}

// policyAttachmentEntryResourceIds lists every resource the attachment
// entry covers. A single-resource entry carries its ID in attachResourceId;
// an entry that attaches the policy to several resources reports them
// either as a comma-joined attachResourceId or as an attachResourceIds
// list.
func policyAttachmentEntryResourceIds(attachment map[string]interface{}) []string {
	var ids []string
	if v, ok := attachment["attachResourceId"].(string); ok && v != "" {
		ids = append(ids, strings.Split(v, ",")...)
	}
	for _, raw := range convert.ConvertToInterfaceArray(attachment["attachResourceIds"]) {
		ids = append(ids, fmt.Sprint(raw))
	}
	return ids
}

// policyAttachmentResourceIdSet collects the resources the attachment entry
// covers as a set, merging the comma-joined attachResourceId form with the
// attachResourceIds list. It reports false when the entry carries no id at
// all or an empty one, so contract-drifted projections fail the match
// instead of being silently adopted.
func policyAttachmentResourceIdSet(attachment map[string]interface{}) (map[string]struct{}, bool) {
	ids := make(map[string]struct{})
	for _, id := range policyAttachmentEntryResourceIds(attachment) {
		if id == "" {
			return nil, false
		}
		ids[id] = struct{}{}
	}
	if len(ids) == 0 {
		return nil, false
	}
	return ids, true
}

// policyAttachmentTargetsPlanResource reports whether a ListPolicies
// attachment entry targets the planned gateway and the one resource the
// plan declares in attach_resource_id, regardless of the environment it
// scopes or of the further resources the entry also covers. The entry ids
// are compared with the same coverage semantics as
// policyAttachmentCoversPlanResources (a comma-joined attachResourceId or
// an attachResourceIds list both count as covering their members), so an
// entry that mounts the policy on the declared resource alongside others
// conflicts with the create even though the plan declares a single
// resource: the conflict is then classified as a scope mismatch instead of
// falling through to the generic no-match error.
func policyAttachmentTargetsPlanResource(attachment map[string]interface{}, plan *policyAttachmentResourceModel) bool {
	for field, want := range map[string]string{
		"gatewayId":          plan.GatewayId.ValueString(),
		"attachResourceType": plan.AttachResourceType.ValueString(),
	} {
		v, ok := attachment[field].(string)
		if !ok || v == "" || v != want {
			return false
		}
	}
	covered, ok := policyAttachmentResourceIdSet(attachment)
	if !ok {
		return false
	}
	_, targets := covered[plan.AttachResourceId.ValueString()]
	return targets
}

// policyAttachmentState maps the GetPolicyAttachment response to the resource
// model. All writable attributes are required in the response; a missing or
// empty value fails the refresh instead of silently wiping the state. A
// read-back that reports several covered resources (a comma-joined
// attachResourceId or an attachResourceIds list) fails the same way: this
// resource models a single binding, and DeletePolicyAttachment removes the
// whole attachment, so a multi-resource record must not enter the state (see
// the guard below). The timeouts block is not part of the API response: it
// starts as a null object and is restored from the prior plan/state model
// when one is available.
func policyAttachmentState(object map[string]interface{}, id string, prior *policyAttachmentResourceModel) (policyAttachmentResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	model := policyAttachmentResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(policyAttachmentTimeoutAttrTypes)},
		Id:       types.StringValue(id),
	}
	if prior != nil {
		model.Timeouts = prior.Timeouts
	}

	fields := []struct {
		attribute   string
		responseKey string
		target      *types.String
	}{
		{"policy_id", "policyId", &model.PolicyId},
		{"gateway_id", "gatewayId", &model.GatewayId},
		{"environment_id", "environmentId", &model.EnvironmentId},
		{"attach_resource_id", "attachResourceId", &model.AttachResourceId},
		{"attach_resource_type", "attachResourceType", &model.AttachResourceType},
	}
	for _, field := range fields {
		value, ok := object[field.responseKey].(string)
		if !ok || value == "" {
			return policyAttachmentResourceModel{}, append(diags, policyAttachmentErrorDiagf(
				"%s is required in the GetPolicyAttachment response, got %T %v", field.attribute, object[field.responseKey], object[field.responseKey]))
		}
		*field.target = types.StringValue(value)
	}

	// The single-binding contract guard. GetPolicyAttachment documents
	// attachResourceId as the ID of the one resource the attachment binds,
	// and the schema validator rejects a comma-joined attach_resource_id at
	// plan time, so a read-back that instead reports several covered
	// resources — a comma-joined attachResourceId or an attachResourceIds
	// list, the forms ListPolicies uses for attachments that cover several
	// resources — describes a record this resource must not manage:
	// DeletePolicyAttachment removes the whole attachment, so a state entry
	// recording it would make a later destroy remove the policy bindings of
	// resources this configuration never declared. Failing here covers every
	// read path at once: the Create read-back, refresh, import (whose refresh
	// follows the passthrough id), and the refresh of a state an older
	// revision of this resource recorded against a multi-resource record.
	// The remote attachment is left untouched; the error tells the user to
	// drop the state entry and manage multi-resource attachments with the
	// create-and-attach mode of alicloud_apig_policy instead. A redundant
	// form that still reports exactly one covered resource — for example the
	// singular value echoed by an attachResourceIds list holding the same
	// one id — passes: the record it describes is the single binding this
	// resource models, and the singular value is what the state records.
	rawAttachResourceId := model.AttachResourceId.ValueString()
	coveredResources := make(map[string]struct{})
	for _, id := range policyAttachmentEntryResourceIds(object) {
		if id != "" {
			coveredResources[id] = struct{}{}
		}
	}
	if strings.Contains(rawAttachResourceId, ",") || len(coveredResources) > 1 {
		coveredNote := strings.Join(policyAttachmentEntryResourceIds(object), ", ")
		return policyAttachmentResourceModel{}, append(diags, policyAttachmentErrorDiagf(
			"the policy attachment %s covers several resources (%s): GetPolicyAttachment reports them with a comma-joined attachResourceId (%q) or an attachResourceIds list, but %s models a single binding — CreatePolicyAttachment accepts exactly one attach resource ID and attach_resource_id rejects a comma-joined value at plan time — while DeletePolicyAttachment removes the whole attachment, so recording this record in the state would make a later destroy remove the policy bindings of resources this configuration never declared; the remote attachment was left untouched: remove this resource from the configuration and the state (terraform state rm), and manage an attachment that must cover several resources with alicloud_apig_policy and attach_resource_ids or outside Terraform",
			id, coveredNote, rawAttachResourceId, policyAttachmentTypeName))
	}

	model.Config = policyAttachmentString(object["config"])

	return model, diags
}

// policyAttachmentErrorDiagf builds a validation diagnostic for
// contract-drifted GetPolicyAttachment responses.
func policyAttachmentErrorDiagf(format string, args ...interface{}) diag.Diagnostic {
	return diag.NewErrorDiagnostic(
		fmt.Sprintf("Reading %s response", policyAttachmentTypeName),
		fmt.Sprintf(format, args...),
	)
}

func policyAttachmentString(raw interface{}) types.String {
	if v, ok := raw.(string); ok && v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}
