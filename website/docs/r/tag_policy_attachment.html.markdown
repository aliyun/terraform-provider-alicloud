---
subcategory: "TAG"
layout: "alicloud"
page_title: "Alicloud: alicloud_tag_policy_attachment"
sidebar_current: "docs-alicloud-resource-tag-policy-attachment"
description: |-
  Provides a Alicloud Tag Policy Attachment resource.
---

# alicloud_tag_policy_attachment

Attaches a tag policy to an account or a resource directory object. Destroying this resource detaches the policy; it does not delete the policy or the target object.
For information about Tag Policy Attachment and how to use it,
see [What is Policy Attachment](https://www.alibabacloud.com/help/en/resource-management/latest/attach-policy).

-> **NOTE:** Available since v1.204.0.

-> **NOTE:** Configure the provider for `cn-shanghai` and [enable the applicable Tag Policy mode](https://www.alibabacloud.com/help/en/resource-management/tag/user-guide/enable-the-tag-policy-feature) before using this resource.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_tag_policy_attachment&exampleId=11c764cf-ddd6-30ae-3c67-f4dacc8f4e0ddd8db27f&activeTab=example&spm=docs.r.tag_policy_attachment.0.11c764cfdd&intl_lang=EN_US" target="_blank">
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
  default = "tf_example"
}
provider "alicloud" {
  region = "cn-shanghai"
}
data "alicloud_account" "default" {}
resource "alicloud_tag_policy" "example" {
  policy_name    = var.name
  policy_desc    = var.name
  user_type      = "USER"
  policy_content = <<-EOF
  {"tags":{"costcenter":{"tag_value":{"@@assign":["Beijing","Shanghai"]},"tag_key":{"@@assign":"CostCenter"}}}}
    EOF
}

resource "alicloud_tag_policy_attachment" "example" {
  policy_id   = alicloud_tag_policy.example.id
  target_id   = data.alicloud_account.default.id
  target_type = "USER"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_tag_policy_attachment&spm=docs.r.tag_policy_attachment.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `policy_id` - (Required, ForceNew, String) The tag policy ID, for example `alicloud_tag_policy.example.id`.
* `target_id` - (Required, ForceNew, String) The target ID. For `USER`, use the current Alibaba Cloud account ID, for example `data.alicloud_account.default.id`. For `ROOT` or `FOLDER`, use the corresponding resource directory folder ID. For `ACCOUNT`, use the member account ID. This argument is required by the provider in every mode.
* `target_type` - (Required, ForceNew, String) The target type. Valid values: `USER` for the current account in single-account mode; `ROOT` for the root folder, `FOLDER` for a non-root folder, and `ACCOUNT` for a member account in resource directory mode. Match this value to the mode of the tag policy.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Policy Attachment. It formats as `<policy_id>`:`<target_id>`:`<target_type>`.

## Import

Tag Policy Attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_tag_policy_attachment.example <policy_id>:<target_id>:<target_type>
```
