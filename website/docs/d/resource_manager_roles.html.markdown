---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_roles"
sidebar_current: "docs-alicloud-datasource-resource-manager-roles"
description: |-
    Provides a list of Resource Manager Roles to the user.
---

# alicloud_resource_manager_roles

This data source provides the Resource Manager Roles of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.86.0.

## Example Usage

```terraform
data "alicloud_resource_manager_roles" "example" {
  name_regex = "tftest"
}

output "first_role_id" {
  value = "${data.alicloud_resource_manager_roles.example.roles.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Resource Manager Role IDs.
* `name_regex` - (Optional, String) A regex string to filter results by role name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` -(Optional, Bool, Available in v1.114.0+) Default to `false`. Set it to true can output more details.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of role IDs.
* `names` - (List) A list of role names.
* `roles` - A list of roles.

---

### `roles`

The roles supports the following attributes:

* `id` - (String) The ID of the role.
* `role_id`- (String) The ID of the role.
* `role_name`- (String) The name of the role.
* `arn`- (String) The Alibaba Cloud Resource Name (ARN) of the RAM role.
* `update_date`- (String) The time when the RAM role was updated.
* `description`- (String) The description of the RAM role.
* `max_session_duration`- (Int) The maximum session duration of the RAM role.
* `assume_role_policy_document`- (String, Available in v1.114.0+) The assume role policy document.
