---
subcategory: "Bastion Host"
layout: "alicloud"
page_title: "Alicloud: alicloud_bastionhost_hosts"
sidebar_current: "docs-alicloud-datasource-bastionhost-hosts"
description: |-
  Provides a list of Bastionhost Hosts to the user.
---

# alicloud_bastionhost_hosts

This data source provides the Bastionhost Hosts of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_bastionhost_hosts" "ids" {
  instance_id = "example_value"
  ids         = ["1", "2"]
}
output "bastionhost_host_id_1" {
  value = data.alicloud_bastionhost_hosts.ids.hosts.0.id
}

data "alicloud_bastionhost_hosts" "nameRegex" {
  instance_id = "example_value"
  name_regex  = "^my-Host"
}
output "bastionhost_host_id_2" {
  value = data.alicloud_bastionhost_hosts.nameRegex.hosts.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `host_address` - (Optional, String) The host address.
* `host_name` - (Optional, String) Specify the new create a host name of the supports up to 128 characters.
* `ids` - (Optional, Computed, List)  A list of Host IDs.
* `instance_id` - (Required, String) Specify the new create a host where the Bastion host ID of.
* `name_regex` - (Optional, String) A regex string to filter results by Host name.
* `os_type` - (Optional, String) Specify the new create the host's operating system. Valid values: `Linux`, `Windows`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `source` - (Optional, String) Specify the new create a host of source. Valid values: `Ecs`, `Local`, `Rds`.
* `source_instance_id` - (Optional, String) Specify the newly created ECS instance ID or dedicated cluster host ID.
* `source_instance_state` - (Optional, String) The source instance state. Supported values:
  - `Normal`: Normal.
  - `Release`: Released.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Host names.
* `hosts` - A list of Bastionhost Hosts.

---

### `hosts`

The hosts supports the following attributes:

* `active_address_type` - (String) Specify the new create a host of address types. Valid values: `Public`: the IP address of a Public network Private: Private network address.
* `comment` - (String) Specify a host of notes, supports up to 500 characters.
* `host_id` - (String) The host ID.
* `host_name` - (String) Specify the new create a host name of the supports up to 128 characters.
* `host_private_address` - (String) Specify the new create a host of the private network address, it is possible to use the domain name or IP ADDRESS.
* `host_public_address` - (String) Specify the new create a host of the IP address of a public network, it is possible to use the domain name or IP ADDRESS.
* `id` - (String) The ID of the Host.
* `instance_id` - (String) Specify the new create a host where the Bastion host ID of.
* `os_type` - (String) Specify the new create the host's operating system. Valid values: `Linux` Windows.
* `protocols` - The host of the protocol information.
* `source` - (String) Specify the new create a host of source. Valid values: `Local`: localhost Ecs:ECS instance Rds:RDS exclusive cluster host.
* `source_instance_id` - (String) Specify the newly created ECS instance ID or dedicated cluster host ID.

---

### `hosts-protocols`

The protocols supports the following attributes:

* `host_finger_print` - (String) Host fingerprint information, it is possible to uniquely identify a host.
* `port` - (Int) Host the service port of the RDS.
* `protocol_name` - (String) The host uses the protocol name.
