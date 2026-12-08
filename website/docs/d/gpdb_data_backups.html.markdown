---
subcategory: "AnalyticDB for PostgreSQL (GPDB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_gpdb_data_backups"
sidebar_current: "docs-alicloud-datasource-gpdb-data-backups"
description: |-
  Provides a list of Gpdb Data Backup owned by an Alibaba Cloud account.
---

# alicloud_gpdb_data_backups

This data source provides Gpdb Data Backup available to the user.[What is Data Backup](https://www.alibabacloud.com/help/en/)

-> **NOTE:** Available since v1.231.0.

## Example Usage

```terraform
data "alicloud_gpdb_instances" "default" {
  name_regex = "^default-NODELETING$"
}
data "alicloud_gpdb_data_backups" "default" {
  db_instance_id = data.alicloud_gpdb_instances.default.ids.0
}
output "alicloud_gpdb_data_backup_example_id" {
  value = data.alicloud_gpdb_data_backups.default.backups.0.db_instance_id
}
```

## Argument Reference

The following arguments are supported:

* `backup_mode` - (Optional, String) Backup mode.Full Backup Value Description:-**Automated**: The system is automatically backed up.-**Manual**: Manual backup.Recovery point value description:-**Automated**: The recovery point after a full backup.-**Manual**: The recovery point triggered manually by the user.-**Period**: The recovery point triggered periodically because of the backup policy.
* `db_instance_id` - (Required, String) The instance ID.
* `data_backup_id` - (Optional, String) The first ID of the resource
* `data_type` - (Optional, String) The backup type. Value Description:-**DATA**: Full backup.-**RESTOREPOI**: Recoverable point.
* `end_time` - (Optional, String) The query end time, which must be greater than the query start time. Format: yyyy-MM-ddTHH:mmZ(UTC time).
* `page_number` - (Optional) Current page number.
* `page_size` - (Optional) Number of records per page.
* `start_time` - (Optional, String) The query start time. Format: yyyy-MM-ddTHH:mmZ(UTC time).
* `status` - (Optional, String) Backup set status. Value Description:-Success: The backup has been completed.-Failed: Backup Failed.If not, return all.
* `ids` - (Optional, Computed, List) A list of Databackup IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Data Backup IDs.
* `backups` - A list of Data Backup Entries.

---

### `backups`

The backups supports the following attributes:

* `backup_end_time` - (String) The backup end time. Format: yyyy-MM-ddTHH:mm:ssZ(UTC time).
* `backup_end_time_local` - (String) The end time of the backup (local time).
* `backup_method` - (String) Backup method. Value Description:-**Physical**: Physical backup.-**Snapshot**: the Snapshot backup.
* `backup_mode` - (String) Backup mode.Full Backup Value Description:-**Automated**: The system is automatically backed up.-**Manual**: Manual backup.Recovery point value description:-**Automated**: The recovery point after a full backup.-**Manual**: The recovery point triggered manually by the user.-**Period**: The recovery point triggered periodically because of the backup policy.
* `backup_set_id` - (String) The ID of the backup set.
* `backup_size` - (Int) The size of the backup file. Unit: Byte.
* `backup_start_time` - (String) The backup start time. Format: yyyy-MM-ddTHH:mm:ssZ(UTC time).
* `backup_start_time_local` - (String) The start time of the backup (local time).
* `bakset_name` - (String) The name of the recovery point or full backup set.
* `consistent_time` - (Int) -Full backup: Returns the timestamp of the consistent point in time.-Recoverable point: Returns the timestamp of the recoverable point in time.
* `db_instance_id` - (String) The instance ID.
* `data_type` - (String) The backup type. Value Description:-**DATA**: Full backup.-**RESTOREPOI**: Recoverable point.
* `status` - (String) Backup set status. Value Description:-Success: The backup has been completed.-Failed: Backup Failed.If not, return all.
