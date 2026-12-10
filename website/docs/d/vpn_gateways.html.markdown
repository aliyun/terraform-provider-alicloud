---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpn_gateways"
sidebar_current: "docs-alicloud-datasource-vpn-gateways"
description: |-
    Provides a list of VPNs which owned by an Alicloud account.
---

# alicloud_vpn_gateways

The VPNs data source lists a number of VPNs resource information owned by an Alicloud account.

-> **NOTE:** Available since v1.18.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "me-east-1"
}

variable "spec" {
  default = "20"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = "me-east-1a"
}

resource "alicloud_vswitch" "vswitch" {
  count        = length(data.alicloud_vswitches.default.ids) > 0 ? 0 : 1
  vpc_id       = data.alicloud_vpcs.default.ids.0
  cidr_block   = cidrsubnet(data.alicloud_vpcs.default.vpcs[0].cidr_block, 8, 8)
  zone_id      = "me-east-1a"
  vswitch_name = var.name
}

locals {
  vswitch_id = length(data.alicloud_vswitches.default.ids) > 0 ? data.alicloud_vswitches.default.ids[0] : concat(alicloud_vswitch.vswitch.*.id, [""])[0]
}

resource "alicloud_vpn_gateway" "default" {
  vpn_type         = "Normal"
  vpn_gateway_name = var.name

  vswitch_id   = local.vswitch_id
  auto_pay     = true
  vpc_id       = data.alicloud_vpcs.default.ids.0
  network_type = "public"
  payment_type = "Subscription"
  enable_ipsec = true
  bandwidth    = var.spec
}

data "alicloud_vpn_gateways" "vpn_gateways" {
  ids                      = [alicloud_vpn_gateway.default.id]
  include_reservation_data = true
  output_file              = "/tmp/vpns"
}
```

## Argument Reference

The following arguments are supported:

* `vpc_id` - (Optional, String) Use the VPC ID as the search key.
* `ids` - (Optional, Computed, List) IDs of the VPN.
* `status` - (Optional, String) Limit search to specific status - valid value is "Init", "Provisioning", "Active", "Updating", "Deleting". Valid values: `Init`, `Provisioning`, `Active`, `Updating`, `Deleting`.
* `business_status` - (Optional, String) Limit search to specific business status - valid value is "Normal", "FinancialLocked". Valid values: `Normal`, `FinancialLocked`.
* `name_regex` - (Optional, String) A regex string of VPN name.
* `output_file` - (Optional, String) Save the result to the file.
* `enable_ipsec` - (Deprecated, Optional, Bool, Available 1.161.0+, has been deprecated from provider version 1.193.0, it will be removed in the future version.) Indicates whether the IPsec-VPN feature is enabled.
* `ssl_vpn` - (Optional, String, Available since v1.243.0) Indicates whether the SSL-VPN feature is enabled. Valid value is `enable`, `disable`. Valid values: `enable`, `disable`.
* `gateway_type` - (Optional, String, Available since v1.285.0) Limit search to specific gateway type. Valid values: `Traditional`, `Enhanced.SiteToSite`.
* `include_reservation_data` - (Optional, Bool, Available 1.193.0+) Include ineffective ordering data.

## Attributes Reference

The following attributes are exported:

* `ids` - (List) IDs of the VPN.
* `names` - (List) names of the VPN.
* `gateways` - A list of VPN gateways.

---

### `gateways`

The gateways supports the following attributes:

* `id` - (String) ID of the VPN.
* `vpc_id` - (String) ID of the VPC that the VPN belongs.
* `internet_ip` - (String) The internet ip of the VPN.
* `create_time` - (String) The creation time of the VPN gateway.
* `end_time` - (String) The expiration time of the VPN gateway.
* `specification` - (String) The Specification of the VPN
* `name` - (String) The name of the VPN.
* `description` - (String) The description of the VPN
* `status` - (String) The status of the VPN
* `business_status` - (String) The business status of the VPN gateway.
* `instance_charge_type` - (String) The charge type of the VPN gateway.
* `enable_ipsec` - (String) Whether the ipsec function is enabled.
* `enable_ssl` - (String) Whether the ssl function is enabled. It has been deprecated from provider version 1.243.0, and using `ssl_vpn` instead.
* `ssl_vpn` - (String) Whether the ssl function is enabled.
* `ssl_connections` - (Int) Total count of ssl vpn connections.
* `network_type` - (String) The network type of the VPN gateway.
* `auto_propagate` - (String) Whether to automatically propagate BGP routes to the VPC. Valid values: `true`, `false`.
* `disaster_recovery_vswitch_id` - (String) - The ID of the backup vSwitch to which the VPN gateway is attached.
* `disaster_recovery_internet_ip` - (String) The backup public IP address of the VPN gateway. The second IP address assigned by the system to create an IPsec-VPN connection. This parameter is returned only when the VPN gateway supports the dual-tunnel mode.
* `vpn_type` - (String) - The VPN gateway type. Value:  Normal (default): Normal type. NationalStandard: National Secret type.
* `tags` - (Map) The Tag of.
* `ssl_vpn_internet_ip` - (String) The IP address of the SSL-VPN connection. This parameter is returned only when the VPN gateway is a public VPN gateway and supports only the single-tunnel mode. In addition, the VPN gateway must have the SSL-VPN feature enabled.
* `vswitch_id` - (String) - The ID of the vSwitch to which the VPN gateway is attached.
* `resource_group_id` - (String) The ID of the resource group.
