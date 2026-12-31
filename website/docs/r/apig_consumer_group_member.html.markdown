---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_group_member"
description: |-
  Manages one consumer's membership in an APIG consumer group.
---

# alicloud_apig_consumer_group_member

-> **NOTE:** Available since v2.10.0 (pending release).

For information about adding a consumer to a group, see [BatchAddConsumerGroupConsumers](https://next.api.alibabacloud.com/document/APIG/2024-03-27/BatchAddConsumerGroupConsumers).

Destroying this resource removes only the membership. The group and consumer remain in place. Group authorizations may cease to apply to the removed consumer.

## Example Usage

Use IDs from existing resources:

```terraform
variable "consumer_group_id" { type = string }
variable "consumer_id" { type = string }

resource "alicloud_apig_consumer_group_member" "example" {
  consumer_group_id = var.consumer_group_id
  consumer_id       = var.consumer_id
}
```

When Terraform also manages the consumer and group, reference their IDs directly.
The consumer and group must have the same gateway type.

```terraform
resource "alicloud_apig_consumer_group" "example" {
  name         = "terraform-example-group"
  gateway_type = "AI"
}

resource "alicloud_apig_consumer" "example" {
  name         = "terraform-example-consumer"
  gateway_type = "AI"

  apikey_identity_config {
    type = "Apikey"
    apikey_sources {
      source = "Default"
    }
    credentials {
      generate_mode = "System"
    }
  }
}

resource "alicloud_apig_consumer_group_member" "managed" {
  consumer_group_id = alicloud_apig_consumer_group.example.id
  consumer_id       = alicloud_apig_consumer.example.id
}
```

## Argument Reference

* `consumer_group_id` - (Required, ForceNew) ID of the existing consumer group.
* `consumer_id` - (Required, ForceNew) ID of the existing consumer.

## Attributes Reference

* `id` - The membership identifier in the form `consumer_group_id/consumer_id`.

## Import

Import an existing membership using both identifiers, with the group first. Each ID must start with a letter or digit and contain 1 to 128 letters, digits, periods, underscores or hyphens.

```shell
$ terraform import alicloud_apig_consumer_group_member.example <consumer_group_id>/<consumer_id>
```
