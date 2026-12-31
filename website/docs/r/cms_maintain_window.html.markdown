---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_maintain_window"
description: |-
  Provides a Cloud Monitor (CMS) 2.0 Maintain Window resource.
---

# alicloud_cms_maintain_window

Provides a Cloud Monitor (CMS) 2.0 Maintain Window resource. A maintain window (silence policy) suppresses notifications for the events that match its filter during the configured effective time, while the events are still stored.

For information about Cloud Monitor (CMS) 2.0 Maintain Window and how to use it, see [What is Maintain Window](https://next.api.alibabacloud.com/document/CMS/2024-03-30/CreateMaintainWindow).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** `workspace` is required by the backend and immutable after creation. Set it to the name of your CMS workspace; the example below uses the account default workspace (`default-cms-<account_id>-cn-shanghai`) for the pinned region.

-> **NOTE:** This resource manages CMS 2.0 maintain windows (silence policies), which are different from the CMS 1.0 silence policies.

-> **NOTE:** Every write request must carry at least one of `start_time`, `end_time`, `effective` or `effect_time_range` (configured or retained in the plan): `CreateMaintainWindow` and `UpdateMaintainWindow` reject a request without any of them. When `effective` is configured, at least one of `start_time`, `end_time` or `effect_time_range` must also be configured or retained. A configuration with none of these arguments is rejected at plan time only when no retained `effect_time_range` supplies the requirement. A replacement plan (a `workspace` change or `-replace`) needs at least one of these arguments configured or retained in the plan.

-> **NOTE:** Removing an argument from the configuration has the following update behavior: `description`, `effective`, `start_time` and `end_time` are cleared on the service; `effect_time_range` keeps the stored range because `UpdateMaintainWindow` keeps an omitted `effectTimeRange` and rejects an empty object, so configure a new range to change it; removing `filter_setting.expression` clears the stored expression so `filter_setting.relation` takes effect; removing `filter_setting.relation` restores its default `AND`. Removing all four time arguments from the configuration is rejected at plan time only when no retained `effect_time_range` supplies the requirement; the update request still carries the retained range in that case.

-> **NOTE:** `enable` is reported from `GetMaintainWindow` on every read, so the attribute reflects the remote value, but Terraform never calls `EnableMaintainWindow` or `DisableMaintainWindow`. Enable or disable the maintain window outside Terraform with those APIs when needed.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
  endpoints {
    cms = "metrics.cn-shanghai.aliyuncs.com"
  }
}

variable "name" {
  default = "terraform-example"
}

data "alicloud_account" "current" {}

resource "alicloud_cms_maintain_window" "default" {
  maintain_window_name = var.name
  workspace            = "default-cms-${data.alicloud_account.current.id}-cn-shanghai"
  description          = "terraform example maintain window"
  effective            = "* * 14-18 ? * *"

  effect_time_range = [{
    day_in_week          = [1, 3]
    start_time_in_minute = 60
    end_time_in_minute   = 120
  }]

  filter_setting {
    relation = "AND"
    conditions {
      field = "labels.alertname"
      op    = "EQ"
      value = "CRITICAL"
    }
  }
}
```

## Argument Reference

The following arguments are supported:

Every write request must carry at least one of `start_time`, `end_time`, `effective` or `effect_time_range` (configured or retained in the plan); a configuration with none is rejected at plan time only when no retained `effect_time_range` supplies the requirement.

* `description` - (Optional, String) The description of the maintain window. It cannot exceed `120` characters. Removing the argument clears the stored description on update.
* `effect_time_range` - (Optional, List) The periodic time range in which the maintain window takes effect, as a single element list. Removing the argument keeps the stored range on update because the update API retains an omitted range and rejects an empty object. See [`effect_time_range`](#effect_time_range) below.
* `effective` - (Optional, String) The crontab expression that controls when the maintain window takes effect, such as `* * 14-18 ? * *`. When it is configured, at least one of `start_time`, `end_time` or `effect_time_range` must also be configured or retained. Removing the argument clears the stored expression on update.
* `end_time` - (Optional, String) The end time of the one-time effective range, expressed as epoch milliseconds (a string), such as `1796875200000`. Removing the argument clears the stored value on update.
* `filter_setting` - (Required, Object) The event filter of the maintain window. It must contain at least one `conditions` entry. See [`filter_setting`](#filter_setting) below.
* `maintain_window_name` - (Required, String) The name of the maintain window. It must be unique within the workspace and cannot exceed `120` characters.
* `start_time` - (Optional, String) The start time of the one-time effective range, expressed as epoch milliseconds (a string), such as `1796868000000`. Removing the argument clears the stored value on update.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.
* `workspace` - (Required, String, ForceNew) The name of the CMS workspace the maintain window belongs to. It is required by the backend and immutable after creation; changing it creates a new maintain window.

---

### `filter_setting`

The `filter_setting` block supports the following arguments:

* `conditions` - (Required, List) The conditions that decide whether an event matches the maintain window. At least `1` and at most `100` conditions are allowed. See [`conditions`](#filter_setting-conditions) below.
* `expression` - (Optional, String) The filter expression that combines the conditions, for example `1 and 2 or 3`. It takes precedence over `relation` when it is not empty. Removing the argument clears the stored expression on update, so the filter falls back to `relation`.
* `relation` - (Optional, String) The logical relationship between the conditions. Defaults to `AND`. It is used only when `expression` is empty; removing the argument restores the default `AND` on update. Valid values:
  - `AND`
  - `OR`

---

### `filter_setting-conditions`

The `conditions` block supports the following arguments:

* `field` - (Required, String) The event field to match, expressed as a JSON path such as `labels.alertname`.
* `op` - (Required, String) The comparison operator. Valid values:
  - `EQ`
  - `IN`
  - `CONTAIN`
* `value` - (Required, String) The value to compare the event field against. Several `IN` values are separated by commas.

---

### `effect_time_range`

The `effect_time_range` object supports the following arguments:

-> **NOTE:** Each `effect_time_range` element must specify all three arguments below. The resource is served at protocol v5, where the fields of an object-type list element carry no optional marker.

* `day_in_week` - (Required, List) The days of the week the window takes effect, where `0` is Sunday and `6` is Saturday. Valid values: `0` to `6`. The list must be in ascending order without duplicates.
* `start_time_in_minute` - (Required, Int) The minute of the day the effective range starts. Valid values: `0` to `1438`. The range cannot cross days.
* `end_time_in_minute` - (Required, Int) The minute of the day the effective range ends. Valid values: `0` to `1439`. The range cannot cross days.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, in the form `<maintain_window_id>:<workspace>`, with each component URL-path encoded (colons percent-encoded).
* `create_time` - (String) The creation time of the maintain window.
* `enable` - (Bool) Whether the maintain window is enabled. `GetMaintainWindow` refreshes this value on every read, but Terraform does not call `EnableMaintainWindow` or `DisableMaintainWindow`; use those APIs outside Terraform to change it.
* `maintain_window_id` - (String) The ID of the maintain window, returned by `CreateMaintainWindow`.
* `region_id` - (String) The region of the maintain window.
* `update_time` - (String) The last update time of the maintain window.
* `user_id` - (String) The ID of the user that created the maintain window.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the maintain window and resolving and reading back the created object.
* `read` - (Defaults to 5 mins) Used when refreshing or importing the maintain window.
* `update` - (Defaults to 5 mins) Used when updating the maintain window and reading back the updated object.
* `delete` - (Defaults to 5 mins) Used when deleting the maintain window and verifying that it is gone.

## Import

Cloud Monitor (CMS) 2.0 Maintain Window can be imported using the id, e.g.

```shell
$ terraform import alicloud_cms_maintain_window.example <maintain_window_id>:<workspace>
```

Each component of the import id is URL-path encoded: write a colon inside the maintain window ID or workspace name as `%3A` (for example, `team%3Aprod` for the workspace `team:prod`).
