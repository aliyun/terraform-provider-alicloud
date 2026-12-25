---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_monitor_service_metric_alarm_rule"
description: |-
  Provides a Alicloud Cloud Monitor Service Metric Alarm Rule resource.
---

# alicloud_cloud_monitor_service_metric_alarm_rule

Provides a Cloud Monitor Service Metric Alarm Rule resource.

Describes the time-series metric alarm rule configured by the user.

For information about Cloud Monitor Service Metric Alarm Rule and how to use it, see [What is Metric Alarm Rule](https://next.api.alibabacloud.com/document/Cms/2019-01-01/PutResourceMetricRule).

-> **NOTE:** Available since v1.285.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_monitor_service_metric_alarm_rule&exampleId=5a3f3a96-4f6b-bfba-6207-6fb588d8c115b6531288&activeTab=example&spm=docs.r.cloud_monitor_service_metric_alarm_rule.0.5a3f3a964f&intl_lang=EN_US" target="_blank">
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


resource "alicloud_cloud_monitor_service_metric_alarm_rule" "default" {
  status               = true
  send_ok              = true
  contact_groups       = "云账号报警联系人"
  silence_time         = "86400"
  metric_alarm_rule_id = "SystemDefault_acs_drds_IOPSUsageOfDo"
  period               = "60"
  effective_interval   = "00:00-23:59 +0800 dayofweek 1,2,3,4,5,6,7"
  no_data_policy       = "KEEP_LAST_STATE"
  namespace            = "acs_drds"
  metric_name          = "IOPSUsageOfDN"
  escalations {
    critical {
      comparison_operator = "GreaterThanThreshold"
      times               = "5"
      statistics          = "Average"
      threshold           = "80"
    }
  }
  resources = jsonencode([{ resource = "_ALL" }])
  rule_name = "SystemDefault_acs_drds_IOPSUsageOfDN"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_monitor_service_metric_alarm_rule&spm=docs.r.cloud_monitor_service_metric_alarm_rule.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `composite_expression` - (Optional, Set) Alert condition for multiple metrics.

  -> **NOTE:**  Single-metric and multi-metric conditions are mutually exclusive and cannot be configured simultaneously.
  See [`composite_expression`](#composite_expression) below.
* `contact_groups` - (Required, ForceNew, String) Alarm contact groups. Alarm notifications are sent to the contacts in these groups.

  -> **NOTE:**  An alarm contact group is a collection of one or more alarm contacts. For information about how to create alarm contacts and alarm contact groups, see [PutContact](https://help.aliyun.com/document_detail/114923.html) and [PutContactGroup](https://help.aliyun.com/document_detail/114929.html).

* `effective_interval` - (Optional, Computed, String) The time range during which the alert rule is effective.
* `email_subject` - (Optional, Computed, String) Subject of alert emails.
* `escalations` - (Optional, Set) The trigger conditions for alert levels. See [`escalations`](#escalations) below.
* `interval` - (Optional, Computed, String) The trigger interval of the alarm rule. Unit: seconds.

  -> **NOTE:** For information about how to query the statistical period of a metric, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

* `labels` - (Optional, Set) When a metric meets the alert condition and an alert is triggered, the labels are written to the metric and displayed in the alert notification.

  -> **NOTE:**  This feature is equivalent to the Label in Prometheus alerts.
  See [`labels`](#labels) below.
* `metric_alarm_rule_id` - (Required, ForceNew, String) The ID of the alarm rule.

You can specify a new alarm rule ID or use an existing alarm rule ID from CloudMonitor. For information about how to query alarm rule IDs, see [DescribeMetricRuleList](https://help.aliyun.com/document_detail/114941.html).

-> **NOTE:**  Specifying a new alarm rule ID creates a threshold-based alarm rule.

* `metric_name` - (Required, ForceNew, String) The name of the metric. For information about how to query metric names, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

  -> **NOTE:**  When you create a Prometheus alert rule for Enterprise Cloud Monitoring, this parameter specifies the metric store name. For information about how to obtain the metric store name, see [DescribeHybridMonitorNamespaceList](https://help.aliyun.com/document_detail/428880.html).

* `namespace` - (Required, ForceNew, String) The namespace of the cloud service metric data. For information about how to query the namespace of a cloud service, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

  -> **NOTE:**  When you create a Prometheus alert rule for Enterprise Cloud Monitoring, this parameter must be set to `acs_prometheus`.

* `no_data_policy` - (Optional, Computed, String) The policy to apply when no monitoring data is available. Defaults to `KEEP_LAST_STATE`. Valid values: `KEEP_LAST_STATE`, `INSUFFICIENT_DATA`, `OK`.
  - `KEEP_LAST_STATE`: No action is taken.
  - `INSUFFICIENT_DATA`: The alert status is set to "Insufficient Data."
  - `OK`: The alert status is set to "OK."
* `no_effective_interval` - (Optional, Computed, String) The time range during which the alarm rule is inactive.
* `period` - (Optional, Computed, String) The statistical period of the metric. Unit: seconds. By default, this is the original reporting period of the metric.

  -> **NOTE:**  For information about how to query the statistical period of a metric, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

* `prometheus` - (Optional, Set) Prometheus alert.

  -> **NOTE:**  You must specify this parameter only when you create a Prometheus alert rule for Enterprise Cloud Monitor.
  See [`prometheus`](#prometheus) below.
* `resources` - (Required, String) Resource information, for example: `[{"instanceId":"i-uf6j91r34rnwawoo****"}]`, `[{"userId":"100931896542****"}]`.
For dimensions supported in resource information, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).
* `rule_name` - (Required, ForceNew, String) Alert rule name.

You can enter a new alert rule name or use an existing alert rule name in CloudMonitor. For information about how to query alert rule names, see [DescribeMetricRuleList](https://help.aliyun.com/document_detail/114941.html).

-> **NOTE:**  Entering a new alert rule name creates a threshold-based alert rule.

* `send_ok` - (Optional, Computed, Bool) Specifies whether to send recovery notifications.
* `silence_time` - (Optional, Computed, String) Channel silence period. Unit: seconds. Defaults to `86400`.

  -> **NOTE:**  The channel silence period specifies how long to wait before resending an alarm notification if the alarm condition has not returned to normal after the initial alarm.

* `status` - (Optional, Computed, Bool) The enabled status of the alarm rule. Valid values:
  - `true`: enabled.
  - `false`: disabled.
* `targets` - (Optional, Computed, Set, Available since v1.288.0) The push channels that receive the alert, in addition to the alert contact groups. Up to 5 targets are supported. See [`targets`](#targets) below.
* `webhook` - (Optional, String) The URL address specified for callback when an alert is triggered. A POST request is sent to this URL.

---

### `composite_expression`

The composite_expression supports the following:

* `expression_list` - (Optional, Set) A list of alert conditions created using standard expressions. See [`expression_list`](#composite_expression-expression_list) below.
* `expression_list_join` - (Optional, String) The logical relationship between multiple metric-based alert conditions. Valid values:
  - `&&`: An alert is triggered only when all metrics meet their respective alert conditions. That is, an alert is triggered only when every expression in ExpressionList evaluates to `true`.
  - `||`: An alert is triggered as soon as any one metric meets its alert condition.
* `expression_raw` - (Optional, String) The alert condition created by an expression. This includes, but is not limited to, the following scenarios:
  - Configure an alert blacklist for specific resources. For example: `$instanceId != 'i-io8kfvcpp7x5****' && $Average > 50` means that even if the `Average` metric of instance `i-io8kfvcpp7x5****` in the alert rule exceeds 50, no alert will be triggered.
  - Set a special alert threshold for a specified instance in the rule. For example: `$Average > ($instanceId == 'i-io8kfvcpp7x5****' ? 80 : 50)` means that an alert is triggered only when the `Average` metric of instance `i-io8kfvcpp7x5****` exceeds 80, while for other instances, an alert is triggered when their `Average` exceeds 50.
  - Limit the number of instances exceeding the threshold in the rule. For example: `count($Average > 20) > 3` means that an alert is triggered only when more than three instances in the alert rule have an `Average` metric greater than 20.
* `level` - (Optional, String) The alert severity level. Valid values:
  - `CRITICAL`: Critical.
  - `WARN`: Warning.
  - `INFO`: Information.
* `times` - (Optional, Int) Number of consecutive times the alert condition must be met before an alert notification is sent.

---

### `composite_expression-expression_list`

The composite_expression-expression_list supports the following:

* `comparison_operator` - (Optional, String) Threshold comparison operator. Valid values:
  - `GreaterThanOrEqualToThreshold`: greater than or equal to
  - `GreaterThanThreshold`: greater than
  - `LessThanOrEqualToThreshold`: less than or equal to
  - `LessThanThreshold`: less than
  - `NotEqualToThreshold`: not equal to
  - `GreaterThanYesterday`: higher than the same time yesterday
  - `LessThanYesterday`: lower than the same time yesterday
  - `GreaterThanLastWeek`: higher than the same time last week
  - `LessThanLastWeek`: lower than the same time last week
  - `GreaterThanLastPeriod`: higher than the previous period
  - `LessThanLastPeriod`: lower than the previous period
* `metric_name` - (Optional, String) The name of the cloud service metric.
* `period` - (Optional, Int) Aggregation period of the metric.
Unit: seconds.
* `statistics` - (Optional, String) Statistical method of the metric. Valid values:
  - `$Maximum`: maximum value.
  - `$Minimum`: minimum value.
  - `$Average`: average value.
  - `$Availability`: availability rate (typically used for site monitoring).

  -> **NOTE:**  `$` is the unified prefix symbol for metrics. For supported cloud services, see [Cloud Service Metrics](https://help.aliyun.com/document_detail/163515.html).

* `threshold` - (Optional, String) Alert threshold.

---

### `escalations`

The escalations supports the following:

* `critical` - (Optional, Set) The trigger condition for Critical-level alerts. See [`critical`](#escalations-critical) below.
* `info` - (Optional, Set) Trigger conditions for Info-level alerts. See [`info`](#escalations-info) below.
* `warn` - (Optional, Set) Trigger condition for Warn-level alerts.   See [`warn`](#escalations-warn) below.

---

### `escalations-critical`

The escalations-critical supports the following:

* `comparison_operator` - (Optional, String) The comparison operator for the Critical-level threshold. Valid values:
  - `GreaterThanOrEqualToThreshold`: greater than or equal to
  - `GreaterThanThreshold`: greater than
  - `LessThanOrEqualToThreshold`: less than or equal to
  - `LessThanThreshold`: less than
  - `NotEqualToThreshold`: not equal to
  - `GreaterThanYesterday`: increased compared to the same time yesterday
  - `LessThanYesterday`: decreased compared to the same time yesterday
  - `GreaterThanLastWeek`: increased compared to the same time last week
  - `LessThanLastWeek`: decreased compared to the same time last week
  - `GreaterThanLastPeriod`: increased compared to the previous period
  - `LessThanLastPeriod`: decreased compared to the previous period
* `statistics` - (Optional, String) Statistical method for Critical-level alerts.
* `threshold` - (Optional, String) Threshold for Critical-level alerts.
* `times` - (Optional, Int) The number of consecutive occurrences required to trigger a Critical-level alarm. An alarm is triggered only when the metric exceeds the threshold for this specified number of consecutive times.

---

### `escalations-info`

The escalations-info supports the following:

* `comparison_operator` - (Optional, String) Comparison operator for Info-level thresholds. Valid values:
  - `GreaterThanOrEqualToThreshold`: Greater than or equal to
  - `GreaterThanThreshold`: Greater than
  - `LessThanOrEqualToThreshold`: Less than or equal to
  - `LessThanThreshold`: Less than
  - `NotEqualToThreshold`: Not equal to
  - `GreaterThanYesterday`: Increased compared to the same time yesterday
  - `LessThanYesterday`: Decreased compared to the same time yesterday
  - `GreaterThanLastWeek`: Increased compared to the same time last week
  - `LessThanLastWeek`: Decreased compared to the same time last week
  - `GreaterThanLastPeriod`: Increased compared to the previous period
  - `LessThanLastPeriod`: Decreased compared to the previous period
* `statistics` - (Optional, String) Statistical method used for Info-level alerts.
* `threshold` - (Optional, String) Threshold value for Info-level alerts.
* `times` - (Optional, Int) Number of consecutive occurrences required to trigger an Info-level alert. The alert is triggered only when the metric exceeds the threshold for this specified number of consecutive times.

---

### `escalations-warn`

The escalations-warn supports the following:

* `comparison_operator` - (Optional, String) Comparison operator for the Warn-level threshold. Valid values:
  - `GreaterThanOrEqualToThreshold`: greater than or equal to
  - `GreaterThanThreshold`: greater than
  - `LessThanOrEqualToThreshold`: less than or equal to
  - `LessThanThreshold`: less than
  - `NotEqualToThreshold`: not equal to
  - `GreaterThanYesterday`: higher than the same time yesterday
  - `LessThanYesterday`: lower than the same time yesterday
  - `GreaterThanLastWeek`: higher than the same time last week
  - `LessThanLastWeek`: lower than the same time last week
  - `GreaterThanLastPeriod`: higher than the previous period
  - `LessThanLastPeriod`: lower than the previous period
* `statistics` - (Optional, String) Statistical method for Warn-level alerts.
* `threshold` - (Optional, String) Threshold for Warn-level alerts.
* `times` - (Optional, Int) Number of consecutive occurrences required to trigger a Warn-level alert. The alert is triggered only if the metric exceeds the threshold for this number of consecutive times.

---

### `labels`

The labels supports the following:

* `key` - (Optional, String) The tag key.
* `value` - (Optional, String) Label value.

  -> **NOTE:**  The label value supports template parameters, which are replaced with actual label values.

---

### `prometheus`

The prometheus supports the following:

* `annotations` - (Optional, Set) When a Prometheus alert is triggered, the key-value pairs of annotations are rendered to help you better understand the metric or alert rule.

  -> **NOTE:**  This feature is equivalent to Annotations in Prometheus.
  See [`annotations`](#prometheus-annotations) below.
* `level` - (Optional, String) Alert severity level. Valid values:
  - `CRITICAL`: Critical
  - `WARN`: Warning
  - `INFO`: Information
* `prom_ql` - (Optional, String) The PromQL query statement.

  -> **NOTE:**  The data retrieved by the PromQL query statement is used as alert data. Include the alert threshold in this statement.

* `times` - (Optional, Int) The number of times the alert condition must be met before an alert notification is sent.

---

### `prometheus-annotations`

The prometheus-annotations supports the following:

* `key` - (Optional, String) The key of the annotation.
* `value` - (Optional, String) The value of the annotation.

---

### `targets`

The targets supports the following:

* `target_id` - (Optional, String) The ID of the alert trigger target. It only needs to be unique within the alert rule. The API rejects a target that omits it.
* `arn` - (Optional, String) The Alibaba Cloud Resource Name (ARN) of the resource that receives the alert. The API rejects a target that omits it. Simple Message Queue (formerly MNS) (SMQ), Auto Scaling, Simple Log Service and Function Compute are supported:
  - `SMQ`: `acs:mns:{regionId}:{userId}:/{Resource type}/{Resource name}/message`. {regionId}: the region ID of the SMQ queue or topic. {userId}: the ID of the Alibaba Cloud account that owns the resource. {Resource type}: the type of the resource that receives the alert. Valid values: `queues`, `topics`. {Resource name}: the queue name if the resource type is queues, or the topic name if the resource type is topics.
  - Auto Scaling: `acs:ess:{regionId}:{userId}:scalingGroupId/{Scaling group ID}:scalingRuleId/{Scaling rule ID}`
  - Simple Log Service: `acs:log:{regionId}:{userId}:project/{Project name}/logstore/{Logstore name}`
  - Function Compute: `acs:fc:{regionId}:{userId}:services/{Service name}/functions/{Function name}`
* `level` - (Optional, Computed, String) The level of the alert. Valid values: `INFO`, `WARN`, `CRITICAL`. The value is matched case-insensitively, so `Info`, `Warn` and `Critical` are accepted as well.
* `json_params` - (Optional, String) The parameters of the alert callback, in the JSON format.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `dimensions` - (String) The monitoring dimensions for the specified resource.
* `escalations` - The trigger conditions for alert levels.
* `source_type` - (String) The type of the alarm rule.

---

### `escalations`

The escalations supports the following attributes:

* `critical` - The trigger condition for Critical-level alerts.
* `info` - Trigger conditions for Info-level alerts.
* `warn` - Trigger condition for Warn-level alerts.

---

### `escalations-critical`

The critical supports the following attributes:

* `pre_condition` - (String) The precondition for triggering a Critical-level alarm.

---

### `escalations-info`

The info supports the following attributes:

* `pre_condition` - (String) Precondition for triggering an Info-level alert.

---

### `escalations-warn`

The warn supports the following attributes:

* `pre_condition` - (String) Precondition for triggering a Warn-level alert.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Metric Alarm Rule.
* `delete` - (Defaults to 5 mins) Used when delete the Metric Alarm Rule.
* `update` - (Defaults to 5 mins) Used when update the Metric Alarm Rule.

## Import

Cloud Monitor Service Metric Alarm Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_cloud_monitor_service_metric_alarm_rule.example <metric_alarm_rule_id>
```
