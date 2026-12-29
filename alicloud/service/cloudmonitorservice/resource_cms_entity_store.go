package cloudmonitorservice

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	stderrors "errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	entityStoreTypeName   = "alicloud_cms_entity_store"
	entityStoreProduct    = "Cms"
	entityStoreAPIVersion = "2024-03-30"
	entityStoreTimeout    = 5 * time.Minute
	// entityStoreSettleGrace bounds how long Create waits for an attempt that was
	// still in flight when the operation context ended to record how it ended.
	// The attempt is bound to the operation context, so it aborts promptly; the
	// grace only covers the gap between the retry loop giving up and the
	// abandoned attempt settling.
	entityStoreSettleGrace = 2 * time.Second
	// entityStoreReadBackUnconfirmedKey marks a created entity store whose
	// visibility was never confirmed by GetEntityStore. While the marker is set
	// an absence read (EntityStoreNotExist or WorkspaceNotExist) cannot prove
	// whether the store was deleted or never became visible, so Read keeps the
	// identity with a warning instead of dropping a possibly created store. The
	// marker value is the remaining number of such unconfirmed refreshes: Create
	// has already polled the read-back for up to entityStoreReadBackTimeout, so
	// the bounded allowance covers propagation beyond that window, and once it is
	// exhausted the absence answer wins and Read removes the state so the next
	// plan recreates the resource instead of leaving a phantom identity. Both
	// paths apply the same tolerance, so a WorkspaceNotExist observed during the
	// Create read-back does not contradict the following Read. The marker is
	// cleared by the first successful read, and Delete treats an absent entity
	// store as already deleted.
	entityStoreReadBackUnconfirmedKey = "create_readback_unconfirmed"
	// entityStoreUnconfirmedRefreshAllowance is the number of unconfirmed
	// refreshes a created identity survives before Read treats an absence answer
	// as proof that the store does not exist.
	entityStoreUnconfirmedRefreshAllowance = 2
)

var (
	_ resource.Resource                = (*entityStoreResource)(nil)
	_ resource.ResourceWithImportState = (*entityStoreResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*entityStoreResource)(nil)
)

func NewEntityStoreResource() resource.Resource {
	return &entityStoreResource{}
}

type entityStoreResource struct {
	fwadapt.ResourceBase
}

type entityStoreResourceModel struct {
	Id            types.String   `tfsdk:"id"`
	WorkspaceName types.String   `tfsdk:"workspace_name"`
	RegionId      types.String   `tfsdk:"region_id"`
	DryRun        types.Bool     `tfsdk:"dry_run"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

func (r *entityStoreResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = entityStoreTypeName
}

func (r *entityStoreResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a CMS 2.0 entity store resource.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the entity store. Same as `workspace_name`.",
			},
			"workspace_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the CMS workspace the entity store belongs to. The entity store is a singleton of its workspace and the value is immutable after creation, so changing it replaces the resource.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The region ID of the entity store, as reported by the API.",
			},
			"dry_run": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to only pre-check the initial create request. When true, CreateEntityStore performs validation without creating the entity store and returns DryRunOperation, so Terraform does not persist the resource. Applying true to an existing managed entity store returns an error without changing or deleting it. When false or omitted, the entity store is created normally.",
			},
		},
	}
}

func (r *entityStoreResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	var plan entityStoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.DryRun.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("dry_run"),
			"dry_run must be known before updating or replacing an existing entity store",
			"A value that is unknown during planning may resolve to true during apply. The plan is rejected before any replacement can delete the existing entity store; use a value known during planning or apply its dependencies first.",
		)
		return
	}
	if !plan.DryRun.ValueBool() {
		return
	}
	resp.Diagnostics.AddAttributeError(
		path.Root("dry_run"),
		"dry_run = true is only valid for an initial create",
		"A dry-run precheck cannot update or replace an existing managed entity store. The plan is rejected before the existing entity store is changed or deleted.",
	)
}

func (r *entityStoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan entityStoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, entityStoreTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceName := plan.WorkspaceName.ValueString()
	action := entityStoreAction(workspaceName)
	service := CmsServiceV2{client: r.Meta()}
	var query map[string]*string
	if !plan.DryRun.IsNull() {
		query = map[string]*string{"dryRun": tea.String(strconv.FormatBool(plan.DryRun.ValueBool()))}
	}

	// One lifecycle budget governs the whole create: the write and the bounded
	// read-back share the deadline derived here, and the operation context is
	// propagated into the transport so cancelling the operation aborts a request
	// already on the wire.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// CreateEntityStore has no idempotency token, so the conservative
	// NonIdempotentWritePolicy governs retries: only the structured
	// pre-execution FrequencyLimit rejection is retried, while transport and 5xx
	// errors fail instead of risking a duplicate request. The policy owns the
	// only retry loop and every attempt runs inside the operation context.
	//
	// Every started attempt is counted, and each attempt records its own result
	// when it settles. When the retry loop gives up at the operation deadline
	// while an attempt is still in flight, that attempt settles on its own and
	// may have succeeded or been rejected definitively; the tracked result lets
	// Create reach that verdict instead of mistaking a late success for a
	// definitive failure (an orphan) or a late rejection for an unknown outcome.
	var createMu sync.Mutex
	var createAttempts, createSettled int
	var createInFlightDone chan struct{}
	var createLastErr error
	var createLastResponse map[string]interface{}
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline),
		helper.NonIdempotentWritePolicy().WithExtraRetryable(cmsEntityStoreRateLimited),
		func() (map[string]interface{}, error) {
			if err := opCtx.Err(); err != nil {
				return nil, err
			}
			createMu.Lock()
			createAttempts++
			done := make(chan struct{})
			createInFlightDone = done
			createMu.Unlock()
			attemptResponse, callErr := service.roaEntityStore(opCtx, http.MethodPost, action, query, map[string]interface{}{})
			createMu.Lock()
			createSettled++
			createLastErr = callErr
			createLastResponse = attemptResponse
			createInFlightDone = nil
			close(done)
			createMu.Unlock()
			return attemptResponse, callErr
		})
	if err != nil {
		createMu.Lock()
		inFlight := createInFlightDone
		createMu.Unlock()
		if inFlight != nil {
			// RetryWithPolicy stops waiting at the operation deadline without
			// settling the attempt already on the wire. The context-bound
			// request aborts promptly, so give it a short grace to record how
			// it ended before classifying the create.
			timer := time.NewTimer(entityStoreSettleGrace)
			select {
			case <-inFlight:
			case <-timer.C:
			}
			timer.Stop()
		}
		createMu.Lock()
		attempts, settled := createAttempts, createSettled
		lastErr, lastResponse := createLastErr, createLastResponse
		createMu.Unlock()

		// The last attempt may still be in flight (aborted by the operation
		// context), or it may have failed with an unknown outcome. A throttled
		// rejection, a definitive 4xx answer, an unfollowed redirect, a failure
		// before the request was sent or an operation that ended before any
		// attempt started proves the write was not applied, so it is not
		// reported as unknown.
		unknown := false
		switch {
		case attempts == 0:
			// The operation ended before any request was sent.
		case settled < attempts:
			// The last attempt is still in flight after the grace: the service
			// may still apply it.
			unknown = true
		case lastErr == nil && lastResponse != nil:
			// The attempt settled successfully just after the retry loop gave up
			// waiting on the operation deadline. The write was applied, so it
			// continues to the bounded read-back like any successful create.
			err = nil
			response = lastResponse
		default:
			unknown = cmsEntityStoreWriteOutcomeUnknown(lastErr)
		}
		if err != nil {
			logs.AddDebug(action, response, nil)
			if unknown && !plan.DryRun.ValueBool() {
				// The workspace name is the deterministic identity of the singleton, and
				// an unknown write outcome may still have created the entity store. Keep
				// the identity with the unconfirmed read-back marker so a refresh can
				// reconcile it instead of leaving an orphan that can only be imported.
				plan.Id = types.StringValue(workspaceName)
				plan.RegionId = types.StringNull()
				resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, entityStoreReadBackUnconfirmedKey, []byte(strconv.Itoa(entityStoreUnconfirmedRefreshAllowance)))...)
				resp.Diagnostics.AddError(
					fmt.Sprintf("Creating %s: calling CreateEntityStore", entityStoreTypeName),
					errs.WrapErrorf(err, errs.DefaultErrorMsg, entityStoreTypeName, action, errs.AlibabaCloudSdkGoERROR).Error()+
						fmt.Sprintf(" The server-side result of the write is unknown. Check workspace %q for an existing entity store before retrying: a request whose response was lost may already have created it; the identity is retained with the read-back unconfirmed.", workspaceName),
				)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling CreateEntityStore", entityStoreTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, entityStoreTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}
	logs.AddDebug(action, response, nil)
	if plan.DryRun.ValueBool() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: dry-run precheck returned an unexpected success", entityStoreTypeName),
			"CreateEntityStore returned a successful response without DryRunOperation. The response is not treated as proof of a created entity store, and no identity or read-back state is persisted.",
		)
		return
	}
	readBackTimeout := time.Until(deadline)
	if readBackTimeout > entityStoreReadBackTimeout {
		readBackTimeout = entityStoreReadBackTimeout
	}
	var object map[string]interface{}
	if readBackTimeout > 0 {
		object, err = service.WaitForCmsEntityStore(opCtx, workspaceName, readBackTimeout)
	} else {
		object, err = nil, context.DeadlineExceeded
	}
	if err != nil || object == nil {
		// Keep the created identity in state so the entity store stays trackable
		// even when the read-back is inconclusive; Terraform would otherwise
		// replace the identity on the next plan. The computed region settles to
		// null so the persisted model carries no unknown values. The private
		// marker records that visibility was never confirmed, so a later read
		// cannot treat a NotFound signal as proof of deletion.
		plan.Id = types.StringValue(workspaceName)
		plan.RegionId = types.StringNull()
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, entityStoreReadBackUnconfirmedKey, []byte(strconv.Itoa(entityStoreUnconfirmedRefreshAllowance)))...)
		if err != nil && !cmsEntityStoreReadBackInconclusive(ctx, err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s after create: calling GetEntityStore", entityStoreTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceName, action, errs.AlibabaCloudSdkGoERROR).Error(),
			)
		} else {
			// A store that is still not visible after the bounded wait (absent,
			// the read-back budget expired, or a read was still in flight at the
			// deadline) is kept without tainting the resource. The read-back does
			// not prove the write failed, so an unconfirmed visibility is a warning
			// that keeps the identity instead of a Create error. The private marker
			// makes the next refresh report the unconfirmed visibility instead of
			// treating absence as proof of deletion and scheduling a duplicate
			// create; this applies to WorkspaceNotExist as well so Create and Read
			// classify the same absence answer consistently.
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Creating %s: entity store of workspace %s is not visible in GetEntityStore yet", entityStoreTypeName, workspaceName),
				"CreateEntityStore succeeded but the entity store cannot be confirmed by GetEntityStore yet. Run terraform refresh to re-read it.",
			)
		}
		return
	}

	model := entityStoreStateFromObject(workspaceName, object, plan.Timeouts, plan.DryRun)
	if reported, ok := entityStoreReportedNameMismatch(object, workspaceName); ok {
		resp.Diagnostics.AddWarning(
			"GetEntityStore reports a different workspace name",
			fmt.Sprintf("GetEntityStore reports workspace name %q for the requested workspace %q. The configured name is kept as the resource identity.", reported, workspaceName),
		)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *entityStoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state entityStoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An imported resource only carries the id, which is the workspace name.
	workspaceName := state.WorkspaceName.ValueString()
	if workspaceName == "" {
		workspaceName = state.Id.ValueString()
	}
	if workspaceName == "" {
		return
	}

	service := CmsServiceV2{client: r.Meta()}
	opCtx, cancel := context.WithTimeout(ctx, entityStoreTimeout)
	defer cancel()
	object, err := service.DescribeCmsEntityStore(opCtx, workspaceName)
	if err != nil && !cmsEntityStoreNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetEntityStore", entityStoreTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceName, entityStoreAction(workspaceName), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if err != nil || object == nil {
		unconfirmed, privateDiagnostics := req.Private.GetKey(ctx, entityStoreReadBackUnconfirmedKey)
		resp.Diagnostics.Append(privateDiagnostics...)
		if resp.Diagnostics.HasError() {
			return
		}
		if len(unconfirmed) > 0 {
			// CreateEntityStore may have succeeded but GetEntityStore has never
			// confirmed the entity store. While the bounded tolerance lasts, an
			// absence answer (EntityStoreNotExist or WorkspaceNotExist) does not
			// prove that the store was deleted instead of never becoming visible,
			// so the created identity is kept instead of planning a duplicate
			// create of the workspace singleton. Create applies the same tolerance
			// to the read-back, so both paths classify the absence answer
			// consistently. The unconfirmed visibility is surfaced as a warning,
			// not an error: an error here would abort every refresh and block plan
			// and destroy. Once the allowance is exhausted the absence answer wins
			// and falls through to RemoveResource so the next plan recreates the
			// store instead of keeping a phantom identity.
			if remaining := entityStoreUnconfirmedRefreshesLeft(unconfirmed); remaining > 0 {
				resp.Diagnostics.Append(resp.Private.SetKey(ctx, entityStoreReadBackUnconfirmedKey, []byte(strconv.Itoa(remaining-1)))...)
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Reading %s: entity store of workspace %s is not visible", entityStoreTypeName, workspaceName),
					"CreateEntityStore may have created the entity store, but it is still not visible in GetEntityStore and its visibility has never been confirmed. The created identity is kept so the resource is not replaced by a duplicate create; run terraform refresh again later. If it remains invisible, a later refresh drops the state so the next plan can recreate it; Delete also treats an absent entity store as already deleted.",
				)
				return
			}
		}
		resp.State.RemoveResource(ctx)
		return
	}

	model := entityStoreStateFromObject(workspaceName, object, state.Timeouts, state.DryRun)
	if reported, ok := entityStoreReportedNameMismatch(object, workspaceName); ok {
		resp.Diagnostics.AddWarning(
			"GetEntityStore reports a different workspace name",
			fmt.Sprintf("GetEntityStore reports workspace name %q for the requested workspace %q. The configured name is kept as the resource identity.", reported, workspaceName),
		)
	}
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, entityStoreReadBackUnconfirmedKey, nil)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Update handles local-only timeout and dry-run setting changes and re-reads
// the singleton so the applied state contains known remote values.
func (r *entityStoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state entityStoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.DryRun.ValueBool() && !plan.DryRun.Equal(state.DryRun) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: dry_run = true is only valid for an initial create", entityStoreTypeName),
			"A dry-run precheck cannot be applied to an existing managed entity store. The existing entity store has not been changed or deleted.",
		)
		return
	}

	workspaceName := plan.WorkspaceName.ValueString()
	if workspaceName == "" {
		workspaceName = state.Id.ValueString()
	}
	if workspaceName == "" {
		return
	}

	service := CmsServiceV2{client: r.Meta()}
	opCtx, cancel := context.WithTimeout(ctx, entityStoreTimeout)
	defer cancel()
	object, err := service.DescribeCmsEntityStore(opCtx, workspaceName)
	if err != nil {
		if cmsEntityStoreNotFound(err) {
			unconfirmed, privateDiagnostics := req.Private.GetKey(ctx, entityStoreReadBackUnconfirmedKey)
			resp.Diagnostics.Append(privateDiagnostics...)
			if resp.Diagnostics.HasError() {
				return
			}
			if entityStoreUnconfirmedRefreshesLeft(unconfirmed) > 0 {
				// The refresh in this apply may already have consumed one unit of the
				// allowance. Update preserves that current marker instead of consuming
				// the same absence answer twice, while persisting the local-only change.
				state.Id = types.StringValue(workspaceName)
				state.WorkspaceName = types.StringValue(workspaceName)
				state.DryRun = plan.DryRun
				state.Timeouts = plan.Timeouts
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Updating %s: entity store visibility is still unconfirmed", entityStoreTypeName),
					fmt.Sprintf("GetEntityStore still reports the entity store of workspace %q as absent. The deterministic identity and the current unconfirmed allowance are retained while the timeout configuration is saved.", workspaceName),
				)
				resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
				return
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the entity store no longer exists", entityStoreTypeName),
				fmt.Sprintf("The entity store of workspace %q disappeared before the local-only update. Run terraform refresh to re-read it; the next plan proposes a replacement.", workspaceName),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling GetEntityStore", entityStoreTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, workspaceName, entityStoreAction(workspaceName), errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	model := entityStoreStateFromObject(workspaceName, object, plan.Timeouts, plan.DryRun)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, entityStoreReadBackUnconfirmedKey, nil)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *entityStoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state entityStoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, entityStoreTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceName := state.WorkspaceName.ValueString()
	if workspaceName == "" {
		workspaceName = state.Id.ValueString()
	}
	if workspaceName == "" {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	service := CmsServiceV2{client: r.Meta()}
	if err := service.DeleteCmsEntityStore(opCtx, workspaceName, time.Until(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteEntityStore", entityStoreTypeName),
			err.Error(),
		)
	}
}

func (r *entityStoreResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// entityStoreAction is the ROA path of the EntityStore singleton of a
// workspace.
func entityStoreAction(workspaceName string) string {
	return fmt.Sprintf("/workspace/%s/entitystore", url.PathEscape(workspaceName))
}

// entityStoreStateFromObject maps a GetEntityStore response into the resource
// model. The requested workspace name is authoritative for both the Terraform
// ID and workspace_name: the response echoes it, and adopting a differing echo
// would break the documented id == workspace_name invariant and could make the
// applied value differ from the planned one.
func entityStoreStateFromObject(workspaceName string, object map[string]interface{}, configuredTimeouts timeouts.Value, configuredDryRun types.Bool) entityStoreResourceModel {
	model := entityStoreResourceModel{
		Id:            types.StringValue(workspaceName),
		WorkspaceName: types.StringValue(workspaceName),
		RegionId:      types.StringNull(),
		DryRun:        configuredDryRun,
		Timeouts:      configuredTimeouts,
	}
	if regionId, ok := object["regionId"].(string); ok && regionId != "" {
		model.RegionId = types.StringValue(regionId)
	}
	return model
}

// entityStoreReportedNameMismatch returns the workspace name echoed by the
// response when it differs from the requested one. The configured name stays
// authoritative for both id and workspace_name so the documented invariant and
// the planned value hold; a differing echo is reported by the caller instead of
// being written to state.
func entityStoreReportedNameMismatch(object map[string]interface{}, requested string) (string, bool) {
	reported, ok := object["workspaceName"].(string)
	if !ok || reported == "" || reported == requested {
		return "", false
	}
	return reported, true
}

// entityStoreUnconfirmedRefreshesLeft returns how many unconfirmed refreshes
// the marker still allows. A non-numeric marker (the legacy "true" value) or a
// missing value means no allowance remains, so the next absence read removes
// the state.
func entityStoreUnconfirmedRefreshesLeft(marker []byte) int {
	remaining, err := strconv.Atoi(strings.TrimSpace(string(marker)))
	if err != nil || remaining < 0 {
		return 0
	}
	return remaining
}

// cmsEntityStoreNotFound reports whether err is the provider NotFound produced
// by DescribeCmsEntityStore/WaitForCmsEntityStore for the two contract-level
// absence codes. The service already makes that classification; using
// errs.IsProviderNotFound identifies the provider NotFound wrapper without
// matching unrelated HTTP 404 answers or error messages mentioning NotFound.
func cmsEntityStoreNotFound(err error) bool {
	return errs.IsProviderNotFound(err)
}

// cmsEntityStoreReadBackInconclusive reports whether a failed read-back after a
// successful CreateEntityStore only leaves visibility unconfirmed: the read-back
// answered with an absence code or its budget ran out (the operation deadline
// or the remaining window). Such a read-back does not prove the write failed,
// so Create keeps the identity with the unconfirmed marker and warns instead of
// failing the apply. A cancelled parent context or a real non-absence error
// stays an error.
func cmsEntityStoreReadBackInconclusive(ctx context.Context, err error) bool {
	if stderrors.Is(ctx.Err(), context.Canceled) {
		return false
	}
	return err == nil ||
		cmsEntityStoreNotFound(err) ||
		stderrors.Is(err, context.DeadlineExceeded)
}

// cmsEntityStoreWriteOutcomeUnknown reports whether a failed CreateEntityStore
// attempt may still have been applied. A 5xx answer may follow an accepted
// request, and a 2xx or 5xx response whose body could not be decoded proves
// nothing about the server-side result. A 4xx answer, an unfollowed 3xx
// redirect (even when the response body is not JSON), and a request that was
// never sent (a failure while resolving the endpoint, dialing the host, or a
// TLS handshake failure that proves the exchange never looked like TLS) are
// definitive rejections: the target API did not execute the write.
func cmsEntityStoreWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	var sdkErr *tea.SDKError
	if stderrors.As(err, &sdkErr) {
		return tea.IntValue(sdkErr.StatusCode) >= http.StatusInternalServerError
	}
	var decodeErr *client.RoaResponseDecodeError
	if stderrors.As(err, &decodeErr) {
		// The response arrived but its body could not be decoded. A 3xx/4xx
		// answer is still a rejection of the request, so the write was not
		// applied; a 2xx or 5xx answer (or an unknown status) may have applied
		// it and stays unknown.
		return decodeErr.StatusCode < http.StatusMultipleChoices ||
			decodeErr.StatusCode >= http.StatusInternalServerError
	}
	var configErr *client.RoaRequestConfigError
	if stderrors.As(err, &configErr) {
		// The context-bound transport aborts an in-flight exchange by returning
		// the context error, which dara replaces with ctx.Err() and RoaWithContext
		// wraps as a request configuration error. Such an abort may have reached
		// the service, so the outcome is unknown; every other configuration
		// failure happens before a request is sent.
		return stderrors.Is(configErr.Err, context.Canceled) || stderrors.Is(configErr.Err, context.DeadlineExceeded)
	}
	var transportErr *client.RoaTransportError
	if stderrors.As(err, &transportErr) {
		return !cmsEntityStoreTransportFailedBeforeSend(transportErr.Err)
	}
	return false
}

// cmsEntityStoreTransportFailedBeforeSend reports whether a transport failure
// happened before any byte of the request reached the service: DNS resolution,
// dialing the host, or a TLS handshake failure that proves the exchange never
// reached the application layer. Such a failure proves the write was never
// executed.
func cmsEntityStoreTransportFailedBeforeSend(err error) bool {
	if err == nil {
		return false
	}
	var opErr *net.OpError
	if stderrors.As(err, &opErr) && opErr.Op == "dial" {
		return true
	}
	var dnsErr *net.DNSError
	if stderrors.As(err, &dnsErr) {
		return true
	}
	var certVerifyErr *tls.CertificateVerificationError
	if stderrors.As(err, &certVerifyErr) {
		return true
	}
	// tls.RecordHeaderError is raised both while the handshake reads the
	// server's first records and after the handshake while a response is read
	// (a wrong record version, an oversized record or a non-TLS answer). Only
	// the shape that proves the connection never looked like TLS is a pre-send
	// failure: Go populates Conn only when the initial handshake "didn't look
	// like TLS", and leaves it nil once a handshake has happened or an alert
	// was written. A nil Conn therefore says nothing about delivery, so the
	// outcome stays unknown and keeps the identity.
	var recordErr tls.RecordHeaderError
	if stderrors.As(err, &recordErr) && recordErr.Conn != nil {
		return true
	}
	var unknownAuthorityErr x509.UnknownAuthorityError
	if stderrors.As(err, &unknownAuthorityErr) {
		return true
	}
	var hostnameErr x509.HostnameError
	if stderrors.As(err, &hostnameErr) {
		return true
	}
	var certInvalidErr x509.CertificateInvalidError
	if stderrors.As(err, &certInvalidErr) {
		return true
	}
	return false
}
