---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_route_entries"
sidebar_current: "docs-alicloud-datasource-cen-transit-router-route-entries"
description: |-
  Provides a list of CEN Transit Router Route Entries owned by an Alibaba Cloud account.
---

# alicloud_cen_transit_router_route_entries

This data source provides CEN Transit Router Route Entries available to the user.[What is Cen Transit Router Route Entries](https://www.alibabacloud.com/help/doc-detail/260941.html)

-> **NOTE:** Available since v1.126.0+

## Example Usage

```terraform
data "alicloud_cen_transit_router_route_entries" "entry" {
  transit_router_route_table_id = "vtb-*********"
}

output "transit_router_route_entry_destination_cidr_block" {
  value = data.alicloud_cen_transit_router_route_entries.transit_router_route_entries.0.transit_router_route_entry_destination_cidr_block
}
```

## Argument Reference

The following arguments are supported:

* `transit_router_route_table_id` - (Required, String) ID of the CEN Transit Router Route Table.
* `transit_router_route_entry_ids` - (Optional, List) A list of ID of the cen transit router route entry.
* `transit_router_route_entry_names` - (Optional, List) A list of name of the cen transit router route entry.
* `transit_router_route_entry_status` - (Optional, String) The status of the resource.Valid values `Active`, `Creating`, `Deleting`, `Updating`.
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
* `transit_router_route_entry_type` - (String) Type of the route entry.
* `status` - (String) The status of the route entry in CEN.
