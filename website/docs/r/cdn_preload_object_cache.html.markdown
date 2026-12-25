---
subcategory: "CDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_cdn_preload_object_cache"
description: |-
  Provides a CDN preload task resource.
---

# alicloud_cdn_preload_object_cache

Provides a CDN preload task resource. A preload task warms the origin content of one path onto the CDN nodes before users request it, so the first requests are served from the cache instead of the origin. Use it ahead of known traffic peaks or after publishing large files.

A preload task cannot be modified or canceled after submission: changing any argument of this resource replaces the task, and `terraform destroy` only removes the task from the Terraform state — the submitted preload keeps warming the CDN nodes until the content expires per the domain's caching rules.

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The account can submit up to 1000 URL preloads per day; the daily quota is shared with the console and the API. A preload with `l2_preload` enabled also warms the L2 CDN nodes and can take several minutes to finish, and the resource creation waits for the task to reach `Complete` (see the `timeouts` block).

-> **NOTE:** The CDN task APIs only keep about 3 days of task history. A `terraform plan` or `terraform apply` after a preload task fell out of that window no longer finds the task id, so the resource is treated as gone and (with the resource still in the configuration) a new preload task is submitted; a task whose preload already completed can be safely replaced this way, but a task that is still warming is resubmitted from scratch. The same window bounds `terraform import`: a task id older than the window cannot be imported. The exception is an id that still answers preload task rows for *other* object paths — a same-second sibling task sharing the task id: the read then fails with an explicit error naming the id and path instead of removing the resource, because such an id is live and not the tracked task.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cdn_preload_object_cache" "default" {
  object_path = "https://example.com/example/file01.file"
}
```

### Preload onto the L2 CDN nodes too

```terraform
resource "alicloud_cdn_preload_object_cache" "default" {
  object_path = "https://example.com/example/file01.file"
  l2_preload  = true
}
```

## Argument Reference

The following arguments are supported:

* `object_path` - (Required, ForceNew, String) The path of the origin content to preload onto the CDN nodes. The value is a file URL (for example `http://example.com/example/file01.file`); exactly one URL is preloaded per resource — the newline-separated batch form the API accepts is rejected at plan time, so submit one resource per path (use `count` or `for_each` for multiple paths). Up to 1000 URL entries can be submitted per day per account. A value submitted without a URL scheme is accepted and echoed by the API with an `http://` prefix; the provider matches the task row modulo that prefix, keeps the configured value in the state after create and refresh, and also treats the scheme-less configuration and the echoed state as the same value at plan time, so the echo never plans a replacement — not after create, not after `terraform import` (see Import).
* `area` - (Optional, ForceNew, String) The region whose CDN nodes the content is preloaded onto. Valid values: `domestic` (only the Chinese mainland) and `overseas` (worldwide except the Chinese mainland). Omitted, the content is preloaded onto the nodes of the CDN acceleration region configured for the domain.
* `l2_preload` - (Optional, ForceNew, Bool) Whether to also preload the content onto the L2 CDN nodes. Omitted (`null`), only the L1 CDN nodes are preloaded, which is the same behavior as `l2_preload = false`: the task APIs never answer this argument, so the provider cannot tell an omitted flag from an explicit `false`, and both values stay as written in the state. Only `l2_preload = true` changes the submission.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in Terraform of the preload task. It is the task id returned by the preload API.
* `status` - The status of the preload task. Valid values: `Complete`, `Refreshing` (executing), `Timeout` (not executed in time), `Canceled` and `Failed`. The resource creation waits for `Complete`.
* `process` - The progress of the preload task, in percent (for example `100%`).
* `creation_time` - The creation time of the preload task.

## Timeouts

The `timeouts` block allows you to specify timeouts for certain actions:

* `create` - (Defaults to 60 mins) Used when submitting the preload task and waiting for it to complete. A freshly created CDN domain can still answer the preload submission with `InvalidDomain.Offline` for minutes — the domain config service reports a domain online before the CDN task subsystem accepts it — so the submission retries that answer for up to about 10 minutes inside the create timeout, then fails with the business code; no preload task is created while the domain answers offline, so a failed submission spends no quota.

## Import

CDN preload task can be imported using the id, e.g.

```shell
terraform import alicloud_cdn_preload_object_cache.example <task_id>
```

Only a preload task id can be imported: the import fails when the id belongs to a refresh task (`alicloud_cdn_refresh_object_cache`), when no task with the id exists in the about-3-days task history, or when the id answers more than one preload row — tasks of several object paths, or duplicate rows of one path (a same-second resubmission shares the task id) — and the target cannot be told apart. Such an id cannot be imported, so submit the task again with this resource.

The task APIs do not answer the `area` and `l2_preload` arguments, so an imported task carries them as null. A configuration that leaves them unset also plans null, so the import does not plan a replacement by itself: the next plan only changes when the configuration actually changes. Setting either argument plans a replacement, because a preload task cannot be updated after submission — wrap the change in `lifecycle { ignore_changes = [area, l2_preload] }` to adopt an existing task while keeping the arguments in the configuration.

A task that was submitted without a URL scheme is imported with the server-echoed path, so the state carries the `http://`-prefixed form while the configuration keeps the scheme-less value. The provider treats the two forms as the same `object_path` at plan time, so adopting such a task needs no `ignore_changes` on `object_path`: the echo alone never plans a replacement, and an intentional change of the path — or a scheme the state never had — still plans the replacement a preload task requires, because it must be submitted as a new task.
