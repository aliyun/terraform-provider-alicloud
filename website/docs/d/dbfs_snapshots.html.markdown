---
subcategory: "Database File System (DBFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dbfs_snapshots"
sidebar_current: "docs-alicloud-datasource-dbfs-snapshots"
description: |-
  Provides a list of Dbfs Snapshots to the user.
---

# alicloud_dbfs_snapshots

-> **DEPRECATED:** This data source has been deprecated since v1.279.0 and will be removed in the future. See: [DBFS](https://www.alibabacloud.com/help/en/dbfs/).

This data source provides the Dbfs Snapshots of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.156.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dbfs_snapshots" "ids" {
  ids = ["example_id"]
}
output "dbfs_snapshot_id_1" {
  value = data.alicloud_dbfs_snapshots.ids.snapshots.0.id
}

data "alicloud_dbfs_snapshots" "nameRegex" {
  name_regex = "^my-Snapshot"
}
output "dbfs_snapshot_id_2" {
  value = data.alicloud_dbfs_snapshots.nameRegex.snapshots.0.id
}

data "alicloud_dbfs_snapshots" "status" {
  status = "accomplished"
}
output "dbfs_snapshot_id_3" {
  value = data.alicloud_dbfs_snapshots.status.snapshots.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Snapshot IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Snapshot name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the snapshot. Valid values: `accomplished`, `failed`, `progressing`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Snapshot names.
* `snapshots` - A list of Dbfs Snapshots.

---

### `snapshots`

The snapshots supports the following attributes:

* `category` - (String) The type of the Snapshot.
* `create_time` - (String) The creation time of the snapshot.
* `description` - (String) The description of the snapshot.
* `id` - (String) The ID of the Snapshot.
* `last_modified_time` - (String) The last modification time of the snapshot.
* `progress` - (String) The progress of the snapshot.
* `remain_time` - (Int) The remaining completion time of the snapshot being created, in seconds.
* `retention_days` - (Int) The retention days of the snapshot.
* `snapshot_id` - (String) The ID of the snapshot.
* `snapshot_name` - (String) The name of the snapshot.
* `snapshot_type` - (String) The creation of the snapshot.
* `instance_id` - (String) The ID of the database file system.
* `source_fs_size` - (Int) Source database file system capacity.
* `status` - (String) The status of the snapshot. Possible values: `progressing`, `accomplished`, `failed`.
