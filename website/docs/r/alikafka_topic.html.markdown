---
subcategory: "AliKafka"
layout: "alicloud"
page_title: "Alicloud: alicloud_alikafka_topic"
description: |-
  Provides a Alicloud Alikafka Topic resource.
---

# alicloud_alikafka_topic

Provides a Alikafka Topic resource.

Topic in kafka.

For information about Alikafka Topic and how to use it, see [What is Topic](https://www.alibabacloud.com/help/en/message-queue-for-apache-kafka/latest/api-alikafka-2019-09-16-createtopic).

-> **NOTE:** Available since v1.56.0.

-> **NOTE:** The service reports `replication_factor` and `min_insync_replicas` inside `configs` as the `replication-factor` and `min.insync.replicas` keys when the topic reports them; the provider reads them back, so `terraform import` restores the reported values. Changing either of them creates a new topic. `replication_factor` and `min_insync_replicas` map to the `replication-factor` and `min.insync.replicas` keys inside `configs`; if the configuration declares both forms, the declared values must match, otherwise the plan fails. `config` and `value` are single-key update inputs whose key is reported inside `configs`; they are not restored by `terraform import` and can be declared again after the import to update that key.

-> **NOTE:** When a topic is created with `config` and `value`, the provider checks the key against the instance type before creating the topic and rejects an unsupported combination (for example `retention.hours` on a reserved instance, or any key on a reserved instance without Local storage). The pair is applied with a separate request after the topic is created; if that request fails, the provider deletes the created topic and clears the resource from the state so that the next `terraform apply` can create it again. Removing the created topic is best effort: if the delete request also fails, the resource stays tainted and the next `terraform apply` replaces it.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_alikafka_topic&exampleId=1eddf26f-c4eb-1d9f-cf58-bff0a493ad08a414ab29&activeTab=example&spm=docs.r.alikafka_topic.0.1eddf26fc4&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_alikafka_instance" "default" {
  name            = var.name
  partition_num   = 50
  disk_type       = "1"
  disk_size       = "500"
  deploy_type     = "5"
  io_max          = "20"
  spec_type       = "professional"
  service_version = "2.2.0"
  vswitch_id      = alicloud_vswitch.default.id
  security_group  = alicloud_security_group.default.id
  config = jsonencode(
    {
      "enable.acl" : "true"
    }
  )
}

resource "alicloud_alikafka_topic" "default" {
  instance_id   = alicloud_alikafka_instance.default.id
  topic         = var.name
  remark        = var.name
  local_topic   = "true"
  compact_topic = "true"
  partition_num = "18"
  configs = jsonencode(
    {
      "retention.ms" : "3600000",
      "max.message.bytes" : "10485760",
      "message.timestamp.type" : "LogAppendTime"
    }
  )
  tags = {
    Created = "TF",
    For     = "example",
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_alikafka_topic&spm=docs.r.alikafka_topic.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `compact_topic` - (Optional, ForceNew, Bool) The cleanup policy for the topic. This parameter is available only if you set the storage engine of the topic to Local storage. Valid values:
  - `false`: The delete cleanup policy is used.
  - `true`: The compact cleanup policy is used.
* `config` - (Optional, String, Available since v2.9.0) The key of a single topic configuration entry. This argument must be used together with `value`, and cannot be used together with `configs`. The value must not be empty. The supported keys depend on the instance:
  - Reserved instance: only a topic that uses the Local storage engine can be configured. Valid values: `retention.ms`, `max.message.bytes`, `message.timestamp.type` and `message.timestamp.difference.max.ms`.
  - Serverless instance: `retention.hours`, `max.message.bytes`, `message.timestamp.type` and `message.timestamp.difference.max.ms`.
  - Confluent instance: the `config` and `value` pair is not supported; the provider rejects it before sending any request.

  -> **NOTE:** The pair `config` and `value` updates one key of the topic configuration, while `configs` declares the whole configuration as JSON; the two forms are mutually exclusive. `config` must name one of the single-key settings listed above (`retention.ms`, `retention.hours`, `max.message.bytes`, `message.timestamp.type` or `message.timestamp.difference.max.ms`); the replica keys `min.insync.replicas` and `replication-factor` are managed by `min_insync_replicas` and `replication_factor`, or declared inside `configs`. Removing `config` and `value` plans one update that does not change the topic, because the update merges the submitted key and there is no way to delete or reset a single key; the following plan is empty again. Set the key to the value you want instead, or recreate the topic.
* `configs` - (Optional, Computed, String, Available since v1.262.1) The advanced configurations of the topic, as a JSON encoded object. The service carries every value as a string; a value declared as a number or a boolean is compared through its literal text, so it matches the string the service reports for it. The keys the service accepts and their value ranges depend on the instance:
  - Serverless instance: `retention.hours` (the retention period in hours, from `24` to `8760`), `max.message.bytes` (the maximum message size in bytes, from `1048576` to `10485760`), `message.timestamp.type` (`CreateTime` or `LogAppendTime`) and `message.timestamp.difference.max.ms` (the maximum allowed difference between the timestamp carried by a message and the time the server receives it).
  - Reserved instance: only a topic that uses the Local storage engine can be configured, and the supported keys include `retention.ms` (the retention period in milliseconds, from `3600000` to `31536000000`), `max.message.bytes`, `message.timestamp.type`, `message.timestamp.difference.max.ms`, `min.insync.replicas` and `message.format.version`.

  -> **NOTE:** The service reports the whole effective configuration of the topic, which can contain keys that were never declared in `configs` - a topic on a serverless instance reports `cloud.native.topic.type` and `replication-factor`, for example. Only the keys declared in `configs` are compared against the reported configuration, so those extra keys do not produce a diff.

  -> **NOTE:** Removing a key from `configs` neither resets it on the topic nor produces a diff, because the update merges the submitted keys and there is no way to delete or reset a single key. Set the key to the value you want instead of removing it, or recreate the topic.

  -> **NOTE:** A key that the service does not accept for the instance makes the update fail with `InvalidParameter.NotSupport`, so a configuration written for one instance type cannot be reused for the other as is - `retention.ms` and `retention.hours` in particular are not interchangeable.

  -> **NOTE:** `configs` and the `replication_factor` / `min_insync_replicas` arguments manage the same `replication-factor` and `min.insync.replicas` keys of the topic configuration. Declare the replica settings through one form; if the configuration declares both, the values must match (otherwise the plan fails), so that the provider never replaces the topic in a loop over conflicting values.

  -> **NOTE:** On a serverless instance, `replication-factor` is part of the configuration reported by the service, but the topic update does not accept it. Declaring it in `configs` therefore cannot make the reported configuration of a serverless topic match the configuration.
* `instance_id` - (Required, ForceNew, String) The ID of the instance.
* `local_topic` - (Optional, Computed, ForceNew, Bool) The storage engine of the topic. Valid values:
  - `false`: Cloud storage.
  - `true`: Local storage.

  -> **NOTE:** `local_topic` is read back from the topic. When it is not declared in the configuration (for example right after `terraform import`), the provider keeps the storage engine reported by the topic, so it does not have to be declared again to plan configuration updates.
* `min_insync_replicas` - (Optional, Computed, ForceNew, Int, Available since v2.9.0) The minimum number of in-sync replicas for the topic. Valid values: `1` to `3`. The value must be less than `replication_factor`, and the argument is available only if `local_topic` is `true` or the instance specification type is the open-source version with local disks. The service reports it inside `configs` as `min.insync.replicas`. Changing this argument creates a new topic. When `configs` is also declared, its `min.insync.replicas` value must match this argument.
* `partition_num` - (Optional, Computed, Int) The number of partitions in the topic.
* `remark` - (Required, String) The description of the topic.
* `replication_factor` - (Optional, Computed, ForceNew, Int, Available since v2.9.0) The number of replicas for the topic. Valid values: `1` to `3`. The argument is available only if `local_topic` is `true` or the instance specification type is the open-source version with local disks. The service reports it inside `configs` as `replication-factor`. A value of `1` carries a risk of data loss. Changing this argument creates a new topic. When `configs` is also declared, its `replication-factor` value must match this argument.
* `tags` - (Optional, Map, Available since v1.63.0) A mapping of tags to assign to the resource.
* `topic` - (Required, ForceNew, String) The topic name.
* `value` - (Optional, String, Available since v2.9.0) The value of the single topic configuration entry named by `config`. This argument must be used together with `config`, cannot be used together with `configs`, and must not be empty. The valid values depend on the configured key:
  - Reserved instance: `retention.ms` accepts `3600000` to `31536000000` (milliseconds); `max.message.bytes` accepts `1048576` to `10485760` (bytes); `message.timestamp.type` accepts `CreateTime` or `LogAppendTime`; `message.timestamp.difference.max.ms` accepts `1` to `9223372036854775807` (milliseconds).
  - Serverless instance: `retention.hours` accepts `24` to `8760` (hours); `max.message.bytes` accepts `1048576` to `10485760` (bytes); `message.timestamp.type` accepts `CreateTime` or `LogAppendTime`; `message.timestamp.difference.max.ms` accepts `1` to `9223372036854775807` (milliseconds).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<instance_id>:<topic>`.
* `create_time` - (Int, Available since v1.262.1) The time when the topic was created.
* `region_id` - (String, Available since v1.262.1) The ID of the region where the instance resides.
* `status` - (String, Available since v1.262.1) The status of the service.

## Timeouts

-> **NOTE:** Available since v1.119.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Topic.
* `delete` - (Defaults to 16 mins) Used when delete the Topic.
* `update` - (Defaults to 5 mins) Used when update the Topic.

## Import

Alikafka Topic can be imported using the id, which consists of instance_id and topic, e.g.

```shell
$ terraform import alicloud_alikafka_topic.example <instance_id>:<topic>
```
