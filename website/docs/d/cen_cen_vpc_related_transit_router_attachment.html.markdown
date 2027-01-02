---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_cen_vpc_related_transit_router_attachment"
description: |-
  Provides a list of CEN Transit Router Connections Associated with a VPC.
---

# alicloud_cen_cen_vpc_related_transit_router_attachment

This data source provides the CEN transit router connections associated with a virtual private cloud (VPC).

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_cen_transit_router_available_resources" "default" {}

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
  transit_router_vpc_attachment_name    = var.name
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

data "alicloud_cen_cen_vpc_related_transit_router_attachment" "default" {
  vpc_id = alicloud_cen_transit_router_vpc_attachment.default.vpc_id
}

output "cen_cen_vpc_related_transit_router_attachment_id_0" {
  value = data.alicloud_cen_cen_vpc_related_transit_router_attachment.default.attachments.0.transit_router_attachment_id
}
```

## Argument Reference

The following arguments are supported:

* `vpc_id` - (Required, String) The ID of the VPC whose associated transit router connections are queried.
* `region_id` - (Optional, String) The ID of the region where the transit router is deployed. If omitted, the region configured on the provider is used.
* `transit_router_id` - (Optional, String) The ID of the transit router used to filter the connections.
* `status` - (Optional, String) The status of the transit router connections used to filter the results. Valid values: `Attached`, `Attaching`, `Detaching`, and `Modifying`.
* `transit_router_attachment_id` - (Optional, String) The ID of the transit router connection used to filter the results.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source. It is a hash of the matched transit router connection IDs.
* `ids` - (List) A list of IDs of the transit router connections associated with the VPC.
* `attachments` - (List) A list of transit router connections associated with the VPC. See [`attachments`](#attachments) below.
* `total_count` - (Int) The total number of transit router connections that match the query conditions.

---

### `attachments`

The attachments supports the following attributes:

* `creation_time` - (String) The time when the connection was created. It follows the ISO8601 standard and uses UTC time in the format `YYYY-MM-DDThh:mmZ`.
* `transit_router_attachment_id` - (String) The ID of the transit router connection.
* `cen_owner_id` - (Int) The ID of the Alibaba Cloud account that owns the CEN instance.
* `status` - (String) The status of the transit router connection. For example, `Attached`.
* `transit_router_id` - (String) The ID of the transit router to which the connection belongs.
* `cen_id` - (String) The ID of the CEN instance to which the connection belongs.
* `transit_router_attachment_description` - (String) The description of the transit router connection.
* `transit_router_attachment_name` - (String) The name of the transit router connection.
* `resource_type` - (String) The type of the resource associated with the connection. For example, `VPC`.
