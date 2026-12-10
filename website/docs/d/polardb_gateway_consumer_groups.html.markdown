---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_gateway_consumer_groups"
sidebar_current: "docs-alicloud-datasource-polardb-gateway-consumer-groups"
description: |-
  Provides a list of PolarDB AI Gateway Consumer Groups.
---

# alicloud_polardb_gateway_consumer_groups

Provides a list of PolarDB AI Gateway Consumer Groups.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_gateway_consumer_groups" "example" {
  gateway_id = alicloud_polardb_gateway.example.id
}
```

## Argument Reference

* `gateway_id` - (Required, String, Available since v2.1.0) The ID of the PolarDB AI gateway.
* `ids` - (Optional, List, Available since v2.1.0) A list of consumer group IDs used to filter results.

## Attributes Reference

* `groups` - A list of consumer groups.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) The consumer group ID.
* `name` - (String) The consumer group name.
* `nickname` - (String) The consumer group nickname.
* `is_default` - (String) Whether the group is the default group.
* `allowed_models` - (String) The models the group is allowed to access.
* `create_time` - (String) The creation time.
* `modify_time` - (String) The last modification time.
