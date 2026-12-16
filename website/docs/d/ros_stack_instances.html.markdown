---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_stack_instances"
sidebar_current: "docs-alicloud-datasource-ros-stack-instances"
description: |-
  Provides a list of Ros Stack Instances to the user.
---

# alicloud_ros_stack_instances

This data source provides the Ros Stack Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.145.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf-example-ds"
}

data "alicloud_account" "this" {}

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

data "alicloud_ros_regions" "default" {}

resource "alicloud_ros_stack_instance" "default" {
  stack_instance_account_id = data.alicloud_account.this.id
  stack_group_name          = alicloud_ros_stack_group.default.stack_group_name
  stack_instance_region_id  = data.alicloud_ros_regions.default.regions.0.region_id
  parameter_overrides {
    parameter_value = "VpcName"
    parameter_key   = "VpcName"
  }
}

data "alicloud_ros_stack_instances" "ids" {
  stack_group_name = alicloud_ros_stack_group.default.stack_group_name
  ids              = [alicloud_ros_stack_instance.default.id]
  enable_details   = true
}
output "ros_stack_instance_id_1" {
  value = data.alicloud_ros_stack_instances.ids.instances.0.id
}

data "alicloud_ros_stack_instances" "status" {
  stack_group_name = alicloud_ros_stack_instance.default.stack_group_name
  status           = "CURRENT"
  enable_details   = true
}
output "ros_stack_instance_id_2" {
  value = data.alicloud_ros_stack_instances.status.instances.0.id
}

data "alicloud_ros_stack_instances" "regionId" {
  stack_group_name         = alicloud_ros_stack_instance.default.stack_group_name
  stack_instance_region_id = alicloud_ros_stack_instance.default.stack_instance_region_id
  enable_details           = true
}
output "ros_stack_instance_id_3" {
  value = data.alicloud_ros_stack_instances.regionId.instances.0.id
}

data "alicloud_ros_stack_instances" "accountId" {
  stack_group_name          = alicloud_ros_stack_instance.default.stack_group_name
  stack_instance_account_id = alicloud_ros_stack_instance.default.stack_instance_account_id
  enable_details            = true
}
output "ros_stack_instance_id_4" {
  value = data.alicloud_ros_stack_instances.accountId.instances.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Stack Instance IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `stack_group_name` - (Required, String) The name of the stack group. The name can be up to 255 characters in length and can contain digits, letters, hyphens (-), and underscores (_). It must start with a digit or letter.
* `stack_instance_account_id` - (Optional, String) The account to which the stack instance belongs.
* `stack_instance_region_id` - (Optional, String) The region of the stack instance.
* `status` - (Optional, String) The status of the stack instance. Valid values: `CURRENT` or `OUTDATED`.
  * `CURRENT`: The stack corresponding to the stack instance is up to date with the stack group.
  * `OUTDATED`: The stack corresponding to the stack instance is not up to date with the stack group. The `OUTDATED` state has the following possible causes:
    * When the CreateStackInstances operation is called to create stack instances, the corresponding stacks fail to be created.
    * When the UpdateStackInstances or UpdateStackGroup operation is called to update stack instances, the corresponding stacks fail to be updated, or only some of the stack instances are updated.
    * The create or update operation is not complete.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instances` - A list of Ros Stack Instances.

---

### `instances`

The instances supports the following attributes:

* `id` - (String) The ID of the Stack Instance. The value formats as `<stack_group_name>:<stack_instance_account_id>:<stack_instance_region_id>`.
* `parameter_overrides` - ParameterOverrides.
* `stack_group_id` - (String) The ID of the stack group.
* `stack_group_name` - (String) The name of the stack group.
* `stack_id` - (String) The ID of the stack corresponding to the stack instance.
* `stack_instance_account_id` - (String) The account to which the stack instance belongs.
* `stack_instance_region_id` - (String) The region of the stack instance.
* `status` - (String) The status of the stack instance. Valid values: `CURRENT` or `OUTDATED`. `CURRENT` means the stack corresponding to the stack instance is up to date with the stack group. `OUTDATED` means the stack corresponding to the stack instance is not up to date with the stack group, which may be caused by: stack creation failures when CreateStackInstances is called; stack update failures or partial updates when UpdateStackInstances or UpdateStackGroup is called; or the create or update operation is not complete.
* `status_reason` - (String) The reason why the stack is in its current state.

---

### `instances-parameter_overrides`

The parameter_overrides supports the following attributes:

* `parameter_key` - (String) The key of override parameter.
* `parameter_value` - (String) The value of override parameter.
