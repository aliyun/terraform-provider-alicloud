---
subcategory: "Private Link"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_connections"
sidebar_current: "docs-alicloud-datasource-privatelink-vpc-endpoint-connections"
description: |-
  Provides a list of Privatelink Vpc Endpoint Connections to the user.
---

# alicloud_privatelink_vpc_endpoint_connections

This data source provides the Privatelink Vpc Endpoint Connections of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.110.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_privatelink_vpc_endpoint_connections" "example" {
  service_id = "example_value"
  status     = "Connected"
}

output "first_privatelink_vpc_endpoint_connection_id" {
  value = data.alicloud_privatelink_vpc_endpoint_connections.example.connections.0.id
}
```

## Argument Reference

The following arguments are supported:

* `endpoint_id` - (Optional, String) The ID of the Vpc Endpoint.
* `endpoint_owner_id` - (Optional, Int) The endpoint owner id.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `service_id` - (Required, String) The ID of the Vpc Endpoint Service.
* `status` - (Optional, String) The status of Vpc Endpoint Connection. Valid Values: `Connected`, `Connecting`, `Deleted`, `Deleting`, `Disconnected`, `Disconnecting`, `Pending` and `ServiceDeleted`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpc Endpoint Connection IDs.
* `connections` - A list of Privatelink Vpc Endpoint Connections.

---

### `connections`

The connections supports the following attributes:

* `bandwidth` - (Int) The Bandwidth.
* `traffic_control_mode` - (String) The traffic control mode of the endpoint connection.
* `endpoint_id` - (String) The ID of the Vpc Endpoint.
* `endpoint_owner_id` - (Int) The owner ID of the endpoint.
* `id` - (String) The ID of the Vpc Endpoint Connection.
* `status` - (String) The status of Vpc Endpoint Connection.
