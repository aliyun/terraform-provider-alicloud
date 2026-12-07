---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_stores"
sidebar_current: "docs-alicloud-datasource-log-stores"
description: |-
  Provides a list of log stores to the user.
---

# alicloud_log_stores

This data source provides the Log Stores of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.126.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_log_stores" "example" {
  project = "the_project_name"
  ids     = ["the_store_name"]
}

output "first_log_store_id" {
  value = data.alicloud_log_stores.example.stores.0.id
}
```

## Argument Reference

The following arguments are supported:

* `project` - (Required, String) The name of the log project.
* `ids` - (Optional, Computed, List) A list of store IDs.
* `name_regex` - (Optional, String) A regex string to filter results by store name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of store names.
* `stores` - A list of Log Stores.

---

### `stores`

The stores supports the following attributes:

* `id` - (String) The ID of the store.
* `store_name` - (String) The name of the store.
