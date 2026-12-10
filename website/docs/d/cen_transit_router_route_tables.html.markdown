---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_route_tables"
sidebar_current: "docs-alicloud-datasource-cen-transit-router-route-tables"
description: |-
  Provides a list of CEN Transit Router Route Tables to the user.
---

# alicloud_cen_transit_router_route_tables

This data source provides the CEN Transit Router Route Tables of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.126.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
  protection_level  = "REDUCED"
}

resource "alicloud_cen_transit_router" "default" {
  cen_id              = alicloud_cen_instance.default.id
  transit_router_name = var.name
}

resource "alicloud_cen_transit_router_route_table" "default" {
  transit_router_id                      = alicloud_cen_transit_router.default.transit_router_id
  transit_router_route_table_description = var.name
  transit_router_route_table_name        = var.name
}

data "alicloud_cen_transit_router_route_tables" "ids" {
  transit_router_id = alicloud_cen_transit_router_route_table.default.transit_router_id
  ids               = [alicloud_cen_transit_router_route_table.default.transit_router_route_table_id]
}

output "cen_transit_router_route_table_id_0" {
  value = data.alicloud_cen_transit_router_route_tables.ids.tables.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Transit Router Route Table IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Transit Router Route Table name.
* `transit_router_id` - (Required, String) The ID of the Enterprise Edition transit router.
* `transit_router_route_table_type` - (Optional, String, Available since v1.229.1.) The type of the route table. Valid values: `System`, `Custom`.
* `transit_router_route_table_status` - (Optional, String) The status of the route table. Valid values: `Active`, `Creating`, `Deleting`, `Updating`.
* `status` - (Optional, String) The status of the route table. Valid values: `Active`, `Creating`, `Deleting`, `Updating`.
* `transit_router_route_table_ids` - (Optional, List) A list of ID of the CEN Transit Router Route Table.
* `transit_router_route_table_names` - (Optional, List) A list of name of the CEN Transit Router Route Table.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Transit Router Route Table names.
* `tables` - A list of Transit Router Route Tables.

---

### `tables`

The tables supports the following attributes:

* `id` - (String) The ID of the Transit Router Route Table.
* `transit_router_route_table_id` - (String) The ID of the Transit Router Route Table.
* `transit_router_route_table_type` - (String) The type of the route table.
* `transit_router_route_table_name` - (String) The name of the route table.
* `transit_router_route_table_description` - (String) The description of the route table.
* `status` - (String) The status of the route table.
