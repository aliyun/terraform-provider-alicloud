---
subcategory: "TAG"
layout: "alicloud"
page_title: "Alicloud: alicloud_tag_policy"
description: |-
  Provides a Alicloud TAG Policy resource.
---

# alicloud_tag_policy

Provides a TAG Policy resource.

For information about TAG Policy and how to use it, see [What is Policy](https://www.alibabacloud.com/help/en/resource-management/latest/create-policy).

-> **NOTE:** Available since v1.203.0.

-> **NOTE:** Configure the provider for `cn-shanghai` and [enable the applicable Tag Policy mode](https://www.alibabacloud.com/help/en/resource-management/tag/user-guide/enable-the-tag-policy-feature) before using this resource.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_tag_policy&exampleId=172f7f49-7f62-77be-d057-24d3850af041d72088e7&activeTab=example&spm=docs.r.tag_policy.0.172f7f497f&intl_lang=EN_US" target="_blank">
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

variable "name" {
  default = "terraform_example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_tag_policy" "example" {
  policy_name    = var.name
  policy_desc    = var.name
  user_type      = "USER"
  policy_content = <<-EOF
  {"tags":{"costcenter":{"tag_value":{"@@assign":["Beijing","Shanghai"]},"tag_key":{"@@assign":"CostCenter"}}}}
    EOF
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_tag_policy&spm=docs.r.tag_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `policy_name` - (Required, String) The name of the tag policy. The name must be 1 to 128 characters in length and can contain letters, digits, and underscores (_).
* `policy_content` - (Required, String) The tag policy as a JSON string. Use `jsonencode` or a JSON heredoc. For its structure and operators, see [Tag policy syntax](https://www.alibabacloud.com/help/en/resource-management/tag/user-guide/syntax-of-a-tag-policy).
* `policy_desc` - (Optional, String) The policy description, up to 512 characters. An empty description is allowed.
* `user_type` - (Optional, Computed, ForceNew, String) The Tag Policy mode. Valid values: `USER` for the current account, and `RD` for a resource directory managed by its management account. Specify the mode explicitly to select the intended scope. Changing the mode replaces the policy.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Policy.

## Timeouts

-> **NOTE:** Available since v1.243.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Policy.
* `delete` - (Defaults to 5 mins) Used when delete the Policy.
* `update` - (Defaults to 5 mins) Used when update the Policy.

## Import

TAG Policy can be imported using the id, e.g.

```shell
$ terraform import alicloud_tag_policy.example <id>
```
