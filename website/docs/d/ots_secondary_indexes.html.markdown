---
subcategory: "Table Store (OTS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ots_secondary_indexes"
sidebar_current: "docs-alicloud-datasource-ots-secondary-indexes"
description: |-
  Provides a list of ots secondary indexes to the user.
---

# alicloud_ots_secondary_indexes

This data source provides the ots secondary indexes of the current Alibaba Cloud user.

For information about OTS secondary index and how to use it, see [Secondary index overview](https://www.alibabacloud.com/help/en/tablestore/latest/secondary-index-overview).

-> **NOTE:** Available since v1.187.0.

## Example Usage

```terraform
data "alicloud_ots_secondary_indexes" "secondary_index_ds" {
  instance_name = "sample-instance"
  table_name    = "sample-table"
  name_regex    = "sample-secondary-index"
  output_file   = "secondary-indexs.txt"
}

output "first_secondary_index_id" {
  value = "${data.alicloud_ots_secondary_indexes.secondary_index_ds.indexs.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `instance_name` - (Required, String) The name of OTS instance.
* `table_name` - (Required, String) The name of OTS table.
* `ids` - (Optional, Computed, List) A list of secondary index IDs.
* `name_regex` - (Optional, String) A regex string to filter results by secondary index name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

---

### `indexes`

See [`indexes`](#indexes) below for the structure of each index entry.

* `defined_columns` - (Optional, Computed, List) A list of defined column for index, referenced from Table's primary keys or predefined columns.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of secondary index IDs.
* `names` - (List) A list of secondary index  names.
* `indexes` - A list of indexes.

---

### `indexes`

The indexes supports the following attributes:

* `id` - (String) The resource ID. The value is `<instance_name>:<table_name>:<indexName>:<indexType>`.
* `instance_name` - (String) The OTS instance name.
* `table_name` - (String) The table name of the OTS which could not be changed.
* `index_name` - (String) The index name of the OTS Table which could not be changed.
* `index_type` - (String) The index type of the OTS Table which could not be changed.
* `primary_keys` - (List) A list of primary keys for index, referenced from Table's primary keys or predefined columns.
* `defined_columns` - (List) A list of defined column for index, referenced from Table's primary keys or predefined columns.
