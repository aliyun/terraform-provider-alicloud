---
subcategory: "NAT Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_nat_ip"
description: |-
  Provides a Alicloud Nat Gateway Nat Ip resource.
---

# alicloud_vpc_nat_ip

Provides a Nat Gateway Nat Ip resource.

NAT IP address instance.

For information about Nat Gateway Nat Ip and how to use it, see [What is Nat Ip](https://www.alibabacloud.com/help/en/nat-gateway/developer-reference/api-vpc-2016-04-28-createnatip-natgws).

-> **NOTE:** Available since v1.136.0.

-> **NOTE:** `ipv4_prefix` and `ipv4_prefix_count` require a reserved CIDR block on the vSwitch, which can be created with `alicloud_vpc_vswitch_cidr_reservation`. Destroying a resource created with a prefix releases the whole `/28` prefix block (16 NAT IP addresses).

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpc_nat_ip&exampleId=4ada155c-b87d-bb11-dc6b-9edd006ac02a6b01dd02&activeTab=example&spm=docs.r.vpc_nat_ip.0.4ada155cb8&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
data "alicloud_zones" "example" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "example" {
  vpc_id       = alicloud_vpc.example.id
  cidr_block   = "172.16.0.0/21"
  zone_id      = data.alicloud_zones.example.zones.0.id
  vswitch_name = "terraform-example"
}

resource "alicloud_nat_gateway" "example" {
  vpc_id               = alicloud_vpc.example.id
  internet_charge_type = "PayByLcu"
  nat_gateway_name     = "terraform-example"
  description          = "terraform-example"
  nat_type             = "Enhanced"
  vswitch_id           = alicloud_vswitch.example.id
  network_type         = "intranet"
}

resource "alicloud_vpc_nat_ip_cidr" "example" {
  nat_ip_cidr             = "192.168.0.0/16"
  nat_gateway_id          = alicloud_nat_gateway.example.id
  nat_ip_cidr_description = "terraform-example"
  nat_ip_cidr_name        = "terraform-example"
}

resource "alicloud_vpc_nat_ip" "example" {
  nat_ip             = "192.168.0.37"
  nat_gateway_id     = alicloud_nat_gateway.example.id
  nat_ip_description = "example_value"
  nat_ip_name        = "example_value"
  nat_ip_cidr        = alicloud_vpc_nat_ip_cidr.example.nat_ip_cidr
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpc_nat_ip&spm=docs.r.vpc_nat_ip.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `dry_run` - (Optional, Bool) Specifies whether to only precheck the request. Defaults to `false`. Valid values:
  - `true`: Sends a dry-run request without creating the NAT IP address. The check includes verifying the validity of the AccessKey, RAM user permissions, and whether all required parameters are provided. If the check fails, an error is returned. If the check passes, the error code `DryRunOperation` is returned.
  - `false`: Sends a normal request. If the check passes, a 2xx HTTP status code is returned and the NAT IP address is created.

  -> **NOTE:** This parameter is only evaluated during resource creation, update and deletion. Modifying it in isolation will not trigger any action.

* `nat_gateway_id` - (Required, ForceNew, String) The ID of the Virtual Private Cloud (VPC) NAT gateway for which you want to create the NAT IP address.
* `nat_ip` - (Optional, ForceNew, Computed, String) The NAT IP address to be created.
* `nat_ip_cidr` - (Required, ForceNew, String) The CIDR block to which the NAT IP address belongs.
* `ipv4_prefix` - (Optional, Computed, ForceNew, String, Available since v2.5.0) The IP prefix CIDR block to be created. The CIDR block must be located in the reserved CIDR block of the vSwitch to which the NAT gateway belongs, and the reserved CIDR block cannot be occupied. The CIDR block must also be contained in `nat_ip_cidr`. The prefix mask must be `/28`. When `ipv4_prefix_count` is specified, the prefix is automatically allocated and returned by the API. This parameter is used during resource creation and, when present, is also sent during deletion as the prefix release selector. It cannot be modified.
* `ipv4_prefix_count` - (Optional, ForceNew, Int, Available since v2.5.0) The number of IP prefixes to be automatically allocated. The IP prefixes are randomly allocated from the unallocated reserved CIDR blocks of the vSwitch to which the NAT gateway belongs. Valid values: `1`. Although the API accepts `1` to `10`, each `alicloud_vpc_nat_ip` resource owns one prefix and one NAT IP identity; values greater than `1` would leave additional NAT IP addresses unmanaged, so they are rejected during plan. Use one `alicloud_vpc_nat_ip` per prefix when more than one prefix is required. This parameter is only used during resource creation and is not returned by the API.
* `nat_ip_description` - (Optional, String) The description of the NAT IP address. The description must be `2` to `256` characters in length and start with a letter. The description cannot start with `http://` or `https://`.
* `nat_ip_name` - (Optional, String) The name of the NAT IP address. The name must be `2` to `128` characters in length, and can contain letters, digits, periods (.), underscores (_), and hyphens (-). It must start with a letter. The name must start with a letter and cannot start with `http://` or `https://`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<nat_gateway_id>:<nat_ip_id>`.
* `nat_ip_id` - (String) Ihe ID of the Nat Ip.
* `status` - (String) The status of the NAT IP address.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Nat Ip.
* `delete` - (Defaults to 5 mins) Used when delete the Nat Ip.
* `update` - (Defaults to 5 mins) Used when update the Nat Ip.

## Import

Nat Gateway Nat Ip can be imported using the id, which consists of nat_gateway_id and nat_ip_id, e.g.

```shell
$ terraform import alicloud_vpc_nat_ip.example <nat_gateway_id>:<nat_ip_id>
```
