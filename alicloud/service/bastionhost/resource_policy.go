package bastionhost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"syscall"
	"time"

	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const policyResourceTypeName = "alicloud_bastionhost_policy"

const (
	policyCreateTimeout = 5 * time.Minute
	policyUpdateTimeout = 5 * time.Minute
	policyDeleteTimeout = 5 * time.Minute
)

// policyIdSeparator joins the bastion host instance ID and the policy ID into
// the Terraform resource ID "InstanceId:PolicyId", the same composite format
// the sibling sub-resources of this package use.
const policyIdSeparator = ":"

var (
	_ resource.Resource                = &policyResource{}
	_ resource.ResourceWithImportState = &policyResource{}
)

func NewPolicyResource() resource.Resource {
	return &policyResource{}
}

type policyResource struct {
	fwadapt.ResourceBase
}

type policyResourceModel struct {
	Id         types.String   `tfsdk:"id"`
	Timeouts   timeouts.Value `tfsdk:"timeouts"`
	InstanceId types.String   `tfsdk:"instance_id"`
	PolicyName types.String   `tfsdk:"policy_name"`
	Comment    types.String   `tfsdk:"comment"`
	Priority   types.Int64    `tfsdk:"priority"`
	ProjectId  types.Int64    `tfsdk:"project_id"`
}

func (r *policyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = policyResourceTypeName
}

func (r *policyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Bastion Host policy resource, which groups a set of rules of a bastion host instance and places them at a common priority.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the policy. It is formatted as `<instance_id>:<policy_id>`.",
			},
			"instance_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The ID of the bastion host instance where the policy is created.",
			},
			"policy_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the policy. It must be 1 to 128 characters in length.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.LengthAtMost(128),
				},
			},
			"comment": schema.StringAttribute{
				Optional: true,
				Computed: true,
				// UseStateForUnknown keeps the applied value in the plan when the
				// configuration removes the comment: without it the plan is unknown
				// on every update, and the patch-style ModifyPolicy would send the
				// empty comment string, which clears the comment instead of keeping
				// it.
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The comment of the policy. It must be 0 to 500 characters in length. Removing it from the configuration leaves the comment unchanged; set it to the empty string to clear the comment." +
					" GetPolicy keeps a cleared or never-set comment as a present empty string, so a policy without a comment reads back as an empty string rather than null.",
				Validators: []validator.String{
					stringvalidator.LengthAtMost(500),
				},
			},
			// The API assigns priority 1 to a policy created without one, so the
			// attribute is computed from the read-back rather than defaulted in
			// the schema; the plan keeps the state value while it stays unset in
			// the configuration.
			"priority": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: "The priority of the policy. Valid values: 1 to 100. The default value is 1. A smaller value stands for a higher priority.",
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"project_id": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
					// ProjectId is a create-time scope: CreatePolicy is the
					// only call that consumes it as input, while GetPolicy,
					// ModifyPolicy and DeletePolicy only take it as a locator.
					// An in-place change would locate the modify in the new
					// scope and fail with a not-found (or silently drift when
					// the new value collapses to unscoped), so a configured
					// change forces a replacement instead.
					int64planmodifier.RequiresReplace(),
				},
				Validators: []validator.Int64{
					// 0 keeps the established "no project scope" meaning —
					// every request omits ProjectId — while a negative value
					// would silently carry no scope either, so values below 0
					// are rejected at plan time.
					int64validator.AtLeast(0),
				},
				// GetPolicy does not return this field, so the provider keeps
				// the applied value in the state instead of refreshing it. The
				// attribute is Optional+Computed with UseStateForUnknown so a
				// configuration that removes it plans the previously applied
				// scope and the applied state matches the plan: an update that
				// writes the prior value back over a null plan would fail the
				// plan/apply consistency check. Removing the attribute from
				// the configuration keeps the applied scope and does not
				// trigger the replacement; only a configured value change
				// does.
				Description: "The ID of the project the bastion host instance belongs to. 0 or omitted means the policy is not scoped to any project. GetPolicy does not return this field, so the provider keeps the applied value in the state instead of refreshing it; removing it from the configuration keeps the previously applied scope, and changing the configured value forces a replacement.",
			},
		},
	}
}

func (r *policyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan policyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, policyCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// ProjectId is Optional+Computed, so a create plan that leaves it unset
	// arrives unknown: the create runs unscoped (no ProjectId in the request)
	// and the state stores null, which UseStateForUnknown keeps stable on the
	// updates that follow.
	if plan.ProjectId.IsUnknown() {
		plan.ProjectId = types.Int64Null()
	}

	// One deadline covers the create write and the read-back that confirms the
	// new policy, so the total create time stays within the configured timeout.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	client := r.Meta()

	request, err := policyBuildRequest(client, &plan, false)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: building the request", policyResourceTypeName),
			err.Error(),
		)
		return
	}

	// The abandoned-create report below distinguishes the policies that appeared
	// while the create was in flight from the ones that already existed before
	// the write. The distinction is only for reporting, never for adoption: the
	// same-named policy IDs are snapshotted here, before the write, so an
	// unobservable create failure can list the candidates that appeared in its
	// window for manual verification. A listing that fails returns nil, which
	// disables the report — without the snapshot the candidates cannot be told
	// apart, and an ownership that cannot be established is not guessed.
	preExistingIds := policySnapshotSameNameIds(opCtx, client, &plan)

	// CreatePolicy has no ClientToken, so a retried create could duplicate the
	// policy: the non-idempotent preset is used, which retries nothing whose
	// outcome the answer may hide. The one exception is a structured 5xx
	// answer — the contract declares InternalError(500) transient, and the
	// server answered, so a single retry carries the same risk profile the
	// other four operations of this contract already accept under
	// DefaultWritePolicy: if the first attempt actually landed, the retry is
	// rejected with PolicyAlreadyExists instead of silently creating a second
	// policy. Unobservable outcomes (transport failures, timeouts) stay
	// fail-fast and keep the abandoned-create reporting below.
	createRetryPolicy := helper.NonIdempotentWritePolicy()
	createRetryPolicy.MaxServer5xxRetries = 1
	response, err := helper.RetryWithPolicy(opCtx, operationTimeout, createRetryPolicy, func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Yundun-bastionhost", "2019-12-09", policyCreateAction, nil, request, false)
	})
	logs.AddDebug(policyCreateAction, response, request)
	if err != nil {
		// A PolicyId that survived inside a FAILED call's response map is not
		// adopted: the create did not succeed, so nothing proves the ID names a
		// policy this very request created — a rejection body that happens to
		// carry a PolicyId may equally echo an existing, possibly another
		// writer's policy, and persisting it would taint the resource so a
		// replacement apply deletes that foreign policy. The definite ID is
		// only the one a SUCCESSFUL CreatePolicy returns; the read-back
		// failures below keep exactly that confirmed ID. Every failed create
		// leaves the state empty, so the next apply retries the create instead
		// of acting on an unowned ID.
		if preExistingIds != nil && policyCreateOutcomeUnobservable(err) {
			// An unobservable outcome — the write policy abandons in-flight
			// requests, so a deadline, a dropped connection or a transport
			// timeout can hide a create the server committed — cannot be
			// resolved into ownership: a same-named policy the later listing
			// finds may be this create's landing, but it may equally be another
			// writer's (another workspace, the console or the CLI can land an
			// identical one in the same window, and CreatePolicy has no
			// request-level identifier to correlate the two), especially when
			// both writers use the same template with the optional comment and
			// priority unset. Nothing is written to the state; the original
			// error is kept and the candidates are appended for manual
			// verification and recovery.
			if detail := policyReportAbandonedCreate(ctx, client, &plan, preExistingIds); detail != "" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling %s", policyResourceTypeName, policyCreateAction),
					errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.InstanceId.ValueString(), policyCreateAction, errs.AlibabaCloudSdkGoERROR).Error()+detail,
				)
				return
			}
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", policyResourceTypeName, policyCreateAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, plan.InstanceId.ValueString(), policyCreateAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	policyId := responseString(response["PolicyId"])
	if policyId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", policyResourceTypeName, policyCreateAction),
			fmt.Sprintf("%s returned an empty PolicyId: %v", policyCreateAction, response),
		)
		return
	}
	id := plan.InstanceId.ValueString() + policyIdSeparator + policyId

	// The write is accepted before the policy becomes readable, so the read-back
	// polls GetPolicy until the policy appears instead of failing the create on
	// a not-found that only means eventual consistency.
	object, err := policyWaitForReadBack(opCtx, client, id, plan.ProjectId.ValueInt64(), operationTimeout, true)
	if err != nil {
		// The policy exists on the server (its ID was returned), so the plan is
		// persisted with that ID before the error: the failed create taints the
		// resource instead of losing it, and the next apply replaces it rather
		// than orphaning it. The Optional+Computed values a create plan leaves
		// unknown are nulled first, because a persisted state must carry known
		// values only.
		plan.Id = types.StringValue(id)
		policyNullUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading back the new policy via %s", policyResourceTypeName, policyGetAction),
			err.Error(),
		)
		return
	}

	state, err := policyStateFromResponse(plan.InstanceId.ValueString(), object, &plan)
	if err != nil {
		plan.Id = types.StringValue(id)
		policyNullUnknowns(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping the %s response", policyResourceTypeName, policyGetAction),
			err.Error(),
		)
		return
	}
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *policyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state policyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	svc := NewService(r.Meta())
	// ProjectId is not part of the composite ID and GetPolicy does not return
	// it, so the read passes the state's value along: a policy scoped to a
	// project stays reachable (its instance cannot be read without the scope).
	object, err := svc.DescribePolicy(ctx, state.Id.ValueString(), state.ProjectId.ValueInt64())
	if err != nil {
		if policyIsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", policyResourceTypeName, policyGetAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), policyGetAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	instanceId, _, err := policyParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: parsing the resource ID", policyResourceTypeName),
			err.Error(),
		)
		return
	}
	model, err := policyStateFromResponse(instanceId, object, &state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping the %s response", policyResourceTypeName, policyGetAction),
			err.Error(),
		)
		return
	}
	model.Timeouts = state.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *policyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state policyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, policyUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the modify write and the read-back that confirms the
	// new attributes, so the total update time stays within the configured
	// timeout.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId, policyId, err := policyParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the resource ID", policyResourceTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()

	// ProjectId is Optional+Computed with UseStateForUnknown, so a plan that
	// removed the attribute carries the prior state's scope instead of null:
	// both the modify request and the read-back need the scope to reach a
	// policy inside a project, and the applied state then equals the planned
	// one instead of writing the prior value back over a null plan.

	// ModifyPolicy is a patch-style update: a parameter omitted from the
	// request keeps its current value, so the update request must carry every
	// policy attribute explicitly, including the empty comment string that
	// clears the comment.
	request, err := policyBuildRequest(client, &plan, true)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: building the request", policyResourceTypeName),
			err.Error(),
		)
		return
	}
	request["PolicyId"] = policyId

	response, err := helper.RetryWithPolicy(opCtx, operationTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Yundun-bastionhost", "2019-12-09", policyModifyAction, nil, request, false)
	})
	logs.AddDebug(policyModifyAction, response, request)
	if err != nil {
		if policyIsNotFound(err) {
			// Update must not remove the state: returning a null object here
			// fails the framework contract. The policy or its instance is gone,
			// so the error tells the user to refresh, and the next Read removes
			// the resource.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling %s", policyResourceTypeName, policyModifyAction),
				fmt.Sprintf("the policy %s or its instance no longer exists; refresh the state so the resource is removed: %s", state.Id.ValueString(), err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling %s", policyResourceTypeName, policyModifyAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), policyModifyAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// The read-back must confirm the requested attributes, not only that the
	// policy still exists: ModifyPolicy's answer says the request was
	// accepted, and eventual consistency can serve the stale values for a
	// while, so the poll keeps describing the policy until the visible
	// attributes equal the plan.
	object, err := policyWaitForUpdated(opCtx, client, state.Id.ValueString(), plan.ProjectId.ValueInt64(), operationTimeout, &plan)
	if err != nil {
		if policyIsNotFound(err) {
			// The modify was accepted, but the policy is already gone by the
			// time the read-back runs (deleted out of band). A not-found is
			// terminal here, not pending: the read-back returns it
			// immediately instead of polling it to the update timeout, and
			// the error points at a refresh — the next Read removes the
			// resource.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading back the modified policy via %s", policyResourceTypeName, policyGetAction),
				fmt.Sprintf("the policy %s no longer exists; refresh the state so the resource is removed: %s", state.Id.ValueString(), err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back the modified policy via %s", policyResourceTypeName, policyGetAction),
			err.Error(),
		)
		return
	}
	model, err := policyStateFromResponse(instanceId, object, &plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: mapping the %s response", policyResourceTypeName, policyGetAction),
			err.Error(),
		)
		return
	}
	model.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *policyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state policyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, policyDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the delete write and the wait for the policy to
	// disappear, so the total delete time stays within the configured timeout.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	instanceId, policyId, err := policyParseId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the resource ID", policyResourceTypeName),
			err.Error(),
		)
		return
	}

	client := r.Meta()
	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"InstanceId": instanceId,
		"PolicyId":   policyId,
	}
	// A zero ProjectId is omitted like the reads omit it: 0 is the unscoped
	// value, and the delete request must scope the same policy the read (and
	// the create that wrote it) addressed.
	if !state.ProjectId.IsNull() && state.ProjectId.ValueInt64() > 0 {
		request["ProjectId"] = state.ProjectId.ValueInt64()
	}

	// DeletePolicy is idempotent: deleting an already deleted policy answers
	// PolicyNotFound, which the delete treats as done.
	response, err := helper.RetryWithPolicy(opCtx, operationTimeout, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return client.RpcPost("Yundun-bastionhost", "2019-12-09", policyDeleteAction, nil, request, false)
	})
	if policyIsNotFound(err) {
		// The policy (or its parent instance) is already gone; the delete is
		// done.
		err = nil
	}
	logs.AddDebug(policyDeleteAction, response, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", policyResourceTypeName, policyDeleteAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, state.Id.ValueString(), policyDeleteAction, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// The delete write is accepted before the policy disappears from GetPolicy,
	// so its disappearance is confirmed before the destroy finishes.
	if waitErr := policyWaitForDeleted(opCtx, client, state.Id.ValueString(), state.ProjectId.ValueInt64(), operationTimeout); waitErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the policy to disappear", policyResourceTypeName),
			waitErr.Error(),
		)
		return
	}
}

func (r *policyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// policyParseId splits "InstanceId:PolicyId" back into its two parts. The
// split itself is delegated to helper.ParseResourceId, the shared parser the
// sibling sub-resources of this package use for the same composite format.
func policyParseId(id string) (string, string, error) {
	parts, err := helper.ParseResourceId(id, 2)
	if err != nil {
		return "", "", fmt.Errorf("invalid resource ID %q: the ID must be formatted as <instance_id>:<policy_id>", id)
	}
	return parts[0], parts[1], nil
}

// policyBuildRequest renders the model as the CreatePolicy/ModifyPolicy
// request body. Both APIs take the same parameter set (ModifyPolicy adds
// PolicyId, which the caller appends). Comment and Priority are
// Optional+Computed with UseStateForUnknown, so removing either from the
// configuration plans the prior state value, and the request resends it
// instead of clearing or defaulting it; the isUpdate empty-comment form
// stays reachable only when the prior state comment is itself null. Priority
// travels as a string on the wire even though the schema keeps it an
// integer.
func policyBuildRequest(client *tfclient.AliyunClient, model *policyResourceModel, isUpdate bool) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"RegionId":   client.RegionId,
		"InstanceId": model.InstanceId.ValueString(),
		"PolicyName": model.PolicyName.ValueString(),
	}
	if model.Comment.IsNull() || model.Comment.IsUnknown() {
		// Comment is Optional+Computed, so an unset comment arrives as
		// unknown on create, where the API leaves it unset (it reads back as
		// the empty string). On update, UseStateForUnknown keeps a comment
		// removed from the configuration out of this branch; the empty
		// string is only sent when the prior state comment is null, where it
		// clears whatever the failed read-back left unconfirmed.
		if isUpdate {
			request["Comment"] = ""
		}
	} else {
		request["Comment"] = model.Comment.ValueString()
	}
	// Priority is Optional+Computed, so an unset one arrives as unknown on
	// create; the API then assigns its own default, which the read-back stores.
	if !model.Priority.IsNull() && !model.Priority.IsUnknown() {
		request["Priority"] = strconv.FormatInt(model.Priority.ValueInt64(), 10)
	}
	// ProjectId is Optional+Computed like Priority, but the create plan
	// normalizes its unknown to null before the request is built, so an
	// unknown never reaches this point; the guard keeps the two fields
	// symmetric all the same. A zero is omitted exactly like the reads omit
	// it (see policyDescribeOnce and policyListSameNameOnce): 0 is the
	// unscoped value the server assigns itself, and sending it explicitly
	// would make the write's request differ from the read that must find the
	// same policy.
	if !model.ProjectId.IsNull() && !model.ProjectId.IsUnknown() && model.ProjectId.ValueInt64() > 0 {
		request["ProjectId"] = model.ProjectId.ValueInt64()
	}
	return request, nil
}

// policyStateFromResponse maps a GetPolicy Policy object onto the resource
// model. carriedModel supplies the values GetPolicy does not return (ProjectId);
// the comment is mapped presence-aware (see responseComment), so a cleared or
// never-set comment reads back as the empty string and stays consistent with a
// comment = "" configuration. The timeouts block is carried over by the caller
// because it follows the plan or the prior state rather than the API response.
func policyStateFromResponse(instanceId string, object map[string]interface{}, carriedModel *policyResourceModel) (policyResourceModel, error) {
	// A read-back object without a policy ID cannot produce a usable composite
	// resource ID; surfacing it here keeps the caller from persisting a state
	// whose ID ends in a dangling separator. Create already checks the ID the
	// CreatePolicy call returned; this guards the GetPolicy path.
	policyId := responseString(object["PolicyId"])
	if policyId == "" {
		return policyResourceModel{}, fmt.Errorf("%s returned a Policy object without a PolicyId: %v", policyGetAction, object)
	}
	model := policyResourceModel{
		Id:         types.StringValue(instanceId + policyIdSeparator + policyId),
		InstanceId: types.StringValue(instanceId),
		PolicyName: types.StringValue(responseString(object["PolicyName"])),
		Comment:    responseComment(object["Comment"]),
		ProjectId:  carriedModel.ProjectId,
	}
	priority, err := responseInt64(object["Priority"])
	if err != nil {
		return model, fmt.Errorf("converting the Priority %v of %s to an integer: %w", object["Priority"], policyGetAction, err)
	}
	model.Priority = types.Int64Value(priority)
	return model, nil
}

// policyNullUnknowns nulls the Optional+Computed values of a create plan that
// are still unknown — the comment and the priority stay unknown through
// create when the configuration leaves them unset — because a state persisted
// after the apply must carry known values only. The ID is set by the caller
// beforehand and is left as-is. ProjectId is normalized in Create before any
// of these paths run; it is kept here for the same defensive coverage.
func policyNullUnknowns(model *policyResourceModel) {
	if model.Comment.IsUnknown() {
		model.Comment = types.StringNull()
	}
	if model.Priority.IsUnknown() {
		model.Priority = types.Int64Null()
	}
	if model.ProjectId.IsUnknown() {
		model.ProjectId = types.Int64Null()
	}
}

// errPolicyNotConverged marks a read-back after ModifyPolicy whose visible
// attributes do not yet equal the requested ones. It is the retryable
// condition of policyWaitForUpdated, exactly the role errPolicyStillExists
// plays for the delete wait. Like that sentinel it is a plain error value
// wrapped with %w rather than a custom error type, for the same planner
// reason: the CI AccTest impact planner treats a new Error method in a
// changed service file as an unbounded interface dispatch and blocks the
// test scope.
var errPolicyNotConverged = errors.New("the modified policy has not converged to the requested attributes")

// policyWaitForUpdated polls GetPolicy after ModifyPolicy until the policy's
// visible attributes equal the requested ones. An existence-only read-back
// would confirm the stale values: ModifyPolicy's answer only says the request
// was accepted, and eventual consistency can keep serving them for a while,
// so the update would succeed with the old attributes in the state while the
// server catches up — or never. The poll keeps describing the policy until
// policyReadBackConverged matches the plan; a timeout surfaces the last
// observed difference. A not-found GetPolicy stays terminal here (the
// modified policy is gone, see policyReadBackPolicy), and the poll goes
// through policyDescribeOnce so this retry layer is the only one.
func policyWaitForUpdated(ctx context.Context, client *tfclient.AliyunClient, id string, projectId int64, timeout time.Duration, want *policyResourceModel) (map[string]interface{}, error) {
	svc := NewService(client)
	policy := policyReadBackPolicy(false).WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errPolicyNotConverged)
	})
	var lastDifference string
	object, err := helper.RetryWithPolicy(ctx, timeout, policy, func() (map[string]interface{}, error) {
		object, err := svc.policyDescribeOnce(ctx, id, projectId)
		if err != nil {
			return nil, err
		}
		if err := policyReadBackConverged(object, want); err != nil {
			if errors.Is(err, errPolicyNotConverged) {
				lastDifference = err.Error()
			}
			return nil, err
		}
		return object, nil
	})
	// The timeout surfaces as a bare context error, which would hide what the
	// last read-back actually observed; the final difference is what an
	// operator needs to tell a slow eventual consistency from an update the
	// server never applied.
	if errors.Is(err, context.DeadlineExceeded) && lastDifference != "" {
		return object, fmt.Errorf("the update timeout ran out before the modified policy converged: %s (%w)", lastDifference, err)
	}
	return object, err
}

// policyReadBackConverged compares the read-back Policy object's mutable
// attributes with the ones the update requested. The comparison goes through
// the same mapping helpers the state uses, and the comment compares null and
// "" as one cleared value (types.String.ValueString of a null is ""), so a
// request that cleared the comment does not poll forever on a null-vs-empty
// answer difference. Priority is compared only when the plan carries a value:
// UseStateForUnknown plans the prior state value when the configuration
// removes it, but the plan is unknown while the attribute stays unset, and a
// request that omitted Priority keeps whatever the server answers.
func policyReadBackConverged(object map[string]interface{}, want *policyResourceModel) error {
	var differences []string
	if got := responseString(object["PolicyName"]); got != want.PolicyName.ValueString() {
		differences = append(differences, fmt.Sprintf("policy_name: read back %q, requested %q", got, want.PolicyName.ValueString()))
	}
	if got := responseComment(object["Comment"]).ValueString(); got != want.Comment.ValueString() {
		differences = append(differences, fmt.Sprintf("comment: read back %q, requested %q", got, want.Comment.ValueString()))
	}
	if !want.Priority.IsNull() && !want.Priority.IsUnknown() {
		got, err := responseInt64(object["Priority"])
		if err != nil {
			// The read-back object's Priority is unusable — the same mapping
			// error policyStateFromResponse would raise on it — and retrying
			// a deterministic decode failure would only burn the update
			// timeout, so it is terminal here.
			return fmt.Errorf("converting the Priority %v of %s to an integer: %w", object["Priority"], policyGetAction, err)
		}
		if got != want.Priority.ValueInt64() {
			differences = append(differences, fmt.Sprintf("priority: read back %d, requested %d", got, want.Priority.ValueInt64()))
		}
	}
	if len(differences) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", errPolicyNotConverged, strings.Join(differences, "; "))
}

// policyReconcileAbandonedCreate looks for the policies a CreatePolicy call
// may have left behind when its outcome became unobservable: the
// non-idempotent write policy abandons in-flight requests, so a create whose
// response never arrived can still have been submitted remotely. It lists the
// instance's policies by the exact planned name (PolicyName is a server-side
// filter of ListPolicies) under the planned project scope and reports the
// same-named policies that appeared while the create was in flight (their IDs
// are absent from the pre-create snapshot preExistingIds) as candidates — and
// only as candidates: nothing here ever writes an ID into the state, because
// a candidate's attributes cannot prove whose create landed it. Two writers
// using the same template produce the identical name, comment and priority,
// in particular when both leave the optional fields unset, and CreatePolicy
// has no client token or request id correlation that a later listing could
// consult; only an ID this create's own response carried (see the Create
// error path) is ownership. A candidate the snapshot already held is a policy
// that predates the create — the server refuses same-named creates
// (PolicyAlreadyExists), so the abandoned create cannot have landed under
// this name while it exists, and that listing is terminal with no candidates.
//
// A single immediate listing is not enough: the abandoned write races the
// listing, because the server commits the submitted policy moments after the
// create's deadline already expired. The window therefore polls for a short
// bounded time, spacing the listings so a remotely submitted policy has time
// to land while the caller waits at most tens of seconds. A window that ends
// without a candidate (the write never landed, or the policies the listing
// keeps failing to return), a snapshot policy, and list calls that keep
// erroring all return no candidates — the create then keeps the plain error
// path, the same outcome as before this reporting existed. The polling runs
// with its own short deadline rather than the create's operation timeout,
// which has typically just expired when this path runs, and detached from the
// caller's cancellation: the create this reports on can have been abandoned
// by a Terraform cancellation (SIGINT), and that is exactly when the listing
// must still go out and record the identities, so the lifecycle context's
// cancellation is dropped (context.WithoutCancel) while its values are kept.
const (
	policyReconcileTimeout  = 30 * time.Second
	policyReconcileInterval = 3 * time.Second
)

// policyReconcileContext derives the polling context from a caller context
// that may already be canceled: the cancellation (a Terraform SIGINT that
// abandoned the in-flight create) is dropped — this is exactly when the
// listing must still go out — while the values are kept and a fresh
// policyReconcileTimeout deadline bounds the window.
func policyReconcileContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), policyReconcileTimeout)
}

// policyAbandonedCreateCandidate is one same-named policy the abandoned-create
// report found: its ID appeared while the create was in flight, and its other
// fields are carried along for the operator's verification. They are shown,
// never matched: matching is what the report deliberately does not do, since
// the same template on two writers produces identical values.
type policyAbandonedCreateCandidate struct {
	policyId string
	comment  string
	priority interface{}
}

// policyReconcileAbandonedCreate polls the planned name's listings for the
// bounded policyReconcileTimeout window and returns the candidates that
// appeared while the create was in flight. An empty result means no report:
// the create keeps the plain error path.
func policyReconcileAbandonedCreate(ctx context.Context, client *tfclient.AliyunClient, plan *policyResourceModel, preExistingIds map[string]struct{}) []policyAbandonedCreateCandidate {
	reconcileCtx, cancel := policyReconcileContext(ctx)
	defer cancel()

	svc := NewService(client)
	filters := map[string]interface{}{
		"PolicyName": plan.PolicyName.ValueString(),
	}
	if projectId := plan.ProjectId.ValueInt64(); projectId > 0 {
		filters["ProjectId"] = projectId
	}
	for {
		policies, _, err := svc.ListPoliciesPage(reconcileCtx, plan.InstanceId.ValueString(), 1, helper.PageSizeLarge, filters)
		if err == nil {
			if candidates, done := policySelectAbandonedCreateCandidates(policies, preExistingIds, plan.PolicyName.ValueString()); done {
				return candidates
			}
		}
		select {
		case <-reconcileCtx.Done():
			return nil
		case <-time.After(policyReconcileInterval):
		}
	}
}

// policySelectAbandonedCreateCandidates examines one listing of the policies
// the planned name matches and returns the candidates for the
// abandoned-create report: the entries whose ID is absent from the
// pre-existing snapshot (they appeared while the create was in flight) and
// whose own name is the planned one. No attribute of a candidate — comment,
// priority, or the name itself — is matched against the plan, because no
// combination of them proves the candidate is this create's landing rather
// than another writer's; the ID alone decides candidacy, and the report's
// reader does the verification. A listing whose only same-named entry the
// snapshot already held is terminal (done with no candidates): the server
// refuses same-named creates, so the abandoned create cannot have landed
// under this name while that policy exists. An empty listing, entries under
// another name, and entries too unusable to identify (not an object, no
// usable policy ID) keep the caller polling — they cannot be reported, but
// they do not prove the create never landed either.
func policySelectAbandonedCreateCandidates(policies []interface{}, preExistingIds map[string]struct{}, policyName string) (candidates []policyAbandonedCreateCandidate, done bool) {
	preExistingSeen := false
	for _, raw := range policies {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		policyId := responseString(object["PolicyId"])
		if policyId == "" {
			continue
		}
		// The PolicyName filter of the listing is trusted only as a narrowing
		// hint: the entry's own name decides, so a fuzzy or ignored filter
		// cannot hand the report a policy the plan never named.
		if responseString(object["PolicyName"]) != policyName {
			continue
		}
		if _, existed := preExistingIds[policyId]; existed {
			// A same-named policy that predates the create: not a candidate,
			// and the reason the listing may be terminal without any.
			preExistingSeen = true
			continue
		}
		candidates = append(candidates, policyAbandonedCreateCandidate{
			policyId: policyId,
			comment:  responseString(object["Comment"]),
			priority: object["Priority"],
		})
	}
	if len(candidates) > 0 {
		return candidates, true
	}
	if preExistingSeen {
		return nil, true
	}
	return nil, false
}

// policyReportAbandonedCreate collects the abandoned-create candidates for
// the planned name and renders them as the guidance appended to the create's
// error. The guidance keeps the original failure the sole verdict — no ID is
// written to the state, nothing is adopted — and gives the operator the
// candidates' IDs with enough of their attributes for verification, the ways
// to check whose create landed them, and both recovery routes (import this
// create's landing into the state, or delete another writer's policy out of
// the way), because a rerun cannot create the policy again once one exists
// under the name. No candidates, or a window that never produced a usable
// listing, returns the empty string: the plain error path already tells the
// operator everything the provider can prove.
func policyReportAbandonedCreate(ctx context.Context, client *tfclient.AliyunClient, plan *policyResourceModel, preExistingIds map[string]struct{}) string {
	candidates := policyReconcileAbandonedCreate(ctx, client, plan, preExistingIds)
	if len(candidates) == 0 {
		return ""
	}
	return policyAbandonedCreateDetail(plan.InstanceId.ValueString(), candidates)
}

// policyAbandonedCreateDetail renders the collected candidates as the
// guidance appended to the abandoned create's error.
func policyAbandonedCreateDetail(instanceId string, candidates []policyAbandonedCreateCandidate) string {
	var rendered strings.Builder
	rendered.WriteString("\n\nThe CreatePolicy outcome could not be observed, so the provider cannot prove whether this request created a policy, and no policy ID was written to the state. The following same-named policy appeared while the create was in flight and may or may not be this create's landing: ")
	for i, candidate := range candidates {
		if i > 0 {
			rendered.WriteString("; ")
		}
		fmt.Fprintf(&rendered, "%s%s%s (comment %q, priority %v)", instanceId, policyIdSeparator, candidate.policyId, candidate.comment, candidate.priority)
	}
	fmt.Fprintf(&rendered, ". Matching name, comment or priority does not establish ownership - another writer using the same template produces the same values - so verify these candidates before acting: check %s, the console, or the other workspace's state to find whose create landed them. If one is this create's landing, take it over with `terraform import alicloud_bastionhost_policy.<name> %s%s<policy-id>` (or delete it if it is not wanted); if it is another writer's, leave it alone - a rerun cannot create the policy again while it exists. Do not rerun apply expecting the provider to adopt a candidate automatically.", policyGetAction, instanceId, policyIdSeparator)
	return rendered.String()
}

// policyCreateOutcomeUnobservable reports whether a failed CreatePolicy may
// have been committed server-side while its outcome stayed hidden: the
// non-idempotent write policy abandons in-flight requests, so a deadline, a
// dropped connection or a transport timeout can all hide a create the server
// actually accepted, and so can a response the client could not decode — the
// legacy RpcPost path surfaces an undecodable 4xx/5xx body (a 502 HTML error
// page, say) as a bare JSON decode error, which hides the verdict the same
// way a dropped connection does. Every other failure — a structured business
// rejection like PolicyAlreadyExists, InvalidParameter or a permission
// denial, and any other error the server answered readably — proves the
// create did not happen, so the abandoned-create reconciliation must not run
// for it: reconciling on a rejection risks adopting a same-named policy that
// existed all along.
func policyCreateOutcomeUnobservable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var clientErr *sdkerrors.ClientError
	if errors.As(err, &clientErr) {
		return true
	}
	// An undecodable response body is an unknown outcome, not a rejection:
	// the request reached the server, but its answer (a bare JSON decode
	// error carries neither a code nor a status) cannot prove the write did
	// not land, so the candidates are reported for manual verification the
	// same as any other abandoned create.
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return true
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return true
	}
	return false
}

// policySnapshotSameNameIds lists the policies the planned name already
// matches before the create runs and collects their IDs. It tells the
// abandoned-create report which same-named policies predate the create: an ID
// the snapshot holds is never a candidate (the server refuses same-named
// creates, so the create cannot have landed while it exists), while an ID the
// snapshot does not hold appeared while the create was in flight and is
// reported as a candidate. A listing that fails returns nil — an unknown
// baseline, which disables the report entirely, since without it the
// candidates cannot be told apart from the pre-existing — while a name with
// no matches yields an empty, fully usable map.
func policySnapshotSameNameIds(ctx context.Context, client *tfclient.AliyunClient, plan *policyResourceModel) map[string]struct{} {
	policies, err := NewService(client).policyListSameNameOnce(ctx, plan.InstanceId.ValueString(), plan.PolicyName.ValueString(), plan.ProjectId.ValueInt64())
	if err != nil {
		logs.AddDebug(policyListAction, "the pre-create same-name listing failed; the abandoned-create reconciliation is disabled", map[string]interface{}{
			"InstanceId": plan.InstanceId.ValueString(),
			"PolicyName": plan.PolicyName.ValueString(),
			"Error":      err.Error(),
		})
		return nil
	}
	ids := make(map[string]struct{})
	for _, raw := range policies {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if policyId := responseString(object["PolicyId"]); policyId != "" {
			ids[policyId] = struct{}{}
		}
	}
	return ids
}
