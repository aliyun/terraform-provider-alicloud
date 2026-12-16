---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_restore_jobs"
sidebar_current: "docs-alicloud-datasource-hbr-restore-jobs"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) Restore Jobs to the user.
---

# alicloud_hbr_restore_jobs

This data source provides the Hbr Restore Jobs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_ecs_backup_plans" "default" {
  name_regex = "plan-name"
}

data "alicloud_hbr_restore_jobs" "default" {
  restore_type       = "ECS_FILE"
  vault_id           = [data.alicloud_hbr_ecs_backup_plans.default.plans.0.vault_id]
  target_instance_id = [data.alicloud_hbr_ecs_backup_plans.default.plans.0.instance_id]
}
```

## Argument Reference

The following arguments are supported:

* `restore_type` - (Required, String) The Recovery Destination Types. Valid values: `ECS_FILE`, `NAS`, `OSS`, `OTS_TABLE`, `UDM_ECS_ROLLBACK`, `CPFS`.
* `restore_id` - (Optional, List) The list of restore job IDs.
* `vault_id` - (Optional, List) The list of backup vault IDs.
* `source_type` - (Optional, List) The list of data source types. Valid values: `ECS_FILE`, `NAS`, `OSS`, `OTS_TABLE`, `UDM_ECS`, `CPFS`, `COMMON_FILE_SYSTEM`.
* `status` - (Optional, String) The status of restore job. Valid values: `CANCELED`, `CANCELING`, `COMPLETE`, `CREATED`, `EXPIRED`, `FAILED`, `PARTIAL_COMPLETE`, `QUEUED`, `RUNNING`.
* `target_bucket` - (Optional, List) The name of target OSS bucket.
* `target_file_system_id` - (Optional, List) Valid while `source_type` equals `NAS` or `CPFS`. The list of destination File System IDs.
* `target_instance_id` - (Optional, List) The ID of target ECS instance.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of restore job IDs.
* `jobs` - A list of Hbr restore jobs.

---

### `jobs`

The jobs supports the following attributes:

* `id` - (String) The ID of the restore job.
* `vault_id` - (String) The ID of backup vault.
* `restore_job_id` - (String) The ID of restore job.
* `snapshot_id` - (String) The ID of Snapshot.
* `snapshot_hash` - (String) The hashcode of Snapshot.
* `restore_type` - (String) The type of recovery destination. Valid Values: `ECS_FILE`, `OSS`, `NAS`, `OTS_TABLE`, `UDM_ECS_ROLLBACK`, `CPFS`.
* `source_type` - (String) The type of data source. Valid values: `ECS_FILE`, `NAS`, `OSS`, `OTS_TABLE`, `UDM_ECS`, `CPFS`, `COMMON_FILE_SYSTEM`.
* `create_time` - (String) The creation time of restore job.
* `start_time` - (String) The start time of restore job. Unix Time in Seconds.
* `updated_time` - (String) The update Time of restore job. Unix Time in Seconds.
* `complete_time` - (String) The completion time of restore Job.
* `target_bucket` - (String) The name of target ofo OSS bucket.
* `target_client_id` - (String) The target client ID.
* `target_create_time` - (String) The creation time of destination file system.
* `target_data_source_id` - (String) The target data source ID.
* `target_file_system_id` - (String) The ID of destination file system.
* `target_instance_id` - (String) The ID of target ECS instance.
* `target_path` - (String) The target file path of ECS instance.
* `target_prefix` - (String) The file prefix of target OSS object.
* `status` - (String) The status of restore job.
* `actual_bytes` - (String) The actual size of Snapshot.
* `actual_items` - (String) The actual number of files.
* `bytes_done` - (String) The size of restore job recovered.
* `bytes_total` - (String) The total size of restore job recovered.
* `error_file` - (String) The error file of the recovery task.
* `error_message` - (String) The error message of recovery task execution.
* `expire_time` - (String) The expiration time of restore job. Unix Time in seconds.
* `items_done` - (String) The number of items restore job recovered.
* `items_total` - (String) The total number of items restore job recovered.
* `options` - (String) Recovery Options.
* `parent_id` - (String) The parent ID of the restore job.
* `progress` - (Int) The recovery progress.
