---
subcategory: "ENS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ens_network_route_tables"
description: |-
  Provides a list of ENS Network Route Tables to the user.
---

# alicloud_ens_network_route_tables

This data source provides the ENS Network Route Tables of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.291.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

variable "ens_region_id" {
  default = "cn-hangzhou-31"
}

resource "alicloud_ens_network" "default" {
  network_name  = var.name
  description   = var.name
  cidr_block    = "10.0.0.0/8"
  ens_region_id = var.ens_region_id
}

resource "alicloud_ens_network_route_table" "default" {
  network_id       = alicloud_ens_network.default.id
  associate_type   = "Gateway"
  route_table_name = var.name
  description      = var.name
}

data "alicloud_ens_network_route_tables" "default" {
  route_table_id = alicloud_ens_network_route_table.default.route_table_id
}
```

## Argument Reference

The following arguments are supported:

* `route_table_id` - (Optional, String) The ID of the routing table.
* `route_table_name` - (Optional, String) The name of the routing table.
* `network_id` - (Optional, String) The network ID.
* `associate_type` - (Optional, String) The binding type of the routing table. Supported values:
  - `VSwitch`: VSwitch.
  - `Gateway`: Gateway.
* `route_table_type` - (Optional, String) The type of the routing table. Supported values:
  - `Custom`: Custom.
  - `System`: System.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of routing table names.
* `ids` - (List) A list of routing table IDs.
* `tables` - A list of routing tables.

---

### `tables`

The tables supports the following attributes:

* `id` - (String) The ID of the routing table. Same as `route_table_id`.
* `route_table_id` - (String) The ID of the routing table.
* `route_table_name` - (String) The name of the routing table.
* `description` - (String) The description of the routing table.
* `associate_type` - (String) The binding type of the routing table.
* `network_id` - (String) The network ID.
* `route_table_type` - (String) The type of the routing table.
* `status` - (String) The status of the routing table.
* `is_default_gateway_route_table` - (Bool) Whether it is the default gateway route table.
* `create_time` - (String) The creation time of the routing table.
