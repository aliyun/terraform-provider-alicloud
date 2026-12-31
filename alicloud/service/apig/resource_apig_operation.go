package apig

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	sdkerrors "github.com/aliyun/alibaba-cloud-sdk-go/sdk/errors"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/denverdino/aliyungo/common"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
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

const operationTypeName = "alicloud_apig_operation"

const (
	// operationDefaultTimeout is the fallback for every CRUD operation when
	// the user leaves the corresponding timeouts block unset.
	operationDefaultTimeout = 5 * time.Minute
	// operationCreateVisibilityInterval is the delay between re-reads while
	// Create waits for a just-created operation to become readable.
	operationCreateVisibilityInterval = 5 * time.Second
	// operationRecordNotFound is the APIG API error code returned when a
	// Get/Delete targets an operation that no longer exists.
	operationRecordNotFound = "DatabaseError.RecordNotFound"
	// operationTransientErrorCode is the APIG error code whose contract
	// declares the failure transient, so it is treated as a server 5xx in
	// every response shape (including a 2xx body code).
	operationTransientErrorCode = "APIG.ErrorCode.InternalError"
)

var operationHTTPMethods = []string{"GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "PATCH", "TRACE", "CONNECT"}

// operationWriteTracker records the state of CreateHttpApiOperation attempts
// with a mutex because RetryWithPolicy runs each attempt in its own goroutine
// and may abandon an in-flight attempt when the caller budget ends.
type operationWriteTracker struct {
	mu           sync.Mutex
	sent         bool
	inFlight     bool
	lastErr      error
	maybeApplied bool
	definiteErr  error
}

// beginAttempt marks a new attempt in flight and checks the operation context
// under the same lock. When the context is already done the write is never
// issued and sent stays false; otherwise sent is set before the caller can
// release the lock and issue the non-idempotent request, so an abandoned or
// preempted attempt can never be misread as "never sent".
func (t *operationWriteTracker) beginAttempt(opCtx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inFlight = true
	if err := opCtx.Err(); err != nil {
		t.inFlight = false
		t.lastErr = err
		return err
	}
	t.sent = true
	return nil
}

func (t *operationWriteTracker) finish(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.inFlight = false
	t.lastErr = err
	if t.sent && (err == nil || operationCreateOutcomeUnknown(err)) {
		t.maybeApplied = true
	}
	if err != nil && !operationCreateOutcomeUnknown(err) {
		t.definiteErr = err
	}
}

// outcome reports whether any attempt may have applied the non-idempotent
// write. When it certainly did not, it returns the last definite rejection (or
// the caller error when nothing was sent) so Create can report a certain
// failure without persisting an unresolved state.
func (t *operationWriteTracker) outcome() (bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.maybeApplied || (t.inFlight && t.sent) {
		return true, nil
	}
	if t.definiteErr != nil {
		return false, t.definiteErr
	}
	return false, t.lastErr
}

// operationCreateWriteAttempt runs one CreateHttpApiOperation attempt.
func operationCreateWriteAttempt(opCtx context.Context, tracker *operationWriteTracker, post func() (map[string]interface{}, error)) (map[string]interface{}, error) {
	if err := tracker.beginAttempt(opCtx); err != nil {
		return nil, err
	}
	resp, callErr := post()
	if callErr == nil {
		callErr = operationResponseError(resp)
	}
	tracker.finish(callErr)
	return resp, callErr
}

// operationMockAttrTypes declares the element object type of the optional mock
// block. The provider serves SDKv2 and Framework behind one protocol 5 server,
// which cannot express nested attributes, so mock is a plain ListAttribute of
// an object type capped at one element rather than a SingleNestedAttribute.
var operationMockAttrTypes = map[string]attr.Type{
	"enable":           types.BoolType,
	"response_code":    types.Int64Type,
	"response_content": types.StringType,
}

var operationMockObjectType = types.ObjectType{AttrTypes: operationMockAttrTypes}

type operationMockModel struct {
	Enable          types.Bool   `tfsdk:"enable"`
	ResponseCode    types.Int64  `tfsdk:"response_code"`
	ResponseContent types.String `tfsdk:"response_content"`
}

var (
	_ resource.Resource                     = &operationResource{}
	_ resource.ResourceWithImportState      = &operationResource{}
	_ resource.ResourceWithConfigValidators = &operationResource{}
)

func NewOperationResource() resource.Resource {
	return &operationResource{}
}

type operationResource struct {
	fwadapt.ResourceBase
}

type operationResourceModel struct {
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
	Id            types.String   `tfsdk:"id"`
	HttpApiId     types.String   `tfsdk:"http_api_id"`
	OperationId   types.String   `tfsdk:"operation_id"`
	OperationName types.String   `tfsdk:"operation_name"`
	Method        types.String   `tfsdk:"method"`
	Path          types.String   `tfsdk:"path"`
	Description   types.String   `tfsdk:"description"`
	Mock          types.List     `tfsdk:"mock"`
	CreateTime    types.Int64    `tfsdk:"create_time"`
	RegionId      types.String   `tfsdk:"region_id"`
}

func (r *operationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = operationTypeName
}

func (r *operationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an API operation of an APIG HTTP API (HttpApiOperation).",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the operation, in the format `<http_api_id>:<operation_id>`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"http_api_id": schema.StringAttribute{
				Required:    true,
				Description: "The ID of the HTTP API that the operation belongs to. Changing it forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"operation_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the operation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"operation_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the operation.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthAtLeast(1),
				},
			},
			"method": schema.StringAttribute{
				Required:    true,
				Description: "The HTTP method of the operation. Valid values: `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `PATCH`, `TRACE` and `CONNECT`.",
				Validators: []validator.String{
					stringvalidator.OneOf(operationHTTPMethods...),
				},
			},
			"path": schema.StringAttribute{
				Required:    true,
				Description: "The path of the operation.",
				Validators: []validator.String{
					stringvalidator.UTF8LengthBetween(1, 2048),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "The description of the operation.",
				Validators: []validator.String{
					// An empty string is folded to null on read, so an explicitly
					// empty description would fail the apply consistency check.
					// Reject it at plan time and keep null/absent as the only way
					// to express "no description".
					stringvalidator.UTF8LengthAtLeast(1),
					stringvalidator.UTF8LengthAtMost(2000),
				},
			},
			"mock": schema.ListAttribute{
				Optional:    true,
				ElementType: operationMockObjectType,
				Description: "The mock configuration of the operation. It takes effect only when the HTTP API publication scenario is `Mock`; this resource does not manage that scenario. Must contain exactly one element when set, and all of its attributes are required. Removing the `mock` block clears the mock configuration on the server; set `enable = false` in the block to keep the block while disabling mocking.",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 1),
				},
			},
			"create_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation timestamp of the operation, in milliseconds.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the operation.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// ConfigValidators enforces the mock contract at plan time: a bare object type
// cannot express required member fields under protocol 5, so a configured mock
// element must carry every member.
func (r *operationResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{operationMockValidator{}}
}

type operationMockValidator struct{}

func (operationMockValidator) Description(context.Context) string {
	return "Validates that a configured mock element sets enable, response_code and response_content."
}

func (v operationMockValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (operationMockValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config operationResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Mock.IsNull() || config.Mock.IsUnknown() {
		return
	}
	for index, element := range config.Mock.Elements() {
		object, ok := element.(types.Object)
		if !ok || object.IsUnknown() {
			continue
		}
		if object.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("mock").AtListIndex(index),
				"Invalid mock value",
				"mock element must be a non-null object with enable, response_code and response_content.",
			)
			continue
		}
		attributes := object.Attributes()
		for _, field := range []string{"enable", "response_code", "response_content"} {
			value, ok := attributes[field]
			if !ok || value.IsNull() {
				resp.Diagnostics.AddAttributeError(
					path.Root("mock").AtListIndex(index).AtMapKey(field),
					"Invalid mock value",
					fmt.Sprintf("%s is required when the mock block is set.", field),
				)
			}
		}
	}
}

func (r *operationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan operationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operation, err := operationRequestBody(&plan)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", operationTypeName), err.Error())
		return
	}
	httpApiId := plan.HttpApiId.ValueString()

	opTimeout, timeoutDiags := plan.Timeouts.Create(ctx, operationDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	action := fmt.Sprintf("/v1/http-apis/%s/operations", url.PathEscape(httpApiId))
	query := map[string]*string{"RegionId": helper.StringPointer(r.Meta().RegionId)}
	body := map[string]interface{}{"operations": []interface{}{operation}}
	getFetch := func(getAction string, getQuery map[string]*string) (map[string]interface{}, error) {
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", getAction, getQuery, nil, nil)
	}

	writeFallbackState := func(operationId string) bool {
		fallback := operationFallbackState(&plan, httpApiId, operationId, r.Meta().RegionId, plan.Timeouts)
		resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
		return !resp.Diagnostics.HasError()
	}

	var writeTracker operationWriteTracker
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		return operationCreateWriteAttempt(opCtx, &writeTracker, func() (map[string]interface{}, error) {
			return r.Meta().RoaPost("APIG", "2024-03-27", action, query, nil, body, false)
		})
	})
	if err != nil {
		maybeApplied, outcomeErr := writeTracker.outcome()
		if !maybeApplied {
			if outcomeErr == nil {
				outcomeErr = err
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateHttpApiOperation", operationTypeName),
				errs.WrapErrorf(outcomeErr, "Creating %s: calling CreateHttpApiOperation", operationTypeName).Error(),
			)
			return
		}
		// The write outcome is unknown (transport failure, timeout or a 5xx
		// verdict): the operation may or may not have been created. The API
		// exposes no idempotency token and no server-issued token that correlates
		// a listed operation with this call, so the provider never adopts an
		// operation by name. Persist the planned identity as an unresolved state
		// entry so the uncertainty stays visible instead of leaking an untracked
		// orphan, and let the user reconcile it explicitly.
		if !writeFallbackState("") {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateHttpApiOperation", operationTypeName),
			errs.WrapErrorf(err, "Creating %s: calling CreateHttpApiOperation (the outcome is unknown: the request may or may not have been applied; the operation of http api %s was recorded in state from the plan without an operation id, and the provider will not adopt an operation by name; inspect APIG for name %q, method %q and path %q, then run `terraform state rm alicloud_apig_operation.<name>` followed by `terraform import alicloud_apig_operation.<name> %s:<operation_id>` if it exists, or remove the unresolved state entry and retry apply if it does not)", operationTypeName, httpApiId, plan.OperationName.ValueString(), plan.Method.ValueString(), plan.Path.ValueString(), httpApiId).Error(),
		)
		return
	}

	operationId, err := operationCreatedId(response)
	if err != nil {
		// A successful HTTP response carried no usable identity. The response did
		// not prove which operation the server created and no other server-issued
		// correlation exists, so the provider must not claim a listed operation by
		// name. Persist the planned identity as an unresolved state entry instead.
		if !writeFallbackState("") {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the created operation id", operationTypeName),
			errs.WrapErrorf(err, "Creating %s: the create response carried no operation id; the operation of http api %s was recorded in state from the plan without an operation id, and the provider will not adopt an operation by name; inspect APIG for name %q, method %q and path %q, then run `terraform state rm alicloud_apig_operation.<name>` followed by `terraform import alicloud_apig_operation.<name> %s:<operation_id>` if it exists, or remove the unresolved state entry and retry apply if it does not", operationTypeName, httpApiId, plan.OperationName.ValueString(), plan.Method.ValueString(), plan.Path.ValueString(), httpApiId).Error(),
		)
		return
	}

	object, waitErr := operationWaitMatched(opCtx, getFetch, httpApiId, operationId, &plan, time.Until(deadline))
	if waitErr != nil || object == nil {
		// The operation exists and we hold its ID, so its identity must be
		// written to state before returning the read-back error: otherwise the
		// committed operation leaks as an orphan the next apply cannot own. A
		// successful apply still requires a read-back that matches every planned
		// writable field.
		fallback := operationFallbackState(&plan, httpApiId, operationId, r.Meta().RegionId, plan.Timeouts)
		resp.Diagnostics.Append(resp.State.Set(ctx, &fallback)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if waitErr == nil {
			waitErr = fmt.Errorf("operation %s:%s did not become readable", httpApiId, operationId)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading after create", operationTypeName),
			errs.WrapErrorf(waitErr, "Creating %s: reading after create (the created operation %s:%s was recorded in state from the plan; run terraform refresh to reconcile)", operationTypeName, httpApiId, operationId).Error(),
		)
		return
	}

	state, diags := operationState(ctx, object, httpApiId, r.Meta().RegionId, plan.Mock, plan.Timeouts)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *operationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state operationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpApiId, operationId, err := operationParseStateId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", operationTypeName), err.Error())
		return
	}

	opTimeout, timeoutDiags := state.Timeouts.Read(ctx, operationDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if operationId == "" {
		listAction := fmt.Sprintf("/v1/http-apis/%s/operations", url.PathEscape(httpApiId))
		listFetch := func(pageQuery map[string]*string) (map[string]interface{}, error) {
			return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", listAction, pageQuery, nil, nil)
		}
		absent, lookupErr := operationFallbackParentAbsent(opCtx, listFetch, time.Until(deadline))
		if absent {
			resp.State.RemoveResource(ctx)
			return
		}
		if lookupErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: resolving the operation id", operationTypeName),
				fmt.Sprintf("The state entry %q does not carry an operation id and checking its parent HTTP API failed: %v. The unresolved state entry was kept; inspect APIG and resolve it explicitly with `terraform state rm alicloud_apig_operation.<name>` followed by `terraform import alicloud_apig_operation.<name> %s:<operation_id>`.", state.Id.ValueString(), lookupErr, httpApiId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: unresolved operation id", operationTypeName),
			fmt.Sprintf("The state entry %q was recorded after an uncertain create without the operation id. The provider cannot prove which operation (if any) belongs to this resource and will not adopt one by name. Inspect APIG for operation %q (%s %s): if it exists, run `terraform state rm alicloud_apig_operation.<name>` followed by `terraform import alicloud_apig_operation.<name> %s:<operation_id>`; if it does not exist, remove the unresolved state entry. The unresolved state entry was kept.", state.Id.ValueString(), state.OperationName.ValueString(), state.Method.ValueString(), state.Path.ValueString(), httpApiId),
		)
		return
	}

	getFetch := func(getAction string, getQuery map[string]*string) (map[string]interface{}, error) {
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", getAction, getQuery, nil, nil)
	}
	object, err := describeOperation(opCtx, getFetch, httpApiId, operationId, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetHttpApiOperation", operationTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetHttpApiOperation", operationTypeName).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	newState, diags := operationState(ctx, object, httpApiId, r.Meta().RegionId, types.ListNull(operationMockObjectType), state.Timeouts)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *operationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state operationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpApiId, operationId, err := operationParseStateId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", operationTypeName), err.Error())
		return
	}

	operation, err := operationUpdateBody(&plan, &state)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", operationTypeName), err.Error())
		return
	}

	opTimeout, timeoutDiags := plan.Timeouts.Update(ctx, operationDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if operationId == "" {
		listAction := fmt.Sprintf("/v1/http-apis/%s/operations", url.PathEscape(httpApiId))
		listFetch := func(pageQuery map[string]*string) (map[string]interface{}, error) {
			return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", listAction, pageQuery, nil, nil)
		}
		absent, lookupErr := operationFallbackParentAbsent(opCtx, listFetch, time.Until(deadline))
		if absent {
			// Framework rejects an Update that returns no state without an
			// error, so surface an actionable diagnostic and keep the prior
			// state; refresh (Read) is the path that removes an absent
			// resource from state.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the operation no longer exists", operationTypeName),
				fmt.Sprintf("The %s recorded in state (%s) no longer exists in APIG; run `terraform refresh` to remove it from state before planning the update again.", operationTypeName, state.Id.ValueString()),
			)
			return
		}
		if lookupErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: resolving the operation id", operationTypeName),
				fmt.Sprintf("The state entry %q does not carry an operation id and checking its parent HTTP API failed: %v. The unresolved state entry was kept; inspect APIG and resolve it explicitly with `terraform state rm alicloud_apig_operation.<name>` followed by `terraform import alicloud_apig_operation.<name> %s:<operation_id>`.", state.Id.ValueString(), lookupErr, httpApiId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unresolved operation id", operationTypeName),
			fmt.Sprintf("The state entry %q was recorded after an uncertain create without an operation id; the provider cannot prove which operation belongs to it and will not update an operation by name. Inspect APIG and run `terraform state rm alicloud_apig_operation.<name>` followed by `terraform import alicloud_apig_operation.<name> %s:<operation_id>`, or remove the unresolved state entry. The prior state was kept.", state.Id.ValueString(), httpApiId),
		)
		return
	}

	action := fmt.Sprintf("/v1/http-apis/%s/operations/%s", url.PathEscape(httpApiId), url.PathEscape(operationId))
	query := map[string]*string{}
	body := map[string]interface{}{"operation": operation}

	_, err = helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		resp, callErr := r.Meta().RoaPost("APIG", "2024-03-27", action, query, nil, body, false)
		if callErr == nil {
			callErr = operationResponseError(resp)
		}
		return resp, callErr
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling UpdateHttpApiOperation", operationTypeName),
			errs.WrapErrorf(err, "Updating %s: calling UpdateHttpApiOperation", operationTypeName).Error(),
		)
		return
	}

	getFetch := func(getAction string, getQuery map[string]*string) (map[string]interface{}, error) {
		return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", getAction, getQuery, nil, nil)
	}
	object, waitErr := operationWaitMatched(opCtx, getFetch, httpApiId, operationId, &plan, time.Until(deadline))
	if waitErr != nil || object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading after update", operationTypeName),
			errs.WrapErrorf(waitErr, "Updating %s: the updated operation did not read back as planned", operationTypeName).Error(),
		)
		return
	}

	newState, diags := operationState(ctx, object, httpApiId, r.Meta().RegionId, plan.Mock, plan.Timeouts)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *operationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state operationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpApiId, operationId, err := operationParseStateId(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", operationTypeName), err.Error())
		return
	}

	opTimeout, timeoutDiags := state.Timeouts.Delete(ctx, operationDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if operationId == "" {
		listAction := fmt.Sprintf("/v1/http-apis/%s/operations", url.PathEscape(httpApiId))
		listFetch := func(pageQuery map[string]*string) (map[string]interface{}, error) {
			return r.Meta().RoaGetNoRetry("APIG", "2024-03-27", listAction, pageQuery, nil, nil)
		}
		absent, lookupErr := operationFallbackParentAbsent(opCtx, listFetch, time.Until(deadline))
		if absent {
			return
		}
		if lookupErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: resolving the operation id", operationTypeName),
				fmt.Sprintf("The state entry %q does not carry an operation id and checking its parent HTTP API failed: %v. The unresolved state entry was kept and no delete was attempted.", state.Id.ValueString(), lookupErr),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: unresolved operation id", operationTypeName),
			fmt.Sprintf("The state entry %q was recorded after an uncertain create without an operation id. Refusing to delete an operation by name because that could delete an unrelated operation. Inspect APIG for operation %q (%s %s) and delete it explicitly if needed, then remove the unresolved state entry with `terraform state rm alicloud_apig_operation.<name>`.", state.Id.ValueString(), state.OperationName.ValueString(), state.Method.ValueString(), state.Path.ValueString()),
		)
		return
	}

	action := fmt.Sprintf("/v1/http-apis/%s/operations/%s", url.PathEscape(httpApiId), url.PathEscape(operationId))
	query := map[string]*string{}

	_, err = helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		if err := opCtx.Err(); err != nil {
			return nil, err
		}
		resp, callErr := r.Meta().RoaDelete("APIG", "2024-03-27", action, query, nil, nil, false)
		if callErr == nil {
			callErr = operationResponseError(resp)
		}
		return resp, callErr
	})
	if err != nil && !isOperationNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteHttpApiOperation", operationTypeName),
			errs.WrapErrorf(err, "Deleting %s: calling DeleteHttpApiOperation", operationTypeName).Error(),
		)
		return
	}
}

func (r *operationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, _, err := operationParseId(req.ID); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s", operationTypeName), err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// describeOperation calls GetHttpApiOperation and returns the `data` object, or
// nil when the operation no longer exists.
func describeOperation(ctx context.Context, fetch operationGetFetch, httpApiId, operationId string, timeout time.Duration) (map[string]interface{}, error) {
	action := fmt.Sprintf("/v1/http-apis/%s/operations/%s", url.PathEscape(httpApiId), url.PathEscape(operationId))
	query := map[string]*string{}

	response, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		resp, fetchErr := fetch(action, query)
		if fetchErr != nil {
			return resp, fetchErr
		}
		if respErr := operationResponseError(resp); respErr != nil {
			return resp, respErr
		}
		return resp, nil
	})
	if err != nil {
		if isOperationNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	data, ok := response["data"].(map[string]interface{})
	if !ok || data == nil {
		return nil, fmt.Errorf("the GetHttpApiOperation response carried no data object: %v", response)
	}
	if operationRawString(data, "operationId") == "" {
		return nil, fmt.Errorf("the GetHttpApiOperation response carried no operationId: %v", data)
	}
	return data, nil
}

// operationWaitMatched waits until GetHttpApiOperation returns an operation
// that carries the planned writable fields, so a stale or partially applied
// read is never written back as state. Update sends explicit clear values for
// absent description/mock fields, so the read-back is always asserted against
// the plan.
func operationWaitMatched(opCtx context.Context, fetch operationGetFetch, httpApiId, operationId string, plan *operationResourceModel, timeout time.Duration) (map[string]interface{}, error) {
	deadline := time.Now().Add(timeout)
	if d, ok := opCtx.Deadline(); ok {
		deadline = d
	}
	object, err := describeOperation(opCtx, fetch, httpApiId, operationId, time.Until(deadline))
	if err != nil {
		return nil, err
	}
	if object != nil && operationObjectMatchesPlan(object, plan) {
		return object, nil
	}
	stateConf := helper.BuildStateConf([]string{"pending"}, []string{"matched"}, time.Until(deadline), operationCreateVisibilityInterval, func() (interface{}, string, error) {
		if ctxErr := opCtx.Err(); ctxErr != nil {
			return nil, "", ctxErr
		}
		obj, getErr := describeOperation(opCtx, fetch, httpApiId, operationId, time.Until(deadline))
		if getErr != nil {
			return nil, "", getErr
		}
		if obj == nil {
			return nil, "pending", nil
		}
		if operationObjectMatchesPlan(obj, plan) {
			return obj, "matched", nil
		}
		// The operation exists but has not caught up with the plan yet. Return
		// the object (not nil) so the state waiter classifies this as a pending
		// convergence instead of reporting the resource as disappeared.
		return obj, "pending", nil
	})
	// The configured lifecycle timeout is the only upper bound for a
	// temporarily unreadable operation; the SDK's default NotFoundChecks (20)
	// would otherwise fail well before the timeout expires.
	stateConf.NotFoundChecks = 1 << 30
	raw, waitErr := stateConf.WaitForStateContext(opCtx)
	if waitErr != nil {
		return nil, waitErr
	}
	obj, ok := raw.(map[string]interface{})
	if !ok || obj == nil {
		return nil, fmt.Errorf("operation %s:%s did not become readable", httpApiId, operationId)
	}
	return obj, nil
}

// operationObjectMatchesPlan reports whether a GetHttpApiOperation object
// carries every planned writable value (name, method, path, description and
// the mock configuration or its absence). Mock members that are unset or still
// unknown in the plan are skipped rather than asserted, so a partial plan can
// never panic the waiter. Update clears an absent description or mock with an
// explicit request value, so a read-back that still shows the old remote value
// is a pending convergence rather than a match.
func operationObjectMatchesPlan(object map[string]interface{}, plan *operationResourceModel) bool {
	if operationRawString(object, "name") != plan.OperationName.ValueString() {
		return false
	}
	if operationRawString(object, "method") != plan.Method.ValueString() {
		return false
	}
	if operationRawString(object, "path") != plan.Path.ValueString() {
		return false
	}
	if !plan.Description.IsUnknown() {
		plannedDescription := ""
		if !plan.Description.IsNull() {
			plannedDescription = plan.Description.ValueString()
		}
		if operationRawString(object, "description") != plannedDescription {
			return false
		}
	}
	if plan.Mock.IsUnknown() {
		return true
	}
	rawMock := operationMockObject(object["mock"])
	planMock := operationMockFromList(plan.Mock)
	if !planMock.configured {
		if operationListHasUnknown(plan.Mock) {
			return true
		}
		return rawMock == nil
	}
	if rawMock == nil {
		// A configured mock always produces a complete mock in the write
		// request (Create requires known members; Update fills unknown members
		// from the prior state), so the read-back must show a remote mock.
		return false
	}
	if planMock.enable != nil {
		if rawEnable, ok := rawMock["enable"].(bool); !ok || rawEnable != *planMock.enable {
			return false
		}
	}
	if planMock.responseCode != nil {
		if rawCode, ok := operationInt64(rawMock["responseCode"]); !ok || rawCode != *planMock.responseCode {
			return false
		}
	}
	if planMock.responseContent != nil {
		if rawContent, ok := rawMock["responseContent"].(string); !ok || rawContent != *planMock.responseContent {
			return false
		}
	}
	return true
}

// operationMockObject normalizes the mock object a Get response carries. An
// absent or empty object means no mock configuration is stored.
func operationMockObject(value interface{}) map[string]interface{} {
	object, _ := value.(map[string]interface{})
	if len(object) == 0 {
		return nil
	}
	return object
}

// operationCreateOutcomeUnknown reports whether a failed create call may have
// been applied on the server: a transport failure, a timeout, a 5xx/408
// verdict, or a response whose body could not be decoded. Errors raised before
// the request is dispatched — credential lookup, endpoint resolution, client
// construction, proxy configuration — and deterministically rejected calls
// such as a throttling rejection (429) or a conflict (409) are certain failures
// and must not be treated as an unknown outcome that persists an unresolved
// state entry.
func operationCreateOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if stderrors.Is(err, context.DeadlineExceeded) || stderrors.Is(err, context.Canceled) {
		return true
	}
	var clientErr *sdkerrors.ClientError
	if stderrors.As(err, &clientErr) {
		return clientErr.ErrorCode() == sdkerrors.TimeoutErrorCode
	}
	var teaErr *tea.SDKError
	if stderrors.As(err, &teaErr) {
		statusCode := tea.IntValue(teaErr.StatusCode)
		if statusCode >= 500 || statusCode == 408 {
			return true
		}
		code := tea.StringValue(teaErr.Code)
		message := tea.StringValue(teaErr.Message)
		if code == operationTransientErrorCode || strings.Contains(message, "Client.Timeout") || strings.Contains(code, "Timeout") || strings.Contains(message, "SocketTimeout") {
			return true
		}
		if class := helper.ClassifyRetryError(err, nil); class == helper.RetryClassServer5xx || class == helper.RetryClassTransientInfra {
			return true
		}
		return false
	}
	var serverErr *sdkerrors.ServerError
	if stderrors.As(err, &serverErr) {
		statusCode := serverErr.HttpStatus()
		return statusCode >= 500 || statusCode == 408
	}
	var urlErr *url.Error
	if stderrors.As(err, &urlErr) {
		// Only an HTTP exchange that was attempted can have reached the server.
		// A url.Error from url.Parse (Op "parse") is a local proxy/endpoint
		// configuration failure raised before any request is dispatched.
		switch strings.ToLower(urlErr.Op) {
		case "get", "head", "post", "put", "patch", "delete", "options":
			return true
		default:
			return false
		}
	}
	// Transport-level post failure: the request may have reached the server
	// and been applied while the response never came back.
	msg := err.Error()
	if strings.HasPrefix(msg, "Post https://") || strings.HasPrefix(msg, `Post "https://`) {
		return true
	}
	// The response arrived but its body could not be decoded as JSON.
	var syntaxErr *json.SyntaxError
	if stderrors.As(err, &syntaxErr) {
		return true
	}
	var typeErr *json.UnmarshalTypeError
	if stderrors.As(err, &typeErr) {
		return true
	}
	if stderrors.Is(err, io.EOF) || stderrors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	return false
}

// operationGetFetch fetches one GetHttpApiOperation response for the given
// action and query. Keeping it a function type lets unit tests inject
// responses without declaring a method that shadows the real client.
type operationGetFetch func(action string, query map[string]*string) (map[string]interface{}, error)

// operationResponseError validates the business code of a 2xx response body.
// APIG reports failures both as HTTP errors and as a 2xx body carrying a
// non-Ok code; the shared formatError helper treats an empty message as
// success for some legacy products, so this resource checks the code itself
// before trusting any response (including Delete, whose response body has no
// other consumer).
func operationResponseError(response map[string]interface{}) error {
	if response == nil {
		return nil
	}
	code := operationResponseCode(response)
	if code == "" || operationIsSuccessCode(code) {
		return nil
	}
	message := operationRawString(response, "message")
	if message == "" {
		message = operationRawString(response, "Message")
	}
	return &tea.SDKError{
		StatusCode: tea.Int(200),
		Code:       tea.String(code),
		Message:    tea.String(message),
	}
}

// operationResponseCode reads the business code of a response body. The code
// key is lower-case in the ROA envelope and upper-case in legacy envelopes.
func operationResponseCode(response map[string]interface{}) string {
	value, ok := response["code"]
	if !ok {
		value, ok = response["Code"]
	}
	if !ok || value == nil {
		return ""
	}
	if code, ok := value.(string); ok {
		return code
	}
	if code, ok := operationInt64(value); ok {
		return strconv.FormatInt(code, 10)
	}
	return ""
}

// operationIsSuccessCode reports whether a 2xx body code means success,
// matching the success spellings the shared client accepts.
func operationIsSuccessCode(code string) bool {
	switch strings.ToLower(code) {
	case "ok", "success", "200", "0":
		return true
	}
	return false
}

// isOperationNotFound classifies an API error as "the operation no longer
// exists". Only the contract-declared absence (DatabaseError.RecordNotFound,
// sometimes with an Error. prefix) and a plain HTTP 404 qualify; a non-404
// error whose message merely mentions NotFound must surface as a real error
// instead of dropping a live resource from state or masking a protected
// delete.
func isOperationNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errs.IsExpectedErrors(err, []string{operationRecordNotFound, "Error." + operationRecordNotFound}) {
		return true
	}
	return operationHTTPStatus(err) == 404
}

// operationHTTPStatus extracts the HTTP status from the concrete SDK error
// types the provider returns, unwrapping the provider's ComplexError first.
func operationHTTPStatus(err error) int {
	err = operationErrorChain(err)
	if err == nil {
		return 0
	}
	var teaErr *tea.SDKError
	if stderrors.As(err, &teaErr) {
		return tea.IntValue(teaErr.StatusCode)
	}
	var serverErr *sdkerrors.ServerError
	if stderrors.As(err, &serverErr) {
		return serverErr.HttpStatus()
	}
	var commonErr *common.Error
	if stderrors.As(err, &commonErr) {
		return commonErr.StatusCode
	}
	var statusCoder interface{ HTTPStatusCode() int }
	if stderrors.As(err, &statusCoder) {
		return statusCoder.HTTPStatusCode()
	}
	return 0
}

func operationErrorChain(err error) error {
	for {
		complexErr, ok := err.(*errs.ComplexError)
		if !ok || complexErr.Cause == nil {
			return err
		}
		err = complexErr.Cause
	}
}

// operationCreatedId extracts the operationId of the single created operation
// from a CreateHttpApiOperation response (`$.data.operations[*]`).
func operationCreatedId(response map[string]interface{}) (string, error) {
	data, _ := response["data"].(map[string]interface{})
	if data == nil {
		return "", fmt.Errorf("the CreateHttpApiOperation response carried no data object: %v", response)
	}
	operations, _ := data["operations"].([]interface{})
	if len(operations) == 0 {
		return "", fmt.Errorf("the CreateHttpApiOperation response carried no operations: %v", data)
	}
	first, _ := operations[0].(map[string]interface{})
	if id := operationRawString(first, "operationId"); id != "" {
		return id, nil
	}
	return "", fmt.Errorf("the CreateHttpApiOperation response carried no operationId: %v", first)
}

// operationRequestBody builds the create payload. The create API wraps a single
// operation in an `operations` array. Required fields that are still unknown or
// empty cannot form a valid request, and a configured mock block whose members
// are still unknown at apply time cannot be sent as a partial object (the
// server replaces the whole mock) and has no prior state to fill them, so both
// fail with an actionable error before any write is dispatched.
func operationRequestBody(plan *operationResourceModel) (map[string]interface{}, error) {
	for _, required := range []struct {
		name  string
		value types.String
	}{
		{"http_api_id", plan.HttpApiId},
		{"operation_name", plan.OperationName},
		{"method", plan.Method},
		{"path", plan.Path},
	} {
		if required.value.IsUnknown() {
			return nil, fmt.Errorf("%s must be known at apply time; ensure the value does not depend on an unresolved reference", required.name)
		}
		if required.value.IsNull() || required.value.ValueString() == "" {
			return nil, fmt.Errorf("%s is required", required.name)
		}
	}
	operation := map[string]interface{}{
		"name":   plan.OperationName.ValueString(),
		"method": plan.Method.ValueString(),
		"path":   plan.Path.ValueString(),
	}
	if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
		operation["description"] = plan.Description.ValueString()
	}
	if plan.Mock.IsUnknown() {
		return nil, fmt.Errorf("mock values are not fully known at apply time; set enable, response_code and response_content to known values")
	}
	planMock := operationMockFromList(plan.Mock)
	if planMock.configured {
		body := planMock.requestBody()
		if len(body) != 3 {
			return nil, fmt.Errorf("mock values are not fully known at apply time; set enable, response_code and response_content to known values")
		}
		operation["mock"] = body
	} else if operationListHasUnknown(plan.Mock) {
		return nil, fmt.Errorf("mock values are not fully known at apply time; set enable, response_code and response_content to known values")
	}
	return operation, nil
}

// operationUpdateBody builds the update payload (a single `operation` object,
// not an array). A null description or an absent mock block is sent as an
// explicit clear so a remote value that drifted out of band cannot survive an
// update and the read-back waiter can assert the planned empty value; a value
// still unknown at apply time is omitted so the server keeps the stored value.
// Removing the mock block sends an explicit null mock so the request carries a
// clear signal instead of relying on an omitted key; the server rejects an
// empty mock object because mock.responseCode has no valid zero value.
func operationUpdateBody(plan, state *operationResourceModel) (map[string]interface{}, error) {
	operation := map[string]interface{}{
		"name":   plan.OperationName.ValueString(),
		"method": plan.Method.ValueString(),
		"path":   plan.Path.ValueString(),
	}
	switch {
	case plan.Description.IsUnknown():
		// Undecided at apply time: omit the field so the server keeps the
		// stored value instead of treating unknown as a removal.
	case !plan.Description.IsNull() && plan.Description.ValueString() != "":
		operation["description"] = plan.Description.ValueString()
	default:
		operation["description"] = ""
	}
	if !plan.Mock.IsUnknown() {
		planMock := operationMockFromList(plan.Mock)
		switch {
		case planMock.configured:
			// Fill members still unknown at apply from the prior state so the
			// full replacement request keeps those remote members unchanged.
			body := planMock.mergedBody(state.Mock)
			if len(body) != 3 {
				return nil, fmt.Errorf("mock values are not fully known at apply time and no prior mock state exists to preserve them; set enable, response_code and response_content to known values")
			}
			operation["mock"] = body
		case operationListHasUnknown(plan.Mock):
			// The whole mock element is still unknown at apply time: omit the
			// field so the server keeps the stored configuration instead of
			// clearing it.
		default:
			operation["mock"] = nil
		}
	}
	return operation, nil
}

// operationMockPlan carries the mock members that are known in the planned
// mock element. configured reports whether a mock element is present at all,
// even when one or more of its members are still unset or unknown.
type operationMockPlan struct {
	configured      bool
	enable          *bool
	responseCode    *int64
	responseContent *string
}

// requestBody renders the known mock members in the API's camelCase form.
func (p operationMockPlan) requestBody() map[string]interface{} {
	mock := map[string]interface{}{}
	if p.enable != nil {
		mock["enable"] = *p.enable
	}
	if p.responseCode != nil {
		mock["responseCode"] = *p.responseCode
	}
	if p.responseContent != nil {
		mock["responseContent"] = *p.responseContent
	}
	return mock
}

// mergedBody renders a complete mock body, taking members unknown in the plan
// from the prior state so an update never clears stored members by omission.
func (p operationMockPlan) mergedBody(prior types.List) map[string]interface{} {
	priorMock := operationMockFromList(prior)
	enable := p.enable
	if enable == nil {
		enable = priorMock.enable
	}
	responseCode := p.responseCode
	if responseCode == nil {
		responseCode = priorMock.responseCode
	}
	responseContent := p.responseContent
	if responseContent == nil {
		responseContent = priorMock.responseContent
	}
	mock := map[string]interface{}{}
	if enable != nil {
		mock["enable"] = *enable
	}
	if responseCode != nil {
		mock["responseCode"] = *responseCode
	}
	if responseContent != nil {
		mock["responseContent"] = *responseContent
	}
	return mock
}

// operationMockFromList converts the configured mock list into the planned
// mock members. Members that are null or unknown are left unset instead of
// being dropped into a value map that later assertions could panic on.
func operationMockFromList(list types.List) operationMockPlan {
	if list.IsNull() || list.IsUnknown() {
		return operationMockPlan{}
	}
	elements := list.Elements()
	if len(elements) == 0 {
		return operationMockPlan{}
	}
	object, ok := elements[0].(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return operationMockPlan{}
	}
	plan := operationMockPlan{configured: true}
	attributes := object.Attributes()
	if v, ok := attributes["enable"].(types.Bool); ok && !v.IsNull() && !v.IsUnknown() {
		value := v.ValueBool()
		plan.enable = &value
	}
	if v, ok := attributes["response_code"].(types.Int64); ok && !v.IsNull() && !v.IsUnknown() {
		value := v.ValueInt64()
		plan.responseCode = &value
	}
	if v, ok := attributes["response_content"].(types.String); ok && !v.IsNull() && !v.IsUnknown() {
		value := v.ValueString()
		plan.responseContent = &value
	}
	return plan
}

// operationState maps a GetHttpApiOperation `data` object onto the resource
// model. Whenever the response is missing a field, Read has already passed a
// null prior so remote drift stays visible; Create and Update pass the planned
// values so an eventual-consistency omission does not churn the plan.
func operationState(ctx context.Context, object map[string]interface{}, httpApiId, regionId string, priorMock types.List, opTimeouts timeouts.Value) (operationResourceModel, diag.Diagnostics) {
	operationId := operationRawString(object, "operationId")
	mockList, diags := operationMockToList(ctx, object["mock"], priorMock)
	return operationResourceModel{
		Timeouts:      opTimeouts,
		Id:            types.StringValue(httpApiId + ":" + operationId),
		HttpApiId:     operationString(httpApiId),
		OperationId:   operationString(operationId),
		OperationName: operationString(operationRawString(object, "name")),
		Method:        operationString(operationRawString(object, "method")),
		Path:          operationString(operationRawString(object, "path")),
		Description:   operationString(operationRawString(object, "description")),
		Mock:          mockList,
		CreateTime:    operationInt64OrNull(object["createTimestamp"]),
		RegionId:      operationString(regionId),
	}, diags
}

// operationMockToList converts the Get `mock` object into the model list. An
// absent mock keeps a known, fully known prior; otherwise the element is built
// from the response with any missing member left null.
func operationMockToList(ctx context.Context, raw interface{}, prior types.List) (types.List, diag.Diagnostics) {
	object := operationMockObject(raw)
	if object == nil {
		if !prior.IsNull() && !prior.IsUnknown() && !operationListHasUnknown(prior) {
			return prior, nil
		}
		return types.ListNull(operationMockObjectType), nil
	}
	model := operationMockModel{
		Enable:          types.BoolNull(),
		ResponseCode:    types.Int64Null(),
		ResponseContent: types.StringNull(),
	}
	if v, ok := object["enable"].(bool); ok {
		model.Enable = types.BoolValue(v)
	}
	if v, ok := operationInt64(object["responseCode"]); ok {
		model.ResponseCode = types.Int64Value(v)
	}
	if v, ok := object["responseContent"].(string); ok {
		model.ResponseContent = types.StringValue(v)
	}
	objectValue, diags := types.ObjectValueFrom(ctx, operationMockAttrTypes, model)
	if diags.HasError() {
		return types.ListNull(operationMockObjectType), diags
	}
	listValue, listDiags := types.ListValue(operationMockObjectType, []attr.Value{objectValue})
	diags.Append(listDiags...)
	return listValue, diags
}

// operationFallbackParentAbsent reports whether the parent HTTP API of an
// unresolved fallback state is authoritatively absent. It issues one logical
// ListHttpApiOperations read within the caller's operation deadline; only the
// contract-declared absence (RecordNotFound / HTTP 404) proves the parent is
// gone, which also means every operation under it is gone. A successful list —
// empty or not — only proves the parent exists: it cannot prove which
// operation, if any, belongs to the fallback state, so callers keep the
// unresolved entry and ask for explicit reconciliation instead of adopting an
// operation by name.
func operationFallbackParentAbsent(ctx context.Context, fetch operationListFetch, timeout time.Duration) (bool, error) {
	if timeout <= 0 {
		return false, context.DeadlineExceeded
	}
	query := map[string]*string{
		"pageNumber": helper.StringPointer("1"),
		"pageSize":   helper.StringPointer("1"),
	}
	_, err := helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		resp, fetchErr := fetch(query)
		if fetchErr != nil {
			return resp, fetchErr
		}
		if respErr := operationResponseError(resp); respErr != nil {
			return resp, respErr
		}
		return resp, nil
	})
	if err != nil {
		if isOperationNotFound(err) {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// operationFallbackState builds a plan-derived state for a resource whose
// create outcome is unknown or whose read-back failed, so it stays tracked
// instead of orphaned. An empty operationId records an uncertain create before
// its id is known; Read/Update/Delete never adopt an operation by name, they
// only converge when the parent http api is authoritatively absent and
// otherwise keep the unresolved entry for explicit reconciliation. create_time
// is a server-side value, so it stays null until a Get response provides it.
// Values that were unknown in the plan and omitted from the create request are
// normalized to null so every persisted attribute is known.
func operationFallbackState(plan *operationResourceModel, httpApiId, operationId, regionId string, opTimeouts timeouts.Value) operationResourceModel {
	description := plan.Description
	if description.IsUnknown() {
		description = types.StringNull()
	}
	mock := plan.Mock
	if mock.IsNull() || mock.IsUnknown() || operationListHasUnknown(mock) {
		mock = types.ListNull(operationMockObjectType)
	}
	return operationResourceModel{
		Timeouts:      opTimeouts,
		Id:            types.StringValue(httpApiId + ":" + operationId),
		HttpApiId:     types.StringValue(httpApiId),
		OperationId:   operationString(operationId),
		OperationName: plan.OperationName,
		Method:        plan.Method,
		Path:          plan.Path,
		Description:   description,
		Mock:          mock,
		CreateTime:    types.Int64Null(),
		RegionId:      types.StringValue(regionId),
	}
}

// operationListHasUnknown reports whether a mock list carries an unresolved
// (unknown at plan) value. Such a prior must not be written back to state.
func operationListHasUnknown(list types.List) bool {
	for _, element := range list.Elements() {
		if element.IsUnknown() {
			return true
		}
		if object, ok := element.(types.Object); ok {
			for _, value := range object.Attributes() {
				if value.IsUnknown() {
					return true
				}
			}
		}
	}
	return false
}

// operationParseStateId splits the state resource ID. An unresolved fallback
// state recorded after an uncertain create carries an empty operation id
// (`<http_api_id>:`); Read/Update/Delete keep it unresolved (never adopting an
// operation by name) and only converge when the parent http api is
// authoritatively absent.
func operationParseStateId(id string) (string, string, error) {
	parts := strings.Split(id, ":")
	if len(parts) != 2 || parts[0] == "" {
		return "", "", fmt.Errorf("unexpected %s ID %q, expected `<http_api_id>:<operation_id>`", operationTypeName, id)
	}
	return parts[0], parts[1], nil
}

// operationParseId splits the composite resource ID `<http_api_id>:<operation_id>`
// used by import and requires both parts.
func operationParseId(id string) (string, string, error) {
	httpApiId, operationId, err := operationParseStateId(id)
	if err != nil {
		return "", "", err
	}
	if operationId == "" {
		return "", "", fmt.Errorf("unexpected %s ID %q, expected `<http_api_id>:<operation_id>`", operationTypeName, id)
	}
	return httpApiId, operationId, nil
}

func operationRawString(object map[string]interface{}, key string) string {
	if v, ok := object[key].(string); ok {
		return v
	}
	return ""
}

func operationString(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

func operationInt64OrNull(value interface{}) types.Int64 {
	if v, ok := operationInt64(value); ok {
		return types.Int64Value(v)
	}
	return types.Int64Null()
}

// operationInt64 normalizes the numeric forms a JSON decode can yield for an
// int64 field.
func operationInt64(value interface{}) (int64, bool) {
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case int:
		return int64(v), true
	case int32:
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
