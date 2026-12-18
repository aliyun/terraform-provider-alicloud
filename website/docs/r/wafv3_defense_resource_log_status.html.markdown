---
subcategory: "Web Application Firewall (WAF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_wafv3_defense_resource_log_status"
description: |-
  Provides the log collection switch of a WAF 3.0 protection object.
---

# alicloud_wafv3_defense_resource_log_status

Provides the log collection switch of a WAF 3.0 protection object. The resource enables or disables log collection for an existing protection object; it does not create, modify otherwise or delete the protection object itself. Updating `status` switches log collection in place, and destroying the resource turns log collection off and leaves the protection object in place. If the protection object or its parent instance no longer exists, or log service is disabled for the instance, the resource is removed from state instead of blocking refresh, and destroying it then completes without error.

For information about WAF 3.0 protection object log status and how to use it, see [ModifyResourceLogStatus](https://next.api.alibabacloud.com/document/waf-openapi/2021-10-01/ModifyResourceLogStatus).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** Log collection requires the WAF instance to have log service enabled. When log service is not enabled, the WAF API answers `Log.Control.LogServiceNotSupport`. Log service is a paid WAF capability and is enabled outside Terraform with `ModifyUserWafLogStatus`. Disabling log service outside Terraform removes this resource from state on the next refresh; after log service is enabled again, the next apply recreates the switch.

-> **NOTE:** The example creates a WAF-enhanced ALB (`load_balancer_edition = "StandardWithWaf"`), which connects to the WAF 3.0 instance, then filters `alicloud_wafv3_defense_resources` by that ALB to manage the protection object of the ALB. The example only runs when the configured region has a WAF 3.0 instance; otherwise it creates nothing. In production the resource is usually applied to an existing protection object selected with the `product` and `resource_like` filters.

-> **NOTE:** WAF registers the protection object of a new ALB asynchronously; listener creation time is not a registration guarantee. For a staged apply, first run `terraform apply -target=alicloud_alb_listener.default[0]` to create the ALB and its dependencies, then run the full `terraform apply` after the protection object becomes visible. The example does not substitute another protection object when the new ALB is not visible.

## Example Usage

```terraform
data "alicloud_wafv3_instances" "default" {}

locals {
  create_alb = length(data.alicloud_wafv3_instances.default.ids) > 0
}

data "alicloud_alb_zones" "default" {
  count = local.create_alb ? 1 : 0
}

resource "alicloud_vpc" "default" {
  count      = local.create_alb ? 1 : 0
  vpc_name   = "tf-wafv3-log-status-example"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "zone_a" {
  count        = local.create_alb ? 1 : 0
  vswitch_name = "tf-wafv3-log-status-example-a"
  vpc_id       = alicloud_vpc.default[0].id
  cidr_block   = "192.168.0.0/18"
  zone_id      = data.alicloud_alb_zones.default[0].zones.0.id
}

resource "alicloud_vswitch" "zone_b" {
  count        = local.create_alb ? 1 : 0
  vswitch_name = "tf-wafv3-log-status-example-b"
  vpc_id       = alicloud_vpc.default[0].id
  cidr_block   = "192.168.128.0/18"
  zone_id      = data.alicloud_alb_zones.default[0].zones.1.id
}

resource "alicloud_alb_load_balancer" "default" {
  count                  = local.create_alb ? 1 : 0
  load_balancer_edition  = "StandardWithWaf"
  address_type           = "Internet"
  vpc_id                 = alicloud_vpc.default[0].id
  address_allocated_mode = "Fixed"
  load_balancer_name     = "tf-wafv3-log-status-example"

  load_balancer_billing_config {
    pay_type = "PayAsYouGo"
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_a[0].id
    zone_id    = alicloud_vswitch.zone_a[0].zone_id
  }

  zone_mappings {
    vswitch_id = alicloud_vswitch.zone_b[0].id
    zone_id    = alicloud_vswitch.zone_b[0].zone_id
  }
}

resource "alicloud_alb_server_group" "default" {
  count             = local.create_alb ? 1 : 0
  server_group_name = "tf-wafv3-log-status-example"
  vpc_id            = alicloud_vpc.default[0].id
  protocol          = "HTTP"

  health_check_config {
    health_check_enabled = false
  }

  sticky_session_config {
    sticky_session_enabled = false
  }
}

resource "alicloud_alb_listener" "default" {
  count             = local.create_alb ? 1 : 0
  load_balancer_id  = alicloud_alb_load_balancer.default[0].id
  listener_protocol = "HTTP"
  listener_port     = 80

  default_actions {
    type = "ForwardGroup"

    forward_group_config {
      server_group_tuples {
        server_group_id = alicloud_alb_server_group.default[0].id
      }
    }
  }
}

data "alicloud_wafv3_defense_resources" "default" {
  count         = local.create_alb ? 1 : 0
  instance_id   = data.alicloud_wafv3_instances.default.ids[0]
  product       = "alb"
  resource_like = alicloud_alb_listener.default[0].load_balancer_id
}

resource "alicloud_wafv3_defense_resource_log_status" "default" {
  count       = local.create_alb ? 1 : 0
  instance_id = data.alicloud_wafv3_instances.default.ids[0]
  resource    = one([for resource in data.alicloud_wafv3_defense_resources.default[0].resources : resource.resource])
  status      = true
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String) The ID of the WAF 3.0 instance that owns the protection object, such as `waf-cn-zz11zcl****`. The instance ID can be read from the `alicloud_wafv3_instances` data source or the WAF console. Changing it replaces the resource.
* `resource` - (Required, ForceNew, String) The name of the protection object whose log collection switch is managed, for example `alb-wewbb23dfsetetcic1242-0****`. The name can be read from the `alicloud_wafv3_defense_resources` data source in `resources[].resource`, where ALB protection objects can be filtered with `product = "alb"`, or copied from the protection object list in the WAF console. The name must be an existing protection object of the instance; otherwise the resource is treated as absent. The example filters the data source with `product = "alb"` and the ID of the ALB it creates, then manages the returned protection object; select the protection object for your environment the same way. Changing the name replaces the resource.
* `status` - (Required, Bool) Whether log collection is enabled for the protection object. Valid values: `true` enables log collection and `false` disables it. Updating the value switches log collection in place; destroying the resource sets it to `false`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, in the form `<instance_id>:<resource>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 30 seconds) Used when verifying the protection object, writing the switch and confirming the value.
* `update` - (Defaults to 30 seconds) Used when verifying the protection object, writing the switch and confirming the value.
* `delete` - (Defaults to 30 seconds) Used when reading the switch, turning log collection off and confirming the value.

## Import

WAF 3.0 protection object log status can be imported using the instance ID and the protection object name, separated by a colon. When the example's `count` is in use, address the instance as `alicloud_wafv3_defense_resource_log_status.default[0]`. For example:

```shell
$ terraform import alicloud_wafv3_defense_resource_log_status.example <instance_id>:<resource>
```
