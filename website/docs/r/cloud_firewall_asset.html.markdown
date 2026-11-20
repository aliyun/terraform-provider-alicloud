---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_asset"
description: |-
  Provides a Alicloud Cloud Firewall Asset resource.
---

# alicloud_cloud_firewall_asset

Provides a Cloud Firewall Asset resource.

Manages the Cloud Firewall protection switch of a public IP asset. Creating the resource calls `PutEnableFwSwitch` and waits until the protection status of the asset becomes `open`; deleting it calls `PutDisableFwSwitch` and waits until the protection status becomes `closed`.

For information about Cloud Firewall Asset and how to use it, see [What is Asset](https://next.api.aliyun.com/document/Cloudfw/2017-12-07/DescribeAssetList).

-> **NOTE:** Available since v2.4.0.

-> **NOTE:** The protection of an asset is an account-wide switch: destroying this resource switches the protection of `internet_address` off. Do not manage the same public IP address with `alicloud_cloud_firewall_asset` and `alicloud_cloud_firewall_fw_switch` at the same time.

-> **NOTE:** Set `member_uid` only to the UID of a Cloud Firewall member account. Explicitly configuring the UID of the account that runs Terraform for a new or replacement resource is rejected during planning and before any create request; leave `member_uid` unset to manage that account's assets. Same-identity import and no-op configuration retain response normalization. If Cloud Firewall returns the running account's UID as asset data, the value is kept only as a computed attribute and is not sent as the member scope on refresh or delete.

-> **NOTE:** A refresh reports the protection status that Cloud Firewall currently has for the asset. If the protection is switched off outside Terraform, the change is not undone by a later apply of the unchanged configuration; use `terraform apply -replace` (or `terraform taint`) to recreate the resource and switch the protection on again.

-> **NOTE:** Equivalent spellings of the same address identify the same asset. The read keeps the address literal of the configuration or of the import ID instead of rewriting it to the canonical form, so an IPv6 address such as `2001:0db8::1` is not replaced when Cloud Firewall reports `2001:db8::1`. Import with the same literal the configuration uses.

-> **NOTE:** The IPv6 example creates a pay-as-you-go IPv6 VPC, VSwitch, minimal ECS instance, IPv6 gateway and 1 Mbit/s of public IPv6 bandwidth in `cn-hangzhou`. Run `terraform destroy` after the test to release the asset protection switch and all of these dependencies.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_eip_address" "default" {
}

resource "alicloud_cloud_firewall_asset" "default" {
  internet_address = alicloud_eip_address.default.ip_address
  ip_version       = "4"
}
```

IPv6 Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "default" {
  availability_zone                 = data.alicloud_zones.default.zones.0.id
  system_disk_category              = "cloud_efficiency"
  cpu_core_count                    = 1
  memory_size                       = 1
  minimum_eni_ipv6_address_quantity = 1
}

data "alicloud_images" "default" {
  name_regex    = "^ubuntu_22_04_x64"
  most_recent   = true
  owners        = "system"
  instance_type = data.alicloud_instance_types.default.instance_types.0.id
}

resource "alicloud_vpc" "default" {
  cidr_block  = "172.16.0.0/12"
  enable_ipv6 = true
}

resource "alicloud_vswitch" "default" {
  vpc_id               = alicloud_vpc.default.id
  cidr_block           = "172.16.0.0/21"
  zone_id              = data.alicloud_zones.default.zones.0.id
  ipv6_cidr_block_mask = "64"
}

resource "alicloud_security_group" "default" {
  vpc_id = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  system_disk_category       = "cloud_efficiency"
  image_id                   = data.alicloud_images.default.images.0.id
  instance_charge_type       = "PostPaid"
  vswitch_id                 = alicloud_vswitch.default.id
  security_groups            = [alicloud_security_group.default.id]
  ipv6_address_count         = 1
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = 1
}

resource "alicloud_vpc_ipv6_gateway" "default" {
  vpc_id = alicloud_vpc.default.id
}

data "alicloud_vpc_ipv6_addresses" "default" {
  associated_instance_id = alicloud_instance.default.id
  status                 = "Available"
}

resource "alicloud_vpc_ipv6_internet_bandwidth" "default" {
  ipv6_address_id      = data.alicloud_vpc_ipv6_addresses.default.addresses.0.id
  ipv6_gateway_id      = alicloud_vpc_ipv6_gateway.default.ipv6_gateway_id
  internet_charge_type = "PayByTraffic"
  bandwidth            = 1
}

resource "alicloud_cloud_firewall_asset" "default" {
  internet_address = data.alicloud_vpc_ipv6_addresses.default.addresses[index(data.alicloud_vpc_ipv6_addresses.default.ids, alicloud_vpc_ipv6_internet_bandwidth.default.ipv6_address_id)].ipv6_address
  ip_version       = "6"
}
```

## Argument Reference

The following arguments are supported:
* `internet_address` - (Required, ForceNew, String) The public IP address of the asset. It is also the resource ID, so changing it forces a new resource.
* `ip_version` - (Optional, Computed, ForceNew, String) The IP version of the asset. Valid values: `4` (IPv4) and `6` (IPv6). When omitted, the resource uses the address family of `internet_address` to select the version. Changing it forces a new resource.
* `member_uid` - (Optional, Computed, ForceNew, Int) The UID of the Cloud Firewall member account that owns the asset, which must be positive. Leave it unset to operate on the assets of the account that runs Terraform; explicitly configuring that account's UID for a new or replacement resource is rejected. Same-identity import and no-op configuration retain response normalization. Changing it forces a new resource.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:
* `id` - (String) The ID of the resource supplied above. It equals `internet_address`.
* `ali_uid` - (Int) The UID of the main account associated with the asset. For a Cloud Firewall member-account asset, this is the main account of the member account identified by `member_uid`, not the member account itself.
* `bind_instance_id` - (String) The ID of the cloud instance bound to the asset.
* `bind_instance_name` - (String) The name of the cloud instance bound to the asset.
* `intranet_address` - (String) The private IP address of the asset.
* `name` - (String) The name of the asset.
* `note` - (String) The reason reported when the asset cannot be protected. Valid values: `REGION_NOT_SUPPORT` and `NETWORK_NOT_SUPPORT`.
* `protect_status` - (String) The Cloud Firewall protection status of the asset. Valid values: `open`, `opening`, `closed`, `closing`.
* `region_id` - (String) The region ID of the asset.
* `region_status` - (String) Whether the region of the asset supports enabling Cloud Firewall protection. Valid values: `enable` and `disable`.
* `resource_instance_id` - (String) The ID of the cloud resource that the asset represents.
* `resource_type` - (String) The type of the asset, for example `EIP`, `EcsPublicIP` or `NatPublicIP`.
* `sg_status` - (String) The security group status of the asset. Valid values: `pass`, `block` and `unsupport`.
* `sg_status_time` - (Int) The Unix timestamp in seconds of the security group status.
* `sync_status` - (String) Whether the asset supports traffic redirection by Cloud Firewall. Valid values: `enable` and `disable`.
* `type` - (String) The type of the asset reported by Cloud Firewall, for example `eip`. The API marks this field as deprecated; `resource_type` carries the current classification.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `10m` or `1h`:
* `create` - (Defaults to `5m`.) Used when create the Asset.
* `delete` - (Defaults to `5m`.) Used when delete the Asset.

## Import

Cloud Firewall Asset can be imported using the ID, e.g.

```shell
$ terraform import alicloud_cloud_firewall_asset.example 192.0.2.1
```

The import ID is the public IP address of an asset of the account that runs Terraform. Assets of a Cloud Firewall member account cannot be imported: the member scope is not part of the import ID, and the read is sent with the scope of the account itself.
