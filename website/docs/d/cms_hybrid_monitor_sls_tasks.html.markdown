---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_hybrid_monitor_sls_tasks"
sidebar_current: "docs-alicloud-datasource-cms-hybrid-monitor-sls-tasks"
description: |-
  Provides a list of Cms Hybrid Monitor Sls Tasks to the user.
---

# alicloud_cms_hybrid_monitor_sls_tasks

This data source provides the Cms Hybrid Monitor Sls Tasks of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.179.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_hybrid_monitor_sls_tasks" "ids" {
  ids = ["example_value"]
}
output "cms_hybrid_monitor_sls_task_id_1" {
  value = data.alicloud_cms_hybrid_monitor_sls_tasks.ids.tasks.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Hybrid Monitor Sls Task IDs.
* `keyword` - (Optional, String) The keyword that is used to search for metric import tasks.
* `namespace` - (Optional, String) The name of the namespace.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `tasks` - A list of Cms Hybrid Monitor Sls Tasks.

---

### `tasks`

The tasks supports the following attributes:

* `attach_labels` - The tags of the metric import task.
* `collect_interval` - (Int) The interval between the cloud monitoring plug-in collecting host monitoring data.
* `collect_target_endpoint` - (String) The address where the cloudmonitor Plug-In collects the monitoring data of the host.
* `collect_target_path` - (String) When the cloud monitor Agent collects, the relative path of the collection.
* `collect_target_type` - (String) The type of the monitoring data. Valid values: `Spring`, `Tomcat`, `Nginx`, `Tengine`, `JVM`, `Redis`, `MySQL`, and `AWS`.
* `collect_timout` - (Int) The timeout period for the cloudmonitor plug-in to collect host monitoring data.
* `create_time` - (String) Create the timestamp of the monitoring task. Unit: milliseconds.
* `description` - (String) Monitoring task description.
* `extra_info` - (String) Additional information for the instance.
* `group_id` - (String) The ID of the application Group.
* `hybrid_monitor_sls_task_id` - (String) The ID of the monitoring task.
* `id` - (String) The ID of the Hybrid Monitor Sls Task.
* `instances` - (List) A list of instances where monitoring data is collected in batches.
* `log_file_path` - (String) The path where on-premises log data is stored. On-premises log data is stored in the specified path of the host where CloudMonitor is deployed.
* `log_process` - (String) Local Log Monitoring and calculation method.
* `log_sample` - (String) The sample on-premises log.
* `log_split` - (String) The local log data is divided according to different matching patterns.
* `match_express` - The matching condition of the instance in the application Group.
* `match_express_relation` - (String) The filter condition of the instance of the monitoring task.
* `namespace` - (String) The namespace to which the host belongs.
* `network_type` - (String) The network type of the host.
* `sls_process` - (String) The configurations of the logs that are imported from Log Service.
* `sls_process_config` - The configurations of the logs that are imported from Log Service.
* `task_name` - (String) The name of the metric import task.
* `task_type` - (String) Monitoring Task type.
* `upload_region` - (String) The region where the host resides.
* `yarm_config` - (String) The configuration file of the Alibaba Cloud service that you want to monitor by using Hybrid Cloud Monitoring.

---

### `tasks-attach_labels`

The attach_labels supports the following attributes:

* `name` - (String) The key of the tag.
* `value` - (String) The value of the tag.

---

### `tasks-match_express`

The match_express supports the following attributes:

* `function` - (String) The method that is used to match the instance name.
* `name` - (String) The name of the instance.
* `value` - (String) The keyword that corresponds to the instance name.

---

### `tasks-sls_process_config`

The sls_process_config supports the following attributes:

* `express` - The extended fields that specify the results of basic operations that are performed on aggregation results.
* `filter` - The conditions that are used to filter logs imported from Log Service.
* `group_by` - The dimension based on which data is aggregated. This parameter is equivalent to the GROUP BY clause in SQL.
* `statistics` - The method that is used to aggregate logs imported from Log Service.

---

### `tasks-sls_process_config-express`

The express supports the following attributes:

* `alias` - (String) The alias of the extended field that specifies the result of basic operations that are performed on aggregation results.
* `express` - (String) The extended field that specifies the result of basic operations that are performed on aggregation results.

---

### `tasks-sls_process_config-filter`

The filter supports the following attributes:

* `filters` - The conditions that are used to filter logs imported from Log Service.
* `relation` - (String) The relationship between multiple filter conditions.

---

### `tasks-sls_process_config-filter-filters`

The filters supports the following attributes:

* `operator` - (String) The method that is used to filter logs imported from Log Service.
* `sls_key_name` - (String) The name of the key that is used to filter logs imported from Log Service.
* `value` - (String) The value of the key that is used to filter logs imported from Log Service.

---

### `tasks-sls_process_config-group_by`

The group_by supports the following attributes:

* `alias` - (String) The alias of the aggregation result.
* `sls_key_name` - (String) The name of the key that is used to aggregate logs imported from Log Service.

---

### `tasks-sls_process_config-statistics`

The statistics supports the following attributes:

* `parameter_one` - (String) The value of the function that is used to aggregate logs imported from Log Service.
* `parameter_two` - (String) The value of the function that is used to aggregate logs imported from Log Service.
* `sls_key_name` - (String) The name of the key that is used to aggregate logs imported from Log Service.
* `alias` - (String) The alias of the aggregation result.
* `function` - (String) The function that is used to aggregate log data within a statistical period.
