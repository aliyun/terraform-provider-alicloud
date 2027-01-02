---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_image_pipeline"
description: |-
  Provides a Alicloud ECS Image Pipeline resource.
---

# alicloud_ecs_image_pipeline

Provides a ECS Image Pipeline resource.

For information about ECS Image Pipeline and how to use it, see [What is Image Pipeline](https://www.alibabacloud.com/help/en/doc-detail/200427.html).

-> **NOTE:** Available since v1.163.0+.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_image_pipeline&exampleId=0a8d95e4-07a9-e56f-43f9-c3992f0d2e1744f83f55&activeTab=example&spm=docs.r.ecs_image_pipeline.0.0a8d95e407&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_resource_manager_resource_groups" "default" {
  name_regex = "default"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}
data "alicloud_images" "default" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64*"
  most_recent = true
  owners      = "system"
}
data "alicloud_account" "default" {
}
resource "alicloud_vpc" "default" {
  vpc_name   = "terraform-example"
  cidr_block = "172.17.3.0/24"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = "terraform-example"
  cidr_block   = "172.17.3.0/24"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_zones.default.zones.0.id
}
resource "alicloud_ecs_image_pipeline" "default" {
  add_account                = [data.alicloud_account.default.id]
  base_image                 = data.alicloud_images.default.ids.0
  base_image_type            = "IMAGE"
  build_content              = "RUN yum update -y"
  delete_instance_on_failure = false
  name                       = "terraform-example"
  description                = "terraform-example"
  resource_group_id          = data.alicloud_resource_manager_resource_groups.default.groups.0.id
  internet_max_bandwidth_out = 20
  system_disk_size           = 40
  vswitch_id                 = alicloud_vswitch.default.id
  tags = {
    Created = "TF"
    For     = "Acceptance-test"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_image_pipeline&spm=docs.r.ecs_image_pipeline.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `add_account` - (Optional, ForceNew, Set) The ID of Alibaba Cloud account to which to share the created image.
* `advanced_options` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The advanced settings of the image pipeline. See [`advanced_options`](#advanced_options) below.
* `base_image` - (Optional, ForceNew, String) The source image. When you set `base_image_type` to `IMAGE`, set `base_image` to the ID of a custom image. When you set `base_image_type` to `IMAGE_FAMILY`, set `base_image` to the name of an image family. When you set `base_image_type` to `OSS`, you do not need to set this parameter.
* `base_image_type` - (Required, ForceNew, String) The type of the source image. Valid values: `IMAGE`, `IMAGE_FAMILY`, `OSS`.
  - `IMAGE`: custom image.
  - `IMAGE_FAMILY`: image family.
  - `OSS`: OSS object.
* `build_content` - (Optional, ForceNew, String) The content of the image template. The content cannot be greater than 16 KB in size, and can contain up to 127 commands.
* `delete_instance_on_failure` - (Optional, ForceNew, Computed, Bool) Specifies whether to release the intermediate instance if the image cannot be created.
* `description` - (Optional, ForceNew, String) The description of the image template. The description must be `2` to `256` characters in length and cannot start with `http://` or `https://`.

  -> **NOTE:** If the intermediate instance cannot be started, the instance is released by default.
* `image_family` - (Optional, ForceNew, Computed, Deprecated, String, Available since v2.9.0) The image family of the target image. This parameter is deprecated. Use `image_options.image_family` instead.
* `image_name` - (Optional, ForceNew, Deprecated, String) The name prefix of the image to be created. The prefix must be `2` to `64` characters in length. It must start with a letter and cannot start with `http://` or `https://`. It can contain letters, digits, colons (:), underscores (_), periods (.),and hyphens (-). This parameter is deprecated. Use `image_options.image_name` instead. The final image name consists of the specified prefix and the build task ID (`ExecutionId`) in the format `{ImageName}_{ExecutionId}`.
* `image_options` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The properties of the target image. See [`image_options`](#image_options) below.
* `image_security_options` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The security-related properties of the image. See [`image_security_options`](#image_security_options) below.
* `import_image_options` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The properties and settings for importing the image. Set this parameter when `base_image_type` is set to `OSS`. See [`import_image_options`](#import_image_options) below.
* `instance_type` - (Optional, ForceNew, Computed, String) The instance type of the instance. You can call the DescribeInstanceTypes operation to query instance types. If you do not specify this parameter, an instance type that provides the fewest vCPUs and memory resources is automatically selected. This configuration is subject to resource availability of instance types. For example, the `ecs.g6.large` instance type is selected by default. If available `ecs.g6.large` resources are insufficient, the `ecs.g6.xlarge` instance type is selected.
* `internet_max_bandwidth_out` - (Optional, ForceNew, Computed, Int) The size of the outbound public bandwidth for the intermediate instance. Unit: `Mbit/s`. Defaults to `0`. Valid values: `0` to `100`.
* `name` - (Optional, ForceNew, Computed, String) The name of the image template. The name must be `2` to `128` characters in length. It must start with a letter and cannot start with `http://` or `https://`. It can contain letters, digits, colons (:), underscores (_), periods (.),and hyphens (-).
* `nvme_support` - (Optional, ForceNew, Computed, Deprecated, String, Available since v2.9.0) Specifies whether the target image supports NVMe. Valid values: `supported`, `unsupported`, `auto`. This parameter is deprecated. Use `image_options.image_features.nvme_support` instead.
* `repair_item` - (Optional, ForceNew, Computed, Set, Available since v2.9.0) The image repair items. Valid values include `fstab`, `grub`, `dhcp`, `selinux`, `growpart`, `cloudinit`, `aegis`, `nvme`, `virtio`, and `standardizedtimezone` for Linux, and `bcd`, `hotfix`, `disk`, `update`, `server`, `bootmgr`, `vminit`, `osloader`, `virtio`, and `standardizedtimezone` for Windows.
* `repair_mode` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The repair mode in the image template. Valid values: `Standard`, `All`, `Customized`. When you set this parameter to `Customized`, the repair items are specified by `repair_item`.
* `system_disk_size` - (Optional, ForceNew, Computed, Int) The size of the system disk of the intermediate instance. Unit: GiB. Defaults to `40`. Valid values: `20` to `500`.
* `tags` - (Optional, ForceNew, Map) A mapping of tags to assign to the resource.
* `test_content` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The content of the image test template. The content cannot be greater than 16 KB in size. For example, `RUN echo test`.
* `resource_group_id` - (Optional, ForceNew, Computed, String) The ID of the resource group.
* `to_region_id` - (Optional, ForceNew, Set) The ID of region to which to distribute the created image.
* `vswitch_id` - (Optional, ForceNew, Computed, String) The ID of the vSwitch. If you do not specify this parameter, a virtual private cloud (VPC) and a vSwitch are created by default.

---

### `advanced_options`

The `advanced_options` object supports the following:

* `image_name_suffix` - (Optional, ForceNew, String, Available since v2.9.0) Specifies whether to disable the automatic suffix of the target image name. Valid value: `disable`.
* `retain_cloud_assistant` - (Optional, ForceNew, Computed, Bool, Available since v2.9.0) Specifies whether to retain Cloud Assistant in the target image. Valid values: `true`, `false`. Defaults to `false`.

---

### `image_options`

The `image_options` object supports the following:

* `description` - (Optional, ForceNew, String, Available since v2.9.0) The description of the target image. The description must be `2` to `256` characters in length and cannot start with `http://` or `https://`.
* `image_family` - (Optional, ForceNew, String, Available since v2.9.0) The image family of the target image. The name must be `2` to `128` characters in length and must start with a letter or a Chinese character.
* `image_features` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The features of the target image. See [`image_features`](#image_options-image_features) below.
* `image_name` - (Optional, ForceNew, String, Available since v2.9.0) The name prefix of the target image. The prefix must be `2` to `64` characters in length and must start with a letter. It cannot start with `http://` or `https://`.
* `image_tags` - (Optional, ForceNew, Computed, Set, Available since v2.9.0) The tags of the target image. See [`image_tags`](#image_options-image_tags) below.

---

### `image_options-image_features`

The `image_features` object supports the following:

* `nvme_support` - (Optional, ForceNew, Computed, String, Available since v2.9.0) Specifies whether the target image supports NVMe. Valid values: `supported`, `unsupported`, `auto`.

---

### `image_options-image_tags`

The `image_tags` object supports the following:

* `key` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The tag key. The key can be up to 128 characters in length, cannot start with `aliyun` or `acs:`, and cannot contain `http://` or `https://`.
* `value` - (Optional, ForceNew, String, Available since v2.9.0) The tag value. The value can be up to 128 characters in length, cannot start with `acs:`, and cannot contain `http://` or `https://`.

---

### `image_security_options`

The `image_security_options` object supports the following:

* `security_scan_mode` - (Optional, ForceNew, String, Available since v2.9.0) The security scan mode. Valid value: `agentless`.

---

### `import_image_options`

The `import_image_options` object supports the following:

* `architecture` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The system architecture of the image. Valid values: `x86_64`, `arm64`. Defaults to `x86_64`.
* `boot_mode` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The boot mode of the image. Valid values: `BIOS`, `UEFI`. Defaults to `BIOS`.
* `description` - (Optional, ForceNew, String, Available since v2.9.0) The description of the imported image.
* `disk_device_mappings` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The disks of the imported image. See [`disk_device_mappings`](#import_image_options-disk_device_mappings) below.
* `features` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The features of the imported image. See [`features`](#import_image_options-features) below.
* `image_name` - (Optional, ForceNew, String, Available since v2.9.0) The name of the imported image.
* `import_image_tags` - (Optional, ForceNew, Computed, Set, Available since v2.9.0) The tags of the imported image. See [`import_image_tags`](#import_image_options-import_image_tags) below.
* `license_type` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The license type used to activate the operating system after the image is imported. Valid values: `Auto`, `Aliyun`, `BYOL`. Defaults to `Auto`.
* `os_type` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The operating system type. Valid values: `linux`, `windows`. Defaults to `linux`.
* `platform` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The operating system version. Defaults to `Others Linux` when `os_type` is `linux`, otherwise `Other Windows`. For details, see [API documentation](https://www.alibabacloud.com/help/en/ecs/developer-reference/api-ecs-2014-05-26-createimagepipeline).
* `retain_imported_image` - (Optional, ForceNew, Computed, Deprecated, Bool, Available since v2.9.0) Specifies whether to retain the imported original image. This parameter is deprecated. Use `retention_strategy` instead.
* `retention_strategy` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The retention policy for the imported image. Valid values: `RetainOnlySuccessful`, `RetainOnlyFailed`, `RetainAlways`, `RetainNever`. Defaults to `RetainNever`.
* `role_name` - (Optional, ForceNew, String, Available since v2.9.0) The name of the RAM role used when importing the image.

---

### `import_image_options-disk_device_mappings`

The `disk_device_mappings` object supports the following:

* `disk_image_size` - (Optional, ForceNew, Int, Available since v2.9.0) The size of the custom image. Unit: GiB. Valid values: `1` to `2048`.
* `format` - (Optional, ForceNew, String, Available since v2.9.0) The format of the image. Valid values: `RAW`, `VHD`, `QCOW2`.
* `oss_bucket` - (Optional, ForceNew, String, Available since v2.9.0) The OSS bucket in which the image file is stored.
* `oss_object` - (Optional, ForceNew, String, Available since v2.9.0) The name of the image file stored in the OSS bucket.

---

### `import_image_options-features`

The `features` object supports the following:

* `imds_support` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The metadata access mode of the image. Valid values: `v1`, `v2`. Defaults to `v1`.
* `nvme_support` - (Optional, ForceNew, Computed, String, Available since v2.9.0) Specifies whether the imported image supports NVMe. Valid values: `supported`, `unsupported`. Defaults to `unsupported`.

---

### `import_image_options-import_image_tags`

The `import_image_tags` object supports the following:

* `key` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The tag key of the imported image.
* `value` - (Optional, ForceNew, String, Available since v2.9.0) The tag value of the imported image.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Image Pipeline.

## Import

ECS Image Pipeline can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_image_pipeline.example <id>
```
