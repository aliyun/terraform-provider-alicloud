package bssopenapi

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/provider/fwadapt"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	bssAccountBillTypeName   = "alicloud_bss_open_api_account_bill"
	bssAccountBillReadBudget = 10 * time.Minute
)

var (
	_ datasource.DataSource              = &bssAccountBillDataSource{}
	_ datasource.DataSourceWithConfigure = &bssAccountBillDataSource{}
)

// NewBssOpenApiAccountBillDataSource returns the account bill data source.
func NewBssOpenApiAccountBillDataSource() datasource.DataSource {
	return &bssAccountBillDataSource{}
}

type bssAccountBillDataSource struct {
	fwadapt.DataSourceBase
}

type bssAccountBillModel struct {
	Id               types.String `tfsdk:"id"`
	BillingCycle     types.String `tfsdk:"billing_cycle"`
	Granularity      types.String `tfsdk:"granularity"`
	BillingDate      types.String `tfsdk:"billing_date"`
	ProductCode      types.String `tfsdk:"product_code"`
	BillOwnerId      types.Int64  `tfsdk:"bill_owner_id"`
	IsGroupByProduct types.Bool   `tfsdk:"is_group_by_product"`
	AccountId        types.String `tfsdk:"account_id"`
	AccountName      types.String `tfsdk:"account_name"`
	TotalCount       types.Int64  `tfsdk:"total_count"`
	Items            types.List   `tfsdk:"items"`
}

var bssAccountBillItemAttrTypes = map[string]attr.Type{
	"adjust_amount":            types.Float64Type,
	"bill_account_id":          types.StringType,
	"bill_account_name":        types.StringType,
	"billing_date":             types.StringType,
	"biz_type":                 types.StringType,
	"cash_amount":              types.Float64Type,
	"cost_unit":                types.StringType,
	"currency":                 types.StringType,
	"deducted_by_cash_coupons": types.Float64Type,
	"deducted_by_coupons":      types.Float64Type,
	"deducted_by_prepaid_card": types.Float64Type,
	"invoice_discount":         types.Float64Type,
	"outstanding_amount":       types.Float64Type,
	"owner_id":                 types.StringType,
	"owner_name":               types.StringType,
	"payment_amount":           types.Float64Type,
	"pip_code":                 types.StringType,
	"pretax_amount":            types.Float64Type,
	"pretax_gross_amount":      types.Float64Type,
	"product_code":             types.StringType,
	"product_name":             types.StringType,
	"subscription_type":        types.StringType,
}

var bssAccountBillItemObjectType = types.ObjectType{AttrTypes: bssAccountBillItemAttrTypes}

func (d *bssAccountBillDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = bssAccountBillTypeName
}

func (d *bssAccountBillDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the account bill of the current Alibaba Cloud account for a billing cycle, queried with the QueryAccountBill operation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the billing date, expense-center product code, product, business type and billing account of every returned record. The records are ordered by that identity, not by the order the service returned them.",
			},
			"billing_cycle": schema.StringAttribute{
				Required:    true,
				Description: "The billing cycle to query, in `yyyy-MM` format. Only the last 18 cycles are supported; the current cycle is for reference only, because it is still being settled.",
			},
			"granularity": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf("MONTHLY", "DAILY"),
				},
				Description: "The granularity of the query. Valid values: `MONTHLY`, `DAILY`. Defaults to `MONTHLY`. `DAILY` requires `billing_date` and is subject to the same data lag as the monthly bill.",
			},
			"billing_date": schema.StringAttribute{
				Optional:    true,
				Description: "The billing date to query, in `yyyy-MM-dd` format. Required when `granularity` is `DAILY`, and the month of the date must match `billing_cycle`. When omitted the service returns the monthly bill of `billing_cycle`.",
			},
			"product_code": schema.StringAttribute{
				Optional:    true,
				Description: "The product code to limit the query to, such as `ecs`. Requires `is_group_by_product = true`: the service returns the product code of a record only in a product-grouped query, so the data source verifies the returned records against the code only then. A code no product can match is answered with an empty bill. When omitted the bill of every product is returned.",
			},
			"bill_owner_id": schema.Int64Attribute{
				Optional:    true,
				Description: "The UID of the resource owner account, which is the account that actually uses the resources. When omitted the bill of the whole account hierarchy is returned.",
			},
			"is_group_by_product": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to group the records by product. When set to `true` the records carry `product_code`, `product_name` and `subscription_type`; the service omits these members otherwise. Must be `true` when `product_code` is set. Defaults to `false`.",
			},
			"account_id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the account the bill belongs to.",
			},
			"account_name": schema.StringAttribute{
				Computed:    true,
				Description: "The name of the account the bill belongs to.",
			},
			"total_count": schema.Int64Attribute{
				Computed:    true,
				Description: "The total number of records the query matched, across every page the data source read. When `product_code` is set, the number of collected records that carry that product code.",
			},
			"items": schema.ListAttribute{
				Computed:    true,
				ElementType: bssAccountBillItemObjectType,
				Description: "The bill records the query matched. When `product_code` is set, only the collected records that carry that product code are returned. See [`items`](#items) below.",
			},
		},
	}
}

func (d *bssAccountBillDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// A configuration that still carries unknown values cannot be turned into a
	// complete request: the filters below treat an unknown value as absent, so
	// the read would answer a wider question than the one asked.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", bssAccountBillTypeName),
			"The configuration still contains unknown values, so the filters they define cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model bssAccountBillModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	billingCycle := strings.TrimSpace(model.BillingCycle.ValueString())
	if billingCycle == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing billing cycle", bssAccountBillTypeName),
			"billing_cycle is required and must be a billing cycle in yyyy-MM format, such as \"2026-11\".",
		)
		return
	}
	granularity := strings.TrimSpace(model.Granularity.ValueString())
	billingDate := strings.TrimSpace(model.BillingDate.ValueString())
	if granularity == "DAILY" && billingDate == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing billing date", bssAccountBillTypeName),
			"billing_date is required when granularity is \"DAILY\". Set it to a date in yyyy-MM-dd format whose month matches billing_cycle, or query with the default MONTHLY granularity.",
		)
		return
	}

	productCode := strings.TrimSpace(model.ProductCode.ValueString())
	groupedByProduct := !model.IsGroupByProduct.IsNull() && !model.IsGroupByProduct.IsUnknown() && model.IsGroupByProduct.ValueBool()
	// A product filter is verifiable only in a product-grouped query: the
	// service returns the product code of a record only then, and it has been
	// observed to answer an ungrouped filtered query with the bill of every
	// product, so the narrowed question cannot be answered reliably.
	if productCode != "" && !groupedByProduct {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: product_code requires a product-grouped query", bssAccountBillTypeName),
			fmt.Sprintf("is_group_by_product must be set to true when product_code is set: the service returns the product code of a record only in a product-grouped query, so a query narrowed to %q cannot be verified otherwise. Set is_group_by_product = true, or remove product_code to read the bill of every product.", productCode),
		)
		return
	}

	request := map[string]interface{}{
		"BillingCycle": billingCycle,
	}
	if granularity != "" {
		request["Granularity"] = granularity
	}
	if billingDate != "" {
		request["BillingDate"] = billingDate
	}
	if productCode != "" {
		request["ProductCode"] = productCode
	}
	if !model.BillOwnerId.IsNull() && !model.BillOwnerId.IsUnknown() {
		request["BillOwnerId"] = model.BillOwnerId.ValueInt64()
	}
	if !model.IsGroupByProduct.IsNull() && !model.IsGroupByProduct.IsUnknown() {
		request["IsGroupByProduct"] = model.IsGroupByProduct.ValueBool()
	}

	ctx, cancel := context.WithTimeout(ctx, bssAccountBillReadBudget)
	defer cancel()

	data, objects, err := queryBssOpenApiAccountBill(ctx, d.Meta(), bssAccountBillTypeName, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling QueryAccountBill", bssAccountBillTypeName),
			err.Error(),
		)
		return
	}
	// A response that reports records but carries none means the members the
	// data source decodes no longer match the service response; answering with
	// an empty bill would read as a bill of zero records instead.
	totalCount, totalCountKnown := bssReportDefinitionInt64(data["TotalCount"])
	if totalCountKnown && totalCount > 0 && len(objects) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the QueryAccountBill response reports %d records but carries none", bssAccountBillTypeName, totalCount),
			"The response members the data source decodes do not match the service response; report this to the provider maintainers.",
		)
		return
	}
	// A response that carries fewer records than it reports leaves the bill
	// silently short: the pages the service offered did not add up to the
	// announced total, so the mismatch is surfaced instead of passing a
	// partial bill off as the whole one. A product-filtered read is refused
	// outright in the filter below, so the warning covers only the unfiltered
	// read.
	if productCode == "" && totalCountKnown && totalCount > 0 && int64(len(objects)) < totalCount {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: the QueryAccountBill response reports %d records but carries %d", bssAccountBillTypeName, totalCount, len(objects)),
			"The service returned fewer records than its announced total. The bill is incomplete; narrow the query (for example by product) or retry the read.",
		)
	}

	// Every record is identified by the dimensions the service groups the bill
	// by, so the data source ID changes when the matched records change. The
	// records are sorted by that identity before the list is built: the
	// pagination order is not stable across reads, and both the list and its
	// hash would drift with it.
	records := bssBuildBillRecords(objects, bssAccountBillIdentity)
	if productCode != "" {
		var err error
		records, err = bssAccountBillRecordsForProduct(bssAccountBillTypeName, productCode, records, totalCount, totalCountKnown)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: filtering the QueryAccountBill records by product", bssAccountBillTypeName),
				err.Error(),
			)
			return
		}
	}

	itemIds := make([]string, 0, len(records))
	elements := make([]attr.Value, 0, len(records))
	for _, record := range records {
		itemIds = append(itemIds, record.id)
		// The decoder reports failures by the record's position among the
		// records the pagination collected, not by its position after the
		// sort above.
		element, err := bssAccountBillItem(record.object, record.position)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: decoding QueryAccountBill record", bssAccountBillTypeName),
				err.Error(),
			)
			return
		}
		elements = append(elements, element)
	}

	// A cancelled or expired read must not return a partial result to state.
	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", bssAccountBillTypeName),
			ctxErr.Error(),
		)
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(itemIds))
	model.AccountId = bssBillMemberString(data, "AccountID")
	model.AccountName = bssBillMemberString(data, "AccountName")
	// A product-filtered read reports the records the filter kept, not the
	// total the service announced: the service has been observed to answer a
	// filtered query with the bill of every product, so its total counts
	// records the filter did not keep.
	switch {
	case productCode != "":
		model.TotalCount = types.Int64Value(int64(len(records)))
	case totalCountKnown:
		model.TotalCount = types.Int64Value(totalCount)
	default:
		model.TotalCount = types.Int64Value(int64(len(objects)))
	}
	model.Items = types.ListValueMust(bssAccountBillItemObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// bssAccountBillRecordsForProduct narrows the records a product-filtered
// QueryAccountBill read collected to the product the filter named. The service
// has been observed to answer such a query with the bill of every product, so
// every collected record is verified against the filter instead of trusting
// the service to have applied it: a read the service reports as longer than
// the records it returned cannot be verified, and a record whose product code
// member is missing cannot be proven to be another product's; both are
// reported instead of being dropped, because a bill that cannot be verified
// must not pass for the bill of the product. A filter no record matches is a
// query that matched nothing, so it is answered with the empty set.
func bssAccountBillRecordsForProduct(typeName, productCode string, records []bssBillRecord, totalCount int64, totalCountKnown bool) ([]bssBillRecord, error) {
	if totalCountKnown && totalCount > int64(len(records)) {
		return nil, fmt.Errorf("%s: the QueryAccountBill response reports %d records but carries %d, so the bill of product %q cannot be verified", typeName, totalCount, len(records), productCode)
	}
	filtered := make([]bssBillRecord, 0, len(records))
	for _, record := range records {
		code, ok := record.object["ProductCode"].(string)
		if !ok || code == "" {
			return nil, fmt.Errorf("%s: record %d of the collected bill carries no product code, so it cannot be verified to belong to product %q", typeName, record.position, productCode)
		}
		if code == productCode {
			filtered = append(filtered, record)
		}
	}
	return filtered, nil
}

// bssBillMemberString reads an account identity member: an absent member
// stays null instead of becoming an empty string, so a response without the
// member is distinguishable from an account whose identity is empty.
func bssBillMemberString(object map[string]interface{}, key string) types.String {
	if text, ok := object[key].(string); ok {
		return types.StringValue(text)
	}
	return types.StringNull()
}

// bssAccountBillItem decodes one bill record. The product members are present
// only when the query grouped by product; they stay null otherwise.
func bssAccountBillItem(object map[string]interface{}, index int) (types.Object, error) {
	readString := func(key string) types.String {
		if text, ok := object[key].(string); ok {
			return types.StringValue(text)
		}
		return types.StringNull()
	}
	// The first unusable amount stops the decoding, so the caller never sees a
	// half-decoded record.
	var decodeErr error
	readFloat := func(key string) types.Float64 {
		if decodeErr != nil {
			return types.Float64Null()
		}
		value, present := object[key]
		if !present || value == nil {
			return types.Float64Null()
		}
		amount, ok := bssBillFloat64(value)
		if !ok {
			decodeErr = fmt.Errorf("record %d of the collected bill returned %v for %s, which is not a number", index, value, key)
			return types.Float64Null()
		}
		return types.Float64Value(amount)
	}

	attributes := map[string]attr.Value{
		"adjust_amount":            readFloat("AdjustAmount"),
		"bill_account_id":          readString("BillAccountID"),
		"bill_account_name":        readString("BillAccountName"),
		"billing_date":             readString("BillingDate"),
		"biz_type":                 readString("BizType"),
		"cash_amount":              readFloat("CashAmount"),
		"cost_unit":                readString("CostUnit"),
		"currency":                 readString("Currency"),
		"deducted_by_cash_coupons": readFloat("DeductedByCashCoupons"),
		"deducted_by_coupons":      readFloat("DeductedByCoupons"),
		"deducted_by_prepaid_card": readFloat("DeductedByPrepaidCard"),
		"invoice_discount":         readFloat("InvoiceDiscount"),
		"outstanding_amount":       readFloat("OutstandingAmount"),
		"owner_id":                 readString("OwnerID"),
		"owner_name":               readString("OwnerName"),
		"payment_amount":           readFloat("PaymentAmount"),
		"pip_code":                 readString("PipCode"),
		"pretax_amount":            readFloat("PretaxAmount"),
		"pretax_gross_amount":      readFloat("PretaxGrossAmount"),
		"product_code":             readString("ProductCode"),
		"product_name":             readString("ProductName"),
		"subscription_type":        readString("SubscriptionType"),
	}
	if decodeErr != nil {
		return types.ObjectNull(bssAccountBillItemAttrTypes), decodeErr
	}
	return types.ObjectValueMust(bssAccountBillItemAttrTypes, attributes), nil
}

// bssAccountBillMember reads a text member of a decoded bill response,
// returning an empty string when the member is absent.
func bssAccountBillMember(object map[string]interface{}, key string) string {
	if text, ok := object[key].(string); ok {
		return text
	}
	return ""
}

// bssAccountBillIdentity reads the dimensions the service groups the account
// bill by: every record is identified by them.
func bssAccountBillIdentity(object map[string]interface{}) string {
	return fmt.Sprintf("%s|%s|%s|%s|%s",
		bssAccountBillMember(object, "BillingDate"),
		bssAccountBillMember(object, "PipCode"),
		bssAccountBillMember(object, "ProductCode"),
		bssAccountBillMember(object, "BizType"),
		bssAccountBillMember(object, "BillAccountID"),
	)
}
