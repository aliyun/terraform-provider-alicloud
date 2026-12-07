---
subcategory: "Market Place"
layout: "alicloud"
page_title: "Alicloud: alicloud_market_products"
sidebar_current: "docs-alicloud-datasource-market-products"
description: |-
    Provides a list of Market product items.
---

# alicloud_market_products

This data source provides the Market product items of Alibaba Cloud.

-> **NOTE:** Available since v1.64.0+.

## Example Usage

```terraform
data "alicloud_market_products" "default" {
  sort         = "created_on-desc"
  category_id  = "53690006"
  product_type = "SERVICE"
}

output "first_product_code" {
  value = "${data.alicloud_market_products.default.product_items.0.code}"
}

output "product_codes" {
  value = "${data.alicloud_market_products.default.ids}"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String, Available 1.66.0+) A regex string to apply to the product name.
* `ids` - (Optional, Computed, List, Available 1.66.0+) A list of product code.
* `sort` - (Optional, String) This field determines how to sort the filtered results, Valid values: `user_count-desc`, `created_on-desc`, `price-desc` and `score-desc`.
* `category_id` - (Optional, String) The Category ID of products.
* `product_type` - (Optional, String) The type of products, Valid values: `APP`, `SERVICE`, `MIRROR`, `DOWNLOAD` and `API_SERVICE`.
* `search_term` - (Optional, String, Available 1.69.0+) Search term in this query.
* `supplier_id` - (Optional, String, Available 1.71.1+) The supplier id of the product.
* `supplier_name_keyword` - (Optional, String, Available 1.71.1+) The supplier name keyword of the product.
* `suggested_price` - (Optional, Float, Available 1.71.1+) The suggested price of the product.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of product codes.
* `products` - A list of products.

---

### `products`

The products supports the following attributes:

* `code` - (String) The code of the product.
* `name` - (String) The name of the product.
* `category_id` - (Int) The category id of the product.
* `supplier_id` - (Int) The supplier id of the product.
* `supplier_name` - (String) The supplier name of the product.
* `short_description` - (String) The short description of the product.
* `tags` - (String) The tags of the product.
* `suggested_price` - (String) The suggested price of the product.
* `target_url` - (String) The detail page URL of the product.
* `image_url` - (String) The image URL of the product.
* `score` - (String) The rating information of the product.
* `operation_system` - (String) The operation system of the product.
* `warranty_date` - (String) The warranty date of the product.
* `delivery_date` - (String) The delivery date of the product.
* `delivery_way` - (String) The delivery way of the product.
