---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpn_customer_gateways"
sidebar_current: "docs-alicloud-datasource-vpn-customer-gateways"
description: |-
    Provides a list of VPN customer gateways which owned by an Alicloud account.
---

# alicloud_vpn_customer_gateways

The VPN customers gateways data source lists a number of VPN customer gateways resource information owned by an Alicloud account.

-> **NOTE:** Available since v1.18.0+.

## Example Usage

```terraform
data "alicloud_vpn_customer_gateways" "foo" {
  name_regex  = "testAcc*"
  ids         = ["fake-id1", "fake-id2"]
  output_file = "/tmp/cgws"
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) ID of the VPN customer gateways.
* `name_regex` - (Optional, String) A regex string of VPN customer gateways name.
* `output_file` - (Optional, String) Save the result to the file.

## Attributes Reference

The following attributes are exported:

* `ids` (List) IDs of VPN customer gateway.
* `names` (List) names of VPN customer gateway.
* `gateways` - A list of VPN customer gateways.

---

### `gateways`

The gateways supports the following attributes:

* `id` - (String) ID of the VPN customer gateway .
* `name` - (String) The name of the VPN customer gateway.
* `description` - (String) The description of the VPN customer gateway.
* `ip_address` - (String) The ip address of the VPN customer gateway.
* `create_time` - (String) The creation time of the VPN customer gateway.
* `asn` - (Int) The autonomous system number of the local data center gateway device of the VPN customer gateway.
* `resource_group_id` - (Computed, String, Available since v2.5.0) The ID of the resource group to which the VPN customer gateway belongs.
