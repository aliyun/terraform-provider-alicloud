---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_images"
sidebar_current: "docs-alicloud-datasource-images"
description: |-
    Provides a list of images available to the user.
---

# alicloud_images

This data source provides available image resources. It contains user's private images, system images provided by Alibaba Cloud,
other public images and the ones available on the image market.

-> **NOTE:** Available since v0.1.0

## Example Usage

```terraform
data "alicloud_images" "example" {
  owners     = "system"
  name_regex = "^centos_6"
}

output "image_id" {
  value = data.alicloud_images.example.images.0.id
}
```

## Argument Reference

~> **NOTE:** At least one of the `name_regex`, `owners` and `image_owner_id` must be set.

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter resulting images by name. At least one of `name_regex`, `owners` and `image_owner_id` must be specified.
* `status` - (Optional, String, Available in 1.95.0+) The status of the image. The following values are available, Separate multiple parameter values by using commas (,). Default value: `Available`. Valid values:
  - `Creating`: The image is being created.
  - `Waiting`: The image is waiting to be processed.
  - `Available`: The image is available.
  - `UnAvailable`: The image is unavailable.
  - `CreateFailed`: The image failed to be created.
  - `Deprecated`: The image is discontinued.
* `image_id` - (Optional, String, Available in 1.145.0+) The ID of the image.
* `image_name` - (Optional, String, Available in 1.145.0+) The name of the image.
* `snapshot_id` - (Optional, String, Available in 1.95.0+) The ID of the snapshot used to create the custom image.
* `resource_group_id` - (Optional, String, Available in 1.95.0+) The ID of the resource group to which the custom image belongs.
* `image_family` - (Optional, String, Available in 1.95.0+) The name of the image family. You can set this parameter to query images of the specified image family. This parameter is empty by default.
* `instance_type` - (Optional, String, Available in 1.95.0+) The instance type for which the image can be used.
* `is_support_io_optimized` - (Optional, Bool, Available in 1.95.0+) Specifies whether the image can be used on I/O optimized instances.
* `is_support_cloud_init` - (Optional, Bool, Available in 1.95.0+) Specifies whether the image supports cloud-init.
* `os_type` - (Optional, String, Available in 1.95.0+) The operating system type of the image. Valid values: `windows` and `linux`.
* `architecture` - (Optional, String, Available in 1.95.0+) The image architecture. Valid values: `i386`, `x86_64`, `arm64`.
* `action_type` - (Optional, String, Available in 1.95.0+) The scenario in which the image will be used. Default value: `CreateEcs`. Valid values: `CreateEcs`.
  - `CreateEcs`: instance creation.

  -> **NOTE:** The ECS API uses `ChangeOS` for system disk or operating system replacement. The current Provider accepts `CreateOS` and rejects `ChangeOS`; neither value is a supported configuration for this scenario. Do not use `action_type` to filter images for system disk or operating system replacement in the current Provider.
* `usage` - (Optional, String, Available in 1.95.0+) Specifies whether to check the validity of the request without actually making the request. Valid values:
  - `instance`: The image is already in use and running on an ECS instance.
  - `none`: The image is not in use.
* `dry_run` - (Optional, Bool, Available in 1.95.0+) Specifies whether the image is running on an ECS instance. Default value: `false`. Valid values:
  - `true`: The validity of the request is checked but resources are not queried. Check items include whether your AccessKey pair is valid, whether RAM users are authorized, and whether the required parameters are specified. If the check fails, the corresponding error message is returned. If the check succeeds, the DryRunOperation error code is returned.
  - `false`: The validity of the request is checked, and a 2XX HTTP status code is returned and resources are queried if the check succeeds.
* `most_recent` - (Optional, type: bool, Bool) If more than one result are returned, select the most recent one. Default Value: `false`.
* `owners` - (Optional, String) Filter results by a specific image owner. Valid items are `system`, `self`, `others`, `marketplace`. Valid values: `system`, `self`, `others`, `marketplace`.
* `tags` - (Optional, Map, Available in 1.95.0+) A mapping of tags to assign to the resource.
* `image_owner_id` - (Optional, String, Available in 1.165.0+) The ID of the Alibaba Cloud account to which the image belongs. This parameter takes effect only when you query shared images or community images.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of image IDs.
* `images` - A list of images.

---

### `images`

The images supports the following attributes:

* `id` - (String) The ID of the image.
* `image_id` - (String) The ID of the image.
* `architecture` - (String) The platform type of the image system: i386 or `x86_64`.
* `creation_time` - (String) The creation time.
* `description` - (String) The description of the image.
* `image_owner_alias` - (String) The alias of the image owner.
* `os_type` - (String) The type of the operating system.
* `os_name` - (String) The display Chinese name of the OS.
* `os_name_en` - (String) The english name of the OS.
* `name` - (String) The name of the image.
* `platform` - (String) The platform of the image.
* `status` - (String) The status of the image. Possible values: `UnAvailable`, `Available`, `Creating` and `CreateFailed`.
* `state` - (String) The state of the image.
* `size` - (Int) The size of the image.
* `disk_device_mappings` - A list of disk device mappings.
* `product_code` - (String) The product code of the image on the image market.
* `is_self_shared` - (String) Whether the image is shared by the current user.
* `is_subscribed` - (Bool) Whether the user has subscribed to the terms of service for the image product corresponding to the ProductCode.
* `is_copied` - (Bool) Whether the image is copied.
* `is_support_io_optimized` - (Bool) Whether the image can be used on I/O optimized instances.
* `image_version` - (String) Version of the image.
* `progress` - (String) Progress of image creation, presented in percentages.
* `usage` - (String) The usage of the image.
* `tags` - (Optional, Map) A map of tags assigned to the image.

---

### `images-disk_device_mappings`

The disk_device_mappings supports the following attributes:

* `device` - (String) The device information of the created disk: such as /dev/xvdb.
* `size` - (String) The size of the created disk.
* `snapshot_id` - (String) The snapshot ID.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `read` - (Defaults to 5 mins) Used when read the images.
