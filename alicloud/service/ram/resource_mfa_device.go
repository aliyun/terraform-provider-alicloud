package ram

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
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
	mfaDeviceTypeName = "alicloud_ram_mfa_device"

	mfaDeviceReadTimeout            = 2 * time.Minute
	mfaDeviceWriteTimeout           = 5 * time.Minute
	mfaDeviceDeleteTimeout          = 5 * time.Minute
	mfaDeviceVisibilityPollInterval = 2 * time.Second
	mfaDeviceMaxListPages           = 1000
	mfaDeviceProduct                = "Ram"
	mfaDeviceVersion                = "2015-05-01"
	mfaDeviceNotFoundErrorCode      = "EntityNotExist.VirtualMFADevice"
	mfaDeviceCreateAction           = "CreateVirtualMFADevice"
	mfaDeviceListAction             = "ListVirtualMFADevices"
	mfaDeviceDeleteAction           = "DeleteVirtualMFADevice"
	mfaDeviceSerialNumberField      = "SerialNumber"
	mfaDeviceVirtualDeviceNameField = "VirtualMFADeviceName"
	mfaDeviceActivateDateField      = "ActivateDate"
	mfaDeviceVirtualMFADevicesField = "VirtualMFADevices"
	mfaDeviceVirtualMFADeviceField  = "VirtualMFADevice"
	mfaDevicePendingIdPrefix        = "mfa-device-name:"
)

var (
	_ resource.Resource                = &mfaDeviceResource{}
	_ resource.ResourceWithImportState = &mfaDeviceResource{}

	// mfaDeviceNameRegex matches the documented device name charset: letters,
	// digits, periods and hyphens.
	mfaDeviceNameRegex = regexp.MustCompile(`^[A-Za-z0-9.-]+$`)
)

func NewMFADeviceResource() resource.Resource {
	return &mfaDeviceResource{}
}

type mfaDeviceResource struct {
	fwadapt.ResourceBase
}

type mfaDeviceResourceModel struct {
	Id                   types.String   `tfsdk:"id"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
	VirtualMFADeviceName types.String   `tfsdk:"virtual_mfa_device_name"`
	ActivateDate         types.String   `tfsdk:"activate_date"`
}

func (r *mfaDeviceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = mfaDeviceTypeName
}

func (r *mfaDeviceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a RAM virtual MFA device resource. The device is created with CreateVirtualMFADevice and " +
			"identified by its serial number, which is also the resource ID. Only unbound devices are managed here: " +
			"binding the device to a RAM user is outside this resource's lifecycle. The TOTP seed and provisioning QR code " +
			"returned by CreateVirtualMFADevice are secret material: they are neither exposed as attributes nor stored in state.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource, which is the serial number of the virtual MFA device, for example `acs:ram::<account_id>:mfa/<device_name>`. It temporarily records `mfa-device-name:<device_name>` while a created device is not yet visible in the list, and Read resolves it to the serial number once the device is listed.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"virtual_mfa_device_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the virtual MFA device. The name must be 1 to 64 characters in length and can contain letters, digits, periods (.) and hyphens (-). The name is set at creation and cannot be changed; changing it forces replacement.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					stringvalidator.RegexMatches(mfaDeviceNameRegex, "must contain only letters, digits, periods (.) and hyphens (-)"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"activate_date": schema.StringAttribute{
				Computed:    true,
				Description: "The activation time of the MFA device, in RFC 3339 format. It is empty until the device is bound to a RAM user and activated.",
			},
		},
	}
}

func (r *mfaDeviceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan mfaDeviceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, mfaDeviceWriteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	// One operation deadline covers the write, any reconciliation read and the
	// visibility wait.
	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()

	name := plan.VirtualMFADeviceName.ValueString()
	request := map[string]interface{}{mfaDeviceVirtualDeviceNameField: name}
	// RetryWithPolicy returns the bare operation context error when a retryable
	// refusal (for example throttling) exhausts the budget, and also when it
	// abandons an attempt that is still in flight. Track every dispatched and
	// returned attempt so the outcome is classified from what the service
	// actually answered and whether an attempt was left in flight.
	var attempts mfaDeviceCreateAttempts
	response, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		attempts.start()
		attempt, callErr := r.Meta().RpcPostWithContext(opCtx, mfaDeviceProduct, mfaDeviceVersion, mfaDeviceCreateAction, nil, request)
		attempts.finish(callErr)
		return attempt, callErr
	})
	if err != nil {
		dispatched, attemptAbandoned, finalAttemptErr := attempts.snapshot()
		detail := errs.WrapErrorf(err, errs.DefaultErrorMsg, mfaDeviceTypeName, mfaDeviceCreateAction, err).Error()
		switch {
		case dispatched > 0 && mfaDeviceCreateOutcomeUnknown(err, finalAttemptErr, attemptAbandoned):
			// The request may have been applied even though its response was
			// lost. Ownership of a device found by name cannot be proven from an
			// unknown outcome: a device with the same name may have appeared from
			// another actor during the create, and adopting it would let a later
			// replace destroy a device this resource did not create. Wait with
			// the bounded visibility poll only to point the user at an existing
			// device for an intentional import; never record it in state.
			reconcileCtx := opCtx
			reconcileCancel := func() {}
			if opCtx.Err() != nil {
				reconcileCtx, reconcileCancel = context.WithTimeout(ctx, operationTimeout)
			}
			reconcileDeadline, _ := reconcileCtx.Deadline()
			existing, lookupErr := waitMFADeviceByName(reconcileCtx, r.Meta(), name, time.Until(reconcileDeadline))
			reconcileCancel()
			if lookupErr == nil && existing != nil {
				if serialNumber := mfaDeviceStringField(existing, mfaDeviceSerialNumberField); serialNumber != "" {
					detail = fmt.Sprintf("%s\n%s", detail, mfaDeviceImportGuidance(name, serialNumber))
				}
			} else if lookupErr != nil {
				detail = fmt.Sprintf("%s\nThe device could not be confirmed visible by name after the failure: %v", detail, lookupErr)
			}
		default:
			// An explicit refusal (for example EntityAlreadyExists.VirtualMFADevice
			// or a permission error) proves this request did not create anything.
			// Do not adopt an existing device into this state; point the user at
			// the existing serial for an intentional import instead.
			lookupCtx := opCtx
			lookupCancel := func() {}
			if opCtx.Err() != nil {
				lookupCtx, lookupCancel = context.WithTimeout(ctx, mfaDeviceReadTimeout)
			}
			existing, lookupErr := findMFADeviceByName(lookupCtx, r.Meta(), name)
			lookupCancel()
			if lookupErr == nil && existing != nil {
				if serialNumber := mfaDeviceStringField(existing, mfaDeviceSerialNumberField); serialNumber != "" {
					detail = fmt.Sprintf("%s\n%s", detail, mfaDeviceImportGuidance(name, serialNumber))
				}
			} else if lookupErr != nil {
				detail = fmt.Sprintf("%s\nThe device could not be looked up by name after the failure: %v", detail, lookupErr)
			}
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", mfaDeviceTypeName, mfaDeviceCreateAction),
			detail,
		)
		return
	}

	serialNumber := mfaDeviceSerialNumberFromCreateResponse(response)
	if serialNumber == "" {
		// The server accepted the request but the response carried no usable
		// identity. Record a name-based pending identity immediately so an
		// accepted device is never left untracked, then refine it to the listed
		// serial number once the device becomes visible. The identity stays
		// pending while the device is missing from the list, so Read keeps the
		// state until it can be resolved instead of treating a single list miss
		// as a deleted device.
		detail := fmt.Sprintf("The response did not carry a %s.SerialNumber value", mfaDeviceVirtualMFADeviceField)
		plan.Id = types.StringValue(mfaDevicePendingId(name))
		plan.ActivateDate = types.StringNull()
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		if resp.Diagnostics.HasError() {
			return
		}
		existing, lookupErr := waitMFADeviceByName(opCtx, r.Meta(), name, time.Until(deadline))
		if lookupErr == nil && existing != nil {
			detail = recordFoundMFADeviceState(ctx, resp, &plan, existing, name, detail)
		} else if lookupErr != nil {
			detail = fmt.Sprintf("%s\nThe device could not be confirmed visible by name after the response: %v", detail, lookupErr)
		}
		if pendingName, pending := mfaDevicePendingName(plan.Id.ValueString()); pending {
			detail = fmt.Sprintf("%s\nThe device identity %s is recorded in this resource's state and will be resolved to the serial number of device %q once %s lists it.", detail, plan.Id.ValueString(), pendingName, mfaDeviceListAction)
		} else {
			detail = fmt.Sprintf("%s\nThe device identity %s is recorded in this resource's state so a device accepted by the service is not left unmanaged.", detail, plan.Id.ValueString())
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", mfaDeviceTypeName, mfaDeviceCreateAction),
			detail,
		)
		return
	}
	// The create response carries the TOTP seed (Base32StringSeed) and the
	// provisioning QR code. They are secrets of the newly created credential and
	// are deliberately not logged or written to state.
	logs.AddDebug(mfaDeviceCreateAction, map[string]interface{}{mfaDeviceSerialNumberField: serialNumber}, request)

	// Persist a name-based pending identity as soon as the server confirms the
	// create. The list API is eventually consistent after a write, so the device
	// may not be visible yet; Read and Delete resolve the pending identity by
	// device name and the listed serial number replaces it once the device is
	// visible, so a device accepted by the service is never dropped from state
	// while it is still missing from ListVirtualMFADevices.
	plan.Id = types.StringValue(mfaDevicePendingId(name))
	plan.ActivateDate = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.waitMFADeviceVisible(opCtx, serialNumber, time.Until(deadline))
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", mfaDeviceTypeName, mfaDeviceListAction),
			fmt.Sprintf("%s\nThe pending identity %s is kept in this resource's state so the created device %s stays tracked until %s lists it.", errs.WrapErrorf(err, errs.DefaultErrorMsg, mfaDeviceTypeName, mfaDeviceListAction, err).Error(), mfaDevicePendingId(name), serialNumber, mfaDeviceListAction),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling %s", mfaDeviceTypeName, mfaDeviceCreateAction),
			fmt.Sprintf("The virtual MFA device %s was created and its pending identity %s is recorded in state; it is not yet visible through %s, and Read resolves the identity to the serial number once the device is listed", serialNumber, mfaDevicePendingId(name), mfaDeviceListAction),
		)
		return
	}

	plan.Id = types.StringValue(serialNumber)
	plan.ActivateDate = mfaDeviceString(object, mfaDeviceActivateDateField)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// recordFoundMFADeviceState writes an existing device identity into state and
// appends guidance to detail. When the device map carries no usable serial
// number it leaves state untouched and returns detail unchanged.
func recordFoundMFADeviceState(ctx context.Context, resp *resource.CreateResponse, plan *mfaDeviceResourceModel, device map[string]interface{}, name, detail string) string {
	serialNumber, activateDate, ok := mfaDeviceFoundState(device)
	if !ok {
		return detail
	}
	plan.Id = types.StringValue(serialNumber)
	plan.ActivateDate = activateDate
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	return fmt.Sprintf("%s\n%s", detail, mfaDeviceFoundMessage(name, serialNumber))
}

// mfaDeviceFoundState derives the resource identity and activation time from a
// listed device. ok is false when the device carries no usable serial number.
func mfaDeviceFoundState(device map[string]interface{}) (serialNumber string, activateDate types.String, ok bool) {
	serialNumber = mfaDeviceStringField(device, mfaDeviceSerialNumberField)
	if serialNumber == "" {
		return "", types.StringNull(), false
	}
	return serialNumber, mfaDeviceString(device, mfaDeviceActivateDateField), true
}

func (r *mfaDeviceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state mfaDeviceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, mfaDeviceReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	serialNumber := state.Id.ValueString()
	if pendingName, pending := mfaDevicePendingName(serialNumber); pending {
		// The create was accepted but the device is not confirmed visible yet;
		// resolve the pending name identity to the listed serial number once the
		// device is visible, and keep the state while it is still missing from
		// the list.
		object, err := findMFADeviceByName(readCtx, r.Meta(), pendingName)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", mfaDeviceTypeName, mfaDeviceListAction),
				errs.WrapErrorf(err, errs.DefaultErrorMsg, mfaDeviceTypeName, mfaDeviceListAction, err).Error(),
			)
			return
		}
		if object == nil {
			if state.VirtualMFADeviceName.IsNull() || state.VirtualMFADeviceName.IsUnknown() {
				state.VirtualMFADeviceName = types.StringValue(pendingName)
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resolvedSerialNumber, activateDate, ok := mfaDeviceFoundState(object)
		if !ok {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: calling %s", mfaDeviceTypeName, mfaDeviceListAction),
				fmt.Sprintf("The virtual MFA device named %q was listed without a usable serial number", pendingName),
			)
			return
		}
		state.Id = types.StringValue(resolvedSerialNumber)
		state.VirtualMFADeviceName = types.StringValue(pendingName)
		state.ActivateDate = activateDate
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}
	object, err := getMFADevice(readCtx, r.Meta(), serialNumber)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling %s", mfaDeviceTypeName, mfaDeviceListAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, mfaDeviceTypeName, mfaDeviceListAction, err).Error(),
		)
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	// ListVirtualMFADevices does not return the device name. Keep the configured
	// name from state; only fill it from the serial number when it is absent,
	// which is the case right after a plain import.
	if state.VirtualMFADeviceName.IsNull() || state.VirtualMFADeviceName.IsUnknown() {
		state.VirtualMFADeviceName = types.StringValue(mfaDeviceName(serialNumber))
	}
	state.ActivateDate = mfaDeviceString(object, mfaDeviceActivateDateField)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update is required by the resource.Resource interface. virtual_mfa_device_name
// forces replacement and every other attribute is computed, so the only
// reachable in-place update is a change to the local timeouts block. That
// case applies the planned timeouts and keeps the existing device identity
// without calling any remote update API; any attempted in-place change of the
// device name is reported as an error instead of being silently ignored.
func (r *mfaDeviceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan mfaDeviceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state mfaDeviceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.VirtualMFADeviceName.Equal(state.VirtualMFADeviceName) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s is not supported", mfaDeviceTypeName),
			"virtual_mfa_device_name can only be changed by replacing the resource, so an in-place update must not change the device name.",
		)
		return
	}
	state.Timeouts = plan.Timeouts
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *mfaDeviceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state mfaDeviceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, mfaDeviceDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	deadline, _ := opCtx.Deadline()
	serialNumber := state.Id.ValueString()
	if pendingName, pending := mfaDevicePendingName(serialNumber); pending {
		// Resolve the pending name identity to the listed serial number so the
		// created device is deleted. A single list miss does not prove the
		// accepted device is absent, so wait with half the delete budget and,
		// when it still is not visible, fall back to the deterministic serial
		// derived from the account ID and device name: DeleteVirtualMFADevice
		// then converges on EntityNotExist.VirtualMFADevice when the device is
		// already gone, instead of blocking destroy forever.
		waitTimeout := time.Until(deadline) / 2
		device, waitErr := waitMFADeviceByName(opCtx, r.Meta(), pendingName, waitTimeout)
		if waitErr != nil {
			derivedSerialNumber, deriveErr := mfaDeviceResolveSerialNumber(opCtx, r.Meta(), pendingName)
			if deriveErr != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Deleting %s: calling %s", mfaDeviceTypeName, mfaDeviceListAction),
					fmt.Sprintf("The virtual MFA device named %q with pending identity %s is not visible in %s and its serial number could not be derived from the account ID; the pending identity is kept in state: wait: %v; derive: %v", pendingName, serialNumber, mfaDeviceListAction, waitErr, deriveErr),
				)
				return
			}
			serialNumber = derivedSerialNumber
		} else {
			resolvedSerialNumber, _, ok := mfaDeviceFoundState(device)
			if !ok {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Deleting %s: calling %s", mfaDeviceTypeName, mfaDeviceListAction),
					fmt.Sprintf("The virtual MFA device named %q was not listed with a usable serial number; the pending identity is kept in state", pendingName),
				)
				return
			}
			serialNumber = resolvedSerialNumber
		}
	}
	request := map[string]interface{}{mfaDeviceSerialNumberField: serialNumber}
	_, err := helper.RetryWithPolicy(opCtx, time.Until(deadline), helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RpcPostWithContext(opCtx, mfaDeviceProduct, mfaDeviceVersion, mfaDeviceDeleteAction, nil, request)
	})
	if err != nil && !isMFADeviceNotExist(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling %s", mfaDeviceTypeName, mfaDeviceDeleteAction),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, mfaDeviceTypeName, mfaDeviceDeleteAction, err).Error(),
		)
		return
	}
}

func (r *mfaDeviceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.HasPrefix(req.ID, mfaDevicePendingIdPrefix) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", mfaDeviceTypeName),
			fmt.Sprintf("The ID %q is an internal pending identity recorded while a created device is not yet visible in %s and cannot be imported. Import the device by its serial number instead, for example acs:ram::<account_id>:mfa/<device_name>.", req.ID, mfaDeviceListAction),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// mfaDeviceCreateResultUnknown reports whether a failed Create may still have
// been applied on the service. Explicit refusals (4xx business errors, 3xx
// rejections and requests that were never sent) prove nothing was created;
// transport failures, undecodable responses, timeouts and 5xx answers do not.
func mfaDeviceCreateResultUnknown(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, tfclient.ErrRpcRejectedResponse) || errors.Is(err, tfclient.ErrRpcRequestNotSent) {
		return false
	}
	if errors.Is(err, tfclient.ErrUnreadableResponse) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	switch helper.ClassifyRetryError(err, nil) {
	case helper.RetryClassTransientInfra, helper.RetryClassServer5xx, helper.RetryClassCustom:
		return true
	default:
		return false
	}
}

// mfaDeviceCreateAttempts tracks the attempts dispatched to RetryWithPolicy.
// A call that is still in flight when the operation context ends is abandoned
// by RetryWithPolicy and its result never observed, so the count of returned
// attempts is what tells an abandoned write apart from a completed refusal.
type mfaDeviceCreateAttempts struct {
	mu         sync.Mutex
	dispatched int
	returned   int
	lastErr    error
}

func (a *mfaDeviceCreateAttempts) start() {
	a.mu.Lock()
	a.dispatched++
	a.mu.Unlock()
}

func (a *mfaDeviceCreateAttempts) finish(err error) {
	a.mu.Lock()
	a.returned++
	a.lastErr = err
	a.mu.Unlock()
}

func (a *mfaDeviceCreateAttempts) snapshot() (dispatched int, abandoned bool, lastErr error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.dispatched, a.dispatched > a.returned, a.lastErr
}

// mfaDeviceCreateOutcomeUnknown classifies the overall Create failure. An
// attempt abandoned in flight when the operation context ended may have been
// applied on the service even though its result was never observed, so the
// outcome is unknown regardless of how earlier attempts were refused. Only
// when every dispatched attempt completed with an explicit refusal does the
// last refusal prove nothing was created.
func mfaDeviceCreateOutcomeUnknown(err, lastAttemptErr error, attemptAbandoned bool) bool {
	if !mfaDeviceCreateResultUnknown(err) {
		return false
	}
	if attemptAbandoned {
		return true
	}
	if lastAttemptErr != nil &&
		(errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) &&
		!mfaDeviceCreateResultUnknown(lastAttemptErr) {
		return false
	}
	return true
}

// mfaDevicePendingId returns the name-based placeholder identity recorded in
// state when a create is accepted but the device is not yet visible in
// ListVirtualMFADevices. Read and Delete resolve it by device name once the
// device becomes visible.
func mfaDevicePendingId(name string) string {
	return mfaDevicePendingIdPrefix + name
}

// mfaDevicePendingName extracts the device name from a pending identity.
func mfaDevicePendingName(id string) (string, bool) {
	if !strings.HasPrefix(id, mfaDevicePendingIdPrefix) {
		return "", false
	}
	name := strings.TrimPrefix(id, mfaDevicePendingIdPrefix)
	if name == "" {
		return "", false
	}
	return name, true
}

// mfaDeviceSerialNumberForName builds the deterministic serial number the
// service assigns to a virtual MFA device: acs:ram::<accountId>:mfa/<name>.
// Delete uses it to address a device whose pending name identity never becomes
// visible in the list.
func mfaDeviceSerialNumberForName(accountId, name string) (string, error) {
	if accountId == "" || name == "" {
		return "", fmt.Errorf("cannot derive the virtual MFA device serial number without both the account ID and the device name")
	}
	return fmt.Sprintf("acs:ram::%s:mfa/%s", accountId, name), nil
}

// mfaDeviceResolveSerialNumber derives the serial number for name from the
// caller account ID under ctx, used by Delete when the pending identity is not
// visible. The account ID is normally cached in the client, so this usually
// avoids any request.
func mfaDeviceResolveSerialNumber(ctx context.Context, client *tfclient.AliyunClient, name string) (string, error) {
	accountId, err := client.AccountIdWithContext(ctx)
	if err != nil {
		return "", err
	}
	return mfaDeviceSerialNumberForName(accountId, name)
}

// mfaDeviceImportGuidance tells the user how to take over an MFA device that
// already exists under a name this configuration tried to create.
func mfaDeviceImportGuidance(name, serialNumber string) string {
	return fmt.Sprintf("A virtual MFA device named %q already exists with serial number %s. Import it with `terraform import alicloud_ram_mfa_device.<resource_name> %s` to manage it instead of creating it again.",
		name, serialNumber, serialNumber)
}

// mfaDeviceFoundMessage tells the user that the device whose name was created
// by a 2xx response without a serial number has been recorded in state and how
// to manage it explicitly.
func mfaDeviceFoundMessage(name, serialNumber string) string {
	return fmt.Sprintf("A virtual MFA device named %q exists with serial number %s, and that serial number has been recorded in this resource's state because CreateVirtualMFADevice returned a successful response without a serial number. If apply marks the resource tainted, the next apply replaces it; to manage the existing device without replacement, remove it from state with `terraform state rm alicloud_ram_mfa_device.<resource_name>` and import it explicitly with `terraform import alicloud_ram_mfa_device.<resource_name> %s`.",
		name, serialNumber, serialNumber)
}

// isMFADeviceNotExist reports whether err means the virtual MFA device is
// already gone, so a repeated delete is treated as done. Only an exact match on
// the service's absence code proves that: errs.IsExpectedErrors also matches
// prefix codes and the code text inside any response payload, so a prefix code
// or a payload that merely mentions the absence code could swallow a live
// device's permission, routing or gateway failure and drop its state.
func isMFADeviceNotExist(err error) bool {
	for err != nil {
		var sdkErr *tea.SDKError
		if errors.As(err, &sdkErr) {
			return sdkErr != nil && tea.StringValue(sdkErr.Code) == mfaDeviceNotFoundErrorCode
		}
		var complexErr *errs.ComplexError
		if errors.As(err, &complexErr) {
			err = complexErr.Cause
			continue
		}
		return false
	}
	return false
}

// mfaDeviceStringField reads a string field from a device map, returning an
// empty string for absent or non-string values.
func mfaDeviceStringField(device map[string]interface{}, key string) string {
	if v, ok := device[key].(string); ok {
		return v
	}
	return ""
}

// mfaDeviceString reads a string field from a device map. Absent or empty
// values become null so an unset attribute stays unset rather than "".
func mfaDeviceString(device map[string]interface{}, key string) types.String {
	if v := mfaDeviceStringField(device, key); v != "" {
		return types.StringValue(v)
	}
	return types.StringNull()
}

// mfaDeviceName extracts the device name from a virtual MFA device serial
// number. The serial number has the form acs:ram::<accountId>:mfa/<name>, so
// the name is the segment after the last slash.
func mfaDeviceName(serialNumber string) string {
	if index := strings.LastIndex(serialNumber, "/"); index >= 0 {
		return serialNumber[index+1:]
	}
	return serialNumber
}

// getMFADevice lists every virtual MFA device and returns the one whose SerialNumber
// matches, or nil when it no longer exists. The list API has no server-side
// serial number filter, so the full list is read and matched on the client
// side.
func getMFADevice(ctx context.Context, client *tfclient.AliyunClient, serialNumber string) (map[string]interface{}, error) {
	devices, err := listVirtualMFADevices(ctx, client)
	if err != nil {
		return nil, err
	}
	for _, device := range devices {
		candidate := mfaDeviceStringField(device, mfaDeviceSerialNumberField)
		if candidate != "" && candidate == serialNumber {
			return device, nil
		}
	}
	return nil, nil
}

// findMFADeviceByName returns the device whose name (the serial number suffix)
// matches, or nil when no device has that name. It is used after a failed or
// unreadable create so the caller can persist the device identity.
func findMFADeviceByName(ctx context.Context, client *tfclient.AliyunClient, name string) (map[string]interface{}, error) {
	devices, err := listVirtualMFADevices(ctx, client)
	if err != nil {
		return nil, err
	}
	for _, device := range devices {
		serialNumber := mfaDeviceStringField(device, mfaDeviceSerialNumberField)
		if serialNumber != "" && mfaDeviceName(serialNumber) == name {
			return device, nil
		}
	}
	return nil, nil
}

// waitMFADeviceByName waits for a device with the given name to become visible
// in ListVirtualMFADevices. It shares the caller's operation deadline through
// ctx and is used to reconcile a create whose outcome is unknown.
func waitMFADeviceByName(ctx context.Context, client *tfclient.AliyunClient, name string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		return nil, fmt.Errorf("the operation budget expired before waiting for the virtual MFA device %q to become visible", name)
	}
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"visible"},
		timeout,
		mfaDeviceVisibilityPollInterval,
		func() (interface{}, string, error) {
			device, err := findMFADeviceByName(ctx, client, name)
			if err != nil {
				return nil, "", err
			}
			if device == nil {
				return struct{}{}, "pending", nil
			}
			return device, "visible", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	device, _ := raw.(map[string]interface{})
	return device, nil
}

// waitMFADeviceVisible waits for the newly created device to appear in
// ListVirtualMFADevices. It shares the Create operation deadline through ctx.
func (r *mfaDeviceResource) waitMFADeviceVisible(ctx context.Context, serialNumber string, timeout time.Duration) (map[string]interface{}, error) {
	if timeout <= 0 {
		return nil, fmt.Errorf("the operation budget expired before waiting for the virtual MFA device %s to become visible", serialNumber)
	}
	stateConf := helper.BuildStateConf(
		[]string{"pending"},
		[]string{"visible"},
		timeout,
		mfaDeviceVisibilityPollInterval,
		func() (interface{}, string, error) {
			object, err := getMFADevice(ctx, r.Meta(), serialNumber)
			if err != nil {
				return nil, "", err
			}
			if object == nil {
				// A non-nil placeholder keeps the wait pending instead of being
				// classified as a missing resource.
				return struct{}{}, "pending", nil
			}
			return object, "visible", nil
		},
	)
	raw, err := stateConf.WaitForStateContext(ctx)
	if err != nil {
		return nil, err
	}
	object, _ := raw.(map[string]interface{})
	return object, nil
}

// mfaDevicePageLister performs one ListVirtualMFADevices call for the given
// marker and returns the raw response.
type mfaDevicePageLister func(ctx context.Context, marker string) (map[string]interface{}, error)

// listVirtualMFADevices lists every virtual MFA device visible to the caller.
// The Ram/2015-05-01 ListVirtualMFADevices public definition declares no
// request parameters and no pagination fields in its response, so the first
// request asks for the plain list without fabricated Marker/MaxItems
// parameters. Only when the service itself reports IsTruncated=true with a
// Marker does the loop follow that marker so an incomplete list is never
// mistaken for the full result. Every request shares the caller's operation
// deadline; no additional timeout root is created here.
func listVirtualMFADevices(ctx context.Context, client *tfclient.AliyunClient) ([]map[string]interface{}, error) {
	return listVirtualMFADevicesWith(ctx, func(ctx context.Context, marker string) (map[string]interface{}, error) {
		body := map[string]interface{}{}
		if marker != "" {
			body["Marker"] = marker
		}
		budget := mfaDeviceReadTimeout
		if deadline, ok := ctx.Deadline(); ok {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return nil, context.DeadlineExceeded
			}
			budget = remaining
		}
		return helper.RetryWithPolicy(ctx, client.GetRetryTimeout(budget), helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
			return client.RpcPostWithContext(ctx, mfaDeviceProduct, mfaDeviceVersion, mfaDeviceListAction, nil, body)
		})
	})
}

// listVirtualMFADevicesWith drives the list loop over listDevice. The Ram page
// contract declares no pagination fields, so an absent IsTruncated ends the
// list. When the service does return IsTruncated it must be a boolean; a
// truncated page must carry a non-empty Marker different from the current one,
// otherwise the incomplete page is an explicit error instead of a result a Read
// would mistake for a removed device. The page cap also returns an explicit
// error.
func listVirtualMFADevicesWith(ctx context.Context, listDevice mfaDevicePageLister) ([]map[string]interface{}, error) {
	var all []map[string]interface{}
	marker := ""
	for page := 0; ; page++ {
		if page >= mfaDeviceMaxListPages {
			return nil, fmt.Errorf("listing virtual MFA devices exceeded %d pages; the result is incomplete", mfaDeviceMaxListPages)
		}
		response, err := listDevice(ctx, marker)
		if err != nil {
			return nil, err
		}
		rawItems, err := mfaDeviceListPageItems(response)
		if err != nil {
			return nil, err
		}
		pageDevices, err := mfaDevicePageDevices(rawItems)
		if err != nil {
			return nil, err
		}
		all = append(all, pageDevices...)

		rawTruncated, present := response["IsTruncated"]
		if !present || rawTruncated == nil {
			return all, nil
		}
		truncated, ok := rawTruncated.(bool)
		if !ok {
			return nil, fmt.Errorf("listing virtual MFA devices returned a non-boolean IsTruncated value (%T); the result may be incomplete", rawTruncated)
		}
		if !truncated {
			return all, nil
		}
		next, _ := response["Marker"].(string)
		if next == "" {
			return nil, fmt.Errorf("listing virtual MFA devices returned IsTruncated=true without a Marker; the result is incomplete")
		}
		if next == marker {
			return nil, fmt.Errorf("listing virtual MFA devices repeated the Marker %q; the result is incomplete", next)
		}
		marker = next
	}
}

// mfaDeviceListPageItems extracts the raw VirtualMFADevices.VirtualMFADevice
// entries of one page. A container or entry list of an unexpected type is an
// explicit error instead of a silently shorter or empty list; the raw entry
// count keeps the full-page completeness guard independent of item validity.
func mfaDeviceListPageItems(response map[string]interface{}) ([]interface{}, error) {
	rawContainer, present := response[mfaDeviceVirtualMFADevicesField]
	if !present || rawContainer == nil {
		return nil, nil
	}
	container, ok := rawContainer.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("listing virtual MFA devices returned a non-object %s container (%T)", mfaDeviceVirtualMFADevicesField, rawContainer)
	}
	rawItems, present := container[mfaDeviceVirtualMFADeviceField]
	if !present || rawItems == nil {
		return nil, nil
	}
	items, ok := rawItems.([]interface{})
	if !ok {
		return nil, fmt.Errorf("listing virtual MFA devices returned a non-list %s value (%T)", mfaDeviceVirtualMFADeviceField, rawItems)
	}
	return items, nil
}

// mfaDevicePageDevices converts raw page entries to device maps. An entry of
// an unexpected type or without a usable serial number is an explicit error
// instead of being dropped.
func mfaDevicePageDevices(rawItems []interface{}) ([]map[string]interface{}, error) {
	devices := make([]map[string]interface{}, 0, len(rawItems))
	for index, item := range rawItems {
		device, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("listing virtual MFA devices returned a non-object %s entry at index %d (%T)", mfaDeviceVirtualMFADeviceField, index, item)
		}
		if mfaDeviceStringField(device, mfaDeviceSerialNumberField) == "" {
			return nil, fmt.Errorf("listing virtual MFA devices returned a %s entry without a usable %s at index %d", mfaDeviceVirtualMFADeviceField, mfaDeviceSerialNumberField, index)
		}
		devices = append(devices, device)
	}
	return devices, nil
}

// mfaDeviceSerialNumberFromCreateResponse pulls VirtualMFADevice.SerialNumber
// out of a CreateVirtualMFADevice response.
func mfaDeviceSerialNumberFromCreateResponse(response map[string]interface{}) string {
	if device, ok := response[mfaDeviceVirtualMFADeviceField].(map[string]interface{}); ok {
		if serialNumber, ok := device[mfaDeviceSerialNumberField].(string); ok {
			return serialNumber
		}
	}
	return ""
}
