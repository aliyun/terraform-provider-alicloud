---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_delivery"
description: |-
  Provides a Alicloud Config Delivery resource.
---

# alicloud_config_delivery

Provides a Config Delivery resource.

Delivery channel of current account.

For information about Config Delivery and how to use it, see [What is Delivery](https://www.alibabacloud.com/help/en/cloud-config/latest/api-config-2020-09-07-createconfigdeliverychannel).

-> **NOTE:** Available since v1.171.0.

-> **NOTE:** Before you create a delivery channel, the destination must already exist: the OSS bucket, the Log Service project and Logstore, or the MNS topic. Cloud Config must be enabled, and it writes to the destination through the service-linked role `AliyunServiceRoleForConfig`, which is created automatically when you enable Cloud Config or add a member account to an account group. A single account can create up to 5 delivery channels. After a delivery channel is created, it is enabled by default and starts delivering the selected events to the destination.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_config_delivery&exampleId=94bc6be0-0706-c516-f65b-98d16244daf9d9cc80f7&activeTab=example&spm=docs.r.config_delivery.0.94bc6be007&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example-sls"
}
data "alicloud_account" "this" {}
data "alicloud_regions" "this" {
  current = true
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}
resource "alicloud_log_store" "default" {
  logstore_name = var.name
  project_name  = alicloud_log_project.default.project_name
}

resource "alicloud_config_delivery" "default" {
  configuration_item_change_notification = true
  non_compliant_notification             = true
  delivery_channel_name                  = var.name
  delivery_channel_target_arn            = "acs:log:${data.alicloud_regions.this.ids.0}:${data.alicloud_account.this.id}:project/${alicloud_log_project.default.project_name}/logstore/${alicloud_log_store.default.logstore_name}"
  delivery_channel_type                  = "SLS"
  description                            = var.name
}
```

### OSS Usage

The following example shows how to create a delivery channel that delivers resource change logs and scheduled resource snapshots to an OSS bucket.

```terraform
variable "name" {
  default = "tf-example-oss"
}

data "alicloud_account" "this" {}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

locals {
  region = replace(alicloud_oss_bucket.default.location, "oss-", "")
  uid    = data.alicloud_account.this.id
}

resource "alicloud_oss_bucket" "default" {
  bucket        = "${var.name}-${random_integer.default.result}"
  force_destroy = true
}

resource "alicloud_config_delivery" "default" {
  configuration_item_change_notification = true
  configuration_snapshot                 = true
  delivery_channel_name                  = var.name
  delivery_channel_target_arn            = "acs:oss:${local.region}:${local.uid}:${alicloud_oss_bucket.default.bucket}"
  delivery_channel_type                  = "OSS"
  description                            = var.name
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_config_delivery&spm=docs.r.config_delivery.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `compliant_snapshot` - (Optional, Computed, Bool, Available since v2.9.0) Indicates whether the specified destination receives resource compliance snapshots. Cloud Config delivers resource compliance and non-compliance information to Log Service. Valid values:
  - `true`: The specified destination receives resource compliance snapshots.
  - `false`: The specified destination does not receive resource compliance snapshots.
  If you do not set this parameter when you create the delivery channel, the value defaults to `false`. Removing this argument from an existing configuration retains the previously configured value; set a new value to change it.
* `configuration_item_change_notification` - (Optional, Bool) Indicates whether the specified destination receives resource change logs. If the value of this parameter is true, Cloud Config delivers the resource change logs to OSS, Log Service, or MNS when the configurations of the resources change. Valid values:
  - `true`: The specified destination receives resource change logs.
  - `false`: The specified destination does not receive resource change logs.
* `configuration_snapshot` - (Optional, Bool) Indicates whether the specified destination receives scheduled resource snapshots. Cloud Config delivers scheduled resource snapshots at 04:00Z and 16:00Z to OSS, MNS, or Log Service every day. The time is displayed in UTC. Valid values:
  - `true`: The specified destination receives scheduled resource snapshots.
  - `false`: The specified destination does not receive scheduled resource snapshots.
* `delivery_channel_condition` - (Optional, String) The rule that is attached to the delivery channel.

* `configuration_item_change_notification` - (Optional, Bool) Indicates whether the specified destination receives resource change logs. If the value of this parameter is true, Cloud Config delivers the resource change logs to OSS, Log Service, or MNS when the configurations of the resources change. Valid values:
  - `true`: The specified destination receives resource change logs.
  - `false`: The specified destination does not receive resource change logs.
* `configuration_snapshot` - (Optional, Bool) Indicates whether the specified destination receives scheduled resource snapshots. Cloud Config delivers scheduled resource snapshots at 04:00Z and 16:00Z to OSS, MNS, or Log Service every day. The time is displayed in UTC. Valid values:
  - `true`: The specified destination receives scheduled resource snapshots.
  - `false`: The specified destination does not receive scheduled resource snapshots.
* `delivery_channel_condition` - (Optional, String) The rule that is attached to the delivery channel.

  This parameter is available when you deliver data of all types to MNS or deliver snapshots to Log Service.

  If you specify the risk level or resource types for subscription events, this is as follows:

  The lowest risk level of the events to which you want to subscribe is in the following format: {"filterType":"RuleRiskLevel","value":"1","multiple":false}, The value field indicates the risk level of the events to which you want to subscribe. Valid values: `1`, `2`, and `3`. The value 1 indicates the high risk level, the value 2 indicates the medium risk level, and the value 3 indicates the low risk level.

  The setting of the resource types of the events to which you want to subscribe is in the following format: {"filterType":"ResourceType","values":["ACS::ACK::Cluster","ACS::ActionTrail::Trail","ACS::CBWP::CommonBandwidthPackage"],"multiple":true}, The values field indicates the resource types of the events to which you want to subscribe. The value of the field is a JSON array.

  Examples:[{"filterType":"ResourceType","values":["ACS::ActionTrail::Trail","ACS::CBWP::CommonBandwidthPackage","ACS::CDN::Domain","ACS::CEN::CenBandwidthPackage","ACS::CEN::CenInstance","ACS::CEN::Flowlog","ACS::DdosCoo::Instance"],"multiple":true}].
* `delivery_channel_name` - (Optional, String) The name of the delivery channel.
* `delivery_channel_target_arn` - (Required, String) The ARN of the delivery destination.
  - If the value of the `delivery_channel_type` parameter is `OSS`, the value of this parameter is the ARN of the destination OSS bucket, in the format `acs:oss:{RegionId}:{accountId}:{bucketName}`. `RegionId` is the region ID of the OSS bucket (for example, `cn-shanghai`), `accountId` is the ID of the Alibaba Cloud account, and `bucketName` is the name of the OSS bucket. For example, `acs:oss:cn-shanghai:100931896542****:new-bucket`. Do not add an `oss://` prefix, and do not omit the `RegionId` or `accountId` segment: an ARN such as `acs:oss:::bucketName` is invalid and is rejected by the server with `Invalid.DeliveryChannelTargetArn.Format`.
  - If the value of the `delivery_channel_type` parameter is `MNS`, the value of this parameter is the ARN of the destination MNS topic, in the format `acs:mns:{RegionId}:{accountId}:/topics/{topicName}`.
  - If the value of the `delivery_channel_type` parameter is `SLS`, the value of this parameter is the ARN of the destination Log Service Logstore, in the format `acs:log:{RegionId}:{accountId}:project/{projectName}/logstore/{logstoreName}`.
* `delivery_channel_type` - (Required, ForceNew, String) The type of the delivery channel. Valid values:
  - `OSS`: Object Storage Service (OSS)
  - `MNS`: Message Service (MNS)
  - `SLS`: Log Service
* `delivery_snapshot_time` - (Optional, Computed, String, Available since v2.9.0) The time when the scheduled resource snapshots are delivered every day. The time is in the `HH:mmZ` format, for example, `09:10Z`. This parameter takes effect when `configuration_snapshot` is set to `true`. If you do not set this parameter when you create the delivery channel, the snapshots are delivered at `04:00Z` and `16:00Z` every day. Removing this argument from an existing configuration retains the previously configured value; set a new value to change it.
* `description` - (Optional, String) The description of the delivery channel.
* `non_compliant_notification` - (Optional, Bool) Indicates whether the specified destination receives resource non-compliance events. If the value of this parameter is true, Cloud Config delivers resource non-compliance events to Log Service or MNS when resources are evaluated as non-compliant. Valid values:
  - `true`: The specified destination receives resource non-compliance events.
  - `false`: The specified destination does not receive resource non-compliance events.
* `oversized_data_oss_target_arn` - (Optional, String) The OSS ARN of the destination bucket that stores oversized data. When the delivered data exceeds the size limit of the delivery channel, Cloud Config stores the oversized data in the specified OSS bucket. The value must be in the following format: `acs:oss:{RegionId}:{accountId}:{bucketName}`. This parameter is only supported for the `SLS` and `MNS` delivery channels: the size limit is 1 MB for `SLS` and 64 KB for `MNS`. If this parameter is not specified, Cloud Config delivers only the summary information. This parameter is not the regular target of an `OSS` delivery channel; use `delivery_channel_target_arn` to specify the OSS bucket for an `OSS` delivery channel.
* `status` - (Optional, Computed, Int) The status of the delivery channel. Valid values:
  - `0`: The delivery channel is disabled. The most recent delivery configuration is retained, but the resource data is no longer delivered.
  - `1`: The delivery channel is enabled. Defaults to `1`. After a delivery channel is created, it is enabled by default and starts delivering the selected events to the destination.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `delivery_channel_id` - (String) The ID of the delivery channel. It is the same as the resource `id`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Delivery.
* `delete` - (Defaults to 5 mins) Used when delete the Delivery.
* `update` - (Defaults to 5 mins) Used when update the Delivery.

## Import

Config Delivery can be imported using the id, e.g.

```shell
$ terraform import alicloud_config_delivery.example <id>
```
