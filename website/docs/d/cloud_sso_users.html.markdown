---
subcategory: "Cloud SSO"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_sso_users"
description: |-
  Provides a list of Cloud Sso Users to the user.
---

# alicloud_cloud_sso_users

This data source provides the Cloud Sso Users of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.140.0.

-> **NOTE:** Cloud SSO Only Support `cn-shanghai` And `us-west-1` Region

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_sso_users" "ids" {
  directory_id = "example_value"
  ids          = ["example_value-1", "example_value-2"]
}
output "cloud_sso_user_id_1" {
  value = data.alicloud_cloud_sso_users.ids.users.0.id
}

data "alicloud_cloud_sso_users" "nameRegex" {
  directory_id = "example_value"
  name_regex   = "^my-User"
}
output "cloud_sso_user_id_2" {
  value = data.alicloud_cloud_sso_users.nameRegex.users.0.id
}

data "alicloud_cloud_sso_users" "provisionType" {
  directory_id   = "example_value"
  ids            = ["example_value-1"]
  provision_type = "Manual"
}
output "cloud_sso_user_id_3" {
  value = data.alicloud_cloud_sso_users.provisionType.users.0.id
}

data "alicloud_cloud_sso_users" "status" {
  directory_id = "example_value"
  ids          = ["example_value-1"]
  status       = "Enabled"
}
output "cloud_sso_user_id_4" {
  value = data.alicloud_cloud_sso_users.status.users.0.id
}

```

## Argument Reference

The following arguments are supported:

* `directory_id` - (Required, String) The ID of the Directory.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of User IDs.
* `name_regex` - (Optional, String) A regex string to filter results by User name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `provision_type` - (Optional, String) ProvisionType. Valid values: `Manual`, `Synchronized`.
* `status` - (Optional, String) The status of user. Valid values: `Disabled`, `Enabled`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of User names.
* `users` - A list of Cloud Sso Users.

---

### `users`

The users supports the following attributes:

* `create_time` - (String) The create time of the user.
* `description` - (String) The description of user.
* `directory_id` - (String) The ID of the Directory.
* `display_name` - (String) The display name of user.
* `email` - (String) The User's Contact Email Address.
* `external_id` - (List, Available since v2.9.0) The external identity information of the user. It is exported only when the user is provisioned by an external identity provider. See [`external_id`](#users-external_id) below.
* `first_name` - (String) The first name of user.
* `id` - (String) The ID of the User.
* `last_name` - (String) The last name of user.
* `mfa_devices` - (List) The List of MFA Device for User. See [`mfa_devices`](#users-mfa_devices) below.
* `provision_type` - (String) ProvisionType.
* `status` - (String) User status. Valid values: `Enabled` and `Disabled`.
* `update_time` - (String, Available since v2.9.0) The time when the user was last modified.
* `user_id` - (String) The User ID of the group.
* `user_name` - (String) The name of user.

---

### `users-external_id`

The external_id supports the following attributes:

* `external_id` - (String, Available since v2.9.0) The user identifier of the external identity provider.
* `issuer` - (String, Available since v2.9.0) The external identity synchronization channel. Only `SCIM` synchronization is supported.

---

### `users-mfa_devices`

The mfa_devices supports the following attributes:

* `device_id` - (String) The MFA Device ID.
* `device_name` - (String) The MFA Device Name.
* `device_type` - (String) The MFA Device Type.
* `effective_time` - (String) The Effective Time of MFA Device.
