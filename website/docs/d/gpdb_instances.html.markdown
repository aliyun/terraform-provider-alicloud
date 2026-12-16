---
subcategory: "AnalyticDB for PostgreSQL (GPDB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_gpdb_instances"
sidebar_current: "docs-alicloud-datasource-gpdb-instances"
description: |-
  Provides a collection of AnalyticDB for PostgreSQL instances according to the specified filters.
---

# alicloud_gpdb_instances

This data source provides the AnalyticDB for PostgreSQL instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.47.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_gpdb_instances" "ids" {}
output "gpdb_db_instance_id_1" {
  value = data.alicloud_gpdb_instances.ids.instances.0.id
}

```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to apply to the instance name.
* `availability_zone` - (Optional, String) Instance availability zone.
* `vswitch_id` - (Optional, String) Used to retrieve instances belong to specified `vswitch` resources.
* `db_instance_categories` - (Optional, String) The db instance categories.
* `db_instance_modes` - (Optional, String) The DB instance modes. Supported values:
  - `serverless`: Serverless version.
  - `storageelastic`: Storage elastic mode.
  - `classic`: Storage reserved mode.
* `description` - (Optional, String) The description of the instance.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of DB Instance IDs.
* `instance_network_type` - (Optional, String) The network type of the instance. Supported values:
  - `VPC`: Virtual Private Cloud.
  - `Classic`: Classic network.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the enterprise resource group to which the instance belongs.
* `status` - (Optional, String) The status of the instance. Valid values: `Creating`, `DBInstanceClassChanging`, `DBInstanceNetTypeChanging`, `Deleting`, `EngineVersionUpgrading`, `GuardDBInstanceCreating`, `GuardSwitching`, `Importing`, `ImportingFromOtherInstance`, `Rebooting`, `Restoring`, `Running`, `Transfering`, `TransferingToOtherInstance`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) The ids list of AnalyticDB for PostgreSQL instances.
* `names` - (List) The names list of AnalyticDB for PostgreSQL instance.
* `instances` - A list of Gpdb Db Instances.

---

### `instances`

The instances supports the following attributes:

* `connection_string` - (String) The endpoint of the instance.
* `cpu_cores` - (String) The number of CPU cores of the computing node. Unit: Core.
* `create_time` - (String) The time when the instance was created. The time is in the YYYY-MM-DDThh:mm:ssZ format, such as 2011-05-30T12:11:4Z.
* `creation_time` - (String) The time when the instance was created.
* `charge_type` - (String) The billing method of the instance.
* `db_instance_category` - (String) The db instance category. Valid values: `HighAvailability`, `Basic`.
* `db_instance_class` - (String) The db instance class.
* `db_instance_id` - (String) The db instance id.
* `db_instance_mode` - (String) The db instance mode. Valid values: `StorageElastic`, `Serverless`, `Classic`.
* `db_instance_net_type` - (String) The network interface type of the instance. Valid values: `0` (public network), `1` (internal network), `2` (VPC).
* `description` - (String) The description of the instance.
* `engine` - (String) The database engine used by the instance.
* `engine_version` - (String) The version of the database engine used by the instance.
* `expire_time` - (String) The expiration time of the instance. The time is in the YYYY-MM-DDThh:mm:ssZ format. This parameter is empty for pay-as-you-go instances.
* `id` - (String) The ID of the db Instance.
* `instance_network_type` - (String) The network type of the instance.
* `instance_deploy_type` - (String) The deployment type of the instance.
* `lock_mode` - (String) The lock mode of the instance. Valid values: `Unlock`, `ManualLock`, `LockByExpiration`, `LockByRestoration`, `LockByDiskQuota`, `LockReadInstanceByDiskQuota`.
* `lock_reason` - (String) The reason why the instance is locked.
* `ip_whitelist` - The ip whitelist.
* `maintain_end_time` - (String) The end time of the maintenance window for the instance.
* `maintain_start_time` - (String) The start time of the maintenance window for the instance.
* `master_node_num` - (String) The number of Master nodes. Valid values: `1` to `2`. if it is not filled in, the default value is 1 Master node.
* `memory_size` - (String) The memory size of the compute node.
* `payment_type` - (String) The billing method of the instance. Valid values: `Subscription`, `PayAsYouGo`.
* `seg_node_num` - (String) Calculate the number of nodes. The value range of the high-availability version of the storage elastic mode is 4 to 512, and the value must be a multiple of 4. The value range of the basic version of the storage elastic mode is 2 to 512, and the value must be a multiple of 2. The-Serverless version has a value range of 2 to 512. The value must be a multiple of 2.
* `status` - (String) The status of the instance. Valid values: `Creating`, `DBInstanceClassChanging`, `DBInstanceNetTypeChanging`, `Deleting`, `EngineVersionUpgrading`, `GuardDBInstanceCreating`, `GuardSwitching`, `Importing`, `ImportingFromOtherInstance`, `Rebooting`, `Restoring`, `Running`, `Transfering`, `TransferingToOtherInstance`.
* `storage_size` - (Int) The storage capacity. Unit: GB. Value: `50` to `4000`.
* `storage_type` - (String) The type of disks. Valid values: `cloud_essd`, `cloud_efficiency`.
* `tags` - (Map) The tags of the instance.
* `vpc_id` - (String) The ID of the VPC.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The zone ID of the instance.
* `region_id` - (String) Region ID the instance belongs to.
* `availability_zone` - (String) The ID of the availability zone.

---

### `instances-ip_whitelist`

The ip_whitelist supports the following attributes:

* `ip_group_attribute` - (String) The value of this parameter is empty by default. The attribute of the whitelist group. The console does not display the whitelist group whose value of this parameter is hidden.
* `ip_group_name` - (String) IP whitelist group name.
* `security_ip_list` - (String) List of IP addresses allowed to access all databases of an instance. The list contains up to 1,000 IP addresses, separated by commas. Supported formats include 0.0.0.0/0, 10.23.12.24 (IP), and 10.23.12.24/24 (Classless Inter-Domain Routing (CIDR) mode. /24 represents the length of the prefix in an IP address. The range of the prefix length is [1,32]). System default to `["127.0.0.1"]`.
