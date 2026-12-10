---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_model_apis"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-model-apis"
description: |-
  Provides a list of PolarDB AI Gateway model APIs.
---

# alicloud_polardb_gateway_model_apis

Provides a list of PolarDB AI Gateway model APIs.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_model_apis" "example" {
  gateway_id = alicloud_polardb_gateway.example.id
  status     = "Enable"
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The gateway ID.
* `ids` - (Optional, List, Available since v2.1.0) A list of model API IDs.
* `name` - (Optional, String, Available since v2.1.0) The model API name.
* `model_category` - (Optional, String, Available since v2.1.0) The model category. Valid values: `text`, `embedding`, `rerank`.
* `path_prefix` - (Optional, String, Available since v2.1.0) The path prefix.
* `protocol` - (Optional, String, Available since v2.1.0) The protocol. Valid values: `openai`, `anthropic`, `bailian`, `vllm`.
* `status` - (Optional, String, Available since v2.1.0) The status.

## Attributes Reference

* `apis` - A list of model APIs.

---

### `apis`

The apis supports the following attributes:

* `id` - (String) The model API ID.
* `name` - (String) The model API name.
* `model_category` - (String) The model category.
* `path_prefix` - (String) The API path prefix.
* `protocol` - (String) The model API protocol.
* `status` - (String) The model API status.
* `record_input` - (String) The input recording configuration.
* `record_output` - (String) The output recording configuration.
* `route_rules` - (String) The routing rules as JSON.
* `force_model` - (String) The forced model.
* `invoke_endpoint` - (String) The invocation endpoint.
* `create_time` - (String) The creation time.
