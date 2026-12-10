---
subcategory: "Simple Application Server"
layout: "alicloud"
page_title: "Alicloud: alicloud_simple_application_server_images"
sidebar_current: "docs-alicloud-datasource-simple-application-server-images"
description: |-
  Provides a list of Simple Application Server Images to the user.
---

# alicloud_simple_application_server_images

This data source provides the Simple Application Server Images of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_simple_application_server_images" "instanceImageType" {
  image_type = "system"
}
output "simple_application_server_image_id_1" {
  value = data.alicloud_simple_application_server_images.instanceImageType.images.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Image IDs.
* `image_type` - (Optional, String) The image type. Valid values: `app`, `custom`, `system`.
* `name_regex` - (Optional, String) A regex string to filter results by Image name.
* `platform` - (Optional, String) Available in v1.161.0. The platform of Image supported. Valid values: `Linux`, `Windows`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of  Image names.
* `images` - A list of Simple Application Server Images.

---

### `images`

The images supports the following attributes:

* `description` - (String) The description of the image.
* `id` - (String) The ID of the Instance Image.
* `image_id` - (String) The ID of the image.
* `image_name` - (String) The name of the resource.
* `platform` - (String, Available in v1.161.0) The platform of Plan supported.
* `image_type` - (String) The type of the image. Valid values: `app`, `custom`, `system`.
  - `system`: operating system (OS) image.
  - `app`: application image.
  - `custom`: custom image.
