---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway_elastic_policy"
description: |-
  Provides a Alicloud APIG Gateway Elastic Policy resource.
---

# alicloud_apig_gateway_elastic_policy

Provides the elastic policy of an API Gateway (APIG) instance.

For information about APIG Gateway Elastic Policy and how to use it, see [What is Gateway Elastic Policy](https://next.api.alibabacloud.com/document/APIG/2024-03-27/UpdateGatewayElasticPolicy).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Each gateway has at most one elastic policy and the resource ID is the gateway ID, so the resource takes over the policy of its gateway. Destroying the resource disables scaling (`elastic_enabled = false`) and waits until `GetGatewayElasticPolicy` reports the policy as disabled; it does not delete the gateway. Because the policy is a singleton, do not use `create_before_destroy` on a replacement: the old and the new instance would both write the same gateway policy.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-elastic-policy"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = alicloud_vpc.default.id
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
}

resource "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  elastic_enabled = true
  elastic_type    = "CronHPA"

  time_policy_list {
    units      = 2
    start_time = "09:00"
    end_time   = "18:00"
  }
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, ForceNew, String) The ID of the gateway. Each gateway has at most one elastic policy, so the ID of this resource is the gateway ID.
* `elastic_enabled` - (Required, Bool) Whether the elastic policy is enabled. Setting it to `false` disables scaling; the server does not validate the other attributes in that case. Removing an optional argument from the configuration keeps the current remote value.
* `elastic_type` - (Optional, Computed, String) The elastic policy type, such as `CronHPA` or `AutoHPA`.
* `time_policy_list` - (Optional, Computed, List) The scheduled scaling policies. See [`time_policy_list`](#time_policy_list) below.
* `max_units` - (Optional, Computed, Int) The maximum number of replicas. Required by the server when `elastic_type` is `AutoHPA`.
* `load_warning_threshold` - (Optional, Computed, Bool) Whether the AutoHPA load warning threshold is enabled.
* `enable_scale_time_policy_list` - (Optional, Computed, List) The time windows in which AutoHPA is allowed to scale out. See [`enable_scale_time_policy_list`](#enable_scale_time_policy_list) below.
* `timeouts` - (Optional, Block) See [Timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for more details.
  - `create` - (Optional, String) The operation timeout of the create operation. Default value: `5m`.
  - `read` - (Optional, String) The operation timeout of the read operation. Default value: `5m`.
  - `update` - (Optional, String) The operation timeout of the update operation. Default value: `5m`.
  - `delete` - (Optional, String) The operation timeout of the delete operation. Default value: `5m`.

---

### `time_policy_list`

The `time_policy_list` block supports the following:

* `units` - (Required, Int) The number of replicas.
* `start_time` - (Required, String) The start time of the scaling window, in `HH:mm` format.
* `end_time` - (Required, String) The end time of the scaling window, in `HH:mm` format.

---

### `enable_scale_time_policy_list`

The `enable_scale_time_policy_list` block supports the following:

* `start_time` - (Required, String) The start time of the window, in `HH:mm` format.
* `end_time` - (Required, String) The end time of the window, in `HH:mm` format.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Gateway Elastic Policy. The value is the gateway ID.
* `elastic_strategy_id` - The ID of the elastic strategy, returned by the server.
* `disable_scale_time_policy_list` - The time windows in which AutoHPA is not allowed to scale out. This attribute is returned by the `GetGatewayElasticPolicy` API only and is not managed by this resource. See [`disable_scale_time_policy_list`](#disable_scale_time_policy_list) below.

---

### `disable_scale_time_policy_list`

The `disable_scale_time_policy_list` block contains the following attributes:

* `start_time` - The start time of the window, in `HH:mm` format.
* `end_time` - The end time of the window, in `HH:mm` format.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the resource.
* `read` - (Defaults to 5 mins) Used when reading the resource.
* `update` - (Defaults to 5 mins) Used when updating the resource.
* `delete` - (Defaults to 5 mins) Used when deleting the resource.

## Import

APIG Gateway Elastic Policy can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_gateway_elastic_policy.example <gateway_id>
```
