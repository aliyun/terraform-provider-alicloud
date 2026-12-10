---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_launch_template"
sidebar_current: "docs-alicloud-resource-launch-tempate"
description: |-
  Provides an ECS Launch Template resource.
---

# alicloud_launch_template

Provides an ECS Launch Template resource.

For information about Launch Template and how to use it, see [Launch Template](https://www.alibabacloud.com/help/doc-detail/73916.html).

-> **DEPRECATED:**  This resource  has been deprecated from version `1.120.0`. Please use new resource [alicloud_ecs_launch_template](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ecs_launch_template).

## Example Usage

```terraform
data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "images" {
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

resource "alicloud_launch_template" "template" {
  launch_template_name          = "tf-template"
  description                   = "test1"
  image_id                      = data.alicloud_images.images.images[0].id
  host_name                     = "tf-host"
  instance_charge_type          = "PrePaid"
  instance_name                 = "tf-instance-name"
  instance_type                 = "ecs.s6-c1m1.small"
  internet_charge_type          = "PayByBandwidth"
  internet_max_bandwidth_in     = 5
  internet_max_bandwidth_out    = 5
  io_optimized                  = "optimized"
  key_pair_name                 = "tf-key-pair"
  ram_role_name                 = "xxxxx"
  network_type                  = "vpc"
  security_enhancement_strategy = "Active"
  spot_price_limit              = 5
  spot_strategy                 = "SpotWithPriceLimit"
  security_group_id             = alicloud_security_group.default.id
  vswitch_id                    = alicloud_vswitch.default.id
  vpc_id                        = alicloud_vpc.default.id
  zone_id                       = data.alicloud_zones.default.zones.0.id
  user_data                     = "xxxxxxxxxxxxxx"

  system_disk {
    category    = "cloud_ssd"
    description = "test disk"
    name        = "hello"
    size        = 40
  }

  tags = {
    tag1 = "hello"
    tag2 = "world"
  }
  network_interfaces {
    name              = "eth0"
    description       = "hello1"
    primary_ip        = "10.0.0.2"
    security_group_id = alicloud_security_group.default.id
    vswitch_id        = alicloud_vswitch.default.id
  }
  data_disks {
    name        = "disk1"
    description = "test1"
  }
  data_disks {
    name        = "disk2"
    description = "test2"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_launch_template&spm=docs.r.launch_template.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `launch_template_name` - (Optional, ForceNew, Computed, String) The name of the launch template. It must be 2 to 128 characters in length. It must start with an English letter or Chinese, can contain numbers, periods (.), colons (:), underscores (_), and hyphens (-). It cannot start with "http://" or "https://".
* `name` - (Optional, ForceNew, Deprecated, String) It has been deprecated from version 1.120.0. New field `launch_template_name` instead.
* `description` - (Optional, String) Description of instance launch template version 1. It can be [2, 256] characters in length. It cannot start with "http://" or "https://". The default value is null.
* `host_name` - (Optional, String) Instance host name. It cannot start or end with a period (.) or a hyphen (-) and it cannot have two or more consecutive periods (.) or hyphens (-). For Windows: The host name can be [2, 15] characters in length. It can contain A-Z, a-z, numbers, periods (.), and hyphens (-). It cannot only contain numbers. For other operating systems: The host name can be [2, 64] characters in length. It can be segments separated by periods (.). It can contain A-Z, a-z, numbers, and hyphens (-).
* `image_id` - (Optional, String) Image ID.
* `image_owner_alias` - (Optional, String) The image owner alias. Valid values: `system`, `self`, `others`, `marketplace`. Default Value: `""`.
* `instance_name` - (Optional, String) The name of the instance. The name is a string of 2 to 128 characters. It must begin with an English or a Chinese character. It can contain A-Z, a-z, Chinese characters, numbers, periods (.), colons (:), underscores (_), and hyphens (-).
* `instance_charge_type` - (Optional, String) Billing methods. Optional values:
  - `PrePaid`: Monthly, or annual subscription. Make sure that your registered credit card is invalid or you have insufficient balance in your PayPal account. Otherwise, InvalidPayMethod error may occur.
  - PostPaid: Pay-As-You-Go.

    Default value: `PostPaid`.
* `instance_type` - (Optional, String) Instance type. For more information, call `resource_alicloud_instances` to obtain the latest instance type list.
* `auto_release_time` - (Optional, String) Instance auto release time. The time is presented using the ISO8601 standard and in UTC time. The format is YYYY-MM-DDTHH:MM:SSZ.
* `auto_renew` - (Optional, ForceNew, Computed, Bool) Whether to enable auto-renewal for the instance.
* `auto_renew_period` - (Optional, ForceNew, Computed, Int) The auto-renewal period of the instance.
* `internet_charge_type` - (Optional, String) Internet bandwidth billing method. Optional values: `PayByTraffic` | `PayByBandwidth`. Valid values: `PayByBandwidth`, `PayByTraffic`.
* `internet_max_bandwidth_in` - (Optional, Computed, Int) The maximum inbound bandwidth from the Internet network, measured in Mbit/s. Value range: [1, 200].
* `internet_max_bandwidth_out` - (Optional, Int) Maximum outbound bandwidth from the Internet, its unit of measurement is Mbit/s. Value range: [0, 100].
* `io_optimized` - (Optional, String) Whether it is an I/O-optimized instance or not. Optional values:
  - `none`
  - `optimized`
* `key_pair_name` - (Optional, String) The name of the key pair.
  - Ignore this parameter for Windows instances. It is null by default. Even if you enter this parameter, only the Password content is used.
  - The password logon method for Linux instances is set to forbidden upon initialization.
* `network_type` - (Optional, String) Network type of the instance. Value options: `classic` | `vpc`. Valid values: `classic`, `vpc`.
* `password_inherit` - (Optional, Bool) Whether to use the password inherited from the image.
* `period` - (Optional, ForceNew, Computed, Int) The purchase duration of the instance.
* `period_unit` - (Optional, ForceNew, Computed, String) The unit of the purchase duration.
* `private_ip_address` - (Optional, String) The private IP address of the instance.
* `ram_role_name` - (Optional, String) The RAM role name of the instance. You can use the RAM API ListRoles to query instance RAM role names.
* `resource_group_id` - (Optional, String) The ID of the resource group to which the resource belongs.
* `security_enhancement_strategy` - (Optional, String) Whether or not to activate the security enhancement feature and install network security software free of charge. Optional values: Active | Deactive. Valid values: `Active`, `Deactive`.
* `security_group_id` - (Optional, String) The security group ID.
* `security_group_ids` - (Optional, List) The list of security group IDs.
* `spot_duration` - (Optional, String) The protection period of the preemptible instance. Valid values: `0`, `1`, `2`, `3`, `4`, `5`, `6`. Default to `1`.
* `spot_price_limit` - (Optional, Float) Sets the maximum hourly instance price. Supports up to three decimal places.
* `spot_strategy` - (Optional, String) The spot strategy for a Pay-As-You-Go instance. This parameter is valid and required only when InstanceChargeType is set to PostPaid. Value range:
  - `NoSpot`: Normal Pay-As-You-Go instance.
  - `SpotWithPriceLimit`: Sets the maximum price for a spot instance.
  - `SpotAsPriceGo`: The system automatically calculates the price. The maximum value is the Pay-As-You-Go price.
* `system_disk_category` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0. New field `system_disk` instead. Valid values: `all`, `cloud`, `ephemeral_ssd`, `cloud_essd`, `cloud_efficiency`, `cloud_ssd`, `local_disk`. This parameter conflicts with `system_disk`.
* `system_disk_description` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0. New field `system_disk` instead. This parameter conflicts with `system_disk`.
* `system_disk_name` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0. New field `system_disk` instead.
* `system_disk_size` - (Optional, Deprecated, Int) It has been deprecated from version 1.120.0. New field `system_disk` instead. This parameter conflicts with `system_disk`.
* `userdata` - (Optional, Deprecated, String) It has been deprecated from version 1.120.0. New field `user_data` instead. This parameter conflicts with `user_data`.
* `user_data` - (Optional, Computed, String) User data of the instance, which is Base64-encoded. Size of the raw data cannot exceed 16 KB. This parameter conflicts with `userdata`.
* `vswitch_id` - (Optional, String) When creating a VPC-Connected instance, you must specify its VSwitch ID.
* `version_description` - (Optional, String) The description of the launch template version.
* `vpc_id` - (Optional, Computed, String) The VPC ID.
* `zone_id` - (Optional, Computed, String) The zone ID of the instance.
* `http_endpoint` - (Optional, Computed, String) Whether to enable access to instance metadata.
* `http_tokens` - (Optional, Computed, String) Whether to use the hardened mode (IMDSv2) when accessing instance metadata.
* `http_put_response_hop_limit` - (Optional, Computed, Int) The HTTP PUT response hop limit required for instance metadata requests.
* `deployment_set_id` - (Optional, String) The ID of the deployment set.
* `enable_vm_os_config` - (Optional, Bool) Whether to enable VM OS configuration.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
  - Key: It can be up to 64 characters in length. It cannot begin with "aliyun", "acs:", "http://", or "https://". It cannot be a null string.
  - Value: It can be up to 128 characters in length. It cannot begin with "aliyun", "acs:", "http://", or "https://". It can be a null string.
* `template_tags` - (Optional, Map) A mapping of tags to assign to the launch template.
* `template_resource_group_id` - (Optional, ForceNew, String) The ID of the resource group for the launch template.
* `default_version_number` - (Optional, Computed, Int) The version number of the default launch template version. It conflicts with `update_default_version_number`.
* `update_default_version_number` - (Optional, Bool) Whether to update the default version of the launch template to the latest version automatically. It conflicts with `default_version_number`.
* `system_disk` - (Optional, Computed) The system disk. See [`system_disk`](#system_disk) below.
* `network_interfaces` - (Optional) The list of network interfaces created with instance. See [`network_interfaces`](#network_interfaces) below.
* `data_disks` - (Optional) The list of data disks created with instance. See [`data_disks`](#data_disks) below.
* `image_options` - (Optional, Computed) The options of images. See [`image_options`](#image_options) below.

---

### `system_disk`

The system_disk supports the following:

* `category` - (Optional, Computed, String) The category of the system disk.
* `delete_with_instance` - (Optional, Bool) Whether to release the system disk when the instance is released. Default to `true`.
* `description` - (Optional, Computed, String) System disk description.
* `iops` - (Optional, String) The Iops.
* `name` - (Optional, Computed, String) System disk name.
* `performance_level` - (Optional, Computed, String) The performance level of the ESSD used as the system disk.
* `size` - (Optional, Computed, Int) Size of the system disk, measured in GB.
* `encrypted` - (Optional, Bool) Whether the system disk is encrypted.
* `kms_key_id` - (Optional, String) The ID of the KMS key to use for the system disk.

---

### `network_interfaces`

The network_interfaces supports the following:

* `description` - (Optional, String) The ENI description.
* `name` - (Optional, String) ENI name.
* `primary_ip` - (Optional, String) The primary private IP address of the ENI.
* `security_group_id` - (Optional, String) The security group ID must be one in the same VPC.
* `vswitch_id` - (Optional, String) The VSwitch ID for ENI. The instance must be in the same zone of the same VPC network as the ENI, but they may belong to different VSwitches.
* `delete_on_release` - (Optional, Bool) Whether to release the ENI when the instance is released.

---

### `data_disks`

The data_disks supports the following:

* `category` - (Optional, String) The category of the disk.
* `delete_with_instance` - (Optional, Bool) Delete this data disk when the instance is destroyed. Default to `true`.
* `description` - (Optional, String) The description of the data disk.
* `encrypted` - (Optional, Bool) Encrypted the data in this disk. Default to `false`.
* `name` - (Optional, String) The name of the data disk.
* `performance_level` - (Optional, String) The performance level of the ESSD used as the data disk.
* `size` - (Optional, Int) The size of the data disk.
* `snapshot_id` - (Optional, String) The snapshot ID used to initialize the data disk.
* `device` - (Optional, String) The mount point of the data disk.
* `kms_key_id` - (Optional, String) The ID of the KMS key used for the data disk.

---

### `image_options`

The image_options supports the following:

* `login_as_non_root` - (Optional, Bool) Whether the instance that uses the image supports logons of the ecs-user user.

## Attributes Reference

The following attributes are exported:

* `id` - The Launch Template ID.
* `latest_version_number` - (Int) The latest version number of the launch template.

## Import

Launch Template can be imported using the id, e.g.

```shell
$ terraform import alicloud_launch_template.lt lt-abc1234567890000
```
