---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_policy"
description: |-
  Provides a Alicloud RAM Policy resource.
---

# alicloud_ram_policy

Provides a RAM Policy resource.

For information about RAM Policy and how to use it, see [What is Policy](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ram-2015-05-01-createpolicy).

-> **NOTE:** Available since v1.0.0.

-> **NOTE:** To have Terraform detach this policy from RAM users, groups, and roles and delete its non-default versions before deletion, set `force = true` and run `terraform apply` while the policy is still in the configuration. The delete operation uses the value saved in state.

-> **NOTE:** Each strategy can have a maximum of five versions. When the number of versions reaches five, the oldest version is not automatically deleted by default. You need to explicitly set `rotate_strategy = DeleteOldestNonDefaultVersionWhenLimitExceeded` to automatically delete the oldest version.

-> **NOTE:** If the policy has multiple versions, all non-default versions will be deleted first when deleting policy.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ram_policy&exampleId=8efe2170-27c1-b4fc-82d2-b2fff764cc1d424c720a&activeTab=example&spm=docs.r.ram_policy.0.8efe217027&intl_lang=EN_US" target="_blank">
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

# Create a new RAM Policy.
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_ram_policy" "policy" {
  policy_name     = "tf-example-${random_integer.default.result}"
  policy_document = <<-EOF
  {
    "Statement": [
      {
        "Action": [
          "oss:ListObjects",
          "oss:GetObject"
        ],
        "Effect": "Allow",
        "Resource": [
          "acs:oss:*:*:mybucket",
          "acs:oss:*:*:mybucket/*"
        ]
      }
    ],
      "Version": "1"
  }
  EOF
  description     = "this is a policy test"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ram_policy&spm=docs.r.ram_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of the policy. It can be 1 to 1024 characters in length.
* `policy_document` - (Optional, Computed, String, Available since v1.114.0) The policy as a JSON string, up to 6144 bytes. Use `jsonencode` or a JSON heredoc. Supply this argument unless using the deprecated `document` or `statement` form; it conflicts with `document`, `version`, and `statement`.
* `policy_name` - (Optional, ForceNew, Computed, String) The policy name. It can be 1 to 128 characters in length and can contain English letters, digits, and dashes (-).
* `rotate_strategy` - (Optional, String, Available since v1.114.0) The automatic rotation mechanism of policy versions can delete historical policy versions. The default value is None. Valid values:
  - `None`: Turn off the rotation mechanism.
  - `DeleteOldestNonDefaultVersionWhenLimitExceeded`: When the number of permission policy versions exceeds the limit, the oldest and inactive version is deleted.
* `tags` - (Optional, Map, Available since v1.246.0) The list of tags on the policy.
* `force` - (Optional, Bool) Set to `true` to detach the policy from users, groups, and roles and delete its non-default versions before deletion. Defaults to `false`.
* `name` - (Optional, ForceNew, Deprecated since v1.114.0, String) Field `name` has been deprecated from provider version 1.114.0. New field `policy_name` instead.
* `document` - (Optional, Deprecated since v1.114.0, String) Field `document` has been deprecated from provider version 1.114.0. New field `policy_document` instead. This parameter conflicts with `policy_document`, `version`, `statement`.
* `version` - (Optional, Deprecated since v1.49.0, String) Field `version` has been deprecated from provider version 1.49.0. New field `document` instead. Default Value: `1`. Valid values: `1`. This parameter conflicts with `document`.
* `statement` - (Optional, Computed, Set, Deprecated since v1.49.0) Field `statement` has been deprecated from provider version 1.49.0. New field `document` instead. See [`statement`](#statement) below. This parameter conflicts with `document`.

---

### `statement`

The statement support the following:

* `resource` - (Required, Type: list, List) List of specific objects which will be authorized. The format of each item in this list is `acs:${service}:${region}:${account_id}:${relative_id}`, such as `acs:ecs:*:*:instance/inst-002` and `acs:oss:*:1234567890000:mybucket`. The `${service}` can be `ecs`, `oss`, `ots` and so on, the `${region}` is the region info which can use `*` replace when it is not supplied, the `${account_id}` refers to someone's Alicloud account id or you can use `*` to replace, the `${relative_id}` is the resource description section which related to the `${service}`.
* `action` - (Required, Type: list, List) List of operations for the `resource`. The format of each item in this list is `${service}:${action_name}`, such as `oss:ListBuckets` and `ecs:Describe*`. The `${service}` can be `ecs`, `oss`, `ots` and so on, the `${action_name}` refers to the name of an api interface which related to the `${service}`.
* `effect` - (Required, String) This parameter indicates whether or not the `action` is allowed. Valid values are `Allow` and `Deny`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `attachment_count` - (Int) Number of attachments of the policy.
* `create_time` - (String, Available since v1.246.0) The create time of the policy.
* `type` - (String) The type of the policy.
* `version_id` - (String) The ID of the default policy version.
* `default_version` - (String) The default version ID of the policy.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Policy.
* `delete` - (Defaults to 26 mins) Used when delete the Policy.
* `update` - (Defaults to 5 mins) Used when update the Policy.

## Import

RAM Policy can be imported using the id, e.g.

```shell
$ terraform import alicloud_ram_policy.example <id>
```
