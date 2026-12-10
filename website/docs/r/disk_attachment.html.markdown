---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_disk_attachment"
sidebar_current: "docs-alicloud-resource-disk-attachment"
description: |-
  Provides a ECS Disk Attachment resource.
---

# alicloud_disk_attachment

-> **DEPRECATED:** This resource has been renamed to [alicloud_ecs_disk_attachment](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ecs_disk_attachment) from version 1.122.0.

Provides an Alicloud ECS Disk Attachment as a resource, to attach and detach disks from ECS Instances.

## Example Usage

Basic usage

```terraform
# Create a new ECS disk-attachment and use it attach one disk to a new instance.
resource "alicloud_security_group" "ecs_sg" {
  name        = "terraform-demo-group"
  description = "New security group"
}

resource "alicloud_disk" "ecs_disk" {
  availability_zone = "cn-beijing-a"
  size              = "50"

  tags = {
    Name = "TerraformTest-disk"
  }
}

resource "alicloud_instance" "ecs_instance" {
  image_id             = "ubuntu_18_04_64_20G_alibase_20190624.vhd"
  instance_type        = "ecs.n4.small"
  availability_zone    = "cn-beijing-a"
  security_groups      = [alicloud_security_group.ecs_sg.id]
  instance_name        = "Hello"
  internet_charge_type = "PayByBandwidth"

  tags = {
    Name = "TerraformTest-instance"
  }
}

resource "alicloud_disk_attachment" "ecs_disk_att" {
  disk_id     = alicloud_disk.ecs_disk.id
  instance_id = alicloud_instance.ecs_instance.id
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_disk_attachment&spm=docs.r.disk_attachment.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String) ID of the Instance to attach to.
* `disk_id` - (Required, ForceNew, String) ID of the Disk to be attached.
* `bootable` - (Optional, ForceNew, Bool) Whether the disk is bootable. Default Value: `false`.
* `delete_with_instance` - (Optional, Bool) Whether to delete the disk with the instance. Default Value: `false`.
* `key_pair_name` - (Optional, ForceNew, String) The name of the key pair.
* `password` - (Optional, ForceNew, String) The password of the instance.

## Attributes Reference

The following attributes are exported:

* `id` - The Disk Attachment ID and it formats as `<disk_id>:<instance_id>`.
* `device` - (String) The device name allocated to the disk.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the resource.
* `delete` - (Defaults to 10 mins) Used when delete the resource.

## Import

The disk attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_disk_attachment.example d-abc12345678:i-abc12355
```
