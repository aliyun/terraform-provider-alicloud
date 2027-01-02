---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_alert_rule_v2"
description: |-
  Provides a Alicloud Cms Alert Rule V2 resource.
---

# alicloud_cms_alert_rule_v2

Provides a Cms Alert Rule V2 resource.

CloudMonitor 2.0 alert rules (Unified Action V2 OpenAPI, based on ManageAlertRules and QueryAlertRules).

For information about Cms Alert Rule V2 and how to use it, see [What is Alert Rule V2](https://next.api.alibabacloud.com/document/Cms/2024-03-30/ManageAlertRules).

-> **NOTE:** Available since v1.285.0.

-> **NOTE:** The newly added fields under `condition_config`, `datasource_config`, `observe_resource_config`, `query_config`, and `rca_config.enable_rca` are replacement fields. Adding or changing them after upgrading the provider plans a destroy and recreate of the alert rule. An unchanged existing configuration does not require a state migration. Review the plan and allow replacement before applying; see [Upgrade compatibility](#upgrade-compatibility).

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cms_alert_rule_v2&exampleId=6e622797-a599-2d94-9e32-e4edab9be5ab25c643a2&activeTab=example&spm=docs.r.cms_alert_rule_v2.0.6e622797a5&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-cms-alert-v2-r"
}

provider "alicloud" {
  region = "cn-shanghai"
  endpoints {
    cms = "metrics.cn-shanghai.aliyuncs.com"
  }
}

resource "alicloud_log_project" "default" {
  project_name = "${var.name}-sls"
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_alert_rule_v2" "default" {
  content_template = "umodel example alert on $${metric}"
  schedule_config {
    type          = "FIXED"
    interval_secs = "60"
  }
  datasource_config {
    type = "UMODEL"
  }
  action_integration_config {
    enabled = false
  }
  arms_integration_config {
    enabled = false
  }
  query_config {
    entity_type   = "apm.service"
    type          = "UMODEL_METRICSET_QUERY"
    entity_domain = "apm"
    metric        = "request_count"
    window_secs   = 60
    aggregate     = "AVG"
    label_filters {
      operator = "="
      value    = "web-server"
      name     = "app"
    }
    label_filters {
      operator = "="
      value    = "production"
      name     = "env"
    }
    metric_set = "apm.metric.apm.service"
  }
  display_name = var.name
  enabled      = true
  workspace    = alicloud_cms_workspace.default.id
  condition_config {
    operator      = "GT"
    type          = "UMODEL_METRICSET_CONDITION"
    severity      = "CRITICAL"
    duration_secs = "60"
    threshold     = 90
  }
  observe_resource_config {
    relation_type = "ALL"
    resources     = []
  }
  rca_config {
    enable_rca            = false
    digital_employee_name = "employee-a"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cms_alert_rule_v2&spm=docs.r.cms_alert_rule_v2.example&intl_lang=EN_US)

## Upgrade compatibility

The following newly added field groups use `ForceNew`. Changing an existing rule by adding or modifying any of these fields replaces that rule. Leaving a valid previous configuration unchanged produces no replacement solely because the provider was upgraded. Older configurations must first satisfy the documented conditional requirements, including `query_config.window_secs` and `aggregate` for UModel metric-set queries, `window_secs`, `log_set`, and `expr` for UModel log-set queries, and the fields required by the selected condition type.

| Configuration group | Replacement fields |
| --- | --- |
| `condition_config` | `no_data_alert_severity`, `no_data_alert_level`, `no_data_duration_secs`, `no_data_append_value`, `match_operator`, `match_field`, `match_value`, `count_operator`, `count_threshold`, `alert_count`, `min`, `max`, `sensitivity`, `abs_deviation`, `baseline_period`, `enable_severity_suppression` |
| `condition_config.triggers` | `triggers`, `expression_type`, `query_name`, `operator`, `threshold`, `min`, `max`, `logic_operator`, `conditions`, `condition`, `count_condition`, `match_field`, `match_operator`, `match_value`, `count_operator`, `count_threshold`, `duration_secs`, `severity` |
| `condition_config.triggers.conditions` | `expression_type`, `query_name`, `operator`, `threshold`, `min`, `max`, `sensitivity`, `abs_deviation`, `baseline_period` |
| `datasource_config` | `project`, `stores`, `stores.store`, `stores.store_type` |
| `observe_resource_config` | the block itself, `entity_domain`, `entity_type`, `resources`, `relation_type`, `namespace`, `product_category` |
| `query_config` | `log_set`, `window_secs`, `offset_secs`, `aggregate`, `group_type`, `group_field_list` |
| `query_config.queries` | `queries`, `name`, `expr`, `metric_set`, `metric`, `label_filters`, `label_filters.name`, `label_filters.operator`, `label_filters.value`, `time_unit`, `start`, `end`, `window` |
| `query_config.joinings` | `joinings`, `type`, `conditions`, `conditions.lhs_field`, `conditions.rhs_field`, `conditions.operator` |
| `rca_config` | `enable_rca` |

Before applying an upgrade or configuration change, run `terraform plan` and confirm that the rule's destroy/recreate action is acceptable. Apply the plan only when replacement is intended. Existing state remains in the current schema; no manual state edit is required.

## Argument Reference

The following arguments are supported:

* `action_integration_config` - (Optional, Computed, Set) Action integration configuration. See [`action_integration_config`](#action_integration_config) below.
* `annotations` - (Optional, Computed, Map) Annotations.
* `arms_integration_config` - (Optional, Computed, Set) ARMS integration configuration. See [`arms_integration_config`](#arms_integration_config) below.
* `call_source` - (Optional, String, Available since v2.9.0) The caller source identifier for internal integration channels such as `bailian` or `integrationCenter`, used to isolate call traffic from different sources. Ordinary OpenAPI calls do not need to set it. The value must not be empty. When configured, it is sent as the `callSource` query parameter of `ManageAlertRules` on Create, Update, and Delete. The API does not return this value, so importing a resource does not populate it automatically. Changing or removing the configuration performs an in-place update: the next request carries the new value or stops carrying the parameter. The API determines whether it accepts a change from a different source.
* `condition_config` - (Optional, Computed, Set) Unified alert condition configuration. See [`condition_config`](#condition_config) below.
* `content_template` - (Optional, Computed, String) The alert content template. The template is plain text that may reference alert fields through `${...}` placeholders resolved when the alert fires, for example `umodel test alert on ${metric}`.
* `datasource_config` - (Optional, ForceNew, Computed, Set) Unified data source configuration. See [`datasource_config`](#datasource_config) below.
* `display_name` - (Optional, Computed, String) The display name of the alert rule.
* `enabled` - (Optional, Computed, Bool) Specifies whether the alert rule is enabled.
* `labels` - (Optional, Computed, Map) Labels.
* `notify_config` - (Optional, Computed, Set) Unified notification configuration. See [`notify_config`](#notify_config) below.
* `observe_resource_config` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Observable resource configuration. See [`observe_resource_config`](#observe_resource_config) below.
* `rca_config` - (Optional, Computed, List, Available since v1.295.0) RCA configuration. See [`rca_config`](#rca_config) below.
* `query_config` - (Optional, Computed, Set) Unified query configuration. See [`query_config`](#query_config) below.
* `schedule_config` - (Optional, Computed, Set) Unified scheduling configuration. See [`schedule_config`](#schedule_config) below.
* `workspace` - (Optional, ForceNew, Computed, String) Workspace. The example creates and references a CloudMonitor workspace.

---

### `action_integration_config`

The action_integration_config supports the following:

* `actions` - (Optional, ForceNew, Computed, List) List of actions
* `enabled` - (Optional, ForceNew, Computed, Bool) Indicates whether action integration is enabled

---

### `arms_integration_config`

The arms_integration_config supports the following:

* `enabled` - (Optional, ForceNew, Computed, Bool) Specifies whether to enable ARMS integration.

---

### `condition_config`

The condition_config supports the following:

* `abs_deviation` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Minimum absolute deviation for a dynamic baseline condition. Differences smaller than this value do not trigger an alert. Must be greater than or equal to `0`.
* `aggregate` - (Optional, ForceNew, Computed, String) Aggregation function. Required for `APM_SIMPLE_CONDITION`. Valid values: `AVG`, `SUM`, `COUNT`, `CONTINUES`, `MAX`, `MIN`, `P50`, `P75`, `P90`, and `P99`.
* `baseline_period` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Dynamic baseline period. Valid values: `AUTO`, `DAILY`, `WEEKLY`, and `NONE`.
* `compare_list` - (Optional, ForceNew, Computed, List) Multiple comparison list. At least one entry is required for `APM_COMPOSITE_CONDITION`. See [`compare_list`](#condition_config-compare_list) below.
* `composite_escalation` - (Optional, Computed, List) The multi-metric composite trigger configuration. Required when `type = "CLOUD_MONITORING_CONDITION"` and `escalation_type = "COMPOSITE"`. If this is the only configured escalation block and `escalation_type` is omitted, `COMPOSITE` is inferred. See [`composite_escalation`](#condition_config-composite_escalation) below.
* `duration_secs` - (Optional, ForceNew, Computed, Int) Duration in seconds. Required for `PROMETHEUS_SIMPLE_CONDITION`, `UMODEL_METRICSET_CONDITION`, and `UMODEL_LOGSET_CONDITION`. For UModel metric-set multi conditions, either this global default or every trigger's `duration_secs` is required. Prometheus multi conditions do not support this global field; configure every trigger's `duration_secs` instead.
* `enable_severity_suppression` - (Optional, ForceNew, Computed, Bool, Available since v1.295.0) Whether only the highest-severity trigger is reported for the same entity. Serialized only for `UMODEL_METRICSET_MULTI_CONDITION` and `PROMETHEUS_MULTI_CONDITION`.
* `escalation_type` - (Optional, Computed, String) The escalation policy type for `CLOUD_MONITORING_CONDITION`. When exactly one of `simple_escalation` or `composite_escalation` is configured, this field may be omitted and `SIMPLE` or `COMPOSITE` is inferred respectively. Configuring both blocks requires an explicit type, and an explicit type must match the configured block. A new configuration with neither an escalation type nor an escalation block is invalid; existing refreshed configurations may omit it when no escalation change is requested. Valid values: `SIMPLE` and `COMPOSITE`. Existing rules refreshed or imported with `EXPRESS` or `PROMETHEUS` retain those read-only values; do not configure them for write operations.
* `express_escalation` - (Computed, List) Expression trigger configuration returned for a Cloud Monitoring expression condition. See [`express_escalation`](#condition_config-express_escalation) below.
* `legacy_raw` - (Computed, String) The original V1 condition JSON string returned when `type = "UNKNOWN_CONDITION"` and parsing fails.
* `legacy_type` - (Computed, String) Returned when `type = "UNKNOWN_CONDITION"`, indicating that this rule cannot be edited through the new API.
* `no_data_policy` - (Optional, Computed, String) No-data processing policy. Supported by `CLOUD_MONITORING_CONDITION`, `PROMETHEUS_SIMPLE_CONDITION`, `PROMETHEUS_MULTI_CONDITION`, `APM_SIMPLE_CONDITION`, and `APM_COMPOSITE_CONDITION`. Valid values: `NO_DATA_TO_OK`, `NO_DATA_TO_ALERT`, `KEEP_LAST_STATE`, and `APPEND_VALUE` (APM only). It is not currently supported by `UMODEL_METRICSET_CONDITION` or `UMODEL_METRICSET_MULTI_CONDITION`.
* `no_data_alert_severity` - (Optional, ForceNew, Computed, String, Available since v1.295.0) No-data alert severity for Prometheus simple and multi conditions. It requires `no_data_policy = "NO_DATA_TO_ALERT"` and is forbidden with other policies. Valid values: `CRITICAL`, `ERROR`, `WARNING`, `WARN`, and `INFO`. It is not currently supported by UModel metric-set conditions.
* `no_data_alert_level` - (Optional, ForceNew, Computed, String, Available since v1.295.0) No-data alert level for `SLS_MULTI_CONDITION`. Valid values: `CRITICAL`, `ERROR`, `WARNING`, `WARN`, and `INFO`.
* `no_data_duration_secs` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Reserved for future use. The Cms product currently rejects this field for UModel metric-set conditions; do not configure it.
* `no_data_append_value` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Value appended when an APM simple or composite condition uses `no_data_policy = "APPEND_VALUE"`. Explicit zero is supported.
* `match_operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Log match operator for `UMODEL_LOGSET_CONDITION`. Valid values: `PRESENT`, `NOT_PRESENT`, `CONTAINS`, `EQUALS`, and `REGEX`.
* `match_field` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Log field name. Required for `CONTAINS`, `EQUALS`, and `REGEX` log match operators.
* `match_value` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Log match value. Required for `CONTAINS`, `EQUALS`, and `REGEX` log match operators.
* `count_operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Log count comparison operator for `UMODEL_LOGSET_CONDITION`. Valid values: `GTE`, `GT`, `EQ`, `LTE`, and `LT`.
* `count_threshold` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Log count threshold for `UMODEL_LOGSET_CONDITION`. Explicit zero is supported.
* `alert_count` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Consecutive trigger count for `SLS_MULTI_CONDITION`.
* `triggers` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Trigger cases for SLS, UModel metric-set multi, and Prometheus multi conditions. At least one entry is required for those condition types. SLS entries use `condition` and `count_condition`; multi entries use `expression_type = "SIMPLE"` with `query_name`, or `COMPOSITE` with `logic_operator` and `conditions`. See [`triggers`](#condition_config-triggers) below.
* `max` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Upper range bound. Required together with `min` when a UModel metric-set simple condition uses `IN_RANGE` or `OUT_OF_RANGE`.
* `min` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Lower range bound. Required together with `max` when a UModel metric-set simple condition uses `IN_RANGE` or `OUT_OF_RANGE`.
* `operator` - (Optional, ForceNew, Computed, String) The comparison operator. Required for UModel metric-set simple and APM simple conditions. It is forbidden for Prometheus simple conditions; configure the comparison in PromQL instead. Supported operators include `GT`, `GE`, `GTE`, `LT`, `LE`, `LTE`, `EQ`, `NE`, `IN_RANGE`, `OUT_OF_RANGE`, `PRESENT`, `NOT_PRESENT`, `YOY_UP`, `YOY_DOWN`, `ABOVE_UPPER`, `BELOW_LOWER`, and `OUT_OF_BAND`, subject to the selected condition type.
* `prometheus` - (Computed, List) The PromQL trigger configuration returned for a Cloud Monitoring Prometheus condition. See [`prometheus`](#condition_config-prometheus) below.
* `relation` - (Optional, ForceNew, Computed, String) The logical relationship between conditions. Required for `APM_COMPOSITE_CONDITION`. Valid values: `AND` and `OR`.
* `sensitivity` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Dynamic baseline sensitivity. For UModel metric-set conditions, omitting it uses the server default `MEDIUM`. It is required for APM simple dynamic-baseline operators. `threshold`, `min`, and `max` must not be configured with `ABOVE_UPPER`, `BELOW_LOWER`, or `OUT_OF_BAND`. Valid values: `HIGH`, `MEDIUM`, and `LOW`.
* `severity` - (Optional, ForceNew, Computed, String) The severity level. Required for Prometheus simple, UModel metric-set simple, UModel log-set, and APM composite conditions. Valid values: `CRITICAL`, `ERROR`, `WARNING`, `WARN`, and `INFO`.
* `simple_escalation` - (Optional, Computed, List) Single-metric trigger configuration. Required when `type = "CLOUD_MONITORING_CONDITION"` and `escalation_type = "SIMPLE"`. If this is the only configured escalation block and `escalation_type` is omitted, `SIMPLE` is inferred. See [`simple_escalation`](#condition_config-simple_escalation) below.
* `threshold` - (Optional, ForceNew, Computed, Float) Comparison threshold. Required for ordinary UModel metric-set comparison operators, and for APM simple when `threshold_list` is absent. Explicit zero is supported where this field is valid. It is forbidden for Prometheus simple conditions; configure the comparison in PromQL instead. Do not configure it for range, presence, or dynamic-baseline operators that use their dedicated fields.
* `threshold_list` - (Optional, ForceNew, Computed, List) Multi-threshold list for APM simple conditions. See [`threshold_list`](#condition_config-threshold_list) below.
* `type` - (Required, ForceNew, String) The detection condition type. Valid values for Create and Update: `PROMETHEUS_SIMPLE_CONDITION`, `PROMETHEUS_MULTI_CONDITION`, `UMODEL_METRICSET_CONDITION`, `UMODEL_METRICSET_MULTI_CONDITION`, `UMODEL_LOGSET_CONDITION`, `APM_SIMPLE_CONDITION`, `APM_COMPOSITE_CONDITION`, `CLOUD_MONITORING_CONDITION`, and `SLS_MULTI_CONDITION`. `UNKNOWN_CONDITION` is a read-only fallback for existing unrecognized rules; do not configure it for write operations.
* `yoy_time_unit` - (Optional, ForceNew, Computed, String) Year-over-year time unit. Required when an APM simple condition uses `YOY_UP` or `YOY_DOWN`. Valid values: `minute`, `hour`, `day`, `week`, and `month`.
* `yoy_time_value` - (Optional, ForceNew, Computed, Int) Year-over-year time value. Required when an APM simple condition uses `YOY_UP` or `YOY_DOWN`.

---

### `condition_config-compare_list`

The condition_config-compare_list supports the following:

* `aggregate` - (Optional, ForceNew, Computed, String) Aggregation Function
* `operator` - (Optional, ForceNew, Computed, String) Comparison Operator
* `threshold` - (Optional, ForceNew, Computed, Float) Threshold
* `yoy_time_unit` - (Optional, ForceNew, Computed, String) Year-over-year time unit. This parameter takes effect only when operator=YOY_UP or YOY_DOWN.
* `yoy_time_value` - (Optional, ForceNew, Computed, Int) Year-over-year time value. This parameter takes effect only when operator=YOY_UP or YOY_DOWN.

---

### `condition_config-composite_escalation`

The condition_config-composite_escalation supports the following:

* `escalations` - (Optional, Computed, List) Ordered list of trigger conditions. At least one entry is required for a Cloud Monitoring `COMPOSITE` condition. See [`escalations`](#condition_config-composite_escalation-escalations) below.
* `relation` - (Optional, Computed, String) The logical relationship between multiple metrics. Required for a Cloud Monitoring `COMPOSITE` condition.
* `severity` - (Optional, Computed, String) Severity level. Required for a Cloud Monitoring `COMPOSITE` condition.
* `times` - (Optional, Computed, Int) Consecutive trigger count. Required and must be nonzero for a Cloud Monitoring `COMPOSITE` condition.

---

### `condition_config-express_escalation`

The condition_config-express_escalation supports the following:

* `raw_expression` - (Computed, String) Raw expression.
* `severity` - (Computed, String) Severity level.
* `times` - (Int, Computed) Consecutive trigger count.

---

### `condition_config-prometheus`

The condition_config-prometheus supports the following:

* `prom_ql` - (Computed, String) Prometheus query expression.
* `severity` - (Computed, String) Severity level.
* `times` - (Int, Computed) Consecutive trigger count.

---

### `condition_config-simple_escalation`

The condition_config-simple_escalation supports the following:

* `escalations` - (Optional, Computed, List) Ordered trigger condition list. At least one entry is required for a Cloud Monitoring `SIMPLE` condition. See [`escalations`](#condition_config-simple_escalation-escalations) below.
* `metric_name` - (Optional, Computed, String) Metric name. Required for a Cloud Monitoring `SIMPLE` condition.
* `period` - (Optional, Computed, Int) Collection period in seconds. Required and must be nonzero for a Cloud Monitoring `SIMPLE` condition.

---

### `condition_config-threshold_list`

The condition_config-threshold_list supports the following:

* `severity` - (Optional, ForceNew, Computed, String) Severity level.
* `threshold` - (Optional, ForceNew, Computed, Float) Threshold.

---

### `condition_config-triggers`

The condition_config-triggers supports the following:

* `expression_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Expression model for UModel metric-set multi and Prometheus multi conditions. Required for those types. Valid values: `SIMPLE` and `COMPOSITE`. Do not configure it for SLS.
* `query_name` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Name of a `query_config.queries` entry. Required for a multi `SIMPLE` trigger and not valid for `COMPOSITE` or SLS.
* `operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Comparison operator. Required for SLS and multi `SIMPLE` triggers. SLS uses `HAS_DATA`, `HAS_DATA_COUNT`, `HAS_DATA_MATCH`, or `HAS_DATA_MATCH_COUNT`; multi `SIMPLE` supports comparison and presence operators, with `IN_RANGE`/`OUT_OF_RANGE` supported only for UModel. Dynamic-baseline operators belong to COMPOSITE `conditions` and are not supported on a SIMPLE trigger.
* `threshold` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Numeric comparison threshold for a multi `SIMPLE` trigger. Required for comparison operators, including an explicit `0`. Use `min` and `max` instead for UModel `IN_RANGE` or `OUT_OF_RANGE`; omit it for presence operators.
* `min` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Lower bound for a UModel multi `SIMPLE` trigger using `IN_RANGE` or `OUT_OF_RANGE`. Not supported for Prometheus multi.
* `max` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Upper bound for a UModel multi `SIMPLE` trigger using `IN_RANGE` or `OUT_OF_RANGE`. Not supported for Prometheus multi.
* `logic_operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Logical operator for a multi `COMPOSITE` trigger. Required for `COMPOSITE`. Valid values: `AND`, `OR`, and `UNLESS`.
* `conditions` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Child conditions for a multi `COMPOSITE` trigger. At least one entry is required. See [`conditions`](#condition_config-triggers-conditions) below.
* `condition` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS match expression, preserved verbatim. Required for SLS and not valid for UModel metric-set multi or Prometheus multi trigger cases.
* `count_condition` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Count match expression, preserved verbatim. Required for SLS trigger cases.
* `match_field` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Deprecated SLS match field. Do not use it on the SLS write path; use `condition` instead.
* `match_operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Deprecated SLS match operator. Do not use it on the SLS write path; use `condition` instead.
* `match_value` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Deprecated SLS match value. Do not use it on the SLS write path; use `condition` instead.
* `count_operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Deprecated SLS count comparison operator. Do not use it on the SLS write path; use `count_condition` instead.
* `count_threshold` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Deprecated SLS match-count threshold. Do not use it on the SLS write path; use `count_condition` instead. This field is retained only for Read and Import of existing remote objects.
* `duration_secs` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Trigger duration in seconds. Required for every Prometheus multi trigger. UModel metric-set multi triggers may use it instead of the global `condition_config.duration_secs`.
* `severity` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Severity level. Required for SLS, UModel metric-set multi, and Prometheus multi trigger cases. All trigger cases must be configured in canonical severity order `CRITICAL`, `ERROR`, `WARN`/`WARNING`, `INFO`; entries with equal severity retain their relative order. The first matching trigger fires.

---

### `condition_config-triggers-conditions`

The condition_config-triggers-conditions supports the following:

* `expression_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Child expression model. Valid values: `SIMPLE`. The provider omits this fixed field from write requests and normalizes an omitted API response to `SIMPLE` in state.
* `query_name` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Name of a `query_config.queries` entry referenced by this child condition. Required for every child condition.
* `operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Child comparison operator. Required for every child condition. `ABOVE_UPPER`, `BELOW_LOWER`, and `OUT_OF_BAND` are supported only for `UMODEL_METRICSET_MULTI_CONDITION`, not Prometheus multi conditions. Prometheus multi children also reject `IN_RANGE`, `OUT_OF_RANGE`, `min`, and `max`.
* `threshold` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Numeric child threshold for comparison operators, including an explicit `0`. Must be omitted for `ABOVE_UPPER`, `BELOW_LOWER`, and `OUT_OF_BAND`.
* `min` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Child lower bound. Required with `max` for UModel `IN_RANGE` and `OUT_OF_RANGE`. Must be omitted for Prometheus multi children and for `ABOVE_UPPER`, `BELOW_LOWER`, and `OUT_OF_BAND`.
* `max` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Child upper bound. Required with `min` for UModel `IN_RANGE` and `OUT_OF_RANGE`. Must be omitted for Prometheus multi children and for `ABOVE_UPPER`, `BELOW_LOWER`, and `OUT_OF_BAND`.
* `sensitivity` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Dynamic-baseline sensitivity used by `ABOVE_UPPER`, `BELOW_LOWER`, and `OUT_OF_BAND` in UModel metric-set multi conditions. If omitted, the server defaults to `MEDIUM`. Valid values: `HIGH`, `MEDIUM`, and `LOW`.
* `abs_deviation` - (Optional, ForceNew, Computed, Float, Available since v1.295.0) Absolute deviation dead zone for dynamic-baseline operators. `0` means no dead-zone limit.
* `baseline_period` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Dynamic-baseline period. Valid values: `AUTO`, `DAILY`, `WEEKLY`, and `NONE`.

---

### `condition_config-simple_escalation-escalations`

The condition_config-simple_escalation-escalations supports the following:

* `comparison_operator` - (Optional, Computed, String) Comparison operator.
* `pre_condition` - (Optional, Computed, String) Precondition.
* `severity` - (Optional, Computed, String) Severity level. Valid values: `CRITICAL`, `ERROR`, `WARNING`, and `INFO`.
* `statistics` - (Optional, Computed, String) Statistical method.
* `threshold` - (Optional, Computed, String) Threshold.
* `times` - (Optional, Computed, Int) Consecutive trigger count.

---

### `condition_config-composite_escalation-escalations`

The condition_config-composite_escalation-escalations supports the following:

* `comparison_operator` - (Optional, Computed, String) Comparison operator.
* `metric_name` - (Optional, Computed, String) Metric name.
* `period` - (Optional, Computed, Int) Collection period in seconds.
* `pre_condition` - (Optional, Computed, String) Precondition.
* `statistics` - (Optional, Computed, String) Statistical method.
* `threshold` - (Optional, Computed, String) Threshold.

---

### `datasource_config`

The datasource_config supports the following:

* `instance_id` - (Optional, ForceNew, Computed, String) The Prometheus instance ID. Required when `type` is `PROMETHEUS` or `VIRTUAL_PROMETHEUS`.
* `legacy_raw` - (Computed, String) The original V1 datasource JSON string returned when type=UNKNOWN and parsing fails. The frontend displays this string in read-only mode.
* `legacy_type` - (Computed, String) Returned when type=UNKNOWN, indicating that this rule cannot be edited by using the new API.
* `product_category` - (Optional, Computed, String) The cloud service category. Used by Cloud Monitoring data sources.
* `project` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS project name. Required when `type = "SLS"`; all stores share this project.
* `stores` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Ordered SLS store list. At least one entry is required for SLS, and each entry requires `store` and `store_type`. See [`stores`](#datasource_config-stores) below.
* `region_id` - (Optional, ForceNew, Computed, String) The region ID. By default, the value is the same as the region where the rule resides.
* `type` - (Required, ForceNew, String) The data source type. Valid values for Create and Update: `PROMETHEUS`, `VIRTUAL_PROMETHEUS`, `UMODEL`, `APM`, `XTRACE`, `EBPF`, `RUM`, `CLOUD_MONITORING`, and `SLS`. `UNKNOWN` is a read-only fallback for existing unrecognized rules; do not configure it for write operations.

---

### `datasource_config-stores`

The datasource_config-stores supports the following:

* `store` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS store name. Required for each SLS store entry.
* `store_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS store type. Required for each SLS store entry. Valid values: `LOG` and `METRIC`.

---

### `notify_config`

The notify_config supports the following:

* `active_days` - (Optional, ForceNew, Computed, List) The days of the week on which notifications are sent, 1-7 (type=DIRECT_NOTIFY). Defaults to `1`, `2`, `3`, `4`, `5`, `6`, `7`
* `active_end_time` - (Optional, ForceNew, Computed, String) The daily end time of the effective notification period (HH:mm, type=DIRECT_NOTIFY). Defaults to `23:59`
* `active_start_time` - (Optional, ForceNew, Computed, String) The daily start time of the effective notification period (HH:mm, type=DIRECT_NOTIFY). Defaults to `00:00`
* `channels` - (Optional, ForceNew, Computed, List) The list of notification channels (type=DIRECT_NOTIFY) See [`channels`](#notify_config-channels) below.
* `notify_strategies` - (Optional, ForceNew, Computed, List) List of notification policy IDs (type=NOTIFY_POLICY, up to 1 for the current business)
* `silence_time_secs` - (Optional, ForceNew, Computed, Int) The channel silence period in seconds (type=DIRECT_NOTIFY). Defaults to `86400`
* `type` - (Required, ForceNew, String) Notification configuration type. Valid values: `DIRECT_NOTIFY` and `NOTIFY_POLICY`
* `utc_offset` - (Optional, ForceNew, Computed, String) UTC time zone offset (type=DIRECT_NOTIFY). Defaults to `+08:00`

---

### `notify_config-channels`

The notify_config-channels supports the following:

* `identifiers` - (Optional, ForceNew, Computed, List) List of channel identifiers
* `type` - (Optional, ForceNew, Computed, String) Notification Channel Type

---

### `query_config`

The query_config supports the following:

The current service returns `ParameterInvalid` when `aggregate`, `window_secs`, or `offset_secs` is used with `UMODEL_METRICSET_MULTI_QUERY`. The Provider preserves this narrow runtime restriction and does not serialize those fields for that type during Create or full Update.

* `aggregate` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Aggregation function for UModel metric-set and log-set queries. Required for `UMODEL_METRICSET_QUERY`. Valid values: `AVG`, `MAX`, `MIN`, `SUM`, and `LAST`.
* `dimensions` - (Optional, Computed, List) Ordered dimension list for `CLOUD_MONITORING_QUERY`. Each dimension is a key-value string mapping. See [`dimensions`](#query_config-dimensions) below.
* `enable_data_complete_check` - (Optional, ForceNew, Computed, Bool) Whether to enable the data completeness check for `PROMETHEUS_SINGLE_QUERY` and `PROMETHEUS_MULTI_QUERY`. Explicit `false` is supported.
* `entity_domain` - (Optional, ForceNew, Computed, String) Domain to which the entity belongs for UModel metric-set, metric-set multi, and log-set queries.
* `entity_fields` - (Optional, ForceNew, Computed, List) List of entity fields to return for UModel metric-set, metric-set multi, and log-set queries. See [`entity_fields`](#query_config-entity_fields) below.
* `entity_filters` - (Optional, ForceNew, Computed, List) The list of entity filter conditions for UModel metric-set, metric-set multi, and log-set queries. See [`entity_filters`](#query_config-entity_filters) below.
* `entity_type` - (Optional, ForceNew, Computed, String) Entity type for UModel metric-set, metric-set multi, and log-set queries.
* `expr` - (Optional, ForceNew, Computed, String) Prometheus or UModel metric-set/log-set query expression. Required for `UMODEL_LOGSET_QUERY`.
* `filter_list` - (Optional, ForceNew, Computed, List) The APM filter condition list (type=APM_MULTI_QUERY). See [`filter_list`](#query_config-filter_list) below.
* `group_id` - (Optional, Computed, String) Resource group ID. Used when `type = "CLOUD_MONITORING_QUERY"` and `relation_type = "GROUP"`.
* `group_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS query grouping type. Valid values: `none`, `label`, and `custom`.
* `group_field_list` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Ordered SLS custom grouping field names. Use only with `group_type = "custom"`; for example, `["hostName"]`.
* `joinings` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Ordered SLS query joins. See [`joinings`](#query_config-joinings) below.
* `label_filters` - (Optional, ForceNew, Computed, List) List of label filter conditions for UModel metric-set and log-set queries. See [`label_filters`](#query_config-label_filters) below.
* `legacy_raw` - (Computed, String) The raw V1 query JSON string returned when type=UNKNOWN_QUERY and parsing fails. The frontend displays this field as read-only only.
* `legacy_type` - (Computed, String) Returned when type=UNKNOWN_QUERY, indicating that this rule cannot be edited through the new API.
* `log_set` - (Optional, ForceNew, Computed, String, Available since v1.295.0) UModel log-set name. Required for `UMODEL_LOGSET_QUERY`.
* `measure_list` - (Optional, ForceNew, Computed, List) APM measure configuration list (type=APM_MULTI_QUERY) See [`measure_list`](#query_config-measure_list) below.
* `metric` - (Optional, ForceNew, Computed, String) Metric name for UModel metric-set and Cloud Monitoring queries.
* `metric_set` - (Optional, ForceNew, Computed, String) Metric set name (type=UMODEL_METRICSET_QUERY)
* `namespace` - (Optional, Computed, String) Cloud Monitor namespace (cloud service name, type=CLOUD_MONITORING_QUERY)
* `offset_secs` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Query window offset in seconds for UModel metric-set and log-set queries. Valid range: `0` to `86400`.
* `prom_ql` - (Computed, String) [Deprecated] Legacy PromQL field. Use Expr instead. The backend automatically normalizes this field to Expr.
* `queries` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Named or positional subqueries. At least one entry is required for `SLS_MULTI_QUERY`, `PROMETHEUS_MULTI_QUERY`, and `UMODEL_METRICSET_MULTI_QUERY`. Multi-condition `query_name` references must match a query `name`. See [`queries`](#query_config-queries) below.
* `relation_type` - (Optional, Computed, String) Resource association type (type=CLOUD_MONITORING_QUERY). Valid values: `INSTANCE`, `GROUP`, and `USER`.
* `service_id_list` - (Optional, ForceNew, Computed, List) Application Service ID List (type=APM_MULTI_QUERY)
* `type` - (Required, ForceNew, String) Query type. Supported values for Create and Update include `PROMETHEUS_SINGLE_QUERY`, `PROMETHEUS_MULTI_QUERY`, `UMODEL_METRICSET_QUERY`, `UMODEL_METRICSET_MULTI_QUERY`, `UMODEL_LOGSET_QUERY`, `APM_MULTI_QUERY`, `CLOUD_MONITORING_QUERY`, and `SLS_MULTI_QUERY`. `UNKNOWN_QUERY` is a read-only fallback for existing unrecognized rules; do not configure it for write operations.
* `window_secs` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Query window in seconds. Required for UModel metric-set and log-set queries. Valid range: `60` to `86400`.

---

### `query_config-dimensions`

The query_config-dimensions supports the following:

---

### `query_config-queries`

The query_config-queries supports the following:

* `name` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Unique query name, such as `$A`. Required for Prometheus and UModel metric-set multi queries and referenced by multi-condition `query_name`. Not valid for SLS.
* `expr` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS SPL or Prometheus PromQL expression. Required for SLS and Prometheus multi queries. Not valid for UModel metric-set multi queries.
* `metric_set` - (Optional, ForceNew, Computed, String, Available since v1.295.0) UModel metric-set name. Required for `UMODEL_METRICSET_MULTI_QUERY` and not valid for SLS or Prometheus multi queries.
* `metric` - (Optional, ForceNew, Computed, String, Available since v1.295.0) UModel metric name. Required for `UMODEL_METRICSET_MULTI_QUERY` and not valid for SLS or Prometheus multi queries.
* `label_filters` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Label filters for a UModel metric-set multi query. See [`label_filters`](#query_config-queries-label_filters) below.
* `time_unit` - (Optional, ForceNew, Computed, String, Available since v1.295.0) SLS subquery time unit. Valid values: `day`, `hour`, `minute`, and `second`.
* `start` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Inclusive SLS start offset in the selected time unit. Configure at least one of `start` or `end`, or configure `window` instead. `start` and `end` may be configured independently or together. Explicit zero is supported.
* `end` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Exclusive SLS end offset in the selected time unit. Configure at least one of `start` or `end`, or configure `window` instead. It is mutually exclusive with `window`.
* `window` - (Optional, ForceNew, Computed, Int, Available since v1.295.0) Relative SLS query window in the selected time unit. It is mutually exclusive with `start` and `end`. At least one of `window`, `start`, or `end` is required.

---

### `query_config-queries-label_filters`

The query_config-queries-label_filters supports the following:

* `name` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Label name. Required for each filter.
* `operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Label comparison operator. Required for each filter. Valid values: `=`, `!=`, `=~`, and `!~`.
* `value` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Label value.

---

### `query_config-joinings`

The query_config-joinings supports the following:

* `type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Join type. Required for each joining. Valid values: `InnerJoin`, `LeftJoin`, `RightJoin`, `FullJoin`, `LeftExclude`, `RightExclude`, `CrossJoin`, `NoJoin`, and `Concat`.
* `conditions` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Join conditions. See [`conditions`](#query_config-joinings-conditions) below.

Joinings are positional, not an unordered set. At most two entries are supported: index `0` joins queries `0` and `1`, and index `1` joins queries `1` and `2`. The number of joinings must be one less than the number of queries.

---

### `query_config-joinings-conditions`

The query_config-joinings-conditions supports the following:

* `lhs_field` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Left-hand field in `$<query_index>.<field>` format. It must reference the left query joined at this position.
* `rhs_field` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Right-hand field in `$<query_index>.<field>` format. It must reference the right query joined at this position.
* `operator` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Join comparison operator. Valid values: `==`, `!=`, `<`, `>`, `<=`, and `>=`.

---

### `query_config-entity_fields`

The query_config-entity_fields supports the following:

* `field` - (Optional, ForceNew, Computed, String) Entity Field Name
* `value` - (Optional, ForceNew, Computed, String) Entity Field Value

---

### `query_config-entity_filters`

The query_config-entity_filters supports the following:

* `field` - (Optional, ForceNew, Computed, String) The entity filter field name.
* `operator` - (Optional, ForceNew, Computed, String) The entity filter operator. Valid values: `=` and `!=`.
* `value` - (Optional, ForceNew, Computed, String) The entity filter value.

---

### `query_config-filter_list`

The query_config-filter_list supports the following:

* `key` - (Optional, ForceNew, Computed, String) APM filter dimension key
* `type` - (Optional, ForceNew, Computed, String) The APM filter type. Valid values: `ALL`, `EQ`, `NE`, `CONTAIN`, `NOT_CONTAIN`, `REGEX_MATCH`, `REGEX_NOT_MATCH`, and `DISABLED`.
* `value` - (Optional, ForceNew, Computed, String) APM filter value (can be empty when type=ALL/DISABLED)

---

### `query_config-label_filters`

The query_config-label_filters supports the following:

* `name` - (Optional, ForceNew, Computed, String) Label name
* `operator` - (Optional, ForceNew, Computed, String) Label filter operator. Valid values: `=` (equal), `!=` (not equal), `=~` (regular-expression match), and `!~` (regular-expression mismatch).
* `value` - (Optional, ForceNew, Computed, String) Label value

---

### `query_config-measure_list`

The query_config-measure_list supports the following:

* `group_by` - (Optional, ForceNew, Computed, List) Grouping dimension list
* `measure_code` - (Optional, ForceNew, Computed, String) APM metric code
* `window_secs` - (Optional, ForceNew, Computed, Int) Query Time Window (Seconds)

---

### `schedule_config`

The schedule_config supports the following:

* `interval_secs` - (Optional, ForceNew, Computed, Int) The scheduling interval in seconds. This parameter is used when the type is set to FIXED.
* `type` - (Required, ForceNew, String) The scheduling type. Valid values: `FIXED`.

---

### `observe_resource_config`

The observe_resource_config supports the following:

* `entity_domain` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Observed entity domain, such as `apm`.
* `entity_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Observed entity type, such as `apm.service`.
* `resources` - (Optional, ForceNew, Computed, List, Available since v1.295.0) Ordered observed resource IDs.
* `relation_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Resource relation type. Valid values: `ALL`, `UMODEL_ENTITY`, `CLOUD_INSTANCE`, `GROUP_V1`, `GROUP_V2`, and `TAG`. `UMODEL_ENTITY` is read-only and cannot be configured for Create or Update. `TAG` requires `datasource_config.type = "APM"` and `query_config.type = "APM_MULTI_QUERY"`.
* `namespace` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Observed resource namespace.
* `product_category` - (Optional, ForceNew, Computed, String, Available since v1.295.0) Observed resource product category. Changes require replacement. For `CLOUD_MONITORING` data sources, configure this value consistently with `query_config.namespace`, `datasource_config.product_category`, and `observe_resource_config.namespace`. Cloud Monitoring can derive a conflicting value from the query namespace instead of independently writing this field.

---

### `rca_config`

The rca_config supports the following:

* `enable_rca` - (Optional, ForceNew, Computed, Bool, Available since v1.295.0) Whether root-cause analysis is enabled. Changing this field recreates the alert rule.
* `digital_employee_name` - (Optional, String, Available since v1.295.0) Digital employee name. This field can be updated and must be non-empty when `enable_rca = true`. When `enable_rca = false`, set it to an empty string to clear the current name. If omitted, the current or API-provided value is retained.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `created_at` - (String) Creation time (read-only), in ISO 8601 format.
* `datasource_type` - (String) Data source type (read-only, derived).
* `notify_strategy_id` - (String) Notification policy ID (read-only, derived).
* `observe_resource_global_scope` - (Bool) Indicates whether the rule applies to all resources of this resource type (read-only, derived).
* `observe_resource_type` - (String) Observable resource type (read-only, derived).
* `partition_key` - (String) The partition key.
* `severity_levels` - (String) The severity levels covered by this rule, separated by commas (read-only derived).
* `status` - (String) Alert status (read-only).
* `updated_at` - (String) The update time (read-only), in ISO 8601 format.
* `alert_rule_v2_id` - (Computed, String) The unique identifier of the alert rule, mapped to a UUID (system-generated).

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Alert Rule V2.
* `delete` - (Defaults to 5 mins) Used when delete the Alert Rule V2.
* `update` - (Defaults to 5 mins) Used when update the Alert Rule V2.

## Import

Cms Alert Rule V2 can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_alert_rule_v2.example <alert_rule_v2_id>
```
