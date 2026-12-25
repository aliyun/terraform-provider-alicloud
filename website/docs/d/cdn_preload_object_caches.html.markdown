---
subcategory: "CDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_cdn_preload_object_caches"
description: |-
  This data source provides a list of CDN preload tasks.
---

# alicloud_cdn_preload_object_caches

This data source provides a list of CDN preload tasks of the current Alibaba Cloud account, submitted through the `alicloud_cdn_preload_object_cache` resource, the console or the API. The list is bounded by the server-side task history window.

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The data source walks the task list in pages of 50 and stops after at most 100 pages, so a read that matches more than 5000 tasks fails with an error instead of silently returning a truncated list. Narrow the result with `object_path` or the `start_time`/`end_time` window (the server only keeps about 3 days of task history) and read again.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cdn_preload_object_cache" "default" {
  object_path = "https://example.com/example/file01.file"
}

data "alicloud_cdn_preload_object_caches" "default" {
  object_path = alicloud_cdn_preload_object_cache.default.object_path
}

output "task_ids" {
  value = data.alicloud_cdn_preload_object_caches.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `object_path` - (Optional, String) A filter on the path of the preloaded content. Only tasks whose object path matches are returned. The value must be known when the data source is read: a filter still unknown at read time (it typically references an attribute this same apply has not resolved yet) fails the read instead of being dropped, so make the dependency explicit.
* `status` - (Optional, String) A filter on the status of the preload task. Valid values: `Complete`, `Refreshing` (executing) and `Failed`. `Timeout` and `Canceled` are terminal statuses a task row can report, but DescribeRefreshTasks rejects them as filter values, so they are not accepted here.
* `start_time` - (Optional, String) A filter on the task creation time. The value is a UTC timestamp in the ISO 8601 format `yyyy-MM-ddTHH:mm:ssZ` (for example `2017-12-21T08:00:00Z`); only tasks created at or after it are returned. It must be set together with `end_time`, and the window must stay inside the last 3 days of task history the server keeps.
* `end_time` - (Optional, String) A filter on the task creation time. The value is a UTC timestamp in the ISO 8601 format `yyyy-MM-ddTHH:mm:ssZ` and must be later than `start_time`; only tasks created at or before it are returned. It must be set together with `start_time`.
* `output_file` - (Optional, String) File name where to save the data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source. It is the hash of the preload task ids in the list.
* `ids` - A list of preload task ids.
* `tasks` - A list of preload tasks. Each element contains the following attributes:
  - `task_id` - The id of the preload task.
  - `object_path` - The path of the preloaded content.
  - `status` - The status of the preload task.
  - `process` - The progress of the preload task, in percent (for example `100%`).
  - `creation_time` - The creation time of the preload task.
  - `description` - The description of the preload task.
