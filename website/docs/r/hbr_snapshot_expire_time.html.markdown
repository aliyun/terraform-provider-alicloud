---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_snapshot_expire_time"
description: |-
  Provides a Alicloud Hybrid Backup Recovery (HBR) Snapshot Expire Time resource.
---

# alicloud_hbr_snapshot_expire_time

Provides a Hybrid Backup Recovery (HBR) Snapshot Expire Time resource. It manages the expiration time of an existing backup snapshot through [UpdateSnapshotExpireTime](https://www.alibabacloud.com/help/en/cloud-backup/developer-reference/api-hbr-2017-09-08-updatesnapshotexpiretime) and reads the effective value through [ListSnapshots](https://www.alibabacloud.com/help/en/cloud-backup/developer-reference/api-hbr-2017-09-08-listsnapshots).

-> **NOTE:** Available since v2.8.0.

This resource does not create or delete a backup snapshot. Destroying it only removes the expiration-time management from Terraform state; it does not change the expiration time or delete the snapshot.

## Example Usage

The following example selects an existing complete CPFS snapshot and extends its expiration to at least 3650 days after the snapshot completion time. If the snapshot already has a longer retention, the example preserves the current effective value so repeated runs do not attempt to shorten it. Set `cpfs_file_system_description` to the description of the protected CPFS for Lingjun file system.

```terraform
variable "cpfs_file_system_description" {
  type        = string
  default     = "shared-hbr-cpfs-lifecycle"
  description = "The description of an existing protected CPFS for Lingjun file system."
}

data "alicloud_nas_file_systems" "cpfs" {
  description_regex = "^${var.cpfs_file_system_description}$"
}

provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_hbr_protected_resources" "default" {
  source_type  = "CPFS"
  resource_id  = data.alicloud_nas_file_systems.cpfs.systems[0].id
  has_snapshot = true
}

data "alicloud_hbr_protected_resource_snapshots" "default" {
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources[0].protected_resource_id
}

locals {
  complete_snapshots = [
    for item in data.alicloud_hbr_protected_resource_snapshots.default.snapshots : item
    if item.status == "COMPLETE" && !startswith(item.vault_id, "r-")
  ]
}

resource "alicloud_hbr_snapshot_expire_time" "default" {
  vault_id              = local.complete_snapshots[0].vault_id
  snapshot_id           = local.complete_snapshots[0].snapshot_id
  source_type           = "CPFS"
  protected_resource_id = data.alicloud_hbr_protected_resources.default.resources[0].protected_resource_id
  expire_time           = max(local.complete_snapshots[0].complete_time + 3650 * 86400, local.complete_snapshots[0].expire_time)
}
```

## Argument Reference

The following arguments are supported:

* `vault_id` - (Required, ForceNew, String) The ID of the vault that stores the snapshot.
* `snapshot_id` - (Required, ForceNew, String) The ID of the existing snapshot whose expiration time is managed.
* `source_type` - (Required, ForceNew, String) The snapshot source type. Valid values: `NAS`, `COMMON_FILE_SYSTEM`, `CPFS`, `ECS_FILE`, `COMMON_NAS`, `File`, `OSS`. `UDM_ECS` is not supported because `ListSnapshots` cannot read this source type. This resource currently does not accept `ISILON` or `CONTAINER`.
* `protected_resource_id` - (Required, ForceNew, String) The ID of the protected resource that owns the snapshot. It is required by `ListSnapshots` and can be obtained from the `alicloud_hbr_protected_resources` data source.
* `expire_time` - (Optional, Computed, Int) The requested expiration time as a Unix timestamp in seconds. It must be configured and greater than `0`. The API only supports extending the current expiration time: setting the current effective value is a no-op, while a shorter value returns `BadRequest` and leaves the snapshot unchanged. The backend recalculates the value as the snapshot completion time plus a whole number of days, rounding the retention down to a whole day. Terraform preserves the configured value in `expire_time`; the actual value returned by `ListSnapshots` is exposed separately as `effective_expire_time`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource. The value is formulated as `<vault_id>:<snapshot_id>:<source_type>:<protected_resource_id>`.
* `complete_time` - (Int) The snapshot completion time as a Unix timestamp in seconds, returned by `ListSnapshots`.
* `effective_expire_time` - (Computed, Int) The actual expiration time returned by `ListSnapshots` after backend day-rounding. This value can differ from `expire_time` when the configured request is not aligned to a whole day.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when setting the initial expiration time.
* `read` - (Defaults to 5 mins) Used when reading the snapshot expiration time.
* `update` - (Defaults to 5 mins) Used when extending the expiration time or confirming the current effective value.

Delete has no remote operation and therefore has no timeout setting.

## Known Limitations

A snapshot in a running replication vault (a vault ID with the `r-` prefix) cannot be changed. The backend error `OperationNotSupportedForReplicationVault` is returned to Terraform without suppression.

## Import

Hybrid Backup Recovery (HBR) Snapshot Expire Time can be imported using the composite ID `<vault_id>:<snapshot_id>:<source_type>:<protected_resource_id>`. When importing with only this ID, `expire_time` is initialized from `effective_expire_time` because the original non-aligned request cannot be recovered. The first plan after import can therefore show a configuration-baseline difference if you restore the original request value, e.g.

```shell
$ terraform import alicloud_hbr_snapshot_expire_time.example v-example:s-example:CPFS:pr-example
```
