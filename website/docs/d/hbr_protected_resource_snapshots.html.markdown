---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_protected_resource_snapshots"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) backup snapshots of a protected resource to the user.
---

# alicloud_hbr_protected_resource_snapshots

This data source provides the backup snapshots of an HBR protected resource.

-> **NOTE:** Available since v2.7.0.

## Example Usage

Basic Usage

```terraform
variable "protected_resource_id" {
  type        = string
  description = "The ID of the protected resource, obtained from alicloud_hbr_protected_resources."
}

data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = var.protected_resource_id
}
```

The `protected_resource_id` can be obtained from the `alicloud_hbr_protected_resources` data source.

Filter by Snapshot IDs

```terraform
variable "protected_resource_id" {
  type        = string
  description = "The ID of the protected resource, obtained from alicloud_hbr_protected_resources."
}

variable "snapshot_ids" {
  type        = list(string)
  description = "The snapshot IDs to query."
}

data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = var.protected_resource_id
  ids                   = var.snapshot_ids
}
```

## Argument Reference

The following arguments are supported:

* `source_type` - (Required, String) The backup source type. It must match the source type of the protected resource. Valid values: `ECS_FILE`, `COMMON_FILE_SYSTEM`, `COMMON_NAS`, `File`, `NAS`, `OSS`, `CPFS`.
* `protected_resource_id` - (Required, String) The ID of the protected resource whose snapshots are queried, for example `pr-*`. It can be obtained from the `alicloud_hbr_protected_resources` data source.
* `vault_id` - (Optional, String) The ID of the backup vault used to filter the snapshots.
* `ids` - (Optional, Computed, List) A list of snapshot IDs to filter the results. When omitted, every matching snapshot is returned and this attribute lists the matched IDs. An explicitly empty list matches no snapshot.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the filters.
* `snapshots` - (List) A list of backup snapshots that match the configured filters. See [snapshots](#snapshots) below.

---

### `snapshots`

The snapshots supports the following attributes:

* `snapshot_id` - (String) The ID of the backup snapshot.
* `snapshot_hash` - (String) The hash value of the backup snapshot.
* `vault_id` - (String) The ID of the backup vault that stores the backup data.
* `source_type` - (String) The backup source type.
* `status` - (String) The status of the backup snapshot. Valid values: `COMPLETE` (completed), `ARCHIVING` (being archived), `PARTIAL_COMPLETE` (partially completed).
* `backup_type` - (String) The backup type, for example `COMPLETE`.
* `create_time` - (Int) The creation time of the backup snapshot, in seconds.
* `complete_time` - (Int) The completion time of the backup snapshot, in seconds.
* `expire_time` - (Int) The expiration time of the backup snapshot, in seconds.
* `retention` - (Int) The retention period of the backup snapshot, in days.
* `path` - (String) The backup path.
* `paths` - (List) The list of backup paths.
* `include` - (String) The backup paths included in the backup job.
* `exclude` - (String) The backup paths excluded from the backup job.
* `client_id` - (String) The ID of the backup client or the data source.
* `instance_id` - (String) The ID of the backup data source instance.
* `instance_name` - (String) The name of the Tablestore instance.
* `table_name` - (String) The name of the Tablestore table.
* `plan_id` - (String) The ID of the backup plan.
* `job_id` - (String) The ID of the backup job.
* `actual_bytes` - (Int) The amount of data written, in bytes.
* `actual_items` - (Int) The number of actual items.
* `bytes_total` - (Int) The total amount of data to be backed up, in bytes.
* `bytes_done` - (Int) The amount of data backed up, in bytes.
* `items_total` - (Int) The total number of items to be backed up.
* `items_done` - (Int) The number of items backed up.
* `protected_data_size` - (Int) The size of the protected source data, in bytes.
* `storage_class` - (String) The storage class of the backup snapshot. Valid values: `STANDARD` (standard storage), `ARCHIVE` (archive storage).

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `5m`. The configured budget covers the entire read operation, including retries and every `ListSnapshots` page. Each page uses only the remaining budget rather than restarting it.
