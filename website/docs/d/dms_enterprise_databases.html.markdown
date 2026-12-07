---
subcategory: "DMS Enterprise"
layout: "alicloud"
page_title: "Alicloud: alicloud_dms_enterprise_databases"
sidebar_current: "docs-alicloud-datasource-dms-enterprise-databases"
description: |-
  Provides a list of DMS Enterprise Database owned by an Alibaba Cloud account.
---

# alicloud_dms_enterprise_databases

This data source provides DMS Enterprise Database available to the user. [What is Database](https://www.alibabacloud.com/help/en/dms/developer-reference/api-dms-enterprise-2018-11-01-listdatabases).

-> **NOTE:** Available since v1.195.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dms_enterprise_databases" "default" {
  name_regex  = "test2"
  instance_id = "2195118"
}

output "alicloud_dms_enterprise_database_example_id" {
  value = data.alicloud_dms_enterprise_databases.default.databases.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Database IDs.
* `name_regex` - (Optional, String) A regex string to filter the results by the database Schema Name.
* `instance_id` - (Required, String) The instance ID of the target database.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Database IDs.
* `databases` - A list of Database Entries.

---

### `databases`

The databases supports the following attributes:

* `id` - (String) The Database ID, same value as `database_id`.
* `catalog_name` - (String) The name of the Database Directory.> PG Series databases will display the database name.
* `database_id` - (String) The ID of the physical library.
* `db_type` - (String) Database type.
* `dba_id` - (String) The DBA user ID of the target database.
* `dba_name` - (String) The DBA nickname of the target Library.
* `encoding` - (String) Database encoding.
* `env_type` - (String) The environment type of the database.
* `host` - (String) The database connection address.
* `instance_id` - (String) The instance ID of the target database.
* `owner_id_list` - (List) Library Owner User ID list.
* `owner_name_list` - (List) Library Owner nickname list.
* `port` - (Int) The connection port of the database.
* `schema_name` - (String) The name of the database.> PG Series databases will display schema names.
* `search_name` - (String) Library search name.
* `sid` - (String) Database SID.> only Oracle Database Display.
* `state` - (String) Library status, value description:-**NORMAL**: NORMAL-**DISABLE**: Disabled-**OFFLINE**: OFFLINE-**NOT_EXIST**: does not exist
