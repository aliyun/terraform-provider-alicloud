---
subcategory: "Tair (Redis OSS-Compatible) and Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_instance"
description: |-
  Provides a Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance resource.
---

# alicloud_kvstore_instance

Provides  Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance resource. A DB instance is an isolated database environment in the cloud. It support be associated with IP whitelists and backup configuration which are separate resource providers. For information about Alicloud KVStore DBInstance more and how to use it, see [What is Resource Alicloud KVStore DBInstance](https://www.alibabacloud.com/help/en/redis/developer-reference/api-r-kvstore-2015-01-01-createinstances-redis).

-> **NOTE:** Available since v1.14.0.

-> **NOTE:** Destroying a `PrePaid` instance fails with an error since v1.294.0. To destroy it, convert the instance to `PostPaid` by setting `payment_type = "PostPaid"` and re-applying, set `force_delete = true` to convert it automatically before deletion (available since v2.9.0), or unsubscribe it in the Alibaba Cloud console. To remove the instance from the state only, run `terraform state rm`.

-> **NOTE:** Refreshing an instance of a type other than `Memcache` (for example a cloud-native cluster instance) calls the `DescribeIntranetAttribute` operation to read the effective bandwidth, and refreshing a `Redis` instance also calls the `DescribeRoleZoneInfo` operation to read the additional bandwidth purchased for its data shards. The RAM policy used by Terraform must therefore allow `kvstore:DescribeIntranetAttribute` (and `kvstore:DescribeRoleZoneInfo` for `Redis` instances) in addition to the instance query permissions; without `kvstore:DescribeIntranetAttribute`, refresh fails with a permission error.

-> **NOTE:** When `bandwidth` and `additional_bandwidth` are configured together, `additional_bandwidth` takes precedence: the total intranet bandwidth is driven by the specification default plus the per-shard additional bandwidth, and the configured `bandwidth` is ignored (no diff is planned for it and it is not sent on update). Configure only one of them when a single total-bandwidth knob is intended.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_kvstore_instance&exampleId=765ae533-2cd4-47cb-b275-d8db151846deddb2166c&activeTab=example&spm=docs.r.kvstore_instance.0.765ae5332c&intl_lang=EN_US" target="_blank">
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

variable "name" {
  default = "tf-example"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_kvstore_zones" "default" {
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "10.4.0.0/24"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
}

resource "alicloud_kvstore_instance" "default" {
  db_instance_name  = var.name
  vswitch_id        = alicloud_vswitch.default.id
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  zone_id           = data.alicloud_kvstore_zones.default.zones.0.id
  instance_class    = "redis.master.large.default"
  instance_type     = "Redis"
  engine_version    = "5.0"
  security_ips      = ["10.23.12.24"]
  config = {
    appendonly             = "yes"
    lazyfree-lazy-eviction = "yes"
  }
  tags = {
    Created = "TF",
    For     = "example",
  }
}
```

Launching a PrePaid instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_kvstore_instance&exampleId=5c8c38c4-6969-d1bf-7783-83e8239a33ab34c1afad&activeTab=example&spm=docs.r.kvstore_instance.1.5c8c38c469&intl_lang=EN_US" target="_blank">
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

variable "name" {
  default = "tf-example-prepaid"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_kvstore_zones" "default" {
  instance_charge_type = "PrePaid"
}

// Terraform cannot destroy a PrePaid instance (see the NOTE at the top of this page), so payment_type and
// period are commented out below to keep this example runnable. The example creates its own VPC and
// vswitch instead of looking up a default one, so it works in accounts and regions without a default VPC.
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "192.168.0.0/24"
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
  vpc_id       = alicloud_vpc.default.id
}

resource "alicloud_kvstore_instance" "default" {
  db_instance_name  = var.name
  vswitch_id        = alicloud_vswitch.default.id
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  zone_id           = data.alicloud_kvstore_zones.default.zones.0.id
  secondary_zone_id = data.alicloud_kvstore_zones.default.zones.1.id
  instance_class    = "redis.master.large.default"
  instance_type     = "Redis"
  engine_version    = "5.0"
  # Uncomment the following two lines to launch a PrePaid instance. A PrePaid instance cannot be
  # destroyed by Terraform; see the NOTE at the top of this page for how to handle it.
  # payment_type = "PrePaid"
  # period       = "12"
  security_ips = ["10.23.12.24"]
  config = {
    appendonly             = "no"
    lazyfree-lazy-eviction = "no"
    maxmemory-policy       = "volatile-lru"
  }
  tags = {
    Created = "TF",
    For     = "example",
  }
}
```

Setting Private Connection String

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_kvstore_instance&exampleId=35747e6b-e95a-079d-243a-dc3bb24daf465fc6aa39&activeTab=example&spm=docs.r.kvstore_instance.2.35747e6be9&intl_lang=EN_US" target="_blank">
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

variable "name" {
  default = "tf-example-with-connection"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_kvstore_zones" "default" {
  product_type = "OnECS"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "10.4.0.0/24"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_kvstore_zones.default.zones.0.id
}

resource "alicloud_kvstore_instance" "default" {
  db_instance_name          = var.name
  vswitch_id                = alicloud_vswitch.default.id
  resource_group_id         = data.alicloud_resource_manager_resource_groups.default.ids.0
  zone_id                   = data.alicloud_kvstore_zones.default.zones.0.id
  secondary_zone_id         = data.alicloud_kvstore_zones.default.zones.1.id
  instance_class            = "redis.shard.small.ce"
  instance_type             = "Redis"
  engine_version            = "7.0"
  maintain_start_time       = "04:00Z"
  maintain_end_time         = "06:00Z"
  backup_period             = ["Wednesday"]
  backup_time               = "11:00Z-12:00Z"
  private_connection_prefix = "exampleconnectionprefix"
  private_connection_port   = 4011
  security_ips              = ["10.23.12.24"]
  config = {
    appendonly             = "yes"
    lazyfree-lazy-eviction = "yes"
    maxmemory-policy       = "volatile-lru"
  }
  tags = {
    Created = "TF",
    For     = "example",
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_kvstore_instance&spm=docs.r.kvstore_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `instance_name` - (Deprecated since v1.101.0, String) It has been deprecated from provider version 1.101.0 and `db_instance_name` instead.
* `db_instance_name` - (Optional, Computed, String, Available since v1.101.0) The name of KVStore DBInstance. It is a string of 2 to 256 characters.
* `password`- (Optional, Sensitive, String) The password of the KVStore DBInstance. The password that is used to connect to the instance. The password must be 8 to 32 characters in length and must contain at least three of the following character types: uppercase letters, lowercase letters, special characters, and digits. Special characters include: `! @ # $ % ^ & * ( ) _ + - =`
* `password_wo` - (Optional, WriteOnly, String, Available since v2.2.0) The write-only password of the account. It is only sent to the server when the resource is created or the `password_wo_version` changes and is never stored in the state or plan. It conflicts with `password` and `kms_encrypted_password`.
* `password_wo_version` - (Optional, Int, Available since v2.2.0) The version of the write-only password. The write-only password is re-sent to the server only when this argument changes, so it must be changed whenever `password_wo` changes. This parameter must be specified together with `password_wo`.
* `kms_encrypted_password` - (Optional, String, Available since v1.57.1) An KMS encrypts password used to an instance. If the `password` is filled in, this field will be ignored.
* `kms_encryption_context` - (Optional, MapString, Available since v1.57.1) An KMS encryption context used to decrypt `kms_encrypted_password` before creating or updating instance with `kms_encrypted_password`. See [Encryption Context](https://www.alibabacloud.com/help/doc-detail/42975.htm). It is valid when `kms_encrypted_password` is set.
* `instance_class` - (Optional, String) Type of the applied Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance. It can be retrieved by data source [`alicloud_kvstore_instance_classes`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/kvstore_instance_classes)
  or referring to help-docs [Instance type table](https://www.alibabacloud.com/help/doc-detail/26350.htm).
* `capacity` - (Optional, ForceNew, Computed, Int, Available since v1.101.0) The storage capacity of the KVStore DBInstance. Unit: MB.
* `availability_zone` - (Deprecated since v1.101.0, String) It has been deprecated from provider version 1.101.0 and `zone_id` instead. This parameter conflicts with `zone_id`.
* `zone_id` - (Optional, Computed, String, Available since v1.101.0) The ID of the zone.
* `secondary_zone_id` - (Optional, String, Available since v1.128.0) The ID of the secondary zone to which you want to migrate the Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance.

  -> **NOTE:** If you specify this parameter, the master node and replica node of the instance can be deployed in different zones and disaster recovery is implemented across zones. The instance can withstand failures in data centers.
* `instance_charge_type` - (Deprecated since v1.101.0, String) It has been deprecated from provider version 1.101.0 and `payment_type` instead. Valid values: `PostPaid`, `PrePaid`. This parameter conflicts with `payment_type`.
* `payment_type` - (Optional, Computed, String, Available since v1.101.0) The billing method of the KVStore DBInstance. Defaults to `PostPaid`. Valid values: `PrePaid`, `PostPaid`. This parameter conflicts with `instance_charge_type`.
* `force_delete` - (Optional, Bool, Available since v2.9.0) Used to forcibly delete a `PrePaid` instance. When set to `true`, the instance is converted to `PostPaid` before deletion, which settles the remaining subscription period. Set this explicitly when you need to destroy a `PrePaid` instance. Defaults to `false`.
* `period` - (Optional, String) The duration that you will buy KVStore DBInstance (in month). It is valid when `payment_type` is `PrePaid`. Valid values: `1`, `12`, `2`, `24`, `3`, `36`, `4`, `5`, `6`, `7`, `8`, `9`.
* `auto_renew` - (Optional, Bool, Available since v1.36.0) Whether to renewal a KVStore DBInstance automatically or not. It is valid when `payment_type` is `PrePaid`. Defaults to `false`.
* `auto_renew_period` - (Optional, Int, Available since v1.36.0) Auto-renewal period of an KVStore DBInstance, in the unit of the month. It is valid when `payment_type` is `PrePaid`. Defaults to `1`. Valid values: `1~12`.
* `instance_type` - (Optional, ForceNew, String) The engine type of the KVStore DBInstance. Defaults to `Redis`. Valid values: `Redis` or `Memcache`.
* `vswitch_id` - (Optional, String) The ID of VSwitch.
* `engine_version`- (Optional, Computed, String) The engine version of the KVStore DBInstance. Defaults to `5.0`. Valid values: `2.8`, `4.0`, `5.0`, `6.0`, `7.0`.

  -> **NOTE:** When `instance_type = Memcache`, the `engine_version` only supports "4.0".
* `tags` - (Optional, Map, Available since v1.55.3) A mapping of tags to assign to the resource.
* `security_ips`- (Optional, Computed, Set) The IP addresses in the whitelist group. The maximum number of IP addresses in the whitelist group is 1000.
* `security_ip_group_attribute`- (Optional, String, Available since v1.101.0) The value of this parameter is empty by default. The attribute of the whitelist group. The console does not display the whitelist group whose value of this parameter is hidden.
* `security_ip_group_name`- (Optional, Computed, String, Available since v1.101.0) The name of the whitelist group.
* `security_group_id` - (Optional, String, Available since v1.76.0) The ID of security groups. Separate multiple security group IDs with commas (,), such as `sg-***,sg-***,sg-***`.
* `private_ip`- (Optional, ForceNew, Computed, String) The internal IP address of the instance.
* `backup_id`- (Optional, ForceNew, String) The ID of the backup file of the source instance.
* `srcdb_instance_id`- (Optional, ForceNew, String, Available since v1.101.0) The ID of the source instance.
* `restore_time`- (Optional, ForceNew, String, Available since v1.101.0) The point in time of a backup file.
* `vpc_auth_mode`- (Optional, String) Only meaningful if `instance_type` is `Redis` and network type is VPC. Defaults to `Open`. Valid values: `Close`, `Open`. `Close` means the redis instance can be accessed without authentication. `Open` means authentication is required.
* `parameters` - (Deprecated since v1.101.0, List) It has been deprecated from provider version 1.101.0 and `config` instead. See [`parameters`](#parameters) below. This parameter conflicts with `config`.
* `config` - (Optional, Computed, MapString, Available since v1.101.0) The configuration of the KVStore DBInstance. Available parameters can refer to the latest docs [Instance configurations table](https://www.alibabacloud.com/help/en/redis/user-guide/supported-parameters). This parameter conflicts with `parameters`.
* `maintain_start_time` - (Optional, Computed, String, Available since v1.56.0) The start time of the operation and maintenance time period of the KVStore DBInstance, in the format of HH:mmZ (UTC time).
* `maintain_end_time` - (Optional, Computed, String, Available since v1.56.0) The end time of the operation and maintenance time period of the KVStore DBInstance, in the format of HH:mmZ (UTC time).
* `effective_time` - (Optional, String, Available since v1.204.0) The time when the database is switched after the instance is migrated, or when the major version is upgraded, or when the instance class is upgraded. Defaults to `Immediately`. Valid values:
  - `Immediately`: The configurations are immediately changed.
  - `MaintainTime`: The configurations are changed within the maintenance window. You can set `maintain_start_time` and `maintain_end_time` to change the maintenance window.
* `resource_group_id` - (Optional, Computed, String, Available since v1.86.0) The ID of resource group which the resource belongs.
* `enable_public` - (Deprecated since v1.101.0, Bool) It has been deprecated from provider version 1.101.0 and resource `alicloud_kvstore_connection` instead.
* `connection_string_prefix` - (Deprecated since v1.101.0, String) It has been deprecated from provider version 1.101.0 and resource `alicloud_kvstore_connection` instead.
* `port` - (Optional, Int, Available since v1.94.0) It has been deprecated from provider version 1.101.0 and resource `alicloud_kvstore_connection` instead.
* `order_type`- (Optional, String, Available since v1.101.0) Specifies a change type when you change the configuration of a subscription instance. Defaults to `UPGRADE`. Valid values: `UPGRADE`, `DOWNGRADE`. `UPGRADE` means upgrades the configuration of a subscription instance. `DOWNGRADE` means downgrades the configuration of a subscription instance.
* `node_type`- (Optional, ForceNew, Computed, String) The node type. Valid values:
  - `MASTER_SLAVE`: High availability (master-replica)
  - `STAND_ALONE`: Standalone
  - `double`: Master-replica
  - `single`: Standalone

  -> **NOTE:** To create a cloud-native instance, set this parameter to `MASTER_SLAVE` or `STAND_ALONE`. To create a classic instance, set this parameter to `double` or `single`.
* `ssl_enable`- (Optional, Computed, String, Available since v1.101.0) Modifies the SSL status. Valid values: `Disable`, `Enable` and `Update`.

  -> **NOTE:** This functionality is supported by Cluster mode (Redis 2.8, 4.0, 5.0) and Standard mode( Redis 2.8 only).
* `force_upgrade`- (Optional, Bool, Available since v1.101.0) Specifies whether to forcibly change the type. Defaults to `true`.
* `dedicated_host_group_id`- (Optional, ForceNew, String, Available since v1.101.0) The ID of the dedicated cluster. This parameter is required when you create a Tair (Redis OSS-Compatible) And Memcache (KVStore) Classic Instance in a dedicated cluster.
* `coupon_no`- (Optional, String, Available since v1.101.0) The coupon code.

  -> **NOTE:** The default value `youhuiquan_promotion_option_id_for_blank` removed since v1.216.0, this can cause your status file to change even if it has not been modified, so please review your change plan before apply change plan.
* `business_info`- (Optional, String, Available since v1.101.0) The ID of the event or the business information.
* `auto_use_coupon`- (Optional, Bool, ForceNew, Available since v1.101.0) Specifies whether to use a coupon. Defaults to `false`.
* `instance_release_protection`- (Optional, Bool, Available since v1.101.0) Whether to open the release protection.
* `global_instance_id`- (Optional, String, Available since v1.101.0) The ID of distributed cache.
* `global_instance`- (Optional, ForceNew, Bool, Available since v1.101.0) Whether to create a distributed cache. Defaults to `false`.
* `backup_period`- (Optional, Computed, Set, Available since v1.104.0) Backup period.
* `backup_time`- (Optional, Computed, String, Available since v1.104.0) Backup time, the format is HH:mmZ-HH:mmZ (UTC time).
* `enable_backup_log` - (Optional, Computed, Int, Available since v1.104.0) Set to `1` to enable data flashback (incremental log backups) or `0` to disable it. If omitted, the provider keeps the server-side setting. To enable data flashback, use a supported Tair Enterprise Edition DRAM-based or persistent memory-optimized instance and set `appendonly = "yes"` in `config`. See [ModifyBackupPolicy](https://www.alibabacloud.com/help/en/redis/developer-reference/api-r-kvstore-2015-01-01-modifybackuppolicy-redis).
  - Redis Community Edition classes matching `redis.*.ce`, such as `redis.shard.large.ce`, do not support data flashback. For compatibility, the provider ignores this argument on these classes and warns when you set it to `1`. **A successful apply does not enable data flashback on these instances.** Terraform records the actual server-side value and does not repeatedly plan to enable it. Remove the argument to clear the warning. You can still configure `backup_period` and `backup_time`.
* `private_connection_prefix`- (Optional, Computed, String, Available since v1.105.0) Private network connection prefix, used to modify the private network connection address. Only supports updating private network connections for existing instance. The value is refreshed from the instance's current private endpoint, so a prefix that drifted from the configuration shows up in the next plan. Removing this attribute from the configuration does not reset the private connection prefix on the instance; to change it, specify a new prefix.
* `private_connection_port`- (Optional, Computed, String, Available since v1.124.0) Private network connection port, used to modify the private network connection port.
* `dry_run` - (Optional, Bool, Available since v1.128.0) Specifies whether to precheck the request. Valid values:
  - `true`: prechecks the request without creating an instance. The system prechecks the required parameters, request format, service limits, and available resources. If the request fails the precheck, the corresponding error message is returned. If the request passes the precheck, the DryRunOperation error code is returned.
  - `false`: checks the request. After the request passes the check, an instance is created.
* `tde_status`- (Optional, Computed, String, Available since v1.200.0) Specifies whether to enable TDE. Valid values: `Enabled`.

  -> **NOTE:** TDE cannot be disabled after it is enabled. Before you enable it, evaluate whether this feature affects.
  your business. For more information, see [Enable TDE](https://www.alibabacloud.com/help/en/redis/user-guide/enable-tde).
* `encryption_name`- (Optional, Computed, String, Available since v1.200.0) The Encryption algorithm, default AES-CTR-256.Note that this parameter is only available when the TDEStatus parameter is Enabled.
* `encryption_key`- (Optional, Computed, String, Available since v1.200.0) The Custom key ID, which you can get by calling DescribeEncryptionKeyList.If this parameter is not passed, the key is automatically generated by the key management service. To create a custom key, you can call the CreateKey interface of the key management service.
* `role_arn`- (Optional, Computed, String, Available since v1.200.0) The Specify the global resource descriptor ARN (Alibaba Cloud Resource Name) information of the role to be authorized, and use the related key management services after the authorization is completed, in the format: `acs:ram::$accountID:role/$roleName`.
* `shard_count`- (Optional, Computed, Int, Available since v1.208.0) The number of data shards. This parameter is available only if you create a cluster instance that uses cloud disks. You can use this parameter to specify a custom number of data shards.

  -> **NOTE:** From version 1.216.0, `shard_count` can be modified.
* `read_only_count` - (Optional, Int, Available since v1.226.0) The number of read replicas in the primary zone. Valid values: `1` to `9`.
* `slave_read_only_count` - (Optional, Int, Available since v1.226.0) The number of read replicas in the secondary zone.

  -> **NOTE:** The sum of `read_only_count` and `slave_read_only_count` cannot be greater than `9`.

  -> **NOTE:** : When you create a multi-zone read/write splitting instance, you must specify both `secondary_zone_id` and `slave_read_only_count`.
* `replica_count` - (Optional, Computed, Int, Available since v1.286.0) The number of replica nodes in the primary zone. If not specified, the value is assigned by the system based on the instance architecture.
* `slave_replica_count` - (Optional, Computed, Int, Available since v1.286.0) The number of replica nodes in the secondary zone. If not specified, the value is assigned by the system based on the instance architecture.

  -> **NOTE:** `replica_count`/`slave_replica_count` (replica nodes) and `read_only_count`/`slave_read_only_count` (read-only nodes) are mutually exclusive. An instance cannot have both replicas and read-only nodes at the same time.
* `is_auto_upgrade_open` - (Optional, Computed, String, Available since v1.228.0) Specifies whether to enable automatic minor version update. Valid values:
  - `1`: Enables automatic minor version update.
  - `0`: Disables automatic minor version update.
* `bandwidth` - (Optional, Computed, Int) The total bandwidth of the instance.

  -> **NOTE:** From version 1.232.0, `bandwidth` can be set. If the instance is a cluster instance, `bandwidth` must be divisible by the number of `shard_count` in the instance, and if the instance is a read/write splitting instance, `bandwidth` cannot be set. For instances of a type other than `Memcache` (for example a cloud-native cluster instance) the effective bandwidth is read back from `DescribeIntranetAttribute.IntranetBandwidth` (the current total intranet bandwidth across all shards), so bandwidth changed outside Terraform is detected on refresh; without `kvstore:DescribeIntranetAttribute` the refresh fails with a permission error. `Memcache` instances keep the value reported by the instance query API. When `additional_bandwidth` is also configured, `additional_bandwidth` takes precedence and `bandwidth` is ignored; see the note at the top of this page.
* `bandwidth_burst` - (Optional, Bool, Available since v2.2.0) Specifies whether to enable Elastic Burst for the instance. After it is enabled, the instance can temporarily burst beyond the default bandwidth limit during bandwidth auto scaling.

  -> **NOTE:** This attribute is only submitted through the `EnableAdditionalBandwidth` API and cannot be read back by instance query APIs; Terraform keeps the configured value in the state. The additional bandwidth is charged on a pay-as-you-go basis.
* `additional_bandwidth` - (Optional, Computed, Set, Available since v2.2.0) The additional bandwidth to add to each data shard of the instance. Unit: MB/s. Setting this block adjusts the shard bandwidth to the specification default plus the configured value, which also changes the total `bandwidth` of the instance. When `bandwidth` is also configured, `additional_bandwidth` takes precedence and `bandwidth` is ignored; see the note at the top of this page. See [`additional_bandwidth`](#additional_bandwidth) below.

  -> **NOTE:** The purchased bandwidth is read back from the `DescribeRoleZoneInfo` API as each data node's `CurrentBandWidth` minus its `DefaultBandWidth` (the specification default) for the shards managed by this resource, so bandwidth changed outside Terraform is detected on refresh. Removing a block does not release the purchased bandwidth of that shard; set its `bandwidth` to `0` explicitly to release it. **NOTE:** The additional bandwidth is purchased for a limited order duration (the API default is 1 day) and must be renewed with the `RenewAdditionalBandwidth` operation before it expires; this resource does not manage the renewal or the order duration. The additional bandwidth is charged on a pay-as-you-go basis.
* `connection_string` - (Deprecated since v1.101.0, String) Indicates whether the address is a private endpoint.
* `global_security_group_list` - (Optional, Set, Available since v2.1.0) The list of Global Security Group Ids.

  -> **NOTE:** The start time to the end time must be 1 hour. For example, the MaintainStartTime is 01:00Z, then the MaintainEndTime must be 02:00Z.

  -> **NOTE:** You must specify at least one of the `capacity` and `instance_class` parameters when you call create instance operation.

  -> **NOTE:** The `private_ip` must be in the Classless Inter-Domain Routing (CIDR) block of the VSwitch to which the instance belongs.

  -> **NOTE:** If you specify the `srcdb_instance_id` parameter, you must specify the `backup_id` or `restore_time` parameter.

---

### `additional_bandwidth`

The `additional_bandwidth` block supports the following:

* `node_id` - (Optional, String) The data shard whose bandwidth is adjusted. Use the shard node name (`r-xxx-db-0`, the `InsName` reported by the `DescribeRoleZoneInfo` operation) or its full topology ID (`r-xxx-db-0#123456`); a suffix such as `db-0` is also accepted when exactly one data shard of the instance ends with it. Required on [cluster](https://www.alibabacloud.com/help/en/redis/user-guide/cluster-instances) and [read/write splitting](https://www.alibabacloud.com/help/en/redis/user-guide/read-write-splitting-based-on-proxy-nodes) instances, and each data shard can be configured at most once. A standard instance takes `bandwidth` alone and must leave this argument unset, because `EnableAdditionalBandwidth` only accepts `NodeId` for the cluster and read/write splitting architectures.
* `bandwidth` - (Optional, Int) The additional bandwidth to add. Unit: MB/s. Must be set in every `additional_bandwidth` block; a block without it is rejected. Valid values: `non-negative` integers. The maximum value is 6 times the default bandwidth of the instance (or shard) specification, capped at 192 MB/s. Set to `0` to release the additional bandwidth purchased for the shard.

---

### `parameters`

The parameters supports the following:

* `name` (Deprecated since v1.101.0, String) Field `parameters` has been deprecated from provider version 1.101.0 and `config` instead.
* `value` (Deprecated since v1.101.0, String) Field `parameters` has been deprecated from provider version 1.101.0 and `config` instead.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of KVStore DBInstance.
* `end_time` - (String) The expiration time of the prepaid instance.
* `qps` - (Int) Theoretical maximum QPS value.
* `connection_domain`- (String) Intranet connection address of the KVStore instance.
* `status` - (String) The status of KVStore DBInstance.
* `ca_cert_download_url` - (String) The download URL of the CA certificate. This attribute is populated when `ssl_enable` is set to `Enable`.
* `ca_cert_common_name` - (String) The common name of the CA certificate.

  -> **NOTE:** This is a best-effort attribute and may be empty when the upstream API does not return it.
* `ssl_expired_time` - (String) The expiration time of the SSL certificate.

  -> **NOTE:** This is a best-effort attribute and may be empty when the upstream API does not return it.

## Timeouts

-> **NOTE:** Available since v1.54.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 20 mins) Used when creating the KVStore instance (until it reaches the initial `Normal` status).
* `update` - (Defaults to 40 mins) Used when updating the KVStore instance (until it reaches the initial `Normal` status).
* `delete` - It has been deprecated from provider version 1.101.0.

## Import

KVStore instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_kvstore_instance.example r-abc12345678
```
