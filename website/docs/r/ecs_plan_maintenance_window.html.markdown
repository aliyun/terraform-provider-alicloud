---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_plan_maintenance_window"
description: |-
  Provides an ECS Plan Maintenance Window resource.
---

# alicloud_ecs_plan_maintenance_window

Provides an ECS Plan Maintenance Window resource. A plan maintenance window tells ECS when planned maintenance actions may run on the instances matched by its target-resource filter.

For information about ECS Plan Maintenance Window and how to use it, see [What is PlanMaintenanceWindow](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/CreatePlanMaintenanceWindow).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** The window applies to matching ECS instances across all regions in the account. The provider region only routes API requests; it does not limit the window's target resources.

-> **NOTE:** `Redeploy` allows system maintenance to redeploy matched instances. On instances with local disks, redeployment erases all data on the local disks. Back up important data or migrate it to cloud disks before selecting `Redeploy`.

-> **NOTE:** The `start_time` and `end_time` values of `time_period.0.range_list` are in UTC, and each range must span at least 2 hours. Hours range from `00` to `23`; minutes support only `00`.

-> **NOTE:** For `Weekly` windows, the time format is `Monday,01:00` (weekday is substitutable, `Sunday` included); for `Daily` windows, it is `01:00`.

-> **NOTE:** `min_maintenance_interval` is the minimum lead time from publication of a matching planned-maintenance event to its planned execution. It accepts values from `1` to `48` hours and defaults to `1` hour. ECS searches for a matching window from event publication plus this interval through event publication plus this interval plus `48` hours; if no window matches, the window and interval do not take effect. The setting is only supported when `support_maintenance_action` is `Reboot` or `Redeploy`; it cannot be set when `support_maintenance_action` is `PerformanceImpact`.

-> **NOTE:** The default operation budgets are `5m` for `create`, `update` and `delete`, and `1m` for `read`. See [Timeouts](#timeouts) for configuration.

-> **NOTE:** Each window targets exactly one resource type through `scope`. `scope = "Tag"` requires `tags` and forbids `resource_group_id`; `scope = "ResourceGroup"` requires `resource_group_id` and forbids `tags`; `scope = "All"` forbids both.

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

  min_maintenance_interval = 24

  timeouts {
    create = "10m"
    read   = "2m"
    update = "10m"
    delete = "10m"
  }
}
```

Filter the target resources by tag:

```terraform
variable "name" {
  default = "terraform-example"
}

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

  scope = "Tag"
  tags = [{
    key   = "Environment"
    value = "Production"
  }]
}
```

## Argument Reference

The following arguments are supported:

* `enable` - (Required, Bool) Specifies whether to enable the plan maintenance window. `true` enables it, `false` disables it.
* `min_maintenance_interval` - (Optional, Int) The minimum lead time, in hours, from publication of a matching planned-maintenance event to its planned execution on instances matched by the window. Valid values: `1` to `48`. Defaults to `1`. ECS searches for a matching window from event publication plus this interval through event publication plus this interval plus `48` hours; if no window matches, the window and interval do not take effect. Only supported when `support_maintenance_action` is `Reboot` or `Redeploy`, not `PerformanceImpact`.
* `plan_window_name` - (Required, String) The name of the plan maintenance window. It must be 2 to 200 characters long and may contain Unicode letters and digits, plus the half-width colon (`:`), underscore (`_`), period (`.`) and hyphen (`-`).
* `resource_group_id` - (Optional, String) The ID of the resource group that the window applies to. Required when `scope` is `ResourceGroup`; must not be set for any other `scope`.
* `scope` - (Required, String) The scope of the target resources. Valid values: `All`, `Tag`, `ResourceGroup`. Exactly one target type is allowed: `Tag` requires `tags` and forbids `resource_group_id`; `ResourceGroup` requires `resource_group_id` and forbids `tags`; `All` forbids both.
* `support_maintenance_action` - (Required, String) The maintenance action that matching system-maintenance events may perform during the window. Valid values:
  - `Reboot` - Restarts the instance for system maintenance.
  - `Redeploy` - Redeploys the instance for system maintenance and can also cover system-maintenance reboot events. Selecting this action does not itself authorize `SystemMaintenance.Redeploy`; before the event can match a window, authorize it through the instance maintenance setting `AutoRedeploy` or by responding to `SystemMaintenance.Redeploy:Inquiring`. See the local-disk warning above.
  - `PerformanceImpact` - Allows maintenance that may cause short-term performance degradation without restarting or redeploying the instance.
* `tags` - (Optional, Set) The tag key-value pairs that the window applies to. Required when `scope` is `Tag`; must not be set for any other `scope`. See [`tags`](#tags) below.
* `time_period` - (Required, List of Object) The period and time ranges of the plan maintenance window, given as a one-element list. Time values are in UTC. See [`time_period`](#time_period) below.

---

### `tags`

The `tags` block supports the following attributes:

* `key` - (String) The key of the tag used to filter the target resources.
* `value` - (String) The value of the tag used to filter the target resources.

---

### `time_period`

The `time_period` block supports the following attributes:

* `period_unit` - (String) The period unit of the window. Valid values: `Daily`, `Weekly`.
* `range_list` - (List of Object) The time ranges in which the window takes effect within the period. See [`range_list`](#time_period-range_list) below.

---

### `time_period-range_list`

The `range_list` block supports the following attributes:

* `start_time` - (String) The start time of the window (UTC). `Weekly` format: `Monday,22:00` (weekday substitutable, `Sunday` included); `Daily` format: `22:00`. Hours: `00`-`23`; minutes: only `00` is supported.
* `end_time` - (String) The end time of the window (UTC), in the same format as `start_time`. Each range must span at least 2 hours; 1-hour ranges are rejected.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the resource. It is the same as `plan_window_id`.
* `plan_window_id` - (Computed, String) The unique ID of the plan maintenance window, returned by CreatePlanMaintenanceWindow.
* `min_maintenance_interval` - (Optional, Int) The configured minimum lead time, in hours, from publication of a matching planned-maintenance event to its planned execution. Defaults to `1`; only set for `Reboot`/`Redeploy` windows.
* `create_time` - (Computed, String) The creation time of the plan maintenance window, in ISO 8601 UTC format `yyyy-MM-ddTHH:mm:ssZ`.
* `modified_time` - (Computed, String) The last modification time of the plan maintenance window.

## Timeouts

The `timeouts` block supports `create`, `read`, `update` and `delete`. Each value uses Go duration format, such as `30s`, `5m` or `2h45m`. Defaults are `5m` for `create`, `update` and `delete`, and `1m` for `read`. Each configured budget covers the entire corresponding operation, including the initial API request, retries, all readback pages, convergence waits and delete-confirmation reads; later stages use only the remaining budget rather than restarting it.

## Import

ECS Plan Maintenance Window can be imported using the `id`, e.g.

```shell
$ terraform import alicloud_ecs_plan_maintenance_window.example <plan_window_id>
```
