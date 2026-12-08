---
subcategory: "Enterprise Mobile Application Studio (MHUB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_mhub_products"
sidebar_current: "docs-alicloud-datasource-mhub-products"
description: |-
  Provides a list of Mhub Products to the user.
---

# alicloud_mhub_products

This data source provides the Mhub Products of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.138.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "example_value"
}

resource "alicloud_mhub_product" "default" {
  product_name = var.name
}
data "alicloud_mhub_products" "ids" {}
output "mhub_product_id_1" {
  value = data.alicloud_mhub_products.ids.products.0.id
}

data "alicloud_mhub_products" "nameRegex" {
  name_regex = "^my-Product"
}
output "mhub_product_id_2" {
  value = data.alicloud_mhub_products.nameRegex.products.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Product IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Product name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Product names.
* `products` - A list of Mhub Products.

---

### `products`

The products supports the following attributes:

* `id` - (String) The ID of the Product.
* `product_id` - (String) The ID of the Product.
* `product_name` - (String) The name of the Product.
