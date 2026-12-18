---
subcategory: "Web Application Firewall (WAF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_wafv3_defense_resources"
sidebar_current: "docs-alicloud-datasource-wafv3-defense-resources"
description: |-
  Lists the protection objects of a WAF 3.0 instance.
---

# alicloud_wafv3_defense_resources

Lists the protection objects of a WAF 3.0 instance, optionally filtered by asset type and a fuzzy resource name. The returned `resources[].resource` values are the protection object names accepted by `alicloud_wafv3_defense_resource_log_status` and `alicloud_wafv3_defense_resource_log_statuses`.

For information about WAF 3.0 protection objects and how to query them, see [DescribeDefenseResources](https://next.api.alibabacloud.com/document/waf-openapi/2021-10-01/DescribeDefenseResources).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The listing requires the `yundun-waf:DescribeDefenseResources` permission.

-> **NOTE:** The example creates a WAF-enhanced ALB (`load_balancer_edition = "StandardWithWaf"`), which connects to the WAF 3.0 instance, then filters `alicloud_wafv3_defense_resources` by that ALB to list the protection object of the ALB. The example only runs when the configured region has a WAF 3.0 instance; otherwise it creates nothing. In production the data source is usually applied to existing protection objects of the instance.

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
  vpc_name   = "tf-wafv3-defense-resources-example"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "zone_a" {
  count        = local.create_alb ? 1 : 0
  vswitch_name = "tf-wafv3-defense-resources-example-a"
  vpc_id       = alicloud_vpc.default[0].id
  cidr_block   = "192.168.0.0/18"
  zone_id      = data.alicloud_alb_zones.default[0].zones.0.id
}

resource "alicloud_vswitch" "zone_b" {
  count        = local.create_alb ? 1 : 0
  vswitch_name = "tf-wafv3-defense-resources-example-b"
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
  load_balancer_name     = "tf-wafv3-defense-resources-example"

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
  server_group_name = "tf-wafv3-defense-resources-example"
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

output "alicloud_wafv3_defense_resource_example" {
  value = try(data.alicloud_wafv3_defense_resources.default[0].resources, [])
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of the WAF 3.0 instance that owns the protection objects, such as `waf-cn-zz11zcl****`. The instance ID can be read from the `alicloud_wafv3_instances` data source or the WAF console.
* `product` - (Optional, String) The asset type of the protection objects to return. Valid values: `waf`, `alb`, `clb`, `ecs`, `mse` and `fc`. `waf` means objects connected through CNAME or another WAF-only method, while the other values mean objects connected through that cloud product. When it is not set, protection objects of every asset type are returned.
* `resource_like` - (Optional, String) A partial protection object name used for a fuzzy match, such as `example.aliyundoc.c`. When it is not set, protection objects with any name are returned.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source.
* `total_count` - (Int) The number of protection objects that match the filters.
* `resources` - (List) The protection objects that match the filters, in ascending order of `resource`. See [`resources`](#resources) below.

---

### `resources`

* `resource` - (String) The name of the protection object, for example an ALB protection object such as `alb-wewbb23dfsetetcic1242-0****`. This is the name accepted by `alicloud_wafv3_defense_resource_log_status` and `alicloud_wafv3_defense_resource_log_statuses`.
* `product` - (String) The asset type of the protection object, for example `alb`.
* `pattern` - (String) The protection pattern of the object, for example `domain`.
* `instance_id` - (String) The ID of the WAF 3.0 instance that owns the protection object.
* `resource_status` - (String) The status of the protection object. Valid values: `initializing`, `active` and `init_failed`.
* `resource_group` - (String) The name of the protection object group the object belongs to.
* `resource_origin` - (String) How the protection object was added, for example `custom`.
* `description` - (String) The description of the protection object.
* `owner_user_id` - (String) The ID of the account that owns the protection object in a multi-account management scenario.
* `resource_manager_resource_group_id` - (String) The ID of the Alibaba Cloud resource group that contains the protection object.
* `gmt_create` - (Int) The time when the protection object was created, in milliseconds.
* `gmt_modified` - (Int) The time when the protection object was last modified, in milliseconds.
