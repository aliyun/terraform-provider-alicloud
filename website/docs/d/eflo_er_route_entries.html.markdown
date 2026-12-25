---
subcategory: "Eflo"
layout: "alicloud"
page_title: "Alicloud: alicloud_eflo_er_route_entries"
description: |-
  Provides a list of Eflo ER route entries owned by an Alibaba Cloud account.
---

# alicloud_eflo_er_route_entries

This data source provides the route entries of a Lingjun HUB (ER) in Eflo.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Route entries of an ER are learned from its network instance attachments. An ER without any attachment returns an empty `entries` list.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-wulanchabu"
}

variable "er_name" {
  default = "terraform-example-er"
}

variable "vpd_name" {
  default = "terraform-example-vpd"
}

resource "alicloud_eflo_er" "default" {
  er_name        = var.er_name
  master_zone_id = "cn-wulanchabu-b"
}

resource "alicloud_eflo_vpd" "default" {
  cidr     = "10.0.0.0/8"
  vpd_name = var.vpd_name
}

data "alicloud_eflo_er_route_entries" "default" {
  er_id = alicloud_eflo_er.default.id
}

output "eflo_er_route_entry_ids" {
  value = data.alicloud_eflo_er_route_entries.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `er_id` - (Required, String) The ID of the Lingjun HUB (ER) whose route entries are queried. It can be the `id` of an `alicloud_eflo_er` resource. The value is sent to the server as the `ErId` filter.
* `route_type` - (Optional, String) The route type used to filter results, for example `VCC`. The value is sent to the server as the `RouteType` filter. An empty string applies no filter.
* `next_hop_id` - (Optional, String) The next hop instance ID used to filter results, for example the ID of a Lingjun connection (VCC) or a Lingjun VPD. The value is sent to the server as the `NextHopId` filter. An empty string applies no filter.
* `next_hop_type` - (Optional, String) The next hop instance type used to filter results, for example `VPD` or `VCC`. The value is sent to the server as the `NextHopType` filter. An empty string applies no filter.
* `status` - (Optional, String) The route entry status used to filter results. Valid values: `Synchronizing`, `Available`. The value is sent to the server as the `Status` filter. An empty string applies no filter.
* `destination_cidr_block` - (Optional, String) The destination CIDR block used to filter results, for example `0.0.0.0/0`. The value is sent to the server as the `DestinationCidrBlock` filter. An empty string applies no filter.
* `instance_id` - (Optional, String) The network instance ID used to filter results, for example the ID of a Lingjun connection (VCC) or another network instance attached to the ER. The value is sent to the server as the `InstanceId` filter. An empty string applies no filter.
* `resource_group_id` - (Optional, String) The resource group ID used to filter results. The value is sent to the server as the `ResourceGroupId` filter and is also applied on the provider side against the returned entries. An empty string applies no filter.
* `ignore_detailed_route_entry` - (Optional, Bool) Specifies whether to ignore routes with a `/32` destination CIDR block. Defaults to `true`, which means the server filters out `/32` detailed routes. Set to `false` to include `/32` routes in the result.
* `ids` - (Optional, Computed, List) A list of route entry IDs used to filter results. Each ID must be a non-empty string formatted as `<er_id>:<er_route_entry_id>`. When omitted or set to an empty list, no ID filter is applied; an empty string element is rejected. The attribute is also an output holding the IDs of the matched route entries in ascending order.
* `page_number` - (Optional, Int) The page number to read from the server. When omitted, every page is read and the complete result is returned. When set, only that page is read.
* `page_size` - (Optional, Int) The number of records requested per page from the server. Defaults to `50`. Valid values: `1` and above. The server may return fewer records than requested on a page; pages are requested until the API reports all matching records have been collected or returns an empty page.
* `output_file` - (Optional, String) File name where to save the data source results.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (Computed, String) The ID of the data source, derived from the sorted returned route entry IDs; it stays stable while the result set is unchanged.
* `ids` - (Computed, List) A list of matched route entry IDs in ascending order. Each ID is formatted as `<er_id>:<er_route_entry_id>`.
* `entries` - (Computed, List) A list of route entries that match the configured filters, sorted by ID. See [`entries`](#entries) below.

---

### `entries`

The `entries` supports the following attributes:

* `id` - (Computed, String) The ID of the route entry. It is formatted as `<er_id>:<er_route_entry_id>`.
* `er_id` - (Computed, String) The ID of the Lingjun HUB (ER) that owns the route entry.
* `er_route_entry_id` - (Computed, String) The ID of the route entry.
* `destination_cidr_block` - (Computed, String) The destination CIDR block of the route entry.
* `next_hop_type` - (Computed, String) The type of the next hop instance, for example `VPD` or `VCC`.
* `next_hop_id` - (Computed, String) The ID of the next hop instance.
* `route_type` - (Computed, String) The route type of the route entry, for example `VCC`.
* `status` - (Computed, String) The status of the route entry. Valid values: `Synchronizing`, `Available`.
* `gmt_modified` - (Computed, String) The time when the route entry was last modified, as a 13-digit millisecond Unix timestamp.
* `resource_group_id` - (Computed, String) The ID of the resource group to which the route entry belongs.
* `region_id` - (Computed, String) The region ID of the route entry.
* `tenant_id` - (Computed, String) The tenant ID of the route entry.
* `resource_tenant_id` - (Computed, String) The ID of the tenant that owns the route entry resource.

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `5m`. The configured budget covers the entire read operation, including retries and every `ListErRouteEntries` page. Each page uses only the remaining budget rather than restarting it.
