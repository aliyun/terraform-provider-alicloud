---
subcategory: "Cloud SSO"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_sso_user"
description: |-
  Provides a Alicloud Cloud Sso User resource.
---

# alicloud_cloud_sso_user

Provides a Cloud Sso User resource.

For information about Cloud Sso User and how to use it, see [What is User](https://www.alibabacloud.com/help/en/cloudsso/latest/api-cloudsso-2021-05-15-createuser).

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_sso_user&exampleId=e8dcdbdd-325b-c5c5-a0dd-81d8b377f00e91ae9a39&activeTab=example&spm=docs.r.cloud_sso_user.0.e8dcdbdd32&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_cloud_sso_directories" "default" {
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_cloud_sso_directory" "default" {
  count          = length(data.alicloud_cloud_sso_directories.default.ids) > 0 ? 0 : 1
  directory_name = var.name
}

resource "alicloud_cloud_sso_user" "default" {
  directory_id = local.directory_id
  user_name    = "${var.name}-${random_integer.default.result}"
}

locals {
  directory_id = length(data.alicloud_cloud_sso_directories.default.ids) > 0 ? data.alicloud_cloud_sso_directories.default.ids[0] : concat(alicloud_cloud_sso_directory.default.*.id, [""])[0]
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_sso_user&spm=docs.r.cloud_sso_user.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of the user. The description can be up to 1,024 characters in length.
* `directory_id` - (Required, ForceNew, String) The ID of the directory.
* `display_name` - (Optional, String) The display name of the user. The display name can be up to 256 characters in length.
* `email` - (Optional, String) The email address of the user. The email address must be unique within the directory. The email address can be up to 128 characters in length.
* `first_name` - (Optional, String) The first name of the user. The first name can be up to 64 characters in length.
* `generate_random_password` - (Optional, Bool, Available since v2.8.0) Specifies whether to generate a random password. Defaults to `false`. When set to `true`, the system generates a random password and `password` is not required. When set to `false` or left empty, the new password must be specified by `password`. This parameter conflicts with `password`. This argument is write-only: it is applied through the `ResetUserPassword` operation and is not returned by the API. The generated password is not stored in the Terraform state or logs, so combine it with `require_password_reset_for_next_login = true` or reset the password separately.
* `last_name` - (Optional, String) The last name of the user. The last name can be up to 64 characters in length.
* `mfa_authentication_settings` - (Optional, Computed, String, Available since v1.262.1) Specifies whether to enable MFA for the user. Defaults to `Enabled`. Valid values: `Enabled`, `Disabled`.
* `password` - (Optional, Sensitive, String, Available since v1.262.1) The new password. The password must contain the following types of characters: uppercase letters, lowercase letters, digits, and special characters. The password must be 8 to 32 characters in length. This argument can only set a new password: it is write-only and is not read back from the API, and once set it cannot be removed or cleared because the API cannot unset an existing password. Removing `password` from the configuration without setting `generate_random_password = true` is rejected at plan time for in-place updates (changing the ForceNew `directory_id` or `user_name` replaces the user and creates a new user without the old password). To change the password, specify a new value or set `generate_random_password = true`.
* `require_password_reset_for_next_login` - (Optional, Bool, Available since v2.8.0) Specifies whether the user must reset the password at the next logon. Defaults to `false`. When set to `true`, the user must change the password at the next logon. This argument is write-only and is not read back from the API. Changing it requires a new `password` or `generate_random_password = true`, because the flag is only applied together with a password reset. While the argument is set to `true`, it is also sent whenever the password is reset.
* `status` - (Optional, Computed, String) The status of the user. Defaults to `Enabled`. Valid values: `Enabled`, `Disabled`.
* `tags` - (Optional, Map, Available since v1.262.1) The tag of the resource.
* `user_name` - (Required, ForceNew, String) The username of the user. The username can contain digits, letters, and the following special characters: @_-. The username can be up to 64 characters in length.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<directory_id>:<user_id>`.
* `create_time` - (String, Available since v1.262.1) The time when the user was created.
* `external_id` - (List, Available since v2.9.0) The external identity information of the user. It is exported only when the user is provisioned by an external identity provider. See [`external_id`](#external_id) below.
* `mfa_devices` - (List, Available since v2.9.0) The list of MFA devices of the user. See [`mfa_devices`](#mfa_devices) below.
* `provision_type` - (String, Available since v2.9.0) The type of the user. Valid values: `Manual`, `Synchronized`.
* `update_time` - (String, Available since v2.9.0) The time when the user was last modified.
* `user_id` - (String) The ID of the user.

---

### `external_id`

The external_id supports the following attributes:

* `external_id` - (String, Available since v2.9.0) The user identifier of the external identity provider.
* `issuer` - (String, Available since v2.9.0) The external identity synchronization channel. Only `SCIM` synchronization is supported.

---

### `mfa_devices`

The mfa_devices supports the following attributes:

* `device_id` - (String, Available since v2.9.0) The ID of the MFA device.
* `device_name` - (String, Available since v2.9.0) The name of the MFA device.
* `device_type` - (String, Available since v2.9.0) The type of the MFA device. Valid values: `TOTP`, `CrossPlatformPasskey`, `PlatformPasskey`.
* `effective_time` - (String, Available since v2.9.0) The time when the MFA device took effect.

## Timeouts

-> **NOTE:** Available since v1.262.1.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the User.
* `delete` - (Defaults to 5 mins) Used when delete the User.
* `update` - (Defaults to 5 mins) Used when update the User.

## Import

Cloud Sso User can be imported using the id, which consists of directory_id and user_id, e.g.

```shell
$ terraform import alicloud_cloud_sso_user.example <directory_id>:<user_id>
```
