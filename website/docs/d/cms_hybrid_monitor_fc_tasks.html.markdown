---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_hybrid_monitor_fc_tasks"
sidebar_current: "docs-alicloud-datasource-cms-hybrid-monitor-fc-tasks"
description: |-
  Provides a list of Cms Hybrid Monitor Fc Tasks to the user.
---

# alicloud_cms_hybrid_monitor_fc_tasks

This data source provides the Cms Hybrid Monitor Fc Tasks of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.179.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_hybrid_monitor_fc_tasks" "ids" {
  ids = ["example_value"]
}
output "cms_hybrid_monitor_fc_task_id_1" {
  value = data.alicloud_cms_hybrid_monitor_fc_tasks.ids.tasks.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Hybrid Monitor Fc Task IDs.
* `namespace` - (Optional, String) The name of the namespace.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `tasks` - A list of Cms Hybrid Monitor Fc Tasks.

---

### `tasks`

The tasks supports the following attributes:

* `create_time` - (String) Create the timestamp of the monitoring task. Unit: milliseconds.
* `hybrid_monitor_fc_task_id` - (String) The ID of the monitoring task.
* `id` - (String) The ID of the Hybrid Monitor Fc Task. The value formats as `<hybrid_monitor_fc_task_id>:<namespace>`.
* `namespace` - (String) The index warehouse where the host belongs.
* `target_user_id` - (String) The ID of the member account.
* `yarm_config` - (String) The configuration file of the Alibaba Cloud service that you want to monitor by using Hybrid Cloud Monitoring.
