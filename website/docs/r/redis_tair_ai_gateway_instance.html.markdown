---
subcategory: "Tair (Redis OSS-Compatible) and Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_redis_tair_ai_gateway_instance"
description: |-
  Provides a Alicloud Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair AI Gateway Instance resource.
---

# alicloud_redis_tair_ai_gateway_instance

Provides a Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair AI Gateway Instance resource.

For information about Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair AI Gateway Instance and how to use it, see [What is Tair AI Gateway Instance](https://www.alibabacloud.com/help/en/redis/developer-reference/api-r-kvstore-2015-01-01-createtairaigatewayinstance).

-> **NOTE:** Available since v2.4.0.

-> **NOTE:** The Tair AI gateway instance exposes no in-place update: every writable attribute forces a replacement when it changes. Changing any attribute (including `tags`) destroys and recreates the instance.

-> **NOTE:** The semantic cache gateway is in public preview: the create is accepted only in the announced public preview zones (Beijing I/L, Shanghai E/L/N, Hangzhou J/K at the time of writing) and is rejected with `COMMODITY.INVALID_COMPONENT` in the other zones. After a gateway is deleted, the vSwitch that hosted it keeps a kvstore dependency for a while, so deleting that vSwitch immediately afterwards can fail with `DependencyViolation.Kvstore` and needs a retry window.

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

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-j"
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 4)

  timeouts {
    delete = "40m"
  }
}

resource "alicloud_redis_tair_ai_gateway_instance" "default" {
  gateway_name = var.name
  gateway_type = "aigw.std.2"
  charge_type  = "PostPaid"
  zone_id      = "cn-hangzhou-j"
  vpc_id       = alicloud_vpc.default.id
  v_switch_id  = alicloud_vswitch.default.id
}
```

## Argument Reference

The following arguments are supported:

* `gateway_name` - (Optional, ForceNew, String) The name of the Tair AI gateway. If it is not set, the instance ID is used as the name.
* `gateway_type` - (Optional, ForceNew, String) The specification of the Tair AI gateway, for example `aigw.std.2`. The server rejects the create request with a `MissingParameter` error when it is not set. The specification is write-only (the describe response never returns it), so an imported resource does not carry it back.
* `plugin_type` - (Optional, ForceNew, String) The type of the plugin carried by the Tair AI gateway. The server declares this parameter deprecated: it is only sent when it is set. Refer to the `PluginType` parameter of `CreateTairAIGatewayInstance` for the accepted values.
* `plugin_params` - (Optional, ForceNew, String) The parameters of the plugin carried by the Tair AI gateway, serialized as a JSON string. Refer to the `PluginParams` parameter of `CreateTairAIGatewayInstance` for the accepted JSON fields.
* `zone_id` - (Required, ForceNew, String) The ID of the zone in which to create the Tair AI gateway instance.
* `vpc_id` - (Optional, ForceNew, String) The ID of the VPC in which to create the Tair AI gateway instance.
* `v_switch_id` - (Optional, ForceNew, String) The ID of the vSwitch in which to create the Tair AI gateway instance.
* `charge_type` - (Optional, ForceNew, String) The billing method of the Tair AI gateway instance. Valid values: `PrePaid`, `PostPaid`. The server defaults to `PrePaid` and currently supports only `PostPaid`; when it is not set to `PostPaid`, the create request is rejected unless `period` is also set.
* `period` - (Optional, ForceNew, Int) The subscription period, in months, of the Tair AI gateway instance. Required by the server when `charge_type` is not `PostPaid`.
* `auto_pay` - (Optional, ForceNew, Bool) Whether to pay automatically for the order of the instance. Set it to `true` to enable automatic payment.
* `auto_renew` - (Optional, ForceNew, Bool) Whether to enable auto renewal for the instance.
* `auto_renew_period` - (Optional, ForceNew, String) The auto renewal period, in months. Currently only the pay-as-you-go billing method is supported and this parameter is ignored. Defaults to `1`. Valid values: `1`, `2`, `3`, `6`, `12`.
* `resource_group_id` - (Optional, ForceNew, String) The ID of the resource group to which the Tair AI gateway instance belongs.
* `business_info` - (Optional, ForceNew, String) The business information of the order, reserved for internal activities.
* `coupon_no` - (Optional, ForceNew, String) The coupon number used to pay for the instance.
* `auto_use_coupon` - (Optional, ForceNew, Bool) Whether to use the available coupon automatically for the instance.
* `dry_run` - (Optional, ForceNew, Bool) Whether to validate the request without creating the instance. Only `false` is usable in a managed resource: a dry-run request never creates the instance, so the apply would always fail.
* `tags` - (Optional, ForceNew, Map of String) A map of tags to assign to the Tair AI gateway instance.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the Tair AI gateway instance, which equals the instance ID.
* `region_id` - The region ID of the Tair AI gateway instance.
* `instance_id` - The ID of the Tair AI gateway instance, same as the resource ID.
* `instance_name` - The name of the Tair AI gateway instance.
* `status` - The status of the Tair AI gateway instance.
* `create_time` - The creation time of the Tair AI gateway instance.
* `connection_string` - The connection string of the Tair AI gateway instance.
* `api_key` - The API key of the Tair AI gateway instance. This attribute is sensitive.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Tair AI Gateway Instance.
* `delete` - (Defaults to 10 mins) Used when delete the Tair AI Gateway Instance.

## Import

Tair (Redis OSS-Compatible) And Memcache (KVStore) Tair AI Gateway Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_redis_tair_ai_gateway_instance.example <id>
```
