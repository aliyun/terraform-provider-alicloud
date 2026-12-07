---
subcategory: "Auto Scaling"
layout: "alicloud"
page_title: "Alicloud: alicloud_ess_scaling_groups"
sidebar_current: "docs-alicloud_ess_scaling_groups"
description: |-
    Provides a list of scaling groups available to the user.
---

# alicloud_ess_scaling_groups

This data source provides available scaling group resources.

-> **NOTE:** Available since v1.39.0

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

locals {
  name = "${var.name}-${random_integer.default.result}"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = local.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = local.name
}

resource "alicloud_ess_scaling_group" "default" {
  min_size           = 1
  max_size           = 1
  scaling_group_name = local.name
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
}

data "alicloud_ess_scaling_groups" "scalinggroups_ds" {
  ids        = [alicloud_ess_scaling_group.default.id]
  name_regex = local.name
}

output "first_scaling_group" {
  value = "${data.alicloud_ess_scaling_groups.scalinggroups_ds.groups.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional) A regex string to filter resulting scaling groups by name.
* `ids` - (Optional, Computed) A list of scaling group IDs.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - A list of scaling group ids.
* `names` - A list of scaling group names.
* `groups` - A list of scaling groups.

---

### `groups`

The groups supports the following attributes:

* `id` - ID of the scaling group.
* `name` - Name of the scaling group.
* `active_scaling_configuration` -Active scaling configuration for scaling group.
* `launch_template_id` - Active launch template ID for scaling group.
* `launch_template_version` - Version of active launch template.
* `region_id` - Region ID the scaling group belongs to.
* `min_size` - The minimum number of ECS instances.
* `max_size` - The maximum number of ECS instances.
* `cooldown_time` - Default cooldown time of scaling group.
* `removal_policies` - Removal policy used to select the ECS instance to remove from the scaling group.
* `load_balancer_ids` - Slb instances id which the ECS instance attached to.
* `db_instance_ids` - Db instances id which the ECS instance attached to.
* `vswitch_ids` - Vswitches id in which the ECS instance launched.
* `lifecycle_state` - Lifecycle state of scaling group.
* `vpc_id` - The ID of the VPC to which the scaling group belongs.
* `vswitch_id` - The ID of the vSwitch to which the scaling group belongs.
* `health_check_type` - The health check method of the scaling group.
* `suspended_processes` - The Process in suspension.
* `group_deletion_protection` - Whether the scaling group deletion protection is enabled.
* `modification_time` - The modification time.
* `total_capacity` - Number of instances in scaling group.
* `total_instance_count` - The number of all ECS instances in the scaling group.
* `active_capacity` - Number of active instances in scaling group.
* `init_capacity` - (Available since v1.242.0) The number of instances that are in the Initialized state and ready to be scaled out in the scaling group.
* `pending_wait_capacity` - (Available since v1.242.0) The number of ECS instances that are in the Pending Add state in the scaling group.
* `removing_wait_capacity` - (Available since v1.242.0) The number of ECS instances that are in the Pending Remove state in the scaling group.
* `protected_capacity` - (Available since v1.242.0) The number of ECS instances that are in the Protected state in the scaling group.
* `standby_capacity` - (Available since v1.242.0) The number of instances that are in the Standby state in the scaling group.
* `spot_capacity` - (Available since v1.242.0) The number of preemptible instances in the scaling group.
* `stopped_capacity` - (Available since v1.242.0) The number of instances that are in Economical Mode in the scaling group.
* `pending_capacity` - (Available since v1.242.0) The number of ECS instances that are being added to the scaling group and still being configured.
* `removing_capacity` - (Available since v1.242.0) The number of ECS instances that are being removed from the scaling group.
* `system_suspended` - (Available since v1.242.0) Indicates whether Auto Scaling stops executing the scaling operation in the scaling group.
* `monitor_group_id` - (Available since v1.242.0) The ID of the CloudMonitor application group that is associated with the scaling group.
* `enable_desired_capacity` - (Available since v1.242.0) Indicates whether the Expected Number of Instances feature is enabled.
* `creation_time` - Creation time of scaling group.
* `tags` - A mapping of tags to assign to the resource.
* `stop_instance_timeout` - (Available since v1.242.0) The period of time that is required by an ECS instance to enter the Stopped state during the scale-in process. Unit: seconds.
* `desired_capacity` - (Available since v1.242.0) The expected number of ECS instances in the scaling group. Auto Scaling automatically maintains the expected number of ECS instances that you specified.
* `max_instance_lifetime` - (Available since v1.242.0) The maximum life span of each instance in the scaling group. Unit: seconds.
* `multi_az_policy` - (Available since v1.242.0) The scaling policy of the multi-zone scaling group of the ECS type.
* `group_type` - (Available since v1.242.0) The type of the instances in the scaling group.
* `resource_group_id` - (Available since v1.242.0) The ID of the resource group to which the scaling group that you want to query belongs.
* `spot_instance_remedy` - (Available since v1.242.0) Indicates whether supplementation of preemptible instances is enabled. If this parameter is set to true, Auto Scaling creates an instance to replace a preemptible instance when Auto Scaling receives a system message indicating that the preemptible instance is to be reclaimed.
* `spot_instance_pools` - (Available since v1.242.0) The number of instance types. Auto Scaling creates preemptible instances of multiple instance types that are provided at the lowest price.
* `on_demand_percentage_above_base_capacity` - (Available since v1.242.0) The percentage of pay-as-you-go instances in the excess instances when the minimum number of pay-as-you-go instances is reached. OnDemandBaseCapacity specifies the minimum number of pay-as-you-go instances that must be contained in the scaling group.
* `on_demand_base_capacity` - (Available since v1.242.0) The lower limit of the number of pay-as-you-go instances in the scaling group.
* `spot_allocation_strategy` - (Available since v1.242.0) The allocation policy of preemptible instances. This parameter indicates the method used by Auto Scaling to select instance types to create the required number of preemptible instances. This parameter takes effect only if you set `multi_az_policy` to COMPOSABLE.
* `allocation_strategy` -  (Available since v1.242.0) The allocation policy of instances. Auto Scaling selects instance types based on the allocation policy to create instances. The allocation policy applies to pay-as-you-go and preemptible instances.
* `az_balance` - (Available since v1.242.0) Indicates whether instances in the scaling group are evenly distributed across multiple zones.
* `scaling_policy` - (Available since v1.242.0) The reclaim mode of the scaling group.
* `capacity_options_on_demand_base_capacity` - (Available since v1.249.0) The minimum number of pay-as-you-go instances required in the scaling group. When the actual number of pay-as-you-go instances drops below the minimum threshold, Auto Scaling preferentially creates pay-as-you-go instances. Valid values: `0` to `1000`.
* `capacity_options_on_demand_percentage_above_base_capacity` - (Available since v1.249.0) The percentage of pay-as-you-go instances in the excess instances when the minimum number of pay-as-you-go instances is reached. OnDemandBaseCapacity specifies the minimum number of pay-as-you-go instances that must be contained in the scaling group. Valid values: `0` to `100`.
* `capacity_options_compensate_with_on_demand` - (Available since v1.249.0) Indicates whether pay-as-you-go instances can be automatically created to meet the requirement on the number of ECS instances when the expected capacity of preemptible instances cannot be provided due to reasons such as cost-related issues and insufficient resources. This parameter is available only if you set MultiAZPolicy to COST_OPTIMIZED. Valid values: `true`, `false`.
* `capacity_options_spot_auto_replace_on_demand` - (Available since v1.249.0) Indicates whether pay-as-you-go instances can be replaced with preemptible instances. If you specify CompensateWithOnDemand, it may result in a higher percentage of pay-as-you-go instances compared to the value of OnDemandPercentageAboveBaseCapacity. If you specify this parameter, Auto Scaling preferentially deploys preemptible instances to replace the surplus pay-as-you-go instances when preemptible instance types are available. If you specify CompensateWithOnDemand, Auto Scaling creates pay-as-you-go instances when preemptible instance types are insufficient. To avoid retaining these pay-as-you-go instances for extended periods, Auto Scaling attempts to replace them with preemptible instances when sufficient preemptible instance types become available. Valid values: `true`, `false`.
* `compensate_with_on_demand` - (Available since v1.249.0) Indicates whether pay-as-you-go instances can be automatically created to meet the requirement on the number of ECS instances when the expected capacity of preemptible instances cannot be provided due to reasons such as cost-related issues and insufficient resources. This parameter is available only if you set MultiAZPolicy to COST_OPTIMIZED. Valid values: `true`, `false`.
* `launch_template_override` - (Available since v1.249.0) The instance types that are specified by using the Extend Launch Template feature.

---

### `groups-launch_template_override`

The launch_template_override supports the following attributes:

* `instance_type` - (Available since v1.249.0) The instance type. The instance type that is specified by this parameter overwrites the instance type that is specified in the launch template.
* `weighted_capacity` - (Available since v1.249.0) The weight of the instance type. The value of this parameter indicates the capacity of a single instance of the specified instance type in the scaling group. A greater weight indicates that a smaller number of instances of the specified instance type are required to reach the expected capacity.
* `spot_price_limit` - (Available since v1.249.0) The maximum bid price of instance type N that is specified by LaunchTemplateOverride.N.InstanceType. You can specify N instance types by using the Extend Launch Template feature. Valid values of N: 1 to 10.
