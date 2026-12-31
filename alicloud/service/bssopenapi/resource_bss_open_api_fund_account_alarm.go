package bssopenapi

import (
	"context"
	"fmt"
	"math/big"
	"strconv"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const bssFundAccountAlarmTypeName = "alicloud_bss_open_api_fund_account_alarm"

var (
	_ resource.Resource                = &bssOpenApiFundAccountAlarmResource{}
	_ resource.ResourceWithImportState = &bssOpenApiFundAccountAlarmResource{}
)

// NewBssOpenApiFundAccountAlarmResource returns the fund account
// low-available-amount alarm resource.
func NewBssOpenApiFundAccountAlarmResource() resource.Resource {
	return &bssOpenApiFundAccountAlarmResource{}
}

type bssOpenApiFundAccountAlarmResource struct {
	fwadapt.ResourceBase
}

type bssFundAccountAlarmModel struct {
	Id              types.String `tfsdk:"id"`
	FundAccountId   types.Int64  `tfsdk:"fund_account_id"`
	ThresholdAmount types.String `tfsdk:"threshold_amount"`
	AlarmEnabled    types.Bool   `tfsdk:"alarm_enabled"`
}

func (r *bssOpenApiFundAccountAlarmResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = bssFundAccountAlarmTypeName
}

func (r *bssOpenApiFundAccountAlarmResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a Bss Open Api Fund Account Alarm resource, which is the low-available-amount alarm of one fund account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It is the fund account ID the alarm addresses, or `owner` when the alarm addresses the fund account owned by the calling account.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"fund_account_id": schema.Int64Attribute{
				Optional:    true,
				Description: "The ID of the fund account the alarm addresses. When omitted, the service uses the fund account owned by the calling account. The value is sent on every call of the resource, so changing it replaces the resource.",
				// The resource ID stores the fund account ID, and the state
				// address only accepts `owner` or a positive integer: a value
				// below 1 would create a resource that no later read, update, or
				// delete can address, so reject it at plan time like the import
				// ID.
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"threshold_amount": schema.StringAttribute{
				Required:    true,
				Description: "The available amount that triggers the alarm, as a decimal string, for example `100`. Setting it on a fund account that already carries an alarm replaces the threshold.",
			},
			"alarm_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the alarm is enabled on the fund account, as reported by the service.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *bssOpenApiFundAccountAlarmResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan bssFundAccountAlarmModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The apply resolves referenced values before Create runs, but a plan that
	// still carries an unknown fund_account_id must not default to the owner
	// address: the alarm would be written to the fund account of the calling
	// account while the resource ID is fixed as `owner`, and no later read,
	// update, or delete could address the fund account the configuration meant.
	// An unknown threshold cannot be sent to the service either, so both are
	// rejected instead of being sent as the owner address and an empty string.
	if plan.FundAccountId.IsUnknown() || plan.ThresholdAmount.IsUnknown() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: unknown plan values", bssFundAccountAlarmTypeName),
			"fund_account_id and threshold_amount must be known when the alarm is created. An unknown fund_account_id must not fall back to the fund account owned by the calling account, and an unknown threshold_amount cannot be sent to the service.",
		)
		return
	}

	owner, fundAccountId, id := bssFundAccountAlarmPlanAddress(&plan)
	state, unverified, err := r.setAlarmState(ctx, owner, fundAccountId, id, &plan)
	if err != nil {
		if unverified {
			// The write's outcome is unknown and the read-back failed, so the
			// alarm may exist on the service. Persisting the managed state with
			// the error keeps the possibly committed alarm tracked — Terraform
			// records the partial state and taints the resource, and the next
			// apply re-runs the upsert and converges — instead of leaving an
			// unmanaged alarm behind.
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling SetFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}
	if unverified {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: reconciled an unverified write", bssFundAccountAlarmTypeName),
			fmt.Sprintf("SetFundAccountLowAvailableAmountAlarm could not be fully verified, but the alarm of the addressed fund account is kept in state with the planned threshold %s so it stays managed. The next refresh reads the authoritative state of the alarm.", plan.ThresholdAmount.ValueString()),
		)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *bssOpenApiFundAccountAlarmResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state bssFundAccountAlarmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, fundAccountId, err := bssFundAccountAlarmStateAddress(state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: invalid resource ID", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}

	enabled, threshold, err := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling GetFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}
	if !enabled {
		// Cancel removes the whole alarm and the service answers a fund account
		// without one with AlarmEnabled=false, so a disabled alarm is a removed
		// resource.
		resp.State.RemoveResource(ctx)
		return
	}

	next := state
	next.AlarmEnabled = types.BoolValue(true)
	// The threshold the service returns is the drift-detection value, but the
	// service answers a numerically equal amount with its own decimal
	// representation ("100.00" for a configured "100"). Overwriting the state
	// with that representation would make every refresh report a diff against
	// the configuration and re-trigger an Update that cannot converge, so a
	// read-back that is numerically equal to the state keeps the state value;
	// a real drift is a value that no longer matches numerically. An enabled
	// alarm without a threshold keeps the configured one instead of clearing a
	// required attribute.
	if threshold != "" && !bssFundAccountAlarmThresholdMatches(threshold, state.ThresholdAmount.ValueString()) {
		next.ThresholdAmount = types.StringValue(threshold)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

// Update sets the threshold again: SetFundAccountLowAvailableAmountAlarm
// replaces the threshold of the alarm the resource addresses, and
// fund_account_id replaces the resource, so an in-place update can only change
// the threshold.
func (r *bssOpenApiFundAccountAlarmResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state bssFundAccountAlarmModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The plan value that drives the write is the threshold: ValueString folds
	// an unknown threshold into the empty string, which Set would send as a
	// ThresholdAmount the service contract does not define, while Create
	// rejects the same plan before any call. The update addresses the fund
	// account through the state ID, so an unknown fund_account_id cannot
	// misaddress the write; the threshold is rejected here the same way
	// instead of being sent.
	if plan.ThresholdAmount.IsUnknown() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unknown plan values", bssFundAccountAlarmTypeName),
			"threshold_amount must be known when the alarm is updated. An unknown threshold_amount cannot be sent to the service.",
		)
		return
	}

	owner, fundAccountId, err := bssFundAccountAlarmStateAddress(state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: invalid resource ID", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}

	next, unverified, err := r.setAlarmState(ctx, owner, fundAccountId, state.Id.ValueString(), &plan)
	if err != nil {
		// An update error leaves the prior state untouched: Terraform core
		// keeps the recorded state of the resource, which still addresses the
		// alarm, so the possibly committed write stays tracked without writing
		// unverified planned values here.
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: calling SetFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}
	if unverified {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Updating %s: reconciled an unverified write", bssFundAccountAlarmTypeName),
			fmt.Sprintf("SetFundAccountLowAvailableAmountAlarm could not be fully verified, but the alarm of the addressed fund account is kept in state with the planned threshold %s so it stays managed. The next refresh reads the authoritative state of the alarm.", plan.ThresholdAmount.ValueString()),
		)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *bssOpenApiFundAccountAlarmResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state bssFundAccountAlarmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	owner, fundAccountId, err := bssFundAccountAlarmStateAddress(state)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: invalid resource ID", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}

	response, err := cancelBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
	if err != nil {
		// A previous attempt or an outside actor may have cancelled the alarm
		// already. CancelFundAccountLowAvailableAmountAlarm carries no idempotency
		// token, so confirm the absence before reporting an error that would pin
		// the resource in state forever.
		enabled, _, getErr := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
		if getErr == nil && !enabled {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling CancelFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmTypeName),
			err.Error(),
		)
		return
	}
	// An answer without an explicit Data=true is no confirmation of the
	// cancel, so the absent member is read as false: the cancel is reconciled
	// with one read below instead of being trusted, because only the explicit
	// Data=true carries the service's confirmation of the removal.
	data, dataErr := bssFundAccountAlarmPlainBool(response, bssFundAccountAlarmTypeName, "CancelFundAccountLowAvailableAmountAlarm", false)
	if dataErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the answer of CancelFundAccountLowAvailableAmountAlarm", bssFundAccountAlarmTypeName),
			dataErr.Error(),
		)
		return
	}
	if !data {
		enabled, _, getErr := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
		if getErr == nil && !enabled {
			return
		}
		if getErr != nil {
			// The cancel is unconfirmed and the read cannot confirm the
			// absence either: reporting success here would promise a next
			// refresh that never happens after a delete, so the delete fails
			// and the resource stays in state for the next apply to retry.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: CancelFundAccountLowAvailableAmountAlarm did not report Data=true and the alarm could not be re-read", bssFundAccountAlarmTypeName),
				fmt.Sprintf("The service answered the cancel of the alarm of fund account %s without Data=true, and reading the alarm back failed: %v. The delete is retried on the next apply.", state.Id.ValueString(), getErr),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: CancelFundAccountLowAvailableAmountAlarm did not report Data=true", bssFundAccountAlarmTypeName),
			fmt.Sprintf("The service answered the cancel of the alarm of fund account %s without disabling it.", state.Id.ValueString()),
		)
		return
	}
	// An explicit Data=true confirmed the cancel, but a plain Boolean is not
	// the state of the alarm, so the absence is confirmed with one read. A
	// read-back that fails is an error, because reporting a successful delete
	// removes the resource from state and no later refresh runs: an alarm that
	// survived the confirmed cancel would be unmanaged. Failing the delete
	// keeps the resource in state, and the next apply retries the cancel, which
	// converges because Cancel removes the whole alarm. An alarm that reads
	// back enabled contradicts the confirmation and is reported the same way.
	enabled, _, getErr := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
	if getErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: CancelFundAccountLowAvailableAmountAlarm reported Data=true but the alarm could not be re-read", bssFundAccountAlarmTypeName),
			fmt.Sprintf("CancelFundAccountLowAvailableAmountAlarm reported Data=true, but reading the alarm back failed: %v. The delete is retried on the next apply.", getErr),
		)
		return
	}
	if enabled {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: CancelFundAccountLowAvailableAmountAlarm reported Data=true but the alarm is still enabled", bssFundAccountAlarmTypeName),
			fmt.Sprintf("The service confirmed the cancel of the alarm of fund account %s, but the alarm reads back enabled. The delete is retried on the next apply.", state.Id.ValueString()),
		)
	}
}

func (r *bssOpenApiFundAccountAlarmResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == bssFundAccountAlarmOwnerID {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), bssFundAccountAlarmOwnerID)...)
		return
	}
	fundAccountId, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || fundAccountId <= 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: invalid import ID", bssFundAccountAlarmTypeName),
			fmt.Sprintf("The import ID %q must be `owner` for the alarm of the fund account owned by the calling account, or the fund account ID (a positive integer) of the alarm to manage.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("fund_account_id"), fundAccountId)...)
}

// setAlarmState performs the Set call of a create or an update and returns the
// state to persist, whether the persisted state carries an unverified write,
// and the error. SetFundAccountLowAvailableAmountAlarm accepts no idempotency
// token, so a call whose outcome is unknown — a call that failed without a
// decoded refusal, or an answer whose Data verdict cannot be read — is
// reconciled with reads by reconcileAlarmSet. A write the provider proves was
// never sent is a refusal: no alarm can have been written, so the error is
// reported without any managed state. A success answer is verified with a
// read, because Data=false is the service's negative verdict. A success
// answer whose read-back fails is unverified: Data=true proved that the write
// reached the service, but reporting success would record planned values the
// service was never read back to confirm, so the apply fails with the managed
// state and the next refresh reads the authoritative alarm. A success answer
// the read-back contradicts is the service denying the write, so the apply
// fails instead of recording values the service does not hold; re-applying
// the upsert converges. The read-back threshold only verifies the write: the
// persisted state keeps the planned value, because a service that answers a
// numerically equal amount with another decimal representation must not make
// the apply report an inconsistent result; drift detection stays with Read.
func (r *bssOpenApiFundAccountAlarmResource) setAlarmState(ctx context.Context, owner bool, fundAccountId int64, id string, plan *bssFundAccountAlarmModel) (bssFundAccountAlarmModel, bool, error) {
	plannedThreshold := plan.ThresholdAmount.ValueString()
	managedState := func() bssFundAccountAlarmModel {
		state := *plan
		state.Id = types.StringValue(id)
		state.AlarmEnabled = types.BoolValue(true)
		return state
	}

	response, err := setBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner, plannedThreshold)
	if err != nil {
		if bssFundAccountAlarmWriteNotSent(err) {
			// The operation context ended before the transport began, so the
			// request never reached the service: no alarm was written, and
			// persisting the managed state would record an alarm the service
			// never received. The error is reported like a refusal, without
			// any reconcile read.
			return bssFundAccountAlarmModel{}, false, err
		}
		if bssReportDefinitionUnconfirmedWrite(err) {
			return r.reconcileAlarmSet(ctx, owner, fundAccountId, id, plan, err)
		}
		return bssFundAccountAlarmModel{}, false, err
	}
	data, dataErr := bssFundAccountAlarmPlainBool(response, bssFundAccountAlarmTypeName, "SetFundAccountLowAvailableAmountAlarm", true)
	if dataErr != nil {
		// The service answered the write, so the request was processed, but the
		// verdict member cannot be read: the outcome of the write stays
		// unknown exactly like a failed call, and is reconciled with reads
		// instead of failing with no state, which would orphan a possibly
		// committed alarm.
		return r.reconcileAlarmSet(ctx, owner, fundAccountId, id, plan, dataErr)
	}
	if !data {
		enabled, threshold, getErr := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
		if getErr == nil && enabled && bssFundAccountAlarmThresholdMatches(threshold, plannedThreshold) {
			return managedState(), true, nil
		}
		if getErr != nil {
			return bssFundAccountAlarmModel{}, false, fmt.Errorf("SetFundAccountLowAvailableAmountAlarm reported Data=false, and reading the alarm back failed: %v. The operation is an upsert, so re-applying converges to the planned alarm.", getErr)
		}
		return bssFundAccountAlarmModel{}, false, fmt.Errorf("SetFundAccountLowAvailableAmountAlarm reported Data=false: the service did not confirm setting the alarm, which reads back as enabled=%t with threshold %q.", enabled, threshold)
	}

	enabled, threshold, getErr := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
	if getErr != nil {
		// Set was confirmed by Data=true, so the alarm exists on the service,
		// and a failed read-back leaves the persisted values unverified.
		// Reporting success would write the planned values without any
		// confirmation, so the managed state is returned with the error: the
		// alarm stays tracked and the apply fails, and the next refresh reads
		// the authoritative state.
		return managedState(), true, fmt.Errorf("SetFundAccountLowAvailableAmountAlarm reported Data=true, but reading the alarm back failed: %v. The alarm is kept in state with the planned values so it stays managed; the next refresh reads the authoritative state of the alarm.", getErr)
	}
	if !enabled {
		// The read-back is authoritative and contradicts the confirmation: the
		// service did not keep the alarm enabled. Writing the planned values
		// anyway would record an alarm the service denies, so the apply fails;
		// re-applying the upsert converges.
		return bssFundAccountAlarmModel{}, false, fmt.Errorf("SetFundAccountLowAvailableAmountAlarm reported Data=true, but the alarm of the addressed fund account reads back disabled. The operation is an upsert, so re-applying converges to the planned alarm.")
	}
	if threshold == "" {
		// The alarm is enabled but the answer carries no readable threshold,
		// so the write cannot be verified beyond the Data=true confirmation:
		// keep the alarm managed with the planned value and a warning instead
		// of guessing a match.
		return managedState(), true, nil
	}
	if !bssFundAccountAlarmThresholdMatches(threshold, plannedThreshold) {
		// The alarm reads back enabled with another threshold than the planned
		// one: the service denied the write of the planned threshold, and
		// recording the planned value anyway would hide the denial, so the
		// apply fails; re-applying the upsert converges.
		return bssFundAccountAlarmModel{}, false, fmt.Errorf("SetFundAccountLowAvailableAmountAlarm reported Data=true, but the alarm of the addressed fund account reads back the threshold %q instead of the planned %q. The operation is an upsert, so re-applying converges to the planned alarm.", threshold, plannedThreshold)
	}
	state := *plan
	state.Id = types.StringValue(id)
	state.AlarmEnabled = types.BoolValue(true)
	return state, false, nil
}

// reconcileAlarmSet reconciles a Set whose outcome the service could not
// report — a call that failed without a decoded refusal, or a 2xx answer whose
// Data verdict cannot be read — with reads of the addressed alarm, and returns
// the state to persist, whether that state carries an unverified write, and
// the error. The first read may still see the pre-write state of the fund
// account when the write committed but the call failed, so one bounded second
// read settles the enabled state before the outcome is decided. An alarm that
// reads back enabled with the planned threshold is adopted (unverified=true):
// the write provably reached the planned end state, and failing the apply
// would add nothing. An alarm that reads back enabled with another or an
// unreadable threshold still exists on the service, so it is kept managed with
// the error instead of being orphaned: returning no state would drop the
// Terraform record of a possibly committed alarm, while the state keeps it
// tracked and the next apply re-runs the upsert and converges. A read-back
// that itself fails is handled the same way, because the write's outcome stays
// unknown. Only an alarm that reads back disabled on both reads is decided as
// not applied: no alarm exists, so no state is persisted and the error is
// reported alone.
func (r *bssOpenApiFundAccountAlarmResource) reconcileAlarmSet(ctx context.Context, owner bool, fundAccountId int64, id string, plan *bssFundAccountAlarmModel, cause error) (bssFundAccountAlarmModel, bool, error) {
	plannedThreshold := plan.ThresholdAmount.ValueString()
	managedState := func() bssFundAccountAlarmModel {
		state := *plan
		state.Id = types.StringValue(id)
		state.AlarmEnabled = types.BoolValue(true)
		return state
	}

	enabled, threshold, getErr := getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
	if getErr == nil && !enabled {
		// The read may have raced the commit of the write and seen the
		// pre-write state of the fund account: one bounded second read settles
		// the enabled state before the unknown outcome is decided.
		enabled, threshold, getErr = getBssOpenApiFundAccountAlarm(ctx, r.Meta(), bssFundAccountAlarmTypeName, fundAccountId, owner)
	}
	if getErr == nil && enabled && bssFundAccountAlarmThresholdMatches(threshold, plannedThreshold) {
		return managedState(), true, nil
	}
	if getErr != nil {
		// The outcome of the write is unknown and the read-back cannot
		// resolve it: the alarm may exist on the service, so the managed state
		// is returned with the error to keep the possibly committed alarm
		// tracked instead of orphaning it.
		return managedState(), true, fmt.Errorf("The result of SetFundAccountLowAvailableAmountAlarm is unknown: the request may have been applied, but reading the alarm back failed: %v. The operation is an upsert, so re-applying converges to the planned alarm. The original error was: %v", getErr, cause)
	}
	if enabled {
		// The alarm exists on the fund account: a threshold the read-back
		// cannot reconcile with the plan must not drop the managed state,
		// because the write may have committed and an untracked alarm would be
		// an orphan. The state keeps the planned values and the apply fails,
		// so the next apply re-runs the upsert and converges.
		return managedState(), true, fmt.Errorf("The result of SetFundAccountLowAvailableAmountAlarm is unknown: the request may have been applied, and the alarm reads back as enabled=true with threshold %q instead of the planned threshold %q. The alarm is kept in state with the planned values so it stays managed; the operation is an upsert, so re-applying converges to the planned alarm. The original error was: %v", threshold, plannedThreshold, cause)
	}
	return bssFundAccountAlarmModel{}, false, fmt.Errorf("The result of SetFundAccountLowAvailableAmountAlarm is unknown: the request may have been applied, but the alarm reads back disabled. The original error was: %v", cause)
}

// bssFundAccountAlarmThresholdMatches compares the read-back threshold with
// the planned one: the service may answer a numerically equal amount with a
// different decimal representation ("100.00" for "100"), so a pair that both
// parse as decimals is compared numerically, and only values that cannot both
// be parsed fall back to the exact string comparison. The numeric comparison
// is exact, because parsing both sides to float64 collapses values that
// differ only beyond its 16 significant digits, and that inexactness would
// swallow a real drift of the threshold.
func bssFundAccountAlarmThresholdMatches(readBack, planned string) bool {
	if readBack == planned {
		return true
	}
	read, readOK := new(big.Rat).SetString(readBack)
	plannedValue, plannedOK := new(big.Rat).SetString(planned)
	if !readOK || !plannedOK {
		return false
	}
	return read.Cmp(plannedValue) == 0
}

// bssFundAccountAlarmPlanAddress derives the fund account a create addresses
// from the plan. An omitted fund_account_id addresses the fund account owned
// by the calling account, which the resource ID marks with `owner`; fund
// account IDs are integers, so the marker cannot collide with a real ID. A
// value that is still unknown is rejected by Create before this runs: it must
// not be read as the owner address.
func bssFundAccountAlarmPlanAddress(plan *bssFundAccountAlarmModel) (owner bool, fundAccountId int64, id string) {
	if plan.FundAccountId.IsNull() {
		return true, 0, bssFundAccountAlarmOwnerID
	}
	fundAccountId = plan.FundAccountId.ValueInt64()
	return false, fundAccountId, strconv.FormatInt(fundAccountId, 10)
}

// bssFundAccountAlarmStateAddress derives the fund account the resource
// addresses from its state. The ID is the only identity source: every create
// and every import writes it.
func bssFundAccountAlarmStateAddress(model bssFundAccountAlarmModel) (owner bool, fundAccountId int64, err error) {
	id := model.Id.ValueString()
	if id == bssFundAccountAlarmOwnerID {
		return true, 0, nil
	}
	fundAccountId, err = strconv.ParseInt(id, 10, 64)
	if err != nil || fundAccountId <= 0 {
		return false, 0, fmt.Errorf("the resource ID %q is not `owner` or a fund account ID (a positive integer); import this resource with the fund account ID of the alarm, or `owner` for the alarm of the fund account owned by the calling account", id)
	}
	return false, fundAccountId, nil
}
