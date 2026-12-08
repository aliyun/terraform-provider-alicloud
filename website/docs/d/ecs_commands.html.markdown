---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_commands"
sidebar_current: "docs-alicloud-datasource-ecs-commands"
description: |-
  Provides a list of Ecs Commands to the user.
---

# alicloud_ecs_commands

This data source provides the Ecs Commands of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.116.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_commands" "example" {
  ids        = ["E2RY53-xxxx"]
  name_regex = "tf-testAcc"
}

output "first_ecs_command_id" {
  value = data.alicloud_ecs_commands.example.commands.0.id
}
```

## Argument Reference

The following arguments are supported:

* `content_encoding` - (Optional, String) The Base64-encoded content of the command.
* `description` - (Optional, String) The description of command.
* `ids` - (Optional, Computed, List)  A list of Command IDs.
* `name` - (Optional, String) The name of the command.
* `name_regex` - (Optional, String) A regex string to filter results by Command name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `command_provider` - (Optional, String) Public order provider.
* `type` - (Optional, String) The command type. Valid Values: `RunBatScript`, `RunPowerShellScript` and `RunShellScript`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Command names.
* `commands` - A list of Ecs Commands.

---

### `commands`

The commands supports the following attributes:

* `command_content` - (String) The Base64-encoded content of the command.
* `command_id` - (String) The ID of the Command.
* `description` - (String) The description of command.
* `enable_parameter` - (Bool) Specifies whether to use custom parameters in the command to be created.
* `id` - (String) The ID of the Command.
* `name` - (String) The name of the command
* `parameter_names` - (List) A list of custom parameter names which are parsed from the command content specified when the command was being created.
* `timeout` - (Int) The timeout period that is specified for the command to be run on ECS instances.
* `type` - (String) The command type.
* `working_dir` - (String) The execution path of the command in the ECS instance.
