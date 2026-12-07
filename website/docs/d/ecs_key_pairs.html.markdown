---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_key_pairs"
sidebar_current: "docs-alicloud-datasource-ecs-key-pairs"
description: |-
  Provides a list of Ecs Key Pairs to the user.
---

# alicloud_ecs_key_pairs

This data source provides the Ecs Key Pairs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.121.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_resource_manager_resource_groups" "default" {
}

resource "alicloud_ecs_key_pair" "default" {
  key_pair_name     = var.name
  public_key        = "ssh-rsa AAAAB3Nza12345678qwertyuudsfsg"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.1
  tags = {
    Created = "TF"
    For     = "KeyPair",
  }
}

data "alicloud_ecs_key_pairs" "ids" {
  ids = [alicloud_ecs_key_pair.default.id]
}

output "ecs_key_pair_id_0" {
  value = data.alicloud_ecs_key_pairs.ids.pairs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Key Pair IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Key Pair name.
* `finger_print` - (Optional, String) The fingerprint of the key pair.
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `tags` - (Optional, ForceNew, Map) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Key Pair names.
* `pairs` - A list of Ecs Key Pairs.
* `key_pairs` - (Deprecated since v1.121.0) A list of Ecs Key Pairs.

---

### `pairs`

The pairs supports the following attributes:

* `id` - (String) The ID of the Key Pair.
* `key_pair_name` - (String) The name of the Key Pair.
* `key_name` - (String) The name of the Key Pair.
* `finger_print` - (String) The fingerprint of the Key Pair.
* `resource_group_id` - (String) The ID of the resource group.
* `tags` - (Map) The tags of the Key Pair.
* `instances` - A list of ECS instances that has been bound this Key Pair.

---

### `pairs-instances`

The instances supports the following attributes:

* `instance_id` - (String) The ID of the ECS instance.
* `instance_name` - (String) The name of the ECS instance.
* `description` - (String) The description of the ECS instance.
* `image_id` - (String) The image ID of the instance.
* `region_id` - (String) The region ID of the instance.
* `availability_zone` - (String) The zone ID of the instance.
* `instance_type` - (String) The instance type of the instance.
* `vswitch_id` - (String) The ID of the vSwitch.
* `public_ip` - (String) The public IP address or EIP of the ECS instance.
* `private_ip` - (String) The private IP address of the ECS instance.
* `key_name` - (String) The name of the key pair.
* `status` - (String) The status of the instance.

---

### `key_pairs`

The key_pairs supports the following attributes:

* `id` - (String) The ID of the Key Pair.
* `key_pair_name` - (String) The name of the Key Pair.
* `key_name` - (String) The name of the Key Pair.
* `finger_print` - (String) The fingerprint of the Key Pair.
* `resource_group_id` - (String) The ID of the resource group.
* `tags` - (Map) The tags of the Key Pair.
* `instances` - A list of ECS instances that has been bound this Key Pair.

---

### `key_pairs-instances`

The instances supports the following attributes:

* `instance_id` - (String) The ID of the ECS instance.
* `instance_name` - (String) The name of the ECS instance.
* `description` - (String) The description of the ECS instance.
* `image_id` - (String) The image ID of the instance.
* `region_id` - (String) The region ID of the instance.
* `availability_zone` - (String) The zone ID of the instance.
* `instance_type` - (String) The instance type of the instance.
* `vswitch_id` - (String) The ID of the vSwitch.
* `public_ip` - (String) The public IP address or EIP of the ECS instance.
* `private_ip` - (String) The private IP address of the ECS instance.
* `key_name` - (String) The name of the key pair.
* `status` - (String) The status of the instance.
