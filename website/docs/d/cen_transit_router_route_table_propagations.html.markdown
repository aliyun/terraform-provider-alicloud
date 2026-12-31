---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_route_table_propagations"
description: |-
  Provides a list of CEN Transit Router Route Table Propagations to the user.
---

# alicloud_cen_transit_router_route_table_propagations

This data source provides the CEN Transit Router Route Table Propagations of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.126.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_cen_transit_router_available_resources" "default" {
}

locals {
  master_zone = data.alicloud_cen_transit_router_available_resources.default.resources[0].master_zones[0]
  slave_zone  = data.alicloud_cen_transit_router_available_resources.default.resources[0].slave_zones[1]
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default_master" {
  vswitch_name = var.name
  cidr_block   = "192.168.1.0/24"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = local.master_zone
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "192.168.2.0/24"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = local.slave_zone
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
  protection_level  = "REDUCED"
}

resource "alicloud_cen_transit_router" "default" {
  cen_id = alicloud_cen_instance.default.id
}

resource "alicloud_cen_transit_router_vpc_attachment" "default" {
  cen_id                                = alicloud_cen_instance.default.id
  vpc_id                                = alicloud_vpc.default.id
  transit_router_id                     = alicloud_cen_transit_router.default.transit_router_id
  transit_router_attachment_name        = var.name
  transit_router_attachment_description = var.name
  zone_mappings {
    vswitch_id = alicloud_vswitch.default_master.id
    zone_id    = local.master_zone
  }
  zone_mappings {
    vswitch_id = alicloud_vswitch.default.id
    zone_id    = local.slave_zone
  }
}

resource "alicloud_cen_transit_router_route_table" "default" {
  transit_router_id               = alicloud_cen_transit_router.default.transit_router_id
  transit_router_route_table_name = var.name
}

resource "alicloud_cen_transit_router_route_table_propagation" "default" {
  transit_router_attachment_id  = alicloud_cen_transit_router_vpc_attachment.default.transit_router_attachment_id
  transit_router_route_table_id = alicloud_cen_transit_router_route_table.default.transit_router_route_table_id
}

data "alicloud_cen_transit_router_route_table_propagations" "ids" {
  transit_router_route_table_id           = alicloud_cen_transit_router_route_table_propagation.default.transit_router_route_table_id
  transit_router_attachment_resource_id   = alicloud_vpc.default.id
  transit_router_attachment_resource_type = "VPC"
  ids                                     = [alicloud_cen_transit_router_route_table_propagation.default.transit_router_attachment_id]
}

output "cen_transit_router_route_table_propagation_id_0" {
  value = data.alicloud_cen_transit_router_route_table_propagations.ids.propagations.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Transit Router Route Table Propagation IDs.
* `transit_router_route_table_id` - (Required, String) The ID of the route table of the Enterprise Edition transit router.
* `transit_router_attachment_id` - (Optional, String) The ID of the network instance connection.
* `transit_router_attachment_resource_id` - (Optional, String, Available since v2.7.0) The ID of the network instance.
* `transit_router_attachment_resource_type` - (Optional, String, Available since v2.7.0) The type of the network instance. Valid values: `VPC`, `VBR`, `TR`, `VPN`.
* `status` - (Optional, String) The status of the route learning correlation. Valid values: `Active`, `Enabling`, `Disabling`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `propagations` - A list of Transit Router Route Table Propagations.

---

### `propagations`

The propagations supports the following attributes:

* `id` - (String) The ID of the network instance connection.
* `transit_router_attachment_id` - (String) The ID of the network instance connection.
* `transit_router_route_table_id` - (String) The ID of the route table of the Enterprise Edition transit router.
* `resource_id` - (String) The ID of the network instance.
* `resource_type` - (String) The type of the network instance.
* `status` - (String) The status of the route learning correlation.
