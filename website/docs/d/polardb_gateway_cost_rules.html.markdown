---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_cost_rules"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-cost-rules"
description: |-
  Provides a list of PolarDB AI Gateway cost rules.
---

# alicloud_polardb_gateway_cost_rules

Provides a list of PolarDB AI Gateway cost rules.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_cost_rules" "example" {
  gateway_id       = alicloud_polardb_gateway.example.id
  model_service_id = alicloud_polardb_gateway_model_service.example.model_service_id
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The gateway ID.
* `model_name` - (Optional, String, Available since v2.1.0) The model name.
* `model_service_id` - (Optional, String, Available since v2.1.0) The model service ID.

## Attributes Reference

* `rules` - A list of cost rules.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) The cost rule ID.
* `model_name` - (String) The model name.
* `model_service_id` - (String) The model service ID.
* `input_cost_points_per_million` - (String) The input cost points.
* `output_cost_points_per_million` - (String) The output cost points.
* `cache_cost_points_per_million` - (String) The cached-token cost points.
* `create_time` - (String) The creation time.
* `modify_time` - (String) The last modification time.
