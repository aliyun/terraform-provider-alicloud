---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_key_pair"
description: |-
  Lists Alicloud ECS Key Pair resources.
---

# alicloud_ecs_key_pair

Lists ECS Key Pair resources through [terraform query](https://developer.hashicorp.com/terraform/cli/commands/query). Key pairs are listed in the region of the provider configuration.

For information about ECS Key Pair and how to use it, see [What is Key Pair](https://www.alibabacloud.com/help/en/doc-detail/51771.htm).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** Running `terraform query` requires Terraform CLI v1.14 or later.

## Example Usage

Basic Usage

```terraform
list "alicloud_ecs_key_pair" "example" {
  provider = alicloud

  config {
    name_regex = "^my-"
  }
}
```

Including the full resource attributes in the results

```terraform
list "alicloud_ecs_key_pair" "example_with_resource_data" {
  provider = alicloud

  include_resource = true

  config {
    resource_group_id = "rg-example"
  }
}
```

## Argument Reference

This list resource supports the following arguments:

* `name_regex` - (Optional, String) A regex string to filter key pairs by name.
* `resource_group_id` - (Optional, String) The ID of the resource group that the key pairs belong to.

Each result carries the identity attribute `key_pair_name`. When `include_resource = true` is set, the result also carries the resource attributes documented on the [alicloud_ecs_key_pair resource page](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/ecs_key_pair).
