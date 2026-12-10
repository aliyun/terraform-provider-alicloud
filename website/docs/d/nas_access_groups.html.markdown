---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_access_groups"
sidebar_current: "docs-alicloud-datasource-nas-access-groups"
description: |-
  Provides a list of Access Groups owned by an Alibaba Cloud account.
---

# alicloud_nas_access_groups

This data source provides user-available access groups. Use when you can create mount points

-> **NOTE:** Available since v1.35.0+

## Example Usage

```terraform
data "alicloud_nas_access_groups" "example" {
  name_regex        = "^foo"
  access_group_type = "Classic"
  description       = "tf-testAccAccessGroupsdatasource"
}

output "alicloud_nas_access_groups_id" {
  value = data.alicloud_nas_access_groups.example.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter AccessGroups by name.
* `type` - (Optional, ForceNew, Deprecated in v1.95.0+, String) Field `type` has been deprecated from version 1.95.0. Use `access_group_type` instead.
* `access_group_type` - (Optional, String, Available in 1.95.0+) Filter results by a specific AccessGroupType.
* `description` - (Optional, String) Filter results by a specific Description.
* `access_group_name` - (Optional, String, Available in 1.95.0+) The name of access group.
* `file_system_type` - (Optional, String, Available in 1.95.0+) The type of file system. Valid values: `standard`, `extreme` and `cpfs`. Default to `standard`.
* `useutc_date_time` - (Optional, Bool, Available in 1.95.0+) Specifies whether the time to return is in UTC. Valid values: `true` and `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of AccessGroup IDs, the value is set to `names`. After version 1.95.0 the item value as `<access_group_id>:<file_system_type>`.
* `names` - (List) A list of AccessGroup names.
* `groups` - A list of AccessGroups.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) This ID of this AccessGroup. It is formatted as `<access_group_id>:<file_system_type>`. Before version 1.95.0, the value is `access_group_name`.
* `rule_count` - (Int) RuleCount of the AccessGroup.
* `type` - (String) AccessGroupType of the AccessGroup. It is the same as `access_group_type` since version 1.95.0.
* `mount_target_count` - (Int) MountTargetCount block of the AccessGroup
* `description` - (String) Description of the AccessGroup.
* `access_group_name` - (String, Available in 1.95.0+) The name of the AccessGroup.
* `access_group_type` - (String, Available in 1.95.0+) The type of the AccessGroup.
