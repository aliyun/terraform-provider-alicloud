---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_network_interface"
description: |-
  Provides an ECS Elastic Network Interface resource.
---

# alicloud_network_interface

-> **DEPRECATED:** This resource has been renamed to [alicloud_ecs_network_interface](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ecs_network_interface) from version 1.123.1.

Provides an ECS Elastic Network Interface resource.

For information about Elastic Network Interface and how to use it, see [Elastic Network Interface](https://www.alibabacloud.com/help/doc-detail/58496.html).

-> **NOTE:** Only one of private_ips or private_ips_count can be specified when assign private IPs.

## Example Usage

```terraform
variable "name" {
  default = "networkInterfaceName"
}

resource "alicloud_vpc" "vpc" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/24"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vswitch" "vswitch" {
  name       = var.name
  cidr_block = "192.168.0.0/24"
  zone_id    = data.alicloud_zones.default.zones[0].id
  vpc_id     = alicloud_vpc.vpc.id
}

resource "alicloud_security_group" "group" {
  name   = var.name
  vpc_id = alicloud_vpc.vpc.id
}

resource "alicloud_network_interface" "default" {
  network_interface_name = var.name
  vswitch_id             = alicloud_vswitch.vswitch.id
  security_group_ids     = [alicloud_security_group.group.id]
  private_ip             = "192.168.0.2"
  private_ips_count      = 3
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_network_interface&spm=docs.r.network_interface.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `vswitch_id` - (Required, ForceNew, String) The VSwitch to create the ENI in.
* `network_interface_name` - (Optional, Computed, String) Name of the ENI.
* `description` - (Optional, String) Description of the ENI. This description can have a string of 2 to 256 characters, It cannot begin with http:// or https://. Default value is null.
* `primary_ip_address` - (Optional, ForceNew, Computed, String) The primary private IP of the ENI. This parameter conflicts with `private_ip`.
* `private_ip` - (Optional, ForceNew, Deprecated, String) Deprecated, use `primary_ip_address` instead. This parameter conflicts with `primary_ip_address`.
* `private_ip_addresses` - (Optional, Computed, Set) List of secondary private IPs to assign to the ENI. This parameter conflicts with `private_ips`, `secondary_private_ip_address_count`, `private_ips_count`, `ipv4_prefixes`, `ipv4_prefix_count`.
* `private_ips` - (Optional, Deprecated, Set) Deprecated, use `private_ip_addresses` instead. This parameter conflicts with `private_ip_addresses`, `secondary_private_ip_address_count`, `private_ips_count`, `ipv4_prefixes`, `ipv4_prefix_count`.
* `queue_number` - (Optional, Computed, Int) The queue number of the ENI.
* `resource_group_id` - (Optional, ForceNew, String) The Id of resource group which the network interface belongs.
* `secondary_private_ip_address_count` - (Optional, Computed, Int) Number of secondary private IPs to assign to the ENI. This parameter conflicts with `private_ips_count`, `private_ip_addresses`, `private_ips`, `ipv4_prefixes`, `ipv4_prefix_count`.
* `private_ips_count` - (Optional, Deprecated, Int) Deprecated, use `secondary_private_ip_address_count` instead. This parameter conflicts with `secondary_private_ip_address_count`, `private_ip_addresses`, `private_ips`, `ipv4_prefixes`, `ipv4_prefix_count`.
* `security_group_ids` - (Optional, Computed, Set) A list of security group ids to associate with. This parameter conflicts with `security_groups`.
* `security_groups` - (Optional, Deprecated, Set) Deprecated, use `security_group_ids` instead. This parameter conflicts with `security_group_ids`.
* `name` - (Optional, Deprecated, String) Deprecated, use `network_interface_name` instead.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `ipv6_address_count` - (Optional, Computed, Int) The number of IPv6 addresses to assign to the ENI. It conflicts with `ipv6_addresses`.
* `ipv6_addresses` - (Optional, Computed, Set) A list of IPv6 addresses to assign to the ENI. It conflicts with `ipv6_address_count`.
* `ipv4_prefix_count` - (Optional, Computed, Int) The number of IPv4 prefixes to assign to the ENI. This parameter conflicts with `ipv4_prefixes`, `private_ip_addresses`, `secondary_private_ip_address_count`, `private_ip_addresses`, `private_ips_count`.
* `ipv4_prefixes` - (Optional, Computed, Set) A list of IPv4 prefixes to assign to the ENI. This parameter conflicts with `ipv4_prefix_count`, `private_ip_addresses`, `secondary_private_ip_address_count`, `private_ip_addresses`, `private_ips_count`.
* `instance_type` - (Optional, ForceNew, Computed, String) The instance type of the ENI.
* `network_interface_traffic_mode` - (Optional, ForceNew, Computed, String) The traffic mode of the ENI.
* `source_dest_check` - (Optional, Bool) Whether to enable SourceDestCheck of the ENI.
* `delete_on_release` - (Optional, Computed, Bool) Whether to delete the ENI when it is released.
* `queue_pair_number` - (Optional, Computed, Int, Available since v2.9.0) The number of queues for the RDMA ENI.

## Attributes Reference

The following attributes are exported:

* `id` - The ENI ID.
* `mac` - (String, Available since v1.54.0) The MAC address of an ENI.
* `status` - (String) The status of the ENI.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 2 mins) Used when create the resource.
* `delete` - (Defaults to 1 mins) Used when delete the resource.
* `update` - (Defaults to 1 mins) Used when update the resource.

## Import

ENI can be imported using the id, e.g.

```shell
$ terraform import alicloud_network_interface.eni eni-abc1234567890000
```
