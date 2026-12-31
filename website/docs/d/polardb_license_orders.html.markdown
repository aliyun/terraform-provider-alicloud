---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_license_orders"
description: |-
  Provides a list of PolarDB license orders.
---

# alicloud_polardb_license_orders

Provides a list of PolarDB license orders.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The service currently returns an empty list for a query without any filter even when license orders exist, so set `aliyun_order_id` to read a specific order.

## Example Usage

```terraform
resource "alicloud_polardb_license_order" "default" {
  engine = "PG"
}

data "alicloud_polardb_license_orders" "default" {
  aliyun_order_id = alicloud_polardb_license_order.default.id
}
```

## Argument Reference

The following arguments are supported:

* `aliyun_order_id` - (Optional, String) The Aliyun order ID to filter by. Because the service returns an empty list for an unfiltered query, set this filter to list a specific order.
* `purchase_channel` - (Optional, String) The purchase channel to filter by. Valid values: `aliyun_market`, `aliyun_public`.
* `package_type` - (Optional, String) The license package type to filter by. Valid values: `single_node_subscribe`, `single_node_long_term`, `primary_backup_subscribe`, `primary_backup_long_term`, `pre_generation_long_term`.
* `virtual_order` - (Optional, Bool) Whether to query only virtual orders. Set `true` to return only virtual orders, set `false` to exclude virtual orders, or leave it unset to return every order.
* `page_number` - (Optional, Int) The number of the page the read starts from. Valid values: `1` to `2147483647`, because the service `PageNumber` is an int32. The data source reads from this page to the end of the result. Defaults to `1`.
* `page_size` - (Optional, Int) The number of entries per page. Valid values: `1` to `100`. Defaults to `30`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the matched order IDs.
* `ids` - (List) A list of the Aliyun order IDs of the matched orders, sorted in ascending order.
* `total_record_count` - (Int) The total number of records the service reports for the filters, independent of the pages this read returns.
* `orders` - (List) A list of license orders that match the filters. See [`orders`](#orders) below.

---

### `orders`

The orders supports the following attributes:

* `aliyun_order_id` - (String) The Aliyun order ID.
* `virtual_order_id` - (String) The virtual order ID.
* `engine` - (String) The database engine of the order.
* `package_type` - (String) The type of the license package. Valid values: `single_node_subscribe`, `single_node_long_term`, `primary_backup_subscribe`, `primary_backup_long_term`, `pre_generation_long_term`.
* `package_validity` - (String) The validity period of the license package, usually `1 year` or `30 years`.
* `purchase_channel` - (String) The channel through which the order was purchased. Valid values: `aliyun_market`, `aliyun_public`.
* `activated_code_count` - (Int) The number of activation codes generated under the order.
* `activation_code_quota` - (Int) The quota of activation codes that can be applied for under the order.
* `allow_empty_system_identifier` - (Bool) Whether the order allows generating activation codes without a System Identifier.
* `is_virtual_order` - (Bool) Whether the order is a virtual order. Virtual orders allow activation codes to be pre-generated.
* `is_virtual_order_frozen` - (Bool) Whether the virtual order is frozen. A frozen virtual order cannot generate more activation codes.
* `gmt_created` - (String) The time when the order was created.
* `gmt_modified` - (String) The time when the order was last modified.
