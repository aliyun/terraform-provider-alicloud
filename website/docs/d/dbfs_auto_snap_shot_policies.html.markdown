---
subcategory: "Database File System (DBFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dbfs_auto_snap_shot_policies"
sidebar_current: "docs-alicloud-datasource-dbfs-auto-snap-shot-policies"
description: |-
  Provides a list of Dbfs Auto Snap Shot Policy owned by an Alibaba Cloud account.
---

# alicloud_dbfs_auto_snap_shot_policies

-> **DEPRECATED:** This data source has been deprecated since v1.279.0 and will be removed in the future. See: [DBFS](https://www.alibabacloud.com/help/en/dbfs/).

This data source provides Dbfs Auto Snap Shot Policy available to the user.[What is Auto Snap Shot Policy](https://next.api.alibabacloud.com/document/DBFS/2020-04-18/CreateAutoSnapshotPolicy)

-> **NOTE:** Available since v1.202.0.

## Example Usage

```terraform
data "alicloud_dbfs_auto_snap_shot_policies" "default" {
  ids = ["${alicloud_dbfs_auto_snap_shot_policy.default.id}"]
}

output "alicloud_dbfs_auto_snap_shot_policy_example_id" {
  value = data.alicloud_dbfs_auto_snap_shot_policies.default.auto_snap_shot_policies.0.id
}
```

## Argument Reference

The following arguments are supported:
* `ids` - (Optional, Computed, List) A list of Auto Snap Shot Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Auto Snap Shot Policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `ids` - (List) A list of Auto Snap Shot Policy IDs.
* `names` - (List) A list of Auto Snap Shot Policy names.
* `auto_snap_shot_policies` - A list of Auto Snap Shot Policy Entries.

---

### `auto_snap_shot_policies`

The auto_snap_shot_policies supports the following attributes:

* `applied_dbfs_number` - (Int) The number of database file systems set by the automatic snapshot policy.
* `create_time` - (String) The creation time of the resource
* `last_modified` - (String) Last modification time of automatic snapshot policy
* `policy_id` - (String) Automatic snapshot policy ID
* `id` - (String) The ID of the policy.
* `policy_name` - (String) Automatic snapshot policy name
* `repeat_weekdays` - (List) A collection of automatic snapshots performed on several days of the week.
* `retention_days` - (Int) Automatic snapshot retention days
* `status` - (String) Automatic snapshot policy status
* `status_detail` - (String) Automatic snapshot policy status details
* `time_points` - (List) The set of times at which the snapshot is taken on the day the automatic snapshot is executed.
