---
subcategory: "Service Catalog"
layout: "alicloud"
page_title: "Alicloud: alicloud_service_catalog_product_versions"
sidebar_current: "docs-alicloud-datasource-service_catalog-product-versions"
description: |-
  Provides a list of Service Catalog Product Version owned by an Alibaba Cloud account.
---

# alicloud_service_catalog_product_versions

This data source provides Service Catalog Product Version available to the user.[What is Product Version](https://www.alibabacloud.com/help/en/service-catalog/developer-reference/api-servicecatalog-2021-09-01-listproductversions)

-> **NOTE:** Available since v1.196.0+

## Example Usage

```terraform
data "alicloud_service_catalog_product_versions" "default" {
  name_regex = "1.0.0"
  product_id = "prod-bp125x4k29wb7q"
}

output "alicloud_service_catalog_product_version_example_id" {
  value = data.alicloud_service_catalog_product_versions.default.product_versions.0.id
}
```

## Argument Reference

The following arguments are supported:

* `product_id` - (Required, String) Product ID
* `ids` - (Optional, Computed, List) A list of Product Version IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Product Version IDs.
* `names` - (List) A list of name of Product Versions.
* `product_versions` - A list of Product Version Entries.
* `versions` - (Deprecated since v1.197.0) A list of Product Version Entries.

---

### `product_versions`

The product_versions supports the following attributes:

* `id` - (String) ID of product version.
* `active` - (Bool) Whether the version is activated
* `create_time` - (String) The creation time of the resource
* `description` - (String) Version description
* `guidance` - (String) Administrator guidance
* `product_id` - (String) Product ID.
* `product_version_id` - (String) The first ID of the resource
* `product_version_name` - (String) The name of the resource
* `template_type` - (String) Template Type
* `template_url` - (String) Template URL

---

### `versions`

The versions supports the following attributes:

* `id` - (String) ID of product version.
* `active` - (Bool) Whether the version is activated
* `create_time` - (String) The creation time of the resource
* `description` - (String) Version description
* `guidance` - (String) Administrator guidance
* `product_id` - (String) Product ID.
* `product_version_id` - (String) The first ID of the resource
* `product_version_name` - (String) The name of the resource
* `template_type` - (String) Template Type
* `template_url` - (String) Template URL
