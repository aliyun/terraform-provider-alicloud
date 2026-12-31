---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_vswitch_cidr_reservation"
description: |-
  Provides a Alicloud Vpc Vswitch Cidr Reservation resource.
---

# alicloud_vpc_vswitch_cidr_reservation

Provides a Vpc Vswitch Cidr Reservation resource. The reserved network segment of the vswitch. This resource type can be used in `ap-southeast-2` and `cn-hangzhou` regions.

For information about Vpc Vswitch Cidr Reservation and how to use it, see [What is Vswitch Cidr Reservation](https://www.alibabacloud.com/help/en/virtual-private-cloud/latest/610154).

-> **NOTE:** Available since v1.205.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpc_vswitch_cidr_reservation&exampleId=8711b02a-db71-e3f4-a48c-8bff13d881fb796a0d85&activeTab=example&spm=docs.r.vpc_vswitch_cidr_reservation.0.8711b02adb&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}
provider "alicloud" {
  region = "cn-hangzhou"
}
data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "defaultVpc" {
  vpc_name   = var.name
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_vswitch" "defaultVSwitch" {
  vpc_id       = alicloud_vpc.defaultVpc.id
  cidr_block   = "10.0.0.0/20"
  vswitch_name = "${var.name}1"
  zone_id      = data.alicloud_zones.default.zones.0.id
}


resource "alicloud_vpc_vswitch_cidr_reservation" "default" {
  ip_version                    = "IPv4"
  vswitch_id                    = alicloud_vswitch.defaultVSwitch.id
  cidr_reservation_description  = var.name
  cidr_reservation_cidr         = "10.0.10.0/24"
  vswitch_cidr_reservation_name = var.name
  cidr_reservation_type         = "Prefix"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpc_vswitch_cidr_reservation&spm=docs.r.vpc_vswitch_cidr_reservation.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `cidr_reservation_cidr` - (Optional, ForceNew, Computed, String) Reserved network segment CIdrBlock. Exactly one of `cidr_reservation_cidr`, `cidr_reservation_mask` and `ip_prefix_number` must be specified.
* `cidr_reservation_description` - (Optional, String) The description of the reserved CIDR block.
* `cidr_reservation_mask` - (Optional, ForceNew, String) Reserved segment mask.
* `cidr_reservation_type` - (Optional, ForceNew, Computed, String) Reserved CIDR Block Type. Defaults to `Prefix`. Valid values: `Prefix`.
* `ip_prefix_number` - (Optional, ForceNew, Int, Available since v2.9.0) The number of IpPrefixes to reserve. Only `1` is supported: `CreateVSwitchCidrReservation` creates multiple reservations and returns multiple reservation IDs when `IpPrefixNumber` is larger than `1`, which a single resource cannot manage, so larger values are rejected at validate/plan time; declare multiple `alicloud_vpc_vswitch_cidr_reservation` resources when more than one reserved prefix is needed. Exactly one of `ip_prefix_number`, `cidr_reservation_cidr` and `cidr_reservation_mask` must be specified. This parameter is only supported when `cidr_reservation_type` is `Prefix`. This parameter takes effect only when the resource is created. Changing this parameter forces a new resource to be created. This parameter is not returned by the API, so it is empty after import; setting it on an imported reservation forces replacement. To keep an imported reservation, leave `ip_prefix_number` unset and configure `cidr_reservation_cidr` with the imported value.
* `ip_version` - (Optional, ForceNew, Computed, String) Reserved ip version of network segment, valid values: `IPv4`, `IPv6`, default IPv4.
* `vswitch_cidr_reservation_name` - (Optional, String) The name of the resource.
* `vswitch_id` - (Required, ForceNew, String) The Id of the switch instance.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<vswitch_id>:<vswitch_cidr_reservation_id>`.
* `create_time` - (String) The creation time of the resource.
* `status` - (String) The status of the resource.
* `vswitch_cidr_reservation_id` - (String) The resource attribute field of the resource ID.
* `vpc_id` - (String) The id of the vpc instance to which the reserved CIDR block belongs.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Vswitch Cidr Reservation.
* `delete` - (Defaults to 5 mins) Used when delete the Vswitch Cidr Reservation.
* `update` - (Defaults to 5 mins) Used when update the Vswitch Cidr Reservation.

## Import

Vpc Vswitch Cidr Reservation can be imported using the id, which consists of vswitch_id and vswitch_cidr_reservation_id, e.g.

```shell
$ terraform import alicloud_vpc_vswitch_cidr_reservation.example <vswitch_id>:<vswitch_cidr_reservation_id>
```
