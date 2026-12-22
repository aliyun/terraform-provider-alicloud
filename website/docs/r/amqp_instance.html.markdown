---
subcategory: "RabbitMQ (AMQP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_amqp_instance"
description: |-
  Provides a Alicloud RabbitMQ (AMQP) Instance resource.
---

# alicloud_amqp_instance

Provides a RabbitMQ (AMQP) Instance resource.

The instance of Amqp.

For information about RabbitMQ (AMQP) Instance and how to use it, see [What is Instance](https://www.alibabacloud.com/help/en/message-queue-for-rabbitmq/latest/createinstance).

-> **NOTE:** Available since v1.128.0.

## Example Usage

Create a RabbitMQ (AMQP) enterprise edition Instance.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_amqp_instance&exampleId=245eb6fa-b3c6-fff4-f584-1ee4248fc423c0181288&activeTab=example&spm=docs.r.amqp_instance.0.245eb6fab3&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_amqp_instance" "default" {
  instance_name  = var.name
  instance_type  = "enterprise"
  max_tps        = "1000"
  queue_capacity = "50"
  period_cycle   = "Year"
  support_eip    = "false"
  period         = "1"
  auto_renew     = "true"
  payment_type   = "Subscription"
}
```

Create a RabbitMQ (AMQP) serverless edition Instance.
<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_amqp_instance&exampleId=b34af7bf-3b36-1d1d-2e09-c25cf4259857d88194c2&activeTab=example&spm=docs.r.amqp_instance.1.b34af7bf3b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_security_groups" "default" {
  vpc_id     = data.alicloud_vpcs.default.ids.0
  name_regex = "default-NODELETING"
}

resource "alicloud_amqp_instance" "default" {
  instance_name          = var.name
  payment_type           = "PayAsYouGo"
  vpc_id                 = data.alicloud_vswitches.default.vpc_id
  vswitch_ids            = [data.alicloud_vswitches.default.ids.0, data.alicloud_vswitches.default.ids.1]
  security_group_id      = data.alicloud_security_groups.default.ids.0
  serverless_charge_type = "onDemand"
}
```

Create a RabbitMQ (AMQP) serverless instance with the provisioned (reserved + elastic) billing type.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_amqp_instance&exampleId=a4b19e84-fbe2-0ea9-da1c-ea143fb189f92c01cb18&activeTab=example&spm=docs.r.amqp_instance.2.a4b19e84fb&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_security_groups" "default" {
  vpc_id     = data.alicloud_vpcs.default.ids.0
  name_regex = "default-NODELETING"
}

resource "alicloud_amqp_instance" "default" {
  instance_name          = var.name
  payment_type           = "PayAsYouGo"
  vpc_id                 = data.alicloud_vswitches.default.vpc_id
  vswitch_ids            = [data.alicloud_vswitches.default.ids.0, data.alicloud_vswitches.default.ids.1]
  security_group_id      = data.alicloud_security_groups.default.ids.0
  serverless_charge_type = "provisioned"
  edition                = "dedicated"
  provisioned_capacity   = "20000"
}
```

Create a RabbitMQ (AMQP) serverless instance with the provisioned (reserved + elastic, shared architecture) billing type.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_amqp_instance&exampleId=9e96b870-cf6a-156c-5db1-1c44d3537abd6598629b&activeTab=example&spm=docs.r.amqp_instance.3.9e96b870cf&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

data "alicloud_security_groups" "default" {
  vpc_id     = data.alicloud_vpcs.default.ids.0
  name_regex = "default-NODELETING"
}

resource "alicloud_amqp_instance" "default" {
  instance_name          = var.name
  payment_type           = "PayAsYouGo"
  vpc_id                 = data.alicloud_vswitches.default.vpc_id
  vswitch_ids            = [data.alicloud_vswitches.default.ids.0, data.alicloud_vswitches.default.ids.1]
  security_group_id      = data.alicloud_security_groups.default.ids.0
  serverless_charge_type = "provisioned"
  edition                = "shared"
  provisioned_capacity   = "20000"
}
```

### Serverless billing modes and parameter combinations

A Serverless instance (`payment_type = "PayAsYouGo"`) supports the following billing modes. The combination of `serverless_charge_type` and `edition` determines the deployment architecture and how `provisioned_capacity` is consumed:

| Billing mode | `serverless_charge_type` | `edition` | `provisioned_capacity` | Description |
| --- | --- | --- | --- | --- |
| Pay-as-you-go (cumulative) | `onDemand` | not required | not applicable | Billed by actual traffic usage on a shared architecture. |
| Reserved + elastic (shared) | `provisioned` | `shared` | set the reserved TPS capacity | Reserved baseline TPS with elastic burst on a shared architecture. |
| Reserved + elastic (dedicated) | `provisioned` | `dedicated` | set the reserved TPS capacity | Reserved baseline TPS with elastic burst on a dedicated (isolated) architecture. |

-> **NOTE:** For `provisioned` instances, `edition` distinguishes the deployment architecture. Modifying `edition` triggers instance cluster migration; submit a ticket before changing it. Storage encryption (`encrypted_instance = true`) is only supported on the `provisioned` + `dedicated` combination.

### Deleting `alicloud_amqp_instance` or removing it from your configuration

This resource supports destroying both post-paid and subscription instances. Post-paid instances (`payment_type = "PayAsYouGo"`, including Serverless instances) are released through the `amqp-open DeleteInstance` API, and subscription (`payment_type = "Subscription"`) instances are unsubscribed through the BSS `RefundInstance` API. Deleting the resource or removing it from your configuration removes it from your state file and releases the instance; Terraform waits until the instance no longer exists before completing.

-> **NOTE:** To keep the instance managed outside of Terraform without releasing it, use `lifecycle { prevent_destroy = true }` or `terraform state rm` instead of removing the resource block; simply removing the block releases the instance.

-> **NOTE:** Unsubscribing a subscription instance is subject to BSS business rules (for example, an existing refunding order blocks a new refund) and may take longer than the default `delete` timeout (5 minutes, of which 3 minutes are a fixed initial delay before polling). If the refund is slow to take effect, raise `timeouts { delete = ... }` accordingly. Destroy is idempotent: re-running destroy after the instance is already released or the refund order already exists succeeds without error.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_amqp_instance&spm=docs.r.amqp_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auth_model` - (Optional, String, Available since v1.285.0) The authentication mode of the instance. Default value: `ram`. Valid values:
  - `ram`: RAM authentication.
  - `openSource`: Open source authentication.

  -> **NOTE:** `auth_model` only takes effect when creating a new instance. It cannot be modified or queried on an existing instance.

* `auto_renew` - (Optional, Bool, Available since v1.129.0) Renewal method. Automatic renewal: true; Manual renewal: false. When RenewalStatus has a value, the value of RenewalStatus shall prevail.
* `edition` - (Optional, Computed, String, Available since v1.266.0) The deployment architecture for Serverless instances. Valid values:
  - `shared`: Shared architecture, applicable to reserved + elastic (shared) and pay-as-you-go editions.
  - `dedicated`: Dedicated architecture, applicable to reserved + elastic (dedicated) editions.

  -> **NOTE:**  Modifying the Edition parameter triggers instance cluster migration. Before making this change, submit a ticket to the cloud service team. [Submit a Ticket](https://smartservice.console.aliyun.com/service/create-ticket?entrance=100&product=rabbitmq)

* `encrypted_instance` - (Optional, ForceNew, Computed, Bool) Whether to enable storage encryption when creating the instance. When set to `true`, `kms_key_id` must also be specified. AMQP currently supports storage encryption for the following SKU combinations:
  - `instance_type = "vip"`.
  - `payment_type = "PayAsYouGo"`, `serverless_charge_type = "provisioned"`, and `edition = "dedicated"`.

  -> **NOTE:** SKU eligibility is validated by the AMQP API when the instance is created, and unsupported combinations are rejected by the backend. Storage encryption cannot be enabled or modified after creation. Changing `encrypted_instance` replaces the instance.

* `instance_name` - (Optional, Computed, String) The instance name.
* `instance_type` - (Optional, Computed, String) Instance type. Valid values:
  - `professional`: professional Edition
  - `enterprise`: enterprise Edition
  - `vip`: Platinum Edition.
  - `serverless`: Serverless Edition.

  -> **NOTE:** Do not set `instance_type` when creating a serverless instance. Set `payment_type = "PayAsYouGo"` and choose `serverless_charge_type = "onDemand"` or `serverless_charge_type = "provisioned"`.
* `listener_mode` - (Optional, ForceNew, Computed, String, Available since v1.274.0) The Listener mode. Valid values: `tcp_and_ssl`, `ssl_only`.
* `kms_key_id` - (Optional, ForceNew, String) The ID of the KMS key used for storage encryption. The key must be in the same region as the instance, enabled, symmetric, and usable for encryption and decryption. This argument must be specified together with `encrypted_instance = true` when the instance is created. Changing `kms_key_id` replaces the instance.
* `max_connections` - (Optional, Computed, Int, Available since v1.129.0) The maximum number of connections, according to the value given on the purchase page of the cloud message queue RabbitMQ version console.
* `max_eip_tps` - (Optional, Computed, String) Peak TPS traffic of the public network, which must be a multiple of 128, unit: times per second.
* `max_tps` - (Optional, Computed, String) Configure the private network TPS traffic peak, please set the value according to the cloud message queue RabbitMQ version of the console purchase page given.
* `modify_type` - (Optional, String) This parameter must be provided while you change the instance specification. Type of instance lifting and lowering:
  - `Upgrade`: Upgrade
  - `Downgrade`: Downgrading.
* `payment_type` - (Required, ForceNew, String) The Payment type. Valid value:
  - `Subscription`: Pre-paid.
  - `PayAsYouGo`: Post-paid, and for serverless Edition.
* `period` - (Optional, Int) Prepayment cycle, unit: periodCycle. This parameter is valid when PaymentType is set to Subscription.
* `period_cycle` - (Optional, String, Available since v1.129.0) Prepaid cycle units. Value: Month, Year. Valid values: `Month`, `Year`.
* `provisioned_capacity` - (Optional, Int, Available since v1.266.0) The provisioned TPS capacity for reserved + elastic instances.
* `queue_capacity` - (Optional, Computed, String) Configure the maximum number of queues. The value range is as follows:  Professional version:[50,1000], minimum modification step size is 5  Enterprise Edition:[200,6000], minimum modification step size is 100  Platinum version:[10000,80000], minimum modification step size is 100.
* `renewal_duration` - (Optional, Computed, Int) The number of automatic renewal cycles.
* `renewal_duration_unit` - (Optional, Computed, String) Auto-Renewal Cycle Unit Values Include: Month: Month. Year: Years. Valid values: `Month`, `Year`.
* `renewal_status` - (Optional, Computed, String) The renewal status. Value: AutoRenewal: automatic renewal. ManualRenewal: manual renewal. NotRenewal: no renewal. Valid values: `AutoRenewal`, `ManualRenewal`, `NotRenewal`.
* `serverless_charge_type` - (Optional, String, Available since v1.129.0) The billing type of the serverless instance. Valid values: `onDemand`, `provisioned`.
* `serverless_switch` - (Optional, Computed, Bool, Available since v1.283.0) Whether to enable the Serverless elastic capability on the instance.
  - `true`: Enable. The instance's maximum TPS is increased to base TPS multiplied by an edition factor (1.5x for Professional Edition, 2x for Enterprise and Platinum Edition).
  - `false`: Disable. The instance's maximum TPS reverts to its original base TPS.
* `storage_size` - (Optional, Computed, String) Configure the message storage space. Unit: GB. The value is as follows:  Professional Edition and Enterprise Edition: Fixed to 0. Description A value of 0 indicates that the Professional Edition and Enterprise Edition instances do not charge storage fees, but do not have storage space. Platinum version example: m × 100, where the value range of m is [7,28].
* `support_eip` - (Optional, Bool) Whether to support public network.
* `support_tracing` - (Optional, Bool) Whether to activate the message trace function. The values are as follows:  true: Enable message trace function false: message trace function is not enabled Description The Platinum Edition instance provides the 15-day message trace function free of charge. The trace function can only be enabled and the trace storage duration can only be set to 15 days. For instances of other specifications, you can enable or disable the trace function.
* `tags` - (Optional, Map, Available since v1.283.0) A mapping of tags to assign to the resource.
* `tracing_storage_time` - (Optional, Computed, Int) Configure the storage duration of message traces. Unit: Days. The value is as follows:  3:3 days 7:7 days 15:15 days This parameter is valid when SupportTracing is true.
* `vpc_id` - (Optional, ForceNew, String, Available since v1.274.0) The ID of the VPC.

  -> **NOTE:** From version 1.274.0, `vpc_id` is required.
* `vswitch_ids` - (Optional, ForceNew, List, Available since v1.274.0) The IDs of the vSwitches with which the instance is associated. `vswitch_ids` only supports setting two values.

  -> **NOTE:** From version 1.274.0, `vswitch_ids` is required.
* `security_group_id` - (Optional, ForceNew, String, Available since v1.274.0) The ID of the security group.

  -> **NOTE:** From version 1.274.0, `security_group_id` is required.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The time when the order was created. Unix timestamp, to millisecond level.
* `status` - (String) The status of the resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when create the Instance.
* `delete` - (Defaults to 5 mins) Used when delete the Instance.
* `update` - (Defaults to 30 mins) Used when update the Instance.

## Import

Amqp Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_amqp_instance.example <id>
```
