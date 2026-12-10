---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_network_interfaces"
sidebar_current: "docs-alicloud-datasource-ecs-network-interfaces"
description: |-
  Provides a list of Ecs Network Interfaces to the user.
---

# alicloud_ecs_network_interfaces

This data source provides the Ecs Network Interfaces of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.123.1.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_network_interfaces" "example" {
  name_regex = "eni-ipv6"
}

output "first_ecs_network_interface_id" {
  value = data.alicloud_ecs_network_interfaces.example.interfaces.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Network Interface IDs.
* `instance_id` - (Optional, String) The instance id.
* `name` - (Optional, ForceNew, Deprecated in v1.123.1+, String) Field `name` has been deprecated from provider version 1.123.1. New field `network_interface_name` instead
* `name_regex` - (Optional, String) A regex string to filter results by Network Interface name.
* `network_interface_name` - (Optional, String) The network interface name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `primary_ip_address` - (Optional, String) The primary private IP address of the ENI.
* `private_ip` - (Optional, ForceNew, Deprecated in v1.123.1+, String) Field `private_ip` has been deprecated from provider version 1.123.1. New field `primary_ip_address` instead
* `resource_group_id` - (Optional, String) The resource group id.
* `security_group_id` - (Optional, String) The security group id.
* `service_managed` - (Optional, Bool) Whether the user of the elastic network card is a cloud product or a virtual vendor.
* `status` - (Optional, String) The status of ENI. Valid Values: `Attaching`, `Available`, `CreateFailed`, `Creating`, `Deleting`, `Detaching`, `InUse`, `Linked`, `Linking`, `Unlinking`.
* `type` - (Optional, String) The type of ENI. Valid Values: `Primary`, `Secondary`.
* `vpc_id` - (Optional, String) The vpc id.
* `vswitch_id` - (Optional, String) The vswitch id.
* `tags` - (Optional, Map) A map of tags assigned to ENIs.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Network Interface names.
* `interfaces` - A list of Ecs Network Interfaces.

---

### `interfaces`

The interfaces supports the following attributes:

* `creation_time` - (String) The creation time.
* `description` - (String) The description of the ENI.
* `id` - (String) The ID of the Network Interface.
* `instance_id` - (String) The instance id.
* `mac` - (String) The MAC address of the ENI.
* `name` - (String) The network interface name.
* `network_interface_id` - (String) The network interface id.
* `network_interface_name` - (String) The network interface name.
* `network_interface_traffic_mode` - (String) The communication mode of the elastic network card.
* `owner_id` - (String) The ID of the account to which the ENIC belongs.
* `primary_ip_address` - (String) The primary private IP address of the ENI.
* `private_ip` - (String) The primary private IP address of the ENI.
* `private_ip_addresses` - (List) A list of secondary private IP address that is assigned to the ENI.
* `private_ips` - (List) A list of secondary private IP address that is assigned to the ENI.
* `queue_number` - (Int) Number of network card queues.
* `resource_group_id` - (String) The resource group id.
* `security_group_ids` - (List) The security group ids.
* `security_groups` - (List) The security groups.
* `service_managed` - (Bool) Whether the user of the elastic network card is a cloud product or a virtual vendor.
* `service_id` - (Int) The service id.
* `status` - (String) The status of the ENI.
* `tags` - (Map) The tags.
* `type` - (String) The type of the ENI.
* `vpc_id` - (String) The Vpc Id.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The zone id.
* `associated_public_ip` - (Available since v1.163.0) The EIP associated with the secondary private IP address of the ENI.
* `ipv6_sets` - (List, Available since v1.228.0) A list of IPv6 addresses that is assigned to the ENI.

---

### `interfaces-associated_public_ip`

The associated_public_ip supports the following attributes:

* `public_ip_address` - (String) The EIP of the ENI.
