---
subcategory: "Tair (Redis OSS-Compatible) and Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_parameter_groups"
description: |-
  Provides a list of KVStore (Redis) parameter groups to the user.
---

# alicloud_kvstore_parameter_groups

This data source provides the KVStore (Redis) parameter groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_kvstore_parameter_groups" "example" {
  db_type        = "redis"
  engine_version = "5.0"
  enable_details = true
}

output "parameter_group_ids" {
  value = data.alicloud_kvstore_parameter_groups.example.ids
}
```

## Argument Reference

The following arguments are supported:

* `db_type` - (Optional, String) The engine type used to filter results. Valid values: `redis`, `tair_pena` and `tair_pdb`. The filter is also applied by the provider after the server returns the groups.
* `enable_details` - (Optional, Bool) Whether to query the parameter list of every matched group via DescribeParameterGroup. Defaults to `false`.
* `engine_version` - (Optional, String) The engine version used to filter results, for example `5.0`. The filter is also applied by the provider after the server returns the groups.
* `ids` - (Optional, List) A list of parameter group IDs.
* `name_regex` - (Optional, String) A regex string to apply to the parameter group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, which is derived from the query condition.
* `ids` - (List) A list of parameter group IDs.
* `names` - (List) A list of parameter group names.
* `groups` - (List) A list of parameter groups. See [`groups`](#groups) below.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) The ID of the parameter group. Same as `parameter_group_id`.
* `parameter_group_id` - (String) The ID of the parameter group.
* `parameter_group_name` - (String) The name of the parameter group.
* `parameter_group_desc` - (String) The description of the parameter group.
* `category` - (String) The category of the parameter group. Valid values: `standard` and `enterprise`.
* `engine` - (String) The engine type of the parameter group.
* `engine_version` - (String) The engine version of the parameter group, for example `5.0`.
* `created` - (String) The creation time of the parameter group.
* `modified` - (String) The most recent modification time of the parameter group.
* `param_detail` - (List) The parameter list of the group, only populated when `enable_details` is set. See [`param_detail`](#groups-param_detail) below.

---

### `groups-param_detail`

The param_detail supports the following attributes:

* `param_name` - (String) The name of the parameter.
* `param_value` - (String) The value of the parameter.
