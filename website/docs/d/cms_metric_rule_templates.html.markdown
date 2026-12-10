---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_metric_rule_templates"
sidebar_current: "docs-alicloud-datasource-cms-metric-rule-templates"
description: |-
    Provides a list of Cms Metric Rule Templates to the user.
---

# alicloud_cms_metric_rule_templates

This data source provides the Cms Metric Rule Templates of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_metric_rule_templates" "ids" {
  ids = ["example_value"]
}
output "cms_metric_rule_template_id_1" {
  value = data.alicloud_cms_metric_rule_templates.ids.templates.0.id
}

data "alicloud_cms_metric_rule_templates" "nameRegex" {
  name_regex = "^my-MetricRuleTemplate"
}
output "cms_metric_rule_template_id_2" {
  value = data.alicloud_cms_metric_rule_templates.nameRegex.templates.0.id
}

data "alicloud_cms_metric_rule_templates" "keyword" {
  keyword = "^my-MetricRuleTemplate"
}
output "cms_metric_rule_template_id_3" {
  value = data.alicloud_cms_metric_rule_templates.nameRegex.templates.0.id
}

data "alicloud_cms_metric_rule_templates" "template_id" {
  template_id = "example_value"
}
output "cms_metric_rule_template_id_4" {
  value = data.alicloud_cms_metric_rule_templates.nameRegex.templates.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Valid values: `true` or `false`. Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Metric Rule Template IDs.
* `keyword` - (Optional, String) The name of the alert template. You can perform fuzzy search based on the template name.
* `metric_rule_template_name` - (Optional, String) The name of the alert template.
* `name_regex` - (Optional, String) A regex string to filter results by Metric Rule Template name.
* `template_id` - (Optional, String) The ID of the alert template.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Metric Rule Template names.
* `templates` - A list of Cms Metric Rule Templates.

---

### `templates`

The templates supports the following attributes:

* `alert_templates` - The details of alert rules that are generated based on the alert template.
* `description` - (String) The description of the alert template.
* `group_id` - (String) GroupId.
* `id` - (String) The ID of the Metric Rule Template.
* `metric_rule_template_name` - (String) The name of the alert template.
* `rest_version` - (String) The version of the alert template.

  -> **NOTE:** The version changes with the number of times that the alert template is modified.
* `template_id` - (String) The ID of the alert template.

---

### `templates-alert_templates`

The alert_templates supports the following attributes:

* `category` - (String) The abbreviation of the service name. Valid values: `ecs`, `rds`, `ads`, `slb`, `vpc`, `apigateway`, `cdn`, `cs`, `dcdn`, `ddos`, `eip`, `elasticsearch`, `emr`, `ess`, `hbase`, `iot_edge`, `kvstore_sharding`, `kvstore_splitrw`, `kvstore_standard`, `memcache`, `mns`, `mongodb`, `mongodb_cluster`, `mongodb_sharding`, `mq_topic`, `ocs`, `opensearch`, `oss`, `polardb`, `petadata`, `scdn`, `sharebandwidthpackages`, `sls`, `vpn`.
* `escalations` - The information about the trigger condition based on the alert level.
* `metric_name` - (String) The name of the metric.
* `namespace` - (String) The namespace of the service.
* `rule_name` - (String) The name of the alert rule.
* `selector` - (String) The extended dimension options of the alert.
* `webhook` - (String) The callback URL to which a POST request is sent when an alert is triggered based on the alert rule.

---

### `templates-alert_templates-escalations`

The escalations supports the following attributes:

* `critical` - The condition for triggering critical-level alerts.
* `info` - The condition for triggering info-level alerts.
* `warn` - The condition for triggering warn-level alerts.

---

### `templates-alert_templates-escalations-critical`

The critical supports the following attributes:

* `threshold` - (String) The threshold for critical-level alerts.
* `times` - (String) The consecutive number of times for which the metric value is measured before a critical-level alert is triggered.
* `comparison_operator` - (String) The comparison operator of the threshold for critical-level alerts.Valid values: `GreaterThanOrEqualToThreshold`, `GreaterThanThreshold`, `LessThanOrEqualToThreshold`, `LessThanThreshold`, `NotEqualToThreshold`, `GreaterThanYesterday`, `LessThanYesterday`, `GreaterThanLastWeek`, `LessThanLastWeek`, `GreaterThanLastPeriod`, `LessThanLastPeriod`.
* `statistics` - (String) The statistical aggregation method for critical-level alerts.

---

### `templates-alert_templates-escalations-info`

The info supports the following attributes:

* `statistics` - (String) The statistical aggregation method for info-level alerts.
* `threshold` - (String) The threshold for info-level alerts.
* `times` - (String) The consecutive number of times for which the metric value is measured before an info-level alert is triggered.
* `comparison_operator` - (String) The comparison operator of the threshold for info-level alerts.Valid values: `GreaterThanOrEqualToThreshold`, `GreaterThanThreshold`, `LessThanOrEqualToThreshold`, `LessThanThreshold`, `NotEqualToThreshold`, `GreaterThanYesterday`, `LessThanYesterday`, `GreaterThanLastWeek`, `LessThanLastWeek`, `GreaterThanLastPeriod`, `LessThanLastPeriod`.

---

### `templates-alert_templates-escalations-warn`

The warn supports the following attributes:

* `comparison_operator` - (String) The comparison operator of the threshold for warn-level alerts.Valid values: `GreaterThanOrEqualToThreshold`, `GreaterThanThreshold`, `LessThanOrEqualToThreshold`, `LessThanThreshold`, `NotEqualToThreshold`, `GreaterThanYesterday`, `LessThanYesterday`, `GreaterThanLastWeek`, `LessThanLastWeek`, `GreaterThanLastPeriod`, `LessThanLastPeriod`.
* `statistics` - (String) The statistical aggregation method for warn-level alerts.
* `threshold` - (String) The threshold for warn-level alerts.
* `times` - (String) The consecutive number of times for which the metric value is measured before a warn-level alert is triggered.
