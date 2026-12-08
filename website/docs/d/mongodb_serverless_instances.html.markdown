---
subcategory: "MongoDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_mongodb_serverless_instances"
sidebar_current: "docs-alicloud-datasource-mongodb-serverless-instances"
description: |-
  Provides a list of Mongodb Serverless Instances to the user.
---

# alicloud_mongodb_serverless_instances

This data source provides the Mongodb Serverless Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.148.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_mongodb_serverless_instances" "example" {
  ids                     = ["example_value"]
  db_instance_class       = "example_value"
  db_instance_description = "example_value"
  network_type            = "VPC"
  resource_group_id       = "example_value"
  status                  = "Running"
  vpc_id                  = "example_value"
  vswitch_id              = "example_value"
  zone_id                 = "example_value"
  tags = {
    Created = "MongodbServerlessInstance"
    For     = "TF"
  }
}
output "mongodb_serverless_instance_id_1" {
  value = data.alicloud_mongodb_serverless_instances.example.instances.0.id
}

```

## Argument Reference

The following arguments are supported:

* `db_instance_class` - (Optional, String) The db instance class.
* `db_instance_description` - (Optional, String) The db instance description.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Serverless Instance IDs.
* `network_type` - (Optional, String) The network type of the instance. Valid values: `Classic` or `VPC`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `status` - (Optional, String) The instance status. Valid values: `Creating`, `DBInstanceClassChanging`, `DBInstanceNetTypeChanging`, `Deleting`, `EngineVersionUpgrading`, `GuardSwitching`, `HASwitching`, `Importing`, `ImportingFromOthers`, `LinkSwitching`, `MinorVersionUpgrading`, `NodeCreating`, `NodeDeleting`, `Rebooting`, `Restoring`, `Running`, `SSLModifying`, `TDEModifying`, `TempDBInstanceCreating`, `Transing`, `TransingToOthers`, `released`.
* `vpc_id` - (Optional, String) The ID of the VPC network.
* `vswitch_id` - (Optional, String) The id of the vswitch.
* `zone_id` - (Optional, String) The ID of the zone.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instances` - A list of Mongodb Serverless Instances.

---

### `instances`

The instances supports the following attributes:

* `capacity_unit` - (Int) The read/write throughput consumed by the instance.
* `payment_type` - (String) The Payment type of the instance.
* `db_instance_class` - (String) The db instance class.
* `db_instance_description` - (String) The db instance description.
* `db_instance_id` - (String) The db instance id.
* `db_instance_release_protection` - (Bool) The db instance release protection.
* `db_instance_storage` - (Int) The db instance storage.
* `engine` - (String) The database engine of the instance.
* `engine_version` - (String) The database version number. Valid values: `4.2`.
* `expire_time` - (String) The time when the subscription instance expires. The time is in the `yyyy-MM-ddTHH:mmZ` format. The time is displayed in UTC.
* `id` - (String) The ID of the Serverless Instance.
* `kind_code` - (String) Indicates the type of the instance. Valid values: `0`: physical machine. `1`: ECS. `2`: DOCKER. `18`: k8s new architecture instance.
* `lock_mode` - (String) The locked status of the instance.
* `maintain_end_time` - (String) The start time of the maintenance window. The time is in the `HH:mmZ` format. The time is displayed in UTC.
* `maintain_start_time` - (String) The end time of the maintenance window. The time is in the `HH:mmZ` format. The time is displayed in UTC.
* `max_connections` - (Int) Instance maximum connections.
* `max_iops` - (Int) The maximum IOPS of the instance.
* `network_type` - (String) The network type of the instance.
* `protocol_type` - (String) The access protocol type of the instance. Valid values: `mongodb`, `dynamodb`.
* `resource_group_id` - (String) The ID of the resource group.
* `security_ip_groups` - The security ip list.
* `status` - (String) The status of the instance.
* `storage_engine` - (String) The storage engine used by the instance.
* `tags` - (Map) The tag of the resource.
* `vpc_auth_mode` - (String) Intranet secret free access mode.
* `vpc_id` - (String) The ID of the VPC network.
* `vswitch_id` - (String) The id of the vswitch.
* `zone_id` - (String) The ID of the zone.

---

### `instances-security_ip_groups`

The security_ip_groups supports the following attributes:

* `security_ip_group_attribute` - (String) The attribute of the IP whitelist. This parameter is empty by default.
* `security_ip_group_name` - (String) The name of the IP whitelist.
* `security_ip_list` - (String) The IP addresses in the whitelist.
