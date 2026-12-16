---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_multicast_domain_peer_member"
sidebar_current: "docs-alicloud-resource-cen-transit-router-multicast-domain-peer-member"
description: |-
  Provides a Alicloud Cen Transit Router Multicast Domain Peer Member resource.
---

# alicloud_cen_transit_router_multicast_domain_peer_member

Provides a Cen Transit Router Multicast Domain Peer Member resource.

For information about Cen Transit Router Multicast Domain Peer Member and how to use it, see [What is Transit Router Multicast Domain Peer Member](https://www.alibabacloud.com/help/en/cen/developer-reference/api-cbn-2017-09-12-registertransitroutermulticastgroupmembers).

-> **NOTE:** Available since v1.195.0.

## Prerequisites and Creation Order

A transit router multicast domain peer member joins a group in a peer-region multicast domain over an inter-region connection. Create the prerequisites in the following order so that they already exist and are ready when the peer member is created:

1. `alicloud_cen_transit_router_peer_attachment` — the inter-region connection between the local and peer transit routers. It must be in the `Attached` state; for real multicast traffic, allocate enough bandwidth on the connection.
2. `alicloud_cen_transit_router_multicast_domain` — create one multicast domain on the local transit router and another on the peer transit router (use a provider `alias` per region). The peer multicast domain must be in a different region from the local one.
3. `alicloud_cen_transit_router_multicast_domain_peer_member` — create the cross-region member only after both multicast domains exist. The peer multicast domain must contain a multicast group with the same IP address, and that group must already have members in the peer domain for cross-region multicast traffic to flow; this resource joins existing peer members to the local group rather than creating the peer members. The example only establishes the control-plane peer member relationship and does not create peer-side members, so it does not demonstrate end-to-end cross-region forwarding.

The example below creates these resources in this order and links them through attribute references such as `alicloud_cen_transit_router_peer_attachment.default.transit_router_id`, `alicloud_cen_transit_router_peer_attachment.default.peer_transit_router_id` and the `id` of each multicast domain, so Terraform infers the dependencies automatically. If the peer attachment and both multicast domains are declared in the same Terraform module (the same state) as the peer member and you reference their existing IDs, you can set `depends_on = [alicloud_cen_transit_router_peer_attachment.default, alicloud_cen_transit_router_multicast_domain.default, alicloud_cen_transit_router_multicast_domain.peer]` on the peer member resource; those addresses must exist as resources declared in that module. If the peer attachment or the multicast domains already exist outside this module or state, `depends_on` cannot reference them: create or provision them first and pass their IDs in from the module that manages them (for example through module outputs), so the prerequisites are ready before this peer member is created.

## Supported Modes and Billing

- Only Enterprise Edition transit routers support multicast, and multicast must be enabled when the transit router is created (`support_multicast = true`); it cannot be disabled afterwards. Confirm that the selected region supports multicast.
- Both `static mode` and `IGMP mode` are supported: multicast members are joined either statically by this resource or dynamically through IGMP. `IGMP mode` is a public preview feature that requires account access approval; without it, creating an IGMP-mode multicast domain is rejected (for example with `OperationUnsupported.Igmpv2Support`). Enable it with `options.igmpv2_support = "enable"` on `alicloud_cen_transit_router_multicast_domain`; once enabled it cannot be disabled. This resource manages static members; IGMP members are learned dynamically and are not added or removed by it.
- Multicast traffic incurs connection fees, data processing fees and, for cross-region members, inter-region connection fees. The inter-region connection can take bandwidth from a bandwidth plan or be billed by data transfer; a bandwidth plan is not the only option.
- Error codes such as `InvalidOperation.BandwidthLimitNotExist` or `InvalidVpcId.NotFound` each describe one specific failure. Check the prerequisites above and the resource states instead of assuming that the only cause is a missing dependency or that a bandwidth plan must be purchased.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cen_transit_router_multicast_domain_peer_member&exampleId=1b46812f-14ac-adb4-aa3f-4d6bcab51713fe9da6d7&activeTab=example&spm=docs.r.cen_transit_router_multicast_domain_peer_member.0.1b46812f14&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf_example"
}
provider "alicloud" {
  alias  = "hz"
  region = "cn-hangzhou"
}

provider "alicloud" {
  alias  = "qd"
  region = "cn-qingdao"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = var.name
}

resource "alicloud_cen_bandwidth_package" "default" {
  bandwidth                  = 5
  cen_bandwidth_package_name = var.name
  geographic_region_a_id     = "China"
  geographic_region_b_id     = "China"
}

resource "alicloud_cen_bandwidth_package_attachment" "default" {
  instance_id          = alicloud_cen_instance.default.id
  bandwidth_package_id = alicloud_cen_bandwidth_package.default.id
}

resource "alicloud_cen_transit_router" "default" {
  provider          = alicloud.hz
  cen_id            = alicloud_cen_bandwidth_package_attachment.default.instance_id
  support_multicast = true
}

resource "alicloud_cen_transit_router" "peer" {
  provider          = alicloud.qd
  cen_id            = alicloud_cen_bandwidth_package_attachment.default.instance_id
  support_multicast = true
}

resource "alicloud_cen_transit_router_peer_attachment" "default" {
  provider                              = alicloud.hz
  cen_id                                = alicloud_cen_bandwidth_package_attachment.default.instance_id
  transit_router_id                     = alicloud_cen_transit_router.default.transit_router_id
  peer_transit_router_id                = alicloud_cen_transit_router.peer.transit_router_id
  peer_transit_router_region_id         = "cn-qingdao"
  cen_bandwidth_package_id              = alicloud_cen_bandwidth_package_attachment.default.bandwidth_package_id
  bandwidth                             = 5
  transit_router_attachment_description = var.name
  transit_router_attachment_name        = var.name
}

resource "alicloud_cen_transit_router_multicast_domain" "default" {
  provider                                    = alicloud.hz
  transit_router_id                           = alicloud_cen_transit_router_peer_attachment.default.transit_router_id
  transit_router_multicast_domain_name        = var.name
  transit_router_multicast_domain_description = var.name
}

resource "alicloud_cen_transit_router_multicast_domain" "peer" {
  provider                                    = alicloud.qd
  transit_router_id                           = alicloud_cen_transit_router_peer_attachment.default.peer_transit_router_id
  transit_router_multicast_domain_name        = var.name
  transit_router_multicast_domain_description = var.name
}

resource "alicloud_cen_transit_router_multicast_domain_peer_member" "default" {
  provider                                = alicloud.hz
  transit_router_multicast_domain_id      = alicloud_cen_transit_router_multicast_domain.default.id
  peer_transit_router_multicast_domain_id = alicloud_cen_transit_router_multicast_domain.peer.id
  group_ip_address                        = "224.1.0.0"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cen_transit_router_multicast_domain_peer_member&spm=docs.r.cen_transit_router_multicast_domain_peer_member.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `group_ip_address` - (Required, ForceNew, String) The IP address of the multicast group to which the multicast member belongs. Value range: **224.0.0.1** to **239.255.255.254**.If the multicast group you specified does not exist in the current multicast domain, the system will automatically create a new multicast group for you in the current multicast domain.
* `transit_router_multicast_domain_id` - (Required, ForceNew, String) The ID of the multicast domain to which the multicast member belongs.
* `peer_transit_router_multicast_domain_id` - (Required, ForceNew, String) The IDs of the inter-region multicast domains.
* `dry_run` - (Optional, Bool) Specifies whether only to precheck the request.

## Attributes Reference

The following attributes are exported:

* `id` - The `key` of the resource supplied above.The value is formulated as `<transit_router_multicast_domain_id>:<group_ip_address>:<peer_transit_router_multicast_domain_id>`.
* `status` - (String) The status of the multicast resource. Valid values:
  - Registering: being created
  - Registered: available
  - Deregistering: being deleted

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Transit Router Multicast Domain Peer Member.
* `delete` - (Defaults to 10 mins) Used when delete the Transit Router Multicast Domain Peer Member.

## Import

Cen Transit Router Multicast Domain Peer Member can be imported using the id, which consists of transit_router_multicast_domain_id, group_ip_address and peer_transit_router_multicast_domain_id, e.g.

```shell
$terraform import alicloud_cen_transit_router_multicast_domain_peer_member.example <transit_router_multicast_domain_id>:<group_ip_address>:<peer_transit_router_multicast_domain_id>
```
