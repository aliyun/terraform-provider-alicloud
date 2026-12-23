package ims

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	externalApplicationTypeName = "alicloud_ims_external_application"
	externalApplicationProduct  = "Ims"
	externalApplicationVersion  = "2019-08-15"

	// externalApplicationNotExistCode is the IMS business code that proves the
	// installation is absent. HTTP 404, proxy/gateway failures and other
	// business codes are not absence evidence.
	externalApplicationNotExistCode = "EntityNotExist.ExternalApplication"

	// externalApplicationMandatoryScope is granted by the server for every
	// installation and cannot be removed, so a configured scopes set must
	// include it or is rejected; a computed value read back from the server
	// stays accepted as-is.
	externalApplicationMandatoryScope = "openid"

	// externalApplicationWriteTimeout is the default timeout for one create,
	// update or delete operation, including the post-write read-back wait.
	// A configured timeouts block overrides it.
	externalApplicationWriteTimeout = 5 * time.Minute
	// externalApplicationReadTimeout is the default timeout for one read
	// operation and the post-write visibility wait cap.
	externalApplicationReadTimeout = 2 * time.Minute
)

var (
	// errExternalApplicationAbsent marks a definite absence reported by the
	// GetExternalApplication business error.
	errExternalApplicationAbsent = errors.New("the IMS external application is not installed")
	// errExternalApplicationScopesUnstable marks a read-back whose delegated
	// scopes have not converged to the requested set yet.
	errExternalApplicationScopesUnstable = errors.New("the installed IMS external application scopes have not converged")
)

var (
	_ resource.Resource                = &externalApplicationResource{}
	_ resource.ResourceWithImportState = &externalApplicationResource{}
)

func NewExternalApplicationResource() resource.Resource {
	return &externalApplicationResource{}
}

type externalApplicationResource struct {
	fwadapt.ResourceBase
}

type externalApplicationResourceModel struct {
	Id               types.String   `tfsdk:"id"`
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
	AppId            types.String   `tfsdk:"app_id"`
	Scopes           types.Set      `tfsdk:"scopes"`
	DisplayName      types.String   `tfsdk:"display_name"`
	AppPrincipalName types.String   `tfsdk:"app_principal_name"`
	TenantId         types.String   `tfsdk:"tenant_id"`
	CreateDate       types.String   `tfsdk:"create_date"`
	UpdateDate       types.String   `tfsdk:"update_date"`
}

func (r *externalApplicationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = externalApplicationTypeName
}

func (r *externalApplicationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides an IMS External Application resource. It installs an external application created by another " +
			"Alibaba Cloud account into the current account and manages the delegated scopes granted to it.",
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
				Description: "The ID of the resource. Same as `app_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"app_id": schema.StringAttribute{
				Required: true,
				Description: "The ID of the external application to install, which must be created by another Alibaba Cloud account " +
					"and be installable by the current account. The ID of an application owned by the current account does not apply. " +
					"Changing this value forces a new resource to be created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"scopes": schema.SetAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "The OAuth scopes granted to the external application. The `openid` scope is always granted by the " +
					"server and cannot be removed, so a configured set must include `openid` or it is rejected with an error. " +
					"When omitted, the server applies its default scopes and the granted set is read back into state. " +
					"Changing this value re-installs the external application with the new scopes.",
				Validators: []validator.Set{
					externalApplicationScopesValidator{},
				},
			},
			"display_name": schema.StringAttribute{
				Computed: true,
				Description: "The display name of the external application. The application owner can change it outside " +
					"Terraform, so it is always refreshed from the API during read-back instead of being pinned to the prior state.",
			},
			"app_principal_name": schema.StringAttribute{
				Computed:    true,
				Description: "The principal name of the external application.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tenant_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the Alibaba Cloud account the external application is installed into.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"create_date": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the external application was installed, in milliseconds since the epoch.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"update_date": schema.StringAttribute{
				Computed:    true,
				Description: "The time when the external application was last updated, in milliseconds since the epoch.",
			},
		},
	}
}

func (r *externalApplicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config externalApplicationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := plan.AppId.ValueString()
	// A configured scopes set can still be unknown in the planned state when it
	// references another resource created in the same apply; the resolved
	// configuration value is used for the write and the read-back check.
	wantScopes, err := externalApplicationDesiredScopes(plan.Scopes, config.Scopes)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading configured scopes", externalApplicationTypeName),
			err.Error(),
		)
		return
	}
	scopes, err := expandExternalApplicationScopes(wantScopes)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading configured scopes", externalApplicationTypeName),
			err.Error(),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, externalApplicationWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	readTimeout, readTimeoutDiagnostics := plan.Timeouts.Read(ctx, externalApplicationReadTimeout)
	resp.Diagnostics.Append(readTimeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the write and the read-back that verifies it.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	keepIdentity := func() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(appId))...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("app_id"), types.StringValue(appId))...)
	}

	outcomeUnknown, err := provisionExternalApplication(opCtx, r.Meta(), appId, scopes, time.Until(deadline))
	if err != nil {
		if outcomeUnknown {
			// The request (or an earlier retried attempt) may have installed
			// the application even though the final response failed. Keep the
			// identity in state so the next plan refreshes or destroys it
			// instead of orphaning the installation.
			keepIdentity()
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling ProvisionExternalApplication", externalApplicationTypeName),
			errs.WrapErrorf(err, "Creating %s: calling ProvisionExternalApplication", externalApplicationTypeName).Error(),
		)
		return
	}

	// The application is installed from here on. Persist the identity before
	// the read-back so a failed or slow read leaves a tainted, trackable
	// resource instead of an installation outside Terraform state.
	keepIdentity()

	object, err := waitExternalApplicationVisible(opCtx, r.Meta(), appId, wantScopes, externalApplicationVisibilityBudget(deadline, readTimeout))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading back the installed external application", externalApplicationTypeName),
			errs.WrapErrorf(err, "Creating %s: reading back the installed external application", externalApplicationTypeName).Error(),
		)
		return
	}
	state, err := externalApplicationState(appId, object, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: mapping GetExternalApplication response", externalApplicationTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *externalApplicationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state externalApplicationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := state.Id.ValueString()
	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, externalApplicationReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	object, err := describeExternalApplication(opCtx, r.Meta(), appId, time.Until(deadline))
	if err != nil {
		if errors.Is(err, errExternalApplicationAbsent) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetExternalApplication", externalApplicationTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetExternalApplication", externalApplicationTypeName).Error(),
		)
		return
	}
	newState, err := externalApplicationState(appId, object, state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: mapping GetExternalApplication response", externalApplicationTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *externalApplicationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config externalApplicationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := state.Id.ValueString()
	// The resolved configuration value is authoritative when scopes was
	// unknown in the planned state at plan time.
	wantScopes, err := externalApplicationDesiredScopes(plan.Scopes, config.Scopes)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading configured scopes", externalApplicationTypeName),
			err.Error(),
		)
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, externalApplicationWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	readTimeout, readTimeoutDiagnostics := plan.Timeouts.Read(ctx, externalApplicationReadTimeout)
	resp.Diagnostics.Append(readTimeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the write and the read-back that verifies it.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	if !wantScopes.IsUnknown() && !wantScopes.Equal(state.Scopes) {
		scopes, err := expandExternalApplicationScopes(wantScopes)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading configured scopes", externalApplicationTypeName),
				err.Error(),
			)
			return
		}
		if _, err := provisionExternalApplication(opCtx, r.Meta(), appId, scopes, time.Until(deadline)); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling ProvisionExternalApplication", externalApplicationTypeName),
				errs.WrapErrorf(err, "Updating %s: calling ProvisionExternalApplication", externalApplicationTypeName).Error(),
			)
			return
		}
	}

	object, err := waitExternalApplicationVisible(opCtx, r.Meta(), appId, wantScopes, externalApplicationVisibilityBudget(deadline, readTimeout))
	if err != nil {
		if errors.Is(err, errExternalApplicationAbsent) {
			// Never clear the state from Update: the framework rejects a null
			// state returned without an error ("Missing Resource State After
			// Update"). Report the drift so the next refresh removes the
			// resource and the plan reinstalls it.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the external application is no longer installed", externalApplicationTypeName),
				fmt.Sprintf("GetExternalApplication reports that the external application %s is not installed. "+
					"Run `terraform apply -refresh-only` to remove it from state, then apply again to reinstall it.", appId),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back the updated external application", externalApplicationTypeName),
			errs.WrapErrorf(err, "Updating %s: reading back the updated external application", externalApplicationTypeName).Error(),
		)
		return
	}
	newState, err := externalApplicationState(appId, object, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: mapping GetExternalApplication response", externalApplicationTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newState)...)
}

func (r *externalApplicationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state externalApplicationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	appId := state.Id.ValueString()

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, externalApplicationWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the deprovision request.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, externalApplicationProduct, externalApplicationVersion, "DeprovisionExternalApplication", nil, map[string]interface{}{
			"AppId": appId,
		})
	})
	logs.AddDebug("DeprovisionExternalApplication", response, map[string]interface{}{"AppId": appId})
	if err != nil {
		// Only the API's own not-exist business code proves the installation is
		// already gone; gateway 404s and other failures stay errors so a failed
		// deprovision is never reported as a successful delete.
		if isExternalApplicationNotExist(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeprovisionExternalApplication", externalApplicationTypeName),
			errs.WrapErrorf(err, "Deleting %s: calling DeprovisionExternalApplication", externalApplicationTypeName).Error(),
		)
		return
	}
}

func (r *externalApplicationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// externalApplicationVisibilityBudget caps the post-write read-back wait by the
// read timeout while never extending past the operation deadline. An explicitly
// non-positive read timeout means the read is already expired and must not wait
// or issue further reads.
func externalApplicationVisibilityBudget(deadline time.Time, readTimeout time.Duration) time.Duration {
	budget := time.Until(deadline)
	if budget > readTimeout {
		budget = readTimeout
	}
	return budget
}

// provisionExternalApplication installs the external application and grants the
// given scopes. Re-issuing the call for an already-installed application
// replaces its delegated scopes, which is how Update applies a scopes change.
func provisionExternalApplication(ctx context.Context, client *tfclient.AliyunClient, appId string, scopes []string, budget time.Duration) (bool, error) {
	request := map[string]interface{}{
		"AppId": appId,
	}
	if len(scopes) > 0 {
		request["Scopes"] = strings.Join(scopes, ";")
	}
	// ProvisionExternalApplication carries no idempotency token, so the policy
	// may replay it after a transient failure. Any attempt whose outcome is
	// unknown (transport failure, 5xx, unreadable 2xx body) may already have
	// installed the application; remember it so a later business rejection from
	// a replayed attempt is not mistaken for "nothing was installed".
	var outcomeUnknown atomic.Bool
	response, err := helper.RetryWithPolicy(ctx, budget, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		resp, callErr := client.RpcPostWithContext(ctx, externalApplicationProduct, externalApplicationVersion, "ProvisionExternalApplication", nil, request)
		if callErr != nil && externalApplicationWriteOutcomeUnknown(callErr) {
			outcomeUnknown.Store(true)
		}
		return resp, callErr
	})
	logs.AddDebug("ProvisionExternalApplication", response, request)
	return outcomeUnknown.Load() || externalApplicationWriteOutcomeUnknown(err), err
}

// externalApplicationGetOnce performs one GetExternalApplication request. A
// definite absence reported by the API surfaces as
// errExternalApplicationAbsent; every other failure is returned unchanged so a
// gateway, auth or proxy failure is never mistaken for absence.
func externalApplicationGetOnce(ctx context.Context, client *tfclient.AliyunClient, appId string) (map[string]interface{}, error) {
	response, err := client.RpcPostWithContext(ctx, externalApplicationProduct, externalApplicationVersion, "GetExternalApplication", nil, map[string]interface{}{
		"AppId": appId,
	})
	logs.AddDebug("GetExternalApplication", response, map[string]interface{}{"AppId": appId})
	if err != nil {
		if isExternalApplicationNotExist(err) {
			return nil, fmt.Errorf("%w: %v", errExternalApplicationAbsent, err)
		}
		return nil, err
	}
	object, _ := response["ExternalApplication"].(map[string]interface{})
	if object == nil {
		return nil, fmt.Errorf("the GetExternalApplication response carried no ExternalApplication object: %v", response)
	}
	return object, nil
}

// describeExternalApplication reads the installed external application within
// the budget, retrying transient failures. Only the definite absence business
// code surfaces as errExternalApplicationAbsent. A non-positive budget is an
// already-expired read and returns immediately without issuing a request.
func describeExternalApplication(ctx context.Context, client *tfclient.AliyunClient, appId string, budget time.Duration) (map[string]interface{}, error) {
	if budget <= 0 {
		return nil, context.DeadlineExceeded
	}
	object, err := helper.RetryWithPolicy(ctx, budget, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return externalApplicationGetOnce(ctx, client, appId)
	})
	if err != nil {
		return nil, err
	}
	return object, nil
}

// waitExternalApplicationVisible polls GetExternalApplication after a write
// until the installation is readable and, when the requested scopes are known,
// its delegated scopes equal the requested set. Right after a write the API is
// eventually consistent: absence is a "not visible yet" sample retried within
// the budget instead of being taken as proof that the installation failed. If
// the budget ends without convergence the last absence or stale-scope
// observation is reported so callers can tell a persistent absence from a
// transport error. A non-positive budget is an already-expired read and returns
// immediately without issuing another read.
func waitExternalApplicationVisible(ctx context.Context, client *tfclient.AliyunClient, appId string, wantScopes types.Set, budget time.Duration) (map[string]interface{}, error) {
	if budget <= 0 {
		return nil, context.DeadlineExceeded
	}
	policy := helper.DefaultReadPolicy().WithExtraRetryable(func(err error) bool {
		return errors.Is(err, errExternalApplicationAbsent) || errors.Is(err, errExternalApplicationScopesUnstable)
	})
	// helper.RetryWithPolicy abandons an attempt still in flight when the
	// operation context ends, so the callback goroutine can outlive Retry.
	// The mutex serializes callback writes with the snapshot read below: an
	// observation is included only if it completed before the read acquires the
	// lock; a write that finishes later is excluded and cannot race the snapshot.
	var (
		mu      sync.Mutex
		object  map[string]interface{}
		lastErr error
	)
	err := helper.Retry(ctx, budget, policy, func() error {
		current, err := externalApplicationGetOnce(ctx, client, appId)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			lastErr = err
			return err
		}
		scopes, err := externalApplicationScopesFromObject(current)
		if err != nil {
			lastErr = fmt.Errorf("%w: %v", errExternalApplicationScopesUnstable, err)
			return lastErr
		}
		if !wantScopes.IsNull() && !wantScopes.IsUnknown() && !externalApplicationScopesEqual(scopes, wantScopes) {
			lastErr = fmt.Errorf("%w: the installed scopes %s do not match the requested scopes %s",
				errExternalApplicationScopesUnstable, externalApplicationFormatScopes(scopes), externalApplicationFormatScopes(wantScopes))
			return lastErr
		}
		lastErr = nil
		object = current
		return nil
	})
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		return nil, wrapExternalApplicationWaitError(lastErr, err)
	}
	return object, nil
}

// wrapExternalApplicationWaitError keeps the last meaningful observation when
// a wait stops without convergence: a persistent absence or stale scopes
// surfaces as that sentinel instead of a bare deadline error, while
// cancellation and real API errors are returned as-is.
func wrapExternalApplicationWaitError(lastErr, waitErr error) error {
	if waitErr == nil {
		return nil
	}
	if errors.Is(waitErr, context.Canceled) {
		return waitErr
	}
	if lastErr != nil && (errors.Is(lastErr, errExternalApplicationAbsent) ||
		errors.Is(lastErr, errExternalApplicationScopesUnstable)) {
		return fmt.Errorf("%w (gave up waiting: %v)", lastErr, waitErr)
	}
	return waitErr
}

// externalApplicationErrorCode returns the Alibaba Cloud business error code
// carried by err, unwrapping the provider's ComplexError chain. Only the exact
// business code is evidence of absence: an HTTP 404, a "NotFound" message
// substring or another business code all return something else (or "").
func externalApplicationErrorCode(err error) string {
	for err != nil {
		if complexErr, ok := err.(*errs.ComplexError); ok {
			err = complexErr.Cause
			continue
		}
		if sdkErr, ok := err.(*tea.SDKError); ok && sdkErr.Code != nil {
			return *sdkErr.Code
		}
		return ""
	}
	return ""
}

func isExternalApplicationNotExist(err error) bool {
	return externalApplicationErrorCode(err) == externalApplicationNotExistCode
}

// externalApplicationWriteOutcomeUnknown reports whether a failed provision
// request may still have taken effect on the server. A structured business
// rejection, a redirect and an unsent request prove nothing was changed. A
// transport failure, timeout, 5xx response or an unreadable 2xx/unknown-status
// response leaves the outcome unknown and must keep the resource identity in
// state.
func externalApplicationWriteOutcomeUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, tfclient.ErrRpcRejectedResponse) || errors.Is(err, tfclient.ErrRpcRequestNotSent) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var unreadable *tfclient.UnreadableResponseError
	if errors.As(err, &unreadable) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx:
		return true
	}
	return false
}

// externalApplicationState maps the ExternalApplication object of a
// GetExternalApplication response onto the resource model. The prior model's
// timeouts block is preserved because it comes from configuration rather than
// from the API response.
func externalApplicationState(appId string, object map[string]interface{}, prior externalApplicationResourceModel) (externalApplicationResourceModel, error) {
	scopes, err := externalApplicationScopesFromObject(object)
	if err != nil {
		return externalApplicationResourceModel{}, err
	}
	return externalApplicationResourceModel{
		Id:               types.StringValue(appId),
		Timeouts:         prior.Timeouts,
		AppId:            types.StringValue(appId),
		Scopes:           scopes,
		DisplayName:      externalApplicationString(object["DisplayName"]),
		AppPrincipalName: externalApplicationString(object["AppPrincipalName"]),
		TenantId:         externalApplicationString(object["TenantId"]),
		CreateDate:       externalApplicationTimestamp(object["CreateDate"]),
		UpdateDate:       externalApplicationTimestamp(object["UpdateDate"]),
	}, nil
}

// externalApplicationScopesFromObject extracts the delegated scope names from
// the ExternalApplication object. DelegatedScope, PredefinedScopes and the
// PredefinedScope key must be present and every entry must be a scope object
// with a non-empty Name: an unexpected shape is an error rather than an empty
// or partial set, so a malformed response cannot silently drop the configured
// scopes from state.
func externalApplicationScopesFromObject(object map[string]interface{}) (types.Set, error) {
	delegatedScope, ok := object["DelegatedScope"].(map[string]interface{})
	if !ok {
		return types.SetNull(types.StringType), fmt.Errorf("the ExternalApplication object carried no DelegatedScope: %v", object)
	}
	predefinedScopes, ok := delegatedScope["PredefinedScopes"].(map[string]interface{})
	if !ok {
		return types.SetNull(types.StringType), fmt.Errorf("the ExternalApplication object carried no DelegatedScope.PredefinedScopes: %v", object)
	}
	raw, ok := predefinedScopes["PredefinedScope"]
	if !ok || raw == nil {
		return types.SetNull(types.StringType), fmt.Errorf("the ExternalApplication object carried no DelegatedScope.PredefinedScopes.PredefinedScope: %v", object)
	}
	names := make([]attr.Value, 0)
	switch typed := raw.(type) {
	case []interface{}:
		for index, item := range typed {
			name, ok := externalApplicationScopeName(item)
			if !ok {
				return types.SetNull(types.StringType), fmt.Errorf("the ExternalApplication object carried an invalid DelegatedScope.PredefinedScopes.PredefinedScope[%d] entry: %v", index, item)
			}
			names = append(names, types.StringValue(name))
		}
	case map[string]interface{}:
		// A single object is decoded when the response carries exactly one
		// scope, so accept it in addition to the array form.
		name, ok := externalApplicationScopeName(typed)
		if !ok {
			return types.SetNull(types.StringType), fmt.Errorf("the ExternalApplication object carried an invalid DelegatedScope.PredefinedScopes.PredefinedScope entry: %v", typed)
		}
		names = append(names, types.StringValue(name))
	default:
		return types.SetNull(types.StringType), fmt.Errorf("the ExternalApplication object carried an unexpected DelegatedScope.PredefinedScopes.PredefinedScope type %T", raw)
	}
	return types.SetValueMust(types.StringType, names), nil
}

func externalApplicationScopeName(raw interface{}) (string, bool) {
	scope, ok := raw.(map[string]interface{})
	if !ok {
		return "", false
	}
	name, ok := scope["Name"].(string)
	if !ok || name == "" {
		return "", false
	}
	return name, true
}

// externalApplicationDesiredScopes returns the scope set the provider installs
// and verifies for this apply. The resolved configuration value is used when
// scopes is configured because the planned value can still be unknown at apply
// time (an expression over another resource created in the same apply); a null
// configuration keeps the planned value, which is the computed prior state or
// unknown. The mandatory openid rule only constrains a configured set: the
// schema validator skips sets whose elements are still unknown at plan time,
// so the rule is enforced again here, while a computed value read back from the
// server (including an empty or non-openid set) is accepted as-is.
func externalApplicationDesiredScopes(planScopes, configScopes types.Set) (types.Set, error) {
	if !configScopes.IsNull() && configScopes.IsUnknown() {
		return types.SetNull(types.StringType), fmt.Errorf("the configured scopes value is still unknown at apply time")
	}
	desired := configScopes
	if desired.IsNull() {
		desired = planScopes
	}
	if desired.IsNull() || desired.IsUnknown() {
		return desired, nil
	}
	hasMandatory := false
	for _, element := range desired.Elements() {
		if element.IsNull() || element.IsUnknown() {
			return types.SetNull(types.StringType), fmt.Errorf("scopes contained an unknown element: the value must be known before apply")
		}
		if name, ok := element.(types.String); ok && name.ValueString() == externalApplicationMandatoryScope {
			hasMandatory = true
		}
	}
	if !configScopes.IsNull() && !hasMandatory {
		return types.SetNull(types.StringType), externalApplicationMandatoryScopeError()
	}
	return desired, nil
}

func externalApplicationMandatoryScopeError() error {
	return fmt.Errorf("the scopes argument must include `%s`: the server always grants the `%s` scope and it cannot be removed",
		externalApplicationMandatoryScope, externalApplicationMandatoryScope)
}

// expandExternalApplicationScopes returns the configured scope names sorted so
// the request is deterministic. A null or unknown set yields no scopes, letting
// the server apply its defaults. An unknown or empty element is an error:
// silently dropping it would install a narrower scope set than the
// configuration requested.
func expandExternalApplicationScopes(scopes types.Set) ([]string, error) {
	if scopes.IsNull() || scopes.IsUnknown() {
		return nil, nil
	}
	elements := scopes.Elements()
	names := make([]string, 0, len(elements))
	for _, element := range elements {
		name, ok := element.(types.String)
		if !ok || name.IsUnknown() || name.IsNull() {
			return nil, fmt.Errorf("scopes contained an unknown or non-string element: %v", element)
		}
		value := name.ValueString()
		if value == "" {
			return nil, fmt.Errorf("scopes contained an empty element")
		}
		names = append(names, value)
	}
	sort.Strings(names)
	return names, nil
}

// externalApplicationScopesEqual reports whether two known scope sets contain
// the same names.
func externalApplicationScopesEqual(a, b types.Set) bool {
	if a.IsNull() || b.IsNull() || a.IsUnknown() || b.IsUnknown() {
		return a.IsNull() && b.IsNull()
	}
	aElements, bElements := a.Elements(), b.Elements()
	if len(aElements) != len(bElements) {
		return false
	}
	names := make(map[string]struct{}, len(aElements))
	for _, element := range aElements {
		name, ok := element.(types.String)
		if !ok || name.IsUnknown() || name.IsNull() {
			return false
		}
		names[name.ValueString()] = struct{}{}
	}
	for _, element := range bElements {
		name, ok := element.(types.String)
		if !ok || name.IsUnknown() || name.IsNull() {
			return false
		}
		if _, ok := names[name.ValueString()]; !ok {
			return false
		}
	}
	return true
}

// externalApplicationFormatScopes renders a scope set sorted for error messages.
func externalApplicationFormatScopes(scopes types.Set) string {
	if scopes.IsNull() || scopes.IsUnknown() {
		return fmt.Sprintf("%v", scopes)
	}
	names := make([]string, 0, len(scopes.Elements()))
	for _, element := range scopes.Elements() {
		if name, ok := element.(types.String); ok {
			names = append(names, name.ValueString())
		}
	}
	sort.Strings(names)
	return "[" + strings.Join(names, ", ") + "]"
}

func externalApplicationString(raw interface{}) types.String {
	if value, ok := raw.(string); ok && value != "" {
		return types.StringValue(value)
	}
	return types.StringNull()
}

// externalApplicationTimestamp renders the millisecond epoch timestamps the IMS
// API returns. The response decoder produces a float64 for a JSON number; a
// string is returned verbatim for forward compatibility.
func externalApplicationTimestamp(raw interface{}) types.String {
	switch value := raw.(type) {
	case nil:
		return types.StringNull()
	case string:
		if value == "" {
			return types.StringNull()
		}
		return types.StringValue(value)
	case float64:
		return types.StringValue(strconv.FormatInt(int64(value), 10))
	case json.Number:
		return types.StringValue(value.String())
	case int64:
		return types.StringValue(strconv.FormatInt(value, 10))
	case int:
		return types.StringValue(strconv.Itoa(value))
	default:
		rendered := fmt.Sprint(value)
		if rendered == "" || rendered == "<nil>" {
			return types.StringNull()
		}
		return types.StringValue(rendered)
	}
}

// externalApplicationScopesValidator requires a configured scopes set to
// include the mandatory openid scope. The server always grants openid and it
// cannot be removed, so a configuration without it can never match the
// read-back set. A set whose elements are not known yet is left for apply.
type externalApplicationScopesValidator struct{}

func (v externalApplicationScopesValidator) Description(context.Context) string {
	return "requires a configured scopes set to include the mandatory `" + externalApplicationMandatoryScope + "` scope"
}

func (v externalApplicationScopesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v externalApplicationScopesValidator) ValidateSet(ctx context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	hasMandatory := false
	for _, element := range req.ConfigValue.Elements() {
		if element.IsNull() || element.IsUnknown() {
			// An element that is unknown until apply may turn out to be openid;
			// the apply-time validation covers that case.
			return
		}
		if name, ok := element.(types.String); ok && name.ValueString() == externalApplicationMandatoryScope {
			hasMandatory = true
		}
	}
	if !hasMandatory {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Missing mandatory scope",
			externalApplicationMandatoryScopeError().Error(),
		)
	}
}
