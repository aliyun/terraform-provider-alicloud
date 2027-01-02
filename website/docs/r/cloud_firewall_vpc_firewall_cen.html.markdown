---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_vpc_firewall_cen"
description: |-
  Provides a Alicloud Cloud Firewall Vpc Firewall Cen resource.
---

# alicloud_cloud_firewall_vpc_firewall_cen

Provides a Cloud Firewall Vpc Firewall Cen resource.

For information about Cloud Firewall Vpc Firewall Cen and how to use it, see [What is Vpc Firewall Cen](https://www.alibabacloud.com/help/en/cloud-firewall/latest/createvpcfirewallcenconfigure).

-> **NOTE:** Available since v1.194.0.

-> **NOTE:** The service documents `firewall_vpc_zone_id`, `firewall_vpc_standby_zone_id`, `firewall_vpc_cidr_block` and `firewall_vswitch_cidr_block` as taking effect only when the first VPC firewall is created in the local region of the CEN. `vswitch_id` instead identifies the interface vSwitch in each protected VPC and is read from that firewall's own ENI; it is not the shared firewall VPC's vSwitch. For later firewalls, the service may return the existing shared values for the four documented arguments and `firewall_vswitch_zone_id`, so Read preserves the configured values of those five arguments during normal refresh. All six arguments are `ForceNew`: changing any of them destroys the firewall and creates a new one, which interrupts the protected traffic during the rebuild. Importing a later firewall can therefore plan a replacement when the five firewall VPC arguments are configured, while `vswitch_id` is compared with the vSwitch reported for that firewall's own ENI. The provider does not infer primary or standby zones from `FirewallServiceZones`, whose list order has no published contract. The manually selected acceptance scenarios use same-region CEN attachments; cross-region behavior is outside the required acceptance scope.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_firewall_vpc_firewall_cen&exampleId=d0c1e272-f582-436c-ab92-39ed385cc0f2ae94a454&activeTab=example&spm=docs.r.cloud_firewall_vpc_firewall_cen.0.d0c1e272f5&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_account" "current" {
}

data "alicloud_regions" "current" {
  current = true
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = "tf-example-vpc-firewall-cen"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.10.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = "tf-example-vpc-firewall-cen"
}

resource "alicloud_vpc" "second" {
  vpc_name   = "tf-example-vpc-firewall-cen-second"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_cen_instance" "default" {
  cen_instance_name = "tf-example-vpc-firewall-cen"
  description       = "tf-example-vpc-firewall-cen"
}

resource "alicloud_cen_instance_attachment" "default" {
  instance_id              = alicloud_cen_instance.default.id
  child_instance_id        = alicloud_vpc.default.id
  child_instance_type      = "VPC"
  child_instance_region_id = data.alicloud_regions.current.ids[0]
  child_instance_owner_id  = data.alicloud_account.current.id
}

resource "alicloud_cen_instance_attachment" "second" {
  instance_id              = alicloud_cen_instance.default.id
  child_instance_id        = alicloud_vpc.second.id
  child_instance_type      = "VPC"
  child_instance_region_id = data.alicloud_regions.current.ids[0]
  child_instance_owner_id  = data.alicloud_account.current.id
}

resource "alicloud_cloud_firewall_vpc_firewall_cen" "default" {
  cen_id = alicloud_cen_instance_attachment.second.instance_id
  local_vpc {
    network_instance_id = alicloud_cen_instance_attachment.default.child_instance_id
  }
  status            = "open"
  member_uid        = data.alicloud_account.current.id
  vpc_region        = data.alicloud_regions.current.ids[0]
  vpc_firewall_name = "tf-example-vpc-firewall-cen"
  vswitch_id        = alicloud_vswitch.default.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_firewall_vpc_firewall_cen&spm=docs.r.cloud_firewall_vpc_firewall_cen.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `vpc_firewall_name` - (Required, String) The name of the VPC firewall instance.
* `cen_id` - (Required, ForceNew, String) The ID of the CEN instance.
* `vpc_region` - (Required, ForceNew, String) The ID of the region to which the VPC is created.
* `status` - (Required, String) The switch status of the VPC firewall. Supported values:
  - `open`: Enables the VPC firewall.
  - `close`: Disables the VPC firewall.
* `member_uid` - (Optional, ForceNew, String) The UID of the member account (other Alibaba Cloud account) of the current Alibaba cloud account.
* `lang` - (Optional, ForceNew, String) The language type of the requested and received messages. Valid values:
  - `zh`: Chinese.
  - `en`: English.
* `local_vpc` - (Required, ForceNew, List) The details of the VPC. See [`local_vpc`](#local_vpc) below.
* `vswitch_id` - (Optional, Computed, ForceNew, String, Available since v1.295.0) The ID of the vSwitch to which the Cloud Firewall interface belongs. The firewall places its interface on this vSwitch. Read refreshes the argument from the interface vSwitch reported by the service, so remote changes are detected and import compares the authoritative per-firewall value.
* `firewall_vpc_zone_id` - (Optional, Computed, ForceNew, String, Available since v1.295.0) The primary zone ID of the firewall. If you are sensitive to business latency, you can specify the same zone as the vSwitch of the business VPC. If you do not set it, the service allocates a zone automatically. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.
* `firewall_vpc_standby_zone_id` - (Optional, Computed, ForceNew, String, Available since v1.295.0) The standby zone ID of the firewall. The firewall switches to the standby zone only when the primary zone is unavailable. If you do not set it, the service allocates a standby zone automatically. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.
* `firewall_vpc_cidr_block` - (Optional, Computed, ForceNew, String, Available since v1.295.0) The CIDR block of the VPC used by the firewall. The subnet mask must not be greater than 28 bits. Defaults to `10.0.0.0/8`. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.
* `firewall_vswitch_cidr_block` - (Optional, Computed, ForceNew, String, Available since v1.295.0) The CIDR block of the vSwitch used by the firewall. The subnet mask must not be greater than 29 bits and the CIDR block must be a subnet of `firewall_vpc_cidr_block`. Defaults to `10.219.219.216/29`. Only takes effect when a VPC firewall is created for the first time in the local region of the CEN.
* `firewall_vswitch_zone_id` - (Optional, Computed, ForceNew, String, Available since v1.295.0) The zone ID of the vSwitch used by the firewall.

---

### `local_vpc`

The local_vpc supports the following:

* `network_instance_id` - (Required, ForceNew, String) The ID of the VPC instance that created the VPC firewall.

## Attributes Reference

The following attributes are exported:

* `id` - The `key` of the resource supplied above.
* `connect_type` - (String) Intercommunication type, value: expressconnect: Express Channel cen: Cloud Enterprise Network
* `local_vpc` - The details of the VPC.
* `vpc_firewall_id` - (String) VPC firewall ID

---

### `local_vpc`

The local_vpc supports the following attributes:

* `attachment_id` - (String) The connection ID of the network instance.
* `attachment_name` - (String) The connection name of the network instance.
* `defend_cidr_list` - (List) The list of network segments protected by the VPC firewall.
* `eni_list` - List of elastic network cards.
* `manual_vswitch_id` - (String) The ID of the vSwitch specified when the routing mode is manual mode.
* `network_instance_name` - (String) The name of the network instance.
* `network_instance_type` - (String) The type of the network instance. Valid values: `VPC`.
* `owner_id` - (String) The UID of the Alibaba Cloud account to which the VPC belongs.
* `region_no` - (String) The region ID of the VPC.
* `route_mode` - (String) Routing mode,. Value:-auto: indicates automatic mode.-manual: indicates manual mode.
* `support_manual_mode` - (String) Whether routing mode supports manual mode. Value:-**1**: Supported.-**0**: Not supported.
* `transit_router_id` - (String) The ID of the CEN-TR instance.
* `transit_router_type` - (String) The version of the cloud enterprise network forwarding router (CEN-TR). Value:-**Basic**: Basic Edition.-**Enterprise**: Enterprise Edition.
* `vpc_cidr_table_list` - The VPC network segment list.
* `vpc_id` - (String) The ID of the VPC instance.
* `vpc_name` - (String) The instance name of the VPC.

---

### `local_vpc-eni_list`

The eni_list supports the following attributes:

* `eni_id` - (String) The ID of the instance of the ENI in the VPC.
* `eni_private_ip_address` - (String) The private IP address of the ENI in the VPC.

---

### `local_vpc-vpc_cidr_table_list`

The vpc_cidr_table_list supports the following attributes:

* `route_entry_list` - The list of route entries in the VPC.
* `route_table_id` - (String) The ID of the route table of the VPC.

---

### `local_vpc-vpc_cidr_table_list-route_entry_list`

The route_entry_list supports the following attributes:

* `destination_cidr` - (String) The target network segment of the VPC.
* `next_hop_instance_id` - (String) The ID of the next hop instance in the VPC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 31 mins) Used when create the Vpc Firewall Cen.
* `update` - (Defaults to 31 mins) Used when update the Vpc Firewall Cen.
* `delete` - (Defaults to 31 mins) Used when delete the Vpc Firewall Cen.

## Import

Cloud Firewall Vpc Firewall Cen can be imported using the id, e.g.

```shell
$terraform import alicloud_cloud_firewall_vpc_firewall_cen.example <id>
```
