---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_auto_snapshot_policies"
sidebar_current: "docs-alicloud-datasource-nas-auto-snapshot-policies"
description: |-
  Provides a list of Auto Snapshot Policies owned by an Alibaba Cloud account.
---

# alicloud_nas_auto_snapshot_policies

This data source provides Auto Snapshot Policies available to the user.

-> **NOTE:** Available since v1.153.0+.

## Example Usage

```terraform
data "alicloud_nas_auto_snapshot_policies" "ids" {
  ids = ["example_value"]
}
output "nas_auto_snapshot_policies_id_1" {
  value = "${data.alicloud_nas_auto_snapshot_policies.ids.policies.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Auto Snapshot Policies IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Auto Snapshot Policy name.
* `status` - (Optional, String) The status of the automatic snapshot policy. Valid values: `Creating`, `Available`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Auto Snapshot Policy names.
* `policies` - A list of Auto Snapshot Policies.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) ID of the Auto Snapshot Policy.
* `auto_snapshot_policy_id` - (String) The ID of the automatic snapshot policy.
* `auto_snapshot_policy_name` - (String) The name of the automatic snapshot policy.
* `create_time` - (String) The time when the automatic snapshot policy was created.
* `file_system_nums` - (Int) The number of file systems to which the automatic snapshot policy applies.
* `repeat_weekdays` - (List) The day on which an auto snapshot was created.
* `retention_days` - (Int) The number of days for which you want to retain auto snapshots.
* `status` - (String) The status of the automatic snapshot policy.
* `time_points` - (List) The point in time at which an auto snapshot was created. Unit: hours.
