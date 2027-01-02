---
subcategory: "Tair (Redis OSS-Compatible) and Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_redis_tair_instance"
description: |-
  Provides a Alicloud Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair Instance resource.
---

# alicloud_redis_tair_instance

Provides a Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair Instance resource.

Describe the creation, deletion and query of tair instances.

For information about Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair Instance and how to use it, see [What is Tair Instance](https://www.alibabacloud.com/help/en/redis/developer-reference/api-r-kvstore-2015-01-01-createtairinstance-redis).

-> **NOTE:** Available since v1.206.0.

-> **NOTE:** Destroying a `Subscription` instance fails with an error since v1.294.0. To destroy it, convert the instance to `PayAsYouGo` by setting `payment_type = "PayAsYouGo"` and re-applying, set `force_delete = true` to convert it automatically before deletion (available since v2.9.0), or unsubscribe it in the Alibaba Cloud console. To remove the instance from the state only, run `terraform state rm`.

-> **NOTE:** Refreshing an instance calls the `DescribeRoleZoneInfo` operation to read the additional bandwidth purchased for its data shards, so the RAM policy used by Terraform must allow `kvstore:DescribeRoleZoneInfo` in addition to the instance query permissions.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_redis_tair_instance&exampleId=79dbf80c-54c1-f76e-b6f6-2ca88e754f9e6340165c&activeTab=example&spm=docs.r.redis_tair_instance.0.79dbf80c54&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "tf-example"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "Tair_rdb"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_redis_tair_instance" "default" {
  payment_type       = "PayAsYouGo"
  instance_type      = "tair_rdb"
  zone_id            = data.alicloud_kvstore_zones.default.zones.0.id
  instance_class     = "tair.rdb.2g"
  shard_count        = "2"
  vswitch_id         = alicloud_vswitch.default.id
  vpc_id             = alicloud_vpc.default.id
  tair_instance_name = var.name
  backup_time        = "02:00Z-03:00Z"
  backup_period      = ["Monday", "Tuesday"]
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_redis_tair_instance&spm=docs.r.redis_tair_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `additional_bandwidth` - (Optional, Computed, Set, Available since v2.2.0) The additional bandwidth to add to each data shard of the instance. Unit: MB/s. Setting this block adjusts the shard bandwidth to the specification default plus the configured value, which also changes the total `bandwidth` of the instance. See [`additional_bandwidth`](#additional_bandwidth) below.

  -> **NOTE:** The purchased bandwidth is read back from the `DescribeRoleZoneInfo` API as each data node's `CurrentBandWidth` minus its `DefaultBandWidth` (the specification default) for the shards managed by this resource, so bandwidth changed outside Terraform is detected on refresh. Removing a block does not release the purchased bandwidth of that shard; set its `bandwidth` to `0` explicitly to release it. **NOTE:** The additional bandwidth is purchased for a limited order duration (the API default is 1 day) and must be renewed with the `RenewAdditionalBandwidth` operation before it expires; this resource does not manage the renewal or the order duration. The additional bandwidth is charged on a pay-as-you-go basis.
* `bandwidth_burst` - (Optional, Bool, Available since v2.2.0) Specifies whether to enable Elastic Burst for the instance. After it is enabled, the instance can temporarily burst beyond the default bandwidth limit during bandwidth auto scaling.

  -> **NOTE:** This attribute is write-only and cannot be read back; Terraform keeps the configured value in the state.
* `auto_renew` - (Optional, String) Specifies whether to enable auto-renewal for the instance. Defaults to `false`. Valid values: `true`(enables auto-renewal), false(disables auto-renewal).
* `auto_renew_period` - (Optional, String) The subscription duration that is supported by auto-renewal. Unit: months. Valid values: `1`, `2`, `3`, `6`, and `12`. This parameter is required only if the AutoRenew parameter is set to true.
* `auto_use_coupon` - (Optional, Bool, Available since v2.9.0) Specifies whether to use a coupon when the instance is created. Defaults to `false`. This argument cannot be read back after import and takes effect only when the instance is created.
* `backup_id` - (Optional, String, Available since v1.233.1) You can set the BackupId parameter to the backup set ID of the source instance. The system uses the data stored in the backup set to create an instance. You can call the DescribeBackups operation to query backup set IDs. If the source instance is a cluster instance, set the BackupId parameter to the backup set IDs of all shards of the source instance, separated by commas (,).

  If your instance is a cloud-native cluster instance, we recommend that you use DescribeClusterBackupList to query the backup set ID of the cluster instance. Then, set the ClusterBackupId request parameter to the backup set ID to clone the cluster instance. This eliminates the need to specify the backup set ID of each shard.
* `backup_period` - (Optional, Computed, Set, Available since v2.7.0) Backup period. Valid values: `Monday`, `Tuesday`, `Wednesday`, `Thursday`, `Friday`, `Saturday`, `Sunday`. This parameter must be specified together with `backup_time`.
* `backup_time` - (Optional, Computed, String, Available since v2.7.0) Backup time. The format is `HH:mmZ-HH:mmZ` (UTC), such as `07:00Z-08:00Z`. The start and end times must be on the hour, and the interval between them must be 1 hour. This parameter must be specified together with `backup_period`.
* `cluster_backup_id` - (Optional, String, Available since v1.224.0) This parameter is supported for specific new cluster instances. You can query the backup set ID by calling the DescribeClusterBackupList operation. If this parameter is supported, you can specify the backup set ID. In this case, you do not need to specify the BackupId parameter. If this parameter is not supported, set the BackupId parameter to the IDs of backup sets in all shards of the source instance, separated by commas (,).
* `config` - (Optional, Computed, MapString) The configuration of the Tair (Redis OSS-Compatible) instance. It is a map of Redis configuration parameters, such as `maxmemory-policy` and `appendonly`. Available parameters can refer to the latest docs [Instance configurations table](https://www.alibabacloud.com/help/en/redis/user-guide/supported-parameters). This attribute is applied via the `ModifyInstanceConfig` API and only takes effect when the instance is in the running state, so it is recommended to set or update it after the instance is created.
* `connection_string_prefix` - (Optional, String, Available since v1.235.0) The prefix of the endpoint the instance, which must consist of lowercase letters and numbers and start with a lowercase letter.
* `coupon_no` - (Optional, String, Available since v2.9.0) The coupon code used when the instance is created, its specification is changed, or its billing method is converted. When omitted, the corresponding API uses its own service-side default. This argument cannot be read back after import.
* `effective_time` - (Optional, String) The time when to change the configurations. Defaults to `Immediately`. Valid values: `Immediately`, `MaintainTime`. When `MaintainTime` is set, the provider waits only for order completion; target attributes can retain their previous values until the maintenance window, so subsequent plans can continue to show the same change. Avoid reapplying the change before the maintenance window to prevent duplicate orders.
* `encryption_key` - (Optional, String, Available since v1.273.0) The custom key ID. You can call [DescribeEncryptionKeyList](https://help.aliyun.com/document_detail/473860.html) to obtain it.

  -> **NOTE:**  * If this parameter is not specified, a key is automatically generated by [Key Management Service](https://help.aliyun.com/document_detail/28935.html).

  -> **NOTE:**  * To create a custom key, you can call the [CreateKey](https://help.aliyun.com/document_detail/28947.html) operation of Key Management Service.

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.

* `encryption_name` - (Optional, String, Available since v1.273.0) The encryption algorithm. The default value is AES-CTR-256.

  -> **NOTE:**  This parameter is available only when the `TDEStatus` parameter is set to `Enabled`.

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.
* `engine_version` - (Optional, Computed, String) The database version. Defaults to `1.0`. The valid values depend on the Tair instance series:
  - `tair_rdb`: Tair memory-enhanced instances are compatible with Redis 5.0, Redis 6.0, and Redis 7.0. Set the value to `5.0`, `6.0`, or `7.0`.
  - `tair_scm`: Tair persistent memory-optimized instances are compatible with Redis 6.0. Set the value to `1.0`.
  - `tair_essd`: Tair disk-based instances (ESSD/SSD) are compatible with Redis 6.0. Set the value to `1.0` to create an ESSD-based instance or `2.0` to create an SSD-based instance.
* `force_upgrade` - (Optional, Bool) Specifies whether to forcefully change the configurations of the instance. Defaults to `true`. Valid values: `false` (The system does not forcefully change the configurations), true (The system forcefully changes the configurations).
* `force_delete` - (Optional, Bool, Available since v2.9.0) Used to forcibly delete a `Subscription` instance. When set to `true`, the instance is converted to `PayAsYouGo` before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a `Subscription` instance. Defaults to `false`.
* `global_instance_id` - (Optional, String, Available since v1.233.1) The ID of a distributed (Global Distributed Cache) instance, which indicates whether to use the newly created instance as a sub-instance of a distributed instance. You can use this method to create a distributed instance.

  1. Enter true if you want the new instance to be the first child instance.

  2. If you want the new instance to be used as the second and third sub-instances, enter the distributed instance ID.

  3. Not as a distributed instance, you do not need to enter any values.
* `instance_class` - (Required, String) The instance type of the instance. For more information, see [Instance types](https://www.alibabacloud.com/help/en/apsaradb-for-redis/latest/instance-types).
* `instance_endpoint_type` - (Optional, String, ForceNew, Available since v2.9.0) The endpoint type of a cloud-native two-zone read/write splitting instance. Valid values: `AzIndependentEndpoint` and `UnifiedEndpoint`. Defaults to `AzIndependentEndpoint`. `UnifiedEndpoint` is available only to whitelisted accounts. Adding this argument to an existing resource whose value is empty, including an instance created without it or imported with an empty value, does not trigger replacement, so use `terraform taint` to force replacement with the new value. Changing an existing non-empty value follows the `ForceNew` behavior and replaces the instance. The value cannot be read back after import, so an empty imported value alone never triggers replacement.
* `instance_type` - (Required, ForceNew, String) The storage medium of the instance. Valid values: `tair_rdb`, `tair_scm`, `tair_essd`.
* `intranet_bandwidth` - (Optional, Computed, Int, Available since v1.233.1) Instance intranet bandwidth
* `maintain_end_time` - (Optional, Computed, String, Available since v1.286.0) The end time of the maintenance window of the Tair instance. The time is in the `HH:mmZ` format (UTC). The interval between the start time and the end time must be at least 1 hour. Example: `06:00Z`.
* `maintain_start_time` - (Optional, Computed, String, Available since v1.286.0) The start time of the maintenance window of the Tair instance. The time is in the `HH:mmZ` format (UTC). Example: `02:00Z`.
* `modify_mode` - (Optional, String, Available since v1.233.1) The modification method when modifying the IP whitelist. Defaults to `Cover`. Valid values: `Cover`: overwrite the original whitelist; `Append`: Append the whitelist; `Delete`: Delete the whitelist.
* `node_type` - (Optional, Computed, String) The node type. For cloud-native instances, input MASTER_SLAVE (master-replica) or STAND_ALONE (standalone). For classic instances, input double (master-replica) or single (standalone). Valid values: `MASTER_SLAVE`, `STAND_ALONE`, `double`, `single`.
* `order_type` - (Optional, String, Available since v2.9.0) The order type for a `Subscription` configuration change. Valid values: `UPGRADE`, `DOWNGRADE`, and `AUTO`. When `payment_type` stays `Subscription` and this argument is omitted, the API uses its default `UPGRADE`. Set `DOWNGRADE` for a prepaid downgrade, including replica-count, storage, ESSD, and SCM changes. This argument is used only when another specification argument changes; changing it alone does not trigger an update. When `payment_type` changes in the same apply, omit this argument or set it to `AUTO`: conversion from `Subscription` sends `AUTO`, while conversion to `Subscription` does not send `OrderType` to `ModifyInstanceSpec`. This argument cannot be read back after import.
* `param_no_loose_sentinel_enabled` - (Optional, Computed, String, Available since v1.233.1) sentinel compatibility mode, applicable to non-cluster instances. For more information about parameters, see yes or no in the <https://www.alibabacloud.com/help/en/redis/user-guide/use-the-sentinel-compatible-mode-to-connect-to-an-apsaradb-for-redis-instance>, valid values: `yes`, no. The default value is no.
* `param_no_loose_sentinel_password_free_access` - (Optional, Computed, String, Available since v1.237.0) Whether to allow Sentinel commands to be executed without secrets when Sentinel mode is enabled. Valid values: `yes`: enabled. After the command is enabled, you can directly run the Sentinel command in the VPC without enabling the password-free feature. `no`: the default value, disabled. For parameters, see <https://help.aliyun.com/zh/redis/user-guide/use-the-sentinel-compatible-mode-to-connect-to-an-apsaradb-for-redis-instance>
* `param_no_loose_sentinel_password_free_commands` - (Optional, Computed, String, Available since v1.239.0) After sentinel mode and the# `no_loose_sentinel`-password-free-access parameter are enabled, you can use this parameter to add additional secret-free command lists (empty by default). After setting, you can execute the corresponding command on any connection without secret, please operate carefully. Commands are written in lowercase letters, and multiple commands are separated by commas (,). See <https://help.aliyun.com/zh/redis/user-guide/parameter-support> for details
* `param_repl_mode` - (Optional, Computed, String, Available since v1.233.1) The value is semisync or async. The default value is async.

  The default data synchronization mode is asynchronous replication. To modify the data synchronization mode, refer to <https://www.alibabacloud.com/help/en/redis/user-guide/modify-the-synchronization-mode-of-a-persistent-memory-optimized-instance>.
* `param_semisync_repl_timeout` - (Optional, Computed, String, Available since v1.233.1) The degradation threshold time of the semi-synchronous replication mode. This parameter value is required only when semi-synchronous replication is enabled. The unit is milliseconds, and the range is 10ms to 60000ms. The default value is 500ms. Please refer to: <https://www.alibabacloud.com/help/en/redis/user-guide/modify-the-synchronization-mode-of-a-persistent-memory-optimized-instance>.
* `param_sentinel_compat_enable` - (Optional, Computed, String, Available since v1.233.1) sentinel compatibility mode, applicable to instances in the cluster architecture proxy connection mode or read/write splitting architecture. For more information about the parameters, see <https://www.alibabacloud.com/help/en/redis/user-guide/use-the-sentinel-compatible-mode-to-connect-to-an-apsaradb-for-redis-instance>. The value is 0 or 1. The default value is 0.
* `password` - (Optional, Sensitive, String) The password that is used to connect to the instance. The password must be 8 to 32 characters in length and contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters. Special characters include ! @ # $ % ^ & * ( ) _ + - =
* `password_wo` - (Optional, WriteOnly, String, Available since v2.2.0) The write-only password of the account. It is only sent to the server when the resource is created or the `password_wo_version` changes and is never stored in the state or plan. It conflicts with `password`.
* `password_wo_version` - (Optional, Int, Available since v2.2.0) The version of the write-only password. The write-only password is re-sent to the server only when this argument changes, so it must be changed whenever `password_wo` changes. This parameter must be specified together with `password_wo`.
* `payment_type` - (Optional, Computed, String) Payment type: Subscription (prepaid), PayAsYouGo (postpaid). Default Subscription. Valid values: `PayAsYouGo`, `Subscription`.
* `period` - (Optional, Int) The subscription duration. Unit: months. Valid values: `1`, `2`, `3`, `4`, `5`, `6`, `7`, `8`, `9`, `12`, `24`,`36`, and `60`. This parameter is required only if you set the PaymentType parameter to Subscription.
* `port` - (Optional, ForceNew, Computed, Int) The Tair service port. The service port of the instance. Defaults to `6379`. Valid values: `1024` to `65535`.
* `read_only_count` - (Optional, Int) Number of read-only nodes in the primary zone. Valid values: `0` to `5`. This parameter is only applicable to the following conditions:

  If the instance is in the cloud disk version standard architecture, you can set this parameter to a value greater than 0 to enable the read/write splitting architecture.

  If the instance is a cloud disk version read/write splitting architecture instance, you can use this parameter to customize the number of read-only nodes, or set this parameter to 0 to disable the read/write splitting architecture and switch the instance to the standard architecture.
* `recover_config_mode` - (Optional, String, Available since v1.233.1) Whether to restore the account, kernel parameters, and whitelist (config) information from the original backup set when creating an instance using a specified backup set. The default value is empty, indicating that the account, kernel parameters, and whitelist information are not restored from the original backup set. This parameter is only applicable to Cloud Native instances, and the account, kernel parameters, and whitelist information must have been saved in the original backup set.
* `replica_count` - (Optional, Computed, Int, Available since v2.2.0) The number of replica nodes in the primary zone. This parameter is available only when you create a cloud-native cluster instance in the multi-replica mode. Valid values: `1` to `4`. If you create a multi-zone instance, you can use this parameter together with the `slave_replica_count` parameter to customize the numbers of replica nodes in the primary and secondary zones. The sum of the values of this parameter and the `slave_replica_count` parameter cannot exceed `4`. Removing this parameter from the configuration keeps the current value instead of resetting it; set a new value explicitly to change the number of replica nodes.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group to which the instance belongs.
* `role_arn` - (Optional, String, Available since v1.273.0) The Alibaba Cloud Resource Name (ARN) of the role to be authorized. After authorization, you can use the related Key Management Service (KMS) features. Format: `acs:ram::$accountID:role/$roleName`.

  -> **NOTE:**  * `$accountID`: Your Alibaba Cloud account ID. To view it, log on to the Alibaba Cloud console, move the pointer over your profile picture in the upper-right corner, and click **Security Settings**.

  -> **NOTE:**  * `$roleName`: The RAM role name. The value is fixed as `AliyunRdsInstanceEncryptionDefaultRole`.

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.
* `secondary_zone_id` - (Optional, ForceNew, String) The ID of the secondary zone.This parameter is returned only if the instance is deployed in two zones.
* `security_group_id` - (Optional, String) Security group id. Multiple security group IDs can be bound at once by separating them with a comma (`,`); the order of the IDs is not significant and does not trigger a diff.
* `security_ip_group_name` - (Optional, Computed, String, Available since v1.233.1) The name of the IP address whitelist. You cannot modify the whitelist that is generated by the system. If you do not specify this parameter, the default whitelist is modified by default.
* `security_ips` - (Optional, Computed, String, Available since v1.233.1) The IP addresses in the whitelist. Up to 1,000 IP addresses can be specified in a whitelist. Separate multiple IP addresses with a comma (,). Specify an IP address in the 0.0.0.0/0, 10.23.12.24, or 10.23.12.24/24 format. In CIDR block 10.23.12.24/24, /24 specifies the length of the prefix of an IP address. The prefix length ranges from 1 to 32.
* `shard_count` - (Optional, Computed, Int) The number of data nodes in the instance. When 1 is passed, it means that the instance created is a standard architecture with only one data node. You can create an instance in the standard architecture that contains only a single data node. 2 to 32: You can create an instance in the cluster architecture that contains the specified number of data nodes. Only persistent memory-optimized instances can use the cluster architecture. Therefore, you can set this parameter to an integer from 2 to 32 only if you set the InstanceType parameter to `tair_scm`. It is not allowed to modify the number of shards by modifying this parameter after creating a master-slave architecture instance with or without passing 1.
* `slave_read_only_count` - (Optional, Int) Specifies the number of read-only nodes in the secondary zone when creating a multi-zone read/write splitting instance.

  Note: To create a multi-zone read/write splitting instance, slaveadonlycount and SecondaryZoneId must be specified at the same time.
* `slave_replica_count` - (Optional, Computed, Int, Available since v2.2.0) The number of replica nodes in the secondary zone. Valid values: `1` to `4`. If you create a multi-zone instance, use this parameter together with `replica_count`; their sum cannot exceed `4`. It can be updated in place. The value `0` is not supported in this configuration: `CreateTairInstance` rejects it with `InvalidParameter`, and `ModifyInstanceSpec` rejects it with `SlaveReplicaCountCanNotBeZero` (the API suggests `MigrateToOtherZone` instead). Removing this parameter from the configuration keeps the current value instead of resetting it; set a new value explicitly to change the number of replica nodes in the secondary zone.
* `src_db_instance_id` - (Optional, String, Available since v1.233.1) If you want to create an instance based on the backup set of an existing instance, set this parameter to the ID of the source instance. preceding three parameters. After you specify the SrcDBInstanceId parameter, use the BackupId, ClusterBackupId (recommended for cloud-native cluster instances), or RestoreTime parameter to specify the backup set or the specific point in time that you want to use to create an instance. The SrcDBInstanceId parameter must be used in combination with one of the preceding three parameters.
* `ssl_enabled` - (Optional, Computed, String) Modifies SSL encryption configurations. Valid values: `Disable`, `Enable`, `Update`. Disable (The SSL encryption is disabled) 2. Enable (The SSL encryption is enabled)  3. Update (The SSL certificate is updated)
* `storage_performance_level` - (Optional, Computed, String) The storage type. Valid values: `PL1`, `PL2`, and `PL3`. This parameter is available only when the value of `instance_type` is `tair_essd`, that is, when an ESSD disk instance is selected. It can be updated in place since v2.9.0. Changing this argument on a `Subscription` instance places a paid configuration-change order; set `order_type` to `DOWNGRADE` when a `Subscription` instance is downgraded. The provider does not restrict the change direction, so a performance-level decrease is subject to the service-side downgrade validation.

  If the ESSD instance type is 4C, 8C, or 16C, you can specify the storage type as PL1.

  If the type of ESSD instance you select is 8C, 16C, 32C, or 52C, you can specify the storage type as PL2.

  If the ESSD instance type is 16C, 32C, or 52C, you can specify the storage type as PL3.
* `storage_size_gb` - (Optional, Computed, Int) Different specifications have different value ranges. When the `instance_type` value is `tair_essd` and the disk type is ESSD, this attribute takes effect and is required. When a Tair disk is an SSD, see <https://help.aliyun.com/zh/redis/product-overview/capacity-storage-type>. The capacity field is defined as different fixed values according to different specifications, and does not need to be specified. It can be updated in place since v2.9.0. Increasing this argument on a `Subscription` instance places a paid configuration-change order. The provider does not restrict the change direction, so a capacity decrease is subject to the service-side downgrade validation; set `order_type` to `DOWNGRADE` when a `Subscription` instance is downgraded.
* `tde_status` - (Optional, Computed, String, Available since v1.273.0) Specifies whether to enable Transparent Data Encryption (TDE). Valid values: `disabled`, `enabled`.

  -> **NOTE:**  After TDE is enabled, it cannot be disabled. Evaluate the potential impact on your business before enabling this feature. For more information, see [Enable Transparent Data Encryption (TDE)](https://help.aliyun.com/document_detail/265913.html).

* `tags` - (Optional, Map) The tag of the resource
* `tair_instance_name` - (Optional, String) The name of the resource.
* `vswitch_id` - (Required, ForceNew, String) The ID of the vSwitch to which the instance is connected.
* `vpc_auth_mode` - (Optional, Computed, String, Available since v1.233.1) The VPC authentication mode. Valid values: `Open` (enables password authentication), Close (disables password authentication and enables [password-free access](https://www.alibabacloud.com/help/en/apsaradb-for-redis/latest/enable-password-free-access)).
* `vpc_id` - (Required, ForceNew, String) The ID of the virtual private cloud (VPC).
* `zone_id` - (Required, ForceNew, String) Zone ID

---

### `additional_bandwidth`

The `additional_bandwidth` block supports the following:

* `node_id` - (Optional, String) The data shard whose bandwidth is adjusted. Use the shard node name (`r-xxx-db-0`, the `InsName` reported by the `DescribeRoleZoneInfo` operation) or its full topology ID (`r-xxx-db-0#123456`); a suffix such as `db-0` is also accepted when exactly one data shard of the instance ends with it. Required on cluster and read/write splitting instances, and each data shard can be configured at most once. A standard instance takes `bandwidth` alone and must leave this argument unset, because `EnableAdditionalBandwidth` only accepts `NodeId` for the cluster and read/write splitting architectures.
* `bandwidth` - (Optional, Int) The additional bandwidth to add. Unit: MB/s. Must be set in every `additional_bandwidth` block; a block without it is rejected. Valid values: `non-negative` integers. The maximum value is 6 times the default bandwidth of the instance (or shard) specification, capped at 192 MB/s. Set to `0` to release the additional bandwidth purchased for the shard.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `architecture_type` - (String) The architecture of the instance.  cluster, standard, rwsplit.
* `connection_domain` - (String) The internal endpoint of the instance.
* `create_time` - (String) The time when the instance was created. The time follows the ISO 8601 standard in the yyyy-MM-ddTHH:mm:ssZ format. The time is displayed in UTC.
* `max_connections` - (Int) The maximum number of connections supported by the instance.
* `network_type` - (String) The network type of the instance.  CLASSIC(classic network), VPC.
* `region_id` - (String) Region Id
* `status` - (String) The status of the resource
* `tair_instance_id` - (String) The ID of the resource.
* `ca_cert_download_url` - (String) The download URL of the CA certificate. This attribute is populated when `ssl_enabled` is set to `Enable`.
* `ca_cert_common_name` - (String) The common name of the CA certificate.

  -> **NOTE:** This is a best-effort attribute and may be empty when the upstream API does not return it.
* `ssl_expired_time` - (String) The expiration time of the SSL certificate.

  -> **NOTE:** This is a best-effort attribute and may be empty when the upstream API does not return it.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 60 mins) Used when create the Tair Instance.
* `delete` - (Defaults to 30 mins) Used when delete the Tair Instance.
* `update` - (Defaults to 60 mins) Used when update the Tair Instance.

## Import

Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_redis_tair_instance.example <id>
```
