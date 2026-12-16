---
subcategory: "Bss Open Api"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_instance_bill"
description: |-
  Provides the instance bill of the current Alibaba Cloud account for a billing cycle.
---

# alicloud_bss_open_api_instance_bill

This data source provides the instance bill of the current Alibaba Cloud account for a billing cycle. The instance bill records the consumption of every billed instance, with the instance identity and configuration the service attributed the usage to.

For information about Bss Open Api and how to use it, see [DescribeInstanceBill](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bss-2017-12-14-describeinstancebill).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The expense center settles the last 18 billing cycles; the current cycle is for reference only, because it is still being written to. The instance members of a record (configuration, specification, nickname, IP addresses, zone) can lag behind the amounts by about a day.

## Example Usage

```terraform
data "alicloud_bss_open_api_instance_bill" "default" {
  billing_cycle = "2026-11"
}

output "instance_bills" {
  value = [for item in data.alicloud_bss_open_api_instance_bill.default.items : {
    instance_id   = item.instance_id
    billing_item  = item.billing_item_code
    pretax_amount = item.pretax_amount
  }]
}
```

The example returns a list instead of a map keyed by `instance_id`, because one instance can carry several billing items, and a map comprehension would fail with "Duplicate object key" when it does.

## Argument Reference

The following arguments are supported:

* `billing_cycle` - (Required, String) The billing cycle to query, such as `2026-11`, in `yyyy-MM` format. Only the last 18 cycles are supported.
* `granularity` - (Optional, String) The granularity of the query. Valid values: `MONTHLY`, `DAILY`. Defaults to `MONTHLY`. `DAILY` requires `billing_date`.
* `billing_date` - (Optional, String) The billing date to query, in `yyyy-MM-dd` format. Required when `granularity` is `DAILY`, and the month of the date must match `billing_cycle`.
* `product_code` - (Optional, String) The product code to limit the query to, such as `ecs`. When omitted the bill of every product is returned. A `product_code` that no product can match makes the query return an empty bill: `items` is empty and `total_count` is `0`.
* `product_type` - (Optional, String) The product type to limit the query to, such as `rds`.
* `subscription_type` - (Optional, String) The subscription type to limit the query to. Valid values: `Subscription` for prepaid, `PayAsYouGo` for postpaid.
* `instance_id` - (Optional, String) The ID of the instance to limit the query to.
* `pip_code` - (Optional, String) The product code of the expense center to limit the query to. It matches the product codes the expense center reports, which differ from the `product_code` values of some products.
* `is_billing_item` - (Optional, Bool) Whether to return the records by billing item instead of by instance. The billing-item members of every record (`billing_item`, `list_price`, `list_price_unit`, `usage`, `usage_unit` and `deducted_by_resource_package`) are present only when this is set to `true`. Defaults to `false`.
* `is_hide_zero_charge` - (Optional, Bool) Whether to hide the records whose original amount and payable amount are both zero. Defaults to `false`.
* `bill_owner_id` - (Optional, Int) The UID of the resource owner account, which is the account that actually uses the resources. When omitted the bill of the whole account hierarchy is returned.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the instance, billing item, product, business type and billing date of every returned record. The records are ordered by that identity, not by the order the service returned them; records that share an identity are ordered by their content.
* `account_id` - (String) The ID of the account the bill belongs to. May be null when the response carries no account identity, such as the empty bill of a product filter that matches no product.
* `account_name` - (String) The name of the account the bill belongs to. May be null when the response carries no account identity, such as the empty bill of a product filter that matches no product.
* `total_count` - (Int) The total number of records the query matched, across every page the data source read.
* `items` - (List) The bill records the query matched. The data source follows the token pagination until the service reports completion; when the service reports a total larger than the number of records it returned, the read carries a warning instead of silently returning a partial bill. See [`items`](#items) below.

---

### `items`

* `adjust_amount` - (Float) The amount adjusted by the service for the record, in the currency of the account.
* `after_discount_amount` - (Float) The amount of the record after the discount was applied.
* `bill_account_id` - (String) The ID of the billing account the record was settled with.
* `bill_account_name` - (String) The name of the billing account the record was settled with.
* `billing_date` - (String) The billing date of the record, in `yyyy-MM-dd` format.
* `billing_item` - (String) The billing item of the record, such as `bandwidth` or `computingCapacity`. Present only when `is_billing_item` is `true`.
* `billing_item_code` - (String) The code of the billing item.
* `billing_type` - (String) The billing type of the record.
* `biz_type` - (String) The business type of the record.
* `cash_amount` - (Float) The cash amount of the record.
* `commodity_code` - (String) The commodity code of the record.
* `cost_unit` - (String) The cost unit the record belongs to.
* `currency` - (String) The currency of the amounts of the record.
* `deducted_by_cash_coupons` - (Float) The amount settled by cash coupons.
* `deducted_by_coupons` - (Float) The amount settled by coupons.
* `deducted_by_prepaid_card` - (Float) The amount settled by prepaid cards.
* `deducted_by_resource_package` - (String) The resource packages that settled the usage of the record. Present only when `is_billing_item` is `true`.
* `instance_config` - (String) The configuration of the instance, as the service recorded it at billing time.
* `instance_id` - (String) The ID of the instance the usage was attributed to.
* `instance_spec` - (String) The specification of the instance.
* `internet_ip` - (String) The public IP address of the instance.
* `intranet_ip` - (String) The internal IP address of the instance.
* `invoice_discount` - (Float) The discount applied to the record.
* `item` - (String) The billing item name of the record.
* `item_name` - (String) The display name of the billing item.
* `list_price` - (String) The list price of the billing item. Present only when `is_billing_item` is `true`.
* `list_price_unit` - (String) The unit of the list price. Present only when `is_billing_item` is `true`.
* `nick_name` - (String) The display name of the instance.
* `outstanding_amount` - (Float) The amount still to be settled.
* `owner_id` - (String) The UID of the resource owner account.
* `payment_amount` - (Float) The amount paid for the record.
* `pip_code` - (String) The product code of the expense center, which differs from the `product_code` of some products.
* `pretax_amount` - (Float) The payable amount of the record, before the settlement channels are applied.
* `pretax_gross_amount` - (Float) The original amount of the record.
* `product_code` - (String) The product code of the record.
* `product_detail` - (String) The product detail of the record.
* `product_name` - (String) The product name of the record.
* `product_type` - (String) The product type of the record.
* `region` - (String) The region the usage was attributed to.
* `resource_group` - (String) The resource group the instance belongs to.
* `service_period` - (String) The service period of the usage.
* `service_period_unit` - (String) The unit of the service period.
* `subscription_type` - (String) The subscription type of the record: `Subscription` for prepaid, `PayAsYouGo` for postpaid.
* `tag` - (String) The tags of the instance.
* `usage` - (String) The usage of the billing item. Present only when `is_billing_item` is `true`.
* `usage_unit` - (String) The unit of the usage. Present only when `is_billing_item` is `true`.
* `zone` - (String) The zone the usage was attributed to.
