package vpc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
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

// Resource and lifecycle constants of alicloud_vpc_prefix_list_entry.
//
// The resource ID is "<PrefixListId>#<Cidr>" (for example
// "pl-4gw8vnh0q2b7xxxxxxxx#10.0.0.0/8"). The separator is '#' rather than ':' because
// IPv6 CIDRs contain colons of their own.
const (
	prefixListEntryTypeName       = "alicloud_vpc_prefix_list_entry"
	prefixListEntryIdSeparator    = "#"
	prefixListEntryCreateTimeout  = 10 * time.Minute
	prefixListEntryUpdateTimeout  = 5 * time.Minute
	prefixListEntryDeleteTimeout  = 10 * time.Minute
	prefixListEntryIdPrefixRegexp = `^pl-[a-z0-9]+$`
)

var (
	_ resource.Resource                = &prefixListEntryResource{}
	_ resource.ResourceWithImportState = &prefixListEntryResource{}
	_ resource.ResourceWithModifyPlan  = &prefixListEntryResource{}
)

func NewPrefixListEntryResource() resource.Resource {
	return &prefixListEntryResource{}
}

type prefixListEntryResource struct {
	fwadapt.ResourceBase
}

type prefixListEntryResourceModel struct {
	Id           types.String   `tfsdk:"id"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
	PrefixListId types.String   `tfsdk:"prefix_list_id"`
	Cidr         types.String   `tfsdk:"cidr"`
	Description  types.String   `tfsdk:"description"`
	RegionId     types.String   `tfsdk:"region_id"`
	Status       types.String   `tfsdk:"status"`
}

// prefixListEntryDescriptionValidator validates the entry description against the
// backend's ValidationUtils, as ModifyVpcPrefixList applies it: the pattern
// "^(?!http://)(?!https://).{0,128}$" plus a surrogate-pair rejection. The pattern's
// Java semantics matter to a Terraform client: Java's "." excludes the line
// terminators \n, \r, U+0085, U+2028 and U+2029, and an astral character (a code
// point at or above U+10000) is a surrogate pair in UTF-16, which the backend rejects
// outright. Both spellings fail here up front with a precise message instead of
// surfacing as a backend IllegalParam.CidrName. Unlike the entrys block of
// alicloud_vpc_prefix_list, the contract does not restrict the character set beyond
// that, so a leading letter or ASCII-only text is not required. The 1-character
// minimum follows the official contract of AddPrefixListEntry.N.Description ("描述
// 长度为1～128个字符"): the contract defines no empty-value semantics and offers no
// parameter for clearing the description of an existing entry, so an empty value is
// never a legal write; a plan that drops a non-null description to null is rejected
// by ModifyPlan before any request is sent.
type prefixListEntryDescriptionValidator struct{}

func (v prefixListEntryDescriptionValidator) Description(context.Context) string {
	return "value must be 1 to 128 characters in length, must not start with `http://` or `https://`, and must not contain line terminators or characters outside the Unicode Basic Multilingual Plane"
}

func (v prefixListEntryDescriptionValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v prefixListEntryDescriptionValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	if runes := utf8.RuneCountInString(value); runes < 1 || runes > 128 {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Description",
			fmt.Sprintf("The description must be 1 to 128 characters in length, but has %d characters.", runes),
		)
		return
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Description",
			fmt.Sprintf("The description must not start with `http://` or `https://`, but got %q.", value),
		)
		return
	}
	if !utf8.ValidString(value) {
		// Terraform strings are valid UTF-8, so this is defensive; it keeps the backend
		// parity below meaningful even if a caller bypasses that invariant.
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid Description",
			"The description contains invalid UTF-8.",
		)
		return
	}
	for _, r := range value {
		switch r {
		case '\n', '\r', '\u0085', '\u2028', '\u2029':
			// Java's regex "." — the class the backend pattern validates the
			// description with — does not match line terminators.
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid Description",
				fmt.Sprintf("The description must not contain line terminators, but contains %q.", r),
			)
			return
		}
		if r >= 0x10000 {
			// Every code point at or above U+10000 is a surrogate pair in UTF-16, and
			// the backend rejects surrogate pairs in the description.
			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Invalid Description",
				fmt.Sprintf("The description must not contain characters outside the Unicode Basic Multilingual Plane, but contains %q.", r),
			)
			return
		}
	}
}

// prefixListEntryCidrValidator validates that cidr is a well-formed IPv4 or IPv6 CIDR.
// The ip_version match against the parent prefix list is checked at apply time in
// Create, because the parent's IpVersion is only observable through the API.
type prefixListEntryCidrValidator struct{}

func (v prefixListEntryCidrValidator) Description(context.Context) string {
	return "value must be a valid IPv4 or IPv6 CIDR block, such as 10.0.0.0/8 or 2001:db8::/32"
}

func (v prefixListEntryCidrValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v prefixListEntryCidrValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, _, err := net.ParseCIDR(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid CIDR block",
			fmt.Sprintf("%s is not a valid IPv4 or IPv6 CIDR block: %s", req.ConfigValue.ValueString(), err),
		)
	}
}

func (r *prefixListEntryResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = prefixListEntryTypeName
}

func (r *prefixListEntryResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a VPC Prefix List Entry resource. It manages a single CIDR entry of a prefix list " +
			"independently, so entries can be split across Terraform modules or states.",
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"prefix_list_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(prefixListEntryIdPrefixRegexp),
						"The prefix list ID must start with `pl-`, such as pl-4gw8vnh0q2b7xxxxxxxx."),
				},
			},
			"cidr": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					prefixListEntryCidrRequiresReplace{},
				},
				Validators: []validator.String{
					prefixListEntryCidrValidator{},
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					prefixListEntryDescriptionValidator{},
				},
			},
			"region_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			// status is Computed with UseStateForUnknown, like id and region_id: on an
			// in-place update the plan for a Computed-only attribute defaults to unknown,
			// which both leaves a permanent "(known after apply)" diff in every plan and
			// makes an applied unknown (from writing the planned value back) fail with
			// "Provider returned invalid result object after apply". Copying the prior
			// value keeps the plan clean, and Update writing the planned status back
			// preserves the plan-versus-apply consistency when the live status moved on
			// (a refresh that landed in another module's Modifying window); the next
			// refresh reads the live value. Create plans an unknown status (no prior
			// state), so its live value applies.
			"status": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

// prefixListEntryNoClearDetail is the shared explanation for rejecting a description
// clear, used by both the plan-phase rejection (ModifyPlan) and the Update write guard
// so the two report the same contract and remedy. priorDescription is the description
// currently recorded in state; the entry keeps it, because no write is performed.
func prefixListEntryNoClearDetail(priorDescription string) string {
	return fmt.Sprintf(
		"The description of an existing CIDR entry cannot be cleared: ModifyVpcPrefixList has no native way to do it (the contract documents AddPrefixListEntry.N.Description as 1 to 128 characters with no empty-value clear semantics, and RemovePrefixListEntry removes the whole entry), and emulating a clear by removing and re-adding the entry is not atomic — it would briefly withdraw the CIDR from every resource associated with the prefix list, and a failed re-add would leave the entry missing. The entry keeps its current description %q and no changes were sent to the cloud. To recreate the entry without a description, remove this resource from the configuration and apply, then re-add it without the description attribute.",
		priorDescription,
	)
}

// ModifyPlan rejects clearing the description of an existing entry at plan time. The
// ModifyVpcPrefixList contract has no native clear: AddPrefixListEntry.N.Description is
// documented as 1 to 128 characters with no empty-value clear semantics (and Add on an
// already-present CIDR only changes the description), while RemovePrefixListEntry
// removes the whole entry. Emulating a clear by removing and re-adding the entry is
// not atomic — it withdraws the CIDR from every resource associated with the prefix
// list for the whole convergence window, and a failed re-add leaves the entry missing —
// so an update whose plan drops a non-null description to null is rejected before any
// write. Create (no prior state), destroy (null plan) and replacements skip the check:
// an entry may be created without a description, and a replacement destroys the old
// entry and creates a fresh one. Update re-checks the same condition as a write-time
// guard.
func (r *prefixListEntryResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Create: there is no prior description to clear. Destroy: the plan itself is null.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state prefixListEntryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A replacement destroys this entry and creates a fresh one: an entry without a
	// description stays creatable, so the old description is not a clear to reject.
	// The ForceNew attributes are prefix_list_id and cidr; RequiresReplace covers their
	// markers and the direct comparison covers a plan that carries a replacement for
	// any other reason.
	if len(resp.RequiresReplace) > 0 ||
		!plan.PrefixListId.Equal(state.PrefixListId) ||
		!plan.Cidr.Equal(state.Cidr) {
		return
	}
	if plan.Description.IsNull() && !state.Description.IsNull() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: clearing the description is not supported", prefixListEntryTypeName),
			prefixListEntryNoClearDetail(state.Description.ValueString()),
		)
	}
}

// prefixListEntryCidrRequiresReplace decides cidr replacement by network equality
// instead of string equality — the same comparison Read and Update already match
// entries by (prefixListEntryCidrEqual). One IPv6 network admits several spellings
// (2408:4004:0000::/48 and 2408:4004::/48 are the same prefix), and the built-in
// stringplanmodifier.RequiresReplace, which compares the strings, would plan a
// replacement for the spelling change alone. The default replace order removes the
// old entry before creating the new one, withdrawing the CIDR from every resource
// associated with the prefix list for a whole convergence window — a routing
// interruption with no actual change to apply. An equivalent spelling instead plans
// the prior value, which keeps the plan clean (no replacement, no Update, no
// ModifyVpcPrefixList call) and leaves the ID and the state on the spelling the
// resource was created with, while the API keeps receiving the canonical form
// (prefixListEntryCidrForApi). A different network still requires the replacement.
// An update whose planned cidr is not yet known also plans the replacement, the
// same decision the built-in modifier makes for an unknown plan value with a known
// state (CLI-verified side by side at commit 543459c5: the built-in marked a
// replacement, this modifier left an in-place update). Terraform rejects a final
// plan that widens the saved action as an inconsistent final plan, so a
// pass-through would fail the apply when the value resolves to a different
// network; deciding the replacement up front keeps the saved and final plans on
// the same action, and a value that resolves to the same network replaces, which
// is also what the built-in does with an unknown plan value.
type prefixListEntryCidrRequiresReplace struct{}

func (m prefixListEntryCidrRequiresReplace) Description(context.Context) string {
	return "plan a replacement when the CIDR names a different network or is not yet known: equivalent spellings of the same prefix keep the entry in place"
}

func (m prefixListEntryCidrRequiresReplace) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m prefixListEntryCidrRequiresReplace) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Create: no prior spelling to keep. Destroy: no planned entry. Equal
	// values: no decision to make. These are the built-in RequiresReplace
	// guards, kept in the same order.
	if req.State.Raw.IsNull() {
		return
	}
	if req.Plan.Raw.IsNull() {
		return
	}
	if req.PlanValue.Equal(req.StateValue) {
		return
	}
	// A null end of the pair, or a state that is not yet concrete, leaves nothing
	// to compare: pass the plan through and let the next refresh decide.
	if req.PlanValue.IsNull() || req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}
	// An update whose cidr is not yet known plans the replacement, the same
	// decision the built-in RequiresReplace makes for this shape. The plan value
	// stays unknown — only the action is decided here. Deciding it now keeps the
	// saved and final plans on the same action: an unknown pass-through would
	// save an in-place update that apply widens to a replacement once the value
	// resolves to a different network, which Terraform rejects as an
	// inconsistent final plan. A value that resolves to the same network still
	// replaces, which is also what the built-in does with an unknown plan value.
	if req.PlanValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}
	if prefixListEntryCidrEqual(req.PlanValue.ValueString(), req.StateValue.ValueString()) {
		// The same network under a different spelling: plan the prior value so
		// the plan is clean. No replacement runs and no ModifyVpcPrefixList is
		// sent — the CIDR is never withdrawn from the resources associated
		// with the prefix list, and the composite ID keeps its original
		// spelling.
		resp.PlanValue = req.StateValue
		return
	}
	// A different network: the entry must be replaced, exactly as the built-in
	// modifier decided.
	resp.RequiresReplace = true
}

// prefixListEntryIdParts splits the resource ID into the prefix list ID and the CIDR.
// The CIDR may itself contain ':' (IPv6) but never '#'.
func prefixListEntryIdParts(id string) (prefixListId, cidr string, err error) {
	parts := strings.SplitN(id, prefixListEntryIdSeparator, 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid %s resource ID %q: want the form <prefix-list-id>%s<cidr>, such as pl-4gw8vnh0q2b7xxxxxxxx%s10.0.0.0/8", prefixListEntryTypeName, id, prefixListEntryIdSeparator, prefixListEntryIdSeparator)
	}
	return parts[0], parts[1], nil
}

// prefixListEntryCidrFamily reports the IpVersion family a CIDR belongs to: "IPV4" or
// "IPV6". The prefix list's IpVersion is uppercased and trimmed by the caller, so the
// comparison is direct.
func prefixListEntryCidrFamily(cidr string) string {
	if ip, _, err := net.ParseCIDR(cidr); err == nil && ip.To4() == nil {
		return "IPV6"
	}
	return "IPV4"
}

// errPrefixListEntryMissing reports that the CIDR is no longer present in the prefix
// list. Read turns it into a state removal, so a manually deleted entry is recreated by
// the next plan.
var errPrefixListEntryMissing = errors.New("prefix list entry is missing from the prefix list")

// prefixListEntryModel refreshes the model from the live entry and parent prefix list.
// The entry is located through the full paginated entry set because
// GetVpcPrefixListEntries has no Cidr filter. A missing entry reports
// errPrefixListEntryMissing; the caller decides whether that removes state (Read) or
// fails the operation (Create and Update waits already guarantee presence before this
// runs).
func prefixListEntryModel(ctx context.Context, s *prefixListEntryService, state prefixListEntryResourceModel) (prefixListEntryResourceModel, error) {
	prefixListId, cidr, err := prefixListEntryIdParts(state.Id.ValueString())
	if err != nil {
		return state, err
	}

	parent, err := s.DescribePrefixList(ctx, prefixListId)
	if err != nil {
		return state, err
	}

	entry, err := s.FindPrefixListEntry(ctx, prefixListId, cidr)
	if err != nil {
		return state, err
	}
	if entry == nil {
		return state, fmt.Errorf("%w: entry %s in prefix list %s", errPrefixListEntryMissing, cidr, prefixListId)
	}

	model := prefixListEntryResourceModel{
		Id:           state.Id,
		Timeouts:     state.Timeouts,
		PrefixListId: types.StringValue(prefixListId),
		Cidr:         types.StringValue(cidr),
		Description:  prefixListEntryString(entry["Description"]),
		Status:       prefixListEntryString(parent["Status"]),
	}
	if region, ok := parent["RegionId"].(string); ok && region != "" {
		model.RegionId = types.StringValue(region)
	} else {
		model.RegionId = types.StringValue(s.client.RegionId)
	}
	return model, nil
}

// prefixListEntryString maps a response value to a types.String, treating nil and empty
// values as null so a missing optional description does not overwrite configured state.
func prefixListEntryString(raw interface{}) types.String {
	if raw == nil {
		return types.StringNull()
	}
	if s, ok := raw.(string); ok {
		if s == "" {
			return types.StringNull()
		}
		return types.StringValue(s)
	}
	return types.StringValue(fmt.Sprint(raw))
}

// prefixListEntryParentDeleted re-reads the prefix list to decide whether a
// ResourceNotFound.PrefixList write failure really reports a deleted parent. That code
// has a second reading: the backend's PrefixListEntity throws
// OperationDeniedException("PrefixList") for ECS-sourced and other unmodifiable lists,
// and POP renames it to ResourceNotFound.PrefixList per operations/ModifyVpcPrefixList
// — clients cannot tell the two apart. The read can: a deleted parent stays not-found,
// while a denied parent still exists. It returns true only when the read positively
// confirms the list is gone; a parent that still exists (the write was denied) and a
// read that cannot decide both return false, keeping the write error visible instead
// of faking a destroy that never happened.
func prefixListEntryParentDeleted(ctx context.Context, s *prefixListEntryService, prefixListId string) bool {
	_, err := s.DescribePrefixList(ctx, prefixListId)
	return err != nil && errs.IsProviderNotFound(err)
}

func (r *prefixListEntryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan prefixListEntryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, prefixListEntryCreateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	prefixListId := plan.PrefixListId.ValueString()
	cidr := plan.Cidr.ValueString()
	s := &prefixListEntryService{r.Meta()}

	// The write slot is taken before the operation timeout starts so the budget covers
	// the write and its convergence rather than the queue in front of it, and the
	// acquisition is abandoned when Terraform interrupts the operation while it is
	// still queued.
	unlock, locked := lockPrefixListEntry(ctx, prefixListId)
	if !locked {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for the write slot of prefix list %s", prefixListEntryTypeName, prefixListId),
			ctx.Err().Error(),
		)
		return
	}
	defer unlock()

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// The parent must exist and hold entries of the entry's address family. A family
	// mismatch is rejected up front instead of surfacing as an opaque API error. The
	// comparison only runs on a recognisable IpVersion: a response without the field
	// must not reject same-family CIDRs, and the backend judges anything else.
	parent, err := s.DescribePrefixList(opCtx, prefixListId)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the prefix list", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	if ipVersion := strings.ToUpper(strings.TrimSpace(fmt.Sprint(parent["IpVersion"]))); (ipVersion == "IPV4" || ipVersion == "IPV6") && ipVersion != prefixListEntryCidrFamily(cidr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: cidr does not match the prefix list ip version", prefixListEntryTypeName),
			fmt.Sprintf("prefix list %s holds %s entries, but cidr %s is %s. Choose a cidr of the same family.", prefixListId, ipVersion, cidr, prefixListEntryCidrFamily(cidr)),
		)
		return
	}

	if entry, err := s.FindPrefixListEntry(opCtx, prefixListId, cidr); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the current entries", prefixListEntryTypeName),
			err.Error(),
		)
		return
	} else if entry != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: entry already exists", prefixListEntryTypeName),
			fmt.Sprintf("prefix list %s already contains the cidr %s. Import the existing entry with `terraform import` instead of creating a duplicate.", prefixListId, cidr),
		)
		return
	}

	description := plan.Description.ValueString()
	request := map[string]interface{}{
		"PrefixListId":                     prefixListId,
		"RegionId":                         s.client.RegionId,
		"AddPrefixListEntry.1.Cidr":        prefixListEntryCidrForApi(cidr),
		"AddPrefixListEntry.1.Description": description,
	}
	entryId := fmt.Sprintf("%s%s%s", prefixListId, prefixListEntryIdSeparator, cidr)
	if _, err := s.ModifyPrefixListEntries(opCtx, request, operationTimeout); err != nil {
		if isPrefixListEntryModifyRejected(err) {
			// A deterministic business rejection — the entry count at the cap
			// (OperationFailed.CidrCountExceedMaxCount), a duplicate CIDR, a
			// malformed parameter, a quota fence, a missing or protected parent —
			// evaluated the request and created nothing. The state stays empty:
			// recording the ID anyway would leave a phantom the next refresh
			// cannot resolve against this list, and if a second config later
			// creates an entry for the same CIDR, destroying the phantom would
			// remove that second config's entry.
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: adding the entry", prefixListEntryTypeName),
				err.Error(),
			)
			return
		}
		// Every other failure is an unknown outcome, not a verdict: a deadline
		// that fired mid-flight, a lost or undecodable response, or a transient
		// code that outlived its retry budget leaves the entry's existence
		// undecided. The ID is recorded the same way as after an accepted write —
		// an entry that was never applied self-corrects (the next refresh reads
		// it as absent and drops the state, and destroying an absent entry is a
		// no-op), while an applied entry without an ID would be an orphan only
		// `terraform import` can recover.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(entryId))...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: adding the entry", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}

	// From here the write was accepted: the composite ID is fixed before any wait can
	// fail, and every failure path below records it in state so the entry stays
	// manageable (destroyable, refreshable) instead of leaking as an orphan that only
	// `terraform import` can recover.
	plan.Id = types.StringValue(entryId)

	// Entries have no status of their own; convergence is observable only through the
	// parent prefix list's Status, which goes Modifying until every associated resource
	// has received the re-pushed CIDR list.
	if err := s.WaitForPrefixListStatus(opCtx, prefixListId, []string{"Created"}, operationTimeout); err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for prefix list %s to become Created", prefixListEntryTypeName, prefixListId),
			errs.WrapErrorf(err, errs.IdMsg, prefixListId).Error(),
		)
		return
	}
	if _, err := s.WaitForPrefixListEntry(opCtx, prefixListId, cidr, description, operationTimeout); err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for entry %s to appear", prefixListEntryTypeName, cidr),
			errs.WrapErrorf(err, errs.IdMsg, prefixListId).Error(),
		)
		return
	}

	model, err := prefixListEntryModel(opCtx, s, plan)
	if err != nil {
		// The entry was created; keep the ID in state so the resource stays trackable and
		// can be destroyed or imported instead of leaking.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), plan.Id)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: reading the entry after create", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = plan.Timeouts
	// A replacement plan carries a known status copied from the prior state by
	// UseStateForUnknown, and that planned value must be applied as-is; a first create
	// plans an unknown status, so the live value applies.
	if !plan.Status.IsUnknown() {
		model.Status = plan.Status
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *prefixListEntryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state prefixListEntryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	s := &prefixListEntryService{r.Meta()}
	model, err := prefixListEntryModel(ctx, s, state)
	if err != nil {
		// The prefix list or the entry no longer exists: both a parent-list deletion and
		// a manual entry removal empty the state so the next plan recreates the entry.
		if errs.IsProviderNotFound(err) || errors.Is(err, errPrefixListEntryMissing) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *prefixListEntryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan prefixListEntryResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state prefixListEntryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, prefixListEntryUpdateTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Adding an existing CIDR updates its description in place (the contract of
	// AddPrefixListEntry.N.Cidr: a CIDR that is already in the prefix list only has its
	// Description changed), so description changes must not force replacement.
	prefixListId, cidr, err := prefixListEntryIdParts(plan.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: parsing the resource ID", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	if plan.PrefixListId.ValueString() != prefixListId || plan.Cidr.ValueString() != cidr {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: unexpected ID change", prefixListEntryTypeName),
			fmt.Sprintf("prefix_list_id and cidr are ForceNew; the plan changed them to %s/%s while the resource ID is %s", plan.PrefixListId.ValueString(), plan.Cidr.ValueString(), plan.Id.ValueString()),
		)
		return
	}

	description := plan.Description.ValueString()
	s := &prefixListEntryService{r.Meta()}

	// Write-time guard behind the plan-phase rejection in ModifyPlan: clearing the
	// description of an existing entry (a null or empty plan value against a non-null
	// state value — the state never stores the empty string, prefixListEntryString
	// normalises it to null) is unsupported and must not fall back to remove-then-add,
	// which is not atomic and briefly withdraws the CIDR from every resource associated
	// with the prefix list. The rejection happens before the write slot is taken and
	// before any Add or Remove request, so the entry, its description and every
	// associated resource stay untouched.
	if description == "" && !state.Description.IsNull() {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: clearing the description is not supported", prefixListEntryTypeName),
			prefixListEntryNoClearDetail(state.Description.ValueString()),
		)
		return
	}

	// No description change means nothing to write; the write slot is not taken and
	// only state is refreshed.
	if plan.Description.Equal(state.Description) {
		opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
		defer cancel()
		model, err := prefixListEntryModel(opCtx, s, plan)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading the entry", prefixListEntryTypeName),
				err.Error(),
			)
			return
		}
		model.Timeouts = plan.Timeouts
		model.Status = plan.Status
		resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
		return
	}

	// The write slot is taken before the operation timeout starts so the budget covers
	// the write and its convergence rather than the queue in front of it, and the
	// acquisition is abandoned when Terraform interrupts the operation while it is
	// still queued.
	unlock, locked := lockPrefixListEntry(ctx, prefixListId)
	if !locked {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for the write slot of prefix list %s", prefixListEntryTypeName, prefixListId),
			ctx.Err().Error(),
		)
		return
	}
	defer unlock()

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	if _, err := s.DescribePrefixList(opCtx, prefixListId); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the prefix list", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}

	// A single Add renames the entry in place. The clear guard above has already
	// returned, so the description written here is always non-empty. Sending Add and
	// Remove for the same CIDR in one request would be rejected with
	// DuplicatedParam.CidrBlock, and remove-then-add in two requests is not atomic, so
	// it is never used to emulate a clear.
	request := map[string]interface{}{
		"PrefixListId":                     prefixListId,
		"RegionId":                         s.client.RegionId,
		"AddPrefixListEntry.1.Cidr":        prefixListEntryCidrForApi(cidr),
		"AddPrefixListEntry.1.Description": description,
	}
	if _, err := s.ModifyPrefixListEntries(opCtx, request, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: renaming the entry", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}

	if err := s.WaitForPrefixListStatus(opCtx, prefixListId, []string{"Created"}, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for prefix list %s to become Created", prefixListEntryTypeName, prefixListId),
			errs.WrapErrorf(err, errs.IdMsg, prefixListId).Error(),
		)
		return
	}
	if _, err := s.WaitForPrefixListEntry(opCtx, prefixListId, cidr, description, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: waiting for entry %s to carry the new description", prefixListEntryTypeName, cidr),
			errs.WrapErrorf(err, errs.IdMsg, prefixListId).Error(),
		)
		return
	}

	model, err := prefixListEntryModel(opCtx, s, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: reading the entry after update", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	model.Timeouts = plan.Timeouts
	// The applied status must match the planned one exactly: a refresh that landed in
	// another module's write window leaves "Modifying" in the plan while this update's
	// waits converge to "Created", and core rejects the difference as an inconsistent
	// result after apply. The next refresh reads the live value.
	model.Status = plan.Status
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *prefixListEntryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state prefixListEntryResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, prefixListEntryDeleteTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	prefixListId, cidr, err := prefixListEntryIdParts(state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: parsing the resource ID", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	s := &prefixListEntryService{r.Meta()}

	// The write slot is taken before the operation timeout starts so the budget covers
	// the write and its convergence rather than the queue in front of it, and the
	// acquisition is abandoned when Terraform interrupts the operation while it is
	// still queued.
	unlock, locked := lockPrefixListEntry(ctx, prefixListId)
	if !locked {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the write slot of prefix list %s", prefixListEntryTypeName, prefixListId),
			ctx.Err().Error(),
		)
		return
	}
	defer unlock()

	opCtx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	// A deleted prefix list holds no entries, so the entry is already gone: report
	// success instead of failing the destroy of an already-destroyed parent.
	if _, err := s.DescribePrefixList(opCtx, prefixListId); err != nil {
		if errs.IsProviderNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the prefix list", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}

	// An entry that is already absent (removed manually or by another module) makes the
	// delete idempotent. An entry set whose read hung past its own read budget is also
	// not observable, so the pre-read is skipped instead of failing the destroy. The
	// Modify below is idempotent for the same reason, because the backend silently
	// skips a CIDR that is already absent; a ResourceNotFound.PrefixList from the
	// Modify is decided separately in the write block below, where the code's two
	// readings are told apart.
	entry, err := s.FindPrefixListEntry(opCtx, prefixListId, cidr)
	if err != nil && !isPrefixListEntrySetUnreadable(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: reading the current entries", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}
	if err == nil && entry == nil {
		return
	}

	request := map[string]interface{}{
		"PrefixListId":                        prefixListId,
		"RegionId":                            s.client.RegionId,
		"RemovePrefixListEntry.1.Cidr":        prefixListEntryCidrForApi(cidr),
		"RemovePrefixListEntry.1.Description": state.Description.ValueString(),
	}
	if _, err := s.ModifyPrefixListEntries(opCtx, request, operationTimeout); err != nil {
		// ResourceNotFound.PrefixList on this write has two readings: the parent prefix
		// list is really gone (an entry of a deleted list is already destroyed), or the
		// write was denied — the backend's OperationDeniedException("PrefixList"),
		// thrown for ECS-sourced and other unmodifiable lists, is renamed by POP per
		// operations/ModifyVpcPrefixList, so clients see the same code for both. The
		// pre-read above already proves the parent existed when this operation started,
		// so a fresh read decides: swallow only when it positively confirms the list is
		// gone; a parent that still exists (the write was denied) and a read that
		// cannot decide both keep the write error visible, because reporting success
		// there would fake a destroy that never happened.
		if errs.IsExpectedErrors(err, []string{"ResourceNotFound.PrefixList"}) &&
			prefixListEntryParentDeleted(opCtx, s, prefixListId) {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: removing the entry", prefixListEntryTypeName),
			err.Error(),
		)
		return
	}

	// After the removal the parent list returns to Created; a concurrent destroy of the
	// prefix list itself also removes the entry, and the wait accepts that "Deleted"
	// terminal just the same instead of spending the whole delete timeout on a state
	// that no longer changes.
	if err := s.WaitForPrefixListStatus(opCtx, prefixListId, []string{"Created", "Deleted"}, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for prefix list %s to settle after the removal", prefixListEntryTypeName, prefixListId),
			errs.WrapErrorf(err, errs.IdMsg, prefixListId).Error(),
		)
		return
	}
	if err := s.WaitForPrefixListEntryRemoved(opCtx, prefixListId, cidr, operationTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for entry %s to disappear", prefixListEntryTypeName, cidr),
			errs.WrapErrorf(err, errs.IdMsg, prefixListId).Error(),
		)
		return
	}
}

func (r *prefixListEntryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
