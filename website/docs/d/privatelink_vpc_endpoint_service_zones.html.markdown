---
subcategory: "Private Link"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_service_zones"
description: |-
  This data source provides the availability zones of a PrivateLink VPC endpoint service.
---

# alicloud_privatelink_vpc_endpoint_service_zones

This data source provides the availability zones of a PrivateLink VPC endpoint service, queried by the service ID.

-> **NOTE:** Available since v1.295.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_privatelink_vpc_endpoint_service_zones" "example" {
  service_id = "epsrv-hp3vpxxxxx"
}

output "privatelink_vpc_endpoint_service_zones" {
  value = data.alicloud_privatelink_vpc_endpoint_service_zones.example.zones
}
```

## Argument Reference

The following arguments are supported:

* `service_id` - (Required, String) The ID of the VPC endpoint service, such as `epsrv-xxx`. The availability zones of this service are returned. It must not be empty.
* `output_file` - (Optional, String) The local path where the zones of the VPC endpoint service are saved in JSON format, as an array of objects such as `[{"zone_id": "eu-central-1a"}]`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source. It is the ID of the VPC endpoint service.
* `zones` - (List) The list of availability zones of the VPC endpoint service, such as `["eu-central-1a", "eu-central-1b"]`.
