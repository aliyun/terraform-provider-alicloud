---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_rules"
sidebar_current: "docs-alicloud-datasource-slb-rules"
description: |-
    Provides a list of server load balancer rules to the user.
---

# alicloud_slb_rules

This data source provides the rules associated with a server load balancer listener.

-> **NOTE:** Available since v1.15.0.

## Example Usage

```terraform
variable "name" {
  default = "slbrulebasicconfig"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  name       = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/16"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}

resource "alicloud_slb_load_balancer" "default" {
  load_balancer_name = var.name
  vswitch_id         = alicloud_vswitch.default.id
}

resource "alicloud_slb_listener" "default" {
  load_balancer_id          = alicloud_slb_load_balancer.default.id
  backend_port              = 22
  frontend_port             = 22
  protocol                  = "http"
  bandwidth                 = 5
  health_check_connect_port = "20"
}

resource "alicloud_slb_server_group" "default" {
  load_balancer_id = alicloud_slb_load_balancer.default.id
}

resource "alicloud_slb_rule" "default" {
  load_balancer_id = alicloud_slb_load_balancer.default.id
  frontend_port    = alicloud_slb_listener.default.frontend_port
  name             = var.name
  domain           = "*.aliyun.com"
  url              = "/image"
  server_group_id  = alicloud_slb_server_group.default.id
}

data "alicloud_slb_rules" "sample_ds" {
  load_balancer_id = alicloud_slb_load_balancer.default.id
  frontend_port    = 22
}

output "first_slb_rule_id" {
  value = data.alicloud_slb_rules.sample_ds.slb_rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `load_balancer_id` - (Required, String) ID of the SLB with listener rules.
* `frontend_port` - (Required, Int) SLB listener port.
* `ids` - (Optional, Computed, List) A list of rules IDs to filter results.
* `name_regex` - (Optional, String) A regex string to filter results by rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of SLB listener rules IDs.
* `names` - (List) A list of SLB listener rules names.
* `slb_rules` - A list of SLB listener rules.

---

### `slb_rules`

The slb_rules supports the following attributes:

* `id` - (String) Rule ID.
* `name` - (String) Rule name.
* `domain` - (String) Domain name in the HTTP request where the rule applies (e.g. "*.aliyun.com").
* `url` - (String) Path in the HTTP request where the rule applies (e.g. "/image").
* `server_group_id` - (String) ID of the linked VServer group.
