package dlfnext

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	catalogTypeName    = "alicloud_dlf_next_catalog"
	catalogTimeout     = 5 * time.Minute
	catalogReadTimeout = time.Minute
)

var (
	_ resource.Resource                = &catalogResource{}
	_ resource.ResourceWithImportState = &catalogResource{}
)

func NewCatalogResource() resource.Resource {
	return &catalogResource{}
}

type catalogResource struct {
	fwadapt.ResourceBase
}

type catalogResourceModel struct {
	Id            types.String   `tfsdk:"id"`
	Name          types.String   `tfsdk:"name"`
	Type          types.String   `tfsdk:"type"`
	Options       types.Map      `tfsdk:"options"`
	RemoteOptions types.Map      `tfsdk:"remote_options"`
	IsShared      types.Bool     `tfsdk:"is_shared"`
	ShareId       types.String   `tfsdk:"share_id"`
	CatalogId     types.String   `tfsdk:"catalog_id"`
	Status        types.String   `tfsdk:"status"`
	Owner         types.String   `tfsdk:"owner"`
	CreatedAt     types.String   `tfsdk:"created_at"`
	CreatedBy     types.String   `tfsdk:"created_by"`
	UpdatedAt     types.String   `tfsdk:"updated_at"`
	UpdatedBy     types.String   `tfsdk:"updated_by"`
	Timeouts      timeouts.Value `tfsdk:"timeouts"`
}

func (r *catalogResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = catalogTypeName
}

func (r *catalogResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a DLF Next Catalog resource.",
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
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Description: "The name of the catalog. The name must be unique within the region.",
			},
			"type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("PAIMON", "ICEBERG"),
				},
				Description: "The catalog type. Valid values: `PAIMON`, `ICEBERG`.",
			},
			"options": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The option keys managed by Terraform. Both `options = {}` and omitting `options` mean the managed set is empty.",
			},
			"remote_options": schema.MapAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The full remote options returned by GetCatalog, including server defaults and unmanaged keys.",
			},
			"is_shared": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
					boolplanmodifier.UseStateForUnknown(),
				},
				Description: "Whether the catalog is shared. Omitted means the field is not sent; `false` is sent explicitly.",
			},
			"share_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				Description: "The share ID issued by DLF catalog sharing. Must be non-empty when configured.",
			},
			"catalog_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: "The ID of the catalog (`clg-...`). The DLF permission APIs address a catalog by this ID, not by its name.",
			},
			"status":     schema.StringAttribute{Computed: true},
			"owner":      schema.StringAttribute{Computed: true},
			"created_at": schema.StringAttribute{Computed: true, Description: "Creation time in milliseconds since the epoch, as a string."},
			"created_by": schema.StringAttribute{Computed: true},
			"updated_at": schema.StringAttribute{Computed: true, Description: "Update time in milliseconds since the epoch, as a string."},
			"updated_by": schema.StringAttribute{Computed: true},
		},
	}
}

func (r *catalogResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config catalogResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, catalogTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	service := NewService(r.Meta())
	name := plan.Name.ValueString()
	deadline := time.Now().Add(operationTimeout)

	// Pre-create existence check: CreateCatalog has no idempotency token and
	// the name is unique, so an existing catalog must not be adopted.
	if _, preErr := service.DescribeCatalogWithRetryTimeout(ctx, name, remainingUntil(deadline)); preErr == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", catalogTypeName),
			"a DlfNext Catalog with this name already exists; run `terraform import "+catalogTypeName+".<name> <name>` to manage it instead of creating it",
		)
		return
	} else if !IsCatalogNotFoundError(preErr) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: checking the catalog name", catalogTypeName),
			errs.WrapErrorf(preErr, "checking DlfNext Catalog %s", name).Error(),
		)
		return
	}

	// Raw configuration prevents replacement from replaying prior Optional+Computed state.
	request, buildErr := buildCatalogCreateBody(ctx, config)
	if buildErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Creating %s", catalogTypeName), buildErr.Error())
		return
	}

	action := catalogCollectionAction

	// A synchronous Create call cannot return past an in-flight response. Any
	// error is reconciled without replaying the non-idempotent request.
	postAttempted := false
	err := runCatalogCreateWithDeadline(deadline, func() error {
		postAttempted = true
		_, createErr := service.CreateCatalog(request)
		return createErr
	})
	getObs := catalogGetAbsent
	preservePending := false
	if err != nil {
		if IsCatalogBackendCapacityError(err) {
			err = fmt.Errorf("DLF backend capacity limit reached for catalog %s in this account/Region; CreateCatalog was not retried to avoid worsening the cleanup quota. Server message: %s. Wait for the backend to reap recently-created catalogs or use a different account/Region", name, err.Error())
		} else {
			alreadyExists := isCatalogAlreadyExistsError(err)
			explicitClient := isCatalogExplicitClientError(err)
			retryable := catalogRetryableError(err)
			if !alreadyExists && !explicitClient {
				if _, gErr := service.DescribeCatalogWithRetryTimeout(ctx, name, remainingUntil(deadline)); gErr == nil {
					getObs = catalogGetFound
				} else if IsCatalogNotFoundError(gErr) {
					getObs = catalogGetAbsent
				} else {
					getObs = catalogGetOtherError
				}
				// The pre-create check proved the name was absent before the
				// POST, so a found or unresolvable remote state means this
				// run's POST may have committed. A single post-error NotFound
				// is not proof of absence either: the create waiter itself
				// treats a brief NotFound as eventual-consistency pending, so
				// the catalog may exist but not be visible yet. In every
				// unresolvable case persisting the pending identity keeps the
				// possibly created catalog managed: the error still fails the
				// apply and taints the resource, so the next plan proposes
				// destroying it — a no-op on 404 — instead of orphaning it.
				// A deadline that expired before the POST never left the
				// client, so it must not taint state.
				preservePending = postAttempted && (getObs == catalogGetFound || getObs == catalogGetOtherError || getObs == catalogGetAbsent)
			}
			recoveryErr := decideCatalogCreateRecovery(alreadyExists, explicitClient, retryable, getObs)
			err = fmt.Errorf("%s: %w", recoveryErr, err)
		}
	}

	// Computed fields must be known values in an applied state, so they start
	// as null rather than carrying unknown plan values.
	pending := catalogResourceModel{
		Id:            types.StringValue(name),
		Name:          plan.Name,
		Type:          types.StringValue(effectiveCatalogType(config.Type)),
		Options:       knownMapOrNull(config.Options),
		RemoteOptions: types.MapNull(types.StringType),
		IsShared:      knownBoolOrNull(config.IsShared),
		ShareId:       knownStringOrNull(config.ShareId),
		Status:        types.StringNull(),
		Owner:         types.StringNull(),
		CreatedAt:     types.StringNull(),
		CreatedBy:     types.StringNull(),
		UpdatedAt:     types.StringNull(),
		UpdatedBy:     types.StringNull(),
		Timeouts:      plan.Timeouts,
	}
	if err != nil {
		if preservePending {
			// Write the pending state before the error return so Terraform
			// persists a tainted resource: the next apply destroys (or, if the
			// POST never committed, harmlessly no-ops on) the possibly created
			// catalog instead of leaving it unmanaged.
			resp.Diagnostics.Append(resp.State.Set(ctx, &pending)...)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", catalogTypeName),
			errs.WrapErrorf(err, errs.DefaultErrorMsg, catalogTypeName, action, errs.AlibabaCloudSdkGoERROR).Error(),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &pending)...)

	if remainingUntil(deadline) <= 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for RUNNING", catalogTypeName),
			fmt.Errorf("catalog %s did not reach RUNNING before the %s operation budget expired: %w", name, operationTimeout, context.DeadlineExceeded).Error(),
		)
		return
	}

	// CreateCatalog is asynchronous. A brief NotFound is Pending (eventual
	// consistency); every other non-pending, non-RUNNING status is terminal.
	if err := service.WaitForCatalogRunning(ctx, name, deadline); err != nil {
		var cleanupErr error
		if isCatalogCreateFailedError(err) {
			cleanupErr = service.CleanupFailedCreate(ctx, name)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: waiting for RUNNING", catalogTypeName),
			catalogCreateFailureError(errs.WrapErrorf(err, "waiting for DlfNext Catalog %s to RUNNING", name), cleanupErr).Error(),
		)
		return
	}

	model, readErr := r.readCatalog(ctx, name, plan, remainingUntil(deadline))
	if readErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after create", catalogTypeName), readErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *catalogResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state catalogResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, catalogReadTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	model, err := r.readCatalog(ctx, state.Id.ValueString(), state, operationTimeout)
	if err != nil {
		if IsCatalogNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s", catalogTypeName), err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *catalogResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state catalogResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, catalogTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	deadline := time.Now().Add(operationTimeout)
	service := NewService(r.Meta())
	updates := map[string]interface{}{}
	removals := []interface{}{}
	if !plan.Options.Equal(state.Options) {
		oldOptions, diags := stringMapFromFramework(ctx, state.Options)
		resp.Diagnostics.Append(diags...)
		newOptions, diags := stringMapFromFramework(ctx, plan.Options)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		updates, removals = buildOptionChanges(oldOptions, newOptions)
		if len(updates) > 0 || len(removals) > 0 {
			id := state.Id.ValueString()
			if err := service.AlterCatalog(ctx, id, updates, removals, deadline); err != nil {
				resp.Diagnostics.AddError(fmt.Sprintf("Updating %s", catalogTypeName), err.Error())
				return
			}
		}
	}

	model, err := r.readCatalog(ctx, state.Id.ValueString(), plan, remainingUntil(deadline))
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Reading %s after update", catalogTypeName), err.Error())
		return
	}
	remoteOptions, diags := stringMapFromFramework(ctx, model.RemoteOptions)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if effectErr := catalogOptionEffectsError(remoteOptions, updates, removals); effectErr != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Updating %s: verifying remote options", catalogTypeName), effectErr.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *catalogResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state catalogResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	operationTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, catalogTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.Id.ValueString()
	deadline := time.Now().Add(operationTimeout)
	service := NewService(r.Meta())

	if err := service.DropCatalog(ctx, id, deadline); err != nil {
		if IsCatalogNotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError(fmt.Sprintf("Deleting %s", catalogTypeName), err.Error())
		return
	}

	if goneErr := service.WaitForCatalogGone(ctx, id, deadline); goneErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for the catalog to disappear", catalogTypeName),
			errs.WrapErrorf(goneErr, "waiting for DlfNext Catalog %s to be deleted", id).Error(),
		)
	}
}

func (r *catalogResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func isCatalogCreateFailedError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Failed to reach target status. Last status:")
}

func catalogCreateFailureError(operationErr, cleanupErr error) error {
	if cleanupErr == nil {
		return operationErr
	}
	return fmt.Errorf("%w (best-effort DropCatalog cleanup also failed: %v)", operationErr, cleanupErr)
}

func runCatalogCreateWithDeadline(deadline time.Time, create func() error) error {
	if remainingUntil(deadline) <= 0 {
		return context.DeadlineExceeded
	}
	return create()
}

// readCatalog maps GetCatalog onto the model. managedState carries the
// currently-managed option keys so Read reconciles only those keys.
func (r *catalogResource) readCatalog(ctx context.Context, id string, managedState catalogResourceModel, retryTimeout time.Duration) (*catalogResourceModel, error) {
	service := NewService(r.Meta())
	object, err := service.DescribeCatalogWithRetryTimeout(ctx, id, retryTimeout)
	if err != nil {
		return nil, errs.WrapError(err)
	}
	managedNull := managedState.Options.IsNull()
	managed, diags := stringMapFromFramework(ctx, managedState.Options)
	if diags.HasError() {
		return nil, fmt.Errorf("reading managed options from state: %v", diags)
	}
	model, err := catalogModelFromObject(ctx, object, managed, managedNull)
	if err != nil {
		return nil, err
	}
	model.Id = types.StringValue(catalogIdentity(object, id))
	model.Timeouts = managedState.Timeouts
	return model, nil
}

func catalogIdentity(object map[string]interface{}, fallback string) string {
	if remoteName := stringValue(object["name"]); remoteName != "" {
		return remoteName
	}
	return fallback
}

// catalogModelFromObject maps the API object; remote_options mirrors all
// remote keys and options keeps only the managed keys still present remotely.
func catalogModelFromObject(ctx context.Context, object map[string]interface{}, managed map[string]string, managedNull bool) (*catalogResourceModel, error) {
	apiOptions := map[string]interface{}{}
	if raw, ok := object["options"].(map[string]interface{}); ok {
		apiOptions = raw
	}
	remote := reconcileRemoteOptions(apiOptions)
	remoteMap, diags := frameworkStringMap(ctx, remote)
	if diags.HasError() {
		return nil, fmt.Errorf("building remote_options: %v", diags)
	}
	// Preserve null when the user omitted options: framework treats null and
	// an empty map as different, and writing {} for an omitted block would
	// create a perpetual null-vs-{} diff.
	optionsMap := types.MapNull(types.StringType)
	if !managedNull {
		reconciled := reconcileManagedOptions(managed, apiOptions)
		optionsMap, diags = frameworkStringMap(ctx, reconciled)
		if diags.HasError() {
			return nil, fmt.Errorf("building options: %v", diags)
		}
	}
	model := &catalogResourceModel{
		Name:          stringOrNull(object["name"]),
		Type:          stringOrNull(object["type"]),
		Options:       optionsMap,
		RemoteOptions: remoteMap,
		IsShared:      boolOrNull(object["isShared"]),
		ShareId:       stringOrNull(object["shareId"]),
		CatalogId:     stringOrNull(object["id"]),
		Status:        stringOrNull(object["status"]),
		Owner:         stringOrNull(object["owner"]),
		CreatedAt:     types.StringValue(catalogTimestampString(object["createdAt"])),
		CreatedBy:     stringOrNull(object["createdBy"]),
		UpdatedAt:     types.StringValue(catalogTimestampString(object["updatedAt"])),
		UpdatedBy:     stringOrNull(object["updatedBy"]),
	}
	return model, nil
}

// buildCatalogCreateBody builds the CreateCatalog body. It is pure so the
// request shape (including the explicit-false isShared case) is unit-testable.
func buildCatalogCreateBody(ctx context.Context, plan catalogResourceModel) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"name": plan.Name.ValueString(),
		"type": effectiveCatalogType(plan.Type),
	}
	options, diags := stringMapFromFramework(ctx, plan.Options)
	if diags.HasError() {
		return nil, fmt.Errorf("reading options: %v", diags)
	}
	if len(options) > 0 {
		body["options"] = options
	}
	// is_shared has no documented default: omitting it must not send the field,
	// while an explicit false must be sent as false.
	if !plan.IsShared.IsNull() && !plan.IsShared.IsUnknown() {
		body["isShared"] = plan.IsShared.ValueBool()
	}
	if !plan.ShareId.IsNull() && !plan.ShareId.IsUnknown() && plan.ShareId.ValueString() != "" {
		body["shareId"] = plan.ShareId.ValueString()
	}
	return body, nil
}

type catalogGetObservation int

const (
	catalogGetAbsent catalogGetObservation = iota
	catalogGetFound
	catalogGetOtherError
)

// decideCatalogCreateRecovery encodes the create-error recovery policy: a
// POST that verifiably could not commit (already-exists or explicit client
// error) fails without state, and a found, absent, or unresolvable remote
// state after an attempted POST preserves a tainted pending identity instead
// of orphaning a possibly created catalog — a brief NotFound may simply lag
// the visibility of a just-created catalog, and the next apply's destroy is a
// no-op when nothing was created. The policy never replays the non-idempotent
// request and never adopts an existing same-name catalog.
func decideCatalogCreateRecovery(postErrAlreadyExists, postErrExplicitClientError, postErrRetryable bool, getObs catalogGetObservation) error {
	if postErrAlreadyExists {
		return fmt.Errorf("CreateCatalog returned an already-exists error; use `terraform import alicloud_dlf_next_catalog.<name> <name>` to manage it instead")
	}
	if postErrExplicitClientError {
		return fmt.Errorf("CreateCatalog returned a validation or permission error; the catalog was not created and an existing same-name catalog must not be adopted")
	}
	if getObs == catalogGetFound {
		return fmt.Errorf("CreateCatalog returned an ambiguous error and GetCatalog now finds this name; the pending resource identity was written and tainted, so the next apply destroys the catalog this run may have created. If you are not the owner, remove the resource from state and run `terraform import alicloud_dlf_next_catalog.<name> <name>` instead")
	}
	if getObs == catalogGetAbsent {
		if postErrRetryable {
			return fmt.Errorf("CreateCatalog returned a retryable error and the post-error GetCatalog reported the name absent, but a just-created catalog can briefly return NotFound while it becomes visible, so the result is still uncertain; the pending resource identity was written and tainted and the next apply destroys it — a no-op if nothing was created. No automatic replay was attempted to avoid duplicate catalogs. Check the remote catalog before retrying Terraform")
		}
		return fmt.Errorf("CreateCatalog returned a non-retryable error and the post-error GetCatalog reported the name absent, but a just-created catalog can briefly return NotFound while it becomes visible, so absence is not conclusive; the pending resource identity was written and tainted and the next apply destroys it — a no-op if nothing was created")
	}
	return fmt.Errorf("CreateCatalog errored and the post-error GetCatalog also failed; cannot disambiguate whether the catalog was created, so the pending resource identity was written and tainted and the next apply will attempt a destroy that is a no-op if nothing was created. Inspect the remote catalog; if it exists but is not yours, remove the resource from state and run `terraform import alicloud_dlf_next_catalog.<name> <name>` instead")
}

// effectiveCatalogType applies the PAIMON default when type is omitted.
func effectiveCatalogType(v types.String) string {
	if v.IsNull() || v.IsUnknown() || v.ValueString() == "" {
		return "PAIMON"
	}
	return v.ValueString()
}

// catalogTimestampString renders the int64 millisecond timestamp as a string.
func catalogTimestampString(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case int64:
		return strconv.FormatInt(t, 10)
	case int:
		return strconv.Itoa(t)
	default:
		return fmt.Sprint(t)
	}
}

func stringValue(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func knownMapOrNull(v types.Map) types.Map {
	if v.IsNull() || v.IsUnknown() {
		return types.MapNull(types.StringType)
	}
	return v
}

func knownBoolOrNull(v types.Bool) types.Bool {
	if v.IsNull() || v.IsUnknown() {
		return types.BoolNull()
	}
	return v
}

func knownStringOrNull(v types.String) types.String {
	if v.IsNull() || v.IsUnknown() {
		return types.StringNull()
	}
	return v
}

func stringOrNull(v interface{}) types.String {
	if s, ok := v.(string); ok && s != "" {
		return types.StringValue(s)
	}
	return types.StringNull()
}

func boolOrNull(v interface{}) types.Bool {
	if b, ok := v.(bool); ok {
		return types.BoolValue(b)
	}
	return types.BoolNull()
}

func stringMapFromFramework(ctx context.Context, v types.Map) (map[string]string, diag.Diagnostics) {
	out := map[string]string{}
	if v.IsNull() || v.IsUnknown() {
		return out, nil
	}
	diags := v.ElementsAs(ctx, &out, false)
	return out, diags
}

func frameworkStringMap(ctx context.Context, m map[string]string) (types.Map, diag.Diagnostics) {
	if m == nil {
		m = map[string]string{}
	}
	return types.MapValueFrom(ctx, types.StringType, m)
}

// reconcileRemoteOptions mirrors every remote option, stringified.
func reconcileRemoteOptions(apiOptions map[string]interface{}) map[string]string {
	surfaced := make(map[string]string, len(apiOptions))
	for k, v := range apiOptions {
		surfaced[k] = stringValue(v)
	}
	return surfaced
}

// reconcileManagedOptions keeps only managed keys still returned by the API;
// a key the API no longer returns is dropped so drift surfaces.
func reconcileManagedOptions(managed map[string]string, apiOptions map[string]interface{}) map[string]string {
	reconciled := make(map[string]string, len(managed))
	for k := range managed {
		if av, exists := apiOptions[k]; exists {
			reconciled[k] = stringValue(av)
		}
	}
	return reconciled
}

// buildOptionChanges derives updates from the new managed set and removals
// only from oldManaged - newManaged.
func buildOptionChanges(oldManaged, newManaged map[string]string) (map[string]interface{}, []interface{}) {
	updates := make(map[string]interface{}, len(newManaged))
	for k, v := range newManaged {
		updates[k] = v
	}
	removals := make([]interface{}, 0)
	for k := range oldManaged {
		if _, exists := newManaged[k]; !exists {
			removals = append(removals, k)
		}
	}
	return updates, removals
}

func catalogOptionEffectsError(remote map[string]string, updates map[string]interface{}, removals []interface{}) error {
	problems := []string{}
	for _, rawKey := range removals {
		key := fmt.Sprint(rawKey)
		if value, exists := remote[key]; exists {
			problems = append(problems, fmt.Sprintf("removal %q is still present with value %q", key, value))
		}
	}
	for key, rawExpected := range updates {
		expected := stringValue(rawExpected)
		actual, exists := remote[key]
		switch {
		case !exists:
			problems = append(problems, fmt.Sprintf("update %q is absent, expected %q", key, expected))
		case actual != expected:
			problems = append(problems, fmt.Sprintf("update %q is %q, expected %q", key, actual, expected))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("remote options did not converge after AlterCatalog: %s; previous Terraform state was preserved so the next plan will expose the remaining changes", strings.Join(problems, "; "))
}
