---
subcategory: "Classic Load Balancer (SLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_slb_server_groups"
sidebar_current: "docs-alicloud-datasource-slb-server_groups"
description: |-
    Provides a list of VServer groups related to a server load balancer to the user.
---

# alicloud_slb_server_groups

This data source provides the VServer groups related to a server load balancer.

-> **NOTE:** Available since v1.15.0.

## Example Usage

```terraform
variable "name" {
  default = "slbservergroups"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/16"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = var.name
}

resource "alicloud_slb_load_balancer" "default" {
  load_balancer_name = var.name
  vswitch_id         = alicloud_vswitch.default.id
}

resource "alicloud_slb_server_group" "default" {
  load_balancer_id = alicloud_slb_load_balancer.default.id
}

data "alicloud_slb_server_groups" "sample_ds" {
  load_balancer_id = alicloud_slb_load_balancer.default.id
}

output "first_slb_server_group_id" {
  value = data.alicloud_slb_server_groups.sample_ds.slb_server_groups[0].id
}
```

## Argument Reference

The following arguments are supported:

* `load_balancer_id` - (Required, String) ID of the SLB.
* `ids` - (Optional, Computed, List) A list of VServer group IDs to filter results.
* `name_regex` - (Optional, String) A regex string to filter results by VServer group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of SLB VServer groups IDs.
* `names` - (List) A list of SLB VServer groups names.
* `slb_server_groups` - A list of SLB VServer groups.

---

### `slb_server_groups`

The slb_server_groups supports the following attributes:

* `id` - (String) VServer group ID.
* `name` - (String) VServer group name.
* `servers` - ECS instances associated to the group.

---

### `slb_server_groups-servers`

The servers supports the following attributes:

* `instance_id` - (String) ID of the attached ECS instance.
* `weight` - (Int) Weight associated to the ECS instance.
