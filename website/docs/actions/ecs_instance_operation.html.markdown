---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_instance_operation"
description: |-
  Provides an Alicloud ECS Instance Operation action.
---

# alicloud_ecs_instance_operation

Provides an ECS Instance Operation action. The action performs a power operation on an ECS instance and then waits for the instance to reach the expected status. The `operation` argument selects the underlying ECS API:

- `start` calls `StartInstance` and waits until the instance is `Running`.
- `stop` calls `StopInstance` and waits until the instance is `Stopped`.
- `reboot` calls `RebootInstance` and waits until the instance cycles back to `Running`.

After the operation is accepted, the action polls `DescribeInstanceAttribute` and returns only once the instance reaches the expected status. It performs a single power operation on an existing instance; it does not create, query, or delete instances, and it keeps no state.

For information about ECS instance power operations and how to use them, see [What is StartInstance](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/StartInstance), [What is StopInstance](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/StopInstance), [What is RebootInstance](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/RebootInstance) and [What is DescribeInstanceAttribute](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/DescribeInstanceAttribute).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Actions are imperative operations. Requires Terraform 1.14 or later. The action is one-shot without state or import. Each operation-specific argument applies to a single operation and is rejected when set on an inapplicable operation. A `reboot` on a `Running` instance cycles it through `Stopping`/`Starting` back to `Running`; the action waits for that cycle, so an instance that is already at the target status when the operation is issued can complete without an observable transition.

## Example Usage

Start an instance

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "instance_id" {
  description = "The ID of the ECS instance to start."
  type        = string
}

resource "terraform_data" "bootstrap" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ecs_instance_operation.start]
    }
  }
}

action "alicloud_ecs_instance_operation" "start" {
  config {
    instance_id = var.instance_id
    operation   = "start"
  }
}
```

Stop an instance in economical mode

```terraform
action "alicloud_ecs_instance_operation" "stop" {
  config {
    instance_id  = var.instance_id
    operation    = "stop"
    force_stop   = false
    stopped_mode = "StopCharging"
    confirm_stop = true
  }
}
```

Reboot an instance

```terraform
action "alicloud_ecs_instance_operation" "reboot" {
  config {
    instance_id = var.instance_id
    operation   = "reboot"
    force_stop  = true
  }
}
```

## Argument Reference

The following arguments are supported:

* `region_id` - (Optional, String) The ID of the region where the ECS instance exists. When omitted, the region configured in the provider is used. The request is sent to the provider's configured endpoint, so an explicit value must match the provider region.
* `instance_id` - (Required, String) The ID of the ECS instance the power operation is performed on.
* `operation` - (Required, String) The power operation to perform. Valid values: `start`, `stop` and `reboot`.
* `force_stop` - (Optional, Bool) Specifies whether to forcibly stop or reboot the instance. A forced operation is equivalent to a shutdown and may lose data. Applies to the `stop` and `reboot` operations only. When omitted, the API default (`false`) is used.
* `stopped_mode` - (Optional, String) The billing method of the instance after it is stopped. Valid values: `StopCharging` (economical mode) and `KeepCharging`. Applies to the `stop` operation only. When omitted, the account-level default applies.
* `confirm_stop` - (Optional, Bool) Specifies whether to release the instance in economical mode (`StopCharging`). Applies to the `stop` operation only. When omitted, the request carries no value.
* `init_local_disk` - (Optional, Bool) Specifies whether to restore the data of local disks to the initial state of the image when starting the instance. Applies to the `start` operation only. When omitted, the API default (`false`) is used.
* `dry_run` - (Optional, Bool) Specifies whether to perform only a dry run, without performing the actual request. When `true`, the API validates the parameters and the instance status but performs no operation, and the action does not wait for a status change. Defaults to `false`.
