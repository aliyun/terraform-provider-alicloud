---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_route_table_associations"
sidebar_current: "docs-alicloud-datasource-cen-transit-router-route-table-associations"
description: |-
  Provides a list of CEN Transit Router Route Table Association owned by an Alibaba Cloud account.
---

# alicloud_cen_transit_router_route_table_associations

This data source provides CEN Transit Router Route Table Associations available to the user.[What is Cen Transit Router Route Table Associations](https://www.alibabacloud.com/help/doc-detail/261243.html)

-> **NOTE:** Available since v1.126.0+

## Example Usage

```terraform
data "alicloud_cen_transit_router_route_table_associations" "default" {
  transit_router_route_table_id = "rtb-id1"
}

output "first_transit_router_peer_attachments_transit_router_attachment_resource_type" {
  value = try(data.alicloud_cen_transit_router_route_table_associations.default.associations[0].resource_type, null)
}
```

## Argument Reference

The following arguments are supported:

* `transit_router_route_table_id` - (Optional, String) The ID of the route table of the Enterprise Edition transit router.
* `transit_router_attachment_id` - (Optional, String) The ID of the network instance connection.
* `transit_router_attachment_resource_id` - (Optional, String) The ID of the next hop.
* `transit_router_attachment_resource_type` - (Optional, String) The type of next hop. Valid values:
  * `VPC`: virtual private cloud (VPC)
  * `VBR`: virtual border router (VBR)
  * `TR`: transit router
  * `VPN`: VPN connection

* `status` - (Optional, String) The status of the association forwarding. Valid values: `Active`, `Associating`, `Dissociating`. The legacy values `Creating` and `Deleting` remain accepted for backward compatibility and never match an association.
* `ids` - (Optional, Computed, List) A list of transit router attachment IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of transit router attachment IDs.
* `associations` - (List) A list of CEN Transit Router Route Table Associations. See [`associations`](#associations) below.

---

### `associations`

The associations supports the following attributes:

* `id` - (String) The ID of the transit router attachment that is associated with the route table.
* `resource_id` - (String) The ID of the next hop. The value corresponds to `resource_type`, for example the ID of a VPC, VBR, transit router, or VPN connection.
* `resource_type` - (String) The type of the next hop. Valid values: `VPC`, `VBR`, `TR`, `VPN`.
* `status` - (String) The status of the association forwarding. Valid values: `Active`, `Associating`, `Dissociating`, `Deleted`.
* `transit_router_attachment_id` - (String) ID of the transit router attachment.
* `transit_router_route_table_id` - (String) ID of the transit router route table.
