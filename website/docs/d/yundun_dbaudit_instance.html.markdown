---
subcategory: "Cloud DBAudit (DBAudit)"
layout: "alicloud"
page_title: "Alicloud: alicloud_yundun_dbaudit_instance"
sidebar_current: "docs-alicloud-yundun_dbaudit-instance"
description: |-
  Provides a list of cloud DBaudit(yundun_dbaudit) instances available to the user.
---

# alicloud\_yundun_dbaudit_instance

This data source provides a list of cloud DBAudit instances in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.62.0.

## Example Usage

```terraform
data "alicloud_yundun_dbaudit_instance" "instance" {
  description_regex = "^dbaudit"
}

output "instance" {
  value = "${alicloud_yundun_dbaudit_instance.instance.*.id}"
}
```

## Argument Reference

The following arguments are supported:

* `description_regex` - (Optional) A regex string to filter results by the instance description.
* `ids` - (Optional, Computed) Matched instance IDs to filter data source result.
* `output_file` - (Optional) File name to persist data source output.
* `tags` - (Optional, Available in v1.67.0+) A map of tags assigned to the dbaudit instance. It must be in the format:

  ```terraform
  data "alicloud_yundun_dbaudit_instance" "instance" {
    tags = {
      tagKey1 = "tagValue1"
    }
  }
  ```

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `descriptions` - A list of instance descriptions.
* `instances` - A list of apis.

---

### `instances`

The instances supports the following attributes:

* `id` - The instance's id.
* `description` - The instance's remark.
* `user_vswitch_id` - The instance's vSwitch ID.
* `private_domain` - The instance's private domain name.
* `public_domain` - (Optional) The instance's public domain name.
* `instance_status` - The instance's status.
* `license_code` - The instance's license code.
* `public_network_access` - The instance's public network access configuration.
* `tags` - (Optional) A map of tags assigned to the dbaudit instance.
