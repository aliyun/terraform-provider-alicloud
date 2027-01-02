---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_nat_firewall"
description: |-
  Provides a Alicloud Cloud Firewall Nat Firewall resource.
---

# alicloud_cloud_firewall_nat_firewall

Provides a Cloud Firewall Nat Firewall resource.

For information about Cloud Firewall Nat Firewall and how to use it, see [What is Nat Firewall](https://www.alibabacloud.com/help/zh/cloud-firewall/developer-reference/api-cloudfw-2017-12-07-createsecurityproxy).

-> **NOTE:** Available since v1.224.0.

-> **NOTE:** Create the NAT gateway's EIP association and SNAT entry before the NAT firewall. Cloud Firewall needs 1-2 minutes to sync a new NAT gateway's EIP and SNAT entries: create retries only the exact codes `-360838` and `ErrorNatEipNotBind`, at most 20 retries within `timeouts.create`, while the new entries are not visible yet, and does not retry `ErrorProxySnatIpEmpty` or the legacy undocumented codes. The example below references the EIP association and the SNAT entry from the firewall so that Terraform creates both before the firewall.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_firewall_nat_firewall&exampleId=19d83e5d-c8c8-684a-59b0-b0b5f4d5458dab48e0cc&activeTab=example&spm=docs.r.cloud_firewall_nat_firewall.0.19d83e5dc8&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shenzhen"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultikZ0gD" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "defaultp4O7qi" {
  vpc_id       = alicloud_vpc.defaultikZ0gD.id
  cidr_block   = "172.16.6.0/24"
  vswitch_name = var.name
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_nat_gateway" "default2iRZpC" {
  eip_bind_mode    = "MULTI_BINDED"
  vpc_id           = alicloud_vpc.defaultikZ0gD.id
  nat_gateway_name = var.name
  payment_type     = "PayAsYouGo"
  vswitch_id       = alicloud_vswitch.defaultp4O7qi.id
  nat_type         = "Enhanced"
  network_type     = "internet"
}

resource "alicloud_eip_address" "defaultyiRwgs" {
  address_name = var.name
}

resource "alicloud_eip_association" "defaults2MTuO" {
  instance_id   = alicloud_nat_gateway.default2iRZpC.id
  allocation_id = alicloud_eip_address.defaultyiRwgs.id
  mode          = "NAT"
  instance_type = "Nat"
}

resource "alicloud_snat_entry" "defaultAKE43g" {
  snat_ip       = alicloud_eip_address.defaultyiRwgs.ip_address
  snat_table_id = alicloud_nat_gateway.default2iRZpC.snat_table_ids
  source_cidr   = "172.16.5.0/24"
}

resource "alicloud_cloud_firewall_nat_firewall" "default" {
  nat_gateway_id = alicloud_eip_association.defaults2MTuO.instance_id
  nat_route_entry_list {
    nexthop_type     = "NatGateway"
    route_table_id   = alicloud_vpc.defaultikZ0gD.route_table_id
    nexthop_id       = alicloud_nat_gateway.default2iRZpC.id
    destination_cidr = "0.0.0.0/0"
  }

  firewall_switch = "close"
  vswitch_auto    = "true"
  status          = "closed"
  region_no       = "cn-shenzhen"
  lang            = "zh"
  proxy_name      = "CFW-example"
  vswitch_id      = alicloud_vswitch.defaultp4O7qi.id
  strict_mode     = "0"
  vpc_id          = alicloud_vpc.defaultikZ0gD.id
  vswitch_cidr    = alicloud_snat_entry.defaultAKE43g.source_cidr
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_firewall_nat_firewall&spm=docs.r.cloud_firewall_nat_firewall.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `firewall_switch` - (Optional, String) Safety protection switch. Valid values: `open`: open, `close`: close.
* `firewall_service_mode` - (Optional, Computed, ForceNew, String, Available since v2.9.0) The deployment mode of the NAT firewall service. Valid values: `PrimaryStandby`, `MultiPrimary`. Changing the configured value replaces the firewall because the API does not modify the deployment mode in place. Omit the argument to let the service choose the mode when the firewall is created or replaced; while the argument stays omitted on an existing firewall that is not replaced, the recorded value is kept. Removing the argument from the configuration keeps the recorded value.
* `firewall_service_zones` - (Optional, Computed, ForceNew, List, Available since v2.9.0) The zones used by the NAT firewall service, as returned by the service. Configuring a single zone keeps the recorded list while its first zone matches the configured zone; the service owns any additional recorded zone. Changing the first zone, reordering a recorded list, or configuring a list whose first zone differs from the recorded list replaces the firewall because the API does not modify service zone placement in place. Omitting the argument or setting an empty list keeps the recorded zones; when the firewall is created or replaced with the service zone arguments omitted or empty, the service selects the mode and zones. `DescribeNatFirewallList` returns the effective mode and zones for an existing firewall.
* `fw_vswitch_zone_id` - (Optional, Computed, String, Available since v2.9.0) The zone ID of the NAT firewall vSwitch. The value is sent only when the resource is created; the API does not return it on read. Removing the argument from the configuration keeps the recorded value.

  ~> **NOTE:** Because the API cannot return this argument, import records an internal marker in state. If the configuration sets `fw_vswitch_zone_id` at import time, the first plan adopts the configured value without replacing the imported firewall. If the argument stays unset, the first plan shows a one-time in-place update that clears the marker, and applying it only reads the resource without sending a create, update, or delete request to the API. Adding `fw_vswitch_zone_id` in a later plan proposes replacement. For a Terraform-managed resource, adding this argument to a null or empty state or changing its value also proposes replacement, because only Create can send it. On a Terraform-managed resource that does not hold the import marker, a configured value that is unknown during planning is planned as a replacement and the resolved value is recorded after create; if the value is still unknown when the firewall is created, the resource records an internal pending marker and a later configured value proposes replacement so that the value can be sent.
* `lang` - (Optional, String) Lang.
* `nat_gateway_id` - (Required, ForceNew, String) NAT gateway ID.
* `nat_route_entry_list` - (Required, ForceNew, List) The list of routes to be switched by the NAT gateway. See [`nat_route_entry_list`](#nat_route_entry_list) below.
* `proxy_name` - (Required, ForceNew, String) NAT firewall name.
* `region_no` - (Required, ForceNew, String) Region.
* `status` - (Optional, Computed, String) The status of the resource. Valid values: `normal`, `opening`, `closed`, `open`, `close`, `configuring`, `closing`.
* `strict_mode` - (Optional, ForceNew, Int) Whether strict mode is enabled 1-Enable strict mode 0-Disable strict mode.
* `vswitch_id` - (Optional, String) The switch ID. Required for switch manual mode.
* `vpc_id` - (Required, ForceNew, String) The ID of the VPC instance.
* `vswitch_auto` - (Optional, String) Whether to use switch automatic mode. Valid values: `true`: Use automatic mode, `false`: Use manual mode.
* `vswitch_cidr` - (Optional, String) The network segment of the virtual switch. Required for Switch automatic mode.

---

### `nat_route_entry_list`

The nat_route_entry_list supports the following:

* `destination_cidr` - (Required, ForceNew, String) The destination network segment of the default route.
* `nexthop_id` - (Required, ForceNew, String) The next hop address of the original NAT gateway.
* `nexthop_type` - (Required, ForceNew, String) The network type of the next hop. Valid values: `NatGateway`: NAT Gateway.
* `route_table_id` - (Required, ForceNew, String) The route table where the default route of the NAT gateway is located.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Nat Firewall.
* `delete` - (Defaults to 5 mins) Used when delete the Nat Firewall.
* `update` - (Defaults to 5 mins) Used when update the Nat Firewall.

## Import

Cloud Firewall Nat Firewall can be imported using the id, e.g.

```shell
$ terraform import alicloud_cloud_firewall_nat_firewall.example <id>
```
