---
subcategory: "Service Catalog"
layout: "alicloud"
page_title: "Alicloud: alicloud_service_catalog_launch_options"
sidebar_current: "docs-alicloud-datasource-service-catalog-launch-options"
description: |-
  Provides a list of Service Catalog Launch Option owned by an Alibaba Cloud account.
---

# alicloud_service_catalog_launch_options

This data source provides Service Catalog Launch Option available to the user. [What is Launch Option](https://www.alibabacloud.com/help/en/service-catalog/developer-reference/api-servicecatalog-2021-09-01-listlaunchoptions).

-> **NOTE:** Available since v1.196.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_service_catalog_end_user_products" "default" {
  name_regex = "ram模板创建"
}

data "alicloud_service_catalog_launch_options" "default" {
  product_id = "data.alicloud_service_catalog_end_user_products.default.end_user_products.0.id"
}

output "alicloud_service_catalog_launch_option_example_id" {
  value = data.alicloud_service_catalog_launch_options.default.launch_options.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Launch Option IDs.
* `name_regex` - (Optional, String) A regex string to filter results by portfolio name.
* `product_id` - (Required, String) Product ID.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `launch_options` - (Available since v1.197.0) A list of Launch Option Entries.
* `options` - (Deprecated since v1.197.0) A list of Launch Option Entries.

---

### `launch_options`

The launch_options supports the following attributes:

* `id` - (String) ID of Service Catalog Launch Option.
* `constraint_summaries` - List of constraints.
* `portfolio_id` - (String) Product mix ID.
* `portfolio_name` - (String) Product portfolio name.

---

### `launch_options-constraint_summaries`

The constraint_summaries supports the following attributes:

* `constraint_type` - (String) Constraint type.The value is Launch, which indicates that the constraint is started.
* `description` - (String) Constraint description.

---

### `options`

The options supports the following attributes:

* `id` - (String) ID of Service Catalog Launch Option.
* `constraint_summaries` - List of constraints.
* `portfolio_id` - (String) Product mix ID.
* `portfolio_name` - (String) Product portfolio name.

---

### `options-constraint_summaries`

The constraint_summaries supports the following attributes:

* `constraint_type` - (String) Constraint type.The value is Launch, which indicates that the constraint is started.
* `description` - (String) Constraint description.
