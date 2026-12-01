---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_plan_maintenance_window"
description: |-
  Provides an ECS Plan Maintenance Window resource.
---

# alicloud_ecs_plan_maintenance_window

Provides an ECS Plan Maintenance Window resource. A plan maintenance window tells ECS when planned maintenance actions (Redeploy, PerformanceImpact, Reboot) may run on the instances matched by its target-resource filter.

For information about ECS Plan Maintenance Window and how to use it, see [What is PlanMaintenanceWindow](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/CreatePlanMaintenanceWindow).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The `start_time` and `end_time` values of `time_period.range_list` are in UTC, and each range must span at least 2 hours. Hours range from `00` to `23`; minutes support only `00`.

-> **NOTE:** For `Weekly` windows, the time format is `Monday,01:00` (weekday is substitutable, Sunday included); for `Daily` windows, it is `01:00`.

-> **NOTE:** `min_maintenance_interval` accepts values from `1` to `48` hours.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "Redeploy"

  time_period = [{
    period_unit = "Daily"
    range_list = [{
      start_time = "01:00"
      end_time   = "03:00"
    }]
  }]

  target_resource = [{
    scope = "All"
  }]

  min_maintenance_interval = 24
}
```

Filter the target resources by tag:

```terraform
resource "alicloud_ecs_plan_maintenance_window" "default" {
  plan_window_name           = var.name
  enable                     = true
  support_maintenance_action = "PerformanceImpact"

  time_period = [{
    period_unit = "Weekly"
    range_list = [{
      start_time = "Monday,01:00"
      end_time   = "Monday,03:00"
    }]
  }]

  target_resource = [{
    scope = "Tag"
    tags = [{
      key   = "Environment"
      value = "Production"
    }]
  }]
}
```

## Argument Reference

The following arguments are supported:
* `enable` - (Required, Bool) Specifies whether to enable the plan maintenance window. `true` enables it, `false` disables it.
* `min_maintenance_interval` - (Optional, Int) The minimum interval between planned maintenance actions on the same instance, in hours. Valid values: `1` to `48`.
* `plan_window_name` - (Required, String) The name of the plan maintenance window.
* `support_maintenance_action` - (Required, String) The maintenance action supported by the window. Valid values: `Redeploy`, `PerformanceImpact`, `Reboot`.
* `target_resource` - (Required, List of Object) The target resources that the plan maintenance window applies to, given as a one-element list. See [`target_resource`](#target_resource) below.
* `time_period` - (Required, List of Object) The period and time ranges of the plan maintenance window, given as a one-element list. Time values are in UTC. See [`time_period`](#time_period) below.

### `target_resource`

The `target_resource` object supports the following:
* `scope` - (Required, String) The scope type of the target resources. Valid values: `All`, `Tag`, `ResourceGroup`.
* `tags` - (Optional, Set) The tag key-value pairs that the window applies to. Required when `scope` is `Tag`. See [`tags`](#tags) below.

-> **NOTE:** When `scope` is `ResourceGroup`, set the top-level `resource_group_id` attribute; it is sent to the API as `TargetResource.ResourceGroupId`.

### `tags`

The `tags` block supports the following:
* `key` - (Required, String) The key of the tag used to filter the target resources.
* `value` - (Required, String) The value of the tag used to filter the target resources.

### `time_period`

The `time_period` object supports the following:
* `period_unit` - (Required, String) The period unit of the window. Valid values: `Daily`, `Weekly`.
* `range_list` - (Required, List) The time ranges in which the window takes effect within the period. See [`range_list`](#range_list) below.

### `range_list`

The `range_list` block supports the following:
* `start_time` - (Required, String) The start time of the window (UTC). `Weekly` format: `Monday,22:00` (weekday substitutable, Sunday included); `Daily` format: `22:00`. Hours: `00`-`23`; minutes: only `00` is supported.
* `end_time` - (Required, String) The end time of the window (UTC), in the same format as `start_time`. Each range must span at least 2 hours; 1-hour ranges are rejected.

## Attributes Reference

The following attributes are exported:
* `id` - The ID of the resource. It is the same as `plan_window_id`.
* `plan_window_id` - (Computed, String) The unique ID of the plan maintenance window, returned by CreatePlanMaintenanceWindow.
* `create_time` - (Computed, String) The creation time of the plan maintenance window, in ISO 8601 UTC format `yyyy-MM-ddTHH:mm:ssZ`.
* `modified_time` - (Computed, String) The last modification time of the plan maintenance window.

## Import

ECS Plan Maintenance Window can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_plan_maintenance_window.example <plan_window_id>
```
