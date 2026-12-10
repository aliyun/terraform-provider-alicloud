---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_image_pipelines"
sidebar_current: "docs-alicloud-datasource-ecs-image-pipelines"
description: |-
  Provides a list of Ecs Image Pipelines to the user.
---

# alicloud_ecs_image_pipelines

This data source provides the Ecs Image Pipelines of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.163.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_image_pipelines" "ids" {
  ids = ["example_value"]
}
output "ecs_image_pipeline_id_1" {
  value = data.alicloud_ecs_image_pipelines.ids.pipelines.0.id
}

data "alicloud_ecs_image_pipelines" "nameRegex" {
  name_regex = "^my-ImagePipeline"
}
output "ecs_image_pipeline_id_2" {
  value = data.alicloud_ecs_image_pipelines.nameRegex.pipelines.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Image Pipeline IDs.
* `name` - (Optional, String) The name of the image template.
* `name_regex` - (Optional, String) A regex string to filter results by Image Pipeline name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group to which the image template belongs.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Image Pipeline ids.
* `names` - (List) A list of Image Pipeline names.
* `pipelines` - A list of Ecs Image Pipelines.

---

### `pipelines`

The pipelines supports the following attributes:

* `base_image` - (String) The source image.
* `base_image_type` - (String) The type of the source image.
* `build_content` - (String) The content of the image template.
* `creation_time` - (String) The time when the image template was created.
* `delete_instance_on_failure` - (Bool) Indicates whether the intermediate instance was released when the image failed to be created.
* `description` - (String) The description of the image template.
* `id` - (String) The ID of the Image Pipeline.
* `image_name` - (String) The name prefix of the created image.
* `image_pipeline_id` - (String) The ID of the image template.
* `instance_type` - (String) The instance type of the intermediate instance.
* `internet_max_bandwidth_out` - (Int) The size of the outbound public bandwidth for the intermediate instance. Unit: `Mbit/s`.
* `name` - (String) The name of the image template.
* `resource_group_id` - (String) The ID of the resource group to which the image template belongs.
* `system_disk_size` - (Int) The system disk size of the intermediate instance. Unit: `GiB`.
* `vswitch_id` - (String) The vswitch id.
* `add_account` - (List) The IDs of Alibaba Cloud accounts to which the image was shared.
* `to_region_id` - (List) The IDs of regions to which to distribute the created image.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
