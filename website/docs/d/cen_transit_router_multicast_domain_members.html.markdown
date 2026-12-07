---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_multicast_domain_members"
sidebar_current: "docs-alicloud-datasource-cen-transit-router-multicast-domain-members"
description: |-
  Provides a list of Cen Transit Router Multicast Domain Member owned by an Alibaba Cloud account.
---

# alicloud_cen_transit_router_multicast_domain_members

This data source provides Cen Transit Router Multicast Domain Member available to the user. [What is Transit Router Multicast Domain Member](https://www.alibabacloud.com/help/en/cen/developer-reference/api-cbn-2017-09-12-registertransitroutermulticastgroupmembers)

-> **NOTE:** Available since v1.195.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cen_transit_router_multicast_domain_members" "default" {
  transit_router_multicast_domain_id = "tr-mcast-domain-2d9oq455uk533zfr29"
}

output "alicloud_cen_transit_router_multicast_domain_member_example_id" {
  value = data.alicloud_cen_transit_router_multicast_domain_members.default.members.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Transit Router Multicast Domain Member IDs.
* `transit_router_multicast_domain_id` - (Required, String) The ID of the multicast domain to which the multicast member belongs.
* `network_interface_id` - (Optional, String) The ID of the ENI.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `members` - A list of Transit Router Multicast Domain Member Entries.

---

### `members`

The members supports the following attributes:

* `id` - (String) The `key` of the resource supplied above.The value is formulated as `<transit_router_multicast_domain_id>:<group_ip_address>:<network_interface_id>`.
* `group_ip_address` - (String) The IP address of the multicast group to which the multicast member belongs. If the multicast group you specified does not exist in the current multicast domain, the system will automatically create a new multicast group for you in the current multicast domain.
* `network_interface_id` - (String) ENI ID of multicast member.
* `status` - (String) The status of the resource
* `transit_router_multicast_domain_id` - (String) The ID of the multicast domain to which the multicast member belongs.
* `vpc_id` - (String) The VPC to which the ENI of the multicast member belongs. This field is mandatory for VPCs owned by another accounts.
