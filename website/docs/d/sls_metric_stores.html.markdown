---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_metric_stores"
description: |-
  Provides a list of SLS MetricStores to the user.
---

# alicloud_sls_metric_stores

This data source provides the SLS MetricStores of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.291.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_sls_metric_stores" "default" {
  project_name = "your-project-name"
  name_regex   = ".*"
}

output "first_metric_store_name" {
  value = data.alicloud_sls_metric_stores.default.names.0
}
```

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, String) The name of the SLS project.
* `ids` - (Optional, Computed, List) A list of MetricStore names to filter results.
* `name_regex` - (Optional, String) A regex string to apply to the MetricStore name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform apply`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of MetricStore names.
* `metric_stores` - A list of MetricStores.

---

### `metric_stores`

The metric_stores supports the following attributes:

* `id` - (String) The ID of the MetricStore. The value is formatted as `<project_name>:<metric_store_name>`.
* `metric_store_name` - (String) The name of the MetricStore.
* `ttl` - (Int) The data retention period in days.
* `shard_count` - (Int) The number of shards.
* `auto_split` - (Bool) Whether automatic shard splitting is enabled.
* `max_split_shard_count` - (Int) The maximum number of shards to split.
* `append_meta` - (Bool) Whether to record the IP address of the requester.
* `hot_ttl` - (Int) The data retention period in the hot storage tier, in days.
* `mode` - (String) The type of the MetricStore.
* `create_time` - (Int) The time when the MetricStore was created.
* `last_modify_time` - (Int) The time when the MetricStore was last modified.
