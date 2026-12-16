---
subcategory: "Bss Open Api"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_account_bill"
description: |-
  Provides the account bill of the current Alibaba Cloud account for a billing cycle.
---

# alicloud_bss_open_api_account_bill

This data source provides the account bill of the current Alibaba Cloud account for a billing cycle. The account bill records the consumption of every product the account was billed for, grouped by the dimensions the query asks for.

For information about Bss Open Api and how to use it, see [QueryAccountBill](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bss-2017-12-14-queryaccountbill).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The expense center settles the last 18 billing cycles; the current cycle is for reference only, because it is still being written to. The records of a settled cycle can lag behind the settlement by about a day.

-> **NOTE:** `QueryAccountBill` has been observed to ignore the `product_code` filter and return the bill of every product, so the data source verifies every returned record against `product_code` and keeps only the matching ones. The service returns the product code of a record only in a product-grouped query, so `product_code` requires `is_group_by_product = true`; the configuration is rejected otherwise.

## Example Usage

```terraform
data "alicloud_bss_open_api_account_bill" "default" {
  billing_cycle = "2026-11"
}

output "total_count" {
  value = data.alicloud_bss_open_api_account_bill.default.total_count
}

output "pretax_amount" {
  value = [for item in data.alicloud_bss_open_api_account_bill.default.items : item.pretax_amount]
}
```

```terraform
# The bill of one product of a settled cycle. The product filter requires
# the product grouping, because the service returns the product code of a
# record only then; the data source verifies every returned record against
# the product code and keeps only the matching ones.
data "alicloud_bss_open_api_account_bill" "ecs" {
  billing_cycle       = "2026-11"
  is_group_by_product = true
  product_code        = "ecs"
}

output "ecs_pretax_amount" {
  value = [for item in data.alicloud_bss_open_api_account_bill.ecs.items : item.pretax_amount]
}
```

## Argument Reference

The following arguments are supported:

* `billing_cycle` - (Required, String) The billing cycle to query, such as `2026-11`, in `yyyy-MM` format. Only the last 18 cycles are supported.
* `granularity` - (Optional, String) The granularity of the query. Valid values: `MONTHLY`, `DAILY`. Defaults to `MONTHLY`. `DAILY` requires `billing_date`.
* `billing_date` - (Optional, String) The billing date to query, in `yyyy-MM-dd` format. Required when `granularity` is `DAILY`, and the month of the date must match `billing_cycle`.
* `product_code` - (Optional, String) The product code to limit the query to, such as `ecs`. Requires `is_group_by_product = true`: the service returns the product code of a record only in a product-grouped query, so the data source can verify the returned records against the code only then, and the configuration is rejected otherwise. Every returned record is checked against the code and only the matching ones are exported, because the service has been observed to answer a filtered query with the bill of every product. A code no product can match is answered with an empty bill. When omitted the bill of every product is returned.
* `bill_owner_id` - (Optional, Int) The UID of the resource owner account, which is the account that actually uses the resources. When omitted the bill of the whole account hierarchy is returned.
* `is_group_by_product` - (Optional, Bool) Whether to group the records by product. When set to `true` the records carry `product_code`, `product_name` and `subscription_type`; the service omits these members otherwise. Must be `true` when `product_code` is set. Defaults to `false`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the billing date, expense-center product code, product, business type and billing account of every returned record. The records are ordered by that identity, not by the order the service returned them; records that share an identity are ordered by their content.
* `account_id` - (String) The ID of the account the bill belongs to. May be null when the response carries no account identity, such as the empty bill of a product filter that matches no product.
* `account_name` - (String) The name of the account the bill belongs to. May be null when the response carries no account identity, such as the empty bill of a product filter that matches no product.
* `total_count` - (Int) The total number of records the query matched, across every page the data source read. When `product_code` is set, the number of returned records that carry that product code.
* `items` - (List) The bill records the query matched. When `product_code` is set, only the returned records that carry that product code are exported, each verified against the code. The data source reads every page the service offers; a read whose records cannot be verified against `product_code` (a record without a product code, or a total larger than the collected records) fails instead of silently returning a partial or unverified bill, while an unfiltered read whose total exceeds its records carries a warning. See [`items`](#items) below.

---

### `items`

* `adjust_amount` - (Float) The amount adjusted by the service for the record, in the currency of the account.
* `bill_account_id` - (String) The ID of the billing account the record was settled with.
* `bill_account_name` - (String) The name of the billing account the record was settled with.
* `billing_date` - (String) The billing date of the record, in `yyyy-MM-dd` format.
* `biz_type` - (String) The business type of the record.
* `cash_amount` - (Float) The cash amount of the record.
* `cost_unit` - (String) The cost unit the record belongs to.
* `currency` - (String) The currency of the amounts of the record.
* `deducted_by_cash_coupons` - (Float) The amount settled by cash coupons.
* `deducted_by_coupons` - (Float) The amount settled by coupons.
* `deducted_by_prepaid_card` - (Float) The amount settled by prepaid cards.
* `invoice_discount` - (Float) The discount applied to the record.
* `outstanding_amount` - (Float) The amount still to be settled.
* `owner_id` - (String) The UID of the resource owner account.
* `owner_name` - (String) The name of the resource owner account.
* `payment_amount` - (Float) The amount paid for the record.
* `pip_code` - (String) The product code of the expense center, which differs from the `product_code` of some products.
* `pretax_amount` - (Float) The payable amount of the record, before the settlement channels are applied.
* `pretax_gross_amount` - (Float) The original amount of the record.
* `product_code` - (String) The product code of the record. Present only when `is_group_by_product` is `true`.
* `product_name` - (String) The product name of the record. Present only when `is_group_by_product` is `true`.
* `subscription_type` - (String) The subscription type of the record: `Subscription` for prepaid, `PayAsYouGo` for postpaid. Present only when `is_group_by_product` is `true`.
