---
subcategory: "Private Link"
layout: "alicloud"
page_title: "Alicloud: alicloud_privatelink_vpc_endpoint_zones"
sidebar_current: "docs-alicloud-datasource-privatelink-vpc-endpoint-zones"
description: |-
  Provides a list of Privatelink Vpc Endpoint Zones to the user.
---

# alicloud_privatelink_vpc_endpoint_zones

This data source provides the Privatelink Vpc Endpoint Zones of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.111.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_privatelink_vpc_endpoint_zones" "example" {
  endpoint_id = "ep-gw8boxxxxx"
}

output "first_privatelink_vpc_endpoint_zone_id" {
  value = data.alicloud_privatelink_vpc_endpoint_zones.example.zones.0.id
}
```

## Argument Reference

The following arguments are supported:

* `endpoint_id` - (Required, String) The ID of the Vpc Endpoint.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The Status of Vpc Endpoint Zone. Valid Values: `Connected`, `Connecting`, `Creating`, `Deleted`, `Deleting`, `Disconnected`, `Disconnecting` and `Wait`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpc Endpoint Zone IDs.
* `zones` - A list of Privatelink Vpc Endpoint Zones.

---

### `zones`

The zones supports the following attributes:

* `eni_id` - (String) Terminal node network card.
* `eni_ip` - (String) IP address of the terminal node network card.
* `id` - (String) The ID of the Vpc Endpoint Zone.
* `status` - (String) The Status of Vpc Endpoint Zone..
* `vswitch_id` - (String) The vSwitch id.
* `zone_domain` - (String) The Zone Domain.
* `zone_id` - (String) The Zone Id.
