---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_launch_template"
description: |-
  Provides a Alicloud ECS Launch Template resource.
---

# alicloud_ecs_launch_template

Provides a ECS Launch Template resource.

For information about ECS Launch Template and how to use it, see [What is Launch Template](https://www.alibabacloud.com/help/en/doc-detail/74686.htm).

-> **NOTE:** Available since v1.120.0.

-> **NOTE:** During ordinary refreshes, the `security_options` block is read back into state only when it is already present in state (for example after it was configured). Managing a template created without `security_options` does not add this block to state, so plans that do not update the template leave out-of-band `SecurityOptions` values untouched. Import restores the block and its public `trusted_system_mode` value when the remote object contains readable security options, but never restores the unreadable `enable_secure_boot` value. Creating a new version (for example by changing another versioned argument) is a full snapshot that does not carry out-of-band `SecurityOptions`, so those values are cleared by such an update. Declaring `security_options` for an imported template creates a new version, or replaces the template when `enable_secure_boot` changes.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_launch_template&exampleId=dc377c6a-3dd9-cdc0-98ea-29e827bf961c0a8c0b1b&activeTab=example&spm=docs.r.ecs_launch_template.0.dc377c6a3d&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "default" {
  name_regex = "^ubuntu_18.*64"
  owners     = "system"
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

resource "alicloud_security_group" "default" {
  security_group_name = "terraform-example"
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_ecs_launch_template" "default" {
  launch_template_name          = "terraform-example"
  description                   = "terraform-example"
  image_id                      = data.alicloud_images.default.images.0.id
  host_name                     = "terraform-example"
  instance_charge_type          = "PrePaid"
  instance_name                 = "terraform-example"
  instance_type                 = "ecs.s6-c1m1.small"
  internet_charge_type          = "PayByBandwidth"
  internet_max_bandwidth_in     = "5"
  internet_max_bandwidth_out    = "5"
  io_optimized                  = "optimized"
  key_pair_name                 = "key_pair_name"
  ram_role_name                 = "ram_role_name"
  network_type                  = "vpc"
  security_enhancement_strategy = "Active"
  spot_price_limit              = "5"
  spot_strategy                 = "SpotWithPriceLimit"
  security_group_ids            = [alicloud_security_group.default.id]
  system_disk {
    category             = "cloud_ssd"
    description          = "Test For Terraform"
    name                 = "terraform-example"
    size                 = "40"
    delete_with_instance = "false"
  }

  user_data  = "xxxxxxx"
  vswitch_id = alicloud_vswitch.default.id
  vpc_id     = alicloud_vpc.default.id
  zone_id    = data.alicloud_zones.default.zones.0.id

  template_tags = {
    Create = "Terraform"
    For    = "example"
  }

  network_interfaces {
    name              = "eth0"
    description       = "hello1"
    primary_ip        = "10.0.0.2"
    security_group_id = alicloud_security_group.default.id
    vswitch_id        = alicloud_vswitch.default.id
  }

  data_disks {
    name                 = "disk1"
    description          = "description"
    delete_with_instance = "true"
    category             = "cloud"
    encrypted            = "false"
    performance_level    = "PL0"
    size                 = "20"
  }
  data_disks {
    name                 = "disk2"
    description          = "description2"
    delete_with_instance = "true"
    category             = "cloud"
    encrypted            = "false"
    performance_level    = "PL0"
    size                 = "20"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_launch_template&spm=docs.r.ecs_launch_template.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_renew` - (Optional, ForceNew, Computed, Bool, Available since v1.226.0) Specifies whether to enable auto-renewal for the instance. This parameter is valid only if `internet_charge_type` is set to `PrePaid`.
* `auto_renew_period` - (Optional, ForceNew, Computed, Int, Available since v1.226.0) The auto-renewal period of the instance. Valid values when `period_unit` is set to `Month`: 1, 2, 3, 6, 12, 24, 36, 48, and 60. Defaults to `1`.
* `auto_release_time` - (Optional, String) Instance auto release time. The time is presented using the ISO8601 standard and in UTC time. The format is  YYYY-MM-DDTHH:MM:SSZ.
* `data_disks` - (Optional, List) The list of data disks created with instance. See [`data_disks`](#data_disks) below.
* `deployment_set_id` - (Optional, String) The Deployment Set Id.
* `description` - (Optional, String) Description of instance launch template version 1. It can be [2, 256] characters in length. It cannot start with "http://" or "https://". The default value is null.
* `enable_vm_os_config` - (Optional, Bool) Whether to enable the instance operating system configuration.
* `host_name` - (Optional, String) Instance host name.It cannot start or end with a period (.) or a hyphen (-) and it cannot have two or more consecutive periods (.) or hyphens (-).For Windows: The host name can be [2, 15] characters in length. It can contain A-Z, a-z, numbers, periods (.), and hyphens (-). It cannot only contain numbers. For other operating systems: The host name can be [2, 64] characters in length. It can be segments separated by periods (.). It can contain A-Z, a-z, numbers, and hyphens (-).
* `image_id` - (Optional, String) The Image ID.
* `image_owner_alias` - (Optional, String) Mirror source. Valid values: `marketplace`, `others`, `self`, `system`. Default to: `""`.
* `instance_name` - (Optional, String) The name of the instance. The name must be `2` to `128` characters in length. It must start with a letter and cannot start with http:// or https://. It can contain letters, digits, colons (:), underscores (_), periods (.), commas (,), brackets ([]), and hyphens (-).
* `instance_charge_type` - (Optional, String) Billing methods. Valid values: `PostPaid`, `PrePaid`.
* `instance_type` - (Optional, String) Instance type. For more information, refer to `data.alicloud_instance_types` to query the available instance types.
* `internet_charge_type` - (Optional, String) Internet bandwidth billing method. Valid values: `PayByTraffic`, `PayByBandwidth`.
* `internet_max_bandwidth_in` - (Optional, Computed, Int) The maximum inbound bandwidth from the Internet network, measured in Mbit/s. Value range: [1, 200].
* `internet_max_bandwidth_out` - (Optional, Int) Maximum outbound bandwidth from the Internet, its unit of measurement is Mbit/s. Value range: [0, 100].
* `io_optimized` - (Optional, String) Whether it is an I/O-optimized instance or not. Valid values: `none`, `optimized`.
* `key_pair_name` - (Optional, String) The name of the key pair.
  - Ignore this parameter for Windows instances. It is null by default. Even if you enter this parameter, only the  Password content is used.
  - The password logon method for Linux instances is set to forbidden upon initialization.
* `launch_template_name` - (Optional, ForceNew, Computed, String) The name of Launch Template.
* `network_interfaces` - (Optional, List) The list of network interfaces created with instance. See [`network_interfaces`](#network_interfaces) below.
* `network_type` - (Optional, String) Network type of the instance. Valid values: `classic`, `vpc`.
* `password_inherit` - (Optional, Bool) Whether to use the password preset by the mirror.
* `period_unit` - (Optional, ForceNew, Computed, String, Available since v1.226.0) The unit of the subscription period. Defaults to `Month`. Valid values: `Week`, `Month`.
* `period` - (Optional, ForceNew, Computed, Int) The subscription period of the instance. Unit: months. This parameter takes effect and is required only when InstanceChargeType is set to PrePaid. If the DedicatedHostId parameter is specified, the value of the Period parameter must be within the subscription period of the dedicated host.
  - When the `period_unit` is set to `Week`, the valid values of the Period parameter are `1`, `2`, `3`.
  - When the `period_unit` is set to `Month`, the valid values of the Period parameter are `1`, `2`, `3`, `6`, `12`, `24`, `36`, `48`, and `60`.
* `private_ip_address` - (Optional, String) The private IP address of the instance.
* `ram_role_name` - (Optional, String) The RAM role name of the instance. You can use the RAM API ListRoles to query instance RAM role names.
* `resource_group_id` - (Optional, String) The ID of the resource group to which to assign the instance, Elastic Block Storage (EBS) device, and ENI.
* `security_enhancement_strategy` - (Optional, String) Whether or not to activate the security enhancement feature and install network security software free of charge. Valid values: `Active`, `Deactive`.
* `security_group_id` - (Optional, String) The security group ID.
* `security_group_ids` - (Optional, List) The ID of security group N to which to assign the instance.
* `security_options` - (Optional, List, Available since v2.8.0) The security options of the instance. See [`security_options`](#security_options) below.
* `spot_duration` - (Optional, String) The protection period of the preemptible instance. Unit: hours. Valid values: `0`, `1`, `2`, `3`, `4`, `5`, and `6`. Default to: `1`.
* `spot_price_limit` - (Optional, Float) Sets the maximum hourly instance price. Supports up to three decimal places.
* `spot_strategy` - (Optional, String) The spot strategy for a Pay-As-You-Go instance. This parameter is valid and required only when InstanceChargeType is set to PostPaid. Valid values: `NoSpot`, `SpotAsPriceGo`, `SpotWithPriceLimit`.
* `system_disk` - (Optional, Computed, List) The System Disk. See [`system_disk`](#system_disk) below.
* `template_resource_group_id` - (Optional, ForceNew, String) The template resource group id.
* `user_data` - (Optional, Computed, String) The custom data of the instance, which is a script that runs when the instance starts. The value must be Base64-encoded, and the provider does not encode it. The raw data can be up to 32 KB. This parameter conflicts with `userdata`, which has been deprecated from version 1.120.0; use `user_data` instead. For example, `ZWNobyBoZWxsbyBlY3Mh` is the Base64-encoded content of `echo hello ecs!`.
* `version_description` - (Optional, String) The description of the launch template version. The description must be 2 to 256 characters in length and cannot start with http:// or https://.
* `vpc_id` - (Optional, Computed, String) The ID of the VPC.
* `vswitch_id` - (Optional, String) When creating a VPC-Connected instance, you must specify its VSwitch ID.
* `zone_id` - (Optional, Computed, String) The zone ID of the instance.
* `http_endpoint` - (Optional, Computed, String) Whether to enable access to instance metadata. Valid values:
  - `enabled`: Enabled.
  - `disabled`: Disabled.

  -> **NOTE:** From version 1.260.0, `http_endpoint` can be modified.
* `http_tokens` - (Optional, Computed, String) Whether to use the hardened mode (IMDSv2) when accessing instance metadata. Valid values:
  - `optional`: Not mandatory.
  - `required`: Mandatory. After this value is set, the normal mode cannot access instance metadata.

  -> **NOTE:** From version 1.260.0, `http_tokens` can be modified.
* `http_put_response_hop_limit` - (Optional, Computed, Int) The HTTP PUT response hop limit required for instance metadata requests. Valid values: `1` to `64`.

  -> **NOTE:** From version 1.260.0, `http_put_response_hop_limit` can be modified.
* `tags` - (Optional, Map) A mapping of tags to assign to instance, block storage, and elastic network.
  - Key: It can be up to 64 characters in length. It cannot begin with "aliyun", "acs:", "http://", or "https://". It cannot be a null string.
  - Value: It can be up to 128 characters in length. It cannot begin with "aliyun", "acs:", "http://", or "https://". It can be a null string.
* `template_tags` - (Optional, Map) A mapping of tags to assign to the launch template.
* `default_version_number` - (Optional, Int, Computed, Available since v1.241.0) The version number of the default launch template version. Default to `1`. It is conflict with `update_default_version_number`.
* `update_default_version_number` - (Optional, Bool, Available since v1.241.0) Whether to update the default version of the launch template to the latest version automatically. It is conflict with `default_version_number`.
* `image_options` - (Optional, Computed, Set, Available since v1.254.0) The options of images. See [`image_options`](#image_options) below.
* `name` - (Optional, ForceNew, Deprecated, String) It has been deprecated from version 1.120.0, and use field `launch_template_name` instead.
* `userdata` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0, and use field `user_data` instead. This parameter conflicts with `user_data`.
* `system_disk_name` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0, and use field `system_disk` instead.
* `system_disk_category` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0, and use field `system_disk` instead. Valid values: `all`, `cloud`, `ephemeral_ssd`, `cloud_essd`, `cloud_efficiency`, `cloud_ssd`, `local_disk`. This parameter conflicts with `system_disk`.
* `system_disk_size` - (Optional, Deprecated, Int) It has been deprecated from version 1.120.0, and use field `system_disk` instead. This parameter conflicts with `system_disk`.
* `system_disk_description` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0, and use field `system_disk` instead. This parameter conflicts with `system_disk`.

---

### `system_disk`

The system_disk supports the following:

* `category` - (Optional, Computed, String) The category of the system disk. System disk type. Valid values: `all`, `cloud`, `ephemeral_ssd`, `cloud_essd`, `cloud_efficiency`, `cloud_ssd`, `local_disk`.
* `delete_with_instance` - (Optional, Bool) Specifies whether to release the system disk when the instance is released. Default to `true`.
* `description` - (Optional, Computed, String) System disk description. It cannot begin with http:// or https://.
* `iops` - (Optional, String) The Iops.
* `name` - (Optional, Computed, String) System disk name. The name is a string of 2 to 128 characters. It must begin with an English or a Chinese character. It can contain A-Z, a-z, Chinese characters, numbers, periods (.), colons (:), underscores (_), and hyphens (-).
* `performance_level` - (Optional, Computed, String) The performance level of the ESSD used as the system disk. Valid values: `PL0`, `PL1`, `PL2`, and `PL3`. Default to: `PL0`.
* `size` - (Optional, Computed, Int) Size of the system disk, measured in GB. Value range: [20, 500].
* `encrypted` - (Optional, Bool) Specifies whether the system disk is encrypted.
* `kms_key_id` - (Optional, String, Available since v1.252.0) The ID of the KMS key to use for the system disk.

---

### `network_interfaces`

The network_interfaces supports the following:

* `description` - (Optional, String) The ENI description.
* `instance_type` - (Optional, String, Available since v2.8.0) The type of the ENI. Valid values: `Primary`, `Secondary`. If omitted, the parameter is not sent and the server default `Secondary` applies. Ordinary refreshes read this value into state only when it is already managed; import restores the public remote value. When it is `Primary`, set `security_group_id` and `vswitch_id` for the ENI and do not set top-level `security_group_id`, `security_group_ids`, or `vswitch_id`.
* `name` - (Optional, String) The ENI name.
* `network_interface_traffic_mode` - (Optional, String, Available since v2.8.0) The communication mode of the primary ENI. Valid values: `Standard`, `HighPerformance`. Applies only to the primary ENI. The provider sends this parameter only when it is configured. Ordinary refreshes read it into state only when it is already managed; import restores the public remote value, and removing it from the configuration clears it on the next update.
* `primary_ip` - (Optional, String) The primary private IP address of the ENI. When `instance_type` is `Primary`, this value conflicts with top-level `private_ip_address`.
* `security_group_id` - (Optional, String) The security group ID must be one in the same VPC.
* `vswitch_id` - (Optional, String) The VSwitch ID for ENI. The instance must be in the same zone of the same VPC network as the ENI, but they may belong to different VSwitches.
* `delete_on_release` - (Optional, Bool, Available since v1.245.0) Specifies whether to release ENI N when the instance is released. Valid values: `true`, `false`.

---

### `security_options`

The security_options supports the following:

* `enable_secure_boot` - (Optional, Bool, Available since v2.8.0) Specifies whether to enable UEFI Secure Boot. Valid values: `true`, `false`. Defaults to `false`. The instance type and region must support Secure Boot.

  -> **NOTE:** `enable_secure_boot` is create-only: `CreateLaunchTemplate` persists `SecurityOptions.EnableSecureBoot` for the initial version, but `CreateLaunchTemplateVersion` does not persist it, and `DescribeLaunchTemplateVersions` does not return it. Changing or removing `enable_secure_boot`, or changing any versioned argument while it is `true`, forces the launch template to be replaced so Secure Boot is preserved; while `enable_secure_boot` is `false` or unset, updates create a new version in place. When a versioned argument's new value is not yet known at plan time while `enable_secure_boot` stays `true`, a whole-template replacement lets `CreateLaunchTemplate` resolve the unknown value at apply time. Replacement is selected when another changed versioned argument is already fully known, when the unknown argument is non-nested and already has a known old value, or when any other `ForceNew` change already replaces the template. If none of these conditions applies, an unknown value that starts from an empty value or belongs to a nested block is rejected at plan time, including when only a sibling inside the same nested block has a known change (a nested block with any unknown value is treated as unknown). When the planned configuration disables or removes `enable_secure_boot`, the template is replaced and versioned arguments with unknown values remain plannable. A planned `security_options` block that is not yet fully known at plan time is rejected when the plan would otherwise be an in-place version update and the planned `enable_secure_boot` is `true` or not yet known (the block or `enable_secure_boot` itself is not yet known), because an update cannot persist `SecurityOptions.EnableSecureBoot`; when `enable_secure_boot` is `false` or unset and only other values are not yet known, the plan stays in place, and when another `ForceNew` change (or enabling `enable_secure_boot` itself) already turns the plan into a whole-template replacement, unknown `security_options` values are allowed and resolved by `CreateLaunchTemplate` at apply time. When the old state has `enable_secure_boot = true`, a known change to another versioned argument also forces replacement if the planned `security_options` block or its boolean value is unknown, because resolving the unknown value to either `true` or `false` requires replacement. Because the API does not return this value, read-back cannot detect out-of-band changes to it: when a later version exists (`latest_version_number` is greater than `1`), the provider reports `false` so the loss shows up as drift. Importing a template cannot restore this value; setting `enable_secure_boot` again after import forces the launch template to be replaced.
* `trusted_system_mode` - (Optional, String, Available since v2.8.0) The trusted system mode. Valid values: `vTPM`. Supported for the `g7`, `c7`, `r7`, `g7t`, `c7t`, and `r7t` instance families; set this parameter when creating instances of these instance families. Ordinary refreshes read it back only when `security_options` is already managed; import restores the public remote value without restoring the unreadable `enable_secure_boot` value.

---

### `data_disks`

The data_disks supports the following:

* `category` - (Optional, String) The category of the disk.
* `delete_with_instance` - (Optional, Bool) Indicates whether the data disk is released with the instance.
* `description` - (Optional, String) The description of the data disk.
* `encrypted` - (Optional, Bool) Encrypted the data in this disk.
* `name` - (Optional, String) The name of the data disk.
* `performance_level` - (Optional, String) The performance level of the ESSD used as the data disk.
* `size` - (Optional, Int) The size of the data disk.
* `snapshot_id` - (Optional, String) The snapshot ID used to initialize the data disk. If the size specified by snapshot is greater that the size of the disk, use the size specified by snapshot as the size of the data disk.
* `device` - (Optional, String, Available since v1.230.1) The mount point of the data disk.
* `kms_key_id` - (Optional, String, Available since v1.252.0) The ID of the KMS key used for the data disk.

---

### `image_options`

The image_options supports the following:

* `login_as_non_root` - (Optional, Bool) Specifies whether the instance that uses the image supports logons of the ecs-user user. Defaults to `false`. Valid values: `true`,`false`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Launch Template.
* `latest_version_number` - (Int) The latest version number of the launch template.

## Import

ECS Launch Template can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_launch_template.example <id>
```
