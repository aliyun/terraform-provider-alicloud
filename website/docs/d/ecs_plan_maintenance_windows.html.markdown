---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_plan_maintenance_windows"
description: |-
  Provides a list of ECS plan maintenance windows that match the filters.
---

# alicloud_ecs_plan_maintenance_windows

The `alicloud_ecs_plan_maintenance_windows` data source provides the account's plan maintenance windows that match the filters. The list is account-wide: `DescribePlanMaintenanceWindows` treats `RegionId` only as an SDK routing parameter and returns matching windows across all regions, so the results are not limited to the provider region. You can filter the results by enablement on the server side, and by a regular expression on the provider side.

For information on the API and its fields, see [DescribePlanMaintenanceWindows](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/DescribePlanMaintenanceWindows).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** The data source follows the whole `NextToken` pagination of `DescribePlanMaintenanceWindows` before applying `name_regex`, so the result is complete regardless of the number of matching windows.

-> **NOTE:** The default budget for the complete read operation, including all pages, is `1m`. See [Timeouts](#timeouts) for configuration.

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
  name_regex = "^${alicloud_ecs_plan_maintenance_window.default.plan_window_name}$"

  timeouts {
    read = "2m"
  }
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

* `id` - (Computed, String) The ID of the data source, derived from the filters.
* `ids` - (Computed, List of String) A list of plan maintenance window IDs that match the filters.
* `windows` - (Computed, List of Object) A list of plan maintenance windows that match the filters.

---

### `windows`

The `windows` block supports the following attributes:

* `plan_window_id` - (String) The unique ID of the plan maintenance window.
* `plan_window_name` - (String) The name of the plan maintenance window.
* `enable` - (Bool) Whether the plan maintenance window is enabled.
* `support_maintenance_action` - (String) The maintenance action supported by the window. Valid values: `Redeploy`, `PerformanceImpact`, `Reboot`.
* `min_maintenance_interval` - (Int) The minimum lead time, in hours, from publication of a matching planned-maintenance event to its planned execution. Defaults to `1` when not configured; only `Reboot`/`Redeploy` windows can carry a non-default value.
* `create_time` - (String) The creation time of the window, in ISO 8601 UTC format.
* `modified_time` - (String) The last modification time of the window.
* `time_period` - (Object) The period and time ranges of the window. See [`windows-time_period`](#windows-time_period) below.
* `scope` - (String) The scope of the target resources (`All`, `Tag` or `ResourceGroup`).
* `resource_group_id` - (String) The ID of the resource group that the window applies to.
* `tags` - (Set of Object) The tag key-value pairs used to filter the target resources. See [`windows-tags`](#windows-tags) below.

---

### `windows-time_period`

The `time_period` block supports the following attributes:

* `period_unit` - (String) The period unit of the window (`Daily` or `Weekly`).
* `range_list` - (List of Object) The time ranges in which the window takes effect. See [`windows-time_period-range_list`](#windows-time_period-range_list) below.

---

### `windows-time_period-range_list`

The `range_list` block supports the following attributes:

* `start_time` - (String) The start time of the window (UTC).
* `end_time` - (String) The end time of the window (UTC).

---

### `windows-tags`

The `tags` block supports the following attributes:

* `key` - (String) The key of the tag.
* `value` - (String) The value of the tag.

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `1m`. The configured budget covers the entire read operation, including retries and every `DescribePlanMaintenanceWindows` page. Each page uses only the remaining budget rather than restarting it.
