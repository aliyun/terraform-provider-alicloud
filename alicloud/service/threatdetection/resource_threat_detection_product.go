package threatdetection

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	frameworktimeouts "github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const threatDetectionProductResourceTypeName = "alicloud_threat_detection_product"

// threatDetectionProductNonBlankName requires a character that TrimSpace keeps,
// covering ASCII whitespace, NEL and the Unicode separator categories.
var threatDetectionProductNonBlankName = regexp.MustCompile(`[^\t\n\v\f\r \x{0085}\p{Z}]`)
var threatDetectionProductTrimmedName = regexp.MustCompile(`(?s)^[^\t\n\v\f\r \x{0085}\p{Z}](?:.*[^\t\n\v\f\r \x{0085}\p{Z}])?$`)

var (
	_ resource.Resource                = &threatDetectionProductResource{}
	_ resource.ResourceWithImportState = &threatDetectionProductResource{}
)

// NewThreatDetectionProductResource returns the CTDR ingestion product resource.
func NewThreatDetectionProductResource() resource.Resource {
	return &threatDetectionProductResource{}
}

type threatDetectionProductResource struct {
	fwadapt.ResourceBase
}

type threatDetectionProductResourceModel struct {
	Timeouts                   frameworktimeouts.Value `tfsdk:"timeouts"`
	Id                         types.String            `tfsdk:"id"`
	ProductId                  types.String            `tfsdk:"product_id"`
	ProductName                types.String            `tfsdk:"product_name"`
	VendorName                 types.String            `tfsdk:"vendor_name"`
	ProductType                types.String            `tfsdk:"product_type"`
	ProductAlias               types.String            `tfsdk:"product_alias"`
	VendorId                   types.String            `tfsdk:"vendor_id"`
	CreateTime                 types.Int64             `tfsdk:"create_time"`
	UpdateTime                 types.Int64             `tfsdk:"update_time"`
	ActiveTime                 types.Int64             `tfsdk:"active_time"`
	TotalDataIngestionCount    types.Int64             `tfsdk:"total_data_ingestion_count"`
	EnabledDataIngestionCount  types.Int64             `tfsdk:"enabled_data_ingestion_count"`
	AbnormalDataIngestionCount types.Int64             `tfsdk:"abnormal_data_ingestion_count"`
	AllowAddDataIngestion      types.Bool              `tfsdk:"allow_add_data_ingestion"`
	Lang                       types.String            `tfsdk:"lang"`
}

func (r *threatDetectionProductResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = threatDetectionProductResourceTypeName
}

func (r *threatDetectionProductResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// id and product_id never change after create, so they keep their prior value on a
	// no-change plan. The remaining computed attributes are refreshed from ListProducts
	// and can change on update (update_time, vendor_id after a vendor change, ingestion
	// counts), so they intentionally have no state-preserving plan modifier: an update
	// plan marks them unknown and the applied response supplies the new value.
	resp.Schema = schema.Schema{
		Description: "Provides a Threat Detection (CTDR) ingestion product resource. A product describes a cloud product whose logs are ingested into Threat Analysis and Response.",
		Blocks: map[string]schema.Block{
			"timeouts": frameworktimeouts.Block(ctx, frameworktimeouts.Opts{
				Create: true,
				Read:   true,
				Update: true,
				Delete: true,
			}),
		},
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the resource. It equals the `product_id` returned by CreateProduct.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"product_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the ingestion product, returned by CreateProduct.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"product_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the ingestion product. It is sent as `ProductName` when the product is created and updated.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(threatDetectionProductNonBlankName, "must contain at least one non-whitespace character"),
					stringvalidator.RegexMatches(threatDetectionProductTrimmedName, "must not start or end with whitespace"),
				},
			},
			"vendor_name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the vendor that owns the product. The service rejects a create whose `VendorName` or `ProductName` is empty, so both are required. It is sent as `VendorName` when the product is created or updated.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.RegexMatches(threatDetectionProductNonBlankName, "must contain at least one non-whitespace character"),
					stringvalidator.RegexMatches(threatDetectionProductTrimmedName, "must not start or end with whitespace"),
				},
			},
			"product_type": schema.StringAttribute{
				Computed:    true,
				Description: "The type of the product. Valid values: `custom` and `preset`. Only `custom` products can be updated or deleted; `preset` products are read-only.",
			},
			"product_alias": schema.StringAttribute{
				Computed:    true,
				Description: "The alias of the product, returned by ListProducts.",
			},
			"vendor_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the vendor that owns the product.",
			},
			"create_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The time the product was created, represented as a Unix timestamp in milliseconds.",
			},
			"update_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The time the product was last updated, represented as a Unix timestamp in milliseconds.",
			},
			"active_time": schema.Int64Attribute{
				Computed:    true,
				Description: "The time the product last became active, represented as a Unix timestamp in milliseconds.",
			},
			"total_data_ingestion_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of data ingestion configurations that use the product.",
			},
			"enabled_data_ingestion_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of enabled data ingestion configurations that use the product.",
			},
			"abnormal_data_ingestion_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The number of abnormal data ingestion configurations that use the product.",
			},
			"allow_add_data_ingestion": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether data ingestion configurations can be added for the product.",
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The language of the API response messages. Valid values: `zh` and `en`. Defaults to `zh`. It is sent as `Lang` on every request.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *threatDetectionProductResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan threatDetectionProductResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, threatDetectionProductDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	// One deadline covers the write and the visibility wait so the configured
	// timeout is not consumed twice.
	opCtx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	regionId := threatDetectionProductRegionId(r.Meta())
	lang := threatDetectionProductLang(plan.Lang)
	request := map[string]interface{}{
		"ProductName": plan.ProductName.ValueString(),
		"VendorName":  plan.VendorName.ValueString(),
		"RegionId":    regionId,
		"Lang":        lang,
	}

	response, err := threatDetectionProductCreate(opCtx, r.Meta(), threatDetectionProductResourceTypeName, request)
	if err != nil {
		if threatDetectionProductCreateOutcomeUnknown(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: CreateProduct failed with an unknown outcome", threatDetectionProductResourceTypeName),
				fmt.Sprintf("%v. CreateProduct has no idempotency token, and a product appearing after this call cannot be proven to belong to it. No product was adopted. If the create reached the service, check ListProducts and import the exact product with `terraform import alicloud_threat_detection_product.<name> <product_id>`.", err),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s", threatDetectionProductResourceTypeName),
			err.Error(),
		)
		return
	}
	productId := strings.TrimSpace(threatDetectionProductString(response, "ProductId"))
	if productId == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: CreateProduct succeeded without a ProductId", threatDetectionProductResourceTypeName),
			fmt.Sprintf("The response carried no usable ProductId, and a listed product cannot be proven to belong to this call. No product was adopted. Inspect ListProducts and import the exact product with `terraform import alicloud_threat_detection_product.<name> <product_id>`. The response was: %v", client.RedactLogValue(response)),
		)
		return
	}

	// Record the created product immediately so a listing timeout can never orphan it.
	// CreateProduct already returned the identity, so the resource stays tracked and a
	// later refresh reconciles the computed attributes.
	partial := threatDetectionProductStateFromPlan(&plan, productId, lang)
	resp.Diagnostics.Append(resp.State.Set(ctx, &partial)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, waitErr := threatDetectionProductWaitFound(opCtx, r.Meta(), threatDetectionProductResourceTypeName, productId, regionId, lang)
	if waitErr != nil {
		// The identity is already persisted, so the resource is tracked and the next
		// refresh fills the computed attributes. Reporting an error here would mark the
		// new product tainted and replace (delete and recreate) it on the next plan.
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: product %s is recorded but not yet listable", threatDetectionProductResourceTypeName, productId),
			fmt.Sprintf("CreateProduct returned ProductId %s, so it is stored in state and the next refresh reconciles the computed attributes; the listing did not confirm it within the operation budget: %v", productId, waitErr),
		)
		return
	}

	state := threatDetectionProductModelFromObject(object, &plan)
	state.Id = types.StringValue(productId)
	state.ProductId = types.StringValue(productId)
	state.ProductName = plan.ProductName
	state.VendorName = plan.VendorName
	state.Lang = types.StringValue(lang)
	threatDetectionProductSettleUnknowns(&state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *threatDetectionProductResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state threatDetectionProductResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := threatDetectionProductIdentity(state)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing product ID", threatDetectionProductResourceTypeName),
			"The state carries neither `id` nor `product_id`, so the product cannot be located.",
		)
		return
	}
	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, threatDetectionProductDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	readCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	regionId := threatDetectionProductRegionId(r.Meta())
	lang := threatDetectionProductLang(state.Lang)

	object, err := threatDetectionProductFindByIdConfirmed(readCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, lang)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListProducts", threatDetectionProductResourceTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		if threatDetectionProductStateAwaitingVisibility(&state) {
			// CreateProduct returned this identity but the product has never been seen in
			// ListProducts yet. Removing the state on a short miss would orphan the created
			// product and recreate it on the next apply, so keep the state until the listing
			// catches up.
			resp.Diagnostics.AddWarning(
				fmt.Sprintf("Reading %s: product %s is not visible in ListProducts yet", threatDetectionProductResourceTypeName, id),
				"The product identity came from CreateProduct and has not been observed in ListProducts yet, so it stays in state. Run refresh again once the listing catches up; use `terraform state rm` if the product was removed outside Terraform.",
			)
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}

	next := threatDetectionProductModelFromObject(object, &state)
	next.Id = types.StringValue(id)
	next.ProductId = types.StringValue(id)
	// Preserve required inputs only when the listing omits usable values. Returned
	// values are observed remote state and must remain visible to the next plan.
	if name := threatDetectionProductNameFromObject(object); name != "" {
		next.ProductName = types.StringValue(name)
	}
	if vendor := strings.TrimSpace(threatDetectionProductString(object, "VendorName")); vendor != "" {
		next.VendorName = types.StringValue(vendor)
	}
	if next.Lang.IsNull() || next.Lang.IsUnknown() {
		next.Lang = types.StringValue(lang)
	}
	threatDetectionProductSettleUnknowns(&next)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *threatDetectionProductResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state threatDetectionProductResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := threatDetectionProductIdentity(state)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s: missing product ID", threatDetectionProductResourceTypeName),
			"The state carries neither `id` nor `product_id`, so the product cannot be located.",
		)
		return
	}
	updateTimeout, timeoutDiagnostics := plan.Timeouts.Update(ctx, threatDetectionProductDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	regionId := threatDetectionProductRegionId(r.Meta())
	lang := threatDetectionProductLang(plan.Lang)
	nameChanged := plan.ProductName.ValueString() != state.ProductName.ValueString()
	vendorChanged := plan.VendorName.ValueString() != state.VendorName.ValueString()

	var object map[string]interface{}
	if nameChanged || vendorChanged {
		priorUpdateTime := int64(0)
		priorUpdateKnown := !state.UpdateTime.IsNull() && !state.UpdateTime.IsUnknown()
		if priorUpdateKnown {
			priorUpdateTime = state.UpdateTime.ValueInt64()
		} else {
			baseline, err := threatDetectionProductFindById(opCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, lang)
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Updating %s: reading the pre-update baseline of product %s", threatDetectionProductResourceTypeName, id),
					err.Error(),
				)
				return
			}
			if baselineTime, ok := threatDetectionProductObjectInt64(baseline, "UpdateTime"); ok {
				priorUpdateTime = baselineTime
				priorUpdateKnown = true
			}
		}

		request := map[string]interface{}{
			"ProductId": id,
			"RegionId":  regionId,
			"Lang":      lang,
		}
		if nameChanged {
			request["ProductName"] = plan.ProductName.ValueString()
		}
		if vendorChanged {
			request["VendorName"] = plan.VendorName.ValueString()
		}
		if _, err := threatDetectionProductUpdate(opCtx, r.Meta(), threatDetectionProductResourceTypeName, request); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: calling UpdateProduct", threatDetectionProductResourceTypeName),
				fmt.Errorf("%s (only products whose `product_type` is `custom` can be updated)", err).Error(),
			)
			return
		}

		var err error
		object, err = threatDetectionProductWaitUpdated(opCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, lang, plan.ProductName.ValueString(), plan.VendorName.ValueString(), state.ProductName.ValueString(), state.VendorName.ValueString(), priorUpdateTime, priorUpdateKnown)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: confirming the update of product %s is visible", threatDetectionProductResourceTypeName, id),
				fmt.Sprintf("UpdateProduct succeeded, but ListProducts did not confirm the updated product values within the operation budget: %v; the previous state is kept", err),
			)
			return
		}
	} else {
		var err error
		object, err = threatDetectionProductFindByIdConfirmed(opCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, lang)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: reading product %s after the language change", threatDetectionProductResourceTypeName, id),
				err.Error(),
			)
			return
		}
		if object == nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Updating %s: product %s was not found", threatDetectionProductResourceTypeName, id),
				"The product disappeared while only the request language changed; no UpdateProduct request was sent.",
			)
			return
		}
	}

	next := threatDetectionProductModelFromObject(object, &plan)
	next.Id = types.StringValue(id)
	next.ProductId = types.StringValue(id)
	next.ProductName = plan.ProductName
	next.VendorName = plan.VendorName
	next.Lang = types.StringValue(lang)
	threatDetectionProductSettleUnknowns(&next)
	resp.Diagnostics.Append(resp.State.Set(ctx, &next)...)
}

func (r *threatDetectionProductResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state threatDetectionProductResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := threatDetectionProductIdentity(state)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: missing product ID", threatDetectionProductResourceTypeName),
			"The state carries neither `id` nor `product_id`, so the product cannot be located.",
		)
		return
	}
	deleteTimeout, timeoutDiagnostics := state.Timeouts.Delete(ctx, threatDetectionProductDefaultTimeout)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	opCtx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	regionId := threatDetectionProductRegionId(r.Meta())
	lang := threatDetectionProductLang(state.Lang)
	request := map[string]interface{}{
		"ProductId": id,
		"RegionId":  regionId,
		"Lang":      lang,
	}

	if _, err := threatDetectionProductDelete(opCtx, r.Meta(), threatDetectionProductResourceTypeName, request); err != nil {
		// A previous attempt or an outside actor may already have removed the product.
		// Confirm the absence with repeated listings before reporting an error that
		// would pin the resource in state.
		object, findErr := threatDetectionProductFindByIdConfirmed(opCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, lang)
		if findErr == nil && object == nil {
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: calling DeleteProduct", threatDetectionProductResourceTypeName),
			fmt.Errorf("%s (only products whose `product_type` is `custom` can be deleted)", err).Error(),
		)
		return
	}

	if err := threatDetectionProductWaitGone(opCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, lang); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Deleting %s: waiting for product %s to be removed", threatDetectionProductResourceTypeName, id),
			err.Error(),
		)
	}
}

func (r *threatDetectionProductResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := strings.TrimSpace(req.ID)
	if id == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: empty import ID", threatDetectionProductResourceTypeName),
			"Supply the `product_id` returned by ListProducts, for example `terraform import alicloud_threat_detection_product.example <product_id>`.",
		)
		return
	}
	// Only custom products can be updated or deleted, so importing a preset product
	// would produce state that can never plan, apply or destroy cleanly.
	opCtx, cancel := context.WithTimeout(ctx, threatDetectionProductDefaultTimeout)
	defer cancel()
	regionId := threatDetectionProductRegionId(r.Meta())
	object, err := threatDetectionProductFindByIdConfirmed(opCtx, r.Meta(), threatDetectionProductResourceTypeName, id, regionId, threatDetectionProductDefaultLang)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: calling ListProducts", threatDetectionProductResourceTypeName),
			err.Error(),
		)
		return
	}
	if object == nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: product %s was not found", threatDetectionProductResourceTypeName, id),
			fmt.Sprintf("ListProducts returned no product with ProductId %q. Check the ID and the account region of the data management center.", id),
		)
		return
	}
	if productType := strings.TrimSpace(threatDetectionProductString(object, "ProductType")); !strings.EqualFold(productType, "custom") {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Importing %s: product %s is not a custom product", threatDetectionProductResourceTypeName, id),
			fmt.Sprintf("The product has `product_type` %q; only `custom` products can be updated or deleted, so a `preset` product is read-only and cannot be managed by this resource.", productType),
		)
		return
	}
	model := threatDetectionProductModelFromObject(object, &threatDetectionProductResourceModel{})
	model.Timeouts = frameworktimeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
		"create": types.StringType,
		"read":   types.StringType,
		"update": types.StringType,
		"delete": types.StringType,
	})}
	model.Id = types.StringValue(id)
	model.ProductId = types.StringValue(id)
	model.Lang = types.StringValue(threatDetectionProductDefaultLang)
	if name := threatDetectionProductNameFromObject(object); name != "" {
		model.ProductName = types.StringValue(name)
	}
	if vendor := strings.TrimSpace(threatDetectionProductString(object, "VendorName")); vendor != "" {
		model.VendorName = types.StringValue(vendor)
	}
	threatDetectionProductSettleUnknowns(&model)
	// ImportState stores the already observed model, not just the identity, so the
	// next Read can distinguish an already-seen import from a CreateProduct identity
	// that has never been listed.
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// threatDetectionProductStateAwaitingVisibility reports whether the state carries a
// CreateProduct identity that has never been observed in ListProducts: every
// observed computed member is still null. Read treats such a miss as a visibility
// lag instead of a deletion.
func threatDetectionProductStateAwaitingVisibility(state *threatDetectionProductResourceModel) bool {
	if threatDetectionProductIdentity(*state) == "" {
		return false
	}
	return state.ProductType.IsNull() && state.ProductAlias.IsNull() && state.VendorId.IsNull() &&
		state.CreateTime.IsNull() && state.UpdateTime.IsNull() && state.ActiveTime.IsNull()
}

// threatDetectionProductIdentity returns the product ID the resource addresses.
func threatDetectionProductIdentity(model threatDetectionProductResourceModel) string {
	if id := strings.TrimSpace(model.Id.ValueString()); id != "" {
		return id
	}
	return strings.TrimSpace(model.ProductId.ValueString())
}

// threatDetectionProductLang returns the effective request language: the configured
// value when set, otherwise the service default zh.
func threatDetectionProductLang(value types.String) string {
	if !value.IsNull() && !value.IsUnknown() {
		return value.ValueString()
	}
	return threatDetectionProductDefaultLang
}

// threatDetectionProductNameFromObject recovers a product name for an imported state
// or a data source entry. ProductName is the value sent by CreateProduct and
// UpdateProduct, so it wins; ProductAlias is only a fallback. The same precedence is
// used by the resource import and the data source.
func threatDetectionProductNameFromObject(object map[string]interface{}) string {
	if name := strings.TrimSpace(threatDetectionProductString(object, "ProductName")); name != "" {
		return name
	}
	return strings.TrimSpace(threatDetectionProductString(object, "ProductAlias"))
}

// threatDetectionProductStateFromPlan builds a state that carries only the created
// identity and the configured inputs, with the not-yet-known computed attributes
// settled to null. It is stored right after CreateProduct so an unconfirmed listing
// cannot leave the product untracked.
func threatDetectionProductStateFromPlan(plan *threatDetectionProductResourceModel, productId, lang string) threatDetectionProductResourceModel {
	state := *plan
	state.Id = types.StringValue(productId)
	state.ProductId = types.StringValue(productId)
	state.ProductName = plan.ProductName
	state.VendorName = plan.VendorName
	state.Lang = types.StringValue(lang)
	threatDetectionProductSettleUnknowns(&state)
	return state
}

// threatDetectionProductModelFromObject maps the read-only members of a ListProducts
// entry onto the model. Callers handle product_name, vendor_name and lang separately.
// A member the listing omits or returns with an unexpected type becomes null, so a
// refresh and an update agree on what the service reported.
func threatDetectionProductModelFromObject(object map[string]interface{}, prior *threatDetectionProductResourceModel) threatDetectionProductResourceModel {
	model := *prior
	stringValue := func(key string) types.String {
		if text, ok := object[key].(string); ok {
			return types.StringValue(text)
		}
		return types.StringNull()
	}
	int64Value := func(key string) types.Int64 {
		if number, ok := threatDetectionProductObjectInt64(object, key); ok {
			return types.Int64Value(number)
		}
		return types.Int64Null()
	}
	boolValue := func(key string) types.Bool {
		if flag, ok := threatDetectionProductObjectBool(object, key); ok {
			return types.BoolValue(flag)
		}
		return types.BoolNull()
	}
	model.ProductType = stringValue("ProductType")
	model.ProductAlias = stringValue("ProductAlias")
	model.VendorId = stringValue("VendorId")
	model.CreateTime = int64Value("CreateTime")
	model.UpdateTime = int64Value("UpdateTime")
	model.ActiveTime = int64Value("ActiveTime")
	model.TotalDataIngestionCount = int64Value("TotalDataIngestionCount")
	model.EnabledDataIngestionCount = int64Value("EnabledDataIngestionCount")
	model.AbnormalDataIngestionCount = int64Value("AbnormalDataIngestionCount")
	model.AllowAddDataIngestion = boolValue("AllowAddDataIngestion")
	return model
}

// threatDetectionProductSettleUnknowns replaces computed values the service did not
// return with null. Terraform rejects an unknown value in the applied state.
func threatDetectionProductSettleUnknowns(model *threatDetectionProductResourceModel) {
	settleString := func(value types.String) types.String {
		if value.IsUnknown() {
			return types.StringNull()
		}
		return value
	}
	settleInt64 := func(value types.Int64) types.Int64 {
		if value.IsUnknown() {
			return types.Int64Null()
		}
		return value
	}
	settleBool := func(value types.Bool) types.Bool {
		if value.IsUnknown() {
			return types.BoolNull()
		}
		return value
	}
	model.ProductType = settleString(model.ProductType)
	model.ProductAlias = settleString(model.ProductAlias)
	model.VendorId = settleString(model.VendorId)
	model.CreateTime = settleInt64(model.CreateTime)
	model.UpdateTime = settleInt64(model.UpdateTime)
	model.ActiveTime = settleInt64(model.ActiveTime)
	model.TotalDataIngestionCount = settleInt64(model.TotalDataIngestionCount)
	model.EnabledDataIngestionCount = settleInt64(model.EnabledDataIngestionCount)
	model.AbnormalDataIngestionCount = settleInt64(model.AbnormalDataIngestionCount)
	model.AllowAddDataIngestion = settleBool(model.AllowAddDataIngestion)
}
