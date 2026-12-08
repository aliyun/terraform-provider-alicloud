---
subcategory: "Bss Open Api"
layout: "alicloud"
page_title: "Alicloud: alicloud_bss_open_api_products"
sidebar_current: "docs-alicloud-datasource-bss-openapi-products"
description: |-
  Provides a list of Bss Open Api Product owned by an Alibaba Cloud account.
---

# alicloud_bss_open_api_products

This data source provides Bss Open Api Product available to the user.[What is Product](https://www.alibabacloud.com/help/en/boa/latest/api-bssopenapi-2017-12-14-queryproductlist)

-> **NOTE:** Available since v1.195.0.

## Example Usage

```terraform
data "alicloud_bss_open_api_products" "default" {
  name_regex = "内容分发网络CDN"
}

output "alicloud_bss_open_api_product_example_id" {
  value = data.alicloud_bss_open_api_products.default.products.0.product_code
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of product IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Product name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of name of Products.
* `products` - A list of Product Entries.

---

### `products`

The products supports the following attributes:

* `id` - (String) The ID of the product. The value is formulated as `<product_code>:<product_type>:<subscription_type>`.
* `product_code` - (String) Product code.
* `product_name` - (String) Product name.
* `product_type` - (String) Type of product.
* `subscription_type` - (String) Subscription type. Value:
  * Subscription: Prepaid.
  * PayAsYouGo: postpaid.
