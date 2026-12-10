---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_peer_connections"
sidebar_current: "docs-alicloud-datasource-vpc-peer-connections"
description: |-
  Provides a list of Vpc Peer Connections to the user.
---

# alicloud_vpc_peer_connections

This data source provides the Vpc Peer Connections of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.186.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_vpc_peer_connections" "ids" {}
output "vpc_peer_connection_id_1" {
  value = data.alicloud_vpc_peer_connections.ids.connections.0.id
}

data "alicloud_vpc_peer_connections" "nameRegex" {
  name_regex = "^my-PeerConnection"
}
output "vpc_peer_connection_id_2" {
  value = data.alicloud_vpc_peer_connections.nameRegex.connections.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of PeerConnection IDs.
* `name_regex` - (Optional, String) A regex string to filter results by PeerConnection name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `peer_connection_name` - (Optional, String) The name of the resource.
* `status` - (Optional, String) The status of the resource. Valid values: `Accepting`, `Activated`, `Creating`, `Deleted`, `Deleting`, `Expired`, `Rejected`, `Updating`.
* `vpc_id` - (Optional, String) The ID of the requester VPC.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of PeerConnection names.
* `connections` - A list of Vpc Peer Connections.

---

### `connections`

The connections supports the following attributes:

* `accepting_ali_uid` - (Int) The ID of the Alibaba Cloud account (primary account) of the receiving end of the VPC peering connection to be created.
* `accepting_region_id` - (String) The region ID of the recipient of the VPC peering connection to be created.
* `accepting_vpc_id` - (String) The VPC ID of the receiving end of the VPC peer connection.
* `bandwidth` - (Int) The bandwidth of the VPC peering connection to be modified. Unit: Mbps.
* `create_time` - (String) The creation time of the resource.
* `description` - (String) The description of the VPC peer connection to be created.
* `id` - (String) The ID of the PeerConnection.
* `peer_connection_id` - (String) The first ID of the resource.
* `peer_connection_name` - (String) The name of the resource.
* `status` - (String) The status of the resource.
* `vpc_id` - (String) The ID of the requester VPC.
