---
subcategory: "Express Connect"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_bgp_peers"
sidebar_current: "docs-alicloud-datasource-vpc-bgp-peers"
description: |-
  Provides a list of Vpc Bgp Peers to the user.
---

# alicloud_vpc_bgp_peers

This data source provides the Vpc Bgp Peers of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.153.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_vpc_bgp_peers" "ids" {
  ids = ["example_value-1", "example_value-2"]
}
output "vpc_bgp_peer_id_1" {
  value = data.alicloud_vpc_bgp_peers.ids.peers.0.id
}

data "alicloud_vpc_bgp_peers" "bgpGroupId" {
  bgp_group_id = "example_value"
}
output "vpc_bgp_peer_id_2" {
  value = data.alicloud_vpc_bgp_peers.bgpGroupId.peers.0.id
}

data "alicloud_vpc_bgp_peers" "routerId" {
  router_id = "example_value"
}
output "vpc_bgp_peer_id_3" {
  value = data.alicloud_vpc_bgp_peers.routerId.peers.0.id
}

data "alicloud_vpc_bgp_peers" "status" {
  status = "Available"
}
output "vpc_bgp_peer_id_4" {
  value = data.alicloud_vpc_bgp_peers.status.peers.0.id
}

```

## Argument Reference

The following arguments are supported:

* `bgp_group_id` - (Optional, String) The ID of the BGP group to which the BGP peer that you want to query belongs.
* `ids` - (Optional, Computed, List)  A list of Bgp Peer IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `router_id` - (Optional, String) The ID of the virtual border router (VBR) that is associated with the BGP peer that you want to query.
* `status` - (Optional, String) The status of the BGP peer. Valid values: `Available`, `Deleted`, `Deleting`, `Modifying`, `Pending`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `peers` - A list of Vpc Bgp Peers.

---

### `peers`

The peers supports the following attributes:

* `auth_key` - (String) The authentication key of the BGP group.
* `bfd_multi_hop` - (Int) The BFD hop count.
* `bgp_group_id` - (String) The ID of the BGP group.
* `bgp_peer_id` - (String) The ID of the BGP neighbor.
* `bgp_peer_name` - (String) The name of the BGP neighbor.
* `bgp_status` - (String) The status of the BGP connection.
* `description` - (String) The description of the BGP group.
* `enable_bfd` - (Bool) Indicates whether the Bidirectional Forwarding Detection (BFD) protocol is enabled.
* `hold` - (String) The hold time.
* `id` - (String) The ID of the Bgp Peer.
* `ip_version` - (String) The IP version.
* `is_fake` - (Bool) Indicates whether a fake AS number is used.
* `keepalive` - (String) The keepalive time.
* `local_asn` - (String) The AS number of the device on the Alibaba Cloud side.
* `peer_asn` - (String) The autonomous system (AS) number of the BGP peer.
* `peer_ip_address` - (String) The IP address of the BGP neighbor.
* `route_limit` - (String) The limit on routes.
* `router_id` - (String) The ID of the router.
* `status` - (String) The status of the BGP peer.
