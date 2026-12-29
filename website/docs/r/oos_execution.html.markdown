---
subcategory: "Operation Orchestration Service (OOS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_oos_execution"
description: |-
  Provides a OOS Execution resource.
---

# alicloud_oos_execution

Provides a OOS Execution resource. For information about Alicloud OOS Execution and how to use it, see [What is Resource Alicloud OOS Execution](https://www.alibabacloud.com/help/doc-detail/120771.htm).

-> **NOTE:** Available since v1.93.0.

-> **NOTE:** An execution pauses in `Waiting` until an external condition is met, for example a timer trigger's preset time (`ACS::TimerTrigger`), a configured system event (`ACS::EventTrigger`), an alarm condition (`ACS::AlarmTrigger`), an approval task (`ACS::Approve` or a high-risk action confirmation), or a `Debug` step. Terraform completes the creation as soon as an execution reaches `Waiting` (or `Running` for trigger executions) instead of waiting for a terminal state, and destroying a waiting execution cancels and removes it with force.

## Example Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_oos_execution&exampleId=7c3adee2-729b-7836-bbe5-2f760e0a3f3481523941&activeTab=example&spm=docs.r.oos_execution.0.7c3adee272&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_oos_template" "default" {
  content       = <<-EOF
  {
    "FormatVersion": "OOS-2019-06-01",
    "Description": "Update Describe instances of given status",
    "Parameters":{
      "Status":{
        "Type": "String",
        "Description": "(Required) The status of the Ecs instance."
      }
    },
    "Tasks": [
      {
        "Properties" :{
          "Parameters":{
            "Status": "{{ Status }}"
          },
          "API": "DescribeInstances",
          "Service": "Ecs"
        },
        "Name": "foo",
        "Action": "ACS::ExecuteApi"
      }]
  }
  EOF
  template_name = "tf-example-name-${random_integer.default.result}"
  version_name  = "example"
  tags = {
    "Created" = "TF",
    "For"     = "acceptance Test"
  }
}

resource "alicloud_oos_execution" "example" {
  template_name = alicloud_oos_template.default.template_name
  description   = "From TF Test"
  parameters    = <<-EOF
    {"Status":"Running"}
     EOF
  tags = {
    "Created" = "TF",
    "For"     = "execution Test"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_oos_execution&spm=docs.r.oos_execution.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, ForceNew, String) The description of OOS Execution.
* `loop_mode` - (Optional, ForceNew, String) The loop mode of OOS execution. Defaults to `Automatic`. Supported values:
  - `Automatic`: Do not pause.
  - `FirstBatchPause`: Pause after the first batch.
  - `EveryBatchPause`: Pause after each batch.
* `mode` - (Optional, ForceNew, String) The mode of OOS Execution. Valid: `Automatic`, `Debug`. Default to `Automatic`. Valid values: `Automatic`, `Debug`.
* `parameters` - (Optional, ForceNew, String) The parameters required by the template. Default to `{}`.
* `parent_execution_id` - (Optional, ForceNew, String) The id of parent execution.
* `safety_check` - (Optional, ForceNew, Computed, String) The mode of safety check. If not specified, the mode returned by the server is used.
* `template_name` - (Required, ForceNew, String) The name of execution template.
* `template_version` - (Optional, ForceNew, Computed, String) The version of execution template.
* `template_content` - (Optional, ForceNew, String, Available in v1.114.0+) The content of template. When the user selects an existing template to create and execute a task, it is not necessary to pass in this field.
* `tags` - (Optional, ForceNew, Map, Available since v1.284.0) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported:

* `id` - The id of OOS Execution.
* `counters` - (String) The counters of OOS Execution.
* `create_date` - (String) The time when the execution was created.
* `end_date` - (String) The time when the execution was ended.
* `executed_by` - (String) The user who execute the template.
* `is_parent` - (Bool) Whether to include subtasks.
* `outputs` - (String) The outputs of OOS Execution.
* `ram_role` - (String) The role that executes the current template.
* `start_date` - (String) The time when the execution was started.
* `status` - (String) The status of OOS Execution.
* `status_message` - (String) The message of status.
* `template_id` - (String) The id of template.
* `update_date` - (String) The time when the execution was updated.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 11 mins) Used when creating the `alicloud_oos_execution`.

## Import

OOS Execution can be imported using the id, e.g.

```shell
$ terraform import alicloud_oos_execution.example exec-ef6xxxx
```
