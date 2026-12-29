---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_image"
description: |-
  Provides a Alicloud PAI Workspace Image resource.
---

# alicloud_pai_workspace_image

Provides a PAI Workspace Image resource. It registers an image record in a PAI workspace; the image content itself stays in the Container Registry repository referenced by `image_uri`.

This resource supports full lifecycle management only for user-created (custom) images.

For information about PAI Workspace Image and how to use it, see [What is Image](https://next.api.alibabacloud.com/document/AIWorkSpace/2021-02-04/AddImage).

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_pai_workspace_workspace" "default" {
  # PAI keeps a deleted workspace name reserved in the recycle bin for 14 days,
  # so the example generates a unique valid name (3-23 letters/underscores/numbers).
  workspace_name = "pai${substr(uuid(), 0, 8)}"
  description    = "workspace for the image resource"
  env_types      = ["prod"]

  lifecycle {
    ignore_changes = [workspace_name]
  }
}

resource "alicloud_pai_workspace_image" "default" {
  workspace_id  = alicloud_pai_workspace_workspace.default.id
  image_name    = "terraform-example"
  image_uri     = "registry.cn-hangzhou.aliyuncs.com/example/nlp:gpu"
  accessibility = "PRIVATE"
  source_type   = "Import"

  labels = [
    {
      key   = "system.framework"
      value = "PyTorch"
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, ForceNew, String) The ID of the PAI workspace that owns the image. Changing it replaces the resource.
* `image_name` - (Required, ForceNew, String) The image name. It must start with a lowercase letter, contain only lowercase letters, digits and hyphens, be 1 to 50 characters long, and be unique in the workspace. Changing it replaces the resource.
* `image_uri` - (Required, ForceNew, String) The image address including the tag, such as `registry.cn-hangzhou.aliyuncs.com/example/nlp:gpu`. Changing it replaces the resource.
* `accessibility` - (Required, String) The visibility of the image. Valid values:
  - `PUBLIC`: All members of the workspace can operate the image.
  - `PRIVATE`: Only the creator can operate the image.

  A `PRIVATE` image is published as `PUBLIC` in place through `PublishImage`. The API cannot downgrade a `PUBLIC` image to `PRIVATE`, so changing `PUBLIC` to `PRIVATE` replaces the resource.
* `labels` - (Optional, Computed, Set) The image labels. Each `key` must be unique within this set. See [`labels`](#labels) below. Omitting this argument keeps the labels currently reported by the API; set it to an empty set to remove every label.
* `source_type` - (Optional, Computed, ForceNew, String) The image source type. Valid values: `Import` and `Build`. It is configured at creation and returned by the API; omitting it at creation leaves the value to the service, and removing it from the configuration after creation keeps the current value. Changing the value replaces the resource.
* `source_id` - (Optional, Computed, ForceNew, String) The ID of the image source. When `source_type` is `Build`, it is the image build ID. When configured, it must not be an empty string. It is configured at creation and returned by the API; omitting it at creation leaves the value to the service, and removing it from the configuration after creation keeps the current value. Changing the value replaces the resource.

---

### `labels`

The labels supports the following:

* `key` - (Required, String) The label key. Valid values:
  - `system.chipType`
  - `system.dsw.cudaVersion`
  - `system.dsw.fromImageId`
  - `system.dsw.fromInstanceId`
  - `system.dsw.id`
  - `system.dsw.os`
  - `system.dsw.osVersion`
  - `system.dsw.resourceType`
  - `system.dsw.rootImageId`
  - `system.dsw.stage`
  - `system.dsw.tag`
  - `system.dsw.type`
  - `system.framework`
  - `system.origin`
  - `system.pythonVersion`
  - `system.source`
  - `system.supported.dlc`
  - `system.supported.dsw`
* `value` - (Required, String) The label value.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the image. It equals the `ImageId` returned by `AddImage`.
* `user_id` - (Computed, String) The ID of the image creator.
* `region_id` - (Computed, String) The region ID of the image.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the image.
* `read` - (Defaults to 5 mins) Used when refreshing or importing the image.
* `update` - (Defaults to 5 mins) Used when updating the image.
* `delete` - (Defaults to 5 mins) Used when deleting the image.

## Import

Import only user-created (custom) images. Official images are not supported for full lifecycle management: `RemoveImage` rejects them with `201200013`, and `AddImageLabels` rejects them with `201200010`. Importing an official image can therefore leave refresh working while destroy or label updates fail.

PAI Workspace Image can be imported using the id, e.g.

```shell
$ terraform import alicloud_pai_workspace_image.example <image_id>
```
