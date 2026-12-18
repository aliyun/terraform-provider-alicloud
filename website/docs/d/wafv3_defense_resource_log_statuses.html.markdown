---
subcategory: "Web Application Firewall (WAF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_wafv3_defense_resource_log_statuses"
sidebar_current: "docs-alicloud-datasource-wafv3-defense-resource-log-statuses"
description: |-
  Provides the log collection switches of WAF 3.0 protection objects.
---

# alicloud_wafv3_defense_resource_log_statuses

Provides the log collection switches of the requested WAF 3.0 protection objects in one instance.

For information about WAF 3.0 protection object log status and how to use it, see [DescribeResourceLogStatus](https://next.api.alibabacloud.com/document/waf-openapi/2021-10-01/DescribeResourceLogStatus).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** Log collection requires the WAF instance to have log service enabled. When log service is not enabled, the WAF API answers `Log.Control.LogServiceNotSupport`. Log service is a paid WAF capability and is enabled outside Terraform with `ModifyUserWafLogStatus`.

-> **NOTE:** The example creates a WAF-enhanced ALB (`load_balancer_edition = "StandardWithWaf"`), which connects to the WAF 3.0 instance, then filters `alicloud_wafv3_defense_resources` by that ALB to query the protection object of the ALB. The example only runs when the configured region has a WAF 3.0 instance; otherwise it creates nothing. In production the data source is usually applied to existing protection objects selected with the `product` and `resource_like` filters.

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
  vpc_name   = "tf-wafv3-log-statuses-example"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "zone_a" {
  count        = local.create_alb ? 1 : 0
  vswitch_name = "tf-wafv3-log-statuses-example-a"
  vpc_id       = alicloud_vpc.default[0].id
  cidr_block   = "192.168.0.0/18"
  zone_id      = data.alicloud_alb_zones.default[0].zones.0.id
}

resource "alicloud_vswitch" "zone_b" {
  count        = local.create_alb ? 1 : 0
  vswitch_name = "tf-wafv3-log-statuses-example-b"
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
  load_balancer_name     = "tf-wafv3-log-statuses-example"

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
  server_group_name = "tf-wafv3-log-statuses-example"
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

data "alicloud_wafv3_defense_resource_log_statuses" "default" {
  count       = local.create_alb ? 1 : 0
  instance_id = data.alicloud_wafv3_instances.default.ids[0]
  resources   = [for resource in data.alicloud_wafv3_defense_resources.default[0].resources : resource.resource]
}

output "alicloud_wafv3_defense_resource_log_status_example" {
  value = try(data.alicloud_wafv3_defense_resource_log_statuses.default[0].statuses, [])
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of the WAF 3.0 instance that owns the protection objects, such as `waf-cn-zz11zcl****`. The instance ID can be read from the `alicloud_wafv3_instances` data source or the WAF console.
* `resources` - (Required, List) The names of the protection objects to query, for example `alb-wewbb23dfsetetcic1242-0****`. The names can be read from the `alicloud_wafv3_defense_resources` data source in `resources[].resource`, where ALB protection objects can be filtered with `product = "alb"`, or copied from the protection object list in the WAF console. Duplicate names are queried once. At least one name is required. A name that is not an existing protection object of the instance is omitted from `statuses`. The example filters the data source with `product = "alb"` and the ID of the ALB it creates, then queries the returned protection object; select the protection objects for your environment the same way.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source.
* `statuses` - (List) The log collection switches of the requested protection objects that exist in the instance, in the order of `resources`. A requested name that is not an existing protection object is omitted instead of being reported with an invented status. See [`statuses`](#statuses) below.

---

### `statuses`

* `resource` - (String) The name of the protection object.
* `status` - (Bool) Whether log collection is enabled for the protection object. `true` means enabled and `false` means disabled.
