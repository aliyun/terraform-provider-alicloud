---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_custom_roles"
sidebar_current: "docs-alicloud-datasource-realtime-compute-custom-roles"
description: |-
  Provides a list of custom roles of a Realtime Compute namespace.
---

# alicloud_realtime_compute_custom_roles

The `alicloud_realtime_compute_custom_roles` data source provides a collection of custom roles of one Realtime Compute namespace. You can narrow the result by a regular expression on the provider side.

For information about the API and its fields, see [ListCustomRoles](https://next.api.alibabacloud.com/document/ververica/2022-07-18/ListCustomRoles).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** `ListCustomRoles` returns the roles of one namespace without policy details and without pagination. Use `alicloud_realtime_compute_custom_role` when the effective policies of a role are needed.

-> **NOTE:** The collection may also contain roles predefined by Realtime Compute. Check `pre_defined` in the result to tell them apart from your custom roles.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "vvp_workspace_id" {
  description = "Workspace ID of the Realtime Compute workspace that owns the namespace; for a workspace created by alicloud_realtime_compute_vvp_instance this is its resource_id attribute"
}

variable "vvp_namespace" {
  description = "Name of the project namespace whose custom roles are listed"
}

data "alicloud_realtime_compute_custom_roles" "default" {
  workspace = var.vvp_workspace_id
  namespace = var.vvp_namespace
}

output "custom_role_names" {
  value = data.alicloud_realtime_compute_custom_roles.default.names
}
```

Filter the collection by a role-name prefix, for example `^terraform-`. The filter is applied on the provider side and is a naming convention, not a query for Terraform management ownership:

```terraform
data "alicloud_realtime_compute_custom_roles" "managed" {
  workspace  = var.vvp_workspace_id
  namespace  = var.vvp_namespace
  name_regex = "^terraform-"
}
```

## Argument Reference

The following arguments are supported:
* `workspace` - (Required, String) The ID of the Realtime Compute workspace that owns the namespace, sent as the `workspace` request header. For a workspace created by `alicloud_realtime_compute_vvp_instance`, use its `resource_id` attribute, not its `id`. Leading or trailing whitespace is rejected and is not silently trimmed.
* `namespace` - (Required, String) The name of the project namespace whose custom roles are listed.
* `name_regex` - (Optional, String) A regex string to filter results by role name. The filter is applied on the provider side because the API accepts no filter parameters. An invalid regular expression fails at plan time.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `id` - (String) The ID of the data source, derived from `workspace`, `namespace` and the filters so that it stays stable across refreshes.
* `names` - (List) A list of role names that match the configured filters.
* `roles` - (List) A list of custom roles that match the configured filters. See [`roles`](#roles) below.

---

### `roles`

The `roles` element supports the following:
* `role_id` - (String) The ID of the custom role.
* `role_name` - (String) The name of the custom role.
* `pre_defined` - (Bool) Whether the role is predefined by Realtime Compute.
* `description` - (String) The description of the custom role. It is the empty string when the role has no description.
* `created_at` - (Int) The creation time of the custom role, as a Unix timestamp in seconds.
* `modified_at` - (Int) The last modification time of the custom role, as a Unix timestamp in seconds.
