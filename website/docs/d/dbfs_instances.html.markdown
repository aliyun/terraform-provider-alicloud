---
subcategory: "Database File System (DBFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dbfs_instances"
sidebar_current: "docs-alicloud-datasource-dbfs-instances"
description: |-
  Provides a list of DBFS Instances to the user.
---

# alicloud_dbfs_instances

-> **DEPRECATED:** This data source has been deprecated since v1.279.0 and will be removed in the future. See: [DBFS](https://www.alibabacloud.com/help/en/dbfs/).

This data source provides the DBFS Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.136.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_dbfs_instances" "ids" {
  ids = ["example_id"]
}
output "dbfs_instance_id_1" {
  value = data.alicloud_dbfs_instances.ids.instances.0.id
}

data "alicloud_dbfs_instances" "nameRegex" {
  name_regex = "^my-Instance"
}
output "dbfs_instance_id_2" {
  value = data.alicloud_dbfs_instances.nameRegex.instances.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Instance name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) Database file system state. Valid values: `attached`, `attaching`, `creating`, `deleted`, `deleting`, `detaching`, `resizing`, `snapshotting`, `unattached`, `upgrading`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Instance names.
* `instances` - A list of DBFS Instances.

---

### `instances`

The instances supports the following attributes:

* `attach_node_number` - (Int) the number of nodes of the Database file system.
* `category` -  (String) The type of the Database file system. Valid values: `standard`.
* `create_time` - (String) The create time of the Database file system.
* `dbfs_cluster_id` - (String) The cluster ID of the Database file system.
* `ecs_list` - The collection of ECS instances mounted to the Database file system.
* `enable_raid` - (Bool) Whether to create the Database file system in RAID way. Valid values : `true` anf `false`.
* `encryption` - (Bool) Whether to encrypt the Database file system. Valid values: `true` and `false`.
* `id` - (String) The ID of the Instance.
* `instance_id` -  (String) The ID of the Database File System
* `instance_name` - (String) The name of the Database file system.
* `kms_key_id` - (String) The KMS key ID of the Database file system used. This parameter is valid When `encryption` parameter is set to `true`.
* `payment_type` - (String) Thr payment type of the Database file system. Valid value: `PayAsYouGo`.
* `performance_level` - (String) The performance level of the Database file system. Valid values: `PL0`, `PL1`, `PL2`, `PL3`.
* `raid_stripe_unit_number` - (String) The number of strip . When `enable_raid` parameter is set to `true` will transfer. This parameter is valid When `enable_raid` parameter is set to `true`.
* `size` - (Int) The size Of the Database file system. Unit: GiB.
* `status` - (String) The status of the Database file system.
* `zone_id` - (String) The Zone ID of the Database file system.

---

### `instances-ecs_list`

The ecs_list supports the following attributes:

* `ecs_id` - (String) The ID of the ECS instance.
