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

	if err := r.updateVpcConfig(ctx, []interface{}{vpcConfigUpdateObject(vpcId, options)}, nil, r.vpcConfigRemainingUntil(deadline)); err != nil {
		// The write may have taken effect even though the call reported an
		// error (a lost response): keep the entry managed when a re-read still
		// finds it, so a retry or refresh converges instead of orphaning it.
		r.keepVpcConfigEntryManagedIfPresent(ctx, resp, plan, vpcId)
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
	entry, err := r.findVpcConfigEntry(ctx, vpcId, vpcConfigReadTimeout)
	if err == nil && entry != nil {
		if model, modelErr := vpcConfigModelFromEntry(ctx, plan, vpcId, entry, plan.Timeouts); modelErr == nil {
			resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, vpcConfigModelFromPlan(plan, vpcId))...)
}

// keepVpcConfigEntryManagedIfPresent records the entry in the state when the
// write call of a create reported an error but a re-read still returns the
// entry: the upsert was committed even though the client saw a failure, so the
// entry stays managed instead of being orphaned behind the failed create. When
// the re-read itself fails the write outcome is unknown — the entry may well be
// committed — so the plan-backed state keeps it managed and a later refresh
// removes it when it turns out the write never landed (Read drops the resource
// when the entry is absent). Only a re-read that succeeds without the entry
// writes no state, because claiming an entry the service confirms to be absent
// would fabricate management.
func (r *vpcConfigResource) keepVpcConfigEntryManagedIfPresent(ctx context.Context, resp *resource.CreateResponse, plan vpcConfigResourceModel, vpcId string) {
	entry, err := r.findVpcConfigEntry(ctx, vpcId, vpcConfigReadTimeout)
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, vpcConfigModelFromPlan(plan, vpcId))...)
		return
	}
	if entry == nil {
		return
	}
	if model, modelErr := vpcConfigModelFromEntry(ctx, plan, vpcId, entry, plan.Timeouts); modelErr == nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
		return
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

	// Verify the entry is gone so a silent no-op delete does not read as success.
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
		time.Sleep(5 * time.Second)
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
		time.Sleep(5 * time.Second)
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
	resp.PlanValue = types.StringUnknown()
}
