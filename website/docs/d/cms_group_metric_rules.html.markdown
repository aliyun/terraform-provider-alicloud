---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_group_metric_rules"
sidebar_current: "docs-alicloud-datasource-cms-group-metric-rules"
description: |-
  Provides a list of Cms Group Metric Rules to the user.
---

# alicloud_cms_group_metric_rules

This data source provides the Cms Group Metric Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.104.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_group_metric_rules" "example" {
  ids        = ["4a9a8978-a9cc-55ca-aa7c-530ccd91ae57"]
  name_regex = "the_resource_name"
}

output "first_cms_group_metric_rule_id" {
  value = data.alicloud_cms_group_metric_rules.example.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `dimensions` - (Optional, String) The dimensions that specify the resources to be associated with the alert rule.
* `enable_state` - (Optional, Bool) EnableState.
* `group_id` - (Optional, String) The ID of the application group.
* `group_metric_rule_name` - (Optional, String) The name of the alert rule.
* `ids` - (Optional, Computed, List)  A list of Group Metric Rule IDs.
* `metric_name` - (Optional, String) The name of the metric.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `namespace` - (Optional, String) The namespace of the service.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of Group Metric Rule. Valid values: `ALARM`, `INSUFFICIENT_DATA`, `OK`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Group Metric Rule names.
* `rules` - A list of Cms Group Metric Rules.

---

### `rules`

The rules supports the following attributes:

* `contact_groups` - (String) Alarm contact group.
* `dimensions` - (String) The dimensions that specify the resources to be associated with the alert rule.
* `effective_interval` - (String) The time period during which the alert rule is effective.
* `email_subject` - (String) The subject of the alert notification email.
* `enable_state` - (Bool) Indicates whether the alert rule is enabled.
* `escalations` - Alarm level.
* `group_id` - (String) The ID of the application group.
* `group_metric_rule_name` - (String) The name of the alert rule.
* `id` - (String) The ID of the Group Metric Rule.
* `metric_name` - (String) The name of the metric.
* `namespace` - (String) The namespace of the service.
* `no_effective_interval` - (String) The time period during which the alert rule is ineffective.
* `period` - (Int) The aggregation period of the monitoring data. Unit: seconds. The value is an integral multiple of 60. Default value: `300`.
* `resources` - (String) The resources that are associated with the alert rule.
* `rule_id` - (String) The ID of the alert rule.
* `silence_time` - (Int) The mute period during which new alerts are not reported even if the alert trigger conditions are met. Unit: seconds. Default value: `86400`, which is equivalent to one day.
* `source_type` - (String) The type of the alert rule. The value is fixed to METRIC, indicating an alert rule for time series metrics.
* `status` - (String) The status of Group Metric Rule..
* `webhook` -  (String) The callback URL.

---

### `rules-escalations`

The escalations supports the following attributes:

* `critical` - The critical level.
* `info` - The info level.
* `warn` - The warn level.

---

### `rules-escalations-critical`

The critical supports the following attributes:

* `comparison_operator` - (String) The comparison operator of the threshold for critical-level alerts.
* `statistics` - (String) The statistical aggregation method for critical-level alerts.
* `threshold` - (String) The threshold for critical-level alerts.
* `times` - (Int) The consecutive number of times for which the metric value is measured before a critical-level alert is triggered.

---

### `rules-escalations-info`

The info supports the following attributes:

* `comparison_operator` - (String) The comparison operator of the threshold for info-level alerts.
* `statistics` - (String) The statistical aggregation method for info-level alerts.
* `threshold` - (String) The threshold for info-level alerts.
* `times` - (Int) The consecutive number of times for which the metric value is measured before a info-level alert is triggered.

---

### `rules-escalations-warn`

The warn supports the following attributes:

* `comparison_operator` - (String) The comparison operator of the threshold for warn-level alerts.
* `statistics` - (String) The statistical aggregation method for warn-level alerts.
* `threshold` - (String) The threshold for warn-level alerts.
* `times` - (Int) The consecutive number of times for which the metric value is measured before a warn-level alert is triggered.
