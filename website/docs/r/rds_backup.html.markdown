---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_backup"
description: |-
  Provides a Alicloud RDS Backup resource.
---

# alicloud_rds_backup

Provides a RDS Backup resource.

Backup object at the instance level or database level.

For information about RDS Backup and how to use it, see [What is Backup](https://www.alibabacloud.com/help/en/rds/developer-reference/api-rds-2014-08-15-createbackup).

-> **NOTE:** Available since v1.149.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_rds_backup&exampleId=e8067d24-c7ba-faf2-88e6-b2c5d35cf357bf1d9822&activeTab=example&spm=docs.r.rds_backup.0.e8067d24c7&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_db_zones.example.zones.0.id
  vswitch_name = "terraform-example"
}

resource "alicloud_db_instance" "example" {
  engine                     = "MySQL"
  engine_version             = "8.0"
  instance_type              = "mysql.x2.large.2c"
  instance_storage           = 20
  instance_charge_type       = "Postpaid"
  instance_name              = "terraform-example"
  vswitch_id                 = alicloud_vswitch.example.id
  db_instance_storage_type   = "cloud_essd"
  sql_collector_status       = "Enabled"
  sql_collector_config_value = 30
}

resource "alicloud_rds_backup" "example" {
  db_instance_id    = alicloud_db_instance.example.id
  backup_method     = "Snapshot"
  remove_from_state = true
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_rds_backup&spm=docs.r.rds_backup.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `backup_method` - (Optional, ForceNew, Computed, String) The backup type. Valid values:
* `Logical`: logical backup (supported only for MySQL)
* `Physical`: physical backup (supported for MySQL, SQL Server, and PostgreSQL)
* `Snapshot`: snapshot backup (supported for all database engines)

* `backup_method` - (Optional, ForceNew, Computed, String) The backup type. Valid values:
* `Logical`: logical backup (supported only for MySQL)
* `Physical`: physical backup (supported for MySQL, SQL Server, and PostgreSQL)
* `Snapshot`: snapshot backup (supported for all database engines)

Defaults to `Physical`.

-> **NOTE:**  * When using logical backup, the database must contain data (the data cannot be empty).

-> **NOTE:**  * MariaDB instances support only snapshot backup, but you must specify `Physical` for this parameter.

* `backup_retention_period` - (Optional, Int, Available since v1.273.0) When the database engine is SQL Server, `BackupStrategy` is set to `db`, `BackupMethod` is `Physical`, and `BackupType` is `FullBackup`, you can specify the retention period for the backup set. Valid values: `7` to `730` days, or - 1 (permanent retention).

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `backup_strategy` - (Optional, String) The backup strategy. Valid values:
* `db`: Single-database backup
* `instance`: Instance-level backup

  -> **NOTE:** This parameter takes effect only under the following conditions:

  -> **NOTE:**  - MySQL: The `BackupMethod` parameter is specified and set to `Logical`.

  -> **NOTE:**  - SQL Server: The `BackupType` parameter is specified and set to `FullBackup`.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `backup_type` - (Optional, ForceNew, Computed, String) The backup type. Valid values:
  - `FullBackup`: full backup
  - `IncrementalBackup`: incremental backup
* `db_instance_id` - (Required, ForceNew, String) The instance ID. You can call DescribeDBInstances to obtain it.
* `db_name` - (Optional, String) A list of databases, separated by commas (,).

  -> **NOTE:**  This parameter takes effect only when the `BackupStrategy` parameter is specified and its value is `db`.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `expect_expire_time` - (Optional, Computed, String, Available since v2.6.0) The expire time to extend the backup set to, in UTC format `yyyy-MM-ddTHH:mmZ`. Values with non-zero seconds are rejected at plan time: the API truncates them, which would leave a permanent diff. When set at creation, the provider calls ModifyBackupSetExpireTime right after the backup set is created; changing it afterwards updates the expire time in place. This parameter must be specified together with `backup_retention_period`.

  -> **NOTE:** This parameter is supported only when the database engine is SQL Server, `BackupStrategy` is `db`, `BackupMethod` is `Physical`, `BackupType` is `FullBackup` and the backup set is in the `Success` state, which also requires `backup_retention_period` to be set. The provider rejects `expect_expire_time` at plan time when `backup_retention_period` is not set.

  -> **NOTE:** The specified time point cannot be earlier than the current expire time and cannot be more than 730 days later than it; the expire time can only be extended, never shortened. Use a fixed UTC time point at minute precision, as in the example below; expressions based on `timestamp()` are re-evaluated on every plan and never converge to a stable value.

  -> **NOTE:** This attribute cannot be removed from the configuration once set. The API only supports extending the expire time.

  SQL Server single-database physical full backup with a retention period and an extended expire time:

  ```terraform
  data "alicloud_db_zones" "example" {
    engine                   = "SQLServer"
    engine_version           = "2019_ent"
    instance_charge_type     = "PostPaid"
    category                 = "AlwaysOn"
    db_instance_storage_type = "cloud_essd"
  }
  resource "alicloud_vpc" "example" {
    vpc_name   = "terraform-example"
    cidr_block = "172.16.0.0/16"
  }
  resource "alicloud_vswitch" "example" {
    vpc_id       = alicloud_vpc.example.id
    cidr_block   = "172.16.0.0/24"
    zone_id      = data.alicloud_db_zones.example.zones.0.id
    vswitch_name = "terraform-example"
  }
  resource "alicloud_db_instance" "example" {
    engine                     = "SQLServer"
    engine_version             = "2019_ent"
    db_instance_storage_type   = "cloud_essd"
    instance_type              = "mssql.x4.medium.e2"
    instance_storage           = 20
    vswitch_id                 = alicloud_vswitch.example.id
    instance_name              = "terraform-example"
    category                   = "AlwaysOn"
    sql_collector_status       = "Enabled"
    sql_collector_config_value = 30
  }
  resource "alicloud_db_database" "example" {
    instance_id    = alicloud_db_instance.example.id
    data_base_name = "exampledb"
    character_set  = "Chinese_PRC_CI_AS"
  }
  # expect_expire_time only extends the expire time: the new point must be
  # later than the current expire time and no more than 730 days beyond it.
  # Use a fixed UTC time point inside that window; timestamp()-based
  # expressions change on every plan and never converge.
  resource "alicloud_rds_backup" "example" {
    db_instance_id          = alicloud_db_instance.example.id
    backup_strategy         = "db"
    backup_method           = "Physical"
    backup_type             = "FullBackup"
    backup_retention_period = 7
    db_name                 = alicloud_db_database.example.data_base_name
    expect_expire_time      = "2028-11-01T00:00Z"
    remove_from_state       = true
  }
  ```

* `remove_from_state` - (Optional, Bool) Remove form state when resource cannot be deleted. Valid values: `true` and `false`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `backup_id` - (String) The backup set ID.
* `backup_job_id` - (String, Available since v2.2.0) The backup job ID. This is a create-only attribute returned by the CreateBackup API. It cannot be recovered via Read or Import because DescribeBackups does not return this field.
* `expect_expire_time` - (String, Available since v2.6.0) The expire time of the backup set, in UTC format. Only returned for SQL Server single-database backups with a retention period set.
* `status` - (String) The status of the resource.
* `store_status` - (String) Indicates whether the backup can be deleted.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Backup.
* `update` - (Defaults to 5 mins) Used when update the Backup.
* `delete` - (Defaults to 5 mins) Used when delete the Backup.
* `update` - (Defaults to 5 mins) Used when update the Backup.

## Import

RDS Backup can be imported using the id, e.g.

```shell
$ terraform import alicloud_rds_backup.example <backup_id>
```
