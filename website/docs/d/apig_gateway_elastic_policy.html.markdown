---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway_elastic_policy"
description: |-
  Provides the elastic policy of an APIG Gateway.
---

# alicloud_apig_gateway_elastic_policy

This data source provides the elastic policy of an API Gateway (APIG) instance.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** When the gateway has no elastic policy, `elastic_enabled` is `false` and the other policy attributes are null.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example-elastic-policy-data"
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

data "alicloud_apig_gateway_elastic_policy" "default" {
  gateway_id = alicloud_apig_gateway_elastic_policy.default.gateway_id
}

output "elastic_enabled" {
  value = data.alicloud_apig_gateway_elastic_policy.default.elastic_enabled
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) The ID of the gateway.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source. The value is the gateway ID.
* `elastic_enabled` - (Bool) Whether the elastic policy is enabled.
* `elastic_type` - (String) The elastic policy type.
* `elastic_strategy_id` - (String) The ID of the elastic strategy.
* `time_policy_list` - (List) The scheduled scaling policies. Each element contains `units`, `start_time` and `end_time`.
* `max_units` - (Int) The maximum number of replicas.
* `load_warning_threshold` - (Bool) Whether the AutoHPA load warning threshold is enabled.
* `enable_scale_time_policy_list` - (List) The time windows in which AutoHPA is allowed to scale out. Each element contains `start_time` and `end_time`.
* `disable_scale_time_policy_list` - (List) The time windows in which AutoHPA is not allowed to scale out. Each element contains `start_time` and `end_time`.
