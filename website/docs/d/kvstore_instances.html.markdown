---
subcategory: "Tair (Redis OSS-Compatible) And Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_instances"
sidebar_current: "docs-alicloud-datasource-kvstore-instances"
description: |-
  Provides a list of Tair (Redis OSS-Compatible) And Memcache (KVStore) Instances to the user.
---

# alicloud_kvstore_instances

This data source provides the Tair (Redis OSS-Compatible) And Memcache (KVStore) Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.15.0.

## Example Usage

```terraform
data "alicloud_kvstore_instances" "default" {
  name_regex = "testname"
}
output "first_instance_name" {
  value = data.alicloud_kvstore_instances.default.instances.0.name
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to apply to the instance name.
* `ids` - (Optional, Computed, List, Available since v1.52.2) A list of KVStore DBInstance IDs.
* `instance_type` - (Optional, String) The engine type of the KVStore DBInstance. Options are `Memcache`, and `Redis`. If no value is specified, all types are returned.
* `status` - (Optional, String) The status of the KVStore DBInstance. Valid values: `Changing`, `CleaningUpExpiredData`, `Creating`, `Flushing`, `HASwitching`, `Inactive`, `MajorVersionUpgrading`, `Migrating`, `NetworkModifying`, `Normal`, `Rebooting`, `SSLModifying`, `Transforming`, `ZoneMigrating`.
* `instance_class` - (Optional, String) Type of the applied Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance. For more information, see [Instance type table](https://help.aliyun.com/zh/redis/developer-reference/instance-types).
* `vpc_id` - (Optional, String) Used to retrieve instances belong to specified VPC.
* `vswitch_id` - (Optional, String) Used to retrieve instances belong to specified `vswitch` resources.
* `tags` - (Optional, Map) Query the instance bound to the tag. The format of the incoming value is `json` string, including `TagKey` and `TagValue`. `TagKey` cannot be null, and `TagValue` can be empty. Format example `{"key1":"value1"}`.
* `architecture_type` - (Optional, String, Available since v1.101.0) The type of the architecture. Valid values: `cluster`, `standard` and `SplitRW`.
* `edition_type` - (Optional, String, Available since v1.101.0) Used to retrieve instances belong to specified `vswitch` resources.  Valid values: `Enterprise`, `Community`.
* `engine_version` - (Optional, String, Available since v1.101.0) The engine version. Valid values: `2.8`, `4.0`, `5.0`, `6.0`, `7.0`.
* `expired` - (Optional, String, Available since v1.101.0) The expiration status of the instance.
* `global_instance` - (Optional, Bool, Available since v1.101.0) Whether to create a distributed cache.
* `network_type` - (Optional, String, Available since v1.101.0) The type of the network. Valid values: `CLASSIC`, `VPC`.
* `payment_type` - (Optional, String, Available since v1.101.0) The payment type. Valid values: `PostPaid`, `PrePaid`.
* `resource_group_id` - (Optional, String, Available since v1.101.0) The ID of the resource group.
* `search_key` - (Optional, String, Available since v1.101.0) The name of the instance.
* `zone_id` - (Optional, String, Available since v1.101.0) The ID of the zone.
* `enable_details` - (Optional, Bool, Available since v1.101.0) Default to `false`. Set it to true can output more details.
* `output_file` - (Optional, String) The name of file that can save the collection of instances after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of KVStore Instance IDs.
* `names` - (List) A list of KVStore Instance names.
* `instances` - A list of KVStore Instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the instance.
* `name` - (String) It has been deprecated from provider version 1.101.0 and `db_instance_name` instead.
* `db_instance_name` - (String) The name of the instance.
* `charge_type` - (String) It has been deprecated from provider version 1.101.0 and `payment_type` instead.
* `payment_type` - (String) Billing method. Valid Values: `PostPaid` for  Pay-As-You-Go and `PrePaid` for subscription.
* `expire_time` - (String) It has been deprecated from provider version 1.101.0 and `end_time` instead.
* `end_time` - (String) Expiration time. Pay-As-You-Go instances are never expire.
* `availability_zone` - (String) It has been deprecated from provider version 1.101.0 and `zone_id` instead.
* `zone_id` - (String) The ID of zone.
* `connections` - (Int) IIt has been deprecated from provider version 1.101.0 and `max_connections` instead.
* `max_connections` - (Int) Instance connection quantity limit. Unit: count.
* `status` - (String) Status of the instance.
* `instance_type` - (String) Database type. Valid Values: `Memcache`, `Redis`. If no value is specified, all types are returned.
* `instance_class`- (String) Type of the applied Tair (Redis OSS-Compatible) And Memcached (KVStore) Classic Instance. For more information, see [Instance type table](https://www.alibabacloud.com/help/en/redis/product-overview/overview-4).
* `vpc_id` - (String) VPC ID the instance belongs to.
* `vswitch_id` - (String) VSwitch ID the instance belongs to.
* `private_ip` - (String) Private IP address of the instance.
* `capacity` - (Int) Capacity of the applied Tair (Redis OSS-Compatible) And Memcached (KVStore) Classic Instance. Unit: MB.
* `bandwidth` - (Int) Instance bandwidth limit. Unit: Mbit/s.
* `config` - (Map) The parameter configuration of the instance.
* `connection_mode` - (String) The connection mode of the instance.
* `db_instance_id` - (String) The ID of the instance.
* `destroy_time` - (String) The time when the instance was destroyed.
* `engine_version` - (String) The engine version of the instance.
* `has_renew_change_order` - (Bool) Indicates whether there was an order of renewal with configuration change that had not taken effect.
* `is_rds` - (Bool) Indicates whether the instance is managed by Relational Database Service (RDS).
* `network_type` - (String) The network type of the instance.
* `node_type` - (String) The node type of the instance.
* `package_type` - (String) The type of the package.
* `port` - (Int) The service port of the instance.
* `qps` - (Int) The queries per second (QPS) supported by the instance.
* `replacate_id` - (String) The logical ID of the replica instance.
* `vpc_cloud_instance_id` - (String) Connection port of the instance.
* `region_id` - (String) Region ID the instance belongs to.
* `create_time` - (String) Creation time of the instance.
* `user_name` - (String) The username of the instance.
* `connection_domain` - (String) Instance connection domain (only Intranet access supported).
* `secondary_zone_id` - (String) The ID of the secondary zone to which you want to migrate the Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance.
* `maintain_start_time` - (String) The start time of the maintenance window. The time is in the HH:mmZ format. The time is displayed in UTC.
* `maintain_end_time` - (String) The end time of the maintenance window. The time is in the HH:mmZ format. The time is displayed in UTC.
* `security_ips` - (List) The IP addresses in the whitelist.
* `instance_release_protection` - (Bool) Indicates whether the release protection feature is enabled for the instance.
* `security_group_id` - (String) The ID of the security group associated with the instance.
* `security_ip_group_attribute` - (String) By default, this parameter is left empty. The attribute of the whitelist. The console does not display the whitelist whose value of this parameter is hidden
* `security_ip_group_name` - (String) The name of the IP address whitelist.
* `resource_group_id` - (String) The ID of the resource group to which the instance belongs.
* `vpc_auth_mode` - (String) Indicates whether password authentication is enabled. Valid values: `Open`, `Close`.
* `auto_renew_period` - (Int) The duration for which the instance is automatically renewed. Unit: months.
* `auto_renew` - (Bool) Indicates whether auto-renewal is enabled for the instance.
* `ssl_enable` - (String) Indicates whether SSL encryption is enabled.
* `architecture_type` - (String) The architecture type of the instance.
* `search_key` - (String) The keyword used for fuzzy search. The keyword can be based on an instance name or an instance ID.
* `tags` - (Map) A mapping of tags to assign to the resource.
