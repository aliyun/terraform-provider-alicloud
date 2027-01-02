---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_alert_metric"
description: |-
  Provides the list of Cloud Monitor (CMS) 2.0 alert metrics available in the account.
---

# alicloud_cms_alert_metric

This data source provides the list of Cloud Monitor (CMS) 2.0 alert metrics in an Alibaba Cloud account. Alert metrics are predefined by Cloud Monitor and are read-only; use this data source to look up their IDs, groups and, optionally, their detailed definitions.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The data source requests the complete collection returned by `ListAlertMetrics` in a single call and does not paginate. The read fails with an error and returns no partial result when the response omits `totalCount`, contains fewer rows than `totalCount`, or carries a non-empty `nextToken`. Only after a successful read does `total_count` equal the number of matched alert metrics returned in `metrics`.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_alert_metric" "all" {
}

output "alert_metric_ids" {
  value = data.alicloud_cms_alert_metric.all.ids
}
```

Query One Metric With Its Details

```terraform
data "alicloud_cms_alert_metric" "all" {
}

data "alicloud_cms_alert_metric" "example" {
  ids             = [data.alicloud_cms_alert_metric.all.metrics.0.id]
  group           = data.alicloud_cms_alert_metric.all.metrics.0.group
  include_details = true
}

output "alert_metric_expr_template" {
  value = data.alicloud_cms_alert_metric.example.metrics.0.expr_template
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of alert metric IDs used to filter the results. When it is omitted, all alert metrics that match the other arguments are returned and `ids` contains their IDs. When it is set, the configured list is preserved in state and only `metrics` and `total_count` are limited to the intersection with the other filters, so an explicitly empty list yields no alert metrics.
* `group` - (Optional, String) The ID of the alert metric group used to narrow the query, sent to the server as the `group` parameter. Only alert metrics that belong to the group are returned.
* `include_details` - (Optional, Bool) Whether to include the detailed attributes of each alert metric. When it is unset or `false`, the `filters`, `params` and `expr_template` attributes of each returned metric are empty.
* `output_file` - (Optional, String) File name where to save the data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (String) The ID of the data source, derived from the filters so that it stays stable across refreshes.
* `ids` - (List) The configured IDs preserved in their original order when `ids` is set; otherwise, the IDs of the returned alert metrics.
* `total_count` - (Int) The number of alert metrics returned by the query.
* `metrics` - (List) A list of alert metrics. See [`metrics`](#metrics) below.

---

### `metrics`

The alert metrics support the following attributes:

* `id` - (String) The ID of the alert metric. It equals `alert_metric_id`.
* `alert_metric_id` - (String) The ID of the alert metric.
* `group` - (String) The ID of the alert metric group the metric belongs to.
* `alert_level` - (String) The alert level that is pre-filled into the alert rule.
* `alert_message_cn` - (String) The Chinese message template that can be pre-filled into the alert rule.
* `alert_message_en` - (String) The English message template that can be pre-filled into the alert rule.
* `display_name_cn` - (String) The Chinese display name of the metric.
* `display_name_en` - (String) The English display name of the metric.
* `display_statement_cn` - (String) The Chinese condition statement that is pre-filled into the alert rule. Parameters referenced in the statement are rendered as user input fields.
* `display_statement_en` - (String) The English condition statement that is pre-filled into the alert rule. Parameters referenced in the statement are rendered as user input fields.
* `duration` - (Int) The data duration that is pre-filled into the alert rule. Unit: seconds.
* `unit_cn` - (String) The Chinese unit of the metric.
* `unit_en` - (String) The English unit of the metric.
* `base_unit` - (String) The unit of the underlying metric data.
* `ext_info` - (Map) The extended business attributes of the metric. The map key is the attribute name, for example, `previewPromContent` for the PromQL used to render a preview chart.
* `expr_template` - (List) The query expression template of the metric. See [`metrics-expr_template`](#metrics-expr_template) below.
* `filters` - (List) The filter conditions that the metric inherits from its group. See [`metrics-filters`](#metrics-filters) below.
* `params` - (List) The parameters that the metric inherits from its group. See [`metrics-params`](#metrics-params) below.

---

### `metrics-expr_template`

The expression template supports the following attributes:

* `tpl` - (String) The expression template.
* `type` - (String) The type of the expression template. Valid values: `SIMPLE_EXPR_TPL`, `LOOP_JOIN_EXPR_TPL`.

---

### `metrics-filters`

The filter conditions support the following attributes:

* `dim` - (String) The dimension of the filter condition.
* `display_name_cn` - (String) The Chinese display name of the filter condition.
* `display_name_en` - (String) The English display name of the filter condition.
* `hidden` - (Bool) Whether the filter condition is hidden. A hidden condition does not need to be displayed by the console.
* `label_disabled` - (Bool) Whether the filter condition is excluded from PromQL label filters.
* `dim_disabled` - (Bool) Whether the filter condition is excluded from PromQL `group by` expressions.
* `opt` - (String) The default operator of the filter condition.
* `supported_opts` - (List) The operators that the filter condition supports. See [`metrics-filters-supported_opts`](#metrics-filters-supported_opts) below.

---

### `metrics-filters-supported_opts`

The supported operators support the following attributes:

* `display_name_cn` - (String) The Chinese display name of the operator.
* `display_name_en` - (String) The English display name of the operator.
* `value` - (String) The value of the operator.

---

### `metrics-params`

The parameters support the following attributes:

* `max_width` - (Int) The maximum width of the input box that the console displays for an input parameter.
* `min_width` - (Int) The minimum width of the input box that the console displays for an input parameter.
* `name` - (String) The name of the parameter.
* `placeholder_cn` - (String) The Chinese placeholder text for an `INPUT_PARAM` parameter.
* `placeholder_en` - (String) The English placeholder text for an `INPUT_PARAM` parameter.
* `type` - (String) The type of the parameter. Valid values: `TEXT_PARAM`, `INPUT_PARAM`, `SELECT_PARAM`.
* `value` - (String) The default value of the parameter.
* `values` - (List) The optional values of a `SELECT_PARAM` parameter. See [`metrics-params-values`](#metrics-params-values) below.

---

### `metrics-params-values`

The optional values support the following attributes:

* `label_cn` - (String) The Chinese display name of the option.
* `label_en` - (String) The English display name of the option.
* `value` - (String) The value of the option.
