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

* `description_regex` - (Optional, String) A regex string to filter results by the instance description.
* `ids` - (Optional, Computed, List) Matched instance IDs to filter data source result.
* `output_file` - (Optional, String) File name to persist data source output.
* `tags` - (Optional, Map, Available in v1.67.0+) A map of tags assigned to the dbaudit instance. It must be in the format:

  ```terraform
  data "alicloud_yundun_dbaudit_instance" "instance" {
    tags = {
      tagKey1 = "tagValue1"
    }
  }
  ```

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `descriptions` - (List) A list of instance descriptions.
* `instances` - A list of apis.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The instance's id.
* `description` - (String) The instance's remark.
* `user_vswitch_id` - (String) The instance's vSwitch ID.
* `private_domain` - (String) The instance's private domain name.
* `public_domain` - (Optional, String) The instance's public domain name.
* `instance_status` - (String) The instance's status.
* `license_code` - (String) The instance's license code.
* `public_network_access` - (Bool) The instance's public network access configuration.
* `tags` - (Optional, Map) A map of tags assigned to the dbaudit instance.
