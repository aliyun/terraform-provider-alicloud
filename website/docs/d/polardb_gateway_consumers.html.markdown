---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_consumers"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-consumers"
description: |-
  Provides a list of PolarDB AI Gateway Consumers.
---

# alicloud_polardb_gateway_consumers

Provides a list of PolarDB AI Gateway Consumers. API keys are deliberately omitted.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_consumers" "example" {
  gateway_id        = alicloud_polardb_gateway.example.id
  consumer_group_id = alicloud_polardb_gateway_consumer_group.example.consumer_group_id
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The ID of the PolarDB AI gateway.
* `ids` - (Optional, List, Available since v2.1.0) A list of consumer IDs used to filter results.
* `consumer_group_id` - (Optional, String, Available since v2.1.0) The consumer group ID used to filter results.

## Attributes Reference

* `consumers` - A list of consumers.

---

### `consumers`

The consumers supports the following attributes:

* `id` - (String) The consumer ID.
* `name` - (String) The consumer name.
* `consumer_group_id` - (String) The consumer group ID.
* `consumer_group_name` - (String) The consumer group name.
* `nickname` - (String) The consumer nickname.
* `allowed_models` - (String) The models the consumer is allowed to access.
* `month_to_date_cost_count` - (Int) The month-to-date cost count.
* `lifetime_cost_count` - (Int) The lifetime cost count.
* `month_to_date_token_count` - (Int) The month-to-date token count.
* `lifetime_token_count` - (Int) The lifetime token count.
* `create_time` - (String) The creation time.
* `modify_time` - (String) The last modification time.
