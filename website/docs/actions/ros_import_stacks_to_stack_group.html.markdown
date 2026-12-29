---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_import_stacks_to_stack_group"
description: |-
  Provides an Alicloud ROS Import Stacks To Stack Group action.
---

# alicloud_ros_import_stacks_to_stack_group

Provides a ROS Import Stacks To Stack Group action. The action imports existing resource stacks from other accounts into an existing ROS stack group. It triggers an import operation on a stack group that already exists; it does not create, query, or delete stack groups, and it keeps no state.

For information about ROS Import Stacks To Stack Group and how to use it, see [What is ImportStacksToStackGroup](https://next.api.alibabacloud.com/document/ROS/2019-09-10/ImportStacksToStackGroup).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Actions are imperative operations. Requires Terraform 1.14 or later. The import is one-shot and asynchronous, and the action is not importable: after the action completes, the import operation continues in ROS. The `RequestId` and `OperationId` are printed in the action progress output and are not stored in Terraform state. Query the progress of the operation with `GetStackGroupOperation` using the operation ID, or with `ListStackGroupOperations` using the stack group name.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "stack_group_name" {
  description = "The name of the existing ROS stack group that the resource stacks are imported into."
  type        = string
}

variable "stack_arns" {
  description = "The ARNs of the existing resource stacks in other accounts, in the format acs:ros:<RegionId>:<AccountId>:stack/<StackId>."
  type        = list(string)
}

resource "terraform_data" "import" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ros_import_stacks_to_stack_group.import]
    }
  }
}

action "alicloud_ros_import_stacks_to_stack_group" "import" {
  config {
    stack_group_name = var.stack_group_name
    stack_arns       = var.stack_arns
  }
}
```

Advanced Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "stack_group_name" {
  description = "The name of the existing ROS stack group that the resource stacks are imported into."
  type        = string
}

variable "stack_arns" {
  description = "The ARNs of the existing resource stacks in other accounts, in the format acs:ros:<RegionId>:<AccountId>:stack/<StackId>."
  type        = list(string)
}

variable "resource_directory_folder_ids" {
  description = "The IDs of the resource directory folders that contain the resource stacks to import."
  type        = list(string)
  default     = []
}

variable "client_token" {
  description = "A globally unique idempotency token for the import request. Use a new token for each distinct import and reuse a token only when retrying the same request."
  type        = string
}

resource "terraform_data" "import" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_ros_import_stacks_to_stack_group.import]
    }
  }
}

action "alicloud_ros_import_stacks_to_stack_group" "import" {
  config {
    stack_group_name              = var.stack_group_name
    stack_arns                    = var.stack_arns
    resource_directory_folder_ids = var.resource_directory_folder_ids
    client_token                  = var.client_token
    operation_description         = "Import existing stacks into the stack group"

    operation_preferences {
      failure_tolerance_count = 1
      max_concurrent_count    = 2
      region_concurrency_type = "PARALLEL"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

* `region_id` - (Optional, String) The ID of the region where the stack group exists. When omitted, the region configured in the provider is used. The request is sent to the provider's configured endpoint, so an explicit value must match the provider region.
* `stack_group_name` - (Required, String) The name of the existing stack group that the resource stacks are imported into. The name is unique within a region and can be up to 255 characters, starting with a digit or letter and containing digits, letters, hyphens (`-`), or underscores (`_`).
* `stack_arns` - (Required, List) The ARNs of the existing resource stacks to import into the stack group, in the format `acs:ros:<RegionId>:<AccountId>:stack/<StackId>`. Between 1 and 10 stack ARNs can be imported in one action.
* `resource_directory_folder_ids` - (Optional, List) The IDs of the resource directory folders that contain the resource stacks to import. At most 10 folder IDs can be specified. When omitted, the request carries no folder IDs.
* `client_token` - (Optional, String) The idempotency token of the request. It must be globally unique and can be up to 64 characters containing letters, digits, hyphens (`-`), and underscores (`_`). When set, repeating the action with the same token is idempotent. When omitted, the request carries no idempotency token and repeated invocations are not deduplicated.
* `operation_description` - (Optional, String) The description of the import operation. When omitted, the request carries no operation description.
* `operation_preferences` - (Object) The preferences that control how the import operation is performed across multiple accounts and regions. See [`operation_preferences`](#operation_preferences) below.

---

### `operation_preferences`

The `operation_preferences` supports the following:

* `failure_tolerance_count` - (Optional, Int) The number of accounts in which resource stacks can fail in each region before the operation stops in that region. If the operation stops in one region, it does not continue in other regions. Range: `0` to `20`. Defaults to `0`. Cannot be specified together with `failure_tolerance_percentage`.
* `failure_tolerance_percentage` - (Optional, Int) The percentage of accounts in which resource stacks can fail in each region before the operation stops in that region. Range: `0` to `100`. Defaults to `0`. Cannot be specified together with `failure_tolerance_count`.
* `max_concurrent_count` - (Optional, Int) The maximum number of accounts in which resource stacks can be deployed concurrently in each region. Range: `1` to `20`. Defaults to `1`. Cannot be specified together with `max_concurrent_percentage`.
* `max_concurrent_percentage` - (Optional, Int) The maximum percentage of accounts in which resource stacks can be deployed concurrently in each region. Range: `1` to `100`. Defaults to `1`. Cannot be specified together with `max_concurrent_count`.
* `region_concurrency_type` - (Optional, String) The concurrency type for regions. Valid values: `SEQUENTIAL` and `PARALLEL`. Defaults to `SEQUENTIAL`.
