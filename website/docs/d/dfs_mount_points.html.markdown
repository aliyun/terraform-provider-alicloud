---
subcategory: "Apsara File Storage for HDFS (DFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dfs_mount_points"
sidebar_current: "docs-alicloud-datasource-dfs-mount-points"
description: |-
  Provides a list of Dfs Mount Points to the user.
---

# alicloud_dfs_mount_points

This data source provides the Dfs Mount Points of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dfs_mount_points" "ids" {
  file_system_id = "example_value"
  ids            = ["example_value-1", "example_value-2"]
}
output "dfs_mount_point_id_1" {
  value = data.alicloud_dfs_mount_points.ids.points.0.id
}

```

## Argument Reference

The following arguments are supported:

* `file_system_id` - (Required, String) The ID of the File System.
* `ids` - (Optional, Computed, List)  A list of Mount Point IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the Mount Point. Valid values: `Active`, `Inactive`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `points` - A list of Dfs Mount Points.

---

### `points`

The points supports the following attributes:

* `access_group_id` - (String) The ID of the Access Group.
* `create_time` - (String) The created time of the Mount Point.
* `description` - (String) The description of the Mount Point.
* `file_system_id` - (String) The ID of the File System.
* `id` - (String) The ID of the Mount Point.
* `mount_point_domain` - (String) The domain name of the Mount Point.
* `mount_point_id` - (String) The ID of the Mount Point.
* `network_type` - (String) The network type of the Mount Point. Valid values: `VPC`.
* `status` - (String) The status of the Mount Point. Valid values: `Active`, `Inactive`.
* `vpc_id` - (String) The ID of the VPC network.
* `vswitch_id` - (String) The vswitch id.
