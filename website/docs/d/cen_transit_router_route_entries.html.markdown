---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_route_entries"
description: |-
  Provides a list of CEN Transit Router Route Entries owned by an Alibaba Cloud account.
---

# alicloud_cen_transit_router_route_entries

This data source provides CEN Transit Router Route Entries available to the user.[What is Cen Transit Router Route Entries](https://www.alibabacloud.com/help/doc-detail/260941.html)

-> **NOTE:** Available since v1.126.0+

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

data "alicloud_cen_transit_router_route_entries" "entry" {
  transit_router_route_table_id = alicloud_cen_transit_router_route_table.default.transit_router_route_table_id
}

output "transit_router_route_entry_destination_cidr_block" {
  value = try(data.alicloud_cen_transit_router_route_entries.entry.entries[0].transit_router_route_entry_destination_cidr_block, null)
}
```

## Argument Reference

The following arguments are supported:

* `transit_router_route_table_id` - (Required, String) ID of the CEN Transit Router Route Table.
* `transit_router_route_entry_ids` - (Optional, List) A list of ID of the cen transit router route entry.
* `transit_router_route_entry_names` - (Optional, List) A list of name of the cen transit router route entry.
* `transit_router_route_entry_status` - (Optional, String) The status of the resource.Valid values `Active`, `Creating`, `Deleting`, `Updating`.
* `transit_router_route_entry_destination_cidr_block` - (Optional, String) The destination CIDR block of the route entry.

  -> **NOTE:** This parameter is about to be deprecated by the API. We recommend that you use `route_filter` instead.
* `transit_router_route_entry_type` - (Optional, String) The type of the route entry. Valid values: `Static`, `Propagated`.
* `transit_router_route_entry_next_hop_type` - (Optional, String) The type of the next hop. Valid values: `BlackHole`, `Attachment`.
* `transit_router_route_entry_next_hop_id` - (Optional, String) The ID of the next hop.
* `transit_router_route_entry_next_hop_resource_id` - (Optional, String) The resource ID of the next hop.
* `transit_router_route_entry_next_hop_resource_type` - (Optional, String) The resource type of the next hop. Valid values: `VPC`, `VBR`, `TR`, `VPN`.
* `transit_router_route_entry_origin_resource_id` - (Optional, String) The origin resource ID of the route entry.
* `transit_router_route_entry_origin_resource_type` - (Optional, String) The origin resource type of the route entry. Valid values: `VPC`, `VBR`, `TR`, `VPN`.
* `prefix_list_id` - (Optional, String) The ID of the prefix list.
* `route_filter` - (Optional, List) A list of route filters, up to 10 items. See [`route_filter`](#route_filter) below.
* `status` - (Optional, String) The status of the transit router route entry. Valid values: `Active`, `Creating`, `Deleting` and `Updating`.
* `name_regex` - (Optional, String) A regex string to filter results by transit router route entry name.
* `ids` - (Optional, Computed, List) A list of CEN Transit Router Route Entry IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of CEN Transit Router Route Entry IDs.
* `names` - (List) A list of CEN Transit Router Route Entry Names.
* `entries` - A list of CEN Route Entries.

---

### `entries`

The entries supports the following attributes:

* `id` - (String) The ID of the CEN Transit Router Route Entry.
* `transit_router_route_entry_id` - (String) The ID of the route entry.
* `transit_router_route_entry_name` - (String) The name of the transit router route entry.
* `transit_router_route_entry_description` - (String) The description of the transit router route entry.
* `transit_router_route_entry_destination_cidr_block` - (String) The destination CIDR block of the route entry.
* `transit_router_route_entry_next_hop_id` - (String) ID of the next hop.
* `transit_router_route_entry_next_hop_type` - (String) Type of the next hop.
* `transit_router_route_entry_next_hop_resource_id` - (String) The resource ID of the next hop.
* `transit_router_route_entry_next_hop_resource_type` - (String) The resource type of the next hop.
* `transit_router_route_entry_type` - (String) Type of the route entry.
* `transit_router_route_entry_origin_resource_id` - (String) The origin resource ID of the route entry.
* `transit_router_route_entry_origin_resource_type` - (String) The origin resource type of the route entry.
* `transit_router_route_entry_prefix_list_id` - (String) The ID of the prefix list.
* `transit_router_route_entry_create_time` - (String) The time when the route entry was created.
* `transit_router_route_entry_operational_mode` - (Bool) Indicates whether the route entry is in operational mode.
* `transit_router_route_entry_tag` - (String) The tag of the route entry.
* `status` - (String) The status of the route entry in CEN.

---

### `route_filter`

The route_filter supports the following attributes:

* `key` - (Optional, String) The key of the route filter. Valid values: `PrefixExactMatchCidrs`, `LongestPrefixMatchCidrs`, `SubnetOfMatchCidrs`, `SupernetOfMatchCidrs`.
* `value` - (Optional, List) The CIDR blocks of the route filter, up to 500 CIDR blocks.
