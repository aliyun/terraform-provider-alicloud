---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_backups"
sidebar_current: "docs-alicloud-datasource-rds-backups"
description: |-
  Provides a list of Rds Backups to the user.
---

# alicloud_rds_backups

This data source provides the Rds Backups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.149.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_rds_backups" "example" {
  db_instance_id = "example_value"
}

output "first_rds_backup_id" {
  value = data.alicloud_rds_backups.example.backups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `backup_mode` - (Optional, String) BackupMode. Valid values: `Automated` and `Manual`.
* `db_instance_id` - (Required, String) The db instance id.
* `end_time` - (Optional, String) The end time.
* `ids` - (Optional, Computed, List)  A list of Backup IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `start_time` - (Optional, String) The start time.
* `backup_status` - (Optional, String) Backup task status. Valid values: `Success` and `Failed`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `backups` - A list of Rds Backups.

---

### `backups`

The backups supports the following attributes:

* `backup_download_url` - (String) The backup download url.
* `backup_end_time` - (String) BackupEndTime.
* `backup_id` - (String) BackupId.
* `backup_initiator` - (String) The initiator of the backup task. Value:
  * **System**: automatically initiated by the System
  * **User**: manually initiated by the User.
* `backup_intranet_download_url` - (String) The backup intranet download url.
* `backup_method` - (String) BackupMethod.
* `backup_mode` - (String) BackupMode.
* `backup_size` - (String) BackupSize.
* `backup_start_time` - (String) BackupStartTime.
* `backup_type` - (String) BackupType.
* `consistent_time` - (String) The consistency point of the backup set. The return value is a timestamp.

  -> **NOTE:** only MySQL 5.6 returns this parameter, and other versions return 0.
* `copy_only_backup` - (String) The backup mode is divided into the normal backup mode (full and incremental recovery is supported) and the replication-only mode (full recovery is supported only).

  * **0**: General Backup Mode
  * **1**: Copy only mode

  -> **NOTE:** Only SQL Server returns this parameter. Valid values:
* `db_instance_id` - (String) The db instance id.
* `encryption` - (String) The encrypted information of the backup set.
* `host_instance_id` - (String) HostInstanceID.
* `id` - (String) The ID of the Backup.
* `is_avail` - (Int) Whether the backup set is available, the value is:
  * **0**: Not available
  * **1**: Available.
* `meta_status` - (String) The backup set status of the database table.

  * **OK**: normal.
  * **LARGE**: There are too many tables that cannot be used for database and table recovery.
  * **EMPTY**: The backup set that failed to be backed up.

  -> **NOTE:** an empty string indicates that the backup set for database table recovery is not enabled. Valid values:
* `backup_status` - (String) Backup task status.

  * **NoStart**: Not started
  * **Checking**: check the backup
  * **Preparing**: Prepare a backup
  * **Waiting**: Waiting for backup
  * **Uploading**: Upload backup
  * **Finished**: Complete backup
  * **Failed**: backup Failed

  -> **NOTE:** This parameter will only be returned when a task is executed. Value:
* `storage_class` - (String) The storage medium for the backup set. Valid values:
  * **0**: Regular storage
  * **1**: Archive storage.
* `store_status` - (String) StoreStatus.
