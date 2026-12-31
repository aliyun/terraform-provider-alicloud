---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_monitor_service_metric_alarm_rules"
description: |-
  Provides a list of Cloud Monitor Service Metric Alarm Rule owned by an Alibaba Cloud account.
---

# alicloud_cloud_monitor_service_metric_alarm_rules

This data source provides Cloud Monitor Service Metric Alarm Rule available to the user.[What is Metric Alarm Rule](https://next.api.alibabacloud.com/document/Cms/2019-01-01/PutResourceMetricRule)

-> **NOTE:** Available since v1.256.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_instances" "default" {
  status = "Running"
}

resource "alicloud_cms_alarm_contact_group" "default" {
  alarm_contact_group_name = var.name
}

resource "alicloud_cms_alarm" "default" {
  name               = var.name
  project            = "acs_ecs_dashboard"
  metric             = "disk_writebytes"
  period             = 900
  silence_time       = 300
  webhook            = "https://www.aliyun.com"
  enabled            = true
  contact_groups     = [alicloud_cms_alarm_contact_group.default.alarm_contact_group_name]
  effective_interval = "06:00-20:00"
  metric_dimensions  = <<EOF
  [
    {
      "instanceId": "${data.alicloud_instances.default.ids.0}",
      "device": "/dev/vda1"
    }
  ]
  EOF
  escalations_critical {
    statistics          = "Average"
    comparison_operator = "<="
    threshold           = 90
    times               = 1
  }
  escalations_info {
    statistics          = "Minimum"
    comparison_operator = "!="
    threshold           = 20
    times               = 3
  }
  escalations_warn {
    statistics          = "Average"
    comparison_operator = "=="
    threshold           = 30
    times               = 5
  }
}

data "alicloud_cloud_monitor_service_metric_alarm_rules" "ids" {
  ids = [alicloud_cms_alarm.default.id]
}

output "cloud_monitor_service_metric_alarm_rules_id_0" {
  value = data.alicloud_cloud_monitor_service_metric_alarm_rules.ids.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `dimensions` - (Optional, String) The monitoring dimensions for the specified resource.
Format: a set of key:value pairs, for example: `{"userId":"120886317861****"}` and `{"instanceId":"i-2ze2d6j5uhg20x47****"}`.
* `metric_alarm_rule_id` - (Optional, String) The ID of the alarm rule.

You can specify a new alarm rule ID or use an existing alarm rule ID from CloudMonitor. For information about how to query alarm rule IDs, see [DescribeMetricRuleList](https://help.aliyun.com/document_detail/114941.html).

-> **NOTE:**  Specifying a new alarm rule ID creates a threshold-based alarm rule.

* `metric_name` - (Optional, String) The name of the metric. For information about how to query metric names, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

  -> **NOTE:**  When you create a Prometheus alert rule for Enterprise Cloud Monitoring, this parameter specifies the metric store name. For information about how to obtain the metric store name, see [DescribeHybridMonitorNamespaceList](https://help.aliyun.com/document_detail/428880.html).

* `namespace` - (Optional, String) The namespace of the cloud service metric data. For information about how to query the namespace of a cloud service, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

  -> **NOTE:**  When you create a Prometheus alert rule for Enterprise Cloud Monitoring, this parameter must be set to `acs_prometheus`.

* `rule_name` - (Optional, String) Alert rule name.

You can enter a new alert rule name or use an existing alert rule name in CloudMonitor. For information about how to query alert rule names, see [DescribeMetricRuleList](https://help.aliyun.com/document_detail/114941.html).

-> **NOTE:**  Entering a new alert rule name creates a threshold-based alert rule.

* `status` - (Optional, Bool) The enabled status of the alarm rule. Valid values:
  - `true`: enabled.
  - `false`: disabled.
* `ids` - (Optional, Computed, List) A list of Metric Alarm Rule IDs.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Metric Alarm Rule IDs.
* `rules` - A list of Metric Alarm Rule Entries.

---

### `rules`

The rules supports the following attributes:

* `composite_expression` - Alert condition for multiple metrics.
* `contact_groups` - (String) Alarm contact groups.
* `dimensions` - (String) The monitoring dimensions for the specified resource.
* `effective_interval` - (String) The time range during which the alert rule is effective.
* `email_subject` - (String) Subject of alert emails.
* `escalations` - The trigger conditions for alert levels.
* `labels` - When a metric meets the alert condition and an alert is triggered, the labels are written to the metric and displayed in the alert notification.
* `metric_alarm_rule_id` - (String) The ID of the alarm rule.
* `metric_name` - (String) The name of the metric.
* `namespace` - (String) The namespace of the cloud service metric data.
* `no_data_policy` - (String) The policy to apply when no monitoring data is available.
* `no_effective_interval` - (String) The time range during which the alarm rule is inactive.
* `period` - (String) The statistical period of the metric.
* `prometheus` - Prometheus alert.
* `resources` - (String) Resource information, for example: `[{"instanceId":"i-uf6j91r34rnwawoo****"}]`, `[{"userId":"100931896542****"}]`.
* `rule_name` - (String) Alert rule name.
* `send_ok` - (Bool) Specifies whether to send recovery notifications.
* `silence_time` - (String) Channel silence period.
* `source_type` - (String) The type of the alarm rule.
* `status` - (Bool) The enabled status of the alarm rule.
* `webhook` - (String) The URL address specified for callback when an alert is triggered.
* `id` - (String) The ID of the resource supplied above.

---

### `rules-composite_expression`

The composite_expression supports the following attributes:

* `expression_list` - A list of alert conditions created using standard expressions.
* `expression_list_join` - (String) The logical relationship between multiple metric-based alert conditions.
* `expression_raw` - (String) The alert condition created by an expression.
* `level` - (String) The alert severity level.
* `times` - (Int) Number of consecutive times the alert condition must be met before an alert notification is sent.

---

### `rules-composite_expression-expression_list`

The expression_list supports the following attributes:

* `comparison_operator` - (String) Threshold comparison operator.
* `metric_name` - (String) The name of the cloud service metric.
* `period` - (Int) Aggregation period of the metric.
* `statistics` - (String) Statistical method of the metric.
* `threshold` - (String) Alert threshold.

---

### `rules-escalations`

The escalations supports the following attributes:

* `critical` - The trigger condition for Critical-level alerts.
* `info` - Trigger conditions for Info-level alerts.
* `warn` - Trigger condition for Warn-level alerts.

---

### `rules-escalations-critical`

The critical supports the following attributes:

* `comparison_operator` - (String) The comparison operator for the Critical-level threshold.
* `pre_condition` - (String) The precondition for triggering a Critical-level alarm.
* `statistics` - (String) Statistical method for Critical-level alerts.
* `threshold` - (String) Threshold for Critical-level alerts.
* `times` - (Int) The number of consecutive occurrences required to trigger a Critical-level alarm.

---

### `rules-escalations-info`

The info supports the following attributes:

* `comparison_operator` - (String) Comparison operator for Info-level thresholds.
* `pre_condition` - (String) Precondition for triggering an Info-level alert.
* `statistics` - (String) Statistical method used for Info-level alerts.
* `threshold` - (String) Threshold value for Info-level alerts.
* `times` - (Int) Number of consecutive occurrences required to trigger an Info-level alert.

---

### `rules-escalations-warn`

The warn supports the following attributes:

* `comparison_operator` - (String) Comparison operator for the Warn-level threshold.
* `pre_condition` - (String) Precondition for triggering a Warn-level alert.
* `statistics` - (String) Statistical method for Warn-level alerts.
* `threshold` - (String) Threshold for Warn-level alerts.
* `times` - (Int) Number of consecutive occurrences required to trigger a Warn-level alert.

---

### `rules-labels`

The labels supports the following attributes:

* `key` - (String) The tag key.
* `value` - (String) Label value.

---

### `rules-prometheus`

The prometheus supports the following attributes:

* `annotations` - When a Prometheus alert is triggered, the key-value pairs of annotations are rendered to help you better understand the metric or alert rule.
* `level` - (String) Alert severity level.
* `prom_ql` - (String) The PromQL query statement.
* `times` - (Int) The number of times the alert condition must be met before an alert notification is sent.

---

### `rules-prometheus-annotations`

The annotations supports the following attributes:

* `key` - (String) The key of the annotation.
* `value` - (String) The value of the annotation.
