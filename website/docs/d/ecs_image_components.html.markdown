---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_image_components"
sidebar_current: "docs-alicloud-datasource-ecs-image-components"
description: |-
  Provides a list of Ecs Image Components to the user.
---

# alicloud_ecs_image_components

This data source provides the Ecs Image Components of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.159.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_image_components" "ids" {
  ids = ["example_id"]
}
output "ecs_image_component_id_1" {
  value = data.alicloud_ecs_image_components.ids.components.0.id
}

data "alicloud_ecs_image_components" "nameRegex" {
  name_regex = "^my-ImageComponent"
}
output "ecs_image_component_id_2" {
  value = data.alicloud_ecs_image_components.nameRegex.components.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Image Component IDs.
* `image_component_name` - (Optional, String) The name of the component.
* `name_regex` - (Optional, String) A regex string to filter results by Image Component name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `owner` - (Optional, String) Mirror component type. Valid values: `SELF` or `ALIYUN`. Possible values:
  - SELF: The custom image component you created.
  - ALIYUN: System components provided by Alibaba Cloud.
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Image Component names.
* `components` - A list of Ecs Image Components.

---

### `components`

The components supports the following attributes:

* `component_type` - (String) The type of the image component.
* `content` - (String) The content of the image component.
* `create_time` - (String) The time when the image component was created.
* `description` - (String) The description of the image component.
* `id` - (String) The ID of the Image Component.
* `image_component_id` - (String) The ID of the image component.
* `image_component_name` - (String) The name of the image component.
* `owner` - (String) The type of the image component.
* `resource_group_id` - (String) The ID of the resource group.
* `system_type` - (String) The operating system type supported by the image component.
* `tags` - (Map) List of label key-value pairs.
