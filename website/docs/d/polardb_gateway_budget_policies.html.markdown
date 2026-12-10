---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_budget_policies"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-budget-policies"
description: |-
  Provides a list of PolarDB AI Gateway Budget Policies.
---

# alicloud_polardb_gateway_budget_policies

Provides a list of PolarDB AI Gateway Budget Policies.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_budget_policies" "example" {
  gateway_id            = alicloud_polardb_gateway.example.id
  budget_dimension_type = "Consumer"
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The ID of the PolarDB AI gateway.
* `ids` - (Optional, List, Available since v2.1.0) A list of budget policy IDs.
* `status` - (Optional, String, Available since v2.1.0) The policy status. Valid values: `Enabled`, `Disabled`, `Disenabled`.
* `budget_dimension_type` - (Optional, String, Available since v2.1.0) The policy dimension. Valid values: `ConsumerGroup`, `Consumer`.
* `budget_dimension_ref_id` - (Optional, String, Available since v2.1.0) The consumer group or consumer ID.
* `scope_ref_name` - (Optional, String, Available since v2.1.0) The dimension object name.

## Attributes Reference

* `policies` - A list of budget policies.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) The budget policy ID.
* `budget_type` - (String) The budget type.
* `budget_dimension_type` - (String) The policy dimension.
* `budget_dimension_ref_id` - (String) The dimension object ID.
* `reset_day_of_month` - (Int) The monthly reset day.
* `budget_points` - (String) The budget amount in points.
* `alert_threshold_pct` - (Int) The alert threshold percentage.
* `status` - (String) The policy status.
* `used_points` - (Int) The used points.
* `alert_triggered` - (Bool) Whether the alert was triggered.
* `exceeded` - (String) Whether the budget was exceeded.
* `create_time` - (String) The creation time.
* `modify_time` - (String) The last modification time.
