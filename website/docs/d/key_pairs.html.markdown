---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_key_pairs"
sidebar_current: "docs-alicloud-datasource-key-pairs"
description: |-
    Provides a list of available key pairs that can be used by an Alibaba Cloud account.
---

# alicloud_key_pairs

-> **DEPRECATED:** This datasource has been renamed to [alicloud_ecs_key_pairs](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/ecs_key_pairs) from version 1.121.0.

This data source provides a list of key pairs in an Alibaba Cloud account according to the specified filters.

## Example Usage

```terraform
# Declare the data source
resource "alicloud_key_pair" "default" {
  key_name = "keyPairDatasource"
}
data "alicloud_key_pairs" "default" {
  name_regex = "${alicloud_key_pair.default.key_name}"
}

```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to apply to the resulting key pairs.
* `ids` - (Optional, Computed, List, Available 1.52.1+) A list of key pair IDs.
* `finger_print` - (Optional, String) A finger print used to retrieve specified key pair.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String, Available since v1.57.0) The Id of resource group which the key pair belongs.
* `tags` - (Optional, ForceNew, Map, Available since v1.66.0) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of key pair names.
* `key_pairs` - (Deprecated) A list of key pairs.
* `pairs` - A list of key pairs.

---

### `key_pairs`

The key_pairs supports the following attributes:

* `id` - (String) ID of the key pair.
* `key_name` - (String) Name of the key pair.
* `finger_print` - (String) Finger print of the key pair.
* `key_pair_name` - (String) The name of the key pair.
* `resource_group_id` - (String) The Id of resource group.
* `tags` - (Map) A map of tags assigned to the key pair.
* `instances` - A list of ECS instances that has been bound this key pair.

---

### `key_pairs-instances`

The instances supports the following attributes:

* `availability_zone` - (String) The ID of the availability zone where the ECS instance is located.
* `instance_id` - (String) The ID of the ECS instance.
* `instance_name` - (String) The name of the ECS instance.
* `vswitch_id` - (String) The ID of the vSwitch attached to the ECS instance.
* `public_ip` - (String) The public IP address or EIP of the ECS instance.
* `private_ip` - (String) The private IP address of the ECS instance.
* `description` - (String) Description of the ECS instance.
* `image_id` - (String) The image ID.
* `instance_type` - (String) The instance type.
* `key_name` - (String) The key name.
* `region_id` - (String) The region ID.
* `status` - (String) The status of the ECS instance.

---

### `pairs`

The pairs supports the following attributes:

* `id` - (String) ID of the key pair.
* `key_pair_name` - (String) Name of the key pair.
* `key_name` - (String) Name of the key pair.
* `finger_print` - (String) Finger print of the key pair.
* `resource_group_id` - (String) The Id of resource group.
* `tags` - (Map) A map of tags assigned to the key pair.
* `instances` - A list of ECS instances bound to this key pair.

---

### `pairs-instances`

The instances supports the following attributes:

* `instance_id` - (String) The ID of the ECS instance.
* `instance_name` - (String) The name of the ECS instance.
* `description` - (String) Description of the ECS instance.
* `image_id` - (String) The image ID.
* `region_id` - (String) The region ID.
* `availability_zone` - (String) The availability zone ID.
* `instance_type` - (String) The instance type.
* `vswitch_id` - (String) The vSwitch ID.
* `public_ip` - (String) The public IP address.
* `private_ip` - (String) The private IP address.
* `key_name` - (String) The key name.
* `status` - (String) The status of the ECS instance.
