---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_alert_metric_groups"
description: |-
  Provides a list of Cloud Monitor (CMS) 2.0 Alert Metric Groups available in the current region.
---

# alicloud_cms_alert_metric_groups

This data source provides a list of Cloud Monitor (CMS) 2.0 Alert Metric Groups available in the current region.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
data "alicloud_cms_alert_metric_groups" "default" {
  include_details = true
}

output "alicloud_cms_alert_metric_group_ids" {
  value = data.alicloud_cms_alert_metric_groups.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List) A list of alert metric group IDs used to filter the results. When set, only the groups whose ID is in the list are returned, so an explicitly empty list matches nothing. When omitted, every group that matches the other filters is returned.
* `datasource_type` - (Optional, String) The data source type used to filter the alert metric groups, for example `arms_metrics`. Only the groups that support the data source type are returned; the accepted values are the members of `datasource_types` of the returned groups.
* `include_details` - (Optional, Bool) Whether to return the shared `params` and `filters` of each alert metric group. Defaults to `false`.
* `output_file` - (Optional, String) File name where to save data source results.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the configured filters and the matched alert metric group IDs.
* `ids` - (List) A list of alert metric group IDs that matched the configured filters.
* `groups` - (List) A list of alert metric groups that matched the configured filters. See [`groups`](#groups) below.

---

### `groups`

* `alert_metric_group_id` - (String) The ID of the alert metric group. A hierarchical ID uses `.` as the separator.
* `display_name_cn` - (String) The display name of the alert metric group in Chinese.
* `display_name_en` - (String) The display name of the alert metric group in English.
* `datasource_types` - (String) The data source types supported by the alert metric group, as returned by the service. The API declares a string and commonly returns a separated list such as `ecs,rds,k8s`; a JSON array string is accepted as well. The `datasource_type` filter matches one of its members.
* `order_index` - (Int) The ordering index of the alert metric group. A larger value takes priority at the same level.
* `description_cn` - (String) The description of the alert metric group in Chinese.
* `description_en` - (String) The description of the alert metric group in English.
* `params` - (List) The shared parameters inherited by every metric of the group. This list is empty unless `include_details` is `true` and the group defines parameters. The selectable option lists of a parameter are not part of this attribute; records written to `output_file` are the raw API entries, so they still contain the option lists when the service returns them. See [`groups-params`](#groups-params) below.
* `filters` - (List) The filter conditions shared by every metric of the group. This list is empty unless `include_details` is `true` and the group defines filters. The supported operators of a filter are not part of this attribute; records written to `output_file` are the raw API entries, so they still contain the supported operators when the service returns them. See [`groups-filters`](#groups-filters) below.

---

### `groups-params`

* `name` - (String) The name of the parameter.
* `type` - (String) The parameter type, such as `TEXT_PARAM`, `INPUT_PARAM` or `SELECT_PARAM`.
* `value` - (String) The value of the parameter.
* `placeholder_cn` - (String) The Chinese placeholder used to render the parameter input.
* `placeholder_en` - (String) The English placeholder used to render the parameter input.
* `min_width` - (Int) The minimum width of the parameter input.
* `max_width` - (Int) The maximum width of the parameter input.

---

### `groups-filters`

* `dim` - (String) The dimension name used by the filter.
* `opt` - (String) The operator used by the filter.
* `display_name_cn` - (String) The display name of the filter in Chinese.
* `display_name_en` - (String) The display name of the filter in English.
* `hidden` - (Bool) Whether the filter is hidden from the frontend. A hidden filter can still be used when its value is supplied by the frontend.
* `label_disabled` - (Bool) Whether the filter is excluded from the label filters of the generated PromQL.
* `dim_disabled` - (Bool) Whether the filter is excluded from the `group by` clause of the generated PromQL.
