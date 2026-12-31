---
subcategory: "AliKafka"
layout: "alicloud"
page_title: "Alicloud: alicloud_alikafka_instance"
description: |-
  Provides a Alicloud AliKafka Instance resource.
---

# alicloud_alikafka_instance

Provides an AliKafka instance resource.

For information about Kafka instance and how to use it, see [CreatePostPayOrder](https://www.alibabacloud.com/help/en/apsaramq-for-kafka/cloud-message-queue-for-kafka/developer-reference/api-alikafka-2019-09-16-createpostpayorder).

-> **NOTE:** Available since v1.59.0.

-> **NOTE:** Destroying a `PrePaid` instance fails with an error since v1.295.0. To destroy it, set `force_delete = true` to unsubscribe the instance automatically before deletion (available since v2.9.0), unsubscribe the instance in the Alibaba Cloud console, or wait for it to expire. To remove the instance from the state only, run `terraform state rm`.

-> **NOTE:** Creation or modification may took about 10-40 minutes.

-> **NOTE:** Only the following regions support create alikafka pre paid instance.
[`cn-hangzhou`,`cn-beijing`,`cn-shenzhen`,`cn-shanghai`,`cn-qingdao`,`cn-hongkong`,`cn-huhehaote`,`cn-zhangjiakou`,`cn-chengdu`,`cn-heyuan`,`ap-southeast-1`,`ap-southeast-3`,`ap-southeast-5`,`ap-northeast-1`,`eu-central-1`,`eu-west-1`,`us-west-1`,`us-east-1`]

-> **NOTE:** Only the following regions support create alikafka post paid instance.
[`cn-hangzhou`,`cn-beijing`,`cn-shenzhen`,`cn-shanghai`,`cn-qingdao`,`cn-hongkong`,`cn-huhehaote`,`cn-zhangjiakou`,`cn-chengdu`,`cn-heyuan`,`ap-southeast-1`,`ap-southeast-3`,`ap-southeast-5`,`ap-northeast-1`,`eu-central-1`,`eu-west-1`,`us-west-1`,`us-east-1`]

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_alikafka_instance&exampleId=f7709657-0cac-41e4-4be6-a2fa41c5f6aa311c0b20&activeTab=example&spm=docs.r.alikafka_instance.0.f77096570c&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "instance_name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = "172.16.0.0/24"
  zone_id    = data.alicloud_zones.default.zones[0].id
}

resource "alicloud_security_group" "default" {
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_alikafka_instance" "default" {
  name           = "${var.instance_name}-${random_integer.default.result}"
  partition_num  = 50
  disk_type      = 1
  disk_size      = 500
  deploy_type    = 5
  io_max         = 20
  spec_type      = "professional"
  vswitch_id     = alicloud_vswitch.default.id
  security_group = alicloud_security_group.default.id
  config = jsonencode(
    {
      "kafka.log.retention.hours" : "96",
      "kafka.message.max.bytes" : "1048576"
    }
  )
}
```

### Removing alicloud_alikafka_instance from your configuration

The alicloud_alikafka_instance resource allows you to manage your alikafka instance. A `PostPaid` instance is released when it is destroyed. Destroying a `PrePaid` instance fails with an error unless `force_delete` is set to `true`, in which case the instance is unsubscribed automatically before deletion (available since v2.9.0); you can also unsubscribe it in the Alibaba Cloud console or wait for it to expire. Running `terraform state rm` only removes the resource from the statefile and management without releasing the instance.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_alikafka_instance&spm=docs.r.alikafka_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `deploy_type` - (Required, Int) The deployment type of the instance.

  -> **NOTE:** From version 1.161.0, this attribute supports to be updated. Valid values:

  - `4`: eip/vpc instance
  - `5`: vpc instance.
* `instance_type` - (Optional, ForceNew, Computed, String, Available since v1.253.0) The type of the Instance. Defaults to `alikafka`. Valid values:
  - `alikafka`: Kafka Instance.
  - `alikafka_serverless`: Serverless ApsaraMQ for Kafka Instance.
  - `alikafka_confluent`: ApsaraMQ for Confluent Instance.
* `partition_num` - (Optional, Int, Available since v1.194.0) The number of partitions.
* `topic_quota` - (Deprecated since v1.194.0, Int) The max num of topic can be creation of the instance.
  It has been deprecated since version 1.194.0 and using `partition_num` instead.
  Currently, its value only can be set to 50 when creating it, and finally depends on `partition_num` value: <`topic_quota`> = 1000 + <`partition_num`>.
  Therefore, you can update it by updating the `partition_num`, and it is the only updating path.
* `disk_type` - (Optional, ForceNew, Int) The disk type of the instance. Valid values:
  - `0`: efficient cloud disk.
  - `1`: SSD.

  -> **NOTE:** If `instance_type` is set to `alikafka`, `disk_type` is required.
* `disk_size` - (Optional, Int) The disk size of the instance. When modify this value, it only supports adjust to a greater value.

  -> **NOTE:** If `instance_type` is set to `alikafka`, `disk_size` is required.
* `io_max` - (Optional, Computed, Int) The max value of io of the instance. When modify this value, it only support adjust to a greater value.
* `io_max_spec` - (Optional, Computed, String, Available since v1.201.0) The traffic specification of the instance. We recommend that you configure this parameter.
  - You should specify one of the `io_max` and `io_max_spec` parameters, and `io_max_spec` is recommended.
  - For more information about the valid values, see [Billing](https://www.alibabacloud.com/help/en/message-queue-for-apache-kafka/latest/billing-overview).
* `eip_max` - (Optional, Computed, Int) The max bandwidth of the instance. It will be ignored when `deploy_type = 5`. When modify this value, it only supports adjust to a greater value.
* `resource_group_id` - (Optional, Computed, String, Available since v1.224.0) The ID of the resource group.

  -> **NOTE:** Once you set a value of this property, you cannot set it to an empty string anymore.
* `name` - (Optional, Computed, String) Name of your Kafka instance. The length should between 3 and 64 characters. If not set, will use instance id as instance name.

  -> **NOTE:** If `instance_type` is set to `alikafka_serverless`, this parameter is not supported. The name of a serverless instance cannot be specified and is managed by the system.
* `paid_type` - (Optional, String) The billing method of the instance. Defaults to `PostPaid`. Valid values: `PostPaid`, `PrePaid`. When modify this value, it only support adjust from `PostPaid` to `PrePaid`.

  -> **NOTE:** When you create an instance, the provider maps `paid_type` and `instance_type` to the `PaidType` parameter of the corresponding order API. `PostPaid` instances are created by calling the `CreatePostPayOrder` API, with `PaidType` set to `1` when `instance_type` is `alikafka` or `alikafka_confluent` and `3` when `instance_type` is `alikafka_serverless`. `PrePaid` instances are created by calling the `CreatePrePayOrder` API, with `PaidType` set to `0` when `instance_type` is `alikafka` or `alikafka_serverless` and `4` when `instance_type` is `alikafka_confluent`. After creation, adjusting the billing method from `PostPaid` to `PrePaid` is performed by calling the `ConvertPostPayOrder` API.
* `force_delete` - (Optional, Bool, Available since v2.9.0) Used to forcibly delete a `PrePaid` instance. When set to `true`, the instance is unsubscribed before deletion, which settles the remaining subscription period. When the product stop policy delays the release of the stopped instance beyond the configured `timeouts.delete`, the instance is released asynchronously by the product after the destroy completes. Defaults to `false`.
* `spec_type` - (Optional, String) The instance edition. Defaults to `normal`. Valid values:
  - If `instance_type` is set to `alikafka`. Valid values: `normal`, `professional`, `professionalForHighRead`.
  - If `instance_type` is set to `alikafka_serverless`. Valid values: `basic`, `normal`, `professional`.
  - If `instance_type` is set to `alikafka_confluent`. Valid values: `professional`, `enterprise`.

  -> **NOTE:** `basic` is not supported when `paid_type` is set to `PrePaid`.

  -> **NOTE:** If `spec_type` is `basic`, `serverless_config` must use the larger minimum capacities of the `basic` edition. See [`serverless_config`](#serverless_config) below.
* `vswitch_id` - (Optional, ForceNew, Computed, String) The ID of attaching vswitch to instance.
* `security_group` - (Optional, ForceNew, Computed, String, Available since v1.93.0) The ID of security group for this instance. If the security group is empty, system will create a default one.
* `service_version` - (Optional, Computed, String, Available since v1.112.0) The version of the Instance. Valid values:
  - If `instance_type` is set to `alikafka`. Defaults to `2.2.0`. Valid values: `2.2.0`, `2.6.2`.
  - If `instance_type` is set to `alikafka_serverless`. Defaults to `3.3.1`. Valid values: `3.3.1`.
  - If `instance_type` is set to `alikafka_confluent`. Defaults to `7.4.0`. Valid values: `7.4.0`.
* `config` - (Optional, Computed, String, Available since v1.112.0) The initial configurations of the ApsaraMQ for Kafka instance. The values must be valid JSON strings.
* `kms_key_id` - (Optional, ForceNew, String, Available since v1.180.0) The ID of the key that is used to encrypt data on standard SSDs in the region of the instance. For more information, see [How to use it](https://www.alibabacloud.com/help/en/apsaramq-for-kafka/cloud-message-queue-for-kafka/developer-reference/api-alikafka-2019-09-16-updateinstanceconfig).
* `tags` - (Optional, Map, Available since v1.63.0) A mapping of tags to assign to the resource.
* `vpc_id` - (Optional, ForceNew, Computed, String, Available since v1.185.0) The VPC ID of the instance.
* `zone_id` - (Optional, ForceNew, Computed, String, Available since v1.185.0) The zone ID of the instance. The value can be in zone x or region id-x format.

  -> **NOTE:** : When the available zone is insufficient, another availability zone may be deployed.
* `enable_auto_group` - (Optional, Bool, Available since v1.241.0) Specify whether to enable the flexible group creation feature. Defaults to `false`. Valid values:
  - `true`: Enables the flexible group creation feature.
  - `false`: Disabled the flexible group creation feature.
* `enable_auto_topic` - (Optional, Computed, String, Available since v1.241.0) Specify whether to enable the automatic topic creation feature. Defaults to `disable`. Valid values:
  - `enable`: Enables the automatic topic creation feature.
  - `disable`: Disabled the automatic topic creation feature.
* `default_topic_partition_num` - (Optional, Computed, Int, Available since v1.241.0) The number of partitions in a topic that is automatically created.
* `password` - (Optional, String, Available since v1.253.0) The instance password.

  -> **NOTE:** If `instance_type` is set to `alikafka_confluent`, `password` is required.
* `vswitch_ids` - (Optional, ForceNew, Computed, List, Available since v1.241.0) The IDs of the vSwitches with which the instance is associated.

  -> **NOTE:** If `instance_type` is set to `alikafka` or `alikafka_serverless`, `vswitch_ids` is required. When `instance_type` is set to `alikafka_confluent`, you must specify at least one of the `vswitch_id` and `vswitch_ids`, and if you specify both `vswitch_id` and `vswitch_ids`, only the `vswitch_ids` takes effect.
* `selected_zones` - (Optional, List, Available since v1.195.0) The zones among which you want to deploy the instance. For more information, see [How to use it](https://www.alibabacloud.com/help/en/apsaramq-for-kafka/cloud-message-queue-for-kafka/developer-reference/api-alikafka-2019-09-16-startinstance).
* `serverless_config` - (Optional, Computed, Set, Available since v1.253.0) The parameters configured for the serverless ApsaraMQ for Kafka instance. See [`serverless_config`](#serverless_config) below.

  -> **NOTE:** If `instance_type` is set to `alikafka_serverless`, `serverless_config` is required.
* `confluent_config` - (Optional, Computed, Set, Available since v1.253.0) The configurations of Confluent. See [`confluent_config`](#confluent_config) below.

  -> **NOTE:** If `instance_type` is set to `alikafka_confluent`, `confluent_config` is required.

  -> **NOTE:** Field `io_max`, `disk_size`, `topic_quota`, `eip_max` should follow the following constraints.

| io_max | disk_size(min-max:lag) | topic_quota(min-max:lag) | eip_max(min-max:lag) |
| ------ | ---------------------- | :----------------------: | :------------------: |
| 20     | 500-6100:100           |         50-450:1         |       1-160:1        |
| 30     | 800-6100:100           |         50-450:1         |       1-240:1        |
| 60     | 1400-6100:100          |         80-450:1         |       1-500:1        |
| 90     | 2100-6100:100          |        100-450:1         |       1-500:1        |
| 120    | 2700-6100:100          |        150-450:1         |       1-500:1        |

---

### `serverless_config`

The serverless_config supports the following:

* `reserved_publish_capacity` - (Optional, Int) The reserved capacity for publishing messages. The minimum value is `60`. If `spec_type` is `basic`, the minimum value is `300` and the value must be a multiple of `300`.
* `reserved_subscribe_capacity` - (Optional, Int) The reserved capacity for subscribing to message. The minimum value is `20`. If `spec_type` is `basic`, the minimum value is `100`, the value must be a multiple of `100`, and it cannot be greater than `reserved_publish_capacity`.

  -> **NOTE:** A `basic` serverless instance ordered with a smaller capacity is rejected by the service with `Order.Create.Error` ("Failed to create order"), which does not say that the capacity is the cause.

---

### `confluent_config`

The confluent_config supports the following:

* `kafka_cu` - (Optional, Int) The number of CPU cores of the Kafka broker.
* `kafka_storage` - (Optional, Int) The disk capacity of the Kafka broker.
* `kafka_replica` - (Optional, Int) The number of replicas of the Kafka broker.
* `kafka_rest_proxy_cu` - (Optional, Int) The number of CPU cores of Kafka Rest Proxy.
* `kafka_rest_proxy_replica` - (Optional, Int) The number of replicas of Kafka Rest Proxy.
* `zookeeper_cu` - (Optional, Int) The number of CPU cores of ZooKeeper.
* `zookeeper_storage` - (Optional, Int) The disk capacity of ZooKeeper.
* `zookeeper_replica` - (Optional, ForceNew, Int) The number of replicas of ZooKeeper.
* `control_center_cu` - (Optional, Int) The number of CPU cores of Control Center.
* `control_center_storage` - (Optional, Int) The disk capacity of Control Center.
* `control_center_replica` - (Optional, ForceNew, Int) The number of replicas of Control Center.
* `schema_registry_cu` - (Optional, Int) The number of CPU cores of Schema Registry.
* `schema_registry_replica` - (Optional, Int) The number of replicas of Schema Registry.
* `connect_cu` - (Optional, Int) The number of CPU cores of Connect.
* `connect_replica` - (Optional, Int) The number of replicas of Connect.
* `ksql_cu` - (Optional, Int) The number of CPU cores of ksqlDB.
* `ksql_storage` - (Optional, Int) The disk capacity of ksqlDB.
* `ksql_replica` - (Optional, Int) The number of replicas of ksqlDB.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Instance.
* `end_point` - (String) The EndPoint to access the kafka instance.
* `ssl_endpoint` - (String, Available since v1.234.0) The Secure Sockets Layer (SSL) endpoint of the instance in IP address mode.
* `domain_endpoint` - (String, Available since v1.234.0) The default endpoint of the instance in domain name mode.
* `ssl_domain_endpoint` - (String, Available since v1.234.0) The SSL endpoint of the instance in domain name mode.
* `sasl_domain_endpoint` - (String, Available since v1.234.0) The Simple Authentication and Security Layer (SASL) endpoint of the instance in domain name mode.
* `vpc_sasl_domain_endpoint` - (String, Available since v1.283.0) The IP-based endpoint for SASL access over a VPC.
* `topic_num_of_buy` - (Int, Available since v1.214.1) The number of purchased topics.
* `topic_used` - (Int, Available since v1.214.1) The number of used topics.
* `topic_left` - (Int, Available since v1.214.1) The number of available topics.
* `partition_used` - (Int, Available since v1.214.1) The number of used partitions.
* `partition_left` - (Int, Available since v1.214.1) The number of available partitions.
* `group_used` - (Int, Available since v1.214.1) The number of used groups.
* `group_left` - (Int, Available since v1.214.1) The number of available groups.
* `is_partition_buy` - (Int, Available since v1.214.1) The method that you use to purchase partitions.
* `status` - (Int) The status of the instance.

## Timeouts

-> **NOTE:** Available since v1.180.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 60 mins) Used when create the resource.
* `update` - (Defaults to 120 mins) Used when update the resource.
* `delete` - (Defaults to 30 mins) Used when delete the resource.

## Import

AliKafka instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_alikafka_instance.example <id>
```
