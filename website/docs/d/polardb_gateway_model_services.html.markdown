---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_model_services"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-model-services"
description: |-
  Provides a list of PolarDB AI Gateway model services.
---

# alicloud_polardb_gateway_model_services

Provides a list of PolarDB AI Gateway model services. API keys are intentionally not exported.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_model_services" "example" {
  gateway_id = alicloud_polardb_gateway.example.id
  protocol   = "openai"
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The gateway ID.
* `ids` - (Optional, List, Available since v2.1.0) A list of model service IDs.
* `name` - (Optional, String, Available since v2.1.0) The model service name.
* `model_category` - (Optional, String, Available since v2.1.0) The model category. Valid values: `text`, `embedding`, `rerank`.
* `protocol` - (Optional, String, Available since v2.1.0) The protocol. Valid values: `openai`, `anthropic`, `bailian`, `vllm`.
* `status` - (Optional, String, Available since v2.1.0) The status.

## Attributes Reference

* `services` - A list of model services.

---

### `services`

The services supports the following attributes:

* `id` - (String) The model service ID.
* `name` - (String) The model service name.
* `model_category` - (String) The model category.
* `protocol` - (String) The upstream protocol.
* `status` - (String) The model service status.
* `base_url` - (String) The upstream service URL.
* `vendor` - (String) The model service vendor.
* `create_time` - (String) The creation time.
* `input_cost_points_per_million` - (String) The input cost points.
* `output_cost_points_per_million` - (String) The output cost points.
* `request_cost_points` - (String) The per-request cost points.
