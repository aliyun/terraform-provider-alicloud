---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vswitches"
sidebar_current: "docs-alicloud-datasource-vswitches"
description: |-
    Provides a list of vSwitch owned by an Alibaba Cloud account.
---

# alicloud_vswitches

This data source provides a list of VSwitches owned by an Alibaba Cloud account.

-> **NOTE:** Available since v1.7.2.

## Example Usage

```terraform
variable "name" {
  default = "vswitchDatasourceName"
}
data "alicloud_zones" "default" {}

resource "alicloud_vpc" "vpc" {
  cidr_block = "172.16.0.0/16"
  vpc_name   = "${var.name}"
}

resource "alicloud_vswitch" "vswitch" {
  vswitch_name      = "${var.name}"
  cidr_block        = "172.16.0.0/24"
  vpc_id            = "${alicloud_vpc.vpc.id}"
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
}

data "alicloud_vswitches" "default" {
  name_regex = "${alicloud_vswitch.vswitch.vswitch_name}"
}
```

## Argument Reference

The following arguments are supported:

* `cidr_block` - (Optional, String) Filter results by a specific CIDR block. For example: "172.16.0.0/12".
* `zone_id` - (Optional, String) The availability zone of the vSwitch.
* `name_regex` - (Optional, String) A regex string to filter results by name.
* `is_default` - (Optional, type: bool, Bool) Indicate whether the vSwitch is created by the system.
* `vpc_id` - (Optional, String) ID of the VPC that owns the vSwitch.
* `tags` - (Optional, Map, Available in v1.55.3+) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `ids` - (Optional, Computed, List, Available in 1.52.0+) A list of vSwitch IDs.
* `resource_group_id` - (Optional, String, Available in 1.60.0+) The Id of resource group which VSWitch belongs.
* `dry_run` - (Optional, Bool, Available in 1.119.0+) Specifies whether to precheck this request only. Valid values: `true` and `false`.
* `route_table_id` - (Optional, String, Available in 1.119.0+) The route table ID of the vSwitch.
* `status` - (Optional, String, Available in 1.119.0+) The status of the vSwitch. Valid values: `Available` and `Pending`.
* `vswitch_name` - (Optional, String, Available in 1.119.0+) The name of the vSwitch.
* `vswitch_owner_id` - (Optional, Int, Available in 1.119.0+) The vSwitch owner id.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of vSwitch IDs.
* `names` - (List) A list of vSwitch names.
* `vswitches` - A list of VSwitches.

---

### `vswitches`

The vswitches supports the following attributes:

* `id` - (String) ID of the vSwitch.
* `zone_id` - (String) ID of the availability zone where the vSwitch is located.
* `vpc_id` - (String) ID of the VPC that owns the vSwitch.
* `name` - (String) Name of the vSwitch.
* `cidr_block` - (String) CIDR block of the vSwitch.
* `description` - (String) Description of the vSwitch.
* `is_default` - (Bool) Whether the vSwitch is the default one in the region.
* `enable_ipv6` - (Bool) Whether the IPv6 function is enabled in the vSwitch.
* `creation_time` - (String) Time of creation.
* `available_ip_address_count` - (Int) The available ip address count of the vSwitch.
* `resource_group_id` - (String) The resource group ID of the vSwitch.
* `route_table_id` - (String) The route table ID of the vSwitch.
* `status` - (String) The status of the vSwitch.
* `tags` - (Map) The Tags of the vSwitch.
* `vswitch_id` - (String) ID of the vSwitch.
* `vswitch_name` - (String) Name of the vSwitch.
* `ipv6_cidr_block` - (String) The IPv6 CIDR block of the switch.
