---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_role"
description: |-
  Provides a Alicloud RAM Role resource.
---

# alicloud_ram_role

Provides a RAM Role resource.

For information about RAM Role and how to use it, see [What is Role](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ram-2015-05-01-createrole).

-> **NOTE:** Available since v1.0.0.

-> **NOTE:** To have Terraform detach policies before deleting this role, set `force = true` and run `terraform apply` while the role is still in the configuration. The delete operation uses the value saved in state.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ram_role&exampleId=5c79f663-631e-b723-f6d9-85e5d8983056326aab52&activeTab=example&spm=docs.r.ram_role.0.5c79f66363&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_ram_role" "default" {
  role_name                   = "terraform-example-${random_integer.default.result}"
  assume_role_policy_document = <<EOF
  {
    "Statement": [
      {
        "Action": "sts:AssumeRole",
        "Effect": "Allow",
        "Principal": {
          "Service": [
            "apigateway.aliyuncs.com",
            "ecs.aliyuncs.com"
          ]
        }
      }
    ],
    "Version": "1"
  }
EOF
  description                 = "this is a role test."
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ram_role&spm=docs.r.ram_role.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `allow_console_login` - (Optional, Computed, Bool, Available since v2.6.0) Specifies whether the RAM role is allowed to log on to the console. When this argument is omitted on creation, the parameter is not sent and the service decides; when it is removed from an existing role, the current value is preserved. Set `false` to disable console logon.
* `assume_role_policy_document` - (Optional, Computed, String, Available since v1.252.0) The trust policy as a JSON string. Use `jsonencode` or a JSON heredoc to specify the accounts, services, or identity providers allowed to assume the role. On creation, this argument is required unless at least one of the deprecated `document`, `ram_users`, or `services` arguments is provided. Conflicts with the deprecated `document`, `version`, `ram_users`, and `services` arguments.
* `description` - (Optional, String) The description of the RAM role. The description must be `1` to `1024` characters in length.
* `max_session_duration` - (Optional, Computed, Int, Available since v1.105.0) The maximum session time of the RAM role. Default value: `3600`. Valid values: `3600` to `43200`.
* `role_name` - (Optional, Computed, ForceNew, String, Available since v1.252.0) The role name, 1 to 64 characters long. Use letters, digits, periods (.), or hyphens (-). Conflicts with the deprecated `name` argument. Changing the name replaces the role.
* `tags` - (Optional, Map, Available since v1.252.0) The list of tags for the role.
* `force` - (Optional, Bool) Set to `true` to detach policies from the role before deletion. Defaults to `false`.
* `name` - (Optional, ForceNew, Deprecated since v1.252.0, String) Field `name` has been deprecated from provider version 1.252.0. New field `role_name` instead.
* `document` - (Optional, Deprecated since v1.252.0, String) Field `document` has been deprecated from provider version 1.252.0. New field `assume_role_policy_document` instead. This parameter conflicts with `assume_role_policy_document`, `version`, `ram_users`, `services`.
* `version` - (Optional, Deprecated since v1.49.0, String) Field `version` has been deprecated from provider version 1.49.0. New field `document` instead. Default Value: `1`. Valid values: `1`. This parameter conflicts with `assume_role_policy_document`, `document`.
* `ram_users` - (Optional, Computed, Set, Deprecated since v1.49.0) Field `ram_users` has been deprecated from provider version 1.49.0. New field `document` instead. This parameter conflicts with `assume_role_policy_document`, `document`.
* `services` - (Optional, Computed, Set, Deprecated since v1.49.0) Field `services` has been deprecated from provider version 1.49.0. New field `document` instead. This parameter conflicts with `assume_role_policy_document`, `document`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `arn` - (String) The Alibaba Cloud Resource Name (ARN) of the RAM role.
* `create_time` - (String, Available since v1.252.0) The time when the RAM role was created.
* `role_id` - (String) The ID of the RAM role.

## Timeouts

-> **NOTE:** Available since v1.159.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Role.
* `delete` - (Defaults to 5 mins) Used when delete the Role.
* `update` - (Defaults to 5 mins) Used when update the Role.

## Import

RAM Role can be imported using the id, e.g.

```shell
$ terraform import alicloud_ram_role.example <id>
```
