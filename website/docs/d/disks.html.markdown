---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_disks"
sidebar_current: "docs-alicloud-datasource-disks"
description: |-
    Provides a list of disks to the user.
---

# alicloud_disks

-> **DEPRECATED:** This datasource has been renamed to [alicloud_ecs_disks](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/ecs_disks) from version 1.122.0.

This data source provides the disks of the current Alibaba Cloud user.

## Example Usage

```terraform
data "alicloud_disks" "disks_ds" {
  name_regex = "sample_disk"
}

output "first_disk_id" {
  value = "${data.alicloud_disks.disks_ds.disks.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of disks IDs.
* `name_regex` - (Optional, String) A regex string to filter results by disk name.
* `type` - (Optional, Deprecated, String) Disk type. Valid values: `system`, `data`, `all`.
* `category` - (Optional, String) Disk category. Valid values: `cloud`, `cloud_efficiency`, `cloud_ssd`, `ephemeral_ssd`, `cloud_essd`, `cloud_auto`, `cloud_essd_entry`, and `cloud_regional_disk_auto` (Regional ESSD).
* `encrypted` - (Optional, String) Indicate whether the disk is encrypted or not. Possible values: `on` and `off`.
* `instance_id` - (Optional, String) Filter the results by the specified ECS instance ID.
* `resource_group_id` - (Optional, String, Available since v1.57.0) The Id of resource group which the disk belongs.
* `tags` - (Optional, Map) A map of tags assigned to the disks. It must be in the format:

  ```terraform
  data "alicloud_disks" "disks_ds" {
    tags = {
      tagKey1 = "tagValue1",
      tagKey2 = "tagValue2"
    }
  }
  ```

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `additional_attributes` - (Optional, List) Additional attributes.
* `auto_snapshot_policy_id` - (Optional, String) The ID of the automatic snapshot policy.
* `delete_auto_snapshot` - (Optional, Bool) Whether to delete the automatic snapshot.
* `delete_with_instance` - (Optional, Bool) Whether to delete the disk with the instance.
* `disk_name` - (Optional, String) The name of the disk.
* `disk_type` - (Optional, String) Disk type. Valid values: `system`, `data`, `all`.
* `dry_run` - (Optional, Bool) Whether to check validity without making the request.
* `enable_auto_snapshot` - (Optional, Bool) Whether to enable the automatic snapshot.
* `enable_automated_snapshot_policy` - (Optional, Bool) Whether to enable the automated snapshot policy.
* `enable_shared` - (Optional, Bool) Whether to enable shared.
* `kms_key_id` - (Optional, String) The KMS key ID.
* `operation_locks` - (Optional) Operation locks. See [`operation_locks`](#operation_locks) below.
* `payment_type` - (Optional, String) The payment type. Valid values: `PayAsYouGo`, `Subscription`.
* `portable` - (Optional, Bool) Whether the disk is portable.
* `snapshot_id` - (Optional, String) The snapshot ID.
* `status` - (Optional, String) The status of the disk. Valid values: `Attaching`, `Available`, `Creating`, `Detaching`, `In_use`, `Migrating`, `ReIniting`, `Transferring`.
* `zone_id` - (Optional, String) The zone ID.
* `availability_zone` - (Optional, Deprecated, String) The availability zone. Deprecated; use `zone_id` instead.

---

### `operation_locks`

The `operation_locks` supports the following:

* `lock_reason` - (Optional, String) The reason of the operation lock.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of disk names.
* `disks` - A list of disks.

---

### `disks`

The disks supports the following attributes:

* `id` - (String) ID of the disk.
* `name` - (String) Disk name.
* `description` - (String) Disk description.
* `region_id` - (String) Region ID the disk belongs to.
* `availability_zone` - (String) Availability zone of the disk.
* `status` - (String) Current status. Possible values: `In_use`, `Available`, `Attaching`, `Detaching`, `Creating` and `ReIniting`.
* `type` - (String) Disk type. Possible values: `system` and `data`.
* `category` - (String) Disk category. Possible values: `cloud` (basic cloud disk), `cloud_efficiency` (ultra cloud disk), `ephemeral_ssd` (local SSD cloud disk), `cloud_ssd` (SSD cloud disk), and `cloud_essd` (ESSD cloud disk).
* `encrypted` - (String) Indicate whether the disk is encrypted or not. Possible values: `on` and `off`.
* `size` - (Int) Disk size in GiB.
* `image_id` - (String) ID of the image from which the disk is created. It is null unless the disk is created using an image.
* `snapshot_id` - (String) Snapshot used to create the disk. It is null if no snapshot is used to create the disk.
* `instance_id` - (String) ID of the related instance. It is `null` unless the `status` is `In_use`.
* `creation_time` - (String) Disk creation time.
* `attached_time` - (String) Disk attachment time.
* `detached_time` - (String) Disk detachment time.
* `expiration_time` - (String) Disk expiration time.
* `tags` - (Map) A map of tags assigned to the disk.
* `resource_group_id` - (String) The Id of resource group.
* `auto_snapshot_policy_id` - (String) The ID of the automatic snapshot policy.
* `delete_auto_snapshot` - (Bool) Whether to delete the automatic snapshot.
* `delete_with_instance` - (Bool) Whether to delete the disk with the instance.
* `device` - (String) The device name.
* `disk_id` - (String) The ID of the disk.
* `disk_name` - (String) The name of the disk.
* `disk_type` - (String) The disk type.
* `enable_auto_snapshot` - (Bool) Whether to enable the automatic snapshot.
* `enable_automated_snapshot_policy` - (Bool) Whether to enable the automated snapshot policy.
* `expired_time` - (String) The expired time of the disk.
* `iops` - (Int) The IOPS of the disk.
* `iops_read` - (Int) The read IOPS.
* `iops_write` - (Int) The write IOPS.
* `kms_key_id` - (String) The KMS key ID.
* `mount_instance_num` - (Int) The number of mounted instances.
* `mount_instances` - A list of mounted instances.
* `operation_locks` - Operation locks.
* `payment_type` - (String) The payment type.
* `performance_level` - (String) The performance level of the ESSD.
* `portable` - (Bool) Whether the disk is portable.
* `product_code` - (String) The product code.
* `zone_id` - (String) The zone ID.

---

### `disks-mount_instances`

The mount_instances supports the following attributes:

* `attached_time` - (String) The attached time.
* `device` - (String) The device name.
* `instance_id` - (String) The ID of the instance.

---

### `disks-operation_locks`

The operation_locks supports the following attributes:

* `lock_reason` - (String) The reason of the operation lock.
