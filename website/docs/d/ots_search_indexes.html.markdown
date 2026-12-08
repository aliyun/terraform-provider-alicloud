---
subcategory: "Table Store (OTS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ots_search_indexes"
sidebar_current: "docs-alicloud-datasource-ots-search-indexes"
description: |-
  Provides a list of OTS search indexes to the user.
---

# alicloud_ots_search_indexes

This data source provides the OTS search indexes of the current Alibaba Cloud user.

For information about OTS search index and how to use it, see [Search index overview](https://www.alibabacloud.com/help/en/tablestore/latest/search-index-overview).

-> **NOTE:** Available since v1.187.0+.

## Example Usage

```terraform
data "alicloud_ots_search_indexes" "search_index_ds" {
  instance_name = "sample-instance"
  table_name    = "sample-table"
  name_regex    = "sample-search-index"
  output_file   = "search-indexes.txt"
}

output "first_search_index_id" {
  value = "${data.alicloud_ots_search_indexes.search_index_ds.indexes.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `instance_name` - (Required, String) The name of OTS instance.
* `table_name` - (Required, String) The name of OTS table.
* `ids` - (Optional, Computed, List) A list of search index IDs.
* `name_regex` - (Optional, String) A regex string to filter results by search index name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of search index IDs.
* `names` - (List) A list of search index  names.
* `indexes` - A list of indexes.

---

### `indexes`

The indexes supports the following attributes:

* `id` - (String) The resource ID. The value is `<instance_name>:<table_name>:<indexName>:<indexType>`.
* `instance_name` - (String) The OTS instance name.
* `table_name` - (String) The table name of the OTS which could not be changed.
* `index_name` - (String) The index name of the OTS Table which could not be changed.
* `create_time` - (Int) The creation time of the index.
* `time_to_live` - (Int) TTL of index.
* `sync_phase` - (String) The synchronization state of the index.
* `current_sync_timestamp` - (Int) Timestamp for sync phase.
* `storage_size` - (Int) Storage space occupied by index.
* `row_count` - (Int) The number of rows of data for index.
* `reserved_read_cu` - (Int) Reserve related resources for the index.
* `metering_last_update_time` - (Int) Last update time for metering data.
* `schema` - (String) JSON representation of the schema of index.
