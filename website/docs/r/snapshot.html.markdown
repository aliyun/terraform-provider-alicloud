---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_snapshot"
sidebar_current: "docs-alicloud-resource-snapshot"
description: |-
  Provides an ECS snapshot resource.
---

# alicloud_snapshot

Provides an ECS snapshot resource.

For information about snapshot and how to use it, see [Snapshot](https://www.alibabacloud.com/help/doc-detail/25460.html).

-> **DEPRECATED:** This resource has been deprecated from v1.120.0.

-> **DEPRECATED:** This resource has been renamed to [alicloud_ecs_snapshot](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ecs_snapshot) from version 1.120.0.

## Example Usage

```terraform
resource "alicloud_snapshot" "snapshot" {
  disk_id     = alicloud_disk_attachment.instance-attachment.disk_id
  name        = "demo-snapshot"
  description = "this snapshot is created for testing"
  tags = {
    version = "1.2"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_snapshot&spm=docs.r.snapshot.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `disk_id` - (Required, ForceNew, String) The source disk ID.
* `name` - (Optional, Deprecated, String) The name of the snapshot to be created. Deprecated, use `snapshot_name` instead. The name must be 2 to 128 characters in length. It must start with a letter and cannot start with http:// or https://. It can contain letters, digits, colons (:), underscores (_), and hyphens (-).
It cannot start with auto, because snapshot names starting with auto are recognized as automatic snapshots.
* `resource_group_id` - (Optional, String, Available since v1.94.0) The ID of the resource group.
* `description` - (Optional, String) Description of the snapshot. This description can have a string of 2 to 256 characters, It cannot begin with http:// or https://. Default value is null.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `category` - (Optional, ForceNew, Computed, String) The category of the snapshot. Valid values: `standard`, `flash`.
* `force` - (Optional, Bool) Whether to force delete the snapshot.
* `instant_access` - (Optional, Deprecated, Bool) Deprecated.
* `instant_access_retention_days` - (Optional, Deprecated, Int) Deprecated.
* `retention_days` - (Optional, Int) The retention days of the snapshot.
* `snapshot_name` - (Optional, Computed, String) The name of the snapshot.
* `wait_until` - (Optional, String) Wait until the snapshot reaches the specified state. Valid values: `accomplished`, `available`.

## Attributes Reference

The following attributes are exported:

* `id` - The snapshot ID.
* `available` - (Bool) Whether the snapshot is available.
* `create_time` - (String) The creation time of the snapshot.
* `region_id` - (String) The region ID of the snapshot.
* `status` - (String) The status of the snapshot.

## Timeouts

-> **NOTE:** Available since v1.51.0.
The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the snapshot (until it reaches the initial `SnapshotCreatingAccomplished` status).
* `delete` - (Defaults to 5 mins) Used when terminating the snapshot.
* `update` - (Defaults to 5 mins) Used when update the snapshot (until it reaches the initial `SnapshotCreatingAccomplished` status).

## Import

Snapshot can be imported using the id, e.g.

```shell
$ terraform import alicloud_snapshot.snapshot s-abc1234567890000
```
