---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_alert_rules_v2"
description: |-
  Provides a list of Cms Alert Rule V2 owned by an Alibaba Cloud account.
---

# alicloud_cms_alert_rules_v2

This data source provides Cms Alert Rule V2 available to the user.[What is Alert Rule V2](https://next.api.alibabacloud.com/document/Cms/2024-03-30/ManageAlertRules)

-> **NOTE:** Available since v1.285.0.

## Example Usage

```terraform
variable "name" {
  default = "tf-cms-alert-v2-d"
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
  content_template = "umodel test alert on $${metric}"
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

data "alicloud_cms_alert_rules_v2" "default" {
  ids = ["${alicloud_cms_alert_rule_v2.default.id}"]
}

output "alicloud_cms_alert_rule_v2_example_id" {
  value = data.alicloud_cms_alert_rules_v2.default.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `filter_datasource_type_eq` - (Optional, String) Filter by exact match of data source type
* `filter_display_name_contains` - (Optional, String) Filter by display name using contains matching
* `filter_display_name_not_contains` - (Optional, String) Filter by display name that does not contain the specified value
* `filter_enabled_eq` - (Optional, Bool) Filter by exact match on enabled status.
* `filter_labels_all_of_key` - (Optional, String) Filter by full match of label keys (all specified keys must exist)
* `filter_labels_all_of_value` - (Optional, String) Filter by label values using full matching (all specified key-value pairs must match)
* `filter_labels_any_of_key` - (Optional, String) Filter by label keys using any matching (any of the specified keys exist)
* `filter_labels_any_of_value` - (Optional, String) Filter by matching any label value (matches if any specified key-value pair matches)
* `filter_notify_strategy_id_eq` - (Optional, String) Filter by Exact Match on Notification Policy ID
* `filter_observe_resource_global_scope_eq` - (Optional, Bool) Filters by exact match based on whether the rule applies globally to the resource type.
* `filter_observe_resource_instance_id` - (Optional, String) Filter by observable resource instance ID
* `filter_observe_resource_list_contains` - (Optional, String) Filter by matching based on the inclusion of observable resources in the list
* `filter_observe_resource_type_eq` - (Optional, String) Filters by exact match of the observable resource type.
* `filter_partition_key_eq` - (Optional, String) Filter by partition key using exact matching
* `filter_severity_levels_contains` - (Optional, String) Filter by severity levels that contain the specified value
* `filter_status_eq` - (Optional, String) Filter by alert status using exact matching
* `filter_uuid_eq` - (Optional, String) Filter by exact UUID match
* `filter_uuid_in` - (Optional, String) Filter by UUID list inclusion match. Separate multiple UUIDs with commas (,).
* `workspace` - (Optional, String) Workspace. The example creates a rule in the referenced CloudMonitor workspace and queries it by ID.
* `ids` - (Optional, Computed, List) A list of Alert Rule V2 IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Alert Rule V2 IDs.
* `rules` - A list of Alert Rule V2 Entries.

---

### `rules`

The rules supports the following attributes:

* `action_integration_config` - Action integration configuration.
* `alert_rule_v2_id` - (String) The unique identifier of the alert rule, mapped to a UUID (system-generated).
* `annotations` - (Map) Annotations.
* `arms_integration_config` - ARMS integration configuration.
* `condition_config` - (List) Unified alert condition configuration. See [`condition_config`](#rules-condition_config) below.
* `content_template` - (String) The alert content template.
* `created_at` - (String) Creation time (read-only), in ISO 8601 format.
* `datasource_config` - (List) Unified data source configuration. See [`datasource_config`](#rules-datasource_config) below.
* `datasource_type` - (String) Data source type (read-only, derived).
* `display_name` - (String) The display name of the alert rule.
* `enabled` - (Bool) Specifies whether the alert rule is enabled.
* `labels` - (Map) Labels.
* `notify_config` - Unified notification configuration.
* `notify_strategy_id` - (String) Notification policy ID (read-only, derived).
* `observe_resource_config` - (List, Available since v1.295.0) Observed resource configuration. See [`observe_resource_config`](#rules-observe_resource_config) below.
* `observe_resource_global_scope` - (Bool) Indicates whether the rule applies to all resources of this resource type (read-only, derived).
* `observe_resource_type` - (String) Observable resource type (read-only, derived).
* `partition_key` - (String) The partition key.
* `query_config` - (List) Unified query configuration. See [`query_config`](#rules-query_config) below.
* `rca_config` - (List, Available since v1.295.0) Root-cause analysis configuration. See [`rca_config`](#rules-rca_config) below.
* `schedule_config` - Unified scheduling configuration.
* `severity_levels` - (String) The severity levels covered by this rule, separated by commas (read-only derived).
* `status` - (String) Alert status (read-only).
* `updated_at` - (String) The update time (read-only), in ISO 8601 format.
* `workspace` - (String) Workspace.
* `id` - (String) The ID of the resource supplied above.

---

### `rules-action_integration_config`

The action_integration_config supports the following attributes:

* `actions` - (List) List of actions.
* `enabled` - (Bool) Indicates whether action integration is enabled.

---

### `rules-arms_integration_config`

The arms_integration_config supports the following attributes:

* `enabled` - (Bool) Specifies whether to enable ARMS integration.

---

### `rules-condition_config`

The condition_config supports the following attributes:

* `abs_deviation` - (Float, Available since v1.295.0) Minimum absolute deviation for a dynamic baseline condition.
* `aggregate` - (String) Aggregation function used by an APM simple condition.
* `baseline_period` - (String, Available since v1.295.0) Dynamic baseline period.
* `compare_list` - Comparison condition list (type=APM_COMPOSITE).
* `composite_escalation` - The multi-metric composite trigger configuration.
* `duration_secs` - (Int) Duration in seconds.
* `enable_severity_suppression` - (Bool, Available since v1.295.0) Whether highest-severity suppression is enabled for a UModel metric-set multi or Prometheus multi condition.
* `escalation_type` - (String) The escalation policy type for a Cloud Monitoring condition.
* `express_escalation` - Expression trigger configuration.
* `legacy_raw` - (String) The original V1 condition JSON string returned when `type = "UNKNOWN_CONDITION"` and parsing fails.
* `legacy_type` - (String) Returned when `type = "UNKNOWN_CONDITION"`, indicating that this rule cannot be edited through the new API.
* `alert_count` - (Int, Available since v1.295.0) Consecutive SLS trigger count.
* `count_operator` - (String, Available since v1.295.0) Log count comparison operator.
* `count_threshold` - (Int, Available since v1.295.0) Log count threshold.
* `match_field` - (String, Available since v1.295.0) Log match field.
* `match_operator` - (String, Available since v1.295.0) Log match operator.
* `match_value` - (String, Available since v1.295.0) Log match value.
* `no_data_alert_level` - (String, Available since v1.295.0) SLS no-data alert level.
* `no_data_alert_severity` - (String, Available since v1.295.0) Prometheus no-data alert severity.
* `no_data_append_value` - (Float, Available since v1.295.0) APM no-data append value.
* `no_data_duration_secs` - (Int, Available since v1.295.0) Reserved no-data duration.
* `no_data_policy` - (String) No-data processing policy.
* `triggers` - (List, Available since v1.295.0) Trigger cases for SLS, UModel metric-set multi, and Prometheus multi conditions. See [`triggers`](#rules-condition_config-triggers) below.
* `max` - (Float, Available since v1.295.0) Upper range bound for a UModel metric-set range condition.
* `min` - (Float, Available since v1.295.0) Lower range bound for a UModel metric-set range condition.
* `operator` - (String) The comparison operator.
* `prometheus` - The PromQL trigger configuration.
* `relation` - (String) The logical relationship between conditions in an APM composite condition.
* `sensitivity` - (String, Available since v1.295.0) Dynamic baseline sensitivity.
* `severity` - (String) The severity level.
* `simple_escalation` - Single-metric trigger configuration (Required when type=CLOUD_MONITORING and escalationType=simple).
* `threshold` - (Float) Comparison threshold.
* `threshold_list` - (List) Multi-severity threshold list for an APM simple condition.
* `type` - (String) The detection condition type.
* `yoy_time_unit` - (String) Year-over-year time unit.
* `yoy_time_value` - (Int) Year-over-Year Time Value (Effective only when type=APM_SIMPLE and operator=YOY_UP or YOY_DOWN).

---

### `rules-condition_config-compare_list`

The compare_list supports the following attributes:

* `aggregate` - (String) Aggregation Function.
* `operator` - (String) Comparison Operator.
* `threshold` - (Float) Threshold.
* `yoy_time_unit` - (String) Year-over-year time unit.
* `yoy_time_value` - (Int) Year-over-year time value.

---

### `rules-condition_config-composite_escalation`

The composite_escalation supports the following attributes:

* `escalations` - List of trigger conditions.
* `relation` - (String) The logical relationship between multiple metrics.
* `severity` - (String) Severity Level.
* `times` - (Int) Consecutive Trigger Count.

---

### `rules-condition_config-composite_escalation-escalations`

The escalations supports the following attributes:

* `comparison_operator` - (String) Comparison operator.
* `metric_name` - (String) Metric name.
* `period` - (Int) Collection period (s).
* `pre_condition` - (String) Precondition.
* `statistics` - (String) Statistical Method.
* `threshold` - (String) Threshold.

---

### `rules-condition_config-express_escalation`

The express_escalation supports the following attributes:

* `raw_expression` - (String) Raw Expression.
* `severity` - (String) Severity Level.
* `times` - (Int) Consecutive Trigger Count.

---

### `rules-condition_config-prometheus`

The prometheus supports the following attributes:

* `prom_ql` - (String) Prometheus Query Expression.
* `severity` - (String) Severity Level.
* `times` - (Int) Consecutive Trigger Count.

---

### `rules-condition_config-simple_escalation`

The simple_escalation supports the following attributes:

* `escalations` - Trigger Condition List.
* `metric_name` - (String) Metric Name.
* `period` - (Int) Collection Period (Seconds).

---

### `rules-condition_config-simple_escalation-escalations`

The escalations supports the following attributes:

* `comparison_operator` - (String) Comparison Operator.
* `pre_condition` - (String) Precondition.
* `severity` - (String) Severity level.
* `statistics` - (String) Statistical Method.
* `threshold` - (String) Threshold.
* `times` - (Int) Consecutive Trigger Count.

---

### `rules-condition_config-threshold_list`

The threshold_list supports the following attributes:

* `severity` - (String) Severity Level.
* `threshold` - (Float) Threshold.

---

### `rules-condition_config-triggers`

The triggers supports the following attributes:

* `expression_type` - (String, Available since v1.295.0) Multi-condition expression model: `SIMPLE` or `COMPOSITE`.
* `query_name` - (String, Available since v1.295.0) Referenced query name for a multi `SIMPLE` trigger.
* `operator` - (String, Available since v1.295.0) Trigger comparison or SLS operation type.
* `threshold` - (Float, Available since v1.295.0) Numeric threshold for a multi `SIMPLE` trigger.
* `min` - (Float, Available since v1.295.0) Lower range bound for a multi `SIMPLE` trigger.
* `max` - (Float, Available since v1.295.0) Upper range bound for a multi `SIMPLE` trigger.
* `logic_operator` - (String, Available since v1.295.0) Logical operator for a multi `COMPOSITE` trigger.
* `conditions` - (List, Available since v1.295.0) Child conditions for a multi `COMPOSITE` trigger. See [`conditions`](#rules-condition_config-triggers-conditions) below.
* `condition` - (String, Available since v1.295.0) SLS match expression.
* `count_condition` - (String, Available since v1.295.0) Count match expression used by SLS trigger cases.
* `match_field` - (String, Available since v1.295.0) Deprecated SLS match field returned for compatibility.
* `match_operator` - (String, Available since v1.295.0) Deprecated SLS match operator returned for compatibility.
* `match_value` - (String, Available since v1.295.0) Deprecated SLS match value returned for compatibility.
* `count_operator` - (String, Available since v1.295.0) Deprecated SLS count comparison operator returned for compatibility.
* `count_threshold` - (Int, Available since v1.295.0) Optional SLS match-count threshold.
* `duration_secs` - (Int, Available since v1.295.0) Trigger duration in seconds.
* `severity` - (String, Available since v1.295.0) Trigger severity level.

---

### `rules-condition_config-triggers-conditions`

The conditions supports the following attributes:

* `expression_type` - (String, Available since v1.295.0) Child expression model, normally `SIMPLE`.
* `query_name` - (String, Available since v1.295.0) Query name referenced by the child condition.
* `operator` - (String, Available since v1.295.0) Child comparison operator.
* `threshold` - (Float, Available since v1.295.0) Child numeric threshold.
* `min` - (Float, Available since v1.295.0) Child lower range bound.
* `max` - (Float, Available since v1.295.0) Child upper range bound.
* `sensitivity` - (String, Available since v1.295.0) Child dynamic-baseline sensitivity.
* `abs_deviation` - (Float, Available since v1.295.0) Child dynamic-baseline absolute deviation dead zone.
* `baseline_period` - (String, Available since v1.295.0) Child dynamic-baseline period.

---

### `rules-datasource_config`

The datasource_config supports the following attributes:

* `instance_id` - (String) The Prometheus instance ID.
* `legacy_raw` - (String) The original V1 datasource JSON string returned when type=UNKNOWN and parsing fails.
* `legacy_type` - (String) Returned when type=UNKNOWN, indicating that this rule cannot be edited by using the new API.
* `product_category` - (String) The cloud service category.
* `project` - (String, Available since v1.295.0) SLS project name.
* `stores` - (List, Available since v1.295.0) Ordered SLS stores. See [`stores`](#rules-datasource_config-stores) below.
* `region_id` - (String) The region ID.
* `type` - (String) The data source type.

---

### `rules-datasource_config-stores`

The stores supports the following attributes:

* `store` - (String, Available since v1.295.0) SLS store name.
* `store_type` - (String, Available since v1.295.0) SLS store type. Valid values: `LOG` and `METRIC`.

---

### `rules-notify_config`

The notify_config supports the following attributes:

* `active_days` - (List) The days of the week on which notifications are sent, 1-7 (type=DIRECT_NOTIFY).
* `active_end_time` - (String) The daily end time of the effective notification period (HH:mm, type=DIRECT_NOTIFY).
* `active_start_time` - (String) The daily start time of the effective notification period (HH:mm, type=DIRECT_NOTIFY).
* `channels` - List of notification channels (type=DIRECT_NOTIFY).
* `notify_strategies` - (List) List of notification policy IDs (type=NOTIFY_POLICY, up to 1 for the current business).
* `silence_time_secs` - (Int) The channel silence period in seconds (type=DIRECT_NOTIFY).
* `type` - (String) Notification configuration type.
* `utc_offset` - (String) UTC time zone offset (type=DIRECT_NOTIFY).

---

### `rules-notify_config-channels`

The channels supports the following attributes:

* `identifiers` - (List) List of channel identifiers.
* `type` - (String) Notification Channel Type.

---

### `rules-observe_resource_config`

The observe_resource_config supports the following attributes:

* `entity_domain` - (String, Available since v1.295.0) Observed entity domain.
* `entity_type` - (String, Available since v1.295.0) Observed entity type.
* `resources` - (List, Available since v1.295.0) Ordered observed resource IDs.
* `relation_type` - (String, Available since v1.295.0) Resource relation type.
* `namespace` - (String, Available since v1.295.0) Observed resource namespace.
* `product_category` - (String, Available since v1.295.0) Observed resource product category.

---

### `rules-query_config`

The query_config supports the following attributes:

The current service returns `ParameterInvalid` for `aggregate`, `window_secs`, and `offset_secs` with `UMODEL_METRICSET_MULTI_QUERY`; these fields are therefore not applicable to that type.

* `aggregate` - (String, Available since v1.295.0) UModel metric-set or log-set aggregation function.
* `dimensions` - (List) The dimension list (type=CLOUD_MONITORING_QUERY).
* `enable_data_complete_check` - (Bool) Whether the data completeness check is enabled for `PROMETHEUS_SINGLE_QUERY` or `PROMETHEUS_MULTI_QUERY`.
* `entity_domain` - (String) Domain to which the entity belongs (type=UMODEL_METRICSET_QUERY).
* `entity_fields` - List of Entity Fields to Return (type=UMODEL_METRICSET_QUERY).
* `entity_filters` - The list of entity filter conditions (type=UMODEL_METRICSET_QUERY).
* `entity_type` - (String) Entity type (type=UMODEL_METRICSET_QUERY).
* `expr` - (String) Prometheus, SLS, UModel metric-set, or UModel log-set query expression.
* `filter_list` - The APM filter condition list (type=APM_MULTI_QUERY).
* `group_id` - (String) Resource group ID (used when type=CLOUD_MONITORING_QUERY and relationType=GROUP).
* `group_type` - (String, Available since v1.295.0) SLS query grouping type.
* `group_field_list` - (List, Available since v1.295.0) Ordered SLS custom grouping field names returned when `group_type = "custom"`.
* `joinings` - (List, Available since v1.295.0) Positional SLS query joins. Index `0` joins queries `0` and `1`; index `1` joins queries `1` and `2`. See [`joinings`](#rules-query_config-joinings) below.
* `label_filters` - List of label filter conditions (type=UMODEL_METRICSET_QUERY).
* `legacy_raw` - (String) The raw V1 query JSON string returned when type=UNKNOWN_QUERY and parsing fails.
* `legacy_type` - (String) Returned when type=UNKNOWN_QUERY, indicating that this rule cannot be edited through the new API.
* `log_set` - (String, Available since v1.295.0) UModel log-set name.
* `measure_list` - APM measure configuration list (type=APM_MULTI_QUERY).
* `metric` - (String) Metric name (type=UMODEL_METRICSET_QUERY).
* `metric_set` - (String) Metric set name (type=UMODEL_METRICSET_QUERY).
* `namespace` - (String) CloudMonitor namespace (cloud service name, type=CLOUD_MONITORING_QUERY).
* `offset_secs` - (Int, Available since v1.295.0) UModel query window offset in seconds.
* `prom_ql` - (String) [Deprecated] Legacy PromQL field.
* `queries` - (List, Available since v1.295.0) SLS positional subqueries or named Prometheus/UModel metric-set multi queries. See [`queries`](#rules-query_config-queries) below.
* `relation_type` - (String) Resource association type (type=CLOUD_MONITORING_QUERY).
* `service_id_list` - (List) Application Service ID List (type=APM_MULTI_QUERY).
* `type` - (String) Query type.
* `window_secs` - (Int, Available since v1.295.0) UModel query window in seconds.

---

### `rules-query_config-entity_fields`

The entity_fields supports the following attributes:

* `field` - (String) Entity Field Name.
* `value` - (String) Entity Field Value.

---

### `rules-query_config-entity_filters`

The entity_filters supports the following attributes:

* `field` - (String) The entity filter field name.
* `operator` - (String) The entity filter operator.
* `value` - (String) The entity filter value.

---

### `rules-query_config-filter_list`

The filter_list supports the following attributes:

* `key` - (String) APM filter dimension key.
* `type` - (String) The APM filter type.
* `value` - (String) APM filter value (can be empty when type=ALL/DISABLED).

---

### `rules-query_config-label_filters`

The label_filters supports the following attributes:

* `name` - (String) Label name.
* `operator` - (String) Label filter operator.
* `value` - (String) Label value.

---

### `rules-query_config-joinings`

The joinings supports the following attributes:

* `type` - (String, Available since v1.295.0) Join type, such as `InnerJoin`, `LeftJoin`, or `CrossJoin`.
* `conditions` - (List, Available since v1.295.0) Join conditions. See [`conditions`](#rules-query_config-joinings-conditions) below.

---

### `rules-query_config-joinings-conditions`

The conditions supports the following attributes:

* `lhs_field` - (String, Available since v1.295.0) Left-hand field in `$<query_index>.<field>` format.
* `rhs_field` - (String, Available since v1.295.0) Right-hand field in `$<query_index>.<field>` format.
* `operator` - (String, Available since v1.295.0) Join comparison operator, such as `==` or `!=`.

---

### `rules-query_config-queries`

The queries supports the following attributes:

* `name` - (String, Available since v1.295.0) Query name used by Prometheus and UModel metric-set multi queries.
* `expr` - (String, Available since v1.295.0) SLS or Prometheus multi-query expression.
* `metric_set` - (String, Available since v1.295.0) UModel metric-set name for a multi query.
* `metric` - (String, Available since v1.295.0) UModel metric name for a multi query.
* `label_filters` - (List, Available since v1.295.0) Label filters for a UModel metric-set multi query. See [`label_filters`](#rules-query_config-queries-label_filters) below.
* `time_unit` - (String, Available since v1.295.0) SLS subquery time unit: `day`, `hour`, `minute`, or `second`.
* `start` - (Int, Available since v1.295.0) Integer SLS start offset in the selected time unit.
* `end` - (Int, Available since v1.295.0) Integer SLS end offset in the selected time unit.
* `window` - (Int, Available since v1.295.0) Integer relative SLS query window, mutually exclusive with `start` and `end`.

---

### `rules-query_config-queries-label_filters`

The label_filters supports the following attributes:

* `name` - (String, Available since v1.295.0) Label name.
* `operator` - (String, Available since v1.295.0) Label comparison operator.
* `value` - (String, Available since v1.295.0) Label value.

---

### `rules-query_config-measure_list`

The measure_list supports the following attributes:

* `group_by` - (List) Grouping dimension list.
* `measure_code` - (String) APM metric code.
* `window_secs` - (Int) Query Time Window (Seconds).

---

### `rules-rca_config`

The rca_config supports the following attributes:

* `enable_rca` - (Bool, Available since v1.295.0) Whether root-cause analysis is enabled.
* `digital_employee_name` - (String, Available since v1.295.0) Digital employee name.

---

### `rules-schedule_config`

The schedule_config supports the following attributes:

* `interval_secs` - (Int) The scheduling interval in seconds.
* `type` - (String) The scheduling type.
