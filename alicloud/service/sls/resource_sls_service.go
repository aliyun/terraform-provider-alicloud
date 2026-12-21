package sls

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/alibabacloud-go/tea/tea"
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
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const slsServiceTypeName = "alicloud_sls_service"

const (
	slsServiceAPIVersion = "2020-12-30"
	slsServiceAPIPath    = "/slsservice"
	// slsServiceReadBudget bounds one GetSlsService call, including its
	// throttling and transient-error retries. The read has no remote state
	// transition to wait for, so it keeps a fixed budget like the sibling
	// service resources.
	slsServiceReadBudget = 3 * time.Minute
	// slsServiceAccountLookupBudget bounds the cold account ID lookup during
	// ImportState, which has no configurable operation timeout.
	slsServiceAccountLookupBudget = 3 * time.Minute
	// slsServiceNotFoundCode is the GetSlsService business rejection for a
	// missing service activation; only a typed 404 with this code clears state.
	slsServiceNotFoundCode = "SlsServiceNotExist"
)

var (
	_ resource.Resource                = &slsServiceResource{}
	_ resource.ResourceWithImportState = &slsServiceResource{}
)

func NewSlsServiceResource() resource.Resource {
	return &slsServiceResource{}
}

type slsServiceResource struct {
	fwadapt.ResourceBase
}

type slsServiceResourceModel struct {
	Id       types.String   `tfsdk:"id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
	Enabled  types.Bool     `tfsdk:"enabled"`
	Status   types.String   `tfsdk:"status"`
}

func (r *slsServiceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = slsServiceTypeName
}

func (r *slsServiceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Blocks: map[string]schema.Block{
			// Delete only removes the resource from the state, so it has no remote
			// deadline to configure; only create is exposed.
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the resource. It equals the ID of the Alibaba Cloud account for which Log Service (SLS) is enabled.",
			},
			"enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether Log Service (SLS) is enabled for the current Alibaba Cloud account.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "The current status of Log Service (SLS) for the account. Valid values: `Opened` (the service is enabled), `NotExist` (the service has not been activated), `Opening` (activation is in progress), `Closed` (the service is disabled because the account is in arrears).",
			},
		},
	}
}

func (r *slsServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan slsServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One deadline covers the whole create: the account ID lookup, the open
	// write, the status reads and the wait spend from it, and no write starts
	// once it has expired.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	accountId, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultReadPolicy(), func() (string, error) {
		return r.Meta().AccountIdWithContext(opCtx)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: resolving the account ID", slsServiceTypeName),
			errs.WrapErrorf(err, "Creating %s: resolving the account ID", slsServiceTypeName).Error(),
		)
		return
	}

	// Persist the account-level identity before the remote write and wait so a
	// later wait error still leaves the activation reachable through state.
	tracked := plan
	tracked.Id = types.StringValue(accountId)
	if tracked.Enabled.IsUnknown() {
		tracked.Enabled = types.BoolNull()
	}
	if tracked.Status.IsUnknown() {
		tracked.Status = types.StringNull()
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, tracked)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// OpenSlsService has no idempotency token and its duplicate-open response is
	// not part of the published contract, so an open error is not final by
	// itself: the status query decides whether the account is enabled, which
	// also keeps a create on an already-enabled account convergent.
	var openErr error
	if _, err := r.openService(opCtx, time.Until(deadline)); err != nil {
		object, readErr := r.readService(opCtx, time.Until(deadline))
		enabled := false
		status := ""
		if readErr == nil {
			enabled, _ = slsServiceEnabled(object)
			status, _ = object["status"].(string)
		}
		// The open error may be an already-opened response or a lost response
		// while the activation is in progress: GetSlsService reporting
		// enabled=true or status=Opening means the activation exists and the
		// wait below settles it. Other states fail immediately.
		if readErr != nil || (!enabled && status != "Opening") {
			detail := errs.WrapErrorf(err, "Creating %s: calling OpenSlsService", slsServiceTypeName).Error()
			if readErr != nil {
				detail += fmt.Sprintf("; GetSlsService error: %v", readErr)
			} else {
				reported := status
				if reported == "" {
					reported = "unknown"
				}
				detail += fmt.Sprintf("; GetSlsService reports enabled=%t, status=%s", enabled, reported)
			}
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: calling OpenSlsService", slsServiceTypeName),
				detail,
			)
			return
		}
		// The error is kept for the wait diagnostics: the service already exists
		// (enabled or still Opening), so the open error may be an already-opened
		// response rather than a real failure.
		openErr = err
		log.Printf("[WARN] Creating %s: OpenSlsService returned %v, but GetSlsService reports enabled=%t, status=%q; waiting for Opened", slsServiceTypeName, err, enabled, status)
	}

	object, err := r.waitForOpened(opCtx, deadline)
	if err != nil {
		detail := errs.WrapErrorf(err, "Creating %s: waiting for GetSlsService to report Opened", slsServiceTypeName).Error()
		if openErr != nil {
			detail += fmt.Sprintf("; OpenSlsService error: %v; GetSlsService reported the service as enabled, so the service may already be active for this account and can be imported with terraform import", openErr)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the service to be opened", slsServiceTypeName),
			detail,
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, slsServiceState(accountId, object, &plan))...)
}

func (r *slsServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state slsServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.readService(ctx, slsServiceReadBudget)
	if err != nil {
		if slsServiceNotFound(err) {
			// A typed 404 with the SlsServiceNotExist business code proves the
			// activation does not exist; converge by removing it from state
			// instead of failing refresh/import.
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetSlsService", slsServiceTypeName),
			errs.WrapErrorf(err, "Reading %s: calling GetSlsService", slsServiceTypeName).Error(),
		)
		return
	}
	enabled, ok := slsServiceEnabled(object)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: unexpected GetSlsService response", slsServiceTypeName),
			fmt.Sprintf("The GetSlsService response for %s did not include the boolean enabled field", state.Id.ValueString()),
		)
		return
	}
	if !enabled {
		// The service is not enabled for the account, so the activation this
		// resource describes does not exist.
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, slsServiceState(state.Id.ValueString(), object, &state))...)
}

// Update only ever follows a timeouts change, because the resource has no
// configurable argument. The Computed attributes are read back from the live
// service instead of persisting planned values; the new timeouts are carried
// over from the plan.
func (r *slsServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state slsServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.readService(ctx, slsServiceReadBudget)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling GetSlsService", slsServiceTypeName),
			errs.WrapErrorf(err, "Updating %s: calling GetSlsService", slsServiceTypeName).Error(),
		)
		return
	}
	enabled, ok := slsServiceEnabled(object)
	if !ok {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unexpected GetSlsService response", slsServiceTypeName),
			fmt.Sprintf("The GetSlsService response for %s did not include the boolean enabled field", state.Id.ValueString()),
		)
		return
	}
	if !enabled {
		// Update must return a non-empty state; removing the resource here
		// would make the framework fail the apply with "Missing Resource
		// State After Update". Read owns the absence during refresh, so the
		// update surfaces the drift and points the user at reconciling it.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: Log Service (SLS) is not enabled", slsServiceTypeName),
			fmt.Sprintf("Log Service (SLS) is not enabled for the account, so the state entry of %s has no remote counterpart left. Run terraform refresh to remove it, then re-create the resource if the service is still needed", state.Id.ValueString()),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, slsServiceState(state.Id.ValueString(), object, &plan))...)
}

// Delete only removes the resource from the Terraform state: Log Service (SLS)
// is enabled per account and the product has no API to disable it, so
// destroying the resource leaves the service enabled.
func (r *slsServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	log.Printf("[WARN] Cannot destroy resource %s. Terraform will remove this resource from the state file, however Log Service (SLS) remains enabled for the account.", slsServiceTypeName)
}

func (r *slsServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	lookupCtx, cancel := context.WithTimeout(ctx, slsServiceAccountLookupBudget)
	defer cancel()
	accountId, err := helper.RetryWithPolicy(lookupCtx, slsServiceAccountLookupBudget, helper.DefaultReadPolicy(), func() (string, error) {
		return r.Meta().AccountIdWithContext(lookupCtx)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: resolving the account ID", slsServiceTypeName),
			errs.WrapErrorf(err, "Importing %s: resolving the account ID", slsServiceTypeName).Error(),
		)
		return
	}
	if req.ID != accountId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid account ID", slsServiceTypeName),
			fmt.Sprintf("The ID of %s is the Alibaba Cloud account ID %q, but %q was given. Import the resource with the account ID of the account the provider is configured for.", slsServiceTypeName, accountId, req.ID),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *slsServiceResource) openService(ctx context.Context, timeout time.Duration) (map[string]interface{}, error) {
	response, err := helper.RetryWithPolicy(ctx, timeout, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().DoWithContext(ctx, "Sls", helper.RoaParam("POST", slsServiceAPIVersion, "OpenSlsService", slsServiceAPIPath), nil, nil, nil, nil)
	})
	if err == nil {
		logs.AddDebug(slsServiceAPIPath, response)
	}
	return response, err
}

func (r *slsServiceResource) readService(ctx context.Context, timeout time.Duration) (map[string]interface{}, error) {
	// Derive one deadline for the whole read: the retry loop and every HTTP
	// request attempt share it, so an in-flight GetSlsService is cancelled at
	// the budget instead of outliving the retryer.
	opCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	response, err := helper.RetryWithPolicy(opCtx, 0, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return r.Meta().DoWithContext(opCtx, "Sls", helper.RoaParam("GET", slsServiceAPIVersion, "GetSlsService", slsServiceAPIPath), nil, nil, nil, nil)
	})
	if err == nil {
		logs.AddDebug(slsServiceAPIPath, response)
	}
	return response, err
}

// slsServiceNotFound reports whether err is the GetSlsService typed rejection
// for a missing activation. A bare 404, a mismatched business code, or an
// unrelated error whose message mentions NotFound must not clear state.
func slsServiceNotFound(err error) bool {
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) {
		return false
	}
	return tea.IntValue(sdkErr.StatusCode) == http.StatusNotFound && tea.StringValue(sdkErr.Code) == slsServiceNotFoundCode
}

// waitForOpened polls GetSlsService until it reports the service as Opened and
// enabled within the remaining operation deadline.
func (r *slsServiceResource) waitForOpened(opCtx context.Context, deadline time.Time) (map[string]interface{}, error) {
	stateConf := helper.BuildStateConf([]string{"NotExist", "Opening"}, []string{"Opened"}, time.Until(deadline), 0, func() (interface{}, string, error) {
		object, err := r.readService(opCtx, time.Until(deadline))
		if err != nil {
			return nil, "", err
		}
		enabled, ok := slsServiceEnabled(object)
		if !ok {
			return nil, "", fmt.Errorf("GetSlsService response did not include the boolean enabled field")
		}
		status, _ := object["status"].(string)
		if !enabled {
			if status == "Opening" {
				return object, "Opening", nil
			}
			if status == "Closed" {
				return object, "Closed", nil
			}
			// enabled=false never satisfies the Opened target, even if a
			// contradictory status field says Opened.
			return object, "NotExist", nil
		}
		if status == "" || status == "Opened" {
			return object, "Opened", nil
		}
		return object, status, nil
	})
	raw, err := stateConf.WaitForStateContext(opCtx)
	if err != nil {
		return nil, err
	}
	object, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected GetSlsService response type %T", raw)
	}
	return object, nil
}

func slsServiceEnabled(object map[string]interface{}) (bool, bool) {
	v, ok := object["enabled"].(bool)
	return v, ok
}

// slsServiceState maps the GetSlsService response object onto the resource
// model. The ID is not part of the response and comes from the caller, and the
// timeouts block is carried over from the prior plan or state.
func slsServiceState(id string, object map[string]interface{}, prior *slsServiceResourceModel) slsServiceResourceModel {
	m := slsServiceResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
		})},
		Id: types.StringValue(id),
	}
	enabled, hasEnabled := slsServiceEnabled(object)
	if hasEnabled {
		m.Enabled = types.BoolValue(enabled)
	} else {
		m.Enabled = types.BoolNull()
	}
	if status, ok := object["status"].(string); ok && status != "" {
		m.Status = types.StringValue(status)
	} else if hasEnabled && enabled {
		// waitForOpened treats an enabled service without a status as Opened;
		// store the same normalized value so state stays within the documented
		// value set and matches the wait target.
		m.Status = types.StringValue("Opened")
	} else {
		m.Status = types.StringNull()
	}
	if prior != nil {
		m.Timeouts = prior.Timeouts
	}
	return m
}
