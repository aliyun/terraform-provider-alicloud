---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_template"
description: |-
  Provides a Alicloud ROS Template resource.
---

# alicloud_ros_template

Provides a ROS Template resource.

For information about ROS Template and how to use it, see [What is Template](https://www.alibabacloud.com/help/en/doc-detail/141851.htm).

-> **NOTE:** Available since v1.108.0+.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ros_template&exampleId=f43f08c5-570b-91ee-2cd6-2465cfeddbca67cc9b02&activeTab=example&spm=docs.r.ros_template.0.f43f08c557&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_ros_template" "example" {
  template_name = "example_value"
  template_body = <<-EOF
    {
     "ROSTemplateFormatVersion": "2015-09-01"
    }
    EOF
}

```

Rotate old template versions when the version limit is reached

```terraform
data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

resource "alicloud_ros_template" "rotate" {
  template_name      = "tf-example-rotate"
  template_body      = <<-EOF
    {
     "ROSTemplateFormatVersion": "2015-09-01"
    }
    EOF
  resource_group_id  = data.alicloud_resource_manager_resource_groups.default.ids[0]
  validation_options = ["BasicValidation"]
  # deletes the oldest unshared versions so updates keep succeeding when the
  # template already holds 100 versions; the default None fails with
  # RequestLimitExceeded instead
  rotate_strategy = "DeleteOldestNonSharedVersionWhenLimitExceeded"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ros_template&spm=docs.r.ros_template.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of the template. The description can be up to 256 characters in length.
* `resource_group_id` - (Optional, Computed, String, Available since v2.9.0) The ID of the resource group to which the template belongs. Changing this value moves the template through `MoveResourceGroup`. Removing this argument retains the current resource group.
* `rotate_strategy` - (Optional, String, Available since v2.7.0) The rotation strategy of template versions. It takes effect only when the template is updated and the number of template versions reaches the upper limit. Defaults to `None`. Valid values:
  - `None`: reports an error when the number of template versions reaches the upper limit.
  - `DeleteOldestNonSharedVersionWhenLimitExceeded`: rotates and deletes the oldest unshared template versions when the number of template versions reaches the upper limit.

  -> **NOTE:** If all template versions are shared, the rotation fails. The latest version is never rotated and deleted. This parameter is only sent in the UpdateTemplate request when you update the template and is not returned by the API and must be manually configured after import.
* `template_body` - (Optional, String) The structure that contains the template body. The template body must be 1 to 524,288 bytes in length.  If the length of the template body is longer than required, we recommend that you add parameters to the HTTP POST request body to avoid request failures due to excessive length of URLs.  You must specify one of the TemplateBody and TemplateURL parameters, but you cannot specify both of them.
* `template_name` - (Required, String) The name of the template. The name can be up to 255 characters in length and can contain digits, letters, Chinese characters, hyphens (-), and underscores (_). It must start with a letter or Chinese character.
* `template_url` - (Optional, String) The URL of the file that contains the template body. The URL must point to a template hosted on a web server (HTTP or HTTPS) or in an Object Storage Service (OSS) bucket, such as `oss://ros/template/demo` or `oss://ros/template/demo?RegionId=cn-hangzhou`. The URL must be 1 to 1024 bytes in length. If the OSS region is not specified in the URL, the region of the resource is used. You must specify one of the `template_body` and `template_url` parameters, but you cannot specify both of them.
* `validation_options` - (Optional, List, Available since v2.9.0) The validation options used by `CreateTemplate` and `UpdateTemplate`. You can specify at most one value. Valid values: `BasicValidation`, which performs only basic structural validation on the template content. If omitted, strict validation is used. This parameter is request-only and is not returned by `GetTemplate`; you must manually configure it after import.
* `tags` - (Optional, Map) The tags of the template. You can specify at most 20 tags. Each tag key or value can be up to 128 characters in length, cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.

  -> **NOTE:** The tags are assigned in a separate request after the template is created. If the tags are invalid or exceed the limit, the apply fails after the template has been created and the resource is marked as tainted. These limits are not validated during plan.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Template. Value as `template_id`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the resource.

## Import

ROS Template can be imported using the id, e.g.

```shell
$ terraform import alicloud_ros_template.example <template_id>
```
