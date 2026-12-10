---
subcategory: "Operation Orchestration Service (OOS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_oos_executions"
sidebar_current: "docs-alicloud-datasource-oos-executions"
description: |-
    Provides a list of OOS Executions.
---

# alicloud_oos_executions

This data source provides a list of OOS Executions in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.93.0.

## Example Usage

```terraform
# Declare the data source

data "alicloud_oos_executions" "example" {
  ids           = ["execution_id"]
  template_name = "name"
  status        = "Success"
}

output "first_execution_id" {
  value = data.alicloud_oos_executions.example.executions.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of OOS Execution ids.
* `category` - (Optional, String) The category of template. Valid: `AlarmTrigger`, `EventTrigger`, `Other` and `TimerTrigger`. Valid values: `AlarmTrigger`, `EventTrigger`, `Other`, `TimerTrigger`.
* `end_date` - (Optional, String) The time when the execution was ended.
* `end_date_after` - (Optional, String) Execution whose end time is less than or equal to the specified time.
* `executed_by` - (Optional, String) The user who execute the template.
* `include_child_execution` - (Optional, Bool) Whether to include sub-execution.
* `mode` - (Optional, String) The mode of OOS Execution. Valid: `Automatic`, `Debug`. Default Value: `Automatic`. Valid values: `Automatic`, `Debug`.
* `tags` - (Optional, Map, Available since v1.284.0) A mapping of tags to assign to the resource.
* `parent_execution_id` - (Optional, String) The id of parent OOS Execution.
* `ram_role` - (Optional, String) The role that executes the current template.
* `sort_field` - (Optional, String) The sort field.
* `sort_order` - (Optional, String) The sort order.
* `start_date_after` - (Optional, String) The execution whose start time is greater than or equal to the specified time.
* `start_date_before` - (Optional, String) The execution with start time less than or equal to the specified time.
* `status` - (Optional, String) The Status of OOS Execution. Valid: `Cancelled`, `Failed`, `Queued`, `Running`, `Started`, `Success`, `Waiting`. Valid values: `Cancelled`, `Failed`, `Queued`, `Running`, `Started`, `Success`, `Waiting`.
* `template_name` - (Optional, String) The name of execution template.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` -  (List) A list of OOS Execution ids.
* `executions` - A list of OOS Executions.

---

### `executions`

The executions supports the following attributes:

* `id` - (String) ID of the OOS Executions.
* `category` - (String) The category of OOS Execution.
* `counters` - (String) The counters of OOS Execution.
* `create_date` - (String) The time when the execution was created.
* `end_date` - (String) The time when the execution was ended.
* `executed_by` - (String) The user who execute the template.
* `execution_id` - (String) ID of the OOS Executions.
* `is_parent` - (Bool) Whether to include subtasks.
* `mode` - (String) The mode of OOS Execution.
* `outputs` - (String) The outputs of OOS Executions.
* `parameters` - (String) The parameters required by the template.
* `parent_execution_id` - (String) The id of parent OOS Execution.
* `ram_role` - (String) The role that executes the current template.
* `start_date` - (String) The time when the template was started.
* `status` - (String) The status of OOS Execution.
* `status_message` - (String) The message of status.
* `status_reason` - (String) The reason of status.
* `template_id` - (String) The id of execution template.
* `template_name` - (String) The name of execution template.
* `template_version` - (String) The version of execution template.
* `tags` - (Map, Available since v1.284.0) A mapping of tags assigned to the OOS Execution.
* `update_date` - (String) The time when the template was updated.
