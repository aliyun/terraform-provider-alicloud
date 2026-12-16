---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_multicast_domain_member"
sidebar_current: "docs-alicloud-resource-cen-transit-router-multicast-domain-member"
description: |-
  Provides a Alicloud Cen Transit Router Multicast Domain Member resource.
---

# alicloud_cen_transit_router_multicast_domain_member

Provides a Cen Transit Router Multicast Domain Member resource.

For information about Cen Transit Router Multicast Domain Member and how to use it, see [What is Transit Router Multicast Domain Member](https://www.alibabacloud.com/help/en/cen/developer-reference/api-cbn-2017-09-12-registertransitroutermulticastgroupmembers).

-> **NOTE:** Available since v1.195.0.

## Prerequisites and Creation Order

A transit router multicast domain member adds an ENI to a multicast group in a multicast domain. Create the prerequisites in the following order so that they already exist and are ready when the member is created:

1. `alicloud_cen_transit_router_multicast_domain` and `alicloud_cen_transit_router_vpc_attachment` — create the multicast domain on the transit router, and connect the VPC that hosts the ENI to the transit router. The vSwitch that hosts the ENI must be in this VPC.
2. `alicloud_cen_transit_router_multicast_domain_association` — associate the vSwitch with the multicast domain. Set `transit_router_attachment_id` to the VPC connection's `transit_router_attachment_id` and `vswitch_id` to the vSwitch that hosts the ENI. The association is asynchronous (`Associating` to `Associated`).
3. `alicloud_cen_transit_router_multicast_domain_member` — create the member only after the multicast domain association exists. The `network_interface_id` is the ENI in the associated vSwitch.

The example below creates these resources in this order and links them through attribute references such as `alicloud_cen_transit_router_vpc_attachment.example.transit_router_attachment_id` and `alicloud_cen_transit_router_multicast_domain_association.example.transit_router_multicast_domain_id`, so Terraform infers the dependencies automatically. If the association is declared in the same Terraform module (the same state) as the member and you reference an existing multicast domain ID directly, you can set `depends_on = [alicloud_cen_transit_router_multicast_domain_association.example]` on the member resource; that address must exist as a resource declared in that module. If the multicast domain or the association already exists outside this module or state, `depends_on` cannot reference it: create or provision them first and pass their IDs in from the module that manages them (for example through module outputs), so the association is complete before this member is created.

## Supported Modes and Billing

- Only Enterprise Edition transit routers support multicast, and multicast must be enabled when the transit router is created (`support_multicast = true`); it cannot be disabled afterwards. Confirm that the selected region supports multicast.
- Both `static mode` and `IGMP mode` are supported: multicast members are joined either statically by this resource or dynamically through IGMP. `IGMP mode` is a public preview feature that requires account access approval; without it, creating an IGMP-mode multicast domain is rejected (for example with `OperationUnsupported.Igmpv2Support`). Enable it with `options.igmpv2_support = "enable"` on `alicloud_cen_transit_router_multicast_domain`; once enabled it cannot be disabled. This resource manages static members; IGMP members are learned dynamically and are not added or removed by it.
- Multicast traffic incurs connection fees, data processing fees and, for cross-region members, inter-region connection fees. The inter-region connection can take bandwidth from a bandwidth plan or be billed by data transfer; a bandwidth plan is not the only option.
- Error codes such as `InvalidOperation.BandwidthLimitNotExist` or `InvalidVpcId.NotFound` each describe one specific failure. Check the prerequisites above and the resource states instead of assuming that the only cause is a missing dependency or that a bandwidth plan must be purchased.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cen_transit_router_multicast_domain_member&exampleId=ec201f74-c4c0-0019-d791-cc9fc3743e497ba0dc64&activeTab=example&spm=docs.r.cen_transit_router_multicast_domain_member.0.ec201f74c4&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf_example"
}

data "alicloud_cen_transit_router_available_resources" "default" {
}

locals {
  zone = data.alicloud_cen_transit_router_available_resources.default.resources[0].master_zones[1]
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = var.name
  cidr_block   = "192.168.1.0/24"
  vpc_id       = alicloud_vpc.example.id
  zone_id      = local.zone
}

resource "alicloud_security_group" "example" {
  name   = var.name
  vpc_id = alicloud_vpc.example.id
}

resource "alicloud_ecs_network_interface" "example" {
  network_interface_name = var.name
  vswitch_id             = alicloud_vswitch.example.id
  primary_ip_address     = cidrhost(alicloud_vswitch.example.cidr_block, 100)
  security_group_ids     = [alicloud_security_group.example.id]
}

resource "alicloud_cen_instance" "example" {
  cen_instance_name = var.name
}

resource "alicloud_cen_transit_router" "example" {
  transit_router_name = var.name
  cen_id              = alicloud_cen_instance.example.id
  support_multicast   = true
}

resource "alicloud_cen_transit_router_multicast_domain" "example" {
  transit_router_id                    = alicloud_cen_transit_router.example.transit_router_id
  transit_router_multicast_domain_name = var.name
}

resource "alicloud_cen_transit_router_vpc_attachment" "example" {
  cen_id            = alicloud_cen_transit_router.example.cen_id
  transit_router_id = alicloud_cen_transit_router_multicast_domain.example.transit_router_id
  vpc_id            = alicloud_vpc.example.id
  zone_mappings {
    zone_id    = local.zone
    vswitch_id = alicloud_vswitch.example.id
  }
}

resource "alicloud_cen_transit_router_multicast_domain_association" "example" {
  transit_router_multicast_domain_id = alicloud_cen_transit_router_multicast_domain.example.id
  transit_router_attachment_id       = alicloud_cen_transit_router_vpc_attachment.example.transit_router_attachment_id
  vswitch_id                         = alicloud_vswitch.example.id
}

resource "alicloud_cen_transit_router_multicast_domain_member" "example" {
  vpc_id                             = alicloud_vpc.example.id
  transit_router_multicast_domain_id = alicloud_cen_transit_router_multicast_domain_association.example.transit_router_multicast_domain_id
  network_interface_id               = alicloud_ecs_network_interface.example.id
  group_ip_address                   = "239.1.1.1"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cen_transit_router_multicast_domain_member&spm=docs.r.cen_transit_router_multicast_domain_member.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `transit_router_multicast_domain_id` - (Required, ForceNew, String) The ID of the multicast domain to which the multicast member belongs.
* `group_ip_address` - (Required, ForceNew, String) The IP address of the multicast group to which the multicast member belongs. If the multicast group you specified does not exist in the current multicast domain, the system will automatically create a new multicast group for you in the current multicast domain.
* `network_interface_id` - (Required, ForceNew, String) The ID of the ENI.
* `vpc_id` - (Optional, ForceNew, Computed, String) The VPC to which the ENI of the multicast member belongs. This field is mandatory for VPCs owned by another accounts.
* `dry_run` - (Optional, Bool) Specifies whether only to precheck the request.

## Attributes Reference

The following attributes are exported:

* `id` - The `key` of the resource supplied above. It formats as `<transit_router_multicast_domain_id>:<group_ip_address>:<network_interface_id>`.
* `status` - (String) The status of the Transit Router Multicast Domain Member.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Transit Router Multicast Domain Member.
* `delete` - (Defaults to 10 mins) Used when delete the Transit Router Multicast Domain Member.

## Import

Cen Transit Router Multicast Domain Member can be imported using the id, which consists of transit_router_multicast_domain_id, group_ip_address and network_interface_id, e.g.

```shell
$terraform import alicloud_cen_transit_router_multicast_domain_member.example <transit_router_multicast_domain_id>:<group_ip_address>:<network_interface_id>
```
