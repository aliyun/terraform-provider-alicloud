---
subcategory: "Cassandra"
layout: "alicloud"
page_title: "Alicloud: alicloud_cassandra_backup_plans"
sidebar_current: "docs-alicloud-datasource-cassandra-backup-plans"
description: |-
  Provides a list of Cassandra Backup Plans to the user.
---

# alicloud_cassandra_backup_plans

This data source provides the Cassandra Backup Plans of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.128.0.

-> **DEPRECATED:**  This data source has been [deprecated](https://www.alibabacloud.com/help/en/apsaradb-for-cassandra/latest/cassandra-delisting-notice) from version `1.220.0`.

## Example Usage

Basic Usage

```terraform
data "alicloud_cassandra_backup_plans" "example" {
  cluster_id = "example_value"
}

output "first_cassandra_backup_plan_id" {
  value = data.alicloud_cassandra_backup_plans.example.plans.0.id
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Required, String) The ID of the cluster for the backup.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Backup Plan IDs.
* `plans` - A list of Cassandra Backup Plans.

---

### `plans`

The plans supports the following attributes:

* `active` - (Bool) Specifies whether to activate the backup plan.
* `backup_period` - (String) The backup cycle. Valid values: `Monday`, `Tuesday`, `Wednesday`, `Thursday`, `Friday`, `Saturday`, and `Sunday`.
* `backup_time` - (String) The start time of the backup task each day. The time is displayed in UTC and denoted by Z.
* `cluster_id` - (String) The ID of the cluster for the backup.
* `create_time` - (String) The time when the backup plan was created.
* `data_center_id` - (String) The ID of the data center for the backup in the cluster.
* `id` - (String) The ID of the Backup Plan.
* `retention_period` - (Int) The duration for which you want to retain the backup. Valid values: `1` to `30`. Unit: days.
