---
subcategory: "Elastic Container Instance (ECI)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eci_virtual_nodes"
sidebar_current: "docs-alicloud-datasource-eci-virtual-nodes"
description: |-
  Provides a list of Eci Virtual Nodes to the user.
---

# alicloud_eci_virtual_nodes

This data source provides the Eci Virtual Nodes of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.145.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_eci_virtual_nodes" "ids" {
  ids = ["example_value-1", "example_value-2"]
}
output "eci_virtual_node_id_1" {
  value = data.alicloud_eci_virtual_nodes.ids.nodes.0.id
}

data "alicloud_eci_virtual_nodes" "nameRegex" {
  name_regex = "^my-VirtualNode"
}
output "eci_virtual_node_id_2" {
  value = data.alicloud_eci_virtual_nodes.nameRegex.nodes.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Virtual Node IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Virtual Node name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The resource group ID. If when you create a GPU does not specify a resource group instance will automatically add the account's default resource group.
* `security_group_id` - (Optional, String) VNode itself and by VNode created (ECI) the security group used by.
* `status` - (Optional, String) The Status of the virtual node. Valid values: `Cleaned`, `Failed`, `Pending`, `Ready`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `virtual_node_name` - (Optional, String) The name of the virtual node.
* `vswitch_id` - (Optional, String) The ID of the vSwitch.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Virtual Node names.
* `nodes` - A list of Eci Virtual Nodes.

---

### `nodes`

The nodes supports the following attributes:

* `cpu` - (Int) The Number of CPU.
* `create_time` - (String) The creation time of the virtual node.
* `eni_instance_id` - (String) The ENI instance ID.
* `events` - The event list.
* `id` - (String) The ID of the Virtual Node.
* `internet_ip` - (String) The IP address of a public network.
* `intranet_ip` - (String) The private IP address of the RDS instance.
* `memory` - (Int) The memory size.
* `ram_role_name` - (String) The ram role.
* `resource_group_id` - (String) The resource group ID.
* `security_group_id` - (String) The security group ID.
* `status` - (String) The Status of the virtual node.
* `tags` - (Map) A mapping of tags to assign to the resource.
* `virtual_node_id` - (String) Of the virtual node number.
* `virtual_node_name` - (String) The name of the virtual node.
* `vpc_id` - (String) The ID of the VPC.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The Zone.

---

### `nodes-events`

The events supports the following attributes:

* `type` - (String) The Event type.
* `count` - (Int) The number of occurrences.
* `first_timestamp` - (String) The first presentation time stamp.
* `last_timestamp` - (String) The most recent time stamp.
* `message` - (String) The event of the message body.
* `name` - (String) The name of the event.
* `reason` - (String) The causes of the incident.
