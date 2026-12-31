---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_route_entry"
description: |-
  Provides a Alicloud VPC Route Entry resource.
---

# alicloud_vpc_route_entry

Provides a VPC Route Entry resource.

There are route entries in the routing table, and the next hop is judged based on the route entries.

For information about VPC Route Entry and how to use it, see [What is Route Entry](https://www.alibabacloud.com/help/en/vpc/developer-reference/api-vpc-2016-04-28-createrouteentry).

-> **NOTE:** Available since v1.245.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpc_route_entry&exampleId=81d71553-eb28-3ab6-f4e0-ae4c498edaf3820ff929&activeTab=example&spm=docs.r.vpc_route_entry.0.81d71553eb&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vpc_ipv4_gateway" "default" {
  ipv4_gateway_name = var.name
  vpc_id            = alicloud_vpc.default.id
  enabled           = true
}

resource "alicloud_vpc_route_entry" "default" {
  route_table_id         = alicloud_vpc.default.route_table_id
  destination_cidr_block = "172.11.1.1/32"
  nexthop_type           = "Ipv4Gateway"
  nexthop_id             = alicloud_vpc_ipv4_gateway.default.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpc_route_entry&spm=docs.r.vpc_route_entry.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String, Available since v1.231.0) Description of the route entry.
* `destination_cidr_block` - (Required, ForceNew, String, Available since v1.245.0) The destination network segment of the routing entry.
* `nexthop_id` - (Optional, Computed, String) The ID of the next hop instance of the custom route entry.
* `nexthop_type` - (Optional, Computed, String) The type of the next hop of the custom route entry. Defaults to `Instance`. Valid values: `HaVip`, `RouterInterface`, `NetworkInterface`, `VpnGateway`, `IPv6Gateway`, `NatGateway`, `Attachment`, `VpcPeer`, `Ipv4Gateway`, `GatewayEndpoint`, `Ecr`, `GatewayLoadBalancerEndpoint`, `Instance`, `RouteTargetGroup`.
  - `Instance`: The ECS Instance.
  - `HaVip`: a highly available virtual IP address.
  - `RouterInterface`: indicates the router interface.
  - `Network interface`: ENI.
  - `VpnGateway`: the VPN gateway.
  - `IPv6Gateway`:IPv6 gateway.
  - `NatGateway`:NAT gateway.
  - `Attachment`: The forwarding router.
  - `VpcPeer`:VPC peer connection.
  - `Ipv4Gateway`:IPv4 Gateway.
  - `GatewayEndpoint`: the gateway endpoint.
  - `Ecr`: Leased line gateway.
  - `GatewayLoadBalancerEndpoint`: The Gateway-based load balancing endpoint.
  - `RouteTargetGroup`: The route target group. The route target group and the route table must belong to the same VPC. An IPv4 destination can use an `IPv4` or `DualStack` route target group; an IPv6 destination requires a `DualStack` route target group.
* `next_hops` - (Optional, ForceNew, Computed, List, Available since v1.245.0) Next jump See [`next_hops`](#next_hops) below.
* `route_entry_name` - (Optional, Computed, String, Available since v1.245.0) The name of the route entry.
* `route_publish_targets` - (Optional, List, Available since v1.245.0) Route publish status and publish target type See [`route_publish_targets`](#route_publish_targets) below.
* `route_table_id` - (Required, ForceNew, String) Routing table ID

---

### `next_hops`

The next_hops supports the following:

* `nexthop_id` - (Optional, ForceNew, Computed, String, Available since v1.245.0) ID of next hop
* `nexthop_type` - (Optional, ForceNew, Computed, String, Available since v1.245.0) type of next hop
* `weight` - (Optional, ForceNew, Int, Available since v1.245.0) The weight of the route entry.

---

### `route_publish_targets`

The route_publish_targets supports the following:

* `target_instance_id` - (Optional, Computed, String, Available since v1.245.0) Route publish target instance id.
* `target_type` - (Required, String, Available since v1.245.0) Route publish target type. Valid values: `ECR`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<route_table_id>:<destination_cidr_block>`.
* `next_hops` - Next jump
* `route_publish_targets` - Route publish status and publish target type
* `status` - (String) The status of the route entry.

---

### `next_hops`

The next_hops supports the following attributes:

* `enabled` - (Int) Whether the route is available.
* `next_hop_region_id` - (String) The region of the next instance.
* `next_hop_related_info` - Next hop information.

---

### `next_hops-next_hop_related_info`

The next_hop_related_info supports the following attributes:

* `instance_id` - (String) InstanceId
* `instance_type` - (String) InstanceType
* `region_id` - (String) The region of the instance associated with the next hop.

---

### `route_publish_targets`

The route_publish_targets supports the following attributes:

* `publish_status` - (String) Route Publish Status

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Route Entry.
* `delete` - (Defaults to 5 mins) Used when delete the Route Entry.
* `update` - (Defaults to 5 mins) Used when update the Route Entry.

## Import

VPC Route Entry can be imported using the id, which consists of route_table_id and destination_cidr_block, e.g.

```shell
$ terraform import alicloud_vpc_route_entry.example <route_table_id>:<destination_cidr_block>
```
