---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_alert"
description: |-
  Provides a Alicloud log alert resource.
---

# alicloud_log_alert

Log alert is a unit of log service, which is used to monitor and alert the user's logstore status information.
Log Service enables you to configure alerts based on the charts in a dashboard to monitor the service status in real time.

For information about SLS Alert and how to use it, see [SLS Alert Overview](https://www.alibabacloud.com/help/en/doc-detail/209202.html)

-> **NOTE:** Available since v1.78.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_alert&exampleId=95292d19-57da-ce57-7642-9f8788f163adb3198a22&activeTab=example&spm=docs.r.log_alert.0.95292d1957&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  name        = "terraform-example-${random_integer.default.result}"
  description = "terraform-example"
}

resource "alicloud_log_store" "example" {
  project               = alicloud_log_project.example.name
  name                  = "example-store"
  retention_period      = 3650
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_log_alert" "example" {
  project_name      = alicloud_log_project.example.name
  alert_name        = "example-alert"
  alert_displayname = "example-alert"
  condition         = "count> 100"
  dashboard         = "example-dashboard"
  schedule {
    type            = "FixedRate"
    interval        = "5m"
    hour            = 0
    day_of_week     = 0
    delay           = 0
    run_immediately = false
  }
  query_list {
    logstore    = alicloud_log_store.example.name
    chart_title = "chart_title"
    start       = "-60s"
    end         = "20s"
    query       = "* AND aliyun"
  }
  notification_list {
    type        = "SMS"
    mobile_list = ["12345678", "87654321"]
    content     = "alert content"
  }
  notification_list {
    type       = "Email"
    email_list = ["aliyun@alibaba-inc.com", "tf-example@123.com"]
    content    = "alert content"
  }
  notification_list {
    type        = "DingTalk"
    service_uri = "www.aliyun.com"
    content     = "alert content"
  }
}
```

Basic Usage for new alert

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_alert&exampleId=c21c7650-789a-fe6a-59cf-81dc055a64d950d2b31e&activeTab=example&spm=docs.r.log_alert.1.c21c765078&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
}

resource "alicloud_log_store" "example" {
  project_name          = alicloud_log_project.example.project_name
  logstore_name         = "example-store"
  retention_period      = 3650
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_log_alert" "example-2" {
  version           = "2.0"
  type              = "default"
  project_name      = alicloud_log_project.example.project_name
  alert_name        = "example-alert"
  alert_displayname = "example-alert"
  mute_until        = "1632486684"
  no_data_fire      = "false"
  no_data_severity  = 8
  send_resolved     = true
  auto_annotation   = true
  schedule {
    type            = "FixedRate"
    interval        = "5m"
    hour            = 0
    day_of_week     = 0
    delay           = 0
    run_immediately = false
  }
  query_list {
    store          = alicloud_log_store.example.logstore_name
    store_type     = "log"
    project        = alicloud_log_project.example.project_name
    region         = "cn-heyuan"
    chart_title    = "chart_title"
    start          = "-60s"
    end            = "20s"
    query          = "* AND aliyun | select count(1) as cnt"
    power_sql_mode = "auto"
    dashboard_id   = "example-dashboard"
  }
  query_list {
    store          = alicloud_log_store.example.logstore_name
    store_type     = "log"
    project        = alicloud_log_project.example.project_name
    region         = "cn-heyuan"
    chart_title    = "chart_title"
    start          = "-60s"
    end            = "20s"
    query          = "error | select count(1) as error_cnt"
    power_sql_mode = "enable"
    dashboard_id   = "example-dashboard"
  }
  labels {
    key   = "env"
    value = "test"
  }
  annotations {
    key   = "title"
    value = "alert title"
  }
  annotations {
    key   = "desc"
    value = "alert desc"
  }
  annotations {
    key   = "test_key"
    value = "test value"
  }
  group_configuration {
    type   = "custom"
    fields = ["cnt"]
  }
  policy_configuration {
    alert_policy_id  = "sls.bultin"
    action_policy_id = "sls_test_action"
    repeat_interval  = "4h"
  }
  severity_configurations {
    severity = 8
    eval_condition = {
      condition       = "cnt > 3"
      count_condition = "__count__ > 3"
    }
  }
  severity_configurations {
    severity = 6
    eval_condition = {
      condition       = ""
      count_condition = "__count__ > 0"
    }
  }
  severity_configurations {
    severity = 2
    eval_condition = {
      condition       = ""
      count_condition = ""
    }
  }
  join_configurations {
    type      = "cross_join"
    condition = ""
  }
}
```

Basic Usage for alert template

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_alert&exampleId=cea67a8f-cee7-ce99-008f-0fa3e60f113cca6b547a&activeTab=example&spm=docs.r.log_alert.2.cea67a8fce&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
}

resource "alicloud_log_store" "example" {
  project_name          = alicloud_log_project.example.project_name
  logstore_name         = "example-store"
  retention_period      = 3650
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_log_alert" "example-3" {
  version           = "2.0"
  type              = "tpl"
  project_name      = alicloud_log_project.example.project_name
  alert_name        = "example-alert"
  alert_displayname = "example-alert"
  mute_until        = "1632486684"
  schedule {
    type            = "FixedRate"
    interval        = "5m"
    hour            = 0
    day_of_week     = 0
    delay           = 0
    run_immediately = false
  }
  template_configuration {
    id          = "sls.app.sls_ack.node.down"
    type        = "sys"
    lang        = "cn"
    annotations = {}
    tokens = {
      "interval_minute"        = "5"
      "default.action_policy"  = "sls.app.ack.builtin"
      "default.severity"       = "6"
      "sendResolved"           = "false"
      "default.project"        = "${alicloud_log_project.example.project_name}"
      "default.logstore"       = "k8s-event"
      "default.repeatInterval" = "4h"
      "trigger_threshold"      = "1"
      "default.clusterId"      = "example-cluster-id"
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_log_alert&spm=docs.r.log_alert.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `version` - (Optional, String, Available in 1.161.0+) The version of alert, new alert is 2.0.
* `type` - (Optional, String, Available in 1.161.0+) The type of new alert, `default` for custom alert, `tpl` for template alert.
* `project_name` - (Required, ForceNew, String) The project name.
* `alert_name` - (Required, ForceNew, String) Name of logstore for configuring alarm service.
* `alert_displayname` - (Required, String) Alert displayname.
* `alert_description` - (Optional, String) Alert description.
* `condition` - (Optional, Deprecated, String) Conditional expression, such as: count> 100, Deprecated from 1.161.0+.
* `dashboard` - (Optional, Deprecated, String) The name of the dashboard associated with the alarm. The name of the instrument cluster associated with the alarm. If there is no such instrument cluster, terraform will help you create an empty instrument cluster, Deprecated from 1.161.0+.
* `mute_until` - (Optional, Computed, Int) Timestamp, notifications before closing again.
* `throttling` - (Optional, Deprecated, String) Notification interval, default is no interval. Support number + unit type, for example 60s, 1h, Deprecated from 1.161.0+.
* `notify_threshold` - (Optional, Deprecated, Int) Notification threshold, which is not notified until the number of triggers is reached. The default is 1, Deprecated from 1.161.0+.
* `threshold` - (Optional, Computed, Int, Available in 1.161.0+) Evaluation threshold, alert will not fire until the number of triggers is reached. The default is 1.
* `no_data_fire` - (Optional, Bool, Available in 1.161.0+) Switch for whether new alert fires when no data happens, default is false.
* `no_data_severity` - (Optional, Int, Available in 1.161.0+) when no data happens, the severity of new alert.
* `send_resolved` - (Optional, Bool, Available in 1.161.0+) when new alert is resolved, whether to notify, default is false.
* `auto_annotation` - (Optional, Bool, Available in 1.164.0+) whether to add automatic annotation, default is false.
* `query_list` - (Optional, List) Multiple conditions for configured alarm query. This attribute is required before v1.203.0. See [`query_list`](#query_list) below.
* `notification_list` - (Optional, Deprecated, List) Alarm information notification list, Deprecated from 1.161.0+. See [`notification_list`](#notification_list) below.
* `labels` - (Optional, List, Available in 1.161.0+) Labels for new alert. See [`labels`](#labels) below.
* `annotations` - (Optional, List, Available in 1.161.0+) Annotations for new alert. See [`annotations`](#annotations) below.
* `policy_configuration` - (Optional, List, Available in 1.161.0+) Policy configuration for new alert. See [`policy_configuration`](#policy_configuration) below.
* `group_configuration` - (Optional, List, Available in 1.161.0+) Group configuration for new alert. See [`group_configuration`](#group_configuration) below.
* `severity_configurations` - (Optional, List, Available in 1.161.0+) Severity configuration for new alert. See [`severity_configurations`](#severity_configurations) below.
* `join_configurations` - (Optional, List, Available in 1.161.0+) Join configuration for different queries. See [`join_configurations`](#join_configurations) below.
* `template_configuration` - (Optional, List, Available in 1.203.0+) Template configuration for alert, when `type` is `tpl`. See [`template_configuration`](#template_configuration) below.
* `schedule_interval` - (Optional, Deprecated, String) Execution interval. 60 seconds minimum, such as 60s, 1h. Deprecated from 1.176.0+. use interval in schedule. This parameter conflicts with `schedule`.
* `schedule_type` - (Optional, Deprecated, String)  Defaults to `FixedRate`. No need to configure this parameter. Deprecated from 1.176.0+. use type in schedule. This parameter conflicts with `schedule`.
* `schedule` - (Optional, List, Available in 1.176.0+) schedule for alert. See [`schedule`](#schedule) below. This parameter conflicts with `schedule_type`, `schedule_interval`.

---

### `query_list`

* `project` - (Optional, String, Available in 1.161.0+) Query project.
* `region` - (Optional, String, Available in 1.161.0+) Query project region.
* `role_arn` - (Optional, String) Query project store's ARN.
* `dashboard_id` - (Optional, String, Available in 1.161.0+) Query dashboard id.
* `chart_title` - (Optional, String) Chart title, optional from 1.161.0+.
* `logstore` - (Optional, Deprecated, String) Query logstore, use store for new alert, Deprecated from 1.161.0+.
* `store` - (Optional, String, Available in 1.161.0+) Query store for new alert.
* `store_type` - (Optional, String, Available in 1.161.0+) Query store type for new alert, including log,metric,meta.
* `query` - (Required, String) Query corresponding to chart. example: * AND aliyun.
* `start` - (Required, String) Begin time. example: -60s.
* `end` - (Required, String) End time. example: 20s.
* `time_span_type` - (Optional, String) Defaults to `Custom`. No need to configure this parameter.
* `power_sql_mode` - (Optional, String, Available in 1.164.0+) default disable, whether to use power sql. support auto, enable, disable. Valid values: `auto`, `enable`, `disable`.

---

### `notification_list`

* `type` - (Required, String) Notification type. support Email, SMS, DingTalk, MessageCenter.
* `content` - (Required, String) Notice content of alarm.
* `service_uri` - (Optional, String) Request address.
* `mobile_list` - (Optional, Set) SMS sending mobile number.
* `email_list` - (Optional, Set) Email address list.

---

### `labels`

* `key` - (Required, String) Labels's key for new alert.
* `value` - (Required, String) Labels's value for new alert.

---

### `annotations`

* `key` - (Required, String) Annotations's key for new alert.
* `value` - (Required, String) Annotations's value for new alert.

---

### `policy_configuration`

* `alert_policy_id` - (Required, String) Alert Policy Id.
* `action_policy_id` - (Optional, String) Action Policy Id.
* `repeat_interval` - (Required, String) Repeat interval used by alert policy, 1h, 1m.e.g.

---

### `group_configuration`

* `type` - (Required, String) Group configuration type, including `no_group`, `labels_auto`, custom.
* `fields` - (Optional, Set) Group configuration's fields list when type is custom.

---

### `severity_configurations`

* `severity` - (Required, Int) Severity for new alert, including 2,4,6,8,10 for Report,Low,Medium,High,Critical.
* `eval_condition` - (Required, Map) Severity when this condition is met. The map supports `condition` (condition for each row) and `count_condition` (count's condition for the rows met condition above) keys.

---

### `join_configurations`

* `type` - (Required, String) Join type, including `cross_join`, `inner_join`, `left_join`, `right_join`, `full_join`, `left_exclude`, `right_exclude`, concat, `no_join`.
* `condition` - (Required, String) Join condition.

---

### `template_configuration`

* `id` - (Required, String) Alert template id.
* `type` - (Required, String) Alert template type including `sys`, `user`.
* `lang` - (Optional, String) Alert template language including `cn`, `en`.
* `tokens` - (Optional, Map) Alert template tokens.
* `annotations` - (Optional, Map) Alert template annotations.

---

### `schedule`

* `type` - (Required, String) including FixedRate,Hourly,Daily,Weekly,Cron.
* `interval` - (Optional, String) Execution interval. 60 seconds minimum, such as 60s, 1h. used when type is FixedRate.
* `cron_expression` - (Optional, String) Cron expression when type is Cron.
* `day_of_week` - (Optional, Int) Day of week when type is Weekly, including 0,1,2,3,4,5,6, 0 for Sunday, 1 for Monday
* `hour` - (Optional, Int) Hour of day when type is Weekly/Daily.
* `delay` - (Optional, Int) Delay time for schedule.
* `run_immediately` - (Optional, Bool) Whether to run the alert immediately.
* `time_zone` - (Optional, String) Time zone for schedule.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the log alert. It formats of `<project>:<alert_name>`.

## Import

Log alert can be imported using the id, e.g.

```shell
$ terraform import alicloud_log_alert.example tf-log:tf-log-alert
```
