---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_invocations"
sidebar_current: "docs-alicloud-datasource-ecs-invocations"
description: |-
  Provides a list of Ecs Invocations to the user.
---

# alicloud_ecs_invocations

This data source provides the Ecs Invocations of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.168.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_invocations" "ids" {
  ids = ["example-id"]
}
output "ecs_invocation_id_1" {
  value = try(data.alicloud_ecs_invocations.ids.invocations.0.id, null)
}
```

## Argument Reference

The following arguments are supported:

* `command_id` - (Optional, String) The execution ID of the command.
* `content_encoding` - (Optional, String) The encoding mode of the CommandContent and Output response parameters. Valid values: `PlainText`, `Base64`.
* `ids` - (Optional, Computed, List)  A list of Invocation IDs. When `ids` is specified, each invocation is queried one by one to fetch its command output, and the returned invocations follow the order of the given `ids`; `page_number` has no effect in this case.
* `invoke_status` - (Optional, String) The overall execution state of the command. The value of this parameter depends on the execution states on all the involved instances. Valid values: `Running`, `Finished`, `Failed`, `PartialFailed`, `Stopped`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `invocations` - A list of Ecs Invocations.

---

### `invocations`

The invocations supports the following attributes:

* `command_id` - (String) The ID of the command.
* `create_time` - (String) The creation time of the resource.
* `frequency` - (String) The schedule on which the recurring execution of the command takes place. For information about the value specifications, see [Cron expression](https://www.alibabacloud.com/help/en/elastic-compute-service/latest/cron-expression).
* `id` - (String) The ID of the Invocation.
* `invocation_id` - (String) The ID of the Invocation.
* `invocation_status` - (String) The overall execution state of the command. The value of this parameter depends on the execution states on all the involved instances.
* `command_type` - (String) The type of the command.
* `invoke_status` - (String) The overall execution state of the command.

  -> **NOTE:** We recommend that you ignore this parameter and check the value of the `invocation_status` response parameter for the overall execution state.
* `command_content` - (String) The Base64-encoded command content.
* `command_name` - (String) The name of the command.
* `parameters` - (String) The custom parameters in the command.
* `repeat_mode` - (String) Indicates the execution mode of the command.
* `timed` - (Bool) Indicates whether the commands are to be automatically run.
* `username` - (String) The username that was used to run the command on the instance.
* `invoke_instances` - Execute target instance set type.

---

### `invocations-invoke_instances`

The invoke_instances supports the following attributes:

* `creation_time` - (String) The start time of the execution.
* `update_time` - (String) The time when the execution state was updated.
* `finish_time` - (String) The end time of the execution.
* `invocation_status` - (String) The execution state on a single instance. Valid values: `Pending`, `Scheduled`, `Running`, `Success`, `Failed`, `Stopping`, `Stopped`, `PartialFailed`.
* `repeats` - (Int) The number of times that the command is run on the instance.
* `instance_id` - (String) The ID of the instance.
* `output` - (String) The output of the command.

  -> **NOTE:** The command output is returned only when the `ids` argument is specified. If you do not specify `ids`, the value of `output` is empty, because the ECS `DescribeInvocations` API returns the command output only for a query that specifies an `InvokeId`.
* `dropped` - (Int) The size of truncated and discarded text when the value of the Output response parameter exceeds 24 KB in size.
* `stop_time` - (String) The time when the command stopped being run on the instance. If you call the StopInvocation operation to manually stop the execution, the value is the time when you call the operation.
* `exit_code` - (Int) The exit code of the execution.
* `start_time` - (String) The time when the command started to be run on the instance.
* `error_info` - (String) Details about the reason why the command failed to be sent or run.
* `timed` - (Bool) Indicates whether the commands are to be automatically run.
* `error_code` - (String) The code that indicates why the command failed to be sent or run.
* `instance_invoke_status` - (String) The execution state on a single instance.

  -> **NOTE:** We recommend that you ignore this parameter and check the value of the `invocation_status` response parameter for the overall execution state.
