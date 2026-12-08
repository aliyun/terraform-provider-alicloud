---
subcategory: "AnalyticDB for PostgreSQL (GPDB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_gpdb_log_backups"
sidebar_current: "docs-alicloud-datasource-gpdb-logbackups"
description: |-
  Provides a list of Gpdb Log Backup owned by an Alibaba Cloud account.
---

# alicloud_gpdb_log_backups

This data source provides Gpdb Logbackup available to the user.[What is Log Backup](https://www.alibabacloud.com/help/en/)

-> **NOTE:** Available since v1.231.0.

## Example Usage

```terraform

data "alicloud_gpdb_instances" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_gpdb_log_backups" "default" {
  start_time     = "2022-12-12T02:00Z"
  end_time       = "2024-12-12T02:00Z"
  db_instance_id = data.alicloud_gpdb_instances.default.ids.0
  ids            = ["${data.alicloud_gpdb_instances.default.ids.0}"]
}

output "alicloud_gpdb_logbackup_example_id" {
  value = data.alicloud_gpdb_log_backups.default.logbackups.0.db_instance_id
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String) The ID of the Master node of the instance.
* `end_time` - (Optional, String) The query end time, which must be greater than the query start time. Format: yyyy-MM-ddTHH:mmZ(UTC time).
* `page_number` - (Optional) Current page number.
* `page_size` - (Optional) Number of records per page.
* `start_time` - (Optional, String) The query start time. Format: yyyy-MM-ddTHH:mmZ(UTC time).
* `ids` - (Optional, Computed, List) A list of Logbackup IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Logbackup IDs.
* `logbackups` - A list of Logbackup Entries.

---

### `logbackups`

The logbackups supports the following attributes:

* `db_instance_id` - (String) The ID of the Master node of the instance.
* `log_backup_id` - (String) The first ID of the resource
* `log_file_name` - (String) Log file name (OSS path).
* `log_file_size` - (Int) Size of the backup log file. Unit: Byte.
* `log_time` - (String) The log timestamp.
* `record_total` - (Int) Total number of records.
* `segment_name` - (String) The node name.
