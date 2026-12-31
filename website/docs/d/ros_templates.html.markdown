---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_templates"
description: |-
  Provides a list of Ros Templates to the user.
---

# alicloud_ros_templates

This data source provides the Ros Templates of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.108.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_ros_template" "example" {
  template_name = "tf-example-ros-templates"
  template_body = <<-EOF
    {
      "ROSTemplateFormatVersion": "2015-09-01"
    }
    EOF
}

data "alicloud_ros_templates" "example" {
  ids = [alicloud_ros_template.example.id]
}

output "first_ros_template_id" {
  value = try(data.alicloud_ros_templates.example.templates[0].id, null)
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Template IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Template name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `share_type` - (Optional, String) Share Type. Valid values: `Private`, `Shared`
* `template_name` - (Optional, String) The name of the template.  The name can be up to 255 characters in length and can contain digits, letters, Chinese characters, hyphens (-), and underscores (_). It must start with a letter or Chinese character.
* `tags` - (Optional, Map) Query the resource bound to the tag. The format of the incoming value is `json` string, including `TagKey` and `TagValue`. `TagKey` cannot be null, and `TagValue` can be empty. Format example `{"key1":"value1"}`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Template names.
* `templates` - A list of Ros Templates.

---

### `templates`

The templates supports the following attributes:

* `change_set_id` - (String) The ID of the change set.
* `description` - (String) The description of the template. The description can be up to 256 characters in length.
* `id` - (String) The ID of the Template.
* `share_type` - (String) Share Type.
* `stack_group_name` - (String) The name of the stack group. The name must be unique in a region.  The name can be up to 255 characters in length and can contain digits, letters, hyphens (-), and underscores (_). It must start with a digit or letter.
* `stack_id` - (String) The ID of the stack.
* `tags` - (Map) Tags.
* `template_body` - (String) The structure that contains the template body. The template body must be 1 to 524,288 bytes in length.  If the length of the template body is longer than required, we recommend that you add parameters to the HTTP POST request body to avoid request failures due to excessive length of URLs.  You must specify one of the TemplateBody and TemplateURL parameters, but you cannot specify both of them.
* `template_id` - (String) The ID of the template.
* `template_name` - (String) The name of the template.  The name can be up to 255 characters in length and can contain digits, letters, Chinese characters, hyphens (-), and underscores (_). It must start with a letter or Chinese character.
* `template_version` - (String) Template Version.
