---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_rate_limit_policies"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-rate-limit-policies"
description: |-
  Provides a list of PolarDB AI Gateway Rate Limit Policies.
---

# alicloud_polardb_gateway_rate_limit_policies

Provides a list of PolarDB AI Gateway Rate Limit Policies.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_rate_limit_policies" "example" {
  gateway_id = alicloud_polardb_gateway.example.id
  scope_type = "Consumer"
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The ID of the PolarDB AI gateway.
* `ids` - (Optional, List, Available since v2.1.0) A list of rate limit policy IDs.
* `scope_type` - (Optional, String, Available since v2.1.0) The rate limit dimension. Valid values: `ConsumerGroup`, `Consumer`.
* `scope_ref_id` - (Optional, String, Available since v2.1.0) The consumer group or consumer ID.

## Attributes Reference

* `policies` - A list of rate limit policies.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) The policy ID.
* `policy_type` - (String) The policy type.
* `scope_type` - (String) The rate limit dimension.
* `scope_ref_id` - (String) The dimension object ID.
* `rate_limit_rpm` - (String) The maximum requests per minute.
* `rate_limit_tpm` - (String) The maximum tokens per minute.
* `status` - (String) The policy status.
* `create_time` - (String) The creation time.
* `modify_time` - (String) The last modification time.
