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
	bssInstanceBillTypeName   = "alicloud_bss_open_api_instance_bill"
	bssInstanceBillReadBudget = 10 * time.Minute
)

var (
	_ datasource.DataSource              = &bssInstanceBillDataSource{}
	_ datasource.DataSourceWithConfigure = &bssInstanceBillDataSource{}
)

// NewBssOpenApiInstanceBillDataSource returns the instance bill data source.
func NewBssOpenApiInstanceBillDataSource() datasource.DataSource {
	return &bssInstanceBillDataSource{}
}

type bssInstanceBillDataSource struct {
	fwadapt.DataSourceBase
}

type bssInstanceBillModel struct {
	Id               types.String `tfsdk:"id"`
	BillingCycle     types.String `tfsdk:"billing_cycle"`
	Granularity      types.String `tfsdk:"granularity"`
	BillingDate      types.String `tfsdk:"billing_date"`
	ProductCode      types.String `tfsdk:"product_code"`
	ProductType      types.String `tfsdk:"product_type"`
	SubscriptionType types.String `tfsdk:"subscription_type"`
	InstanceId       types.String `tfsdk:"instance_id"`
	PipCode          types.String `tfsdk:"pip_code"`
	IsBillingItem    types.Bool   `tfsdk:"is_billing_item"`
	IsHideZeroCharge types.Bool   `tfsdk:"is_hide_zero_charge"`
	BillOwnerId      types.Int64  `tfsdk:"bill_owner_id"`
	AccountId        types.String `tfsdk:"account_id"`
	AccountName      types.String `tfsdk:"account_name"`
	TotalCount       types.Int64  `tfsdk:"total_count"`
	Items            types.List   `tfsdk:"items"`
}

// The instance bill keeps every member of the DescribeInstanceBill record. The
// billing-item members (list price, usage and their units) are present only
// when the query asked for the billing-item granularity; the instance members
// (configuration, specification, nickname, IPs, zone) lag behind the amounts by
// about a day, so they can be absent for recent records.
var bssInstanceBillItemAttrTypes = map[string]attr.Type{
	"adjust_amount":                types.Float64Type,
	"after_discount_amount":        types.Float64Type,
	"bill_account_id":              types.StringType,
	"bill_account_name":            types.StringType,
	"billing_date":                 types.StringType,
	"billing_item":                 types.StringType,
	"billing_item_code":            types.StringType,
	"billing_type":                 types.StringType,
	"biz_type":                     types.StringType,
	"cash_amount":                  types.Float64Type,
	"commodity_code":               types.StringType,
	"cost_unit":                    types.StringType,
	"currency":                     types.StringType,
	"deducted_by_cash_coupons":     types.Float64Type,
	"deducted_by_coupons":          types.Float64Type,
	"deducted_by_prepaid_card":     types.Float64Type,
	"deducted_by_resource_package": types.StringType,
	"instance_config":              types.StringType,
	"instance_id":                  types.StringType,
	"instance_spec":                types.StringType,
	"internet_ip":                  types.StringType,
	"intranet_ip":                  types.StringType,
	"invoice_discount":             types.Float64Type,
	"item":                         types.StringType,
	"item_name":                    types.StringType,
	"list_price":                   types.StringType,
	"list_price_unit":              types.StringType,
	"nick_name":                    types.StringType,
	"outstanding_amount":           types.Float64Type,
	"owner_id":                     types.StringType,
	"payment_amount":               types.Float64Type,
	"pip_code":                     types.StringType,
	"pretax_amount":                types.Float64Type,
	"pretax_gross_amount":          types.Float64Type,
	"product_code":                 types.StringType,
	"product_detail":               types.StringType,
	"product_name":                 types.StringType,
	"product_type":                 types.StringType,
	"region":                       types.StringType,
	"resource_group":               types.StringType,
	"service_period":               types.StringType,
	"service_period_unit":          types.StringType,
	"subscription_type":            types.StringType,
	"tag":                          types.StringType,
	"usage":                        types.StringType,
	"usage_unit":                   types.StringType,
	"zone":                         types.StringType,
}

var bssInstanceBillItemObjectType = types.ObjectType{AttrTypes: bssInstanceBillItemAttrTypes}

func (d *bssInstanceBillDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = bssInstanceBillTypeName
}

func (d *bssInstanceBillDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "This data source provides the instance bill of the current Alibaba Cloud account for a billing cycle, queried with the DescribeInstanceBill operation.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The ID of the data source, derived from the instance, billing item, product, business type and billing date of every returned record. The records are ordered by that identity, not by the order the service returned them.",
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
				Description: "The product code to limit the query to, such as `ecs`. When omitted the bill of every product is returned.",
			},
			"product_type": schema.StringAttribute{
				Optional:    true,
				Description: "The product type to limit the query to, such as `rds`.",
			},
			"subscription_type": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf("Subscription", "PayAsYouGo"),
				},
				Description: "The subscription type to limit the query to. Valid values: `Subscription` for prepaid, `PayAsYouGo` for postpaid.",
			},
			"instance_id": schema.StringAttribute{
				Optional:    true,
				Description: "The ID of the instance to limit the query to.",
			},
			"pip_code": schema.StringAttribute{
				Optional:    true,
				Description: "The product code of the expense center to limit the query to. It matches the product codes the expense center reports, which differ from the `product_code` values of some products.",
			},
			"is_billing_item": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to return the records by billing item instead of by instance. The billing-item members of every record (`billing_item`, `list_price`, `list_price_unit`, `usage`, `usage_unit` and `deducted_by_resource_package`) are present only when this is set to `true`. Defaults to `false`.",
			},
			"is_hide_zero_charge": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to hide the records whose original amount and payable amount are both zero. Defaults to `false`.",
			},
			"bill_owner_id": schema.Int64Attribute{
				Optional:    true,
				Description: "The UID of the resource owner account, which is the account that actually uses the resources. When omitted the bill of the whole account hierarchy is returned.",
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
				Description: "The total number of records the query matched, across every page the data source read.",
			},
			"items": schema.ListAttribute{
				Computed:    true,
				ElementType: bssInstanceBillItemObjectType,
				Description: "The bill records the query matched. See [`items`](#items) below.",
			},
		},
	}
}

func (d *bssInstanceBillDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	// A configuration that still carries unknown values cannot be turned into a
	// complete request: the filters below treat an unknown value as absent, so
	// the read would answer a wider question than the one asked.
	if !req.Config.Raw.IsFullyKnown() {
		if req.ClientCapabilities.DeferralAllowed {
			resp.Deferred = &datasource.Deferred{Reason: datasource.DeferredReasonDataSourceConfigUnknown}
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the configuration is not known yet", bssInstanceBillTypeName),
			"The configuration still contains unknown values, so the filters they define cannot be sent. Apply the configuration that defines them and read the data source again.",
		)
		return
	}

	var model bssInstanceBillModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	billingCycle := strings.TrimSpace(model.BillingCycle.ValueString())
	if billingCycle == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing billing cycle", bssInstanceBillTypeName),
			"billing_cycle is required and must be a billing cycle in yyyy-MM format, such as \"2026-11\".",
		)
		return
	}
	granularity := strings.TrimSpace(model.Granularity.ValueString())
	billingDate := strings.TrimSpace(model.BillingDate.ValueString())
	if granularity == "DAILY" && billingDate == "" {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: missing billing date", bssInstanceBillTypeName),
			"billing_date is required when granularity is \"DAILY\". Set it to a date in yyyy-MM-dd format whose month matches billing_cycle, or query with the default MONTHLY granularity.",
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
	if productCode := strings.TrimSpace(model.ProductCode.ValueString()); productCode != "" {
		request["ProductCode"] = productCode
	}
	if productType := strings.TrimSpace(model.ProductType.ValueString()); productType != "" {
		request["ProductType"] = productType
	}
	if subscriptionType := strings.TrimSpace(model.SubscriptionType.ValueString()); subscriptionType != "" {
		request["SubscriptionType"] = subscriptionType
	}
	if instanceId := strings.TrimSpace(model.InstanceId.ValueString()); instanceId != "" {
		request["InstanceID"] = instanceId
	}
	if pipCode := strings.TrimSpace(model.PipCode.ValueString()); pipCode != "" {
		request["PipCode"] = pipCode
	}
	if !model.IsBillingItem.IsNull() && !model.IsBillingItem.IsUnknown() {
		request["IsBillingItem"] = model.IsBillingItem.ValueBool()
	}
	if !model.IsHideZeroCharge.IsNull() && !model.IsHideZeroCharge.IsUnknown() {
		request["IsHideZeroCharge"] = model.IsHideZeroCharge.ValueBool()
	}
	if !model.BillOwnerId.IsNull() && !model.BillOwnerId.IsUnknown() {
		request["BillOwnerId"] = model.BillOwnerId.ValueInt64()
	}

	ctx, cancel := context.WithTimeout(ctx, bssInstanceBillReadBudget)
	defer cancel()

	data, objects, err := describeBssOpenApiInstanceBill(ctx, d.Meta(), bssInstanceBillTypeName, request)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: calling DescribeInstanceBill", bssInstanceBillTypeName),
			err.Error(),
		)
		return
	}
	// A response that reports records but carries none means the members the
	// data source decodes no longer match the service response; answering with
	// an empty bill would read as a bill of zero records instead.
	if count, ok := bssReportDefinitionInt64(data["TotalCount"]); ok && count > 0 && len(objects) == 0 {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the DescribeInstanceBill response reports %d records but carries none", bssInstanceBillTypeName, count),
			"The response members the data source decodes do not match the service response; report this to the provider maintainers.",
		)
		return
	}
	// A response that carries fewer records than it reports leaves the bill
	// silently short: the pages the service offered did not add up to the
	// announced total, so the mismatch is surfaced instead of passing a
	// partial bill off as the whole one.
	if count, ok := bssReportDefinitionInt64(data["TotalCount"]); ok && count > 0 && int64(len(objects)) < count {
		resp.Diagnostics.AddWarning(
			fmt.Sprintf("Reading %s: the DescribeInstanceBill response reports %d records but carries %d", bssInstanceBillTypeName, count, len(objects)),
			"The service returned fewer records than its announced total. The bill is incomplete; narrow the query (for example by product) or retry the read.",
		)
	}

	// Every record is identified by the dimensions the service bills instances
	// by, so the data source ID changes when the matched records change. The
	// records are sorted by that identity before the list is built: the
	// pagination order is not stable across reads, and both the list and its
	// hash would drift with it.
	records := bssBuildBillRecords(objects, bssInstanceBillIdentity)

	itemIds := make([]string, 0, len(records))
	elements := make([]attr.Value, 0, len(records))
	for _, record := range records {
		itemIds = append(itemIds, record.id)
		// The decoder reports failures by the record's position among the
		// records the pagination collected, not by its position after the
		// sort above.
		element, err := bssInstanceBillItem(record.object, record.position)
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Reading %s: decoding DescribeInstanceBill record", bssInstanceBillTypeName),
				err.Error(),
			)
			return
		}
		elements = append(elements, element)
	}

	// A cancelled or expired read must not return a partial result to state.
	if ctxErr := ctx.Err(); ctxErr != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Reading %s: the read was cancelled or ran out of time", bssInstanceBillTypeName),
			ctxErr.Error(),
		)
		return
	}

	model.Id = types.StringValue(helper.DataResourceIdHash(itemIds))
	model.AccountId = bssBillMemberString(data, "AccountID")
	model.AccountName = bssBillMemberString(data, "AccountName")
	if count, ok := bssReportDefinitionInt64(data["TotalCount"]); ok {
		model.TotalCount = types.Int64Value(count)
	} else {
		model.TotalCount = types.Int64Value(int64(len(objects)))
	}
	model.Items = types.ListValueMust(bssInstanceBillItemObjectType, elements)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// bssInstanceBillItem decodes one instance bill record.
func bssInstanceBillItem(object map[string]interface{}, index int) (types.Object, error) {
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
		"adjust_amount":                readFloat("AdjustAmount"),
		"after_discount_amount":        readFloat("AfterDiscountAmount"),
		"bill_account_id":              readString("BillAccountID"),
		"bill_account_name":            readString("BillAccountName"),
		"billing_date":                 readString("BillingDate"),
		"billing_item":                 readString("BillingItem"),
		"billing_item_code":            readString("BillingItemCode"),
		"billing_type":                 readString("BillingType"),
		"biz_type":                     readString("BizType"),
		"cash_amount":                  readFloat("CashAmount"),
		"commodity_code":               readString("CommodityCode"),
		"cost_unit":                    readString("CostUnit"),
		"currency":                     readString("Currency"),
		"deducted_by_cash_coupons":     readFloat("DeductedByCashCoupons"),
		"deducted_by_coupons":          readFloat("DeductedByCoupons"),
		"deducted_by_prepaid_card":     readFloat("DeductedByPrepaidCard"),
		"deducted_by_resource_package": readString("DeductedByResourcePackage"),
		"instance_config":              readString("InstanceConfig"),
		"instance_id":                  readString("InstanceID"),
		"instance_spec":                readString("InstanceSpec"),
		"internet_ip":                  readString("InternetIP"),
		"intranet_ip":                  readString("IntranetIP"),
		"invoice_discount":             readFloat("InvoiceDiscount"),
		"item":                         readString("Item"),
		"item_name":                    readString("ItemName"),
		"list_price":                   readString("ListPrice"),
		"list_price_unit":              readString("ListPriceUnit"),
		"nick_name":                    readString("NickName"),
		"outstanding_amount":           readFloat("OutstandingAmount"),
		"owner_id":                     readString("OwnerID"),
		"payment_amount":               readFloat("PaymentAmount"),
		"pip_code":                     readString("PipCode"),
		"pretax_amount":                readFloat("PretaxAmount"),
		"pretax_gross_amount":          readFloat("PretaxGrossAmount"),
		"product_code":                 readString("ProductCode"),
		"product_detail":               readString("ProductDetail"),
		"product_name":                 readString("ProductName"),
		"product_type":                 readString("ProductType"),
		"region":                       readString("Region"),
		"resource_group":               readString("ResourceGroup"),
		"service_period":               readString("ServicePeriod"),
		"service_period_unit":          readString("ServicePeriodUnit"),
		"subscription_type":            readString("SubscriptionType"),
		"tag":                          readString("Tag"),
		"usage":                        readString("Usage"),
		"usage_unit":                   readString("UsageUnit"),
		"zone":                         readString("Zone"),
	}
	if decodeErr != nil {
		return types.ObjectNull(bssInstanceBillItemAttrTypes), decodeErr
	}
	return types.ObjectValueMust(bssInstanceBillItemAttrTypes, attributes), nil
}

// bssInstanceBillIdentity reads the dimensions the service bills instances
// by: every record is identified by them.
func bssInstanceBillIdentity(object map[string]interface{}) string {
	return fmt.Sprintf("%s|%s|%s|%s|%s",
		bssAccountBillMember(object, "InstanceID"),
		bssAccountBillMember(object, "BillingItemCode"),
		bssAccountBillMember(object, "ProductCode"),
		bssAccountBillMember(object, "BizType"),
		bssAccountBillMember(object, "BillingDate"),
	)
}
