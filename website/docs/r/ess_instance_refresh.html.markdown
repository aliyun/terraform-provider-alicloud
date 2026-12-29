---
subcategory: "Auto Scaling"
layout: "alicloud"
page_title: "Alicloud: alicloud_ess_instance_refresh"
description: |-
  Provides a ESS instance refresh resource.
---

# alicloud_ess_instance_refresh

Provides a ESS instance refresh resource.

For information about ess instance refresh, see [StartInstanceRefresh](https://www.alibabacloud.com/help/en/auto-scaling/developer-reference/api-startinstancerefresh).

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ess_instance_refresh&exampleId=36c0c7b1-51ca-80c7-4692-88ba02e441a3e4680173&activeTab=example&spm=docs.r.ess_instance_refresh.0.36c0c7b151&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}
variable "name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

locals {
  name = "${var.name}-${random_integer.default.result}"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = local.name
  cidr_block = "172.16.0.0/16"
}
data "alicloud_instance_types" "default1" {
  availability_zone = data.alicloud_zones.default.zones.0.id
  image_id          = data.alicloud_images.default1.images[0].id
}
resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = local.name
}

resource "alicloud_security_group" "default" {
  security_group_name = local.name
  vpc_id              = alicloud_vpc.default.id
}
data "alicloud_images" "default1" {
  name_regex  = "^ubuntu_[0-9]+_[0-9]+_x64_20G_alibase"
  most_recent = true
  owners      = "system"
}
data "alicloud_images" "default2" {
  name_regex  = "^aliyun_3_x64_20G_(pro_)?alibase"
  most_recent = true
  owners      = "system"
}
resource "alicloud_ess_scaling_group" "default" {
  min_size           = 0
  max_size           = 10
  scaling_group_name = local.name
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
  desired_capacity   = 1
}

resource "alicloud_ess_scaling_configuration" "default" {
  scaling_group_id  = alicloud_ess_scaling_group.default.id
  image_id          = data.alicloud_images.default1.images[0].id
  instance_type     = data.alicloud_instance_types.default1.instance_types.0.id
  security_group_id = alicloud_security_group.default.id
  force_delete      = true
  active            = true
  enable            = true
}

resource "alicloud_ess_instance_refresh" "default" {
  scaling_group_id               = alicloud_ess_scaling_configuration.default.scaling_group_id
  desired_configuration_image_id = data.alicloud_images.default2.images.0.id
  min_healthy_percentage         = 90
  max_healthy_percentage         = 150
  checkpoint_pause_time          = 60
  skip_matching                  = false
  checkpoints {
    percentage = 100
  }
}
```

### Deleting `alicloud_ess_instance_refresh` or removing it from your configuration

The `alicloud_ess_instance_refresh` resource allows you to manage  `status = "RollbackInProgress"`  instance refresh, but Terraform cannot destroy it.
Deleting will remove it from your state file and management, but will not destroy the Instance Refresh.
You can resume managing the instance refresh via the AlibabaCloud Console.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ess_instance_refresh&spm=docs.r.ess_instance_refresh.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `scaling_group_id` - (Required, ForceNew, String) The ID of the scaling group.
* `min_healthy_percentage` - (Optional, ForceNew, Computed, Int) The percentage of instances that must be healthy in the scaling group during the instance refresh. The value is a percentage of the scaling group's capacity.
* `max_healthy_percentage` - (Optional, ForceNew, Computed, Int) The percentage by which the number of instances in the scaling group can exceed the group's capacity during the instance refresh.
* `desired_configuration_image_id` - (Optional, ForceNew, String) The ID of the image file. This is the image resource used for automatic instance creation.
* `desired_configuration_launch_template_id` - (Optional, ForceNew, String) The ID of the launch template. The scaling group uses this template to obtain launch configuration information.
* `desired_configuration_launch_template_version` - (Optional, ForceNew, String) The version of the launch template.
* `desired_configuration_launch_template_overrides` - (Optional, ForceNew, List) The instance type information in the launch template overrides. See [`desired_configuration_launch_template_overrides`](#desired_configuration_launch_template_overrides) below for details.
* `desired_configuration_containers` - (Optional, ForceNew, List) The list of containers in the instance. See [`desired_configuration_containers`](#desired_configuration_containers) below for details.
* `skip_matching` - (Optional, ForceNew, Computed, Bool) Indicates whether to skip instances that match the desired configuration.
* `status` - (Optional, Computed, String) The current status of the instance refresh task reported by the service. Possible values:
  - `Pending`: The instance refresh task is created and waiting to be scheduled.
  - `InProgress`: The instance refresh task is in progress.
  - `Paused`: The instance refresh task is paused.
  - `CheckpointPause`: The task is paused because it has reached a checkpoint (`Checkpoint.Percentage`).
  - `Failed`: The instance refresh task failed.
  - `Successful`: The instance refresh task was successful.
  - `Cancelling`: The instance refresh task is being canceled.
  - `Cancelled`: The instance refresh task is canceled.
  - `RollbackInProgress`: The instance refresh task is being rolled back.
  - `RollbackSuccessful`: The instance refresh task was rolled back successfully.
  - `RollbackFailed`: The rollback of the instance refresh task failed.
  `status` is a read-only observation reported by the service. Non-legacy values (observation values and unknown or differently-spelled values) are ignored during planning: they do not trigger an action and do not produce a diff. For backward compatibility, changing `status` to `Cancelled` or `RollbackSuccessful` on an existing task still plans a diff and requests a cancel or rollback; the service rejects the request when the current task state does not allow the action. A legacy request whose wait fails while the task is still pending restores the previous `status` value in state so that the next apply retries it. When the task has already reached the requested legacy status the request is consumed; when the task ends in a different state, the legacy configuration keeps planning a diff and re-sends the request on every apply (the service rejects it when the task state does not allow the action), so migrate legacy `status` configurations to `action`. When `action` is configured in the same configuration, `action` takes precedence and `status` is ignored during planning. Use `action` for all new action requests.
* `action` - (Optional, String, Available since v2.9.0) A one-shot command applied when an existing refresh task is updated. Valid values are `Cancel`, `Rollback`, `Suspend`, and `Resume`: `Cancel` cancels the task, `Rollback` rolls the task back, `Suspend` suspends a task that is in progress, and `Resume` resumes a paused task. When `action` is configured, it takes precedence over legacy `status` values. The value is preserved in state after a successful apply and is not re-executed when `status` later changes; set it, then change it to another value or remove it before setting it again to perform the action again. The previous `action` value is kept in state so that re-applying the same configuration sends the action again when the request fails with an authorization, credential, parameter, throttling, or local client error, when the request is canceled, when the request times out or fails transiently and the task is still pending or its status cannot be confirmed, or when a business rejection is observed and the task status cannot be confirmed. When the task reaches the requested target or a non-failure terminal state (`Successful`, `Cancelled`, or `RollbackSuccessful`) after a successful request, a timeout, or a wait, the command is consumed and the refreshed state is kept instead of resending it; an explicit terminal failure (`Failed` or `RollbackFailed`) is reported as an error and consumes the command. A deterministic non-retryable business rejection (an error response or an HTTP 200 business rejection, other than an authorization, credential, parameter, or transient conflict error) is reported as an error: it is treated as success and the command is consumed when the refreshed task is already in the requested target status; when the observed task is still pending, the command is consumed and the error is reported instead of resending the rejected action; when the observed task is in a terminal state (`Successful`, `Failed`, `Cancelled`, `RollbackSuccessful`, or `RollbackFailed`), a fresh command is kept in state so re-applying the same configuration reports the rejection and requests the action again (the service rejects it while the task remains final), while a retry of the same action that was already sent by a previous apply whose update wait timed out while the task was pending (recorded in `unconfirmed_action`) is consumed and `unconfirmed_action` is cleared so the same configuration converges instead of resending forever. Transient ESS conflict responses such as `InvalidOperation.Conflict`, `IDEMPOTENCE_PROCESSING`, and `LastActivity.NotFinished` are retried within the `timeouts.update` budget. The wait is bounded by the resource `timeouts` `update` budget. Setting `action` when the resource is created does not trigger an action. The service does not return `action`, so after an import it is empty; setting it on a later apply triggers the corresponding action once. A task that is being rolled back cannot be suspended or cancelled. A task in a final state (`Successful`, `Failed`, `Cancelled`, `RollbackSuccessful`, or `RollbackFailed`) cannot be acted on again.
* `checkpoints` - (Optional, ForceNew, List) The checkpoints for the refresh task. The task automatically pauses for the duration specified by CheckpointPauseTime when the percentage of new instances reaches a specified value. See [`checkpoints`](#checkpoints) below for details.
* `checkpoint_pause_time` - (Optional, ForceNew, Computed, Int) The duration of the pause when the task reaches a checkpoint. Unit: minutes.

---

### `desired_configuration_launch_template_overrides`

The desired_configuration_launch_template_overrides supports the following:

* `instance_type` - (Optional, String) The specified instance type, which overwrites the instance type in the launch template.

---

### `desired_configuration_containers`

The desired_configuration_containers supports the following:

* `name` - (Optional, ForceNew, String) The custom name of the container.
* `image` - (Optional, ForceNew, String) The container image.
* `commands` - (Optional, ForceNew, List) The container startup command.
* `args` - (Optional, ForceNew, List) The arguments for the container startup command.
* `environment_vars` - (Optional, ForceNew, List) Information about the environment variables. See [`environment_vars`](#desired_configuration_containers-environment_vars) below for details.

---

### `checkpoints`

The checkpoints supports the following:

* `percentage` - (Optional, Int) The percentage of new instances out of the total instances in the scaling group. The task automatically pauses when this percentage is reached.

---

### `desired_configuration_containers-environment_vars`

The environment_vars supports the following:

* `key` - (Optional, String) The name of the environment variable.
* `value` - (Optional, Computed, String) The value of the environment variable.
* `field_ref_field_path` - (Optional, String) This parameter is not available for use.

## Attributes Reference

The following attributes are exported:

* `id` - The instance refresh ID.
* `unconfirmed_action` - (Computed, String, Available since v2.9.0) The one-shot action request that was sent in an earlier apply but whose update wait timed out while the task was still pending. It is cleared once the action is confirmed, consumed, or reported after a rejected retry.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `update` - (Defaults to 20 mins) Used when sending an instance refresh action and waiting for the task to reach the requested target or a terminal state. (Available since v2.9.0)

## Import

ESS instance refresh can be imported using the composite id `scaling_group_id:instance_refresh_task_id`, e.g.

```shell
$ terraform import alicloud_ess_instance_refresh.example sg-abc123456:ir-abc123456
```
