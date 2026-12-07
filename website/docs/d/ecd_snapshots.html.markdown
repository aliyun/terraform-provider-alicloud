---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_snapshots"
sidebar_current: "docs-alicloud-datasource-ecd-snapshots"
description: |-
  Provides a list of Ecd Snapshots to the user.
---

# alicloud_ecd_snapshots

This data source provides the Ecd Snapshots of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.169.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecd_snapshots" "ids" {}
output "ecd_snapshot_id_1" {
  value = data.alicloud_ecd_snapshots.ids.snapshots.0.id
}
```

## Argument Reference

The following arguments are supported:

* `desktop_id` - (Optional, String) The ID of the Desktop.
* `snapshot_id` - (Optional, String) The ID of the Snapshot.
* `ids` - (Optional, Computed, List)  A list of Snapshot IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Snapshot name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Snapshot names.
* `snapshots` - A list of Ecd Snapshots.

---

### `snapshots`

The snapshots supports the following attributes:

* `create_time` - (String) The time when the snapshot was created.
* `description` - (String) The description of the snapshot.
* `desktop_id` - (String) The ID of the cloud desktop to which the snapshot belongs.
* `id` - (String) The ID of the Snapshot.
* `progress` - (String) The progress of creating the snapshot.
* `remain_time` - (Int) The remaining time that is required to create the snapshot. Unit: seconds.
* `snapshot_id` - (String) The ID of the snapshot.
* `snapshot_name` -(String) The name of the snapshot.
* `snapshot_type` - (String) The type of the snapshot.
* `source_disk_size` - (String) The capacity of the source disk. Unit: GiB.
* `source_disk_type` - (String) The type of the source disk.
* `status` - (String) The status of the snapshot.
