---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_custom_routing_endpoint_traffic_policies"
sidebar_current: "docs-alicloud-datasource-ga-custom-routing-endpoint-traffic-policies"
description: |-
  Provides a list of Global Accelerator (GA) Custom Routing Endpoint Traffic Policies to the user.
---

# alicloud_ga_custom_routing_endpoint_traffic_policies

This data source provides the Global Accelerator (GA) Custom Routing Endpoint Traffic Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.197.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_custom_routing_endpoint_traffic_policies" "ids" {
  ids            = ["example_id"]
  accelerator_id = "your_accelerator_id"
}

output "ga_custom_routing_endpoint_traffic_policies_id_1" {
  value = data.alicloud_ga_custom_routing_endpoint_traffic_policies.ids.custom_routing_endpoint_traffic_policies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Custom Routing Endpoint Traffic Policy IDs.
* `accelerator_id` - (Required, String) The ID of the GA instance to which the traffic policies belong.
* `listener_id` - (Optional, String) The ID of the listener to which the traffic policies belong.
* `endpoint_group_id` - (Optional, String) The ID of the endpoint group to which the traffic policies belong.
* `endpoint_id` - (Optional, String) The ID of the endpoint to which the traffic policies belong.
* `address` - (Optional, String) The IP addresses of the traffic policies.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `custom_routing_endpoint_traffic_policies` - A list of Custom Routing Endpoint Traffic Policies.

---

### `custom_routing_endpoint_traffic_policies`

The custom_routing_endpoint_traffic_policies supports the following attributes:

* `id` - (String) The id of the Global Accelerator Custom Routing Endpoint Traffic Policy. It formats as `<endpoint_id>:<custom_routing_endpoint_traffic_policy_id>`.
* `endpoint_id` - (String) The ID of the Custom Routing Endpoint.
* `custom_routing_endpoint_traffic_policy_id` - (String) The ID of the Custom Routing Endpoint Traffic Policy.
* `accelerator_id` - (String) The ID of the GA instance to which the endpoint belongs.
* `listener_id` - (String) The ID of the custom routing listener to which the endpoint belongs.
* `endpoint_group_id` - (String) The ID of the Custom Routing Endpoint Group.
* `address` - (String) The IP address of the traffic policy.
* `port_ranges` - The port range of the traffic policy.

---

### `custom_routing_endpoint_traffic_policies-port_ranges`

The port_ranges supports the following attributes:

* `from_port` - (Int) The first port of the port range.
* `to_port` - (Int) The last port of the port range.
