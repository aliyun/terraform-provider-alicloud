---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_plan_maintenance_windows"
description: |-
  Provides a list of ECS plan maintenance windows that match the filters.
---

# alicloud_ecs_plan_maintenance_windows

The `alicloud_ecs_plan_maintenance_windows` data source provides a collection of plan maintenance windows in the current region. You can filter the results by enablement on the server side, and by a regular expression on the provider side.

For information on the API and its fields, see [DescribePlanMaintenanceWindows](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/DescribePlanMaintenanceWindows).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The data source follows the whole `NextToken` pagination of `DescribePlanMaintenanceWindows` before applying `name_regex`, so the result is complete regardless of the number of windows in the region.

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

  scope = "All"
}

data "alicloud_ecs_plan_maintenance_windows" "default" {
  name_regex = "^${var.name}$"
}
```

Filter the enabled windows only:

```terraform
data "alicloud_ecs_plan_maintenance_windows" "enabled" {
  enable = true
}
```

## Argument Reference

The following arguments are supported:
* `enable` - (Optional, Bool) Filter the plan maintenance windows by their enablement. The value is sent to the server as the `Enable` filter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `name_regex` - (Optional, String) A regex string to filter results by plan maintenance window name. The filter is applied on the provider side after all pages are read.
* `output_file` - (Optional, String) Save the result to a file after running the data source.

## Attributes Reference

The following attributes are exported in addition to the arguments above:
* `id` - The ID of the data source, derived from the filters.
* `ids` - (Computed, List of String) A list of plan maintenance window IDs that match the filters.
* `windows` - (Computed, List of Object) A list of plan maintenance windows that match the filters. Each element contains the following attributes:
  * `plan_window_id` - The unique ID of the plan maintenance window.
  * `plan_window_name` - The name of the plan maintenance window.
  * `enable` - Whether the plan maintenance window is enabled.
  * `support_maintenance_action` - The maintenance action supported by the window. Valid values: `Redeploy`, `PerformanceImpact`, `Reboot`.
  * `time_period` - The period and time ranges of the window, with `period_unit` (`Daily` or `Weekly`) and a `range_list` of `start_time`/`end_time` pairs in UTC.
  * `scope` - The scope of the target resources (`All`, `Tag` or `ResourceGroup`).
  * `resource_group_id` - The ID of the resource group that the window applies to.
  * `tags` - The tag key-value pairs used to filter the target resources.
  * `min_maintenance_interval` - The minimum interval between planned maintenance actions on the same instance, in hours.
  * `create_time` - The creation time of the window, in ISO 8601 UTC format `yyyy-MM-ddTHH:mm:ssZ`.
  * `modified_time` - The last modification time of the window.
