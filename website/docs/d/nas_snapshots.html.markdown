---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_snapshots"
sidebar_current: "docs-alicloud-datasource-nas-snapshots"
description: |-
  Provides a list of Nas Snapshots to the user.
---

# alicloud_nas_snapshots

This data source provides the Nas Snapshots of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.152.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_nas_snapshots" "ids" {}
output "nas_snapshot_id_1" {
  value = data.alicloud_nas_snapshots.ids.snapshots.0.id
}

data "alicloud_nas_snapshots" "nameRegex" {
  name_regex = "^my-Snapshot"
}
output "nas_snapshot_id_2" {
  value = data.alicloud_nas_snapshots.nameRegex.snapshots.0.id
}
```

## Argument Reference

The following arguments are supported:

* `file_system_id` - (Optional, String) The ID of the file system.
* `ids` - (Optional, Computed, List)  A list of Snapshot IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Snapshot name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `snapshot_name` - (Optional, String) The name of the snapshot.
* `status` - (Optional, String) Status. Valid values: `accomplished`, `failed`, `progressing`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Snapshot names.
* `snapshots` - A list of Nas Snapshots.

---

### `snapshots`

The snapshots supports the following attributes:

* `create_time` - (String) The creation time of the resource.
* `description` - (String) The description of the snapshot.
* `encrypt_type` - (Int) The type of the encryption.
* `id` - (String) The ID of the Snapshot.
* `progress` - (String) The progress of the snapshot creation. The value of this parameter is expressed as a percentage.
* `remain_time` - (Int) The remaining time that is required to create the snapshot. Unit: seconds.
* `retention_days` - (Int) The retention period of the automatic snapshot. Unit: days.
* `snapshot_id` - (String) The ID of the resource.
* `snapshot_name` - (String) The name of the snapshot.
* `source_file_system_id` - (String) The ID of the source file system.
* `source_file_system_size` - (String) The capacity of the source file system. Unit: GiB.
* `source_file_system_version` - (String) The version of the source file system.
* `status` - (String) The status of the snapshot.
