---
subcategory: "Serverless Workflow (FnF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fnf_executions"
sidebar_current: "docs-alicloud-datasource-fnf-executions"
description: |-
  Provides a list of FnF Executions to the user.
---

# alicloud_fnf_executions

This data source provides the FnF Executions of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.149.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_fnf_executions" "ids" {
  flow_name = "example_value"
  ids       = ["my-Execution-1", "my-Execution-2"]
}
output "fnf_execution_id_1" {
  value = data.alicloud_fn_f_executions.ids.executions.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `flow_name` - (Required, String) The name of the flow.
* `ids` - (Optional, Computed, List)  A list of Execution IDs. The value formats as `<flow_name>:<execution_name>`.
* `name_regex` - (Optional, String) A regex string to filter results by Execution name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `Running`, `Stopped`, `Succeeded`, `Failed`, `TimedOut`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Execution names.
* `executions` - A list of Fn F Executions.

---

### `executions`

The executions supports the following attributes:

* `execution_name` - (String) The name of the execution.
* `flow_name` - (String) The name of the flow.
* `id` - (String) The ID of the Execution. The value formats as `<flow_name>:<execution_name>`.
* `input` - (String) The Input information for this execution.
* `output` - (String) The output of the execution.
* `started_time` - (String) The started time of the execution.
* `status` - (String) The status of the resource.
* `stopped_time` - (String) The stopped time of the execution.
