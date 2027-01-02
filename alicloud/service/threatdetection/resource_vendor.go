package threatdetection

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	threatDetectionVendorTypeName      = "alicloud_threat_detection_vendor"
	threatDetectionVendorWriteTimeout  = 10 * time.Minute
	threatDetectionVendorReadTimeout   = 5 * time.Minute
	threatDetectionVendorCreatePollGap = 2 * time.Second
)

// Read absence confirmation polls ListVendors for the remaining read budget so
// a lagging list cannot make Read drop state for a live vendor. Tests may
// shorten the poll interval.
var threatDetectionVendorAbsencePollInterval = 2 * time.Second

var (
	_ resource.Resource                = &vendorResource{}
	_ resource.ResourceWithImportState = &vendorResource{}
)

func NewVendorResource() resource.Resource {
	return &vendorResource{}
}

type vendorResource struct {
	fwadapt.ResourceBase
}

type vendorResourceModel struct {
	Id         types.String   `tfsdk:"id"`
	VendorName types.String   `tfsdk:"vendor_name"`
	VendorType types.String   `tfsdk:"vendor_type"`
	RoleFor    types.Int64    `tfsdk:"role_for"`
	CreateTime types.Int64    `tfsdk:"create_time"`
	UpdateTime types.Int64    `tfsdk:"update_time"`
	Timeouts   timeouts.Value `tfsdk:"timeouts"`
}

func (r *vendorResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = threatDetectionVendorTypeName
}

func (r *vendorResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Analysis (cloud-siem) Vendor resource.",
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
				Description: "The ID of the vendor (`VendorId`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"vendor_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the vendor.",
			},
			"vendor_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the vendor. Valid values: `preset` and `custom`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"role_for": schema.Int64Attribute{
				Optional:    true,
				Description: "The user ID the administrator switches to when the vendor is read or written. Use the member account's Alibaba Cloud account UID from the Threat Analysis multi-account management member list. A non-zero member user ID is forwarded to the API; `0` means the administrator's own view and is not sent, and is equivalent to omitting this argument. Changing between a member view and the administrator view forces a new resource, because the vendor is only visible in the view that created it.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplaceIf(
						vendorRoleForRequiresReplace,
						"Changing the vendor view forces a new resource",
						"Changing the vendor view forces a new resource",
					),
				},
			},
			"create_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The creation time of the vendor, as a Unix timestamp in milliseconds.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"update_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The last modification time of the vendor, as a Unix timestamp in milliseconds.",
			},
		},
	}
}

func (r *vendorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vendorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, threatDetectionVendorWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(operationTimeout)
	client := r.Meta()

	roleFor := vendorRoleFor(plan)
	request := threatDetectionVendorBaseRequest(client, roleFor)
	request["VendorName"] = plan.VendorName.ValueString()

	id, err := createThreatDetectionVendor(ctx, client, request, remainingUntil(deadline))
	if err != nil && ctx.Err() == nil && threatDetectionVendorCreateOutcomeUnknown(err) {
		// CreateVendor exposes no idempotency token or ownership marker. When the
		// outcome is uncertain the provider cannot prove that a same-name vendor
		// was created by this apply, so it fails closed instead of adopting (and
		// later destroying) an object it does not own.
		err = fmt.Errorf("%v; the CreateVendor outcome is uncertain and a same-name vendor cannot be attributed to this apply; refusing to adopt or delete an unverified vendor", err)
	}
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", threatDetectionVendorTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "CreateVendor", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	// CreateVendor answers synchronously, but ListVendors can lag the new vendor
	// briefly; read it back within the same operation budget before persisting
	// computed attributes.
	object, readErr := r.waitForVendor(ctx, id, plan.VendorName.ValueString(), roleFor, deadline)
	if readErr != nil || object == nil {
		// The vendor exists remotely but could not be described. Persist the
		// identity and configured name as a tainted state so the next apply
		// destroys it instead of orphaning it.
		pending := vendorResourceModel{
			Id:         types.StringValue(id),
			VendorName: plan.VendorName,
			VendorType: types.StringNull(),
			RoleFor:    plan.RoleFor,
			CreateTime: types.Int64Null(),
			UpdateTime: types.Int64Null(),
			Timeouts:   plan.Timeouts,
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, pending)...)
		if readErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: reading the created vendor", threatDetectionVendorTypeName),
				errs.WrapErrorf(readErr, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "ListVendors", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the created vendor", threatDetectionVendorTypeName),
			fmt.Sprintf("cloud-siem returned VendorId %q but ListVendors did not confirm the planned VendorName within %s", id, operationTimeout),
		)
		return
	}

	model := vendorModelFromObject(object, plan)
	model.Id = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vendorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vendorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, threatDetectionVendorReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	roleFor := vendorRoleFor(state)
	readDeadline := time.Now().Add(readTimeout)
	object, err := DescribeThreatDetectionVendor(ctx, r.Meta(), id, roleFor, remainingUntil(readDeadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", threatDetectionVendorTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "ListVendors", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		// Confirm the miss by polling ListVendors over the remaining read budget
		// before dropping state, so a list lag shorter than the configured read
		// timeout does not remove a live vendor from state. Delete waits in the
		// same view until the list stops reporting the vendor; Read keeps
		// confirming absence for the whole read budget before it removes state. A
		// lag longer than the read timeout can still drop state.
		confirm, confirmErr := r.confirmVendorAbsence(ctx, id, roleFor, readDeadline)
		if confirmErr != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s", threatDetectionVendorTypeName),
				errs.WrapErrorf(confirmErr, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "ListVendors", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		if confirm == nil {
			if roleFor != nil {
				resp.Diagnostics.AddWarning(
					fmt.Sprintf("Reading %s", threatDetectionVendorTypeName),
					fmt.Sprintf("cloud-siem vendor %q is no longer reported in the role_for %d view; it has been removed from state", id, *roleFor),
				)
			}
			resp.State.RemoveResource(ctx)
			return
		}
		object = confirm
	}

	model := vendorModelFromObject(object, state)
	model.Id = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vendorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vendorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, threatDetectionVendorWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(operationTimeout)
	client := r.Meta()
	id := state.Id.ValueString()

	// role_for is Optional; vendorRoleFor omits a null or zero value and forwards
	// only a non-zero member user ID.
	roleFor := vendorRoleFor(plan)
	request := threatDetectionVendorBaseRequest(client, roleFor)
	request["VendorId"] = id
	request["VendorName"] = plan.VendorName.ValueString()

	// A change between an omitted role_for and an explicit 0 keeps the same
	// administrator view, so there is nothing to write; only a vendor_name
	// change sends UpdateVendor.
	if plan.VendorName.ValueString() != state.VendorName.ValueString() {
		if err := updateThreatDetectionVendor(ctx, client, request, remainingUntil(deadline)); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s", threatDetectionVendorTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "UpdateVendor", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
	}

	// ListVendors can lag the update briefly and may still serve the pre-update
	// name. Wait until the listed entry reflects the planned name; if it never
	// does, fail while keeping the previous state instead of writing a stale
	// name that would produce an inconsistent result after apply.
	object, err := r.waitForVendor(ctx, id, plan.VendorName.ValueString(), roleFor, deadline)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back the vendor", threatDetectionVendorTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "ListVendors", errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading back the vendor", threatDetectionVendorTypeName),
			fmt.Sprintf("UpdateVendor succeeded for %q but ListVendors did not confirm the planned VendorName within %s; the previous state is preserved", id, operationTimeout),
		)
		return
	}

	model := vendorModelFromObject(object, plan)
	model.Id = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vendorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vendorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, threatDetectionVendorWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(operationTimeout)
	client := r.Meta()
	id := state.Id.ValueString()

	roleFor := vendorRoleFor(state)
	// DeleteVendor is issued directly: a ListVendors miss does not prove the
	// vendor is gone (the list can lag), so a pre-check would risk leaking the
	// remote object. DeleteVendor answers a missing vendor with HTTP 400 (error
	// code 400 / InvalidParameter, locate_v); only that answer, once ListVendors
	// confirms the vendor is absent in this view, is treated as an idempotent
	// delete. Every other delete error is surfaced unchanged.
	request := threatDetectionVendorBaseRequest(client, roleFor)
	request["VendorId"] = id
	request["VendorName"] = state.VendorName.ValueString()

	if err := deleteThreatDetectionVendor(ctx, client, request, remainingUntil(deadline)); err != nil {
		if !threatDetectionVendorDeleteAbsent(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s", threatDetectionVendorTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "DeleteVendor", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		object, confirmErr := DescribeThreatDetectionVendor(ctx, r.Meta(), id, roleFor, remainingUntil(deadline))
		if confirmErr != nil || object != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s", threatDetectionVendorTypeName),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, threatDetectionVendorTypeName, "DeleteVendor", errs.AlibabaCloudSdkGoERROR).Error(),
			)
			return
		}
		return
	}

	// ListVendors can lag DeleteVendor, so return only once the list no longer
	// reports the vendor. A timeout keeps the resource in state so destroy can
	// be retried instead of dropping a live remote vendor.
	if err := r.waitForVendorAbsence(ctx, id, roleFor, deadline); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the vendor to disappear", threatDetectionVendorTypeName),
			err.Error(),
		)
		return
	}
}

func (r *vendorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, roleFor, err := parseVendorImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Importing %s", threatDetectionVendorTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	if roleFor != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("role_for"), *roleFor)...)
	}
}

// parseVendorImportID accepts "<VendorId>" for the administrator view (role_for
// stays unset) or "<VendorId>:<RoleFor>" for a vendor created in a member view.
// ":0" records the explicit administrator view used by configurations that set
// `role_for = 0`, so importing it produces no configuration drift.
func parseVendorImportID(raw string) (string, *int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil, fmt.Errorf("import id must be <VendorId> or <VendorId>:<RoleFor>")
	}
	id, roleText, hasRole := strings.Cut(value, ":")
	id = strings.TrimSpace(id)
	if id == "" {
		return "", nil, fmt.Errorf("import id must include a VendorId")
	}
	if !hasRole {
		return id, nil, nil
	}
	roleText = strings.TrimSpace(roleText)
	role, err := strconv.ParseInt(roleText, 10, 64)
	if err != nil || role < 0 {
		return "", nil, fmt.Errorf("import id role_for %q must be a non-negative integer", roleText)
	}
	return id, &role, nil
}

// vendorEffectiveRoleFor maps role_for onto the view the API sees: omitted and
// zero both select the administrator's own view.
func vendorEffectiveRoleFor(value types.Int64) int64 {
	if value.IsNull() || value.IsUnknown() {
		return 0
	}
	return value.ValueInt64()
}

// vendorRoleForReplacementRequired reports whether moving between the planned
// and prior role_for changes the API view. Omitted and zero are the same
// administrator view, so switching between them never replaces the vendor.
func vendorRoleForReplacementRequired(state, plan types.Int64) bool {
	if state.IsUnknown() || plan.IsUnknown() {
		return true
	}
	return vendorEffectiveRoleFor(state) != vendorEffectiveRoleFor(plan)
}

func vendorRoleForRequiresReplace(_ context.Context, req planmodifier.Int64Request, resp *int64planmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = vendorRoleForReplacementRequired(req.StateValue, req.PlanValue)
}

// confirmVendorAbsence polls ListVendors until the vendor reappears or the whole
// read budget elapses without reporting it. A list lag shorter than the
// configured read timeout therefore does not make Read drop state for a live
// vendor, including the identity persisted when a successful Create could not
// yet be read back; the confirmation window grows with timeouts.read because it
// is the remaining read budget itself. A lag longer than the read timeout can
// still drop state.
func (r *vendorResource) confirmVendorAbsence(ctx context.Context, id string, roleFor *int64, deadline time.Time) (map[string]interface{}, error) {
	timeout := remainingUntil(deadline)
	if timeout <= 0 {
		return nil, fmt.Errorf("cloud-siem vendor %q: the read budget expired before its absence could be confirmed", id)
	}
	// The state machine is allowed one more poll interval than the read budget so
	// the last observation can report Absence without issuing another API call.
	stateConf := helper.BuildStateConf(
		[]string{"Pending"},
		[]string{"Found", "Absent"},
		timeout+2*threatDetectionVendorAbsencePollInterval,
		0,
		func() (interface{}, string, error) {
			if !time.Now().Before(deadline) {
				// Absence persisted for the whole read budget.
				return "Absent", "Absent", nil
			}
			object, err := DescribeThreatDetectionVendor(ctx, r.Meta(), id, roleFor, remainingUntil(deadline))
			if err != nil {
				return nil, "", err
			}
			if object != nil {
				return object, "Found", nil
			}
			return false, "Pending", nil
		},
	)
	stateConf.PollInterval = threatDetectionVendorAbsencePollInterval
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	if object, ok := result.(map[string]interface{}); ok {
		return object, nil
	}
	return nil, nil
}

// threatDetectionVendorDeleteAbsent reports a DeleteVendor HTTP 400 answer, the
// status the service returns for a vendor that is already gone (error code 400
// or InvalidParameter, locate_v). Callers must still confirm absence through
// ListVendors before treating the delete as complete, so a 400 raised for a
// vendor that still exists is surfaced unchanged.
func threatDetectionVendorDeleteAbsent(err error) bool {
	for err != nil {
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			if tea.IntValue(sdkErr.StatusCode) != 400 {
				return false
			}
			code := strings.TrimSpace(tea.StringValue(sdkErr.Code))
			return code == "" || strings.EqualFold(code, "InvalidParameter") || code == "400"
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
			err = unwrapper.Unwrap()
			continue
		}
		return false
	}
	return false
}

// waitForVendor polls ListVendors until the vendor is visible with the expected
// name (when one is given) or the operation budget expires.
func (r *vendorResource) waitForVendor(ctx context.Context, id, expectedName string, roleFor *int64, deadline time.Time) (map[string]interface{}, error) {
	timeout := remainingUntil(deadline)
	if timeout <= 0 {
		return nil, fmt.Errorf("cloud-siem vendor %q: the operation budget expired before ListVendors confirmed it", id)
	}
	stateConf := helper.BuildStateConf(
		[]string{"Pending"},
		[]string{"Found"},
		timeout,
		0,
		func() (interface{}, string, error) {
			object, err := DescribeThreatDetectionVendor(ctx, r.Meta(), id, roleFor, remainingUntil(deadline))
			if err != nil {
				return nil, "", err
			}
			if object != nil && threatDetectionVendorMatchesName(object, expectedName) {
				return object, "Found", nil
			}
			// StateChangeConf treats a nil result as NotFound, so pending returns
			// a non-nil placeholder to keep waiting for the full operation budget.
			return false, "Pending", nil
		},
	)
	stateConf.PollInterval = threatDetectionVendorCreatePollGap
	result, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := result.(map[string]interface{})
	return object, nil
}

// waitForVendorAbsence polls ListVendors until the vendor is no longer reported
// or the operation budget expires. ListVendors can lag DeleteVendor, so an
// entry that still reports the vendor after the delete is treated as pending
// instead of a finished delete.
func (r *vendorResource) waitForVendorAbsence(ctx context.Context, id string, roleFor *int64, deadline time.Time) error {
	timeout := remainingUntil(deadline)
	if timeout <= 0 {
		return fmt.Errorf("cloud-siem vendor %q: the operation budget expired before its absence could be confirmed with ListVendors", id)
	}
	// An empty target set marks absence: StateChangeConf completes when Refresh
	// returns a nil result, which is the SDK convention for a deleted object.
	stateConf := helper.BuildStateConf(
		[]string{"Present"},
		[]string{},
		timeout,
		0,
		func() (interface{}, string, error) {
			object, err := DescribeThreatDetectionVendor(ctx, r.Meta(), id, roleFor, remainingUntil(deadline))
			if err != nil {
				return nil, "", err
			}
			if object == nil {
				return nil, "", nil
			}
			return object, "Present", nil
		},
	)
	stateConf.PollInterval = threatDetectionVendorCreatePollGap
	if _, err := stateConf.WaitForStateContext(ctx); err != nil {
		return fmt.Errorf("cloud-siem vendor %q: waiting for ListVendors to confirm its absence: %s", id, err)
	}
	return nil
}

// threatDetectionVendorCreateOutcomeUnknown reports failures that cannot prove
// the service rejected the create. Decoded 4xx and business errors are definite;
// 5xx, post-send cancellation and observation timeouts leave the outcome
// unknown; the shared not-sent sentinel makes pre-transport cancellation a
// definite failure. Unknown outcomes fail closed: the diagnostic records the
// attribution gap and no same-name vendor is adopted or destroyed.
func threatDetectionVendorCreateOutcomeUnknown(err error) bool {
	for err != nil {
		if errors.Is(err, errVendorCreateMissingID) {
			return true
		}
		if errors.Is(err, tfclient.ErrRpcRequestNotSent) {
			return false
		}
		if errors.Is(err, tfclient.ErrRpcRejectedResponse) {
			return false
		}
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			status := tea.IntValue(sdkErr.StatusCode)
			return status >= 500 && status < 600
		}
		var opErr *net.OpError
		if errors.As(err, &opErr) {
			if opErr.Op == "dial" || opErr.Op == "lookup" {
				// A dial or lookup failure happens before the request is sent, so
				// the service cannot have created the vendor.
				return false
			}
			// Read/write failures happen after the request may have been sent.
			return true
		}
		if vendorPreSendTransportFailure(err) {
			return false
		}
		if errors.Is(err, tfclient.ErrUnreadableResponse) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || errors.Is(err, io.EOF) {
			return true
		}
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return true
		}
		if e, ok := err.(*errs.ComplexError); ok {
			err = e.Cause
			continue
		}
		return strings.Contains(strings.ToLower(err.Error()), "timeout while waiting for state to become")
	}
	return false
}

// vendorPreSendTransportFailure reports connection-setup failures that happen
// before any HTTP request is written: DNS resolution, TLS handshake and
// certificate verification, and plain dial errors. The service cannot have
// created a vendor in these cases.
func vendorPreSendTransportFailure(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return true
	}
	var recordHeaderErr tls.RecordHeaderError
	if errors.As(err, &recordHeaderErr) {
		return true
	}
	var unknownAuthorityErr x509.UnknownAuthorityError
	if errors.As(err, &unknownAuthorityErr) {
		return true
	}
	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return true
	}
	var certificateInvalidErr x509.CertificateInvalidError
	if errors.As(err, &certificateInvalidErr) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "tls handshake timeout")
}

func threatDetectionVendorMatchesName(object map[string]interface{}, expectedName string) bool {
	if expectedName == "" {
		return true
	}
	return threatDetectionVendorString(object["VendorName"]) == expectedName
}

// vendorRoleFor converts the Optional role_for into a request pointer. Sending
// RoleFor=0 is rejected by the service (real-account ListVendors and
// CreateVendor probes return HTTP 400 "The operation is forbidden as no
// permission."), so zero means "stay in the administrator's own view" and the
// field is omitted; a non-zero member user ID is forwarded as-is.
func vendorRoleFor(model vendorResourceModel) *int64 {
	if model.RoleFor.IsNull() || model.RoleFor.IsUnknown() {
		return nil
	}
	value := model.RoleFor.ValueInt64()
	if value == 0 {
		return nil
	}
	return &value
}

// vendorModelFromObject maps a ListVendors entry onto the resource model.
// role_for is request-only and never returned by the API, so the value already
// managed in state or plan is preserved.
func vendorModelFromObject(object map[string]interface{}, previous vendorResourceModel) vendorResourceModel {
	model := vendorResourceModel{
		VendorName: previous.VendorName,
		RoleFor:    previous.RoleFor,
		Timeouts:   previous.Timeouts,
	}
	if name := threatDetectionVendorString(object["VendorName"]); name != "" {
		model.VendorName = types.StringValue(name)
	}
	// Computed attributes carry UseStateForUnknown plan modifiers, so their plan
	// value can be a known prior value. Writing null for a field the response
	// omits would fail with "Provider produced inconsistent result after apply",
	// so keep the previous known value and only fall back to null when the prior
	// value was unknown or absent.
	if vendorType := threatDetectionVendorString(object["VendorType"]); vendorType != "" {
		model.VendorType = types.StringValue(vendorType)
	} else if !previous.VendorType.IsNull() && !previous.VendorType.IsUnknown() {
		model.VendorType = previous.VendorType
	} else {
		model.VendorType = types.StringNull()
	}
	if createTime, ok := object["CreateTime"]; ok && createTime != nil {
		model.CreateTime = types.Int64Value(threatDetectionVendorInt64(createTime))
	} else if !previous.CreateTime.IsNull() && !previous.CreateTime.IsUnknown() {
		model.CreateTime = previous.CreateTime
	} else {
		model.CreateTime = types.Int64Null()
	}
	if updateTime, ok := object["UpdateTime"]; ok && updateTime != nil {
		model.UpdateTime = types.Int64Value(threatDetectionVendorInt64(updateTime))
	} else if !previous.UpdateTime.IsNull() && !previous.UpdateTime.IsUnknown() {
		model.UpdateTime = previous.UpdateTime
	} else {
		model.UpdateTime = types.Int64Null()
	}
	return model
}
