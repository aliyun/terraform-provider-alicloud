---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpcs"
sidebar_current: "docs-alicloud-datasource-vpcs"
description: |-
    Provides a list of VPCs owned by an Alibaba Cloud account.
---

# alicloud_vpcs

This data source provides VPCs available to the user.

-> **NOTE:** Available since v1.2.0.

## Example Usage

```terraform
data "alicloud_vpcs" "vpcs_ds" {
  cidr_block = "172.16.0.0/12"
  status     = "Available"
  name_regex = "^foo"
}

output "first_vpc_id" {
  value = "${data.alicloud_vpcs.vpcs_ds.vpcs.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `cidr_block` - (Optional, String) Filter results by a specific CIDR block. For example: "172.16.0.0/12".
* `status` - (Optional, String) Filter results by a specific status. Valid value are `Pending` and `Available`. Valid values: `Available`, `Pending`.
* `name_regex` - (Optional, String) A regex string to filter VPCs by name.
* `is_default` - (Optional, type: bool, Bool) Indicate whether the VPC is the default one in the specified region.
* `vswitch_id` - (Optional, String) Filter results by the specified vSwitch.
* `tags` - (Optional, Map, Available in v1.55.3+) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `ids` - (Optional, Computed, List, Available in 1.52.0+) A list of VPC IDs.
* `resource_group_id` - (Optional, String, Available in 1.60.0+) The Id of resource group which VPC belongs.
* `dhcp_options_set_id` - (Optional, String, Available in v1.119.0+) The ID of dhcp options set.
* `dry_run` - (Optional, Bool, Available in v1.119.0+) Indicates whether to check this request only. Valid values: `true` and `false`.
* `vpc_name` - (Optional, String, Available in v1.119.0+) The name of the VPC.
* `vpc_owner_id` - (Optional, Int, Available in v1.119.0+) The owner ID of VPC.
* `enable_details` -(Optional, Bool, Available in v1.119.0+) Default to `true`. Set it to true can output the `route_table_id`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of VPC IDs.
* `names` - (List) A list of VPC names.
* `vpcs` - A list of VPCs.

---

### `vpcs`

The vpcs supports the following attributes:

* `id` - (String) ID of the VPC.
* `region_id` - (String) ID of the region where the VPC is located.
* `status` - (String) Status of the VPC.
* `vpc_name` - (String) Name of the VPC.
* `vswitch_ids` - (List) List of vSwitch IDs in the specified VPC
* `cidr_block` - (String) CIDR block of the VPC.
* `vrouter_id` - (String) ID of the VRouter.
* `route_table_id` - (String) Route table ID of the VRouter.
* `resource_group_id` - (String) The ID of the resource group to which the VPC belongs.
* `description` - (String) Description of the VPC
* `dhcp_options_set_id` - (String) The ID of the DHCP options set.
* `dhcp_options_set_status` - (String) The status of the DHCP options set. Valid values: `Available`, `InUse`, `Deleted`, `Pending`.
* `dns_hostname_status` - (String) Indicates whether the Domain Name System (DNS) feature is enabled.
* `is_default` - (Bool) Whether the VPC is the default VPC in the region.
* `creation_time` - (String) Time of creation.
* `tags` - (Map) A map of tags assigned to the VPC.
* `ipv6_cidr_block` - (String) The IPv6 CIDR block of the VPC.
* `router_id` - (String) The ID of the VRouter.
* `secondary_cidr_blocks` - (List) A list of secondary IPv4 CIDR blocks of the VPC.
* `user_cidrs` - (List) A list of user CIDRs.
* `vpc_id` - (String) ID of the VPC.
