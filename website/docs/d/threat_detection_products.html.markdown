---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_products"
description: |-
  Provides a list of Threat Detection Products owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_products

This data source provides the Threat Detection (CTDR) ingestion products available to the current account.

-> **NOTE:** The data management center region is derived from the provider region: mainland China regions and `cn-hongkong` use `cn-hangzhou`; overseas regions use `ap-southeast-1`.

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
variable "name" {
  default = "my_custom_product"
}

resource "alicloud_threat_detection_product" "default" {
  product_name = var.name
  vendor_name  = "my_vendor"
}

data "alicloud_threat_detection_products" "default" {
  product_ids = [alicloud_threat_detection_product.default.product_id]
}

output "alicloud_threat_detection_product_example_id" {
  value = data.alicloud_threat_detection_products.default.products.0.product_id
}
```

## Argument Reference

The following arguments are supported:

* `product_ids` - (Optional, List) A list of product IDs to filter by. When omitted, all products are considered. An explicitly empty list returns no products.
* `product_name` - (Optional, String) A product name substring to filter by. It matches the product name or the product alias.
* `product_type` - (Optional, String) The product type to filter by. Valid values: `custom` and `preset`.
* `vendor_id` - (Optional, String) The vendor ID to filter by.
* `lang` - (Optional, Computed, String) The language of the API response messages. Valid values: `zh` and `en`. Defaults to `zh`. It is sent as `Lang`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the matched product IDs.
* `ids` - (List) The IDs of the products that match the filters.
* `products` - (List) A list of ingestion products that match the configured filters. See [`products`](#products) below.

---

### `products`

The products supports the following attributes:

* `product_id` - (String) The ID of the ingestion product.
* `product_name` - (String) The name of the ingestion product.
* `product_alias` - (String) The alias of the product.
* `product_type` - (String) The type of the product. Valid values: `custom` and `preset`.
* `vendor_id` - (String) The ID of the vendor that owns the product.
* `vendor_name` - (String) The name of the vendor that owns the product.
* `create_time` - (Int) The time the product was created, represented as a Unix timestamp in milliseconds.
* `update_time` - (Int) The time the product was last updated, represented as a Unix timestamp in milliseconds.
* `active_time` - (Int) The time the product last became active, represented as a Unix timestamp in milliseconds.
* `total_data_ingestion_count` - (Int) The total number of data ingestion configurations that use the product.
* `enabled_data_ingestion_count` - (Int) The number of enabled data ingestion configurations that use the product.
* `abnormal_data_ingestion_count` - (Int) The number of abnormal data ingestion configurations that use the product.
* `allow_add_data_ingestion` - (Bool) Whether data ingestion configurations can be added for the product.
