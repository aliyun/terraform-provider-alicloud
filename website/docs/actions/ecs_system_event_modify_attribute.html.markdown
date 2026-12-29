---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_system_event_modify_attribute"
description: |-
  Provides an Alicloud ECS System Event Modify Attribute action.
---

# alicloud_ecs_system_event_modify_attribute

Provides an ECS System Event Modify Attribute action. The action changes the planned execution time (`NotBefore`) of a scheduled ECS system event. It modifies an existing planned maintenance event in place; it does not create, query, or delete events, and it keeps no state.

For information about ECS System Event Modify Attribute and how to use it, see [What is ModifySystemEventAttribute](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/ModifySystemEventAttribute).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Actions are imperative operations. Requires Terraform 1.14 or later. Only system events in the `Scheduled` state can be modified, `not_before` cannot be earlier than the current time or later than the initial planned execution time of the event, and the action is one-shot without state or import.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "event_id" {
  description = "The ID of the scheduled ECS system event to reschedule."
  type        = string
}

variable "instance_id" {
  description = "The ID of the ECS instance affected by the scheduled ECS system event."
  type        = string
}

variable "not_before" {
  description = "The new planned execution time in ISO 8601 UTC format, between the current time and the initial planned execution time of the event."
  type        = string
}

resource "terraform_data" "reschedule" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ecs_system_event_modify_attribute.reschedule]
    }
  }
}

action "alicloud_ecs_system_event_modify_attribute" "reschedule" {
  config {
    event_id    = var.event_id
    instance_id = var.instance_id
    not_before  = var.not_before
  }
}
```

## Argument Reference

The following arguments are supported:

* `region_id` - (Optional, String) The ID of the region where the scheduled system event exists. When omitted, the region configured in the provider is used. The request is sent to the provider's configured endpoint, so an explicit value must match the provider region.
* `event_id` - (Required, String) The ID of the scheduled system event whose planned execution time is modified. Only events in the `Scheduled` state can be modified.
* `instance_id` - (Required, String) The ID of the ECS instance affected by the scheduled system event.
* `not_before` - (Required, String) The new planned execution time of the system event, in ISO 8601 UTC format `yyyy-MM-ddTHH:mm:ssZ`. It cannot be earlier than the current time or later than the initial planned execution time of the event.
