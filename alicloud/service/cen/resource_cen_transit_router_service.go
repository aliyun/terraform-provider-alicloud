package cen

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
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

const transitRouterServiceTypeName = "alicloud_cen_transit_router_service"

// OpenTransitRouterService answers an already-opened error when the account
// has the service opened, so a create on an activated account stays
// idempotent. The Cbn endpoint spells the code "Order.Opened" (observed
// during acceptance testing, 2026-12-14); "ORDER.OPEND" is the legacy
// spelling the sibling data source and other products match on, so both are
// tolerated.
var transitRouterServiceAlreadyOpenedErrors = []string{"ORDER.OPEND", "Order.Opened"}

// CheckTransitRouterService reports these codes while the service is not opened
// for the account; they mark the resource as absent rather than failed.
var transitRouterServiceNotOpenErrors = []string{"USER_NOT_OPEN_TR_SERVICE", "Forbbiden.TransitRouterServiceNotOpen"}

// transitRouterServiceCheckBudget bounds the retry window of a single
// CheckTransitRouterService call, matching the window the data source uses.
const transitRouterServiceCheckBudget = 3 * time.Minute

var (
	_ resource.Resource                = &transitRouterServiceResource{}
	_ resource.ResourceWithImportState = &transitRouterServiceResource{}
)

func NewTransitRouterServiceResource() resource.Resource {
	return &transitRouterServiceResource{}
}

type transitRouterServiceResource struct {
	fwadapt.ResourceBase
}

type transitRouterServiceResourceModel struct {
	Id       types.String   `tfsdk:"id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
	Enabled  types.Bool     `tfsdk:"enabled"`
}

func (r *transitRouterServiceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = transitRouterServiceTypeName
}

func (r *transitRouterServiceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
				Description: "The ID of the resource. It equals the ID of the account that opened the CEN transit router service.",
			},
			"enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the CEN transit router service has been opened for the account.",
			},
		},
	}
}

func (r *transitRouterServiceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan transitRouterServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, 5*time.Minute)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	accountId, err := r.Meta().AccountId()
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: resolving the account ID", transitRouterServiceTypeName),
			errs.WrapErrorf(err, "Creating %s: resolving the account ID", transitRouterServiceTypeName).Error(),
		)
		return
	}

	request := map[string]interface{}{
		"ClientToken": helper.BuildClientToken("OpenTransitRouterService"),
	}

	// One deadline covers the whole create: the open write and the status read
	// both spend from it, and no attempt starts once it has expired.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	// OpenTransitRouterService is guarded by a ClientToken and the service is
	// account-wide, so a retry cannot open it twice; ORDER.OPEND after a retried
	// attempt still means the target state was reached.
	if err := opCtx.Err(); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: operation timeout", transitRouterServiceTypeName),
			fmt.Sprintf("The create budget of %s was exhausted before OpenTransitRouterService could be issued", operationTimeout),
		)
		return
	}
	if _, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPost("Cbn", "2017-09-12", "OpenTransitRouterService", nil, request, false)
	}); err != nil && !errs.IsExpectedErrors(err, transitRouterServiceAlreadyOpenedErrors) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling OpenTransitRouterService", transitRouterServiceTypeName),
			errs.WrapErrorf(err, "Creating %s: calling OpenTransitRouterService", transitRouterServiceTypeName).Error(),
		)
		return
	}

	object, err := r.readService(opCtx, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CheckTransitRouterService", transitRouterServiceTypeName),
			errs.WrapErrorf(err, "Creating %s: calling CheckTransitRouterService", transitRouterServiceTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, transitRouterServiceState(accountId, object, &plan))...)
}

func (r *transitRouterServiceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state transitRouterServiceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.readService(ctx, transitRouterServiceCheckBudget)
	if err != nil {
		if errs.IsExpectedErrors(err, transitRouterServiceNotOpenErrors) {
			// The service is not opened for the account, so nothing described by
			// this resource exists anymore.
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling CheckTransitRouterService", transitRouterServiceTypeName),
			errs.WrapErrorf(err, "Reading %s: calling CheckTransitRouterService", transitRouterServiceTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, transitRouterServiceState(state.Id.ValueString(), object, &state))...)
}

// Update only ever follows a timeouts change, because the resource has no
// configurable argument. enabled is Computed and therefore unknown in that
// plan, so the live service is read back instead of persisting the unknown
// value; the new timeouts are carried over from the plan.
func (r *transitRouterServiceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state transitRouterServiceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.readService(ctx, transitRouterServiceCheckBudget)
	if err != nil {
		if errs.IsExpectedErrors(err, transitRouterServiceNotOpenErrors) {
			// Update must return a non-empty state; removing the resource here
			// would make the framework fail the apply with "Missing Resource
			// State After Update". Read owns the absence during refresh, so the
			// update surfaces the drift and points the user at reconciling it.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: the CEN transit router service is not opened", transitRouterServiceTypeName),
				errs.WrapErrorf(err, "Updating %s: the CEN transit router service is not opened for the account, so the state entry has no remote counterpart left. Run terraform refresh to remove it, then re-create the resource if the service is still needed", transitRouterServiceTypeName).Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling CheckTransitRouterService", transitRouterServiceTypeName),
			errs.WrapErrorf(err, "Updating %s: calling CheckTransitRouterService", transitRouterServiceTypeName).Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, transitRouterServiceState(state.Id.ValueString(), object, &plan))...)
}

// Delete only removes the resource from the Terraform state: the CEN transit
// router service is opened per account and no verified API closes it, so
// destroying the resource leaves the service opened.
func (r *transitRouterServiceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	log.Printf("[WARN] Cannot destroy resource %s. Terraform will remove this resource from the state file, however the CEN transit router service remains opened for the account.", transitRouterServiceTypeName)
}

func (r *transitRouterServiceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// readService calls CheckTransitRouterService and returns its response object.
// The request carries only a ClientToken, the same contract the data source
// uses; callers pass their own retry budget.
func (r *transitRouterServiceResource) readService(ctx context.Context, timeout time.Duration) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"ClientToken": helper.BuildClientToken("CheckTransitRouterService"),
	}
	return helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPost("Cbn", "2017-09-12", "CheckTransitRouterService", nil, request, false)
	})
}

// transitRouterServiceEnabled maps the Enabled field of the Check response
// onto the model. The published API contract declares Enabled as a string
// ("true"), while the SDK surface of the sibling data source treats it as a
// bool; both forms are accepted so the attribute never silently degrades to
// null, and anything else leaves it null.
func transitRouterServiceEnabled(object map[string]interface{}) types.Bool {
	switch v := object["Enabled"].(type) {
	case bool:
		return types.BoolValue(v)
	case string:
		enabled, err := strconv.ParseBool(v)
		if err != nil {
			return types.BoolNull()
		}
		return types.BoolValue(enabled)
	default:
		return types.BoolNull()
	}
}

// transitRouterServiceState maps the Check response object onto the resource
// model. The ID is not part of the response and comes from the caller, and the
// timeouts block is carried over from the prior plan or state.
func transitRouterServiceState(id string, object map[string]interface{}, prior *transitRouterServiceResourceModel) transitRouterServiceResourceModel {
	m := transitRouterServiceResourceModel{
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType,
		})},
		Id:      types.StringValue(id),
		Enabled: transitRouterServiceEnabled(object),
	}
	if prior != nil {
		m.Timeouts = prior.Timeouts
	}
	return m
}
