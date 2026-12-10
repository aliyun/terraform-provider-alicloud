---
subcategory: "Bastion Host"
layout: "alicloud"
page_title: "Alicloud: alicloud_bastionhost_instances"
sidebar_current: "docs-alicloud-bastionhost-instances"
description: |-
  Provides a list of cloud Bastionhost instances available to the user.
---

# alicloud_bastionhost_instances

-> **NOTE:** From the version 1.132.0, the data source has been renamed to `alicloud_bastionhost_instances`.

This data source provides a list of cloud Bastionhost instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.63.0.

## Example Usage

```terraform
data "alicloud_bastionhost_instances" "instance" {
  description_regex = "^bastionhost"
}

output "instance" {
  value = data.alicloud_bastionhost_instances.instance.*.id
}
```

## Argument Reference

The following arguments are supported:

* `description_regex` - (Optional, String) A regex string to filter results by the instance description.
* `ids` - (Optional, Computed, List) Matched instance IDs to filter data source result.
* `output_file` - (Optional, String) File name to persist data source output.
* `tags` - (Optional, Map) A map of tags assigned to the bastionhost instance.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `descriptions` - (List) A list of descriptions of the matched instances.
* `instances` - A list of apis.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The instance's id.
* `description` - (String) The instance's remark.
* `user_vswitch_id` - (String) The instance's vSwitch ID.
* `private_domain` - (String) The instance's private domain name.
* `public_domain` - (String) The instance's public domain name.
* `instance_status` - (String) The instance's status.
* `public_network_access` - (Bool) The instance's public network access configuration.
* `security_group_ids` - (List) The instance's security group configuration.
* `license_code` - (String) The instance's license code.
* `tags` - (Map) A map of tags assigned to the bastionhost instance.
* `storage` - (String) The storage of Cloud Bastionhost instance in TB.
* `bandwidth` - (String) The bandwidth of Cloud Bastionhost instance.
