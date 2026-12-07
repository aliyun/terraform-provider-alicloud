---
subcategory: "ENS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ens_security_groups"
sidebar_current: "docs-alicloud-datasource-ens-security-groups"
description: |-
  Provides a list of ENS Security Groups to the user.
---

# alicloud_ens_security_groups

This data source provides the ENS Security Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.287.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ens_security_groups" "default" {
  security_group_name = "tf-example"
  ids                 = ["sg-xxx"]
}
output "first_group_id" {
  value = data.alicloud_ens_security_groups.default.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` to get more details of the security groups.
* `ids` - (Optional, Computed, List) A list of Security Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Security Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `security_group_id` - (Optional, String) The ID of the Security Group.
* `security_group_name` - (Optional, String) The name of the Security Group.

## Attributes Reference

The following attributes are exported:

* `ids` - (List) A list of Security Group IDs.
* `names` - (List) A list of Security Group names.
* `groups` - A list of Security Groups.

---

### `groups`

The groups supports the following attributes:

* `create_time` - (String) Creation time of the security group, UTC time.
* `description` - (String) Security group description information.
* `id` - (String) The ID of the Security Group.
* `instance_count` - (Int) Number of instances associated with a security group.
* `permissions` - A collection of rules for a security group instance.
* `security_group_id` - (String) The ID of the Security Group.
* `security_group_name` - (String) Security group name.

---

### `groups-permissions`

The permissions supports the following attributes:

* `creation_time` - (String) Creation time, UTC time.
* `description` - (String) Rule description information.
* `dest_cidr_ip` - (String) Destination IP address segment for outbound authorization.
* `direction` - (String) Authorized direction.
* `ip_protocol` - (String) IP protocol.
* `ipv6_dest_cidr_ip` - (String) The target IPv6 address segment.
* `ipv6_source_cidr_ip` - (String) The source IPv6 address segment.
* `policy` - (String) Authorization Policy.
* `port_range` - (String) Source end port range.
* `priority` - (Int) Rule Priority.
* `source_cidr_ip` - (String) Source IP address segment, used for inbound authorization.
* `source_port_range` - (String) The port range of the source security group.
