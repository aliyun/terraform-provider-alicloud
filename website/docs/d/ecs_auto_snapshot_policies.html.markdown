---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_auto_snapshot_policies"
sidebar_current: "docs-alicloud-datasource-ecs-auto-snapshot-policies"
description: |-
  Provides a list of Ecs Auto Snapshot Policies to the user.
---

# alicloud_ecs_auto_snapshot_policies

This data source provides the Ecs Auto Snapshot Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.117.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_auto_snapshot_policies" "example" {
  ids        = ["sp-bp14e66xxxxxxxx"]
  name_regex = "tf-testAcc"
}

output "first_ecs_auto_snapshot_policy_id" {
  value = data.alicloud_ecs_auto_snapshot_policies.example.policies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Auto Snapshot Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Auto Snapshot Policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of Auto Snapshot Policy. Valid Values: `Expire`, `Normal`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Auto Snapshot Policy names.
* `policies` - A list of Ecs Auto Snapshot Policies.

---

### `policies`

The policies supports the following attributes:

* `association_type` - (String) The association type between the automatic snapshot policy and target resources.
* `auto_snapshot_policy_id` - (String) The ID of the Auto Snapshot Policy.
* `auto_snapshot_policy_name` - (String) The name of the automatic snapshot policy.
* `copied_snapshots_retention_days` - (Int) The retention period of the snapshot copied across regions.
* `create_time` - (String) The time when the automatic snapshot policy was created.
* `disk_nums` - (Int) The number of disks to which the automatic snapshot policy is applied.
* `enable_cross_region_copy` - (Bool) Specifies whether to enable the system to automatically copy snapshots across regions.
* `id` - (String) The ID of the Auto Snapshot Policy.
* `record_total` - (Int) The total number of records.
* `region_id` - (String) The region ID of the automatic snapshot policy.
* `repeat_weekdays` - (List) The automatic snapshot repetition dates.
* `retention_days` - (Int) The snapshot retention time, and the unit of measurement is day.
* `status` - (String) The status of Auto Snapshot Policy.
* `tags` - (Map) A mapping of tags to assign to the resource.
* `target_copy_regions` - (List) The destination region to which the snapshot is copied.
* `target_tags` - The tags used to associate the automatic snapshot policy with ECS instances.
* `time_points` - (List) The automatic snapshot creation schedule, and the unit of measurement is hour.
* `volume_nums` - (Int) The number of extended volumes on which this policy is enabled.

---

### `policies-target_tags`

The target_tags supports the following attributes:

* `tag_key` - (String) The key of the target tag.
* `tag_value` - (String) The value of the target tag.
