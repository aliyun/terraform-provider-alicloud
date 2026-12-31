---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_stack_instance"
description: |-
  Provides a Alicloud ROS Stack Instance resource.
---

# alicloud_ros_stack_instance

Provides a ROS Stack Instance resource.

For information about ROS Stack Instance and how to use it, see [What is Stack Instance](https://www.alibabacloud.com/help/en/doc-detail/151338.html).

-> **NOTE:** Available since v1.145.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ros_stack_instance&exampleId=3ac55024-5db2-2521-d121-2e8427e939a163fad69b&activeTab=example&spm=docs.r.ros_stack_instance.0.3ac550245d&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}

data "alicloud_account" "this" {
}

resource "alicloud_ros_stack_group" "default" {
  stack_group_name = var.name
  template_body    = "{\"ROSTemplateFormatVersion\":\"2015-09-01\", \"Parameters\": {\"VpcName\": {\"Type\": \"String\"},\"InstanceType\": {\"Type\": \"String\"}}}"
  description      = "test for stack groups"
  parameters {
    parameter_key   = "VpcName"
    parameter_value = "VpcName"
  }
  parameters {
    parameter_key   = "InstanceType"
    parameter_value = "InstanceType"
  }
}

resource "alicloud_ros_stack_instance" "example" {
  stack_group_name          = alicloud_ros_stack_group.default.stack_group_name
  stack_instance_account_id = data.alicloud_account.this.id
  stack_instance_region_id  = "cn-hangzhou"
  operation_preferences     = "{\"FailureToleranceCount\": 1, \"MaxConcurrentCount\": 2}"
  timeout_in_minutes        = "60"
  operation_description     = "tf-example"
  parameter_overrides {
    parameter_value = "VpcName"
    parameter_key   = "VpcName"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ros_stack_instance&spm=docs.r.ros_stack_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `operation_description` - (Optional, String) The operation description. The description must be 1 to 256 characters in length.

  -> **NOTE:** The value of `operation_description` is only sent to ROS when the stack instance is created or updated. ROS does not return this field when you query a stack instance, so the provider cannot read it back: the value in the Terraform state always comes from the configuration, and it is not populated when the resource is imported.
* `operation_preferences` - (Optional, String) The operation preferences. The operation settings. The following fields are supported:
  - `FailureToleranceCount` The maximum number of stack group operation failures that can occur. In a stack group operation, if the total number of failures does not exceed the FailureToleranceCount value, the operation succeeds. Otherwise, the operation fails. If the FailureToleranceCount parameter is not specified, the default value 0 is used. You cannot specify both FailureToleranceCount and FailureTolerancePercentage. Valid values: `0` to `20`.
  - `FailureTolerancePercentage`: The percentage of stack group operation failures that can occur. In a stack group operation, if the percentage of failures does not exceed the FailureTolerancePercentage value, the operation succeeds. Otherwise, the operation fails. You cannot specify both FailureToleranceCount and FailureTolerancePercentage. Valid values: `0` to `100`.
  - `MaxConcurrentCount`: The maximum number of accounts within which to perform this operation at one time. You cannot specify both MaxConcurrentCount and MaxConcurrentPercentage. Valid values: `1` to `20`.
  - `MaxConcurrentPercentage`: The maximum percentage of accounts within which to perform this operation at one time. You cannot specify both MaxConcurrentCount and MaxConcurrentPercentage. Valid values: `1` to `100`
* `parameter_overrides` - (Optional, Sensitive, List) ParameterOverrides. See [`parameter_overrides`](#parameter_overrides) below.
* `stack_instance_account_id` - (Required, ForceNew, String) The account to which the stack instance belongs.
* `stack_instance_region_id` - (Required, ForceNew, String) The region of the stack instance.
* `stack_group_name` - (Required, ForceNew, String) The name of the stack group.
* `retain_stacks` - (Optional, Bool) Specifies whether to retain the stack corresponding to the stack instance when the stack instance is deleted. Default value `false`.

  -> **NOTE:** This argument takes effect only when the stack instance is being destroyed. It corresponds to the `RetainStacks` parameter of the [DeleteStackInstances](https://www.alibabacloud.com/help/en/ros/developer-reference/api-ros-2019-09-10-deletestackinstances) API and is not sent when the stack instance is created or updated. When `retain_stacks` is `true`, the corresponding stack is retained and is not deleted when the stack instance is deleted from the stack group.
* `timeout_in_minutes` - (Optional, String) The timeout period that is specified for the stack creation request. Defaults to `60`. Unit: `minutes`.

---

### `parameter_overrides`

The parameter_overrides supports the following:

* `parameter_key` - (Optional, Sensitive, String) The key of override parameter. If you do not specify the key and value of the parameter, ROS uses the key and value that you specified when you created the stack group.
* `parameter_value` - (Optional, Sensitive, String) The value of override parameter. If you do not specify the key and value of the parameter, ROS uses the key and value that you specified when you created the stack group.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of Stack Instance. The value formats as `<stack_group_name>:<stack_instance_account_id>:<stack_instance_region_id>`.
* `status` - (String) The status of the stack instance. Valid values: `CURRENT` or `OUTDATED`. `CURRENT` means the stack corresponding to the stack instance is up to date with the stack group. `OUTDATED` means the stack corresponding to the stack instance is not up to date with the stack group, which may be caused by: stack creation failures when CreateStackInstances is called; stack update failures or partial updates when UpdateStackInstances or UpdateStackGroup is called; or the create or update operation is not complete.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Stack Instance.

## Import

ROS Stack Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_ros_stack_instance.example <stack_group_name>:<stack_instance_account_id>:<stack_instance_region_id>
```
