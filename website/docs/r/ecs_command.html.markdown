---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_command"
description: |-
  Provides a Alicloud ECS Command resource.
---

# alicloud_ecs_command

Provides a ECS Command resource.

For information about ECS Command and how to use it, see [What is Command](https://www.alibabacloud.com/help/en/doc-detail/64844.htm).

-> **NOTE:** Available since v1.116.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_command&exampleId=f456c891-22dc-232b-f26b-53addf27c3ce88600f71&activeTab=example&spm=docs.r.ecs_command.0.f456c89122&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_ecs_command" "example" {
  name            = "tf-example"
  command_content = "bHMK"
  description     = "For Terraform Test"
  type            = "RunShellScript"
  working_dir     = "/root"
}

```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_command&spm=docs.r.ecs_command.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `command_content` - (Required, ForceNew, String) The content of the command, which is a script of the type specified by `type` and must be Base64-encoded. The size cannot exceed 24 KB after Base64 encoding. When `enable_parameter` is set to `true`, you can reference custom parameters in the script as `{{name}}`. For example, `bHMK` is the Base64-encoded content of the `ls` command.
* `content_encoding` - (Optional, ForceNew, String, Available since v2.9.0) The encoding method of the command content. Valid values: `Base64`. Defaults to `Base64`. Changing this value forces a new resource to be created. This value is only used when the command is created and is not returned by the `DescribeCommands` API, so imported resources use the default value.
* `description` - (Optional, ForceNew, String) The description of command.
* `enable_parameter` - (Optional, ForceNew, Bool) Specifies whether to use custom parameters in the command to be created. Defaults to `false`.
* `name` - (Required, ForceNew, String) The name of the command, which supports all character sets. It can be up to 128 characters in length.
* `resource_group_id` - (Optional, Computed, String, Available since v2.9.0) The ID of the resource group to which the command belongs. The value must not be empty. If it is omitted, the command is created in the default resource group and the actual resource group ID is read back from the API. Changing this value moves the command to the specified resource group in place without recreating it, and the value is also read back when the command is imported. Removing this argument after it has been set keeps the current resource group instead of moving the command back to the default resource group.
* `timeout` - (Optional, ForceNew, Int) The timeout period that is specified for the command to be run on ECS instances. Unit: seconds. Defaults to `60`.
* `type` - (Required, ForceNew, String) The command type. Valid values: `RunBatScript`, `RunPowerShellScript` and `RunShellScript`.
* `working_dir` - (Optional, Computed, ForceNew, String) The execution path of the command in the ECS instance. The path can be up to 200 characters in length. If omitted when creating the command, the service default is used: `/root` for Linux instances and the directory where the Cloud Assistant Agent resides (for example, `C:\Windows\System32`) for Windows instances. When set to another directory, make sure that the directory exists on the ECS instance. Removing this argument from an existing resource, or setting it to an empty string, keeps the current value in the state instead of restoring the service default; returning to the service default requires recreating the resource. Changing this argument to another directory forces a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Command.

## Import

ECS Command can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_command.example <id>
```
