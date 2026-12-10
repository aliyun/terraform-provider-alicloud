---
subcategory: "Apsara File Storage for HDFS (DFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dfs_access_groups"
sidebar_current: "docs-alicloud-datasource-dfs-access-groups"
description: |-
  Provides a list of Apsara File Storage for HDFS Access Groups to the user.
---

# alicloud_dfs_access_groups

This data source provides the Apsara File Storage for HDFS Access Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dfs_access_groups" "ids" {
  ids = ["example_id"]
}
output "dfs_access_group_id_1" {
  value = data.alicloud_dfs_access_groups.ids.groups.0.id
}

data "alicloud_dfs_access_groups" "nameRegex" {
  name_regex = "^my-AccessGroup"
}
output "dfs_access_group_id_2" {
  value = data.alicloud_dfs_access_groups.nameRegex.groups.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Access Group IDs.
* `limit` - (Optional, Int) The number of Access Groups to return.
* `name_regex` - (Optional, String) A regex string to filter results by Access Group name.
* `order_by` - (Optional, String) The field that sorts the Access Groups. Valid values: `CreateTime`, `AccessGroupName`.
* `order_type` - (Optional, String) The sort order. Valid values: `ASC`, `DESC`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `start_offset` - (Optional, Int) The start offset of the Access Groups list.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Access Group names.
* `groups` - A list of Dfs Access Groups.

---

### `groups`

The groups supports the following attributes:

* `access_group_id` - (String) The length of `description` does not exceed 100 bytes.
* `access_group_name` - (String) The Name of Access Group. The length Of `access_group_name` does not exceed 100 bytes.
* `create_time` - (String) The CreateTime of Access Group.
* `description` - (String) The Description of Access Group. The length Of `description` does not exceed 100 bytes.
* `id` - (String) The ID of the Access Group.
* `mount_point_count` - (Int) The Number of attached mountpoint.
* `network_type` - (String) The NetworkType of Access Group. Valid values: `VPC`.
* `rule_count` - (Int) The Number of access rule.
