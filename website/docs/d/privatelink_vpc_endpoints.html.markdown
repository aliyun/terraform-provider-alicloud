---
subcategory: "Private Link"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoints"
sidebar_current: "docs-alicloud-datasource-privatelink-vpc-endpoints"
description: |-
  Provides a list of Privatelink Vpc Endpoints to the user.
---

# alicloud_privatelink_vpc_endpoints

This data source provides the Privatelink Vpc Endpoints of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.109.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_privatelink_vpc_endpoints" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_privatelink_vpc_endpoint_id" {
  value = data.alicloud_privatelink_vpc_endpoints.example.endpoints.0.id
}
```

## Argument Reference

The following arguments are supported:

* `connection_status` - (Optional, String) The status of Connection. Valid values: `Pending`, `Connecting`, `Connected`, `Disconnecting`, `Disconnected`, `Deleting`, `ServiceDeleted`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Vpc Endpoint IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Vpc Endpoint name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `service_name` - (Optional, String) The name of the terminal node service associated with the terminal node.
* `status` - (Optional, String) The status of Vpc Endpoint. Valid values: `Active`, `Creating`, `Deleted`, `Deleting`, `Inactive`, `Pending`.
* `vpc_endpoint_name` - (Optional, String) The name of Vpc Endpoint.
* `vpc_id` - (Optional, String) The private network to which the terminal node belongs..
* `tags` - (Optional, Map, Available since v1.243.0.) Query the instance bound to the tag. The format of the incoming value is `json` string, including `TagKey` and `TagValue`. `TagKey` cannot be null, and `TagValue` can be empty. Format example `{"key1":"value1"}`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Vpc Endpoint names.
* `endpoints` - A list of Privatelink Vpc Endpoints.

---

### `endpoints`

The endpoints supports the following attributes:

* `bandwidth` - (Int) The Bandwidth.
* `connection_status` - (String) The status of Connection.
* `endpoint_business_status` - (String) The status of Endpoint Business.
* `endpoint_description` - (String) The description of Vpc Endpoint.
* `endpoint_domain` - (String) The Endpoint Domain.
* `endpoint_id` - (String) The ID of the Vpc Endpoint.
* `id` - (String) The ID of the Vpc Endpoint.
* `security_group_ids` - (List) The security group associated with the terminal node network card.
* `service_id` - (String) The terminal node service associated with the terminal node.
* `service_name` - (String) The name of the terminal node service associated with the terminal node.
* `status` - (String) The status of Vpc Endpoint.
* `vpc_endpoint_name` - (String) The name of Vpc Endpoint.
* `vpc_id` - (String) The private network to which the terminal node belongs.
* `tags` - (Map) Tag tags of Vpc Endpoint.
