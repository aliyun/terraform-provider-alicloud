---
subcategory: "Table Store (OTS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ots_tables"
sidebar_current: "docs-alicloud-datasource-ots-tables"
description: |-
    Provides a list of ots tables to the user.
---

# alicloud_ots_tables

This data source provides the ots tables of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.40.0.

## Example Usage

```terraform
data "alicloud_ots_tables" "tables_ds" {
  instance_name = "sample-instance"
  name_regex    = "sample-table"
  output_file   = "tables.txt"
}

output "first_table_id" {
  value = "${data.alicloud_ots_tables.tables_ds.tables.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `instance_name` - (Required, String) The name of OTS instance.
* `ids` - (Optional, Computed, List) A list of table IDs.
* `name_regex` - (Optional, String) A regex string to filter results by table name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of table IDs.
* `names` - (List) A list of table names.
* `tables` - A list of tables.

---

### `tables`

The tables supports the following attributes:

* `id` - (String) ID of the table. The value is `<instance_name>:<table_name>`.
* `instance_name` - (String) The OTS instance name.
* `table_name` - (String) The table name of the OTS which could not be changed.
* `primary_key` - The property of `TableMeta` which indicates the structure information of a table.
* `defined_column` - The property of `TableMeta` which indicates the structure information of a table.
* `time_to_live` - (Int) The retention time of data stored in this table.
* `max_version` - (Int) The maximum number of versions stored in this table.

---

### `tables-primary_key`

The primary_key supports the following attributes:

* `name` - (String) Name for primary key.
* `type` - (String) Type for primary key. `Integer`, `String` or `Binary` is allowed.

---

### `tables-defined_column`

The defined_column supports the following attributes:

* `name` - (String) Name for defined column.
* `type` - (String) Type for defined column. `Integer`, `String`, `Binary`, `Double` or `Boolean` is allowed.
