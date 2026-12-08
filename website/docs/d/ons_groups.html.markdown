---
subcategory: "RocketMQ (Ons)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ons_groups"
sidebar_current: "docs-alicloud-datasource-ons-groups"
description: |-
    Provides a list of ons groups available to the user.
---

# alicloud_ons_groups

This data source provides a list of ONS Groups in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.53.0.

## Example Usage

```terraform
variable "name" {
  default = "onsInstanceName"
}

variable "group_name" {
  default = "GID-onsGroupDatasourceName"
}

resource "alicloud_ons_instance" "default" {
  instance_name = var.name
  remark        = "default_ons_instance_remark"
}

resource "alicloud_ons_group" "default" {
  group_name  = var.group_name
  instance_id = alicloud_ons_instance.default.id
  remark      = "dafault_ons_group_remark"
}

data "alicloud_ons_groups" "groups_ds" {
  instance_id = alicloud_ons_group.default.instance_id
  name_regex  = var.group_id
  output_file = "groups.txt"
}

output "first_group_name" {
  value = data.alicloud_ons_groups.groups_ds.groups.0.group_name
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) ID of the ONS Instance that owns the groups.
* `ids` - (Optional, Computed, List) A list of group IDs to filter results.
* `group_id_regex` - (Optional, String) A regex string to filter results by the group name.
* `name_regex` - (Optional, String, Available in v1.98.0+) A regex string to filter results by the group name.
* `group_type` - (Optional, String, Available in v1.98.0+) Specify the protocol applicable to the created Group ID. Valid values: `tcp`, `http`. Default to `tcp`.
* `tags` - (Optional, Map, Available in v1.98.0+) A map of tags assigned to the Ons instance.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of group names.
* `names` - (List) A list of group names.
* `groups` - A list of groups.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) The name of the group.
* `group_name` - (String) The name of the group.
* `group_type` - (String) Specify the protocol applicable to the created Group ID.
* `owner` - (String) The ID of the group owner, which is the Alibaba Cloud UID.
* `independent_naming` - (Bool) Indicates whether namespaces are available. Read [Fields in SubscribeInfoDo](https://www.alibabacloud.com/help/doc-detail/29619.html) for further details.
* `instance_id` - (String) ID of the ONS Instance that owns the group.
* `remark` - (String) Remark of the group.
* `tags` - (Map) A map of tags assigned to the Ons group.
