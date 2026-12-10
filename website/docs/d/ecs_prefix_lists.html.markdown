---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_prefix_lists"
sidebar_current: "docs-alicloud-datasource-ecs-prefix-lists"
description: |-
  Provides a list of Ecs Prefix Lists to the user.
---

# alicloud_ecs_prefix_lists

This data source provides the Ecs Prefix Lists of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.152.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_prefix_lists" "example" {
  ids        = ["E2RY53-xxxx"]
  name_regex = "tf-testAcc"
}

output "output_id" {
  value = data.alicloud_ecs_prefix_lists.example.lists.0.id
}
```

## Argument Reference

The following arguments are supported:

* `address_family` - (Optional, String) The address family of the prefix list. Valid values: `IPv4`,`IPv6`. This parameter is empty by default, which indicates that all prefix lists are to be queried.
* `ids` - (Optional, Computed, List)  A list of Prefix List IDs.
* `name_regex` - (Optional, String) A regex string to filter results by `prefix_list_name`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Specifies whether to return detailed information about the prefix list entries. Default: `false`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Prefix List names.
* `lists` - A list of Prefix Lists.

---

### `lists`

The lists supports the following attributes:

* `address_family` - (String) The address family of the prefix list. Valid values:`IPv4`,`IPv6`.
* `association_count` - (Int) The amount of associated resources.
* `create_time` - (String) The time when the prefix list was created.
* `description` - (String) The description of the prefix list.
* `max_entries` - (Int) The maximum number of entries that the prefix list supports.
* `prefix_list_id` - (String) The ID of the prefix list.
* `id` - (String) The ID of the prefix list.
* `prefix_list_name` - (String) The name of the prefix list.
* `entry` - The entries of the prefix list.

---

### `lists-entry`

The entry supports the following attributes:

* `cidr` - (String) The CIDR block of the entry.
* `description` - (String) The description of the entry.
