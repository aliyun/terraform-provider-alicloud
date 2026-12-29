---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_stacks"
description: |-
  Provides a list of Ros Stacks to the user.
---

# alicloud_ros_stacks

This data source provides the Ros Stacks of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.106.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_ros_stack" "example" {
  stack_name    = "tf-example-ros-stacks"
  template_body = <<-EOF
    {
      "ROSTemplateFormatVersion": "2015-09-01"
    }
    EOF
}

data "alicloud_ros_stacks" "example" {
  ids = [alicloud_ros_stack.example.id]
}

output "first_ros_stack_id" {
  value = try(data.alicloud_ros_stacks.example.stacks[0].id, null)
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Stack IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Stack name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `parent_stack_id` - (Optional, String) ParentStackId.
* `show_nested_stack` - (Optional, Bool) The show nested stack.
* `stack_name` - (Optional, String) StackName.
* `status` - (Optional, String) The status of Stack. Valid values: `CREATE_COMPLETE`, `CREATE_FAILED`, `CREATE_IN_PROGRESS`, `DELETE_COMPLETE`, `DELETE_FAILED`, `DELETE_IN_PROGRESS`, `ROLLBACK_COMPLETE`, `ROLLBACK_FAILED`, `ROLLBACK_IN_PROGRESS`.
* `tags` - (Optional, Map) Query the instance bound to the tag. The format of the incoming value is `json` string, including `TagKey` and `TagValue`. `TagKey` cannot be null, and `TagValue` can be empty. Format example `{"key1":"value1"}`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Stack names.
* `stacks` - A list of Ros Stacks.

---

### `stacks`

The stacks supports the following attributes:

* `deletion_protection` - (String) Specifies whether to enable deletion protection on the stack.
* `description` - (String) The Description of the Stack.
* `disable_rollback` - (Bool) Specifies whether to disable rollback on stack creation failure..
* `drift_detection_time` - (String) Drift DetectionTime.
* `id` - (String) The ID of the Stack.
* `parent_stack_id` - (String) Parent Stack Id.
* `ram_role_name` - (String) The RamRoleName.
* `root_stack_id` - (String) Root Stack Id.
* `stack_drift_status` - (String) Stack DriftStatus.
* `stack_id` - (String) Stack Id.
* `stack_name` - (String) Stack Name.
* `stack_policy_body` - (String) The structure that contains the stack policy body.
* `status` - (String) The status of Stack.
* `status_reason` - (String) Status Reason.
* `tags` - (Map) Tags of the Stack.
* `template_description` - (String) Template Description.
* `timeout_in_minutes` - (Int) Specifies whether to use the values that were passed last time for the parameters that you do not specify in the current request.
* `parameters` - The parameters.

---

### `stacks-parameters`

The parameters supports the following attributes:

* `parameter_key` - (String) The key of parameters.
* `parameter_value` - (String) The value of parameters.
