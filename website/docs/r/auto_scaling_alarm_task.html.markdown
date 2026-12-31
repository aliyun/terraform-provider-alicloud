---
subcategory: "Auto Scaling"
layout: "alicloud"
page_title: "Alicloud: alicloud_auto_scaling_alarm_task"
description: |-
  Provides an Auto Scaling (ESS) alarm task resource.
---

# alicloud_auto_scaling_alarm_task

Provides an Auto Scaling (ESS) alarm task resource. An alarm task monitors a CloudMonitor metric of a scaling group and triggers the associated scaling rules when the alarm condition is met.

For information about Auto Scaling alarm tasks and how to use them, see [CreateAlarm](https://www.alibabacloud.com/help/en/auto-scaling/latest/createalarm).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** This resource manages the same alarm task objects as `alicloud_ess_alarm`. Use one of the two resources for a given alarm task; do not manage the same alarm task through both resources at the same time.

-> **NOTE:** On an existing alarm task, removing an optional argument during an in-place update keeps the current value instead of resetting it to the service default; the defaults listed below apply when the alarm task is created. Changing `scaling_group_id` or `metric_type` replaces the alarm task, and the replacement is a new task created from the configuration: optional arguments omitted from the configuration take their service defaults, so configure every value the new task should keep; replacing a `custom` alarm task without configuring `metric_type` and `group_id` is rejected at plan time instead of falling back to the defaults. The condition arguments are the exception: `metric_name` and `threshold` must be configured together, and removing `expressions`, converting an existing single-metric alarm task to `expressions`, or removing a configured `dimensions` key is rejected at plan time; destroy and recreate the alarm task to change the condition mode.

-> **NOTE:** An import keeps the imported `metric_type` and `enable` values. If your configuration omits them and the imported alarm differs from the intended values, set them explicitly after the import; changing `metric_type` destroys and recreates the alarm task. An imported multi-metric alarm that has only one expression cannot be represented, because `expressions` requires at least two conditions; recreate the alarm task or convert it to two conditions.

-> **NOTE:** Every alarm task needs a metric condition: configure either the `expressions` block (at least two expressions) or the single-metric arguments `metric_name` and `threshold` (with optional `period`, `statistics`, `comparison_operator` and `evaluation_count`). A configuration without any condition, or with only one of `metric_name` and `threshold`, is rejected at plan time.

## Example Usage

```terraform
resource "random_id" "default" {
  byte_length = 4
}

locals {
  name = "tf-example-alarm-${random_id.default.hex}"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = local.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
  vswitch_name = local.name
}

resource "alicloud_ess_scaling_group" "default" {
  min_size           = 0
  max_size           = 1
  scaling_group_name = local.name
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
}

resource "alicloud_ess_scaling_rule" "default" {
  scaling_rule_name = local.name
  scaling_group_id  = alicloud_ess_scaling_group.default.id
  adjustment_type   = "TotalCapacity"
  adjustment_value  = 1
  cooldown          = 60
}

resource "alicloud_auto_scaling_alarm_task" "default" {
  scaling_group_id    = alicloud_ess_scaling_group.default.id
  name                = local.name
  description         = "terraform example alarm task"
  alarm_actions       = [alicloud_ess_scaling_rule.default.ari]
  metric_name         = "CpuUtilization"
  threshold           = 80
  comparison_operator = ">="
  evaluation_count    = 3
}
```

## Argument Reference

The following arguments are supported:

* `scaling_group_id` - (Required, ForceNew, String) The ID of the scaling group to which the alarm task belongs. Changing this value destroys and recreates the alarm task as a new task created from the configuration, so optional arguments omitted from the configuration take their service defaults.
* `alarm_actions` - (Required, Set) The ARNs of the scaling rules that are triggered by the alarm task. The list contains `1` to `5` entries.
* `name` - (Optional, String) The name of the alarm task.
* `description` - (Optional, String) The description of the alarm task. The service cannot clear an existing description, so removing this argument in an in-place update keeps the current value; an empty string is rejected.
* `metric_type` - (Optional, ForceNew, String) The type of the monitored metric. Valid values: `system`, `custom`. The service applies `system` when the alarm task is created without this argument; an in-place update keeps the current value, while a replacement creates the new task from the configuration (replacing a `custom` alarm task without configuring `metric_type` is rejected at plan time). Changing this value destroys and recreates the alarm task.
* `metric_name` - (Optional, String) The name of the monitored metric. Required together with `threshold` for a single-metric alarm task; omit it when `expressions` is configured for a multi-metric alarm task.
* `period` - (Optional, Int) The period in seconds over which the metric is aggregated. Valid values: `15`, `60`, `120`, `300`, `900`. The value `15` is supported only for ECS scaling groups that monitor Agent metrics. The service applies `300` when omitted.
* `statistics` - (Optional, String) The statistic method. Valid values: `Average`, `Minimum`, `Maximum`. The service applies `Average` when omitted.
* `threshold` - (Optional, Float) The threshold that the metric statistics are compared against. Required together with `metric_name` for a single-metric alarm task.
* `comparison_operator` - (Optional, String) The operator that compares the metric statistics with the threshold. Valid values: `>=`, `<=`, `>`, `<`. The service applies `>=` when omitted.
* `evaluation_count` - (Optional, Int) The number of times the threshold expression must be met before the scaling rule is triggered. The service applies `3` when omitted.
* `group_id` - (Optional, Int) The ID of the CloudMonitor application group that owns the custom metric. Required when `metric_type` is `custom`; configuring it for a new or changed `system` alarm task is rejected at plan time because the service derives the group from the scaling group, while an unchanged value imported from state is accepted. DescribeAlarms returns it as the `groupId` dimension, so the value is read back and is populated by an import. Removing this argument in an in-place update keeps the current value; configure it again when replacing a custom alarm task.
* `effective` - (Optional, String) The time period during which the alarm task takes effect, in Cron expression format. The service applies `* * * * * ?` when omitted. The applied value is read back from the `Effective` field of the alarm task (`DescribeAlarms`) response; if the response omits it, Terraform keeps the configured value and cannot detect changes made outside Terraform.
* `dimensions` - (Optional, Map) The dimensions of the monitored metric, as a map from dimension key to dimension value. The keys `userId`, `groupId`, `user_id` and `scaling_group` are filled by the system and must not be configured; they are filtered from the state, so Terraform does not report them as differences. For `metric_type = custom`, configure the dimensions of the reported custom metric: at least one dimension is required and the keys must match the dimensions reported to CloudMonitor for that metric. The response spells the system keys in camelCase. The map contains at most `5` entries. Omitting this argument in an in-place update keeps the current value; removing a key that exists in state, including setting an empty map, is rejected at plan time because the service cannot clear existing dimensions.
* `expressions` - (Set) The conditions of a multi-metric alarm rule. Configure at least `2` and at most `10` expressions to create a multi-metric alarm task; for a single condition use the top-level metric arguments instead. Do not configure `metric_name`, `period`, `statistics`, `threshold` or `comparison_operator` together with this block. The API cannot clear the conditions of an existing multi-metric alarm task, so removing this block is rejected at plan time: destroy and recreate the alarm task to remove the expressions. Converting an existing single-metric alarm task to a multi-metric alarm task in place is also rejected at plan time; destroy and recreate the alarm task to switch to `expressions`. See [`expressions`](#expressions) below.
* `expressions_logic_operator` - (Optional, String) The logical relationship between the conditions of a multi-metric alarm rule. Valid values: `&&` (all conditions must be met), `||` (any condition can trigger the alarm). The service applies `&&` when omitted. Configure it only together with the `expressions` block; setting a new or changed value without `expressions` is rejected at plan time, while an unchanged value imported from state is accepted.
* `enable` - (Optional, Bool) Whether the alarm task is enabled. The service creates the alarm task enabled when this argument is omitted; an in-place update keeps the current value.

---

### `expressions`

The `expressions` block supports the following:

* `metric_name` - (Required, String) The metric name of the multi-metric alarm rule.
* `comparison_operator` - (Required, String) The operator that compares the metric statistics with the threshold. Valid values: `>=`, `<=`, `>`, `<`.
* `period` - (Required, Int) The period in seconds over which the metric is aggregated. Valid values: `15`, `60`, `120`, `300`, `900`. The value `15` is supported only for ECS scaling groups that monitor Agent metrics.
* `statistics` - (Required, String) The statistic method. Valid values: `Average`, `Minimum`, `Maximum`.
* `threshold` - (Required, Float) The threshold of the metric.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the alarm task.
* `alarm_trigger_state` - The trigger state of the alarm task. Valid values: `ALARM`, `OK`, `INSUFFICIENT_DATA`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the alarm task.
* `update` - (Defaults to 10 mins) Used when update the alarm task.
* `delete` - (Defaults to 10 mins) Used when delete the alarm task.

## Import

Auto Scaling alarm tasks can be imported using the id, e.g.

```shell
$ terraform import alicloud_auto_scaling_alarm_task.example <alarm_task_id>
```
