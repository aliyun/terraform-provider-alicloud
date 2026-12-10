---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_network_interfaces"
sidebar_current: "docs-alicloud-datasource-network-interfaces"
description: |-
  Provides a data source to get a list of elastic network interfaces according to the specified filters.
---

# alicloud_network_interfaces

-> **DEPRECATED:** This datasource has been renamed to [alicloud_ecs_network_interfaces](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/ecs_network_interfaces) from version 1.123.1.

Use this data source to get a list of elastic network interfaces according to the specified filters in an Alibaba Cloud account.

For information about elastic network interface and how to use it, see [Elastic Network Interface](https://www.alibabacloud.com/help/doc-detail/58496.html)

## Example Usage

```terraform
variable "name" {
  default = "networkInterfacesName"
}

resource "alicloud_vpc" "vpc" {
  vpc_name   = "${var.name}"
  cidr_block = "192.168.0.0/24"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vswitch" "vswitch" {
  vswitch_name      = "${var.name}"
  cidr_block        = "192.168.0.0/24"
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
  vpc_id            = "${alicloud_vpc.vpc.id}"
}

resource "alicloud_security_group" "group" {
  name   = "${var.name}"
  vpc_id = "${alicloud_vpc.vpc.id}"
}

resource "alicloud_network_interface" "interface" {
  name       = "${var.name}%d"
  vswitch_id = "${alicloud_vswitch.vswitch.id}"
  security_groups = [
  "${alicloud_security_group.group.id}"]
  description = "Basic test"
  private_ip  = "192.168.0.2"
  tags = {
    TF-VER = "0.11.3"
  }
}

resource "alicloud_instance" "instance" {
  availability_zone = "${data.alicloud_zones.default.zones.0.id}"
  security_groups = [
  "${alicloud_security_group.group.id}"]
  instance_type              = "ecs.e3.xlarge"
  system_disk_category       = "cloud_efficiency"
  image_id                   = "centos_7_04_64_20G_alibase_201701015.vhd"
  instance_name              = "${var.name}"
  vswitch_id                 = "${alicloud_vswitch.vswitch.id}"
  internet_max_bandwidth_out = 10
}

resource "alicloud_network_interface_attachment" "attachment" {
  instance_id          = "${alicloud_instance.instance.id}"
  network_interface_id = "${alicloud_network_interface.interface.id}"
}

data "alicloud_network_interfaces" "default" {
  ids = [
  "${alicloud_network_interface_attachment.attachment.network_interface_id}"]
  name_regex = "${var.name}"
  tags = {
    TF-VER = "0.11.3"
  }
  vpc_id            = "${alicloud_vpc.vpc.id}"
  vswitch_id        = "${alicloud_vswitch.vswitch.id}"
  private_ip        = "192.168.0.2"
  security_group_id = "${alicloud_security_group.group.id}"
  type              = "Secondary"
  instance_id       = "${alicloud_instance.instance.id}"
}

output "eni0_name" {
  value = "${data.alicloud_network_interfaces.default.interfaces.0.name}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of ENI IDs.
* `name_regex` - (Optional, String) A regex string to filter results by ENI name.
* `vpc_id` - (Optional, String) The VPC ID linked to ENIs.
* `vswitch_id` - (Optional, String) The vSwitch ID linked to ENIs.
* `private_ip` - (Optional, Deprecated, String) The primary private IP address of the ENI. Deprecated; use `primary_ip_address` instead.
* `security_group_id` - (Optional, String) The security group ID linked to ENIs.
* `name` - (Optional, Deprecated, String) The name of the ENIs. Deprecated; use `network_interface_name` instead.
* `type` - (Optional, String) The type of ENIs, Only support for "Primary" or "Secondary". Valid values: `Primary`, `Secondary`.
* `instance_id` - (Optional, String) The ECS instance ID that the ENI is attached to.
* `tags` - (Optional, Map) A map of tags assigned to ENIs.
* `output_file` - (Optional, String) The name of output file that saves the filter results.
* `resource_group_id` - (Optional, String, Available since v1.57.0) The Id of resource group which the network interface belongs.
* `network_interface_name` - (Optional, String) The name of the ENI.
* `primary_ip_address` - (Optional, String) The primary private IP address of the ENI.
* `service_managed` - (Optional, Bool) Whether the ENI is service managed.
* `status` - (Optional, String) The status of the ENI. Valid values: `Attaching`, `Available`, `CreateFailed`, `Creating`, `Deleting`, `Detaching`, `InUse`, `Linked`, `Linking`, `Unlinking`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of ENI names.
* `interfaces` - A list of ENIs.

---

### `interfaces`

The interfaces supports the following attributes:

* `id` - (String) ID of the ENI.
* `status` - (String) Current status of the ENI.
* `vpc_id` - (String) ID of the VPC that the ENI belongs to.
* `vswitch_id` - (String) ID of the vSwitch that the ENI is linked to.
* `zone_id` - (String) ID of the availability zone that the ENI belongs to.
* `private_ip` - (String) Primary private IP of the ENI.
* `private_ips` - (List) A list of secondary private IP address that is assigned to the ENI.
* `mac` - (String) MAC address of the ENI.
* `security_groups` - (List) A list of security group that the ENI belongs to.
* `name` - (String) Name of the ENI.
* `description` - (String) Description of the ENI.
* `instance_id` - (String) ID of the instance that the ENI is attached to.
* `creation_time` - (String) Creation time of the ENI.
* `tags` - (Map) A map of tags assigned to the ENI.
* `resource_group_id` - (String) The Id of resource group.
* `network_interface_id` - (String) The ID of the ENI.
* `network_interface_name` - (String) The name of the ENI.
* `primary_ip_address` - (String) The primary private IP address.
* `private_ip_addresses` - (List) A list of private IP addresses.
* `queue_number` - (Int) The queue number.
* `security_group_ids` - (List) A list of security group IDs.
* `service_id` - (Int) The service ID.
* `service_managed` - (Bool) Whether the ENI is service managed.
* `type` - (String) The type of the ENI.
* `network_interface_traffic_mode` - (String) The traffic mode.
* `owner_id` - (String) The owner ID.
* `associated_public_ip` - The associated public IP.
* `ipv6_sets` - (List) A list of IPv6 addresses.

---

### `interfaces-associated_public_ip`

The associated_public_ip supports the following attributes:

* `public_ip_address` - (String) The public IP address.
