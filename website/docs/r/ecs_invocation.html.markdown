---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_invocation"
description: |-
  Provides a Alicloud ECS Invocation resource.
---

# alicloud_ecs_invocation

Provides a ECS Invocation resource.

For information about ECS Invocation and how to use it, see [What is Invocation](https://www.alibabacloud.com/help/en/elastic-compute-service/latest/invokecommand#t9958.html).

-> **NOTE:** Available since v1.168.0.

-> **NOTE:** `resource_tag` and `resource_group_id` are not returned by `DescribeInvocations` and are not restored during import. Configuring them again after importing the resource replaces the invocation and runs the command again. `oss_output_delivery` is restored when the API returns it.

-> **NOTE:** If the `instance_id` order recorded in the Terraform state differs from the configuration order, the first plan after upgrading may replace the invocation once. Subsequent plans are stable.

-> **NOTE:** A unique `ClientToken` is generated once per Create call and reused only by RPC retries of that call. Cross-process recovery of an unknown Create result is not guaranteed; replaying a new Create call may execute the command again.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ecs_invocation&exampleId=0d090da7-113e-6ee4-b252-280fa191487aba7eb907&activeTab=example&spm=docs.r.ecs_invocation.0.0d090da711&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}
data "alicloud_instance_types" "default" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  cpu_core_count       = 2
  memory_size          = 8
  instance_type_family = "ecs.g6"
}
data "alicloud_images" "default" {
  name_regex  = "^ubuntu_18.*64"
  most_recent = true
  owners      = "system"
}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}
resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = var.name
}
resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}
resource "alicloud_security_group_rule" "default" {
  type              = "ingress"
  ip_protocol       = "tcp"
  nic_type          = "intranet"
  policy            = "accept"
  port_range        = "22/22"
  priority          = 1
  security_group_id = alicloud_security_group.default.id
  cidr_ip           = "172.16.0.0/24"
}

resource "alicloud_instance" "default" {
  vswitch_id                 = alicloud_vswitch.default.id
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  system_disk_category       = "cloud_efficiency"
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = 5
  security_groups            = ["${alicloud_security_group.default.id}"]
  instance_name              = var.name
}

resource "alicloud_ecs_command" "default" {
  name             = var.name
  command_content  = "ZWNobyBoZWxsbyx7e25hbWV9fQ=="
  description      = "For Terraform Test"
  type             = "RunShellScript"
  working_dir      = "/root"
  enable_parameter = true
}

resource "alicloud_ecs_invocation" "default" {
  command_id  = alicloud_ecs_command.default.id
  instance_id = [alicloud_instance.default.id]
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_invocation&spm=docs.r.ecs_invocation.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `command_id` - (Required, ForceNew, String) The ID of the command.
* `instance_id` - (Optional, Computed, ForceNew, List) The list of instances on which to execute the command. You can specify up to 100 instance IDs. Exactly one of `instance_id` and `resource_tag` must be specified. Changing this value forces a new resource.
* `resource_tag` - (Optional, ForceNew, Set, Available since v2.9.0) The tags used to select the instances on which to execute the command. You can specify up to 10 tags. It conflicts with `instance_id`. See [`resource_tag`](#resource_tag) below.
* `resource_group_id` - (Optional, ForceNew, String, Available since v2.9.0) The ID of the resource group to which the instances must belong. When you specify this parameter, the instances specified by `instance_id` or matched by `resource_tag` must belong to this resource group. It must be non-empty when configured. Changing this value forces a new resource.
* `oss_output_delivery` - (Optional, Computed, ForceNew, String, Available since v2.9.0) The OSS delivery configuration of the command output. Format: `oss://${BucketName}/${Prefix}`. When omitted, the service-side setting is used and retained. It must be non-empty when configured. Changing this value forces a new resource.
* `working_dir` - (Optional, Computed, ForceNew, String, Available since v2.9.0) The directory in which the command runs on the ECS instance. The value is limited to 200 characters and must be non-empty when configured. If you do not specify this parameter, the working directory specified when the command was created is used and the service-returned value is retained. Changing this value forces a new resource.
* `repeat_mode` - (Optional, ForceNew, Computed, String) Specifies how to run the command. Valid values: `Once`, `Period`, `NextRebootOnly`, `EveryReboot`. The default value is `Once` when `frequency` is not specified. When `frequency` is specified, `Period` is used as the value of `repeat_mode` regardless of whether `repeat_mode` is specified.
* `timed` - (Optional, ForceNew, Computed, Deprecated, Bool) Specifies whether to periodically run the command. Defaults to `false`.

  -> **NOTE:** This parameter has been deprecated by the ECS API and no longer takes effect. To run a command periodically, set `repeat_mode` to `Period` and specify `frequency` instead. Existing configurations in which `timed` is set to `true` together with `frequency` are not affected because the command runs periodically as long as `frequency` is specified.
* `frequency` - (Optional, ForceNew, String) The schedule on which the recurring execution of the command takes place. Take note of the following items:
  - The interval between two consecutive executions must be 10 seconds or longer. The minimum interval cannot be less than the timeout period of the execution.
  - When you set `repeat_mode` to `Period`, you must specify `frequency`.
  - The value of the Frequency parameter is a cron expression. For more information, see [Cron expression](https://www.alibabacloud.com/help/en/elastic-compute-service/latest/cron-expression).
* `parameters` - (Optional, ForceNew, Map) The key-value pairs of custom parameters to be passed in when the custom parameter feature is enabled.  Number of custom parameters: 0 to 10.
* `username` - (Optional, ForceNew, Computed, String) The username that is used to run the command on the ECS instance.
  - For Linux instances, the root username is used.
  - For Windows instances, the System username is used.
  - You can also specify other usernames that already exist in the ECS instance to run the command. It is more secure to run Cloud Assistant commands as a regular user. For more information, see [Configure a regular user to run Cloud Assistant commands](https://www.alibabacloud.com/help/en/elastic-compute-service/latest/run-cloud-assistant-commands-as-a-regular-user).
* `windows_password_name` - (Optional, ForceNew, String) The name of the password used to run the command on a Windows instance.

---

### `resource_tag`

The `resource_tag` supports the following:

* `key` - (Optional, ForceNew, String, Available since v2.9.0) The key of the tag. It must be configured and cannot be an empty string when `resource_tag` is set, cannot start with `aliyun` or `acs:`, cannot contain `http://` or `https://`, and can contain up to 64 characters. Changing this value forces a new resource.
* `value` - (Optional, ForceNew, String, Available since v2.9.0) The value of the tag. When omitted, it is treated as an empty string. It can contain up to 128 characters and cannot contain `http://` or `https://`. Changing this value forces a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Invocation.
* `status` - (String) The status of the resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 mins) Used when create the ECS Invocation.
* `delete` - (Defaults to 1 mins) Used when stop the ECS Invocation.

## Import

ECS Invocation can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_invocation.example <id>
```
