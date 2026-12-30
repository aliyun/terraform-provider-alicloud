package threatdetection

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const threatDetectionProductsDataSourceTypeName = "alicloud_threat_detection_products"

var (
	_ datasource.DataSource              = &threatDetectionProductsDataSource{}
	_ datasource.DataSourceWithConfigure = &threatDetectionProductsDataSource{}
)

// NewThreatDetectionProductsDataSource returns the CTDR ingestion product data source.
func NewThreatDetectionProductsDataSource() datasource.DataSource {
	return &threatDetectionProductsDataSource{}
}

type threatDetectionProductsDataSource struct {
	fwadapt.DataSourceBase
}

type threatDetectionProductsDataSourceModel struct {
	Id          types.String `tfsdk:"id"`
	Ids         types.List   `tfsdk:"ids"`
	ProductIds  types.List   `tfsdk:"product_ids"`
	ProductName types.String `tfsdk:"product_name"`
	ProductType types.String `tfsdk:"product_type"`
	VendorId    types.String `tfsdk:"vendor_id"`
	Lang        types.String `tfsdk:"lang"`
	Products    types.List   `tfsdk:"products"`
}

var threatDetectionProductEntryAttrTypes = map[string]attr.Type{
	"product_id":                    types.StringType,
	"product_name":                  types.StringType,
	"product_alias":                 types.StringType,
	"product_type":                  types.StringType,
	"vendor_id":                     types.StringType,
	"vendor_name":                   types.StringType,
	"create_time":                   types.Int64Type,
	"update_time":                   types.Int64Type,
	"active_time":                   types.Int64Type,
	"total_data_ingestion_count":    types.Int64Type,
	"enabled_data_ingestion_count":  types.Int64Type,
	"abnormal_data_ingestion_count": types.Int64Type,
	"allow_add_data_ingestion":      types.BoolType,
}

var threatDetectionProductEntryObjectType = types.ObjectType{AttrTypes: threatDetectionProductEntryAttrTypes}

func (d *threatDetectionProductsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = threatDetectionProductsDataSourceTypeName
}

func (d *threatDetectionProductsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provides a list of Threat Detection (CTDR) ingestion products visible to the current account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the matched product IDs.",
			},
			"ids": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "The IDs of the products that match the configured filters.",
			},
			"product_ids": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "A list of product IDs to filter by. When omitted, all products are considered.",
			},
			"product_name": schema.StringAttribute{
				Optional:    true,
				Description: "A product name substring to filter by. It matches the product name or the product alias.",
			},
			"product_type": schema.StringAttribute{
				Optional:    true,
				Description: "The product type to filter by. Valid values: `custom` and `preset`.",
				Validators: []validator.String{
					stringvalidator.OneOf("custom", "preset"),
				},
			},
			"vendor_id": schema.StringAttribute{
				Optional:    true,
				Description: "The vendor ID to filter by.",
			},
			"lang": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The language of the API response messages. Valid values: `zh` and `en`. Defaults to `zh`. It is sent as `Lang`.",
				Validators: []validator.String{
					stringvalidator.OneOf("zh", "en"),
				},
			},
			"products": schema.ListAttribute{
				Computed:    true,
				ElementType: threatDetectionProductEntryObjectType,
				Description: "A list of ingestion products that match the configured filters.",
			},
		},
	}
}

func (d *threatDetectionProductsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// A configuration that still carries unknown values cannot be turned into a
	// complete request: the filters below treat an unknown value as absent, so the
	// read would answer a wider question than the one asked.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", threatDetectionProductsDataSourceTypeName),
			"The configuration still contains unknown values, so the filters they define cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model threatDetectionProductsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, threatDetectionProductDefaultTimeout)
	defer cancel()
	regionId := threatDetectionProductRegionId(d.Meta())
	lang := threatDetectionProductLang(model.Lang)
	request := map[string]interface{}{
		"RegionId": regionId,
		"Lang":     lang,
	}

	idFilter := make(map[string]struct{})
	if !model.ProductIds.IsNull() && !model.ProductIds.IsUnknown() {
		for i, element := range model.ProductIds.Elements() {
			text, ok := element.(types.String)
			if !ok || text.IsNull() || text.IsUnknown() || strings.TrimSpace(text.ValueString()) == "" {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Reading %s: invalid product_ids element", threatDetectionProductsDataSourceTypeName),
					fmt.Sprintf("product_ids[%d] is %v; every entry must be a product ID such as \"alibaba_cloud_sas\". Remove the entry or set the ID returned by the resource.", i, element),
				)
				return
			}
			idFilter[strings.TrimSpace(text.ValueString())] = struct{}{}
		}
		if len(idFilter) == 0 {
			// An explicitly empty ID set is a real filter with no possible match, not
			// an omitted filter. Avoid the account-wide listing entirely.
			model.Id = types.StringValue(helper.DataResourceIdHash([]string{}))
			model.Ids = threatDetectionProductStringList([]string{})
			model.Lang = types.StringValue(lang)
			model.Products = types.ListValueMust(threatDetectionProductEntryObjectType, []attr.Value{})
			resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
			return
		}
	}
	nameFilter := ""
	if !model.ProductName.IsNull() && !model.ProductName.IsUnknown() {
		nameFilter = strings.TrimSpace(model.ProductName.ValueString())
	}
	typeFilter := ""
	if !model.ProductType.IsNull() && !model.ProductType.IsUnknown() {
		typeFilter = strings.TrimSpace(model.ProductType.ValueString())
	}
	vendorFilter := ""
	if !model.VendorId.IsNull() && !model.VendorId.IsUnknown() {
		vendorFilter = strings.TrimSpace(model.VendorId.ValueString())
	}

	// The gateway does not honor the ProductIds filter and ListProducts documents its
	// ProductName member as deprecated, so the data source lists the account's products
	// (every page) and applies all filters to the complete listing.
	objects, err := threatDetectionProductListAll(opCtx, d.Meta(), threatDetectionProductsDataSourceTypeName, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling ListProducts", threatDetectionProductsDataSourceTypeName),
			err.Error(),
		)
		return
	}

	matched := make([]map[string]interface{}, 0, len(objects))
	for _, object := range objects {
		if threatDetectionProductMatchesFilters(object, idFilter, nameFilter, typeFilter, vendorFilter) {
			matched = append(matched, object)
		}
	}
	sort.SliceStable(matched, func(i, j int) bool {
		return strings.TrimSpace(threatDetectionProductString(matched[i], "ProductId")) < strings.TrimSpace(threatDetectionProductString(matched[j], "ProductId"))
	})

	ids := make([]string, 0, len(matched))
	elements := make([]attr.Value, 0, len(matched))
	for _, object := range matched {
		productId := strings.TrimSpace(threatDetectionProductString(object, "ProductId"))
		if productId == "" {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: decoding ListProducts entry", threatDetectionProductsDataSourceTypeName),
				"ListProducts returned a matching product without a usable ProductId, so the matching result cannot be reported without its identity.",
			)
			return
		}
		ids = append(ids, productId)
		element, err := threatDetectionProductEntry(object)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: decoding ListProducts entry %s", threatDetectionProductsDataSourceTypeName, productId),
				err.Error(),
			)
			return
		}
		elements = append(elements, element)
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", threatDetectionProductsDataSourceTypeName),
			ctxErr.Error(),
		)
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(ids))
	model.Ids = threatDetectionProductStringList(ids)
	model.Lang = types.StringValue(lang)
	model.Products = types.ListValueMust(threatDetectionProductEntryObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// threatDetectionProductMatchesFilters applies the configured filters to one listed
// product. product_name matches ProductName or ProductAlias case-insensitively, since
// ProductName is deprecated and a custom product may carry its display name in either.
// Each field is matched on its own, so a filter can never match across the boundary
// between the two values.
func threatDetectionProductMatchesFilters(object map[string]interface{}, idFilter map[string]struct{}, nameFilter, typeFilter, vendorFilter string) bool {
	if len(idFilter) > 0 {
		if _, ok := idFilter[strings.TrimSpace(threatDetectionProductString(object, "ProductId"))]; !ok {
			return false
		}
	}
	if nameFilter != "" {
		needle := strings.ToLower(nameFilter)
		name := strings.ToLower(threatDetectionProductString(object, "ProductName"))
		alias := strings.ToLower(threatDetectionProductString(object, "ProductAlias"))
		if !strings.Contains(name, needle) && !strings.Contains(alias, needle) {
			return false
		}
	}
	if typeFilter != "" && !strings.EqualFold(strings.TrimSpace(threatDetectionProductString(object, "ProductType")), typeFilter) {
		return false
	}
	if vendorFilter != "" && strings.TrimSpace(threatDetectionProductString(object, "VendorId")) != vendorFilter {
		return false
	}
	return true
}

// threatDetectionProductEntry decodes one ListProducts entry into the products list
// element. Missing members become null instead of a zero value so the output does not
// invent data the service did not return.
func threatDetectionProductEntry(object map[string]interface{}) (types.Object, error) {
	attributes := make(map[string]attr.Value, len(threatDetectionProductEntryAttrTypes))

	name := threatDetectionProductNameFromObject(object)
	attributes["product_id"] = threatDetectionProductEntryString(object, "ProductId")
	if name == "" {
		attributes["product_name"] = types.StringNull()
	} else {
		attributes["product_name"] = types.StringValue(name)
	}
	attributes["product_alias"] = threatDetectionProductEntryString(object, "ProductAlias")
	attributes["product_type"] = threatDetectionProductEntryString(object, "ProductType")
	attributes["vendor_id"] = threatDetectionProductEntryString(object, "VendorId")
	attributes["vendor_name"] = threatDetectionProductEntryString(object, "VendorName")

	for _, key := range []string{"CreateTime", "UpdateTime", "ActiveTime", "TotalDataIngestionCount", "EnabledDataIngestionCount", "AbnormalDataIngestionCount"} {
		value, ok := threatDetectionProductObjectInt64(object, key)
		if !ok {
			attributes[threatDetectionProductEntryKeyName(key)] = types.Int64Null()
			continue
		}
		attributes[threatDetectionProductEntryKeyName(key)] = types.Int64Value(value)
	}

	if allow, ok := threatDetectionProductObjectBool(object, "AllowAddDataIngestion"); ok {
		attributes["allow_add_data_ingestion"] = types.BoolValue(allow)
	} else {
		attributes["allow_add_data_ingestion"] = types.BoolNull()
	}

	value, diags := types.ObjectValue(threatDetectionProductEntryAttrTypes, attributes)
	if diags.HasError() {
		messages := make([]string, 0, len(diags))
		for _, item := range diags.Errors() {
			messages = append(messages, item.Summary()+": "+item.Detail())
		}
		return types.ObjectNull(threatDetectionProductEntryAttrTypes), fmt.Errorf("building product entry: %s", strings.Join(messages, "; "))
	}
	return value, nil
}

// threatDetectionProductEntryString maps an API member name to its snake_case output
// attribute name.
func threatDetectionProductEntryKeyName(apiName string) string {
	switch apiName {
	case "CreateTime":
		return "create_time"
	case "UpdateTime":
		return "update_time"
	case "ActiveTime":
		return "active_time"
	case "TotalDataIngestionCount":
		return "total_data_ingestion_count"
	case "EnabledDataIngestionCount":
		return "enabled_data_ingestion_count"
	case "AbnormalDataIngestionCount":
		return "abnormal_data_ingestion_count"
	default:
		return apiName
	}
}

// threatDetectionProductEntryString reads a string member, defaulting to an empty
// string (an absent member is not an error for the data source output).
func threatDetectionProductEntryString(object map[string]interface{}, key string) types.String {
	if value, ok := object[key]; ok {
		if text, ok := value.(string); ok {
			return types.StringValue(text)
		}
	}
	return types.StringNull()
}

func threatDetectionProductStringList(values []string) types.List {
	elements := make([]attr.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, types.StringValue(value))
	}
	return types.ListValueMust(types.StringType, elements)
}
