package paiworkspace

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/logs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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

const (
	productTypeName    = "alicloud_pai_workspace_product"
	productAPICode     = "AIWorkSpace"
	productAPIVersion  = "2021-02-04"
	productOrderPath   = "/api/v1/productorders"
	productListPath    = "/api/v1/products"
	productCreateLimit = 5 * time.Minute
	productReadLimit   = 2 * time.Minute
)

var (
	_ resource.Resource                = &productResource{}
	_ resource.ResourceWithImportState = &productResource{}
	_ resource.ResourceWithModifyPlan  = &productResource{}
)

// NewProductResource returns the PAI product order resource.
func NewProductResource() resource.Resource {
	return &productResource{}
}

type productResource struct {
	fwadapt.ResourceBase
}

// productResourceModel is the tfsdk model of the product order. The create-only
// order arguments are not returned by ListProducts, so a Read keeps the values
// already held by state and only refreshes the catalog data.
type productResourceModel struct {
	Id                      types.String   `tfsdk:"id"`
	AutoPay                 types.Bool     `tfsdk:"auto_pay"`
	AutoRenew               types.Bool     `tfsdk:"auto_renew"`
	ChargeType              types.String   `tfsdk:"charge_type"`
	Duration                types.Int64    `tfsdk:"duration"`
	HasPermissionToPurchase types.Bool     `tfsdk:"has_permission_to_purchase"`
	InstanceProperties      types.List     `tfsdk:"instance_properties"`
	IsPurchased             types.Bool     `tfsdk:"is_purchased"`
	OrderType               types.String   `tfsdk:"order_type"`
	PricingCycle            types.String   `tfsdk:"pricing_cycle"`
	ProductCode             types.String   `tfsdk:"product_code"`
	ProductId               types.String   `tfsdk:"product_id"`
	PurchaseUrl             types.String   `tfsdk:"purchase_url"`
	RegionId                types.String   `tfsdk:"region_id"`
	Timeouts                timeouts.Value `tfsdk:"timeouts"`
}

type productInstancePropertyModel struct {
	Code  types.String `tfsdk:"code"`
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

func (r *productResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = productTypeName
}

func (r *productResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "Provides a PAI Workspace Product resource. Creating the resource places a pay-as-you-go product order through `CreateProductOrders`, and its ID is the purchase identifier returned by the service. The service has no update or cancel API, so every order argument replaces the resource and destroy only removes it from the Terraform state. Operation timeouts are local settings and can be updated without replacing the order.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The purchase identifier returned by `CreateProductOrders`; for the supported pay-as-you-go products this is the product code.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"auto_pay": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to automatically pay for the product when the order is placed. When omitted, `false` is sent.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"auto_renew": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether the product is renewed automatically. When omitted, `false` is sent.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"charge_type": schema.StringAttribute{
				Optional:      true,
				Description:   "The billing type of the order. Currently only `POSTPAY` is supported. When omitted, `POSTPAY` is sent.",
				Validators:    []validator.String{stringvalidator.OneOf("POSTPAY")},
				PlanModifiers: replace,
			},
			"duration": schema.Int64Attribute{
				Optional:    true,
				Description: "The purchase duration, used together with `pricing_cycle`. The service currently supports only `1`.",
				Validators:  []validator.Int64{int64validator.OneOf(1)},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"has_permission_to_purchase": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the current account has permission to purchase the product, returned by `ListProducts`.",
			},
			"is_purchased": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the product is already purchased, returned by `ListProducts`.",
			},
			"order_type": schema.StringAttribute{
				Optional:      true,
				Description:   "The order type. Currently only `BUY` is supported. When omitted, `BUY` is sent.",
				Validators:    []validator.String{stringvalidator.OneOf("BUY")},
				PlanModifiers: replace,
			},
			"pricing_cycle": schema.StringAttribute{
				Optional:      true,
				Description:   "The pricing cycle. Valid values: `Month` and `Hour`; the supported value depends on the product code.",
				Validators:    []validator.String{stringvalidator.OneOf("Month", "Hour")},
				PlanModifiers: replace,
			},
			"product_code": schema.StringAttribute{
				Required:      true,
				Description:   "The code of the product to purchase. Valid values: `PAI_share` (PAI pay-as-you-go), `DataWorks_share` (DataWorks pay-as-you-go), `MaxCompute_share` (MaxCompute pay-as-you-go) and `OSS_share` (OSS pay-as-you-go). Changing it replaces the resource.",
				Validators:    []validator.String{stringvalidator.OneOf("PAI_share", "DataWorks_share", "MaxCompute_share", "OSS_share")},
				PlanModifiers: replace,
			},
			"product_id": schema.StringAttribute{
				Computed:    true,
				Description: "The product ID returned by `ListProducts`; it can differ from the resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"purchase_url": schema.StringAttribute{
				Computed:    true,
				Description: "The purchase URL of the product, returned by `ListProducts`.",
			},
			"region_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the region where the order is placed.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Read: true}),
			"instance_properties": schema.ListNestedBlock{
				Description: "The instance properties required by some products. For example `DataWorks_share` needs a `region` property while `PAI_share` needs none.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"code": schema.StringAttribute{
							Optional:    true,
							Description: "The code of the instance property, such as `region`.",
						},
						"name": schema.StringAttribute{
							Optional:    true,
							Description: "The display name of the instance property.",
						},
						"value": schema.StringAttribute{
							Optional:    true,
							Description: "The value of the instance property, such as `cn-hangzhou` for the `region` property.",
						},
					},
				},
			},
		},
	}
}

// ModifyPlan replaces the resource when instance_properties content changes.
// The service matches elements by Code, so a pure reorder remains an in-place
// plan. Update persists that configured order locally without calling the API;
// every other configurable argument already carries a RequiresReplace modifier.
func (r *productResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state productResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	for _, argument := range []struct {
		name    string
		unknown bool
	}{
		{"product_code", plan.ProductCode.IsUnknown()},
		{"charge_type", plan.ChargeType.IsUnknown()},
		{"order_type", plan.OrderType.IsUnknown()},
		{"pricing_cycle", plan.PricingCycle.IsUnknown()},
		{"duration", plan.Duration.IsUnknown()},
		{"auto_pay", plan.AutoPay.IsUnknown()},
		{"auto_renew", plan.AutoRenew.IsUnknown()},
	} {
		if argument.unknown {
			resp.Diagnostics.AddAttributeError(
				path.Root(argument.name),
				"Unknown order argument for an existing product",
				fmt.Sprintf("%s must be known during planning when changing an existing PAI Workspace Product. Apply the referenced values first or rerun terraform plan after they are known; the provider cannot safely decide whether to replace an irreversible order from an unknown value.", argument.name),
			)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if productInstancePropertiesHaveUnknown(plan.InstanceProperties) || productInstancePropertiesHaveUnknown(state.InstanceProperties) {
		resp.Diagnostics.AddAttributeError(
			path.Root("instance_properties"),
			"Unknown instance_properties for an existing product",
			"instance_properties must be known during planning when changing an existing PAI Workspace Product. Apply the referenced values first or rerun terraform plan after they are known; the provider cannot safely choose between a local reorder and replacing an irreversible order from an unknown value.",
		)
		return
	}
	equivalent, diags := productInstancePropertiesEquivalent(ctx, plan.InstanceProperties, state.InstanceProperties)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if equivalent {
		return
	}
	resp.RequiresReplace = append(resp.RequiresReplace, path.Root("instance_properties"))
}

func (r *productResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan productResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	createTimeout, timeoutDiagnostics := plan.Timeouts.Create(ctx, productCreateLimit)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()
	deadline := time.Now().Add(createTimeout)

	if plan.ProductCode.IsUnknown() || strings.TrimSpace(plan.ProductCode.ValueString()) == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("product_code"),
			"Invalid product_code",
			"product_code must be a known, non-empty product code; the PAI product order cannot be placed without it.",
		)
		return
	}

	for _, argument := range []struct {
		name    string
		unknown bool
	}{
		{"charge_type", plan.ChargeType.IsUnknown()},
		{"order_type", plan.OrderType.IsUnknown()},
		{"pricing_cycle", plan.PricingCycle.IsUnknown()},
		{"duration", plan.Duration.IsUnknown()},
		{"auto_pay", plan.AutoPay.IsUnknown()},
		{"auto_renew", plan.AutoRenew.IsUnknown()},
		{"instance_properties", productInstancePropertiesHaveUnknown(plan.InstanceProperties)},
	} {
		if argument.unknown {
			resp.Diagnostics.AddAttributeError(
				path.Root(argument.name),
				"Unknown order argument",
				fmt.Sprintf("%s must be known before placing the PAI product order; no request or state update will be made with an unknown configured value.", argument.name),
			)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(productOrderCombinationDiagnostics(ctx, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, diags := productCreateRequest(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// CreateProductOrders places an order and carries no idempotency token, so a
	// replayed attempt could create a second order: retry classification is
	// limited to throttling instead of transient and 5xx failures.
	response, err := helper.RetryWithPolicy(ctx, time.Until(deadline), helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return r.Meta().RoaWithContext(ctx, "POST", productAPICode, productAPIVersion, productOrderPath, nil, nil, body)
	})
	logs.AddDebug("CreateProductOrders", response, body)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: calling CreateProductOrders", productTypeName),
			productOrderUnknownOutcomeDetail(errs.WrapErrorf(err, errs.DefaultErrorMsg, productTypeName, "CreateProductOrders", errs.AlibabaCloudSdkGoERROR).Error()),
		)
		return
	}

	id, err := productIDFromCreateResponse(response)
	recoveredIdentity := false
	if err != nil {
		recoveredIdentity = true
		id = strings.TrimSpace(plan.ProductCode.ValueString())
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Creating %s: recovering the purchase identity", productTypeName),
			fmt.Sprintf("CreateProductOrders returned a success response without a usable ProductIds[0]: %s. Using the configured product code %q as the purchase identity and requiring ListProducts to confirm IsPurchased=true; do not place another order.", err, id),
		)
	}

	// Persist the identity before the read so a failed refresh still leaves the
	// created order addressable instead of orphaning it.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), types.StringValue(id))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("product_id"), types.StringNull())...)
	if resp.Diagnostics.HasError() {
		return
	}

	state := plan
	state.Id = types.StringValue(id)
	state.ProductId = types.StringNull()
	state.RegionId = types.StringValue(r.Meta().RegionId)
	state.IsPurchased = types.BoolNull()
	state.HasPermissionToPurchase = types.BoolNull()
	state.PurchaseUrl = types.StringNull()

	model, err := productReadWithRemainingBudget(ctx, state, deadline, r.readProduct)
	if err != nil {
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		if recoveredIdentity {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Creating %s: purchase confirmation unavailable", productTypeName),
				fmt.Sprintf("CreateProductOrders returned no usable product ID and ListProducts did not confirm IsPurchased=true for the recovered identity %s: %s. The recovered identity and known state are retained in Terraform state, and Terraform Core marks the resource as tainted. Check the order in the PAI console before any apply: the next plan will be DestroyBeforeCreate, whose no-op Delete only removes state and whose Create places another order. After confirming the existing order, run `terraform untaint %s.<resource>` before refreshing this address; do not place another order.", id, err.Error(), productTypeName),
			)
			return
		}
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s after create: calling ListProducts", productTypeName),
			fmt.Sprintf("The product order %s was placed and is already managed in Terraform state, but the catalog read failed: %s. Create completes with this warning so Terraform Core does not taint the object or schedule a replacement order. Resolve the read failure and refresh the existing address; do not import it again or place another order.", id, err.Error()),
		)
		return
	}
	if recoveredIdentity && (model.IsPurchased.IsNull() || model.IsPurchased.IsUnknown() || !model.IsPurchased.ValueBool()) {
		resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
		resp.Diagnostics.AddError(
			fmt.Sprintf("Creating %s: purchase confirmation unavailable", productTypeName),
			fmt.Sprintf("CreateProductOrders returned no usable product ID and ListProducts did not confirm IsPurchased=true for the recovered identity %s. The identity and catalog state are retained in Terraform state, and Terraform Core marks the resource as tainted. Check the order in the PAI console before any apply: the next plan will be DestroyBeforeCreate, whose no-op Delete only removes state and whose Create places another order. After confirming the existing order, run `terraform untaint %s.<resource>` before refreshing this address; do not place another order.", id, productTypeName),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

func (r *productResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state productResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	readTimeout, timeoutDiagnostics := state.Timeouts.Read(ctx, productReadLimit)
	resp.Diagnostics.Append(timeoutDiagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	id := state.Id.ValueString()
	if id == "" {
		return
	}

	model, err := r.readProduct(ctx, state, readTimeout)
	if err != nil {
		detail := err.Error()
		if errs.IsProviderNotFound(err) {
			detail = fmt.Sprintf("ListProducts returned a valid catalog response without the configured product code and purchase identity %s. Catalog absence does not prove that the irreversible order is absent, so its state is retained. Check the PAI console and restore catalog visibility before applying; do not place another order.", id)
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListProducts", productTypeName),
			detail,
		)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// Update handles local operation timeouts and order-only normalization of
// instance_properties. Content changes to order arguments require replacement;
// no branch calls an order API.
func (r *productResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state productResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !plan.ProductCode.Equal(state.ProductCode) ||
		!plan.ChargeType.Equal(state.ChargeType) ||
		!plan.OrderType.Equal(state.OrderType) ||
		!plan.PricingCycle.Equal(state.PricingCycle) ||
		!plan.Duration.Equal(state.Duration) ||
		!plan.AutoPay.Equal(state.AutoPay) ||
		!plan.AutoRenew.Equal(state.AutoRenew) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s order arguments is not supported", productTypeName),
			"The PAI product order API has no update operation and a placed order cannot be changed. Terraform replaces the resource when its order configuration changes.",
		)
		return
	}
	equivalent, diags := productInstancePropertiesEquivalent(ctx, plan.InstanceProperties, state.InstanceProperties)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !equivalent {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Updating %s order arguments is not supported", productTypeName),
			"The PAI product order API has no update operation and a placed order cannot be changed. Terraform replaces the resource when its order configuration changes.",
		)
		return
	}
	next := state
	next.Timeouts = plan.Timeouts
	next.InstanceProperties = plan.InstanceProperties
	resp.Diagnostics.Append(resp.State.Set(ctx, next)...)
}

// Delete only removes the resource from the Terraform state: the product order
// API has no cancel or delete operation and a placed order is irreversible.
func (r *productResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state productResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.AddWarning(
		fmt.Sprintf("Destroying %s only removes it from the Terraform state", productTypeName),
		fmt.Sprintf("The product order %s remains active on the account because the service has no cancel API. Manage or stop the subscription in the PAI console if needed.", state.Id.ValueString()),
	)
}

func (r *productResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func productOrderCombinationDiagnostics(ctx context.Context, config productResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	productCode := productKnownString(config.ProductCode)
	var requiredProperties []string
	expectedPricingCycle := ""
	switch productCode {
	case "DataWorks_share":
		requiredProperties = []string{"region"}
		expectedPricingCycle = "Month"
	case "OSS_share":
		requiredProperties = []string{"commodity_type", "ord_time"}
		expectedPricingCycle = "Hour"
	case "MaxCompute_share":
		requiredProperties = []string{"region", "ord_time"}
		expectedPricingCycle = "Hour"
	default:
		return diags
	}

	if pricingCycle := productKnownString(config.PricingCycle); pricingCycle != "" && pricingCycle != expectedPricingCycle {
		diags.AddAttributeError(
			path.Root("pricing_cycle"),
			fmt.Sprintf("Invalid pricing_cycle for %s", productCode),
			fmt.Sprintf("%s supports only pricing_cycle=%q; got %q. No order request was sent.", productCode, expectedPricingCycle, pricingCycle),
		)
	}
	if productInstancePropertiesHaveUnknown(config.InstanceProperties) {
		return diags
	}
	items, itemDiags := productInstancePropertyModels(ctx, config.InstanceProperties)
	diags.Append(itemDiags...)
	if diags.HasError() {
		return diags
	}
	provided := make(map[string]bool, len(items))
	for _, item := range items {
		code := productKnownString(item.Code)
		if code != "" && strings.TrimSpace(productKnownString(item.Value)) != "" {
			provided[code] = true
		}
	}
	missing := make([]string, 0, len(requiredProperties))
	for _, code := range requiredProperties {
		if !provided[code] {
			missing = append(missing, code)
		}
	}
	if len(missing) > 0 {
		diags.AddAttributeError(
			path.Root("instance_properties"),
			fmt.Sprintf("Invalid instance_properties for %s", productCode),
			fmt.Sprintf("%s requires instance_properties entries with non-empty values for codes: %s. No order request was sent.", productCode, strings.Join(missing, ", ")),
		)
	}
	return diags
}

// productCreateRequest builds the CreateProductOrders body from the plan. The
// create-only arguments have no schema defaults, so an omitted value stays null
// in state (which keeps an imported resource plan-clean); the effective service
// defaults POSTPAY, BUY and false are applied here instead.
func productCreateRequest(ctx context.Context, plan productResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics

	chargeType := productKnownString(plan.ChargeType)
	if chargeType == "" {
		chargeType = "POSTPAY"
	}
	orderType := productKnownString(plan.OrderType)
	if orderType == "" {
		orderType = "BUY"
	}

	product := map[string]interface{}{
		"ProductCode": plan.ProductCode.ValueString(),
		"ChargeType":  chargeType,
		"OrderType":   orderType,
		"AutoRenew":   plan.AutoRenew.ValueBool(),
	}
	if !plan.PricingCycle.IsNull() && !plan.PricingCycle.IsUnknown() && plan.PricingCycle.ValueString() != "" {
		product["PricingCycle"] = plan.PricingCycle.ValueString()
	}
	if !plan.Duration.IsNull() && !plan.Duration.IsUnknown() {
		product["Duration"] = plan.Duration.ValueInt64()
	}

	properties, propertyDiags := productInstanceProperties(ctx, plan.InstanceProperties)
	diags.Append(propertyDiags...)
	if diags.HasError() {
		return nil, diags
	}
	if len(properties) > 0 {
		product["InstanceProperties"] = properties
	}

	body := map[string]interface{}{
		"AutoPay":  plan.AutoPay.ValueBool(),
		"Products": []interface{}{product},
	}
	return body, diags
}

// productInstanceProperties converts the configured instance_properties block
// into the API list. An element without any of code, name or value is rejected
// instead of being silently dropped.
func productInstanceProperties(ctx context.Context, value types.List) ([]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	if value.IsNull() || value.IsUnknown() {
		return nil, diags
	}

	var items []productInstancePropertyModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	if diags.HasError() {
		return nil, diags
	}

	properties := make([]interface{}, 0, len(items))
	for i, item := range items {
		property := map[string]interface{}{}
		if text := productKnownString(item.Code); text != "" {
			property["Code"] = text
		}
		if text := productKnownString(item.Name); text != "" {
			property["Name"] = text
		}
		if text := productKnownString(item.Value); text != "" {
			property["Value"] = text
		}
		if len(property) == 0 {
			diags.AddAttributeError(
				path.Root("instance_properties").AtListIndex(i),
				"Invalid instance_properties element",
				fmt.Sprintf("instance_properties[%d] must set at least one of code, name or value", i),
			)
			continue
		}
		properties = append(properties, property)
	}
	return properties, diags
}

type productReadFunc func(context.Context, productResourceModel, time.Duration) (productResourceModel, error)

func productReadWithRemainingBudget(ctx context.Context, state productResourceModel, deadline time.Time, read productReadFunc) (productResourceModel, error) {
	return read(ctx, state, time.Until(deadline))
}

// readProduct refreshes the catalog data from ListProducts. The order arguments
// the API does not return (charge_type, order_type, pricing_cycle, duration,
// auto_pay, auto_renew and instance_properties) are kept from the prior state.
func (r *productResource) readProduct(ctx context.Context, prior productResourceModel, operationTimeout time.Duration) (productResourceModel, error) {
	id := prior.Id.ValueString()
	query := map[string]*string{}
	productCode := productKnownString(prior.ProductCode)
	if productCode == "" {
		productCode = id
	}
	if productCode != "" {
		query["ProductCodes"] = tea.String(productCode)
	}

	response, err := helper.RetryWithPolicy(ctx, operationTimeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {
		return r.Meta().RoaWithContext(ctx, "GET", productAPICode, productAPIVersion, productListPath, query, nil, nil)
	})
	logs.AddDebug("ListProducts", response, query)
	if err != nil {
		return productResourceModel{}, errs.WrapErrorf(err, errs.DefaultErrorMsg, id, "ListProducts", errs.AlibabaCloudSdkGoERROR)
	}

	object, found, err := productFindByID(response, id, productCode)
	if err != nil {
		return productResourceModel{}, errs.WrapErrorf(err, errs.FailedGetAttributeMsg, id, "$.Products", response)
	}
	if !found {
		return productResourceModel{}, errs.WrapErrorf(errs.NotFoundErr("PAIWorkspace:Product", id), errs.NotFoundMsg, response)
	}

	model := prior
	model.Id = types.StringValue(id)
	model.ProductId = productString(object["ProductId"])
	if model.ProductId.ValueString() == "" {
		model.ProductId = types.StringNull()
	}
	// product_code is a required argument echoed by the catalog: a normal read
	// keeps the configured value and only an import fills it from the response.
	if productKnownString(model.ProductCode) == "" {
		if code, ok := object["ProductCode"].(string); ok && code != "" {
			model.ProductCode = types.StringValue(code)
		}
	}
	model.IsPurchased = productBool(object["IsPurchased"])
	model.HasPermissionToPurchase = productBool(object["HasPermissionToPurchase"])
	model.PurchaseUrl = productString(object["PurchaseUrl"])
	model.RegionId = types.StringValue(r.Meta().RegionId)
	return model, nil
}

// productIDFromCreateResponse returns the service purchase identifier from ProductIds[0].
func productIDFromCreateResponse(response map[string]interface{}) (string, error) {
	raw, ok := response["ProductIds"]
	if !ok || raw == nil {
		return "", fmt.Errorf("CreateProductOrders returned no ProductIds: %v", response)
	}
	ids, ok := raw.([]interface{})
	if !ok {
		return "", fmt.Errorf("CreateProductOrders returned an unexpected ProductIds type %T: %v", raw, raw)
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("CreateProductOrders returned an empty ProductIds")
	}
	id, ok := ids[0].(string)
	if !ok || id == "" {
		return "", fmt.Errorf("CreateProductOrders returned an invalid ProductIds[0] %T %v", ids[0], ids[0])
	}
	return id, nil
}

func productOrderUnknownOutcomeDetail(cause string) string {
	return fmt.Sprintf("%s\n\nCreateProductOrders is non-idempotent and the order outcome is unknown. Check the PAI console before retrying; if the product was purchased, adopt its product code with `terraform import %s.<resource> <product_code>` instead of placing another order.", cause, productTypeName)
}

// productFindByID selects the entry with the configured ProductCode and a
// ProductCode or ProductId equal to the purchase identifier returned by
// CreateProductOrders. Requiring the configured code prevents a ProductId match
// on another catalog entry. A missing or malformed Products container is an
// error. A valid list with no match produces NotFound for the caller to report
// while retaining state, because catalog absence does not prove order absence.
func productFindByID(response map[string]interface{}, id, productCode string) (map[string]interface{}, bool, error) {
	raw, ok := response["Products"]
	if !ok || raw == nil {
		return nil, false, fmt.Errorf("ListProducts response did not contain the Products list")
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil, false, fmt.Errorf("ListProducts returned an unexpected Products type %T", raw)
	}
	for i, item := range items {
		object, ok := item.(map[string]interface{})
		if !ok {
			return nil, false, fmt.Errorf("ListProducts returned an invalid Products[%d] element of type %T", i, item)
		}
		productId, productIdOK := object["ProductId"].(string)
		if rawProductId, exists := object["ProductId"]; exists && rawProductId != nil && !productIdOK {
			return nil, false, fmt.Errorf("ListProducts returned an invalid Products[%d].ProductId", i)
		}
		catalogCode, productCodeOK := object["ProductCode"].(string)
		if rawProductCode, exists := object["ProductCode"]; exists && rawProductCode != nil && !productCodeOK {
			return nil, false, fmt.Errorf("ListProducts returned an invalid Products[%d].ProductCode", i)
		}
		if catalogCode == productCode && (catalogCode == id || (productId != "" && productId == id)) {
			return object, true, nil
		}
	}
	return nil, false, nil
}

func productInstancePropertiesHaveUnknown(value types.List) bool {
	if value.IsUnknown() {
		return true
	}
	if value.IsNull() {
		return false
	}
	for _, element := range value.Elements() {
		if element.IsUnknown() {
			return true
		}
		object, ok := element.(types.Object)
		if !ok {
			continue
		}
		for _, attribute := range object.Attributes() {
			if attribute.IsUnknown() {
				return true
			}
		}
	}
	return false
}

// productInstancePropertiesEquivalent reports whether two instance_properties
// lists carry the same key/value elements regardless of order. Null and empty
// lists are equivalent because the block carries no values.
func productInstancePropertiesEquivalent(ctx context.Context, a, b types.List) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	if a.IsUnknown() || b.IsUnknown() {
		return false, diags
	}
	left, leftDiags := productInstancePropertyModels(ctx, a)
	diags.Append(leftDiags...)
	right, rightDiags := productInstancePropertyModels(ctx, b)
	diags.Append(rightDiags...)
	if diags.HasError() {
		return false, diags
	}
	if len(left) != len(right) {
		return false, diags
	}
	counts := make(map[[3]string]int, len(left))
	for _, item := range left {
		counts[productInstancePropertyKey(item)]++
	}
	for _, item := range right {
		key := productInstancePropertyKey(item)
		counts[key]--
		if counts[key] < 0 {
			return false, diags
		}
	}
	return true, diags
}

func productInstancePropertyModels(ctx context.Context, value types.List) ([]productInstancePropertyModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	if value.IsNull() || value.IsUnknown() {
		return nil, diags
	}
	var items []productInstancePropertyModel
	diags.Append(value.ElementsAs(ctx, &items, false)...)
	return items, diags
}

func productInstancePropertyKey(item productInstancePropertyModel) [3]string {
	return [3]string{productKnownString(item.Code), productKnownString(item.Name), productKnownString(item.Value)}
}

func productKnownString(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}

func productString(raw interface{}) types.String {
	if text, ok := raw.(string); ok {
		return types.StringValue(text)
	}
	return types.StringNull()
}

func productBool(raw interface{}) types.Bool {
	if value, ok := raw.(bool); ok {
		return types.BoolValue(value)
	}
	return types.BoolNull()
}
