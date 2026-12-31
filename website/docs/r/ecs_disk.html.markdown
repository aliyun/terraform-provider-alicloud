---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_disk"
description: |-
  Provides a Alicloud ECS Disk resource.
---

# alicloud_ecs_disk

Provides an ECS Disk resource.

For information about ECS Disk and how to use it, see [What is Disk](https://www.alibabacloud.com/help/en/doc-detail/25513.htm).

-> **NOTE:** Available since v1.122.0.

-> **NOTE:** Using `storage_cluster_id` requires the `ecs:ModifyDiskDeployment` permission in the RAM policy.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_disk&exampleId=d536ac89-4604-be47-91a8-9a65cc0b8245cb6ba4a8&activeTab=example&spm=docs.r.ecs_disk.0.d536ac8946&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_zones" "example" {
  available_resource_creation = "VSwitch"
}

data "alicloud_kms_keys" "example" {
  filters        = "[{\"Key\":\"KeyState\",\"Values\":[\"Enabled\"]},{\"Key\":\"KeySpec\",\"Values\":[\"Aliyun_AES_256\"]},{\"Key\":\"KeyUsage\",\"Values\":[\"ENCRYPT/DECRYPT\"]},{\"Key\":\"CreatorType\",\"Values\":[\"User\"]}]"
  enable_details = false
}

resource "alicloud_ecs_disk" "example" {
  zone_id     = data.alicloud_zones.example.zones.0.id
  disk_name   = "terraform-example"
  description = "terraform-example"
  category    = "cloud_efficiency"
  size        = "30"
  encrypted   = true
  kms_key_id  = data.alicloud_kms_keys.example.ids.0
  tags = {
    Name = "terraform-example"
  }
}
```

### Regional ESSD data disk

Regional ESSD (`cloud_regional_disk_auto`) is region-scoped. Omit `zone_id` and `performance_level` when creating it:

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_ecs_disk" "regional" {
  category  = "cloud_regional_disk_auto"
  size      = 20
  disk_name = "regional-essd-example"
}
```

### Destroying a disk with `force_delete`

The following example creates a pay-as-you-go disk with `force_delete = true`; destroying the resource releases the disk:

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_disk&exampleId=763527be-4d94-0bba-1bb8-e691a717deaba9654d27&activeTab=example&spm=docs.r.ecs_disk.1.763527be4d&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_zones" "force_delete" {
  available_resource_creation = "VSwitch"
  available_disk_category     = "cloud_essd"
}

resource "alicloud_ecs_disk" "force_delete" {
  zone_id      = data.alicloud_zones.force_delete.zones.0.id
  disk_name    = "terraform-example"
  category     = "cloud_essd"
  size         = "40"
  force_delete = true
}
```

### Deleting `alicloud_ecs_disk` or removing it from your configuration

By default, destroying an `alicloud_ecs_disk` resource or removing it from your configuration only removes the disk from your state file and management, without releasing it, when the disk is PrePaid (`payment_type = "Subscription"`) **and** ECS reports `DeleteWithInstance = true` for it, which is the case for a disk released together with its Subscription instance. This is the only state-only path. Every other case, including a PrePaid disk whose `delete_with_instance` is `false`, calls `DeleteDisk` during destroy; if ECS rejects the release, the destroy fails with the returned error and the disk is kept, rather than being silently removed from the state.

Set `force_delete = true` to release such a disk: during destroy, the provider converts the disk to pay-as-you-go, detaches it with `DeleteWithInstance=false` and releases it once it is available. **`force_delete` deletes the disk and all data on it, and the release cannot be undone.** `force_delete` takes priority over the legacy state-only behavior; when it is `false` or not set, the behavior above is unchanged.

Multi-attach disks (`multi_attach = "Enabled"`) are not supported by `force_delete`: the destroy fails with an actionable error and the disk is kept. The PrePaid to pay-as-you-go conversion requires the disk to be attached to a Subscription instance and is limited to one successful call per disk every five minutes; the refund of the remaining subscription fee is handled by ECS according to your account settings.

If you want to delete a disk without `force_delete`, convert it to `PayAsYouGo` and detach it from its instance before deleting it.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_disk&spm=docs.r.ecs_disk.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `advanced_features` - (Optional, String) The advanced features configured for the disk.
* `bursting_enabled` - (Optional, Bool, Available since v1.237.0) Specifies whether to enable the performance burst feature. Valid values: `true`, `false`.

  -> **NOTE:** `bursting_enabled` is only valid when `category` is `cloud_auto`; specifying it for other categories is rejected by the API. When `category` is changed to `cloud_auto` in the same apply (for example from `cloud_essd`), the provider defers the `BurstingEnabled` update until the disk category has been confirmed as `cloud_auto` by `ModifyDiskSpec` and `WaitForState`, because the API rejects `BurstingEnabled` on a non-`cloud_auto` disk.
* `category` - (Optional, String) The category of the data disk. Defaults to `cloud_efficiency`. Valid values: `cloud`, `cloud_efficiency`, `cloud_ssd`, `cloud_essd`, `cloud_auto`, `cloud_essd_entry`, `cloud_regional_disk_auto`, `elastic_ephemeral_disk_standard`, `elastic_ephemeral_disk_premium`, `cloud_agentic_disk`.

  -> **NOTE:** When `category` is `cloud_auto`, the `bursting_enabled` and `provisioned_iops` parameters become applicable; they are rejected by the API for other categories. **NOTE:** Category conversion (for example from `cloud_essd` to `cloud_auto`) is applied asynchronously by the API: the disk may report the transitional status `Modifying` while the conversion runs, and even after the status returns to `Available` the category may still report the previous value for some time. The provider therefore waits within a single `DescribeDisks` response until the status is `Available`/`In_use` and the category already equals the requested value before completing the update, and this wait is bounded by the `update` timeout (default 30 mins). Conversion duration depends on the disk (throughput, capacity and the previous category) and has no completion guarantee; set `timeouts.update` explicitly for large disks whose conversion may take longer.

  -> **NOTE:** `cloud_agentic_disk` creates an Agentic Disk that must be in an Agentic DiskPool: set `storage_cluster_id` to the DiskPool ID and use the same zone as the DiskPool in `zone_id`. Agentic Disks support pay-as-you-go billing only (`payment_type = "PayAsYouGo"`), cannot be created with `instance_id`, and the disk capacity must not exceed the remaining capacity of the DiskPool. Agentic Disks do not support disk specification changes, converting the billing method to subscription, cloning or asynchronous replication. Changing `category` to or from `cloud_agentic_disk` forces a new disk to be created.

  -> **NOTE:** When changing `category` on an existing `cloud_agentic_disk` disk, the new value must be known at plan time. If it is unknown, the provider rejects the plan without replacing the disk or calling the API. Apply the resource that produces the value first, then run plan again. For a non-Agentic disk with an unknown target category the plan is allowed; the resolved Agentic constraints are validated at apply time before the first API call, and in a replacement the old disk is destroyed before that validation runs. During disk creation, an unknown `category` is allowed and its Agentic constraints are validated after the value resolves and before any API call.
* `delete_auto_snapshot` - (Optional, Bool) Specifies whether to delete the automatic snapshots of the disk when the disk is released. Defaults to `false`.
* `delete_with_instance` - (Optional, Computed, Bool) Specifies whether to release the disk along with its associated instance. Defaults to `false`.
* `description` - (Optional, String) The description of the disk. The description must be 2 to 256 characters in length and cannot start with http:// or https://.
* `disk_name` - (Optional, Computed, String) The name of the data disk. The name must be 2 to 128 characters in length and can contain letters, digits, colons (:), underscores (_), periods (.), and hyphens (-). The name must start with a letter.
* `dry_run` - (Optional, Bool) Specifies whether to check the validity of the request without actually making the request. Defaults to `false`. Valid values:
  - `true`: The validity of the request is checked, but the request is not made. Check items include the required parameters, request format, service limits, and available ECS resources. If the check fails, the corresponding error message is returned. If the check succeeds, the DryRunOperation error code is returned.
  - `false`: The validity of the request is checked. If the check succeeds, a 2xx HTTP status code is returned and the request is made.
* `enable_auto_snapshot` - (Deprecated, Optional, Bool) Specifies whether the automatic snapshot policy feature is enabled for the cloud disk. Valid values: `true` and `false`. The default value is empty, which indicates that the current value is not changed.

  -> **NOTE:** This parameter is deprecated. The automatic snapshot policy feature is enabled by default for a cloud disk after it is created. To use the automatic snapshot policy, apply one to the cloud disk.
* `encrypt_algorithm` - (Optional, String) The encryption algorithm used to encrypt the disk.

  -> **NOTE:** `encrypt_algorithm` is only valid when `encrypted` is `true`.
* `encrypted` - (Optional, ForceNew, Computed, Bool) Specifies whether to encrypt the disk. Defaults to `false`. Valid values:
  - `true`: Enable.
  - `false`: Disable.
* `force_delete` - (Optional, Bool, Available since v2.1.1) Specifies whether to release the disk during destroy even when the default behavior cannot release it, for example a `payment_type = "Subscription"` disk. Defaults to `false`. When set to `true`, the provider converts the disk to `PayAsYouGo` (`ModifyDiskChargeType`), detaches it with `DeleteWithInstance=false`, waits until the disk is `Available` and then releases it (`DeleteDisk`).

  -> **NOTE:** `force_delete` deletes the disk and all data on it, and the release cannot be undone. It takes priority over the legacy behavior that only removes a PrePaid disk with `delete_with_instance = true` from the state. `force_delete` does not support multi-attach disks (`multi_attach = "Enabled"`); the destroy fails with an actionable error and the disk is kept. The billing method conversion requires the disk to be attached to a Subscription instance and is limited to one successful call per disk every five minutes.
* `instance_id` - (Optional, Computed, String) The ID of the instance to which the created subscription disk is automatically attached.
  - After you specify the instance ID, the specified `resource_group_id`, `tags`, and `kms_key_id` parameters are ignored.
  - For `cloud_regional_disk_auto`, `zone_id` is not required. For other disk categories, specify exactly one of `zone_id` or `instance_id`.
* `kms_key_id` - (Optional, ForceNew, Computed, String) The ID of the Key Management Service (KMS) key that is used for the disk.

  -> **NOTE:** `kms_key_id` is only valid when `encrypted` is `true`.
* `multi_attach` - (Optional, ForceNew, Computed, String, Available since v1.237.0) Specifies whether to enable the multi-attach feature for the disk. Defaults to `Disabled`. Valid values: `Enabled`, `Disabled`.

  -> **NOTE:** Currently, `multi_attach` can only be set to `Enabled` when `category` is `cloud_essd` or `cloud_agentic_disk`.
* `payment_type` - (Optional, Computed, String) The payment type of the disk. Default to `PayAsYouGo`. Valid values: `PayAsYouGo`, `Subscription`. If you want to change the disk payment type, the `instance_id` is required.
* `performance_level` - (Optional, Computed, String) Specifies the performance level of an ESSD when you create the ESSD. Valid values:
  - `PL0`: A single ESSD delivers up to 10,000 random read/write IOPS.
  - `PL1`: A single ESSD delivers up to 50,000 random read/write IOPS.
  - `PL2`: A single ESSD delivers up to 100,000 random read/write IOPS.
  - `PL3`: A single ESSD delivers up to 1,000,000 random read/write IOPS.

  -> **NOTE:** `performance_level` can be explicitly configured only when `category` is `cloud_essd`. Agentic Disk creation and replacement reject `performance_level`.
* `provisioned_iops` - (Optional, Int, Available since v1.237.0) The provisioned read/write IOPS of the ESSD AutoPL disk. Valid values: `0` to min{50,000, 1,000 × Capacity - Baseline IOPS}.

  -> **NOTE:** `provisioned_iops` is only valid when `category` is `cloud_auto`.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group to which to add the disk.
* `size` - (Optional, Computed, Int) The size of the disk. Unit: GiB. This parameter is required. Valid values:
  - If `category` is set to `cloud`. Valid values: `5` to `2000`.
  - If `category` is set to `cloud_efficiency`. Valid values: `20` to `32768`.
  - If `category` is set to `cloud_ssd`. Valid values: `20` to `32768`.
  - If `category` is set to `cloud_auto`. Valid values: `1` to `65536`.
  - If `category` is set to `cloud_essd_entry`. Valid values: `10` to `32768`.
  - If `category` is set to `cloud_regional_disk_auto`. Valid values: `10` to `65536`.
  - If `category` is set to `elastic_ephemeral_disk_standard`. Valid values: `64` to `8192`.
  - If `category` is set to `elastic_ephemeral_disk_premium`. Valid values: `64` to `8192`.
  - If `category` is set to `cloud_essd`, the valid values are related to `performance_level`. Valid values:
    * If `performance_level` is set to `PL0`. Valid values: `1` to `65536`.
    * If `performance_level` is set to `PL1`. Valid values: `20` to `65536`.
    * If `performance_level` is set to `PL2`. Valid values: `461` to `65536`.
    * If `performance_level` is set to `PL3`. Valid values: `1261` to `65536`.
  - If `category` is set to `cloud_agentic_disk`, the capacity must not exceed the remaining capacity of the DiskPool.
* `snapshot_id` - (Optional, ForceNew, Computed, String) The ID of the snapshot to use to create the disk.

  -> **NOTE:** If the size of the snapshot specified by `snapshot_id` is larger than the value of `size`, the size of the created disk is equal to the specified snapshot size. If the size of the snapshot specified by `snapshot_id` is smaller than the value of `size`, the size of the created disk is equal to the value of `size`.
* `storage_cluster_id` - (Optional, Computed, String, Available since v2.8.0) The ID of the block storage cluster or Agentic DiskPool in which the disk is created. For `category = "cloud_agentic_disk"`, set it to the ID of an existing Agentic DiskPool in the same zone; Agentic DiskPools are created in the EBS console or EBS API and the feature is currently invitation-only. For other disk categories, set it to a dedicated block storage cluster ID to create the disk in that cluster; changing an explicit value migrates the disk in place between the public cloud block storage cluster and a dedicated block storage cluster, or between dedicated block storage clusters. Because the argument is Computed, omitting it keeps the current placement; set it to `""` to migrate an ordinary disk back to the public cloud block storage cluster.

  -> **NOTE:** `storage_cluster_id` conflicts with `storage_set_id` and `storage_set_partition_number`. An Agentic Disk (`category = "cloud_agentic_disk"`) requires `storage_cluster_id` and must be in the same zone as its DiskPool; it only supports pay-as-you-go billing and attaches to an ECS instance with `alicloud_ecs_disk_attachment` rather than `instance_id`. Changing `storage_cluster_id` on an Agentic Disk forces a new disk, and removing the argument or setting it to `""` is rejected with `storage_cluster_id is required`; create a storage-set disk as a separate resource instead of combining it with a disk pool.

  -> **NOTE:** For ordinary disks, only pay-as-you-go disks can be migrated; convert a subscription disk first. An attached disk can be migrated while its instance is `Running` or `Stopped`. The disk and the target cluster must be in the same zone, and the disk category and performance level must be supported by the target cluster (dedicated block storage clusters accept `cloud_essd` with a supported `performance_level`; the provider default `cloud_efficiency` is not accepted). If the target cluster does not support the disk's current category or performance level, adjust them in a separate apply; combining a category/performance change with the migration may be rejected by the service. The migration is asynchronous and may take several minutes for large disks; configure `timeouts.update` when a larger budget is required. `storage_cluster_id` is read back on import and refresh; an explicit empty response clears a stale value.
* `storage_set_id` - (Optional, ForceNew, String) The ID of the storage set.
* `storage_set_partition_number` - (Optional, ForceNew, Int) The number of partitions in the storage set.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `type` - (Optional, String, Available since v1.122.0) The type to expand cloud disks. Valid values: `online`, `offline`. Default to `offline`.
  - `offline`: After you resize a disk offline, you must restart the instance by using the console or by calling the RebootInstance operation for the resizing operation to take effect. For more information, see Restart the instance and RebootInstance.
  - `online`: After you resize a disk online, the resizing operation takes effect immediately and you do not need to restart the instance. You can resize ultra disks, standard SSDs, and ESSDs online.
* `zone_id` - (Optional, ForceNew, Computed, String) ID of the free zone to which the disk belongs. For `cloud_regional_disk_auto`, `zone_id` is not required. For other disk categories, specify exactly one of `zone_id` or `instance_id`.
* `availability_zone` - (Deprecated since v1.122.0, String) Field `availability_zone` has been deprecated from provider version 1.122.0. New field `zone_id` instead. This parameter conflicts with `zone_id`.
* `name` - (Optional, Deprecated since v1.122.0, String) Field `name` has been deprecated from provider version 1.122.0. New field `disk_name` instead.

  -> **NOTE:** Disk category `cloud` has been outdated, and it only can be used none I/O Optimized ECS instances. Recommend `cloud_efficiency` and `cloud_ssd` disk.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Disk.
* `auto_snapshot_policy_id` - (String, Available since v2.9.0) The ID of the automatic snapshot policy applied to the disk. If multiple automatic snapshot policies are applied to the disk, only one of them is returned. This `DescribeDisks` response field is planned for deprecation; use the `DescribeAutoSnapshotPolicyAssociations` API to query all automatic snapshot policies applied to the disk.
* `create_time` - (String, Available since v1.237.0) The time when the disk was created.
* `image_id` - (String, Available since v2.9.0) The ID of the image used to create the disk. This attribute is returned only for disks that are created from an image, and is empty if the image has been deleted.
* `iops` - (Int, Available since v2.9.0) The maximum number of read/write operations per second (IOPS) that the disk supports.
* `iops_write` - (Int, Available since v2.9.0) The maximum number of write operations per second that the disk supports. This attribute is populated only when the API reports write IOPS for the disk; otherwise it remains `0`.
* `region_id` - (String, Available since v1.237.0) The ID of the region to which the disk belongs.
* `source_disk_id` - (String, Available since v2.9.0) The ID of the source disk. This attribute is returned only for disks that are created from a source disk.
* `status` - (String) The status of the disk.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Disk.
* `delete` - (Defaults to 5 mins) Used when delete the Disk. When `force_delete` is `true`, this timeout applies to each step of the forced sequence: converting the billing method, detaching the disk and waiting until it is available, and releasing it. Adjust it when a step needs more time, for example a slow billing method conversion.
* `update` - (Defaults to 30 mins) Used when update the Disk.

## Import

ECS Disk can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_disk.example <id>
```
