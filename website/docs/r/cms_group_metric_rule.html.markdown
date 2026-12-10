---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_group_metric_rule"
sidebar_current: "docs-alicloud-resource-cms-group-metric-rule"
description: |-
  Provides a Alicloud Cloud Monitor Service Group Metric Rule resource.
---

# alicloud_cms_group_metric_rule

Provides a Cloud Monitor Service Group Metric Rule resource.

For information about Cloud Monitor Service Group Metric Rule and how to use it, see [What is Group Metric Rule](https://www.alibabacloud.com/help/en/cloudmonitor/latest/putgroupmetricrule).

-> **NOTE:** Available since v1.104.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cms_group_metric_rule&exampleId=8762090b-bbee-7c03-4f59-c460b85a4837a4ebef91&activeTab=example&spm=docs.r.cms_group_metric_rule.0.8762090bbb&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf-example"
}

resource "alicloud_cms_alarm_contact_group" "default" {
  alarm_contact_group_name = var.name
  describe                 = var.name
}

resource "alicloud_cms_monitor_group" "default" {
  monitor_group_name = var.name
  contact_groups     = [alicloud_cms_alarm_contact_group.default.id]
}

resource "alicloud_cms_group_metric_rule" "this" {
  group_id               = alicloud_cms_monitor_group.default.id
  contact_groups         = alicloud_cms_alarm_contact_group.default.id
  group_metric_rule_name = var.name
  category               = "ecs"
  metric_name            = "cpu_total"
  namespace              = "acs_ecs_dashboard"
  rule_id                = var.name
  period                 = 60
  interval               = "60"
  silence_time           = 85800
  no_effective_interval  = "00:00-05:30"
  webhook                = "http://www.aliyun.com"
  escalations {
    warn {
      comparison_operator = "GreaterThanOrEqualToThreshold"
      statistics          = "Average"
      threshold           = "90"
      times               = 3
    }
    info {
      comparison_operator = "LessThanLastWeek"
      statistics          = "Average"
      threshold           = "90"
      times               = 5
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cms_group_metric_rule&spm=docs.r.cms_group_metric_rule.example&intl_lang=EN_US)

## Argument Reference

Use `DescribeMetricMetaList` to look up the `namespace`, `metric_name`, and supported statistics. Use the `metricCategory` label from `DescribeProjectMeta` for `category`.

The following arguments are supported:

* `rule_id` - (Required, ForceNew, String) The ID of the alert rule.
* `group_id` - (Required, String) The ID of the application group.
* `group_metric_rule_name` - (Required, String) The name of the alert rule.
* `metric_name` - (Required, String) The name of the metric.
* `namespace` - (Required, ForceNew, String) The namespace of the service.
* `category` - (Optional, String) The abbreviation of the service name.
* `contact_groups` - (Optional, Computed, String) The alarm contact group for this rule, as a string. When referencing a contact group, use its name directly, for example `contact_groups = alicloud_cms_alarm_contact_group.default.id`. The `contact_groups` argument on `alicloud_cms_monitor_group` takes a list of names instead.
* `dimensions` - (Optional, Computed, String) The dimensions that specify the resources to be associated with the alert rule.
* `email_subject` - (Optional, Computed, String) The subject of the alert notification email.
* `effective_interval` - (Optional, String) The time window when the rule is active, for example `05:31-23:59`.
* `no_effective_interval` - (Optional, String) The time window when the rule is inactive, for example `00:00-05:30`.
* `interval` - (Optional, Computed, String) The alert detection interval in seconds, for example `"60"`. Cloud Monitor recommends matching `period` so each check has a new data point. A shorter detection interval can leave too few data points to trigger an alert. The [PutGroupMetricRule API](https://www.alibabacloud.com/help/en/cms/cloudmonitor-1-0/developer-reference/api-cms-2019-01-01-putgroupmetricrule) does not specify a separate numeric range for this parameter. Updating it does not recreate the rule. Omitting it retains the value returned by Cloud Monitor during refresh or import.
* `period` - (Optional, Computed, Int) The metric reporting interval in seconds. Select a positive multiple of `60` supported by the metric. When omitted on creation, Cloud Monitor defaults to `300`.
* `silence_time` - (Optional, Computed, Int) The mute period during which new alerts are not reported even if the alert trigger conditions are met. Unit: seconds. Default value: `86400`, which is equivalent to one day.
* `webhook` - (Optional, String) A publicly reachable callback URL that accepts HTTP `POST` notifications.
* `targets` - (Optional, Computed, Set, Available since v1.189.0) The information about the resource for which alerts are triggered. See [`targets`](#targets) below.
* `escalations` - (Required, Set) Alarm level. See [`escalations`](#escalations) below.

---

### `targets`

The targets supports the following:

* `id` - (Optional, String) The ID of the resource for which alerts are triggered.
* `json_params` - (Optional, String) The parameters of the alert callback. The parameters are in the JSON format.
* `level` - (Optional, String) The level of the alert. Valid values: `Critical`, `Warn`, `Info`.
* `arn` - (Optional, String) The Alibaba Cloud Resource Name (ARN) of the resource.

  -> **NOTE:** Currently, the Alibaba Cloud Resource Name (ARN) of the resource. To use, please [submit an application](https://www.alibabacloud.com/help/en/cloudmonitor/latest/describemetricruletargets).

---

### `escalations`

The escalations supports the following:

For each severity, choose `statistics` from the selected metric's metadata. For example, a metric may support `Average`, `Minimum`, and `Maximum`. The supported `comparison_operator` values are `GreaterThanOrEqualToThreshold`, `GreaterThanThreshold`, `LessThanOrEqualToThreshold`, `LessThanThreshold`, `NotEqualToThreshold`, `GreaterThanYesterday`, `LessThanYesterday`, `GreaterThanLastWeek`, `LessThanLastWeek`, `GreaterThanLastPeriod`, and `LessThanLastPeriod`.

* `critical` - (Optional) The critical level. See [`critical`](#escalations-critical) below.
* `info` - (Optional) The info level. See [`info`](#escalations-info) below.
* `warn` - (Optional) The warn level. See [`warn`](#escalations-warn) below.

---

### `escalations-critical`

The critical supports the following:

* `comparison_operator` - (Optional, String) The comparison operator of the threshold for critical-level alerts.
* `statistics` - (Optional, String) The statistical aggregation method for critical-level alerts.
* `threshold` - (Optional, String) The threshold for critical-level alerts.
* `times` - (Optional, Int) The consecutive number of times for which the metric value is measured before a critical-level alert is triggered.

---

### `escalations-info`

The info supports the following:

* `comparison_operator` - (Optional, String) The comparison operator of the threshold for info-level alerts.
* `statistics` - (Optional, String) The statistical aggregation method for info-level alerts.
* `threshold` - (Optional, String) The threshold for info-level alerts.
* `times` - (Optional, Int) The consecutive number of times for which the metric value is measured before a info-level alert is triggered.

---

### `escalations-warn`

The warn supports the following:

* `comparison_operator` - (Optional, String) The comparison operator of the threshold for warn-level alerts.
* `statistics` - (Optional, String) The statistical aggregation method for warn-level alerts.
* `threshold` - (Optional, String) The threshold for warn-level alerts.
* `times` - (Optional, Int) The consecutive number of times for which the metric value is measured before a warn-level alert is triggered.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Group Metric Rule. Its value is same as `rule_id`.
* `status` - (String) The status of Group Metric Rule.

## Timeouts

-> **NOTE:** Available since v1.191.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 3 mins) Used when create the Group Metric Rule.
* `update` - (Defaults to 3 mins) Used when update the Group Metric Rule.
* `delete` - (Defaults to 3 mins) Used when delete the Group Metric Rule.

## Import

Cloud Monitor Service Group Metric Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_group_metric_rule.example <rule_id>
```
