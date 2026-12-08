---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_hybrid_monitor_datas"
sidebar_current: "docs-alicloud-datasource-cms-hybrid-monitor-datas"
description: |-
  Provides a list of Cms Hybrid Monitor Datas to the user.
---

# alicloud_cms_hybrid_monitor_datas

This data source provides the Cms Hybrid Monitor Datas of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.177.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_hybrid_monitor_datas" "default" {
  namespace = "example_value"
  prom_sql  = "AliyunEcs_cpu_total"
  start     = "1657505665"
  end       = "1657520065"
}
output "cms_metric_rule_template_id_1" {
  value = data.alicloud_cms_hybrid_monitor_datas.default.datas.0
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `namespace` - (Required, String) The name of the namespace.
* `prom_sql` - (Required, String) The name of the metric. Note PromQL statements are supported.
* `start` - (Required, String) The timestamp that specifies the beginning of the time range to query.
* `end` - (Required, String) The timestamp that specifies the end of the time range to query.
* `period` - (Optional, String) The interval at which monitoring data is collected. Unit: seconds.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `datas` - A list of Cms Hybrid Monitor Datas.

---

### `datas`

The datas supports the following attributes:

* `metric_name` - (String) The name of the monitoring indicator.
* `values` - The metric values that are collected at different timestamps.
* `labels` - The label of the time dimension.

---

### `datas-values`

The values supports the following attributes:

* `ts` - (String) The timestamp that indicates the time when the metric value is collected. Unit: seconds.
* `value` - (String) The value of the monitoring indicator.

---

### `datas-labels`

The labels supports the following attributes:

* `key` - (String) Label key.
* `value` - (String) Label value.
