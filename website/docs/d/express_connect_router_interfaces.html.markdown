---
subcategory: "Express Connect"
layout: "alicloud"
page_title: "Alicloud: alicloud_express_connect_router_interfaces"
sidebar_current: "docs-alicloud-datasource-express-connect-router-interfaces"
description: |-
  Provides a list of Router Interface owned by an Alibaba Cloud account.
---

# alicloud_express_connect_router_interfaces

This data source provides Router Interface available to the user.[What is Router Interface](https://www.alibabacloud.com/help/en/express-connect/developer-reference/api-vpc-2016-04-28-describerouterinterfaces-efficiency-channels)

-> **NOTE:** Available since v1.199.0

## Example Usage

```terraform
data "alicloud_express_connect_router_interfaces" "default" {
  ids        = ["${alicloud_router_interface.default.id}"]
  name_regex = alicloud_router_interface.default.name
}

output "alicloud_router_interface_example_id" {
  value = data.alicloud_express_connect_router_interfaces.default.interfaces.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Router Interface IDs.
* `include_reservation_data` - (Optional, String) Does it contain renewal data. Valid values: `true`, `false`.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `filter` - (Optional) Custom filter block as described below. See [`filter`](#filter) below.

---

### `filter`

More complex filters can be expressed using one or more `filter` sub-blocks,
which take the following arguments:

* `key` - (Optional, String) The key of the field to filter by.
* `value` - (Optional, List) Set of values that are accepted for the given field.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Router Interface IDs.
* `names` - (List) A list of name of Router Interfaces.
* `interfaces` - A list of Router Interface Entries.

---

### `interfaces`

The interfaces supports the following attributes:

* `access_point_id` - (String) The access point ID to which the VBR belongs.
* `bandwidth` - (Int) The bandwidth of the resource.
* `business_status` - (String) The businessStatus of the resource. Valid Values: `Normal`, `FinancialLocked`, `SecurityLocked`.
* `connected_time` - (String) The connected time of the resource.
* `create_time` - (String) The creation time of the resource
* `cross_border` - (Bool) The cross border of the resource.
* `description` - (String) The description of the router interface.
* `end_time` - (String) The end time of the resource.
* `has_reservation_data` - (String) The has reservation data of the resource.
* `hc_rate` - (Int) The hc rate of the resource.
* `hc_threshold` -  (String) The hc threshold of the resource.
* `health_check_source_ip` - (String) The health check source IP address, must be an unused IP within the local VPC.
* `health_check_target_ip` - (String) The IP address for health screening purposes.
* `id` - (String) The ID of the router interface.
* `opposite_access_point_id` -(String) The Access point ID to which the other end belongs.
* `opposite_bandwidth` -  (Int) The opposite bandwidth of the router on the other side.
* `opposite_interface_business_status` - (String) The opposite interface business status of the router on the other side. Valid Values: `Normal`, `FinancialLocked`, `SecurityLocked`.
* `opposite_interface_id` - (String) The Interface ID of the router at the other end.
* `opposite_interface_owner_id` - (String) The AliCloud account ID of the owner of the router interface on the other end.
* `opposite_interface_spec` - (String) The opposite interface spec of the router on the other side. Valid Values: `Mini.2`, `Mini.5`, `Mini.5`, `Small.2`, `Small.5`, `Middle.1`, `Middle.2`, `Middle.5`, `Large.1`, `Large.2`, `Large.5`, `XLarge.1`, `Negative`.
* `opposite_interface_status` - (String) The opposite interface status of the router on the other side. Valid Values: `Idle`, `AcceptingConnecting`, `Connecting`, `Activating`, `Active`, `Modifying`, `Deactivating`, `Inactive`, `Deleting`.
* `opposite_region_id` - (String) The geographical ID of the location of the receiving end of the connection.
* `opposite_router_id` - (String) The id of the router at the other end.
* `opposite_router_type` - (String) The opposite router type of the router on the other side. Valid Values: `VRouter`, `VBR`.
* `opposite_vpc_instance_id` - (String) The opposite vpc instance id of the router on the other side.
* `payment_type` - (String) The payment methods for router interfaces. Valid Values: `PrePaid`, `PostPaid`.
* `reservation_active_time` - (String) The reservation active time of the resource.
* `reservation_bandwidth` - (String) The reservation bandwidth of the resource.
* `reservation_internet_charge_type` - (String) The reservation internet charge type of the resource.
* `reservation_order_type` - (String) The reservation order type of the resource.
* `role` - (String) The role of the router interface. Valid Values: `InitiatingSide`, `AcceptingSide`.
* `router_id` - (String) The router id associated with the router interface.
* `router_interface_id` - (String) The first ID of the resource.
* `router_interface_name` - (String) The name of the resource.
* `router_type` - (String) The type of router associated with the router interface. Valid Values: `VRouter`, `VBR`.
* `spec` - (String) The specification of the router interface. Valid Values: `Mini.2`, `Mini.5`, `Mini.5`, `Small.2`, `Small.5`, `Middle.1`, `Middle.2`, `Middle.5`, `Large.1`, `Large.2`, `Large.5`, `XLarge.1`, `Negative`.
* `status` - (String) The status of the resource. Valid Values: `Idle`, `AcceptingConnecting`, `Connecting`, `Activating`, `Active`, `Modifying`, `Deactivating`, `Inactive`, `Deleting`.
* `vpc_instance_id` - (String) The vpc instance id of the resource.
