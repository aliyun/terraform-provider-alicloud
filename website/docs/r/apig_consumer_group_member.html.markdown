---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_group_member"
description: |-
  Manages one consumer's membership in an APIG consumer group.
---

# alicloud_apig_consumer_group_member

-> **NOTE:** Available since v2.8.0.

For information about adding a consumer to a group, see [BatchAddConsumerGroupConsumers](https://next.api.alibabacloud.com/document/APIG/2024-03-27/BatchAddConsumerGroupConsumers).

Destroying this resource removes only the membership. The group and consumer remain in place. Group authorizations may cease to apply to the removed consumer.

## Example Usage

```terraform
variable "consumer_group_id" { type = string }
variable "consumer_id" { type = string }

resource "alicloud_apig_consumer_group_member" "example" {
  consumer_group_id = var.consumer_group_id
  consumer_id       = var.consumer_id
}
```

## Argument Reference

* `consumer_group_id` - (Required, ForceNew) ID of the existing consumer group.
* `consumer_id` - (Required, ForceNew) ID of the existing consumer.

## Attributes Reference

* `id` - The membership identifier in the form `consumer_group_id/consumer_id`.

## Import

Import using both identifiers, with the group first.

```shell
$ terraform import alicloud_apig_consumer_group_member.example <consumer_group_id>/<consumer_id>
```
