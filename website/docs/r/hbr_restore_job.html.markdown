---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_restore_job"
sidebar_current: "docs-alicloud-resource-hbr-restore-job"
description: |-
  Provides a Alicloud Hybrid Backup Recovery (HBR) Restore Job resource.
---

# alicloud_hbr_restore_job

Provides a Hybrid Backup Recovery (HBR) Restore Job resource.

For information about Hybrid Backup Recovery (HBR) Restore Job and how to use it, see [What is Restore Job](https://www.alibabacloud.com/help/doc-detail/186575.htm).

-> **NOTE:** Available since v1.133.0.

-> **NOTE:** Creating a restore job succeeds once the job is accepted by the service (`RUNNING`) or already `COMPLETE`; the `create` timeout only bounds this acceptance wait (default 3 minutes). If the job reaches `PARTIAL_COMPLETE` (partially successful per the HBR API), `FAILED`, `CANCELED` or `EXPIRED` within that window, creation fails with that terminal status; otherwise the terminal status is reflected by the `status` attribute on refresh.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_hbr_restore_job&exampleId=68841786-d5c7-0c64-5689-df09846ab9dfe76c6065&activeTab=example&spm=docs.r.hbr_restore_job.0.68841786d5&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_hbr_ecs_backup_plans" "default" {
  name_regex = "plan-tf-used-dont-delete"
}
data "alicloud_hbr_oss_backup_plans" "default" {
  name_regex = "plan-tf-used-dont-delete"
}
data "alicloud_hbr_nas_backup_plans" "default" {
  name_regex = "plan-tf-used-dont-delete"
}

data "alicloud_hbr_snapshots" "ecs_snapshots" {
  source_type = "ECS_FILE"
  vault_id    = data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id
  instance_id = data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id
}

data "alicloud_hbr_snapshots" "oss_snapshots" {
  source_type = "OSS"
  vault_id    = data.alicloud_hbr_oss_backup_plans.default.plans.0.vault_id
  bucket      = data.alicloud_hbr_oss_backup_plans.default.plans.0.bucket
}

data "alicloud_hbr_snapshots" "nas_snapshots" {
  source_type    = "NAS"
  vault_id       = data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id
  file_system_id = data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id
  create_time    = data.alicloud_hbr_nas_backup_plans.default.plans.0.create_time
}

resource "alicloud_hbr_restore_job" "nasJob" {
  snapshot_hash         = data.alicloud_hbr_snapshots.nas_snapshots.snapshots.0.snapshot_hash
  vault_id              = data.alicloud_hbr_nas_backup_plans.default.plans.0.vault_id
  source_type           = "NAS"
  restore_type          = "NAS"
  snapshot_id           = data.alicloud_hbr_snapshots.nas_snapshots.snapshots.0.snapshot_id
  target_file_system_id = data.alicloud_hbr_nas_backup_plans.default.plans.0.file_system_id
  target_create_time    = data.alicloud_hbr_nas_backup_plans.default.plans.0.create_time
  target_path           = "/"
  options               = <<EOF
    {"includes":[], "excludes":[]}
EOF
}

resource "alicloud_hbr_restore_job" "ossJob" {
  snapshot_hash = data.alicloud_hbr_snapshots.oss_snapshots.snapshots.0.snapshot_hash
  vault_id      = data.alicloud_hbr_oss_backup_plans.default.plans.0.vault_id
  source_type   = "OSS"
  restore_type  = "OSS"
  snapshot_id   = data.alicloud_hbr_snapshots.oss_snapshots.snapshots.0.snapshot_id
  target_bucket = data.alicloud_hbr_oss_backup_plans.default.plans.0.bucket
  target_prefix = ""
  options       = <<EOF
    {"includes":[], "excludes":[]}
EOF
}

resource "alicloud_hbr_restore_job" "ecsJob" {
  snapshot_hash      = data.alicloud_hbr_snapshots.ecs_snapshots.snapshots.0.snapshot_hash
  vault_id           = data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id
  source_type        = "ECS_FILE"
  restore_type       = "ECS_FILE"
  snapshot_id        = data.alicloud_hbr_snapshots.ecs_snapshots.snapshots.0.snapshot_id
  target_instance_id = data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id
  target_path        = "/"
}
```

CPFS Agentless Restore

This example restores an existing CPFS backup point to a target CPFS file system. Set the vault, snapshot ID, snapshot hash and target file system variables to values from your existing CPFS backup infrastructure.

```terraform
variable "cpfs_vault_id" {
  type        = string
  description = "The ID of the backup vault that stores the CPFS snapshot."
}

variable "cpfs_snapshot_id" {
  type        = string
  description = "The ID of the CPFS snapshot to restore."
}

variable "cpfs_snapshot_hash" {
  type        = string
  description = "The hash of the CPFS snapshot to restore."
}

variable "cpfs_target_file_system_id" {
  type        = string
  description = "The ID of the target CPFS file system."
}

provider "alicloud" {
  region = "cn-beijing"
}

resource "alicloud_hbr_restore_job" "cpfs" {
  vault_id              = var.cpfs_vault_id
  snapshot_id           = var.cpfs_snapshot_id
  snapshot_hash         = var.cpfs_snapshot_hash
  source_type           = "CPFS"
  restore_type          = "CPFS"
  target_file_system_id = var.cpfs_target_file_system_id
}
```

-> **NOTE:** This resource can only be created, cannot be modified or deleted. Therefore, any modification of the resource attribute will not affect exist resource.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_hbr_restore_job&spm=docs.r.hbr_restore_job.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `restore_job_id` - (Optional, Computed, ForceNew, String) Restore Job ID. It's the unique key of this resource, if you want to set this argument by yourself, you must specify a unique keyword that never appears.
* `vault_id` - (Required, ForceNew, String) The ID of backup vault.
* `source_type` - (Required, ForceNew, String) The type of data source. Valid values: `ECS_FILE`, `NAS`, `OSS`,`OTS_TABLE`,`UDM_ECS`,`CPFS`.
* `restore_type` - (Required, ForceNew, String) The type of recovery destination. Valid values: `ECS_FILE`, `NAS`, `OSS`,`OTS_TABLE`,`UDM_ECS_ROLLBACK`,`CPFS`.

  -> **NOTE:** : Currently, there is a one-to-one correspondence between the data source type with the recovery destination type.
* `snapshot_id` - (Required, ForceNew, String) The ID of Snapshot.
* `snapshot_hash` - (Required, ForceNew, String) The hashcode of Snapshot.
* `options` - (Optional, ForceNew, String) Recovery options, as a JSON string. For example: `{"includes":[],"excludes":[],"conflictPolicy":"OVERWRITE_EXISTING"}`.
  - `includes`: The paths to restore.
  - `excludes`: The paths that do not need to be restored.
  - `conflictPolicy`: The policy for handling existing files at the destination, for example `OVERWRITE_EXISTING`.
  - `UI_TargetTime`: The target time in milliseconds when you restore an `OTS_TABLE` snapshot and the real target time is the `rangeEnd` time of the snapshot, for example `{"UI_TargetTime":1650032529018}`.

  -> **NOTE:** Required while `source_type` equals `OSS` or `NAS`, invalid while `source_type` equals `ECS_FILE`.
* `exclude` - (Optional, String) The exclude path.

  -> **NOTE:** Invalid while source_type equals `OSS` or `NAS`. It's a json string with format:`["/excludePath]`, up to 255 characters. **WARNING:** If this value filled in incorrectly, the task may not start correctly, so please check the parameters before executing the plan.
* `include` - (Optional, String) The include path.

  -> **NOTE:** Invalid while source_type equals `OSS` or `NAS`. It's a json string with format:`["/includePath"]`, Up to 255 characters. **WARNING:** The field is required while source_type equals `OTS_TABLE` which means source table name. If this value filled in incorrectly, the task may not start correctly, so please check the parameters before executing the plan.
* `target_bucket` - (Optional, ForceNew, String) The target name of OSS bucket.

  -> **NOTE:** Required while source_type equals `OSS`,
* `target_prefix` - (Optional, ForceNew, String) The target prefix of the OSS object.

  ~> **WARNING:** Required while source_type equals `OSS`. If this value filled in incorrectly, the task may not start correctly, so please check the parameters before executing the plan.
* `target_file_system_id` - (Optional, ForceNew, String) The ID of destination File System.

  -> **NOTE:** Required while `source_type` equals `NAS` or `CPFS`.
* `target_create_time` - (Optional, Computed, ForceNew, String) The creation time of destination File System.

  -> **NOTE:** While `source_type` equals `NAS`, this parameter must be set. It is not required when `source_type` is `CPFS`, and is backfilled from the API response for every source type when returned; it is `Computed` so an omitted value keeps the API-returned time in state without forcing replacement. **Note:** The time format of the API adopts the ISO 8601 format, such as `2021-07-09T15:45:30CST` or `2021-07-09T07:45:30Z`.
* `target_path` - (Optional, ForceNew, String) The target file path of (ECS) instance.

  ~> **WARNING:** Required while source_type equals `NAS` or `ECS_FILE`, If this value filled in incorrectly, the task may not start correctly, so please check the parameters before executing the plan.
* `target_instance_id` - (Optional, ForceNew, String)  The target ID of ECS instance.

  -> **NOTE:** Required while source_type equals `ECS_FILE`
* `target_client_id` - (Optional, ForceNew, String) The target client ID.
* `target_data_source_id` - (Optional, ForceNew, String) The target data source ID.
* `target_time` - (Optional, ForceNew, String, Available since v1.164.0) The time when data is restored to the Table store instance. This value is a UNIX timestamp. Unit: seconds.

  ~> **WARNING:** Required while source_type equals `OTS_TABLE`. **Note:** The time when data is restored to the Tablestore instance. It should be 0 if restores data at the End time of the snapshot.
* `udm_detail` - (Optional, ForceNew, String, Available since v1.164.0) The full machine backup details.
* `target_instance_name` - (Optional, ForceNew, String, Available since v1.164.0) The name of the Table store instance to which you want to restore data.

  ~> **WARNING:** Required while source_type equals `OTS_TABLE`.
* `target_table_name` - (Optional, ForceNew, String, Available since v1.164.0) The name of the table that stores the restored data.

  ~> **WARNING:** Required while source_type equals `OTS_TABLE`.
* `ots_detail` - (Optional, Computed, Available since v1.186.0) The details about the Tablestore instance. See [`ots_detail`](#ots_detail) below.
* `cross_account_type` - (Optional, ForceNew, Computed, String, Available since v1.189.0) The type of the cross account backup. Valid values: `SELF_ACCOUNT`, `CROSS_ACCOUNT`.
* `cross_account_user_id` - (Optional, ForceNew, Int, Available since v1.189.0) The original account ID of the cross account backup managed by the current account.
* `cross_account_role_name` - (Optional, ForceNew, String, Available since v1.189.0) The role name created in the original account RAM backup by the cross account managed by the current account.

---

### `ots_detail`

The ots_detail supports the following:

* `overwrite_existing` - (Optional, ForceNew, Computed, Bool) Whether to overwrite the existing table storage recovery task. Valid values: `true`, `false`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of Restore Job. The value formats as `<restore_job_id>:<restore_type>`.
* `status` - (String) The Restore Job Status.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 3 mins) Used when create the Restore Job.

## Import

Hybrid Backup Recovery (HBR) Restore Job can be imported using the id. Format to `<restore_job_id>:<restore_type>`, e.g.

```shell
$ terraform import alicloud_hbr_restore_job.example your_restore_job_id:your_restore_type
```
