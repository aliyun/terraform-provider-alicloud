package dlfnext

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	vpcConfigTypeName    = "alicloud_dlf_next_vpc_config"
	vpcConfigTimeout     = 5 * time.Minute
	vpcConfigReadTimeout = time.Minute
	// vpcConfigPollInterval is the pause between the re-reads of the
	// trusted-VPC set while waiting for a write or a removal to become
	// visible.
	vpcConfigPollInterval = 5 * time.Second
)

// vpcConfigVpcIdPattern matches the vpc-... identifier format the UpdateVpcConfig
// API expects; a non-existent VPC is rejected server-side.
var vpcConfigVpcIdPattern = regexp.MustCompile(`^vpc-[0-9a-z]+$`)

var (
	_ resource.Resource                = &vpcConfigResource{}
	_ resource.ResourceWithImportState = &vpcConfigResource{}
)

func NewVpcConfigResource() resource.Resource {
	return &vpcConfigResource{}
}

type vpcConfigResource struct {
	fwadapt.ResourceBase
	lister  vpcConfigVpcLister
	updater func(ctx context.Context, updates []interface{}, removals []interface{}, timeout time.Duration) error
	now     func() time.Time
}

func (r *vpcConfigResource) vpcConfigServiceInstance() *vpcConfigService {
	return newVpcConfigService(r.Meta())
}

func (r *vpcConfigResource) listVpcConfig(ctx context.Context, timeout time.Duration) ([]interface{}, error) {
	if r.lister != nil {
		return r.lister(timeout)
	}
	var service *vpcConfigService = r.vpcConfigServiceInstance()
	return service.GetVpcConfigWithTimeout(ctx, timeout)
}

func (r *vpcConfigResource) updateVpcConfig(ctx context.Context, updates []interface{}, removals []interface{}, timeout time.Duration) error {
	if r.updater != nil {
		return r.updater(ctx, updates, removals, timeout)
	}
	var service *vpcConfigService = r.vpcConfigServiceInstance()
	return service.UpdateVpcConfigWithTimeout(ctx, updates, removals, timeout)
}

func (r *vpcConfigResource) vpcConfigNow() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}

func (r *vpcConfigResource) vpcConfigRemainingUntil(deadline time.Time) time.Duration {
	remaining := deadline.Sub(r.vpcConfigNow())
	if remaining < 0 {
		return 0
	}
	return remaining
}

// vpcConfigPollWait pauses one poll interval between the re-reads of a
// verification loop, clamped to the remaining budget and cancelled by ctx
// (review 266068863): a plain time.Sleep would ignore both and could sleep
// past the deadline, turning an exhausted budget into a misleading failure
// minutes later. A spent budget returns DeadlineExceeded instead of sleeping.
func (r *vpcConfigResource) vpcConfigPollWait(ctx context.Context, deadline time.Time) error {
	remaining := r.vpcConfigRemainingUntil(deadline)
	if remaining <= 0 {
		return context.DeadlineExceeded
	}
	if remaining > vpcConfigPollInterval {
		remaining = vpcConfigPollInterval
	}
	timer := time.NewTimer(remaining)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type vpcConfigResourceModel struct {
	Id              types.String   `tfsdk:"id"`
	VpcId           types.String   `tfsdk:"vpc_id"`
	ExtendedOptions types.Map      `tfsdk:"extended_options"`
	CreatedAt       types.String   `tfsdk:"created_at"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
}

func (r *vpcConfigResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = vpcConfigTypeName
}

func (r *vpcConfigResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resourceSchema.Schema{
		Description: "Provides a DLF Next VPC Config (trusted VPC) resource.",
		Blocks: map[string]resourceSchema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]resourceSchema.Attribute{
			"id": resourceSchema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the resource, same as `vpc_id`.",
			},
			"vpc_id": resourceSchema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(vpcConfigVpcIdPattern, "vpc_id must be a VPC identifier in the `vpc-...` format, e.g. `vpc-bp1xxxxx`"),
				},
				Description: "The ID of the VPC to trust. The VPC must exist in the account; the API rejects unknown VPC IDs.",
			},
			"extended_options": resourceSchema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The extended options of the trusted VPC entry. The API replaces the whole map on every update: a new value drops every key not present in it. Omitting the attribute leaves the entry with no options.",
			},
			"created_at": resourceSchema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					vpcConfigCreatedAtResetsOnUpdate{},
				},
				Description: "The creation time of the entry, a Unix timestamp in milliseconds. Updating the extended options resets it.",
			},
		},
	}
}

func (r *vpcConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vpcConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, vpcConfigTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := r.vpcConfigNow().Add(operationTimeout)

	// F-01: a zero or already-exhausted budget must fail fast instead of
	// issuing calls whose retry loops and verification windows then report
	// the outer cancel as a business failure of the create.
	if budgetErr := vpcConfigOperationBudgetError(ctx, r.vpcConfigRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", vpcConfigTypeName), budgetErr.Error())
		return
	}

	vpcId := vpcConfigModelString(plan.VpcId)
	options, optionsErr := vpcConfigOptionsFromModel(ctx, plan.ExtendedOptions)
	if optionsErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", vpcConfigTypeName), optionsErr.Error())
		return
	}

	// The trusted-VPC set is account/region level and shared; an existing entry
	// for the VPC must not be silently taken over by a create.
	existing, findErr := r.findVpcConfigEntry(ctx, vpcId, r.vpcConfigRemainingUntil(deadline))
	if findErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: checking the existing trusted VPCs", vpcConfigTypeName),
			errs.WrapErrorf(findErr, "listing the trusted VPCs").Error(),
		)
		return
	}
	if existing != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", vpcConfigTypeName),
			fmt.Sprintf("VPC %s is already a trusted VPC; run `terraform import %s.<name> %s` to manage its entry instead of creating it", vpcId, vpcConfigTypeName, vpcId),
		)
		return
	}

	// F-07 (formal review of review_6d4b7104bfbc3cb7b182e840ec17ac70): the
	// pre-existence read above consumes budget, so the write needs its own
	// guard — the same contract as the permission pre-grant guard (review
	// 266068865). A budget spent by the read would make the service-layer
	// guard answer DeadlineExceeded without the write ever being issued, and
	// the fail-closed recovery below would then record plan-backed phantom
	// state for an entry that was certainly never written.
	if budgetErr := vpcConfigOperationBudgetError(ctx, r.vpcConfigRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", vpcConfigTypeName), budgetErr.Error())
		return
	}

	if err := r.updateVpcConfig(ctx, []interface{}{vpcConfigUpdateObject(vpcId, options)}, nil, r.vpcConfigRemainingUntil(deadline)); err != nil {
		// The write may have taken effect even though the call reported an
		// error (a lost response): keep the entry managed when a re-read still
		// finds it, so a retry or refresh converges instead of orphaning it.
		// Only a proven explicit client rejection may leave no state: every
		// other failure keeps the write outcome unknown, and the entry stays
		// managed (F-02).
		r.keepVpcConfigEntryManagedOnWriteError(ctx, resp, plan, vpcId, err)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", vpcConfigTypeName),
			errs.WrapErrorf(err, "trusting VPC %s", vpcId).Error(),
		)
		return
	}

	// The upsert has taken effect remotely by this point: whatever fails
	// next, the entry must stay managed, or the failed create leaves an
	// orphaned trusted VPC whose retry is rejected by the pre-existence
	// check above and needs a manual import.
	entry, verifyErr := r.waitForVpcConfigEntry(ctx, vpcId, options, r.vpcConfigRemainingUntil(deadline))
	if verifyErr != nil {
		r.keepVpcConfigEntryManaged(ctx, resp, plan, vpcId)
		resp.Diagnostics.AddError(fmt.Sprintf("Verifying %s after create", vpcConfigTypeName), verifyErr.Error())
		return
	}

	model, modelErr := vpcConfigModelFromEntry(ctx, plan, vpcId, entry, plan.Timeouts)
	if modelErr != nil {
		r.keepVpcConfigEntryManaged(ctx, resp, plan, vpcId)
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", vpcConfigTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// keepVpcConfigEntryManaged records the written trusted VPC in the state when
// the post-write verification of a create fails, preferring the remote values
// a re-read still returns and falling back to the plan that was just upserted.
// The entry stays managed (the next plan refreshes or updates it) instead of
// being orphaned behind a failed create.
func (r *vpcConfigResource) keepVpcConfigEntryManaged(ctx context.Context, resp *resource.CreateResponse, plan vpcConfigResourceModel, vpcId string) {
	r.recordVpcConfigEntryManaged(ctx, resp, plan, vpcId)
}

// keepVpcConfigEntryManagedOnWriteError records the entry in the state when
// the write call of a create reported an error, with the one extra rule that a
// proven explicit client rejection is decided by a confirming re-read: the
// server refused the request of this create, but the trusted-VPC set is
// account/region level and shared, so the VPC may already hold an entry
// another writer created — only a re-read that no longer sees the entry may
// leave the create stateless (F-11, formal review of
// review_6d4b7104bfbc3cb7b182e840ec17ac70). Every other failure (transport
// loss, server error, throttling) leaves the outcome unknown, and an entry
// that was committed but is not yet visible would otherwise be orphaned
// behind the failed create (F-02: the next create is then rejected by the
// pre-existence check with an import demand).
func (r *vpcConfigResource) keepVpcConfigEntryManagedOnWriteError(ctx context.Context, resp *resource.CreateResponse, plan vpcConfigResourceModel, vpcId string, writeErr error) {
	if vpcConfigExplicitClientError(writeErr) {
		// A read failure here keeps the rejection's own error path: the read
		// only ever adds management for an entry it can see, it never
		// fabricates state for one it cannot.
		if entry, err := r.findVpcConfigEntry(ctx, vpcId, vpcConfigReadTimeout); err == nil && entry != nil {
			if model, modelErr := vpcConfigModelFromEntry(ctx, plan, vpcId, entry, plan.Timeouts); modelErr == nil {
				resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			}
		}
		return
	}
	r.recordVpcConfigEntryManaged(ctx, resp, plan, vpcId)
}

// recordVpcConfigEntryManaged is the shared recovery body of the two keep-*
// helpers above (review 266068860): a re-read that still returns the entry
// keeps it with the remote values; anything else falls back to the plan-backed
// state, so a retry or refresh converges instead of orphaning the entry.
func (r *vpcConfigResource) recordVpcConfigEntryManaged(ctx context.Context, resp *resource.CreateResponse, plan vpcConfigResourceModel, vpcId string) {
	entry, err := r.findVpcConfigEntry(ctx, vpcId, vpcConfigReadTimeout)
	if err == nil && entry != nil {
		if model, modelErr := vpcConfigModelFromEntry(ctx, plan, vpcId, entry, plan.Timeouts); modelErr == nil {
			resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, vpcConfigModelFromPlan(plan, vpcId))...)
}

// vpcConfigModelFromPlan is the fallback state of a create whose write took
// effect but whose verification failed: the identity is known and the options
// are the ones the upsert just sent, so a later refresh reconciles the rest.
func vpcConfigModelFromPlan(plan vpcConfigResourceModel, vpcId string) *vpcConfigResourceModel {
	return &vpcConfigResourceModel{
		Id:              types.StringValue(vpcId),
		VpcId:           types.StringValue(vpcId),
		ExtendedOptions: plan.ExtendedOptions,
		CreatedAt:       types.StringNull(),
		Timeouts:        plan.Timeouts,
	}
}

func (r *vpcConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vpcConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, vpcConfigReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	vpcId := vpcConfigModelString(state.VpcId)
	if vpcId == "" && !state.Id.IsNull() {
		vpcId = state.Id.ValueString()
	}
	if vpcId == "" {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", vpcConfigTypeName), "no vpc_id is set in the state")
		return
	}

	entry, err := r.findVpcConfigEntry(ctx, vpcId, operationTimeout)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", vpcConfigTypeName), errs.WrapErrorf(err, "listing the trusted VPCs").Error())
		return
	}
	if entry == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	model, modelErr := vpcConfigModelFromEntry(ctx, state, vpcId, entry, state.Timeouts)
	if modelErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", vpcConfigTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vpcConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vpcConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, vpcConfigTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := r.vpcConfigNow().Add(operationTimeout)

	planVpcId := vpcConfigModelString(plan.VpcId)
	stateVpcId := vpcConfigModelString(state.VpcId)
	if stateVpcId == "" && !state.Id.IsNull() {
		stateVpcId = state.Id.ValueString()
	}
	if planVpcId != stateVpcId {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", vpcConfigTypeName),
			"vpc_id cannot be updated; Terraform requires the resource to be replaced",
		)
		return
	}

	options, optionsErr := vpcConfigOptionsFromModel(ctx, plan.ExtendedOptions)
	if optionsErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", vpcConfigTypeName), optionsErr.Error())
		return
	}
	stateOptions, stateOptionsErr := vpcConfigOptionsFromModel(ctx, state.ExtendedOptions)
	if stateOptionsErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", vpcConfigTypeName), stateOptionsErr.Error())
		return
	}

	// F-03: UpdateVpcConfig replaces the entry wholesale and resets created_at
	// on every write, so the call (and the reset) must be gated on the
	// extended options actually changing. A timeouts-only update persists the
	// planned timeouts locally without any remote interaction, keeping the
	// entry — and its creation timestamp — untouched. An unknown planned map
	// (review 266068861) must never take this fast path: it would persist an
	// unknown value into the state and fail the post-apply consistency check.
	// Optional non-computed attributes are defensive: they are known at apply
	// time, so the guard only ever defers to the normal write+verify flow.
	if !plan.ExtendedOptions.IsUnknown() && vpcConfigOptionsEqual(options, stateOptions) {
		kept := &vpcConfigResourceModel{
			Id:              types.StringValue(planVpcId),
			VpcId:           plan.VpcId,
			ExtendedOptions: plan.ExtendedOptions,
			CreatedAt:       state.CreatedAt,
			Timeouts:        plan.Timeouts,
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, kept)...)
		return
	}

	// F-01: the remaining budget must be positive before the write, same
	// contract as the create.
	if budgetErr := vpcConfigOperationBudgetError(ctx, r.vpcConfigRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", vpcConfigTypeName), budgetErr.Error())
		return
	}

	// UpdateVpcConfig replaces the entry's extendedOptions wholesale, so one
	// call carries the complete desired map.
	if err := r.updateVpcConfig(ctx, []interface{}{vpcConfigUpdateObject(planVpcId, options)}, nil, r.vpcConfigRemainingUntil(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s", vpcConfigTypeName),
			errs.WrapErrorf(err, "updating the trusted VPC entry of %s", planVpcId).Error(),
		)
		return
	}

	entry, verifyErr := r.waitForVpcConfigEntry(ctx, planVpcId, options, r.vpcConfigRemainingUntil(deadline))
	if verifyErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Verifying %s after update", vpcConfigTypeName), verifyErr.Error())
		return
	}

	model, modelErr := vpcConfigModelFromEntry(ctx, plan, planVpcId, entry, plan.Timeouts)
	if modelErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", vpcConfigTypeName), modelErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *vpcConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vpcConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, vpcConfigTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := r.vpcConfigNow().Add(operationTimeout)

	// F-01: a zero or already-exhausted budget must fail fast instead of
	// issuing a removal whose retry loop then reads the outer cancel as a
	// business failure of the delete.
	if budgetErr := vpcConfigOperationBudgetError(ctx, r.vpcConfigRemainingUntil(deadline)); budgetErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", vpcConfigTypeName), budgetErr.Error())
		return
	}

	vpcId := vpcConfigModelString(state.VpcId)
	if vpcId == "" && !state.Id.IsNull() {
		vpcId = state.Id.ValueString()
	}
	if vpcId == "" {
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", vpcConfigTypeName), "no vpc_id is set in the state")
		return
	}

	if err := r.updateVpcConfig(ctx, nil, []interface{}{vpcId}, r.vpcConfigRemainingUntil(deadline)); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", vpcConfigTypeName),
			errs.WrapErrorf(err, "removing the trusted VPC entry of %s", vpcId).Error(),
		)
		return
	}

	// Verify the entry is gone so a silent no-op delete does not read as
	// success. F-01: the removal above already succeeded, so a budget that is
	// spent by this point is reported as an explicit DeadlineExceeded instead
	// of a zero-iteration loop reading as the false "still present" failure.
	if !r.vpcConfigNow().Before(deadline) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s", vpcConfigTypeName),
			fmt.Errorf("verifying the removal of the trusted VPC entry of %s: %w", vpcId, context.DeadlineExceeded).Error(),
		)
		return
	}
	for r.vpcConfigNow().Before(deadline) {
		entry, err := r.findVpcConfigEntry(ctx, vpcId, r.vpcConfigRemainingUntil(deadline))
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s: verifying the removal", vpcConfigTypeName),
				errs.WrapErrorf(err, "listing the trusted VPCs").Error(),
			)
			return
		}
		if entry == nil {
			return
		}
		if waitErr := r.vpcConfigPollWait(ctx, deadline); waitErr != nil {
			// The removal was accepted remotely and only the verification was
			// interrupted: report that instead of the false "still present"
			// verdict, so a re-run destroy reconciles (review 266068863).
			resp.Diagnostics.AddError(
				fmt.Sprintf("Deleting %s", vpcConfigTypeName),
				fmt.Sprintf("verifying the removal of the trusted VPC entry of %s was interrupted before completion: %s; the removal may still be applied, retry the destroy to reconcile", vpcId, waitErr),
			)
			return
		}
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf("Deleting %s", vpcConfigTypeName),
		fmt.Sprintf("UpdateVpcConfig succeeded but the trusted VPC entry of %s is still present", vpcId),
	)
}

func (r *vpcConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// findVpcConfigEntry returns the trusted-VPC entry of one VPC, or nil when the
// VPC has no entry.
func (r *vpcConfigResource) findVpcConfigEntry(ctx context.Context, vpcId string, timeout time.Duration) (*vpcConfigEntry, error) {
	objects, err := r.listVpcConfig(ctx, timeout)
	if err != nil {
		return nil, err
	}
	for _, raw := range objects {
		object, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		if entry := vpcConfigEntryFromObject(object); entry.vpcId == vpcId {
			return &entry, nil
		}
	}
	return nil, nil
}

// waitForVpcConfigEntry re-reads the trusted-VPC set until the entry exists
// with exactly the desired options, so the exact wholesale-replacement state
// is verified before state is written.
func (r *vpcConfigResource) waitForVpcConfigEntry(ctx context.Context, vpcId string, options map[string]string, timeout time.Duration) (*vpcConfigEntry, error) {
	// F-01: a non-positive budget is reported as an explicit DeadlineExceeded
	// instead of running zero iterations and reading as "the write is not
	// visible yet" — a false failure after a write that already succeeded.
	if err := vpcConfigOperationBudgetError(ctx, timeout); err != nil {
		return nil, fmt.Errorf("verifying the trusted VPC entry of %s: %w", vpcId, err)
	}
	deadline := r.vpcConfigNow().Add(timeout)
	var last *vpcConfigEntry
	for r.vpcConfigNow().Before(deadline) {
		entry, err := r.findVpcConfigEntry(ctx, vpcId, r.vpcConfigRemainingUntil(deadline))
		if err != nil {
			return nil, err
		}
		if entry != nil {
			if vpcConfigOptionsEqual(options, entry.extendedOptions) {
				return entry, nil
			}
			last = entry
		}
		if waitErr := r.vpcConfigPollWait(ctx, deadline); waitErr != nil {
			return nil, fmt.Errorf("verifying the trusted VPC entry of %s was interrupted before completion: %w", vpcId, waitErr)
		}
	}
	if last != nil {
		return nil, fmt.Errorf("the trusted VPC entry of %s does not match the requested extended_options: requested %v, remote %v", vpcId, options, last.extendedOptions)
	}
	return nil, fmt.Errorf("the trusted VPC entry of %s is not visible in GetVpcConfig yet", vpcId)
}

func vpcConfigModelString(v types.String) string {
	if v.IsNull() || v.IsUnknown() {
		return ""
	}
	return v.ValueString()
}

func vpcConfigOptionsFromModel(ctx context.Context, v types.Map) (map[string]string, error) {
	if v.IsNull() || v.IsUnknown() {
		return nil, nil
	}
	options := map[string]string{}
	if diags := v.ElementsAs(ctx, &options, false); diags.HasError() {
		return nil, fmt.Errorf("reading extended_options: %v", diags)
	}
	return options, nil
}

// vpcConfigUpdateObject builds one updates[] entry of UpdateVpcConfig. The
// options map is always present so the wholesale replacement clears keys a new
// configuration no longer lists.
func vpcConfigUpdateObject(vpcId string, options map[string]string) map[string]interface{} {
	if options == nil {
		options = map[string]string{}
	}
	request := make(map[string]interface{}, len(options))
	for key, value := range options {
		request[key] = value
	}
	return map[string]interface{}{
		"vpcId":           vpcId,
		"extendedOptions": request,
	}
}

func vpcConfigModelFromEntry(ctx context.Context, base vpcConfigResourceModel, vpcId string, entry *vpcConfigEntry, timeoutValue timeouts.Value) (*vpcConfigResourceModel, error) {
	// extended_options is Optional non-Computed, so the final state must match
	// the plan on create/update ("Provider produced inconsistent result after
	// apply" otherwise). The remote values win whenever they carry data: the
	// import path runs Read with a state holding only the id, where mirroring
	// the (null) base would drop remote options from the imported state. Only
	// an empty remote mirrors the base null-ness, which keeps an explicit
	// `extended_options = {}` an empty map instead of flipping to null.
	options := types.MapNull(types.StringType)
	if len(entry.extendedOptions) > 0 || (!base.ExtendedOptions.IsNull() && !base.ExtendedOptions.IsUnknown()) {
		remote := entry.extendedOptions
		if remote == nil {
			remote = map[string]string{}
		}
		var diags diag.Diagnostics
		options, diags = types.MapValueFrom(ctx, types.StringType, remote)
		if diags.HasError() {
			return nil, fmt.Errorf("building extended_options: %v", diags)
		}
	}
	createdAt := types.StringNull()
	if entry.createdAt != "" {
		createdAt = types.StringValue(entry.createdAt)
	}
	return &vpcConfigResourceModel{
		Id:              types.StringValue(vpcId),
		VpcId:           types.StringValue(vpcId),
		ExtendedOptions: options,
		CreatedAt:       createdAt,
		Timeouts:        timeoutValue,
	}, nil
}

// frameworkVpcConfigOptions maps a plain options map back onto the Terraform
// model. A nil map stays null; an empty map becomes an empty map value so the
// remote state round-trips after the wholesale replacement.
func frameworkVpcConfigOptions(ctx context.Context, options map[string]string) (types.Map, diag.Diagnostics) {
	if options == nil {
		return types.MapNull(types.StringType), nil
	}
	return types.MapValueFrom(ctx, types.StringType, options)
}

// vpcConfigCreatedAtResetsOnUpdate keeps the planned created_at unknown on
// update: UpdateVpcConfig resets the entry timestamp on every write, so the
// applied value legitimately differs from the prior state and Terraform must
// not flag it as an inconsistent result after apply.
type vpcConfigCreatedAtResetsOnUpdate struct{}

func (m vpcConfigCreatedAtResetsOnUpdate) Description(context.Context) string {
	return "Marks the entry creation timestamp as recomputed on update because the API resets it on every write"
}

func (m vpcConfigCreatedAtResetsOnUpdate) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m vpcConfigCreatedAtResetsOnUpdate) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Only an update of an existing entry can rewrite the timestamp; on
	// create the value is already unknown and import keeps the state value.
	if req.StateValue.IsNull() || resp.PlanValue.IsUnknown() || resp.PlanValue.IsNull() {
		return
	}
	// A no-op plan (the plan equals the state) must keep the stored value,
	// otherwise the attribute would drift on every plan and force updates.
	if !req.Plan.Raw.IsNull() && !req.State.Raw.IsNull() && req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	// F-03: the timestamp only resets when the extended options change, so a
	// timeouts-only plan (options unchanged) must keep the stored value — the
	// update path persists it locally without a remote write, and an unknown
	// here would drift every subsequent plan. The comparison normalizes through
	// vpcConfigOptionsFromModel/vpcConfigOptionsEqual (review 266068864): the
	// raw types.Map.Equal treats null and {} as different, while the apply-side
	// fast path treats them as unchanged — a mismatch here would plan an
	// unknown created_at for a no-op update and fail the post-apply
	// consistency check.
	//
	// F-01 of review_89e5540eb7cc3c3792fa62edc28987e4: the pin above may only
	// fire when the planned extended_options are fully known.
	// vpcConfigOptionsFromModel normalizes a wholly unknown map to nil, which
	// would compare equal to an old null/{} and pin the stored timestamp — but
	// apply may then resolve the map non-empty and UpdateVpcConfig resets
	// createdAt on every write, so the promised-known plan value fails the
	// post-apply consistency check ("was known, but now unknown"). A plan whose
	// options are wholly or partially unknown cannot prove the options
	// unchanged and keeps created_at unknown, mirroring the apply-side fast
	// path's own IsUnknown guard.
	var planOptions, stateOptions types.Map
	optionsDiags := req.Plan.GetAttribute(ctx, path.Root("extended_options"), &planOptions)
	optionsDiags.Append(req.State.GetAttribute(ctx, path.Root("extended_options"), &stateOptions)...)
	planOptionsMap, planOptionsErr := vpcConfigOptionsFromModel(ctx, planOptions)
	stateOptionsMap, stateOptionsErr := vpcConfigOptionsFromModel(ctx, stateOptions)
	if !optionsDiags.HasError() && planOptionsErr == nil && stateOptionsErr == nil &&
		vpcConfigOptionsFullyKnown(planOptions) && vpcConfigOptionsFullyKnown(stateOptions) &&
		vpcConfigOptionsEqual(planOptionsMap, stateOptionsMap) {
		resp.PlanValue = req.StateValue
		return
	}
	resp.PlanValue = types.StringUnknown()
}

// vpcConfigOptionsFullyKnown reports whether an extended_options value is free
// of unknowns: null and known maps qualify, a wholly unknown map and a map
// with any unknown element do not (F-01 of
// review_89e5540eb7cc3c3792fa62edc28987e4). Only a fully known plan can prove
// the options unchanged, which is what pins the stored created_at.
func vpcConfigOptionsFullyKnown(v types.Map) bool {
	if v.IsNull() {
		return true
	}
	if v.IsUnknown() {
		return false
	}
	for _, element := range v.Elements() {
		if element.IsUnknown() {
			return false
		}
	}
	return true
}
