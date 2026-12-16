---
subcategory: "Auto Scaling"
layout: "alicloud"
page_title: "Alicloud: alicloud_ess_scaling_rules"
sidebar_current: "docs-alicloud_ess_scaling_rules"
description: |-
    Provides a list of scaling rules available to the user.
---

# alicloud_ess_scaling_rules

This data source provides available scaling rule resources.

-> **NOTE:** Available since v1.39.0

## Example Usage

```terraform
variable "name" {
  default = "terraform-ex"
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

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = local.name
}

resource "alicloud_ess_scaling_group" "default" {
  min_size           = 1
  max_size           = 1
  scaling_group_name = local.name
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
}

resource "alicloud_ess_scaling_rule" "default" {
  scaling_group_id  = alicloud_ess_scaling_group.default.id
  scaling_rule_name = local.name
  adjustment_type   = "PercentChangeInCapacity"
  adjustment_value  = 1
}


data "alicloud_ess_scaling_rules" "scalingrules_ds" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  ids              = [alicloud_ess_scaling_rule.default.id]
  name_regex       = local.name
}

output "first_scaling_rule" {
  value = data.alicloud_ess_scaling_rules.scalingrules_ds.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `scaling_group_id` - (Optional, String) Scaling group id the scaling rules belong to.
* `type` - (Optional, String) The type of the scaling rule. Supported values:
  - `SimpleScalingRule`: Simple scaling rule.
  - `TargetTrackingScalingRule`: Target tracking scaling rule.
  - `StepScalingRule`: Step scaling rule.
  - `PredictiveScalingRule`: Predictive scaling rule.
* `name_regex` - (Optional, String) A regex string to filter resulting scaling rules by name.
* `ids` - (Optional, Computed, List) A list of scaling rule IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of scaling rule ids.
* `names` - (List) A list of scaling rule names.
* `rules` - A list of scaling rules.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) ID of the scaling rule.
* `scaling_group_id` - (String) ID of the scaling group.
* `name` - (String) Name of the scaling rule.
* `type` - (String) Type of the scaling rule.
* `cooldown` - (Int) Cooldown time of the scaling rule.
* `adjustment_type` - (String) Adjustment type of the scaling rule.
* `adjustment_value` - (Int) Adjustment value of the scaling rule.
* `min_adjustment_magnitude` - (Int) Min adjustment magnitude of scaling rule.
* `scaling_rule_ari` - (String) Ari of scaling rule.
* `initial_max_size` - (Int, Available since v1.242.0) The maximum number of ECS instances that can be added to the scaling group.
* `predictive_value_behavior` - (String, Available since v1.242.0) The action on the predicted maximum value.
* `predictive_scaling_mode` - (String, Available since v1.242.0) The mode of the predictive scaling rule.
* `predictive_value_buffer` - (Int, Available since v1.242.0) The ratio based on which the predicted value is increased if you set `predictive_value_behavior` to PredictiveValueOverrideMaxWithBuffer. If the predicted value that is increased by this ratio is greater than the initial maximum capacity, the increased value is used as the maximum value for prediction tasks.
* `predictive_task_buffer_time` - (Int, Available since v1.242.0) The amount of buffer time before the prediction task is executed. By default, all prediction tasks that are automatically created by a predictive scaling rule are executed on the hour. You can set a buffer time to execute prediction tasks and prepare resources in advance.
* `target_value` - (Float, Available since v1.242.0) The target value of the metric.
* `metric_name` - (String, Available since v1.242.0) The predefined metric of the scaling rule.
* `metric_type` - (String, Available since v1.250.0) The type of the event-triggered task that is associated with the scaling rule.
* `estimated_instance_warmup` - (Int, Available since v1.250.0) The warm-up period during which a series of preparation measures are taken on new instances. Auto Scaling does not monitor the metric data of instances that are being warmed up.
* `scale_in_evaluation_count` - (Int, Available since v1.250.0) After you create a target tracking scaling rule, an event-triggered task is automatically created and associated with the scaling rule. This parameter defines the number of consecutive times the alert condition must be satisfied before the event-triggered task initiates a scale-in operation.
* `scale_out_evaluation_count` - (Int, Available since v1.250.0) After you create a target tracking scaling rule, an event-triggered task is automatically created and associated with the scaling rule. This parameter defines the number of consecutive times the alert condition must be satisfied before the event-triggered task initiates a scale-out operation.
* `disable_scale_in` - (Bool, Available since v1.250.0) Indicates whether scale-in is disabled. This parameter is available only if you set ScalingRuleType to TargetTrackingScalingRule. Valid values: `true`, `false`.
* `step_adjustment` - (Available since v1.250.0) The step adjustments of the step scaling rule.
* `hybrid_monitor_namespace` - (String, Available since v1.250.0) The ID of the Hybrid Cloud Monitoring namespace.
* `hybrid_metrics` - (Available since v1.250.0) The Hybrid Cloud Monitoring metrics.

---

### `rules-step_adjustment`

The step_adjustment supports the following attributes:

* `metric_interval_lower_bound` - (String, Available since v1.250.0) The lower limit of each step adjustment. Valid values: `-9.999999E18` to `9.999999E18`.
* `metric_interval_upper_bound` - (String, Available since v1.250.0) The upper limit of each step adjustment. Valid values: `-9.999999E18` to `9.999999E18`.
* `scaling_adjustment` - (Int, Available since v1.250.0) The number of instances that are scaled in each step adjustment.

---

### `rules-hybrid_metrics`

The hybrid_metrics supports the following attributes:

* `id` - (String, Available since v1.250.0) The reference ID of the metric in the metric expression.
* `metric_name` - (String, Available since v1.250.0) The name of the Hybrid Cloud Monitoring metric.
* `statistic` - (String, Available since v1.250.0) The statistical method of the metric data.
* `expression` - (String, Available since v1.250.0) The metric expression that consists of multiple Hybrid Cloud Monitoring metrics. It calculates a result used to trigger scaling events. The expression is written in Reverse Polish Notation (RPN) format and includes only the following operators: +, -, *, /.
* `dimensions` - (Available since v1.250.0) The metric dimensions. You can use this parameter to specify the monitored resources.

---

### `rules-hybrid_metrics-dimensions`

The dimensions supports the following attributes:

* `dimension_key` - (String, Available since v1.250.0) The dimension key of the metric.
* `dimension_value` - (String, Available since v1.250.0) The dimension value of the metric.
