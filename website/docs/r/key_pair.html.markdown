---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_key_pair"
sidebar_current: "docs-alicloud-resource-key-pair"
description: |-
  Provides a Alicloud key pair resource.
---

# alicloud_key_pair

-> **DEPRECATED:** This resource has been renamed to [alicloud_ecs_key_pair](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ecs_key_pair) from version 1.121.0.

Provides a key pair resource.

## Example Usage

Basic Usage

```terraform
resource "alicloud_key_pair" "basic" {
  key_name = "terraform-demo-key-pair"
}

// Using name prefix to build key pair
resource "alicloud_key_pair" "prefix" {
  key_name_prefix = "terraform-demo-key-pair-prefix"
}

// Import an existing public key to build a alicloud key pair
resource "alicloud_key_pair" "publickey" {
  key_name   = "my_public_key"
  public_key = "ssh-rsa AAAAB3Nza12345678qwertyuudsfsg"
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_key_pair&spm=docs.r.key_pair.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `key_pair_name` - (Optional, ForceNew, Computed, String) The key pair's name. It is the only in one Alicloud account.
* `key_name` - (Optional, ForceNew, Deprecated, String) The key pair's name. It is the only in one Alicloud account. Deprecated, use `key_pair_name` instead.
* `key_name_prefix` - (Optional, ForceNew, String) The key pair name's prefix. It is conflict with `key_name`. If it is specified, terraform will using it to build the only key name.
* `public_key` - (Optional, String) You can import an existing public key and using Alicloud key pair to manage it. If this parameter is specified, `resource_group_id` is the key pair belongs.
* `key_file` - (Optional, ForceNew, String) The name of file to save your new key pair's private key. Strongly suggest you to specified it when you creating key pair, otherwise, you wouldn't get its private key ever.
* `resource_group_id` - (Optional, Computed, String, Available since v1.57.0, Modifiable in 1.115.0+) The Id of resource group which the key pair belongs.
* `tags` - (Optional, Map, Available since v1.66.0) A mapping of tags to assign to the resource.

  -> **NOTE:** If `key_name` and `key_name_prefix` are not set, terraform will produce a specified ID to replace.

## Attributes Reference

* `finger_print` - (String) The finger print of the key pair.
* `create_time` - (String) The creation time of the key pair.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the resource.
* `delete` - (Defaults to 20 mins) Used when delete the resource.
* `update` - (Defaults to 5 mins) Used when update the resource.

## Import

Key pair can be imported using the name, e.g.

```shell
$ terraform import alicloud_key_pair.example my_public_key
```
