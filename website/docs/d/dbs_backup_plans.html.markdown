---
subcategory: "Database Backup (DBS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dbs_backup_plans"
sidebar_current: "docs-alicloud-datasource-dbs-backup-plans"
description: |-
  Provides a list of Dbs Backup Plans to the user.
---

# alicloud_dbs_backup_plans

This data source provides the Dbs Backup Plans of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.185.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dbs_backup_plans" "ids" {}
output "dbs_backup_plan_id_1" {
  value = data.alicloud_dbs_backup_plans.ids.plans.0.id
}

data "alicloud_dbs_backup_plans" "nameRegex" {
  name_regex = "^my-BackupPlan"
}
output "dbs_backup_plan_id_2" {
  value = data.alicloud_dbs_backup_plans.nameRegex.plans.0.id
}
```

## Argument Reference

The following arguments are supported:

* `backup_plan_name` - (Optional, String) The name of the resource.
* `enable_details` - (Optional, Bool) Default to `true`. Set it to `false` can hide the `payment_type` to output.
* `ids` - (Optional, Computed, List) A list of Backup Plan IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Backup Plan name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `check_pass`, `init`, `locked`, `pause`, `running`, `stop`, `wait`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Backup Plan names.
* `plans` - A list of Dbs Backup Plans.

---

### `plans`

The plans supports the following attributes:

* `backup_gateway_id` - (String) The ID of the backup gateway.
* `backup_method` - (String) The Backup method.
* `backup_objects` - (String) The backup object.
* `backup_period` - (String) Full backup cycle.
* `backup_plan_id` - (String) The first ID of the resource.
* `backup_plan_name` - (String) The name of the resource.
* `backup_retention_period` - (Int) The retention time of backup data.
* `backup_start_time` - (String) The start time of full Backup.
* `backup_storage_type` - (String) Built-in storage type.
* `cross_aliyun_id` - (String) The UID that is backed up across Alibaba cloud accounts.
* `cross_role_name` - (String) The name of the RAM role that is backed up across Alibaba cloud accounts.
* `database_type` - (String) The database type.
* `duplication_archive_period` - (Int) The storage time for conversion to archive cold standby is 365 days by default.
* `duplication_infrequent_access_period` - (Int) The storage time is converted to low-frequency access. The default time is 180 days.
* `enable_backup_log` - (Bool) Whether to enable incremental log Backup.
* `id` - (String) The ID of the Backup Plan.
* `instance_class` - (String) The Instance class.
* `oss_bucket_name` - (String) The OSS Bucket name.
* `payment_type` - (String) The payment type of the resource.
* `resource_group_id` - (String) The ID of the resource group.
* `source_endpoint_database_name` - (String) The name of the database.
* `source_endpoint_instance_id` - (String) The ID of the database instance.
* `source_endpoint_instance_type` - (String) The location of the database.
* `source_endpoint_region` - (String) The region of the database.
* `source_endpoint_sid` - (String) The Oracle SID name.
* `source_endpoint_user_name` - (String) The source endpoint username.
* `status` - (String) The status of the resource.
