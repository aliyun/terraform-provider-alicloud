---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_oss_backup_plans"
sidebar_current: "docs-alicloud-datasource-hbr-oss_backup_plans"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) OssBackupPlans to the user.
---

# alicloud_hbr_oss_backup_plans

This data source provides the Hbr OssBackupPlans of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.131.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_oss_backup_plans" "ids" {
  name_regex = "^my-OssBackupPlan"
}
output "hbr_oss_backup_plan_id" {
  value = data.alicloud_hbr_oss_backup_plans.ids.plans.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of OssBackupPlan IDs.
* `name_regex` - (Optional, String) A regex string to filter results by OssBackupPlan name.
* `bucket` - (Optional, String) The name of OSS bucket.
* `vault_id` - (Optional, String) The ID of backup vault the OssBackupPlan used.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of OssBackupPlan names.
* `plans` - A list of Hbr OssBackupPlans.

---

### `plans`

The plans supports the following attributes:

* `id` - (String) The ID of Oss backup plan.
* `oss_backup_plan_id` - (String) The ID of Oss backup plan.
* `oss_backup_plan_name` - (String) The name of the backup plan. 1~64 characters, the backup plan name of each data source type in a single warehouse required to be unique.
* `vault_id` - (String) The ID of backup vault.
* `prefix` - (String) Backup prefix.
* `bucket` - (String) The name of OSS bucket.
* `retention` - (String) Backup retention days, the minimum is 1.
* `schedule` - (String) Backup strategy. Optional format: I|{startTime}|{interval}. It means to execute a backup task every {interval} starting from {startTime}. The backup task for the elapsed time will not be compensated. If the last backup task is not completed yet, the next backup task will not be triggered.
  - `startTime` Backup start time, UNIX time seconds.
  - `interval` ISO8601 time interval. E.g: `PT1H` means one hour apart. `P1D` means one day apart.
* `backup_type` - (String) Backup type. Valid values: `COMPLETE`.
* `disabled` - (Bool) Whether to be suspended. Valid values: `true`, `false`.
* `created_time` - (String) The creation time of the backup plan. UNIX time in seconds.
* `updated_time` - (String) The update time of the backup plan. UNIX time in seconds.
