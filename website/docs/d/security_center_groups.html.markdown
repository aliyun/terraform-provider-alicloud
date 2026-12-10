---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_security_center_groups"
sidebar_current: "docs-alicloud-datasource-security-center-groups"
description: |-
  Provides a list of Security Center Groups to the user.
---

# alicloud_security_center_groups

This data source provides the Security Center Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_security_center_groups" "nameRegex" {
  name_regex = "^my-Group"
}
output "security_center_groups" {
  value = data.alicloud_security_center_groups.nameRegex.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Group names.
* `groups` - A list of Security Center Groups.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) The ID of the Group(same as the `group_id`).
* `group_id` - (String) The ID of Group.
* `group_name` - (String) The name of Group.
* `group_flag` - (Int) GroupFlag, '0' mean default group(created by system), '1' means customer defined group.
