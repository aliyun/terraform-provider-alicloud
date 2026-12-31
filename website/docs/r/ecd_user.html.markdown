---
subcategory: "Elastic Desktop Service (ECD)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecd_user"
description: |-
  Provides a Alicloud Elastic Desktop Service (ECD) User resource.
---

# alicloud_ecd_user

Provides a Elastic Desktop Service (ECD) User resource.

For information about Elastic Desktop Service (ECD) User and how to use it, see [What is User](https://www.alibabacloud.com/help/en/wuying-workspace/developer-reference/api-eds-user-2021-03-08-createusers-desktop).

-> **NOTE:** Available since v1.142.0.

-> **NOTE:** The arguments `password`, `auto_lock_time`, `business_channel`, `is_local_admin`, `logout_session` and `user_password` are write-only: the API never returns them, so the provider cannot detect changes made outside Terraform even when they are configured. In addition, `password`, `user_password` and `is_local_admin` are ForceNew: configuring them for an imported existing user plans a destroy and recreate of that user.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecd_user&exampleId=9d28c162-c6d0-8a2f-cfd5-465713d78c448e0fa22f&activeTab=example&spm=docs.r.ecd_user.0.9d28c162c6&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_ecd_user" "default" {
  end_user_id = "terraform_example123"
  email       = "tf.example@abc.com"
  phone       = "18888888888"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecd_user&spm=docs.r.ecd_user.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_lock_time` - (Optional, String, Available since v2.8.0) The time when the account is automatically locked. When creating the account, use the `yyyy-MM-dd HH:mm:ss` format. The unlock operation only accepts a date, so a configured date-time value is normalized to its date part (`yyyy-MM-dd`) when the account is unlocked. Because the API only accepts this value through the unlock operation, changing this argument when the remote account is `Locked` requires an explicit `status = "Unlocked"` configuration; otherwise the update is rejected before any remote write. An explicitly configured `status = "Locked"` is enforced after the unlock operation. Removing this argument from the configuration is not supported.
* `business_channel` - (Optional, String, Available since v2.8.0) The business channel sent with `CreateUsers`, `DescribeUsers`, `LockUsers`, `UnlockUsers`, `RemoveUsers` and group membership operations. When omitted, the provider omits `BusinessChannel` and the API default `ENTERPRISE` applies. The API does not return this value. Changing or removing this argument issues the operation matching the current remote status; removal restores the server-side default for subsequent operations.
* `email` - (Required, ForceNew, String) The email of the user email.
* `end_user_id` - (Required, ForceNew, String) The Username. The custom setting is composed of lowercase letters, numbers and underscores, and the length is 3~24 characters.
* `group_id_list` - (Optional, Computed, Set of String, Available since v2.8.0) The IDs of the user groups to which the account belongs. At most `100` IDs can be configured. When configured, `group_id_list` is the authoritative set of memberships: the provider adds missing groups and removes any group that is not listed, including groups added outside Terraform or present on an imported user. Setting `group_id_list = []` removes the account from all groups. Removing the argument from the configuration leaves the current membership unchanged.
* `is_local_admin` - (Optional, ForceNew, Bool, Available since v2.8.0) Whether the account is a local administrator. Changing this argument recreates the user.
* `logout_session` - (Optional, Bool, Available since v2.8.0) Whether to log out the current session when locking the account. If this argument is omitted, the provider omits `LogoutSession` from `LockUsers` and preserves the server-side default. An explicitly configured `false` or `true` value is sent with an accepted lock request. Configuring or changing this argument requires an explicit `status = "Locked"` configuration in the same apply; otherwise the operation is rejected before any remote write.
* `org_id` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The ID of the organization to which the account belongs. Changing the configured value recreates the user. Removing this argument from the configuration retains the current remote value; it does not clear the value or force replacement.
* `owner_type` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The activation type of the account. Valid values: `CreateFromManager`, `Normal`. Changing the configured value recreates the user. Removing this argument from the configuration retains the current remote value; it does not clear the value or force replacement.
* `password` - (Optional, ForceNew, Sensitive, String) The password of the user password.
* `password_expire_days` - (Optional, Computed, ForceNew, Int, Available since v2.8.0) The password expiration period in days. Valid values: `30` to `365`. This feature is in invitational preview. Changing the configured value recreates the user. Removing this argument from the configuration retains the current remote value; it does not clear the value or force replacement.
* `phone` - (Optional, ForceNew, String) The phone of the mobile phone number.
* `real_nick_name` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The display name of the user. Changing the configured value recreates the user. Removing this argument from the configuration retains the current remote value; it does not clear the value or force replacement.
* `remark` - (Optional, Computed, ForceNew, String, Available since v2.8.0) The remark of the account. Changing the configured value recreates the user. Removing this argument from the configuration retains the current remote value; it does not clear the value or force replacement.
* `status` - (Optional, Computed, String) The status of the resource. Valid values: `Unlocked`, `Locked`.
* `user_password` - (Optional, ForceNew, Sensitive, String, Available since v2.8.0) The password set for the user in the `Users` list when creating the account. It is different from `password`. The password must contain at least 10 characters and at least three of the following four character classes: uppercase letters, lowercase letters, digits, and non-space special characters. Changing this argument recreates the user.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of User. Its value is same as `end_user_id`.

## Import

ECD User can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecd_user.example <end_user_id>
```
