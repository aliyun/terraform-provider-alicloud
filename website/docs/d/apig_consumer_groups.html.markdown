---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_groups"
sidebar_current: "docs-alicloud-datasource-apig-consumergroups"
description: |-
  Provides a list of Apig Consumer Groups owned by an Alibaba Cloud account.
---

# alicloud_apig_consumer_groups

This data source provides Apig Consumer Group available to the user.[What is Consumer Group](https://next.api.alibabacloud.com/document/APIG/2024-03-27/ListConsumerGroups)

-> **NOTE:** Available since v2.5.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example-consumer-groups-ds"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

# The example is self-contained: it creates the consumer group it queries.
resource "alicloud_apig_consumer_group" "default" {
  name         = var.name
  description  = "consumer group for terraform example"
  gateway_type = "API"
}

data "alicloud_apig_consumer_groups" "default" {
  ids          = [alicloud_apig_consumer_group.default.consumer_group_id]
  name_regex   = "^${var.name}$"
  gateway_type = "API"
}

output "first_consumer_group_id" {
  value = data.alicloud_apig_consumer_groups.default.groups.0.consumer_group_id
}
```

## Argument Reference

The following arguments are supported:
* `ids` - (Optional, Computed) A list of Consumer Group IDs.
* `name_regex` - (Optional) A regex string to filter results by consumer group name.
* `name_like` - (Optional) The fuzzy name of the consumer group to query.
* `gateway_type` - (Required) The type of the gateway. Valid values: `API`, `AI`. The ListConsumerGroups API requires this parameter.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `ids` - A list of Consumer Group IDs.
* `names` - A list of Consumer Group names.
* `groups` - A list of Consumer Group Entries. Each element contains the following attributes:
  * `id` - The ID of the Consumer Group.
  * `consumer_group_id` - The consumer group ID.
  * `name` - The consumer group name.
  * `description` - The consumer group description.
  * `gateway_type` - The type of the gateway.
  * `consumer_count` - The number of consumers in the consumer group.
  * `create_timestamp` - The creation timestamp of the consumer group.
