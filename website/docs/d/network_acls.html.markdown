---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_network_acls"
sidebar_current: "docs-alicloud-datasource-network-acls"
description: |-
  Provides a list of Network Acls to the user.
---

# alicloud_network_acls

This data source provides the Network Acls of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.122.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_network_acls" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_network_acl_id" {
  value = data.alicloud_network_acls.example.acls.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Network Acl ID.
* `name_regex` - (Optional, String) A regex string to filter results by Network Acl name.
* `network_acl_name` - (Optional, String) The name of the network ACL.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The state of the network ACL. Valid values: `Available` and `Modifying`.
* `vpc_id` - (Optional, String) The ID of the associated VPC.
* `resource_type` - (Optional, String) The type of the associated resource. Valid values `VSwitch`. `resource_type` and `resource_id` need to be specified at the same time to take effect.
* `resource_id` - (Optional, String) The ID of the associated resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Network Acl names.
* `acls` - A list of Network Acls.

---

### `acls`

The acls supports the following attributes:

* `description` - (String) Description of network ACL information.
* `egress_acl_entries` - Output direction rule information.
* `id` - (String) The ID of the Network Acl.
* `ingress_acl_entries` - Entry direction rule information.
* `network_acl_id` - (String) The first ID of the resource.
* `network_acl_name` - (String) The name of the network ACL.
* `resources` - The associated resource.
* `status` - (String) The state of the network ACL.
* `vpc_id` - (String) The ID of the associated VPC.

---

### `acls-egress_acl_entries`

The egress_acl_entries supports the following attributes:

* `description` - (String) Give the description information of the direction rule.
* `destination_cidr_ip` - (String) The destination address segment.
* `network_acl_entry_name` - (String) The name of the entry for the direction rule.
* `policy` - (String) The  authorization policy.
* `port` - (String) Destination port range.
* `protocol` - (String) Transport  layer protocol.

---

### `acls-ingress_acl_entries`

The ingress_acl_entries supports the following attributes:

* `source_cidr_ip` - (String) The source address field.
* `description` - (String) Description of the entry direction rule.
* `network_acl_entry_name` - (String) The name of the entry direction rule entry.
* `policy` - (String) The authorization policy.
* `port` - (String) Source port range.
* `protocol` - (String) Transport layer protocol.

---

### `acls-resources`

The resources supports the following attributes:

* `resource_id` - (String) The ID of the associated resource.
* `resource_type` - (String) The type of the associated resource.
* `status` - (String) The state of the associated resource.
