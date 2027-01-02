---
subcategory: "RocketMQ"
layout: "alicloud"
page_title: "Alicloud: alicloud_rocketmq_instance"
description: |-
  Provides a Alicloud RocketMQ Instance resource.
---

# alicloud_rocketmq_instance

Provides a RocketMQ Instance resource.

For information about RocketMQ Instance and how to use it, see [What is Instance](https://www.alibabacloud.com/help/en/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/developer-reference/api-rocketmq-2022-08-01-createinstance).

-> **NOTE:** Available since v1.212.0.

-> **NOTE:** From `v2.3.0`, destroying a `Subscription` (prepaid) instance automatically unsubscribes it through the BssOpenApi `RefundInstance` API with `ImmediatelyRelease` enabled and waits for the instance to be released before clearing the Terraform state. If the refund cannot be confirmed (for example the commodity is not supported for self-service refund), the Terraform state is retained so the destroy can be retried. In versions prior to `v2.3.0` (including v1.294.0), prepaid instances are not unsubscribed on destroy; you must manually unsubscribe them in the console. A `PayAsYouGo` (postpaid) instance keeps using the RocketMQ `DeleteInstance` API.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_rocketmq_instance&exampleId=5199e5cc-8d43-774f-d40d-aaf29b7f798cd525e360&activeTab=example&spm=docs.r.rocketmq_instance.0.5199e5cc8d&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "createVPC" {
  description = "example"
  cidr_block  = "172.16.0.0/12"
  vpc_name    = var.name
}

resource "alicloud_vswitch" "createVSwitch" {
  description  = "example"
  vpc_id       = alicloud_vpc.createVPC.id
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_rocketmq_instance" "default" {
  product_info {
    msg_process_spec       = "rmq.u2.10xlarge"
    send_receive_ratio     = "0.3"
    message_retention_time = "70"
  }
  service_code      = "rmq"
  payment_type      = "PayAsYouGo"
  instance_name     = var.name
  sub_series_code   = "cluster_ha"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  remark            = "example"
  ip_whitelists     = ["192.168.0.0/16", "10.10.0.0/16", "172.168.0.0/16"]
  tags = {
    Created = "TF"
    For     = "example"
  }
  series_code = "ultimate"
  network_info {
    vpc_info {
      vpc_id = alicloud_vpc.createVPC.id
      vswitches {
        vswitch_id = alicloud_vswitch.createVSwitch.id
      }
    }
    internet_info {
      internet_spec      = "enable"
      flow_out_type      = "payByBandwidth"
      flow_out_bandwidth = "30"
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_rocketmq_instance&spm=docs.r.rocketmq_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `acl_info` - (Optional, Computed, Set, Available since v1.245.0) The access control list for the instance. See [`acl_info`](#acl_info) below.
* `auto_renew` - (Optional, Bool) Whether to enable auto-renewal. This parameter is only applicable when the payment type for the instance is Subscription (prepaid).
  - `true`: Enable auto-renewal
  - `false`: Disable auto-renewal
* `auto_renew_period` - (Optional, Int) Auto-renewal period. This parameter is only valid when auto-renewal is enabled. Unit: months.

  The valid values are as follows:
  - Monthly renewal: 1, 2, 3, 6, 12
* `auto_renew_period_unit` - (Optional, Computed, String) The minimum periodic unit for the duration of auto-renewal. This parameter is only valid when auto-renewal is enabled. Valid values: `Month`, `Year`.
* `commodity_code` - (Optional, ForceNew, Computed, String, Available since v1.231.0) Commodity code

  Domestic station (China) values:

  ons_rmqsub_public_cn: Package year and month instance

  ons_rmqpost_public_cn: Pay-As-You-Go instance

  ons_rmqsrvlesspost_public_cn: Serverless instance

  International station values:

  ons_rmqsub_public_intl: Package year and month instance

  ons_rmqpost_public_intl: Pay-As-You-Go instance

  ons_rmqsrvlesspost_public_intl: Serverless instance. Valid values: `ons_rmqsub_public_cn`, `ons_rmqpost_public_cn`, `ons_rmqsrvlesspost_public_cn`, `ons_rmqsub_public_intl`, `ons_rmqpost_public_intl`, `ons_rmqsrvlesspost_public_intl`.
* `instance_name` - (Optional, String) The name of instance
* `ip_whitelists` - (Optional, Computed, Set, Available since v1.245.0) The ip whitelist.
* `network_info` - (Required, Set) Instance network configuration information See [`network_info`](#network_info) below.
* `payment_type` - (Required, ForceNew, String) The payment type for the instance. Alibaba Cloud Message Queue RocketMQ version supports two types of payment:

  The parameter values are as follows:
  - `PayAsYouGo`: Pay-as-you-go, a post-payment model where you pay after usage.
  - `Subscription`: Subscription-based, a pre-payment model where you pay before usage.

  For more information, please refer to [Billing Methods](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/overview-2).
* `period` - (Optional, Int) Duration of purchase. This parameter is only valid when the payment type for the instance is Subscription (prepaid).

  The valid values are as follows:
  - Monthly purchase: 1, 2, 3, 4, 5, 6
  - Annual purchase: 1, 2, 3
* `period_unit` - (Optional, Computed, String) The minimum periodic unit for the duration of purchase.

  The parameter values are as follows:
  - `Month`: Purchase on a monthly basis
  - `Year`: Purchase on an annual basis
* `product_info` - (Optional, ForceNew, List) product info See [`product_info`](#product_info) below.
* `remark` - (Optional, String) Custom description
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group
* `series_code` - (Required, ForceNew, String) The primary series encoding for the instance. For specific differences between the primary series, please refer to [Product Selection](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/instance-selection).

  The parameter values are as follows:
  - `standard`: Standard Edition
  - `ultimate`: Platinum Edition
  - `professional`: Professional Edition
* `service_code` - (Required, ForceNew, String) The code of the service code instance. The code of the RocketMQ is rmq.
* `software` - (Optional, Computed, List) Instance software information. See [`software`](#software) below.
* `sub_series_code` - (Required, ForceNew, String) The sub-series encoding for the instance. For specific differences between the sub-series, please refer to [Product Selection](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/instance-selection).

  The parameter values are as follows:
  - `cluster_ha`: Cluster High Availability Edition
  - `single_node`: Single Node Testing Edition
  - `serverless`: Serverless instance

  -> **NOTE:** From version 1.245.0, `sub_series_code` can be set to `serverless`.
  When selecting the primary series as ultimate (Platinum Edition), the sub-series can only be chosen as cluster_ha (Cluster High Availability Edition).
* `tags` - (Optional, Map) The resource label.

---

### `acl_info`

The acl_info supports the following:

* `acl_types` - (Optional, Computed, List) The authentication type of the instance. Valid values:
  - `default`: Intelligent identity authentication.
  - `apache_acl`: Access control list (ACL) identity authentication.
* `default_vpc_auth_free` - (Optional, Computed, Bool) Indicates whether the authentication-free in VPCs feature is enabled. Indicates whether the authentication-free in VPCs feature is enabled. Valid values:
  - `true`: Enable secret-free access.
  - `false`: Turn off secret-free access.

---

### `network_info`

The network_info supports the following:

* `internet_info` - (Required, ForceNew, Set) instance internet info. See [`internet_info`](#network_info-internet_info) below.
* `vpc_info` - (Required, ForceNew, Set) Proprietary network information. See [`vpc_info`](#network_info-vpc_info) below.

---

### `network_info-internet_info`

The network_info-internet_info supports the following:

* `flow_out_bandwidth` - (Optional, ForceNew, Int) Public network bandwidth specification. Unit: Mb/s.  This field should only be filled when the public network billing type is set to payByBandwidth.  The value range is [1 - 1000].
* `flow_out_type` - (Required, ForceNew, String) Public network billing type.  Parameter values are as follows:
  - `payByBandwidth`: Fixed bandwidth billing. This parameter must be set to the value when public network access is enabled.
  - `uninvolved`: Not involved. This parameter must be set to the value when public network access is disabled.
* `internet_spec` - (Required, ForceNew, String) Whether to enable public network access.  The parameter values are as follows:
  - `enable`: Enable public network access
  - `disable`: Disable public network access   Instances by default support VPC access. If public network access is enabled, Alibaba Cloud Message Queue RocketMQ version will incur charges for public network outbound bandwidth. For specific billing information, please refer to [Public Network Access Fees](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/internet-access-fee).
* `ip_whitelist` - (Optional, List, Deprecated since v1.245.0) Field `ip_whitelist` has been deprecated from provider version 1.245.0. New field `ip_whitelists` instead.

---

### `network_info-vpc_info`

The network_info-vpc_info supports the following:

* `security_group_ids` - (Optional, ForceNew, String, Available since v1.231.0) Security group id.
* `vswitch_id` - (Optional, ForceNew, Deprecated since v1.231.0, String) Field `vswitch_id` has been deprecated from provider version 1.245.0. New field `vswitches` instead.
* `vswitches` - (Optional, ForceNew, Computed, Set, Available since v1.231.0) Multiple VSwitches. At least two VSwitches are required for a serverless instance. Only serverless instances support multiple VSwitches; instances of other types support only one VSwitch. See [`vswitches`](#network_info-vpc_info-vswitches) below.
* `vpc_id` - (Required, ForceNew, String) Proprietary Network.

---

### `network_info-vpc_info-vswitches`

The network_info-vpc_info-vswitches supports the following:

* `vswitch_id` - (Optional, ForceNew, Computed, String) VPC switch id.

---

### `product_info`

The product_info supports the following:

* `auto_scaling` - (Optional, Computed, Bool) is open auto scaling. If not specified, the value on the server side is retained.
* `message_retention_time` - (Optional, Int) Duration of message retention. Unit: hours.  For the range of values, please refer to [Usage Limits](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/usage-limits)>Resource Quotas>Limitations on Message Retention.  The message storage in AlibabaCloud RocketMQ is fully implemented in a serverless and elastic manner, with charges based on the actual storage space. You can control the storage capacity of messages by adjusting the duration of message retention. For more information, please see [Storage Fees](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/storage-fees).
* `msg_process_spec` - (Required, ForceNew, String) Message sending and receiving calculation specifications. For details about the upper limit for sending and receiving messages, see [Instance Specifications](https://help.aliyun.com/zh/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/product-overview/instance-specifications).
* `send_receive_ratio` - (Optional, Computed, Float) message send receive ratio.  Value range: [0.05, 0.5].
* `storage_encryption` - (Optional, ForceNew, Bool, Available since v1.245.0) Specifies whether to enable the encryption at rest feature. Valid values: `true`, `false`.
* `storage_secret_key` - (Optional, ForceNew, String, Available since v1.245.0) The key for encryption at rest.
* `trace_on` - (Optional, Computed, Bool, Available since v1.245.0) Whether to enable the message trace function. Valid values: `true`, `false`.

---

### `software`

The software supports the following:

* `maintain_time` - (Optional, Deprecated, String) The RocketMQ API has deprecated this maintenance-window setting. Omit it from new configurations; existing state remains readable. See [GetInstance](https://help.aliyun.com/en/apsaramq-for-rocketmq/cloud-message-queue-rocketmq-5-x-series/developer-reference/api-rocketmq-2022-08-01-getinstance).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `network_info` - Instance network configuration information
* `product_info` - product info
* `region_id` - (String, Available since v1.245.0) The ID of the region in which the instance resides.
* `software` - Instance software information.
* `status` - (String) The status of the instance

---

### `network_info`

The network_info supports the following attributes:

* `endpoints` - Access point list.

---

### `network_info-endpoints`

The endpoints supports the following attributes:

* `endpoint_type` - (String) Access point type.
* `endpoint_url` - (String) Access point address.
* `ip_white_list` - (List) White list of access addresses.

---

### `product_info`

The product_info supports the following attributes:

* `support_auto_scaling` - (Bool) is support auto scaling.

---

### `software`

The software supports the following attributes:

* `software_version` - (String) Software version.
* `upgrade_method` - (String) Upgrade method.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 35 mins) Used when create the Instance.
* `delete` - (Defaults to 35 mins) Used when delete the Instance.
* `update` - (Defaults to 35 mins) Used when update the Instance.

## Import

RocketMQ Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_rocketmq_instance.example <id>
```
