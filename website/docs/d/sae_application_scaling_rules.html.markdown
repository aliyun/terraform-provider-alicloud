---
subcategory: "Serverless App Engine (SAE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sae_application_scaling_rules"
sidebar_current: "docs-alicloud-datasource-sae-application-scaling-rules"
description: |-
  Provides a list of Sae Application Scaling Rules to the user.
---

# alicloud_sae_application_scaling_rules

This data source provides the Sae Application Scaling Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.159.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_sae_application_scaling_rules" "ids" {
  app_id = "example_value"
  ids    = ["example_value-1", "example_value-2"]
}
output "sae_application_scaling_rule_id_1" {
  value = data.alicloud_sae_application_scaling_rules.ids.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Application Scaling Rule IDs.
* `app_id` - (Required, String) The ID of the Application.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `rules` - A list of Sae Application Scaling Rules.

---

### `rules`

The rules supports the following attributes:

* `app_id` - (String) The ID of the Application.
* `create_time` - (String) The CreateTime of the Application Scaling Rule.
* `id` - (String) The ID of the Application Scaling Rule.
* `scaling_rule_enable` - (Bool) Whether to enable the auto scaling policy.
* `scaling_rule_metric` - Monitoring indicators for elastic scaling.
* `scaling_rule_name` - (String) The name of the scaling rule.
* `scaling_rule_timer` - Timing elastic expansion.
* `scaling_rule_type` - (String) Flexible strategy type.

---

### `rules-scaling_rule_metric`

The scaling_rule_metric supports the following attributes:

* `max_replicas` - (Int) The maximum number of instances.
* `metrics` - The auto scaling list of monitoring indicators.
* `min_replicas` - (Int) The minimum number of instances.
* `metrics_status` - Monitor indicator elasticity status.
* `scale_down_rules` - The shrink rule.
* `scale_up_rules` - The expansion rules.

---

### `rules-scaling_rule_metric-metrics`

The metrics supports the following attributes:

* `metric_target_average_utilization` - (Int) The target value of the monitoring indicator.
* `metric_type` - (String) The metric type of the Application Scaling Rule.

---

### `rules-scaling_rule_metric-metrics_status`

The metrics_status supports the following attributes:

* `desired_replicas` - (Int) The number of target instances.
* `next_scale_time_period` - (Int) The next cycle of monitoring indicator elasticity.
* `current_replicas` - (Int) The number of current instances.
* `last_scale_time` - (String) The time of the last elastic expansion.
* `max_replicas` - (Int) The maximum number of instances.
* `min_replicas` - (Int) The minimum number of instances.
* `current_metrics` - The current monitoring indicator elasticity list.
* `next_scale_metrics` - Next monitoring indicator elasticity list

---

### `rules-scaling_rule_metric-metrics_status-current_metrics`

The current_metrics supports the following attributes:

* `type` - (String) The metric type. Associated with monitoring indicators.
* `current_value` - (Int) The current value.
* `name` - (String) The name of the trigger condition.

---

### `rules-scaling_rule_metric-metrics_status-next_scale_metrics`

The next_scale_metrics supports the following attributes:

* `next_scale_out_average_utilization` - (Int) The percentage value of the monitoring indicator elasticity that triggers the expansion condition next time.
* `next_scale_in_average_utilization` - (Int) The percentage value of the monitoring indicator elasticity that triggers the shrinkage condition next time.
* `name` - (String) The name of the trigger condition.

---

### `rules-scaling_rule_metric-scale_down_rules`

The scale_down_rules supports the following attributes:

* `disabled` - (Bool) Whether shrinkage is prohibited.
* `stabilization_window_seconds` - (Int) Shrinkage cooling time.
* `step` - (Int) Elastic shrinkage step. The maximum number of instances per unit time.

---

### `rules-scaling_rule_metric-scale_up_rules`

The scale_up_rules supports the following attributes:

* `step` - (Int) Flexible expansion step. The maximum number of instances per unit time.
* `disabled` - (Bool) Whether shrinkage is prohibited. The values are described as follows:
* `stabilization_window_seconds` - (Int) Expansion cooling time.

---

### `rules-scaling_rule_timer`

The scaling_rule_timer supports the following attributes:

* `begin_date` - (String) The short-term start date of the timed elastic scaling strategy.
* `end_date` - (String) The short-term end date of the timed elastic scaling strategy.
* `period` - (String) The period in which a timed elastic scaling strategy is executed.
* `schedules` - Trigger point in time within a single day.

---

### `rules-scaling_rule_timer-schedules`

The schedules supports the following attributes:

* `at_time` - (String) Time point. Format: `hours:minutes`.
* `target_replicas` - (Int) The number of target instances.
* `max_replicas` - (Int) The maximum number of instances.
* `min_replicas` - (Int) The minimum number of instances.
