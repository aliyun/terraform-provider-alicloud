---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_group_consumer"
description: |-
  Provides a Alicloud APIG Consumer Group Consumer resource.
---

# alicloud_apig_consumer_group_consumer

Provides a APIG Consumer Group Consumer resource.

Consumer Group Consumer.

For information about APIG Consumer Group Consumer and how to use it, see [What is Consumer Group Consumer](https://next.api.alibabacloud.com/document/APIG/2024-03-27/BatchAddConsumerGroupConsumers).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Creating the resource adds the consumer to the consumer group and destroying it removes the consumer from the group; the consumer and the consumer group themselves are not created or deleted. Adding a consumer that already belongs to the consumer group outside Terraform is refused instead of being silently taken over: adopt the existing membership with `terraform import` using the composite id `<consumer_group_id>:<consumer_id>` and apply again. A create whose batch-add response does not name the consumer in `successConsumerIds`, or whose write outcome is unknown, fails without recording state: adopt the membership with `terraform import` if it was created, or remove it on the server, and apply again. Removing a consumer that is no longer a member succeeds. The read-only attributes `name`, `description`, `enable` and `deploy_status` describe the consumer itself, and `join_timestamp` is the time when this membership was created.

-> **NOTE:** This resource manages membership only. To grant access to an authenticated route through the group, set `consumer_group_id` on `alicloud_apig_consumer_authorization_rule`. Removing the membership leaves the group grant and any direct consumer grants intact.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_consumer_group" "default" {
  name         = var.name
  description  = "consumer group for terraform example"
  gateway_type = "API"
}

resource "alicloud_apig_consumer" "default" {
  name         = var.name
  description  = "consumer for terraform example"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

resource "alicloud_apig_consumer_group_consumer" "default" {
  consumer_group_id = alicloud_apig_consumer_group.default.id
  consumer_id       = alicloud_apig_consumer.default.id
}
```

## Argument Reference

The following arguments are supported:

* `consumer_group_id` - (Required, ForceNew, String) The ID of the consumer group that the consumer belongs to. The value must be non-empty, must not contain whitespace, must not contain `/`, `?`, `#`, or `:`, and must not be `.` or `..`. The group must exist before the membership is created. Changes to this field trigger replacement.
* `consumer_id` - (Required, ForceNew, String) The ID of the consumer that joins the consumer group. The value must be non-empty, must not contain whitespace, must not contain `/`, `?`, `#`, or `:`, and must not be `.` or `..`. The consumer must exist before the membership is created. Changes to this field trigger replacement.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Consumer Group Consumer. The value is formatted as `<consumer_group_id>:<consumer_id>`.
* `name` - (String) The name of the consumer.
* `description` - (String) The description of the consumer.
* `enable` - (Bool) Whether the consumer is enabled.
* `deploy_status` - (String) The deployment status of the consumer. Valid values: `Processing`, `Failed`, `Success`. The value is empty when the service reports no deployment status for the consumer yet.
* `join_timestamp` - (Int) The time when the consumer joined the consumer group, in milliseconds.

## Import

APIG Consumer Group Consumer can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_consumer_group_consumer.example <consumer_group_id>:<consumer_id>
```

Import is the way to adopt a membership that already exists on the server: a create whose batch-add reports the consumer as already in the consumer group fails and points at this import form instead of taking the membership over.
