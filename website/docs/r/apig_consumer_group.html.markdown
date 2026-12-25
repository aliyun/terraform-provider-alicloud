---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_group"
description: |-
  Provides a Alicloud APIG Consumer Group resource.
---

# alicloud_apig_consumer_group

Provides a APIG Consumer Group resource.

Consumer Group.

For information about APIG Consumer Group and how to use it, see [What is Consumer Group](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateConsumerGroup).

-> **NOTE:** Available since v2.5.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-consumer-group"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_consumer_group" "default" {
  name         = var.name
  description  = "consumer group for terraform example"
  gateway_type = "API"
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Optional, Computed, String) The consumer group description. Once set it cannot be cleared: removing `description` from the configuration keeps the current remote value.
* `gateway_type` - (Required, ForceNew, String) The type of the gateway. Valid values: `API`, `AI`. `CreateConsumerGroup` rejects the request when this field is omitted.
* `name` - (Required, String) The consumer group name.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Consumer Group. The value is the consumer group ID.
* `consumer_group_id` - The consumer group ID.
* `consumer_count` - The number of consumers in the consumer group.
* `create_timestamp` - The creation timestamp of the consumer group.
* `update_timestamp` - The update timestamp of the consumer group.

## Import

APIG Consumer Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_consumer_group.example <consumer_group_id>
```
