---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_peer_attachments"
sidebar_current: "docs-alicloud-datasource-cen-transit-router-peer-attachments"
description: |-
  Provides a list of CEN Transit Router peer attachments owned by an Alibaba Cloud account.
---

# alicloud_cen_transit_router_peer_attachments

This data source provides CEN Transit Router peer attachments available to the user.

-> **NOTE:** Available since v1.128.0+

## Example Usage

```terraform
data "alicloud_cen_transit_router_peer_attachments" "default" {
  cen_id = "cen-id1"
}

output "first_transit_router_peer_attachments_transit_router_attachment_resource_type" {
  value = "${data.alicloud_cen_transit_router_peer_attachments.default.transit_router_attachments.0.resource_type}"
}
```

## Argument Reference

The following arguments are supported:

* `cen_id` - (Required, String) ID of the CEN instance.
* `name_regex` - (Optional, String) A regex string to filter CEN Transit Router peer attachments by name.
* `ids` - (Optional, Computed, List) A list of CEN Transit Router peer attachments IDs.
* `status` - (Optional, String) The status of CEN Transit Router peer attachment. Valid values `Attached`, `Attaching` and `Detaching`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `transit_router_attachment_id` - (Optional, String) The ID of CEN Transit Router peer attachments.
* `transit_router_id` - (Optional, String) The ID of transit router.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of CEN Transit Router peer attachments IDs.
* `names` - (List) A list of CEN Transit Router peer attachments names.
* `attachments` - A list of CEN Transit Router peer Attachments.

---

### `attachments`

The attachments supports the following attributes:

* `auto_publish_route_enabled` - (Bool) Auto publish route enabled.
* `id` - (String) The ID of CEN Transit Router peer attachments.
* `transit_router_attachment_description` - (String) The description of CEN Transit Router peer attachments.
* `transit_router_attachment_id` - (String) ID of the transit router attachment.
* `peer_transit_router_region_id` - (String) Region ID of the peer transit router.
* `peer_transit_router_owner_id` - (String) Owner ID of the peer transit router.
* `peer_transit_router_id` - (String) ID of the peer transit router.
* `transit_router_attachment_name` - (String) Name of the transit router attachment.
* `resource_type` - (String) Type of the resource.
* `status` - (String) The status of the transit router attachment.
* `transit_router_id` - (String) ID of the transit router.
* `bandwidth` - (Int) The bandwidth of the bandwidth package.
* `geographic_span_id` - (String) ID of the geographic.
* `cen_bandwidth_package_id` - (String) ID of the CEN bandwidth package.
