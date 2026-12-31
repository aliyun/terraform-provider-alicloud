---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_alerts"
description: |-
  Provides a list of Sls Alert owned by an Alibaba Cloud account.
---

# alicloud_sls_alerts

This data source provides Sls Alert available to the user.[What is Alert](https://next.api.alibabacloud.com/document/Sls/2020-12-30/CreateAlert)

-> **NOTE:** Available since v1.250.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "alert_name" {
  default = "openapi-terraform-alert"
}

variable "project_name" {
  default = "terraform-alert-example"
}

resource "alicloud_log_project" "defaultINsMgl" {
  description = "terraform-alert-example"
  name        = "terraform-alert-example"
}


resource "alicloud_sls_alert" "default" {
  configuration {
    type    = "tpl"
    version = "2"
    query_list {
      query          = "* | select *"
      time_span_type = "Relative"
      start          = "-15m"
      end            = "now"
      store_type     = "log"
      project        = alicloud_log_project.defaultINsMgl.id
      store          = "alert"
      region         = "cn-beijing"
      power_sql_mode = "disable"
      chart_title    = "wkb-chart"
      dashboard_id   = "wkb-dashboard"
      ui             = "{}"
      role_arn       = "acs:ram::1654218965343050:role/aliyunslsalertmonitorrole"
    }
    query_list {
      store_type = "meta"
      store      = "user.rds_ip_whitelist"
    }
    query_list {
      store_type = "meta"
      store      = "myexample1"
    }
    group_configuration {
      type   = "no_group"
      fields = ["a", "b"]
    }
    join_configurations {
      type      = "no_join"
      condition = "aa"
    }
    join_configurations {
      type      = "cross_join"
      condition = "qqq"
    }
    join_configurations {
      type      = "inner_join"
      condition = "fefefe"
    }
    severity_configurations {
      severity = "6"
      eval_condition {
        condition       = "__count__ > 1"
        count_condition = "cnt > 0"
      }
    }
    labels {
      key   = "a"
      value = "b"
    }
    annotations {
      key   = "x"
      value = "y"
    }
    auto_annotation = true
    send_resolved   = false
    threshold       = "1"
    no_data_fire    = false
    sink_event_store {
      enabled     = true
      endpoint    = "cn-shanghai-intranet.log.aliyuncs.com"
      project     = "wkb-wangren"
      event_store = "alert"
      role_arn    = "acs:ram::1654218965343050:role/aliyunlogetlrole"
    }
    sink_cms {
      enabled = false
    }
    sink_alerthub {
      enabled = false
    }
    template_configuration {
      template_id = "sls.app.ack.autoscaler.cluster_unhealthy"
      type        = "sys"
      version     = "1.0"
      lang        = "cn"
    }
    condition_configuration {
      condition       = "cnt > 3"
      count_condition = "__count__ < 3"
    }
    policy_configuration {
      alert_policy_id  = "sls.builtin.dynamic"
      action_policy_id = "wkb-action"
      repeat_interval  = "1m"
    }
    dashboard        = "internal-alert"
    mute_until       = "0"
    no_data_severity = "6"
    tags             = ["wkb", "wangren", "sls"]
  }
  alert_name   = var.alert_name
  project_name = alicloud_log_project.defaultINsMgl.id
  schedule {
    type            = "Cron"
    run_immdiately  = true
    time_zone       = "+0800"
    delay           = "10"
    cron_expression = "0/5 * * * *"
  }
  display_name = "openapi-terraform"
  description  = "create alert"
}

data "alicloud_sls_alerts" "default" {
  ids          = ["${alicloud_sls_alert.default.id}"]
  name_regex   = alicloud_sls_alert.default.alert_name
  project_name = alicloud_log_project.defaultINsMgl.id
}

output "alicloud_sls_alert_example_id" {
  value = data.alicloud_sls_alerts.default.alerts.0.id
}
```

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, String) Project Name
* `ids` - (Optional, Computed, List) A list of Alert IDs. The value is formulated as `<project_name>:<alert_name>`.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Alert IDs.
* `names` - (List) A list of name of Alerts.
* `alerts` - A list of Alert Entries.

---

### `alerts`

The alerts supports the following attributes:

* `alert_name` - (String) Alert rule ID, unique under Project
* `configuration` - Detailed configuration of alarm monitoring rules
* `description` - (String) Compatible fields, set to empty strings.
* `display_name` - (String) Display name of the alarm rule
* `schedule` - Check the frequency-dependent configuration
* `id` - (String) The ID of the resource supplied above.

---

### `alerts-configuration`

The configuration supports the following attributes:

* `annotations` - Label.
* `auto_annotation` - (Bool) Whether to turn on automatic labeling. Defaults to `true`. Valid values: `true`: The automatic annotation function is enabled, and the system automatically adds information such `as__county__to` the alarm. For more information, see Automatic Labeling. `false`: Turn off the automatic annotation function.
* `condition_configuration` - Alarm trigger condition.
* `dashboard` - (String) The instrument cluster associated with the alarm. It is recommended to set to internal-alert-analysis.
* `group_configuration` - Group evaluation configuration.
* `join_configurations` - Set operation configuration.
* `labels` - Label.
* `mute_until` - (Int) Second-level timestamp representing the temporary shutdown deadline.
* `no_data_fire` - (Bool) Whether no data triggers an alarm. Defaults to `false`. Valid values: `true`: If the number of times the query and analysis results (if there are multiple results, the result after the collection operation) is no data exceeds the continuous trigger threshold, an alarm is generated. `false`: Turn off the no data alarm function.
* `no_data_severity` - (Int) Alarm severity when no data triggers an alarm.
* `policy_configuration` - Alert policy configuration.
* `query_list` - Query the statistical list.
* `send_resolved` - (Bool) Whether to send a recovery notification. Defaults to `false`. Valid values: `true`: A recovery alarm is triggered when the alarm is restored. `false`: Turn off the alarm recovery notification function.
* `severity_configurations` - Trigger condition, set at least one trigger condition.
* `sink_alerthub` - Configuration of Alerts Sent to Alerthub.
* `sink_cms` - Configure alerts sent to CloudMonitor.
* `sink_event_store` - Configuration of sending alarms to EventStore.
* `tags` - (List) Customize the category of alarm monitoring rules.
* `template_configuration` - Alarm rule template configuration.
* `threshold` - (Int) Set the continuous trigger threshold. When the cumulative number of triggers reaches this value, an alarm is generated. The statistics are not counted when the trigger condition is not met.
* `type` - (String) Fixed as default.
* `version` - (String) Fixed as 2.0.

---

### `alerts-configuration-annotations`

The annotations supports the following attributes:

* `key` - (String) Field name.
* `value` - (String) Field value.

---

### `alerts-configuration-condition_configuration`

The condition_configuration supports the following attributes:

* `condition` - (String) Data matching expression.
* `count_condition` - (String) The number of data items to determine the expression, indicating the number of data items that meet the conditions. Indicates that if there is data that is satisfied, it can be set to an empty string. In other cases, you need to set it to an expression, for example, **count** > 3.

---

### `alerts-configuration-group_configuration`

The group_configuration supports the following attributes:

* `fields` - (List) The field used for grouping evaluation.When type is set to custom, fields must be set.
* `type` - (String) Group evaluation type. Valid values: `no_group` (not grouped), `custom` (custom) and `labels_auto` (label automatic). Only applicable to time series data.

---

### `alerts-configuration-join_configurations`

The join_configurations supports the following attributes:

* `condition` - (String) When type is set to `inner_join`, `left_join`, `right_join`, `full_join`, `left_exclude`, or `right_exclude`, condition must be set, for example, set to $0.host = = $1.ip.
* `type` - (String) Collection operation type. Valid values: `cross_join` (Cartesian product), `inner_join` (inline), `left_join` (left joint), `right_join` (right link), `full_join` (full union), `left_exclude` (left repulsion), `right_exclude` (right repulsion), `concat` (stitching, traversing each dataset sequentially) and `no_join` (not merged, only the first dataset is taken).

---

### `alerts-configuration-labels`

The labels supports the following attributes:

* `key` - (String) Field name.
* `value` - (String) Field value.

---

### `alerts-configuration-policy_configuration`

The policy_configuration supports the following attributes:

* `action_policy_id` - (String) The ID of the action policy used.If the alert policy is in advanced mode and the selected alert policy is not configured with a dynamic action policy, set the actionPolicyId to an empty string.
* `alert_policy_id` - (String) Alarm policy ID.If it is in simple mode or normal mode, set it to sls.builtin.dynamic (dynamic alarm policy built into the system).For advanced mode, set it to the specified alarm policy ID.
* `repeat_interval` - (String) Repeat the waiting time. For example, 5m, 1H, etc.

---

### `alerts-configuration-query_list`

The query_list supports the following attributes:

* `chart_title` - (String) Chart Name.
* `dashboard_id` - (String) Dashboard ID.
* `end` - (String) End time. When storeType is set to log or metric, end must be set.
* `power_sql_mode` - (String) Whether to use exclusive SQL. The value is as follows: auto: automatic switching. enable: Starts. disable: disable.
* `project` - (String) Query the Project associated with the statistics.
* `query` - (String) Query and analysis statements. When storeType is set to log or metric, query is set to the query analysis statement. When storeType is set to meta, set query to an empty string.
* `region` - (String) Region of the target Project.
* `role_arn` - (String) The ARN of the RAM role required to access the data.
* `start` - (String) Start time. When storeType is set to log or metric, start must be set.
* `store` - (String) Query the Logstore, Metricstore, or resource data associated with the statistics. When storeType is set to log, store is set to the target Logstore. When storeType is set to metric, store is set to the target Metricstore. When storeType is set to meta, store is set to the target resource data name.
* `store_type` - (String) Query the data source type. The value is as follows: log: Logstore. metric: Time series Library. meta: resource data.
* `time_span_type` - (String) Time Type.
* `ui` - (String) Use of specific scene alarm front end.

---

### `alerts-configuration-severity_configurations`

The severity_configurations supports the following attributes:

* `eval_condition` - Trigger condition.
* `severity` - (Int) Alarm severity.

---

### `alerts-configuration-severity_configurations-eval_condition`

The eval_condition supports the following attributes:

* `condition` - (String) Data matching expression.When the data content does not need to be determined, set it to an empty string.In other cases, it needs to be set as an expression, for example, errCnt> 10.
* `count_condition` - (String) The number of pieces of data to determine the number of pieces of data to indicate how many pieces of data meet the conditions.If data exists, it is satisfied. Set it to an empty string.In other cases, it needs to be set as an expression, such `as__count__`> 3.

---

### `alerts-configuration-sink_alerthub`

The sink_alerthub supports the following attributes:

* `enabled` - (Bool) Open.

---

### `alerts-configuration-sink_cms`

The sink_cms supports the following attributes:

* `enabled` - (Bool) Open.

---

### `alerts-configuration-sink_event_store`

The sink_event_store supports the following attributes:

* `enabled` - (Bool) Open.
* `endpoint` - (String) SLS service endpoint.
* `event_store` - (String) Event Library Name.
* `project` - (String) Project Name.
* `role_arn` - (String) Roles used to write alarm data to the event Library.

---

### `alerts-configuration-template_configuration`

The template_configuration supports the following attributes:

* `annotations` - (Map) Template Annotations.
* `lang` - (String) Template Language.
* `template_id` - (String) Template ID.
* `tokens` - (Map) Template Variables.
* `type` - (String) Template Type.
* `version` - (String) Template Version.

---

### `alerts-schedule`

The schedule supports the following attributes:

* `cron_expression` - (String) Cron expression, the minimum accuracy is minutes, 24 hours. For example, 0 0/1 ** * means that the check is conducted every 1 hour from 00:00.When type is set to Cron, cronExpression must be set.
* `delay` - (Int) Timed task execution delay (unit: s).
* `interval` - (String) Fixed interval for scheduling.
* `run_immdiately` - (Bool) Dispatch immediately.
* `time_zone` - (String) The time zone where the Cron expression is located. The default value is null, indicating the eighth zone in the east.
* `type` - (String) Check the frequency type. Log Service checks the query and analysis results according to the frequency you configured. The values are as follows:Fixedate: checks query and analysis results at regular intervals.Cron: specifies the time interval by using the Cron expression, and checks the query and analysis results at the specified time interval.
