---
subcategory: "Apsara File Storage for HDFS (DFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dfs_file_systems"
sidebar_current: "docs-alicloud-datasource-dfs-file-systems"
description: |-
  Provides a list of Dfs File Systems to the user.
---

# alicloud_dfs_file_systems

This data source provides the Dfs File Systems of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dfs_file_systems" "ids" {
  ids = ["example_id"]
}
output "dfs_file_system_id_1" {
  value = data.alicloud_dfs_file_systems.ids.systems.0.id
}

data "alicloud_dfs_file_systems" "nameRegex" {
  name_regex = "^my-FileSystem"
}
output "dfs_file_system_id_2" {
  value = data.alicloud_dfs_file_systems.nameRegex.systems.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of File System IDs.
* `name_regex` - (Optional, String) A regex string to filter results by File System name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of File System names.
* `systems` - A list of Dfs File Systems.

---

### `systems`

The systems supports the following attributes:

* `create_time` - (String) The creation time of the File system.
* `description` - (String) The description of the File system.
* `file_system_id` - (String) The ID of the File System.
* `file_system_name` - (String) The name of the File system.
* `id` - (String) The ID of the File System.
* `mount_point_count` - (Int) The number of Mount points.
* `number_of_directories` - (Int) The number of directories.
* `number_of_files` - (Int) The number of files.
* `protocol_type` - (String) The protocol type. Valid values: `HDFS`.
* `provisioned_throughput_in_mi_bps` - (Int) The preset throughput of the File system. Valid values: `1` to `1024`, Unit: MB/s.
* `space_capacity` - (Int) The capacity budget of the File system.
* `storage_package_id` - (String) Storage package Id.
* `storage_type` - (String) The storage specifications of the File system. Valid values: `PERFORMANCE`, `STANDARD`.
* `throughput_mode` - (String) The throughput mode of the File system. Valid values: `Provisioned`, `Standard`.
* `used_space_size` - (Float) The used space of the File system.
* `zone_id` - (String) The zone ID of the File system.
