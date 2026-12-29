---
subcategory: "MongoDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_mongodb_backups"
description: |-
  Provides a list of Mongodb Backup owned by an Alibaba Cloud account.
---

# alicloud_mongodb_backups

This data source provides Mongodb Backup available to the user. [What is Backup](https://next.api.alibabacloud.com/document/Dds/2015-12-01/CreateBackup)

-> **NOTE:** Available since v1.292.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

variable "zone_id" {
  default = "cn-shanghai-b"
}

variable "cidr_block" {
  default = "10.0.0.0/24"
}

resource "alicloud_vpc" "default" {
  cidr_block = "10.0.0.0/8"
  vpc_name   = "bgg-vpc-shanghai-b"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = var.zone_id
  cidr_block = var.cidr_block
}

resource "alicloud_mongodb_instance" "default" {
  engine_version      = "5.0"
  storage_type        = "cloud_essd1"
  vswitch_id          = alicloud_vswitch.default.id
  db_instance_storage = "20"
  vpc_id              = alicloud_vpc.default.id
  db_instance_class   = "mdb.shard.4x.large.d"
  storage_engine      = "WiredTiger"
  network_type        = "VPC"
  zone_id             = var.zone_id
  replication_factor  = "3"
  readonly_replicas   = "0"
}

resource "alicloud_mongodb_backup" "default" {
  backup_method           = "Snapshot"
  db_instance_id          = alicloud_mongodb_instance.default.id
  backup_retention_period = 7
}

data "alicloud_mongodb_backups" "default" {
  backup_id      = alicloud_mongodb_backup.default.backup_id
  ids            = [alicloud_mongodb_backup.default.id]
  db_instance_id = alicloud_mongodb_instance.default.id
}

output "alicloud_mongodb_backup_example_id" {
  value = data.alicloud_mongodb_backups.default.backups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `backup_id` - (Optional, String) Backup Id.
* `db_instance_id` - (Required, String) The ID of the MongoDB instance.
* `end_time` - (Optional, String) The end time of the backup query range, format: `yyyy-MM-ddTHH:mmZ` (UTC time).
* `start_time` - (Optional, String) The start time of the backup query range, format: `yyyy-MM-ddTHH:mmZ` (UTC time).
* `ids` - (Optional, Computed, List) A list of Backup IDs. The value is formulated as `<db_instance_id>:<backup_id>`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Backup IDs.
* `backups` - A list of Backup Entries.

---

### `backups`

The backups supports the following attributes:

* `backup_db_names` - (String) Backup DB Names.
* `backup_download_url` - (String) Backup Download URL.
* `backup_id` - (String) Backup Id.
* `backup_intranet_download_url` - (String) Backup Intranet DownloadURL.
* `backup_job_id` - (String) The backup task ID.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `backup_method` - (String) Backup Method.
* `backup_mode` - (String) Backup Mode.
* `backup_size` - (Int) Backup Size.
* `backup_start_time` - (String) The start time of this backup, in the format of `yyyy-MM-ddTHH:mm:ssZ` (UTC time).
* `backup_end_time` - (String) The end time of this backup, in the format of `yyyy-MM-ddTHH:mm:ssZ` (UTC time).
* `backup_type` - (String) Backup Type.
* `status` - (String) The status of the resource.
* `id` - (String) The ID of the resource supplied above.
