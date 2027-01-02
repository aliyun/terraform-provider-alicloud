---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_cycle_task"
description: |-
  Provides a Alicloud Threat Detection Cycle Task resource.
---

# alicloud_threat_detection_cycle_task

Provides a Threat Detection Cycle Task resource.

Configure periodic tasks in Security Center.

For information about Threat Detection Cycle Task and how to use it, see [What is Cycle Task](https://next.api.alibabacloud.com/document/Sas/2018-12-03/CreateCycleTask).

-> **NOTE:** Available since v1.253.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_threat_detection_cycle_task&exampleId=ecd10f99-2187-ab0c-7cf9-b5a0567f5ff1bfe7f989&activeTab=example&spm=docs.r.threat_detection_cycle_task.0.ecd10f9921&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_threat_detection_cycle_task" "default" {
  target_end_time   = "6"
  task_type         = "VIRUS_VUL_SCHEDULE_SCAN"
  target_start_time = "0"
  source            = "console_batch"
  task_name         = "VIRUS_VUL_SCHEDULE_SCAN"
  first_date_str    = "1650556800000"
  period_unit       = "day"
  interval_period   = "7"
  param             = jsonencode({ "targetInfo" : [{ "type" : "groupId", "name" : "TI HOST", "target" : 10597 }, { "type" : "groupId", "name" : "expense HOST", "target" : 10597 }] })
  enable            = "1"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_threat_detection_cycle_task&spm=docs.r.threat_detection_cycle_task.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `enable` - (Required, Int) Whether to enable. Valid values:
  - `1`: On
  - `0`: Closed
* `first_date_str` - (Required, Int) First execution time.
* `interval_period` - (Required, Int) The interval between consecutive scan cycles. The unit is determined by `period_unit` (`day` or `hour`).
* `param` - (Optional, String) Extended information field.
* `period_unit` - (Required, String) Unit of scan cycle, value:
  - `day`: day.
  - `hour`: hours.
* `resource_directory_account_id` - (Optional, ForceNew, String, Available since v2.9.0) The ID of the member account in the resource directory (Alibaba Cloud account), as a canonical decimal integer string. You can call `DescribeMonitorAccounts` to obtain this value. The API does not return this value, so it is not refreshed from the remote resource. It is sent as the `ResourceDirectoryAccountId` request parameter for the create, read, update and delete operations so that a member-account-scoped task can be located. When this argument is omitted, the requests are sent without `ResourceDirectoryAccountId` and operate in the current account scope. Setting or changing this argument forces replacement.
* `source` - (Optional, String) Added the source of the task.
* `target_end_time` - (Required, Int) Task end time (hours).
* `target_start_time` - (Required, Int) Task start time (hours).
* `task_name` - (Required, ForceNew, String) The task name.
* `task_type` - (Required, ForceNew, String) The task type. Supported values:
  - `VIRUS_VUL_SCHEDULE_SCAN`: Scans for viruses.
  - `IMAGE_SCAN`: Image scan.
  - `EMG_VUL_SCHEDULE_SCAN`: Emergency vulnerability scanning.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Cycle Task.
* `delete` - (Defaults to 5 mins) Used when delete the Cycle Task.
* `update` - (Defaults to 5 mins) Used when update the Cycle Task.

## Import

Threat Detection Cycle Task can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_cycle_task.example <id>
```

For a task created with `resource_directory_account_id`, append the member account ID to the task ID separated by a colon:

```shell
$ terraform import alicloud_threat_detection_cycle_task.example <id>:<resource_directory_account_id>
```

Keep the same `resource_directory_account_id` value in the configuration after importing; changing or removing it forces replacement.
