---
subcategory: "Tair (Redis OSS-Compatible) And Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_redis_tair_ai_gateway_instances"
description: |-
  Provides a list of Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair AI Gateway Instances to the user.
---

# alicloud_redis_tair_ai_gateway_instances

This data source provides the Tair AI Gateway Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.4.0.

## Example Usage

Basic Usage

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
  default = "terraform-example"
}

data "alicloud_kvstore_zones" "default" {
}

data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_kvstore_zones.default.zones.0.id
}

locals {
  vswitch_id = data.alicloud_vswitches.default.ids.0
  zone_id    = data.alicloud_kvstore_zones.default.zones.0.id
}

resource "alicloud_redis_tair_ai_gateway_instance" "default" {
  gateway_name = var.name
  gateway_type = "aigw.std.2"
  charge_type  = "PostPaid"
  zone_id      = local.zone_id
  vpc_id       = data.alicloud_vpcs.default.ids.0
  v_switch_id  = local.vswitch_id
}

data "alicloud_redis_tair_ai_gateway_instances" "default" {
  ids     = [alicloud_redis_tair_ai_gateway_instance.default.id]
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = local.zone_id
}

output "instance_id" {
  value = data.alicloud_redis_tair_ai_gateway_instances.default.instances.0.instance_id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional) A list of instance IDs to filter results. The values are sent to the server as the `InstanceIds` parameter and are also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `name_regex` - (Optional) A regex string to filter results by instance name. The filter is applied on the provider side after the server returns the full list.
* `status` - (Optional) The status to filter instances. The value is sent to the server as the `InstanceStatus` parameter and is also applied on the provider side.
* `charge_type` - (Optional) The billing method to filter instances. Valid values: `PrePaid`, `PostPaid`. The value is sent to the server as the `ChargeType` parameter and is also applied on the provider side.
* `vpc_id` - (Optional) The VPC ID to filter instances. The value is sent to the server as the `VpcId` parameter and is also applied on the provider side.
* `v_switch_id` - (Optional) The vSwitch ID to filter instances. The value is sent to the server as the `VSwitchId` parameter and is also applied on the provider side.
* `zone_id` - (Optional) The zone ID to filter instances. The value is sent to the server as the `ZoneId` parameter and is also applied on the provider side.
* `resource_group_id` - (Optional) The resource group ID to filter instances. The list operation declares no server-side resource group filter, so this filter is applied on the provider side.
* `search_key` - (Optional) The keyword used by the server to filter instances, for example an instance ID. The value is sent to the server as the `SearchKey` parameter.
* `tags` - (Optional) A map of tags assigned to the instances. An instance must carry every configured tag to be returned. The list operation declares no server-side tag filter, so this filter is applied on the provider side.

## Attributes Reference

The following attributes are exported in addition to the above arguments:

* `id` - The ID of the data source, derived from the configured filters.
* `ids` - A list of instance IDs that match the filters, sorted by instance ID.
* `names` - A list of instance names that match the filters.
* `instances` - A list of Tair AI gateway instances that match the filters, sorted by instance ID. Each element contains the following attributes:
  * `instance_id` - The ID of the Tair AI gateway instance.
  * `instance_name` - The name of the Tair AI gateway instance.
  * `status` - The status of the Tair AI gateway instance.
  * `region_id` - The region ID of the Tair AI gateway instance.
  * `charge_type` - The billing method of the Tair AI gateway instance.
  * `vpc_id` - The VPC ID of the Tair AI gateway instance.
  * `v_switch_id` - The vSwitch ID of the Tair AI gateway instance.
  * `zone_id` - The zone ID of the Tair AI gateway instance.
  * `resource_group_id` - The resource group ID of the Tair AI gateway instance.
  * `create_time` - The creation time of the Tair AI gateway instance.
  * `tags` - A map of tags assigned to the Tair AI gateway instance.
