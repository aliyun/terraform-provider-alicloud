---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_password_policy"
description: |-
  Provides a Alicloud RAM Password Policy resource.
---

# alicloud_ram_password_policy

Provides a RAM Password Policy resource.

Password strength information.

For information about RAM Password Policy and how to use it, see [What is Password Policy](https://next.api.alibabacloud.com/document/Ram/2015-05-01/SetPasswordPolicy).

-> **NOTE:** Available since v1.247.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ram_password_policy&exampleId=6d42d04a-2407-784e-3a2c-5a080b15ac65c6902e96&activeTab=example&spm=docs.r.ram_password_policy.0.6d42d04a24&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_ram_password_policy" "default" {
  minimum_password_length              = "8"
  require_lowercase_characters         = false
  require_numbers                      = false
  max_password_age                     = "0"
  password_reuse_prevention            = "1"
  max_login_attemps                    = "1"
  hard_expiry                          = false
  require_uppercase_characters         = false
  require_symbols                      = false
  password_not_contain_user_name       = false
  minimum_password_different_character = "1"
}
```

### Deleting `alicloud_ram_password_policy` or removing it from your configuration

Terraform cannot destroy resource `alicloud_ram_password_policy`. Terraform will remove this resource from the state file, however resources may remain.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ram_password_policy&spm=docs.r.ram_password_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `hard_expiry` - (Optional, Bool) Whether to restrict logon after the password expires. Defaults to `false`. Valid values:
  - `true`: After the password expires, you cannot log in to the console. You must reset the password of the RAM user through the main account or a RAM user with administrator permissions to log on normally.
  - `false`: After the password expires, the RAM user can change the password and log on normally.
* `max_login_attemps` - (Optional, Int) Password retry constraint. After entering the wrong password continuously for the set number of times, the account will be locked for one hour.
Value range: 0~32.
Defaults to `0`, which means that the password retry constraint is not enabled.
* `max_password_age` - (Optional, Int) Password validity period.
Value range: 0~1095. Unit: days.
Defaults to `0`, which means never expires.
* `minimum_password_different_character` - (Optional, Int) The minimum number of unique characters in the password.
Valid values: `0` to `8`.
The default value is 0, which indicates that no limits are imposed on the number of unique characters in a password.
* `minimum_password_length` - (Optional, Computed, Int) The minimum number of characters in the password.
Defaults to `8`. Valid values: `8` to `32`.
* `password_not_contain_user_name` - (Optional, Bool) Whether the user name is not allowed in the password. Defaults to `false`. Valid values:
  - `true`: The password cannot contain the user name.
  - `false`: The user name can be included in the password.
* `password_reuse_prevention` - (Optional, Int) Historical password check policy.
Do not use the previous N Passwords. The value range of N is 0 to 24.
Defaults to `0`, indicating that the historical password check policy is not enabled.
* `require_lowercase_characters` - (Optional, Bool) Specifies whether the password must contain lowercase letters. Defaults to `false`. Valid values:
  - `true`
  - `false`
* `require_numbers` - (Optional, Bool) Specifies whether the password must contain digits. Defaults to `false`. Valid values:
  - `true`
  - `false`
* `require_symbols` - (Optional, Bool) Specifies whether the password must contain special characters. Defaults to `false`. Valid values:
  - `true`
  - `false`
* `require_uppercase_characters` - (Optional, Bool) Specifies whether the password must contain uppercase letters. Defaults to `false`. Valid values:
  - `true`
  - `false`

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. This field is set to your Alibaba Cloud Account ID.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Password Policy.
* `delete` - (Defaults to 5 mins) Used when delete the Password Policy.
* `update` - (Defaults to 5 mins) Used when update the Password Policy.

## Import

RAM Password Policy can be imported using the id, e.g.

```shell
$ terraform import alicloud_ram_password_policy.example <id>.
```
