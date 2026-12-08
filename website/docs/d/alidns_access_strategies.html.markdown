---
subcategory: "Alidns"
layout: "alicloud"
page_title: "Alicloud: alicloud_alidns_access_strategies"
sidebar_current: "docs-alicloud-datasource-alidns-access-strategies"
description: |-
  Provides a list of Alidns Access Strategies to the user.
---

# alicloud_alidns_access_strategies

This data source provides the Alidns Access Strategies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.152.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_alidns_access_strategies" "ids" {
  instance_id   = "example_value"
  strategy_mode = "example_value"
  ids           = ["example_value-1", "example_value-2"]
  name_regex    = "the_resource_name"
}
output "alidns_access_strategy_id_1" {
  value = data.alicloud_alidns_access_strategies.ids.strategies.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Access Strategy IDs.
* `instance_id` - (Required, String) The Id of the associated instance.
* `lang` - (Optional, String) The lang.
* `name_regex` - (Optional, String) A regex string to filter results by Access Strategy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `strategy_mode` - (Required, String) The type of the access policy. Valid values:
  - `GEO`: based on geographic location.
  - `LATENCY`: Based on delay.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Access Strategy names.
* `strategies` - A list of Alidns Access Strategies.

---

### `strategies`

The strategies supports the following attributes:

* `access_strategy_id` - (String) The first ID of the resource.
* `create_time` - (String) The time when the access policy was created.
* `create_timestamp` - (String) The timestamp that indicates when the access policy was created.
* `default_addr_pool_type` - (String) The type of the primary address pool.
* `default_addr_pools` - The address pools in the primary address pool group.
* `default_available_addr_num` - (Int) The number of addresses currently available in the primary address pool.
* `default_latency_optimization` - (String) Indicates whether scheduling optimization for latency resolution was enabled for the primary address pool group.
* `default_lba_strategy` - (String) The load balancing policy of the primary address pool group.
* `default_max_return_addr_num` - (Int) The maximum number of addresses returned by the primary address pool set.
* `default_min_available_addr_num` - (Int) The minimum number of available addresses for the primary address pool set.
* `effective_addr_pool_group_type` - (String) The type of the active address pool group.
* `failover_addr_pool_type` - (String) The type of the secondary address pool.
* `failover_addr_pools` - The address pools in the secondary address pool group.
* `failover_available_addr_num` - (Int) The number of available addresses in the standby address pool.
* `failover_latency_optimization` - (String) Indicates whether scheduling optimization for latency resolution was enabled for the secondary address pool group.
* `failover_lba_strategy` - (String) The load balancing policy of the secondary address pool group.
* `failover_max_return_addr_num` - (Int) The maximum number of returned addresses in the standby address pool.
* `failover_min_available_addr_num` - (Int) The minimum number of available addresses in the standby address pool.
* `id` - (String) The ID of the Access Strategy.
* `instance_id` - (String) The Id of the associated instance.
* `lines` - List of source regions.
* `strategy_mode` - (String) The type of the access policy.
* `strategy_name` - (String) The name of the access policy.
* `access_mode` - (String) The primary/secondary switchover policy for address pool groups.

---

### `strategies-default_addr_pools`

The default_addr_pools supports the following attributes:

* `addr_pool_id` - (String) The ID of the address pool.
* `lba_weight` - (Int) The weight of the address pool.
* `name` - (String) The name of the address pool.
* `addr_count` - (Int) The number of addresses in the address pool.

---

### `strategies-failover_addr_pools`

The failover_addr_pools supports the following attributes:

* `lba_weight` - (Int) The weight of the address pool.
* `name` - (String) The name of the address pool.
* `addr_count` - (Int) The number of addresses in the address pool.
* `addr_pool_id` - (String) The ID of the address pool.

---

### `strategies-lines`

The lines supports the following attributes:

* `group_code` - (String) The code of the source region group.
* `group_name` - (String) The name of the source region group.
* `line_code` - (String) The line code of the source region.
* `line_name` - (String) The line name of the source region.
