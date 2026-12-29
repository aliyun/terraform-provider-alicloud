---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_instance_public_ip_to_eip"
description: |-
  Provides an Alicloud ECS Instance Public Ip To Eip resource.
---

# alicloud_ecs_instance_public_ip_to_eip

Provides an ECS Instance Public Ip To Eip resource.

For information about ECS Instance Public Ip To Eip and how to use it, see [What is Instance Public Ip To Eip](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/ConvertNatPublicIpToEip).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Applying this resource converts the classic public IP address of the instance to an EIP address: the IP address stays the same, only the address type changes. The conversion is **one-way and one-time**: no API converts the EIP address back to a classic public IP address, and the apply does not call the API again once the instance has an EIP address. `ConvertNatPublicIpToEip` converts one instance at a time: to convert multiple instances, declare one resource per instance with `for_each`, for example `for_each = toset(alicloud_instance.example[*].id)` together with `instance_id = each.value`.

-> **NOTE:** `terraform destroy` removes only the state record of this resource. **The converted EIP address is NOT released**: the instance keeps the EIP address, which continues to be billed as an EIP. Releasing an instance does not release its EIP address either; the EIP address is only unbound. To release the EIP address, take it over with `alicloud_eip_address` first, as described in [Handing the converted EIP over to `alicloud_eip_address`](#handing-the-converted-eip-over-to-alicloud_eip_address) below; the takeover requires the EIP address to still exist, so check the state of the address in the EIP console first when a refresh records an empty `allocation_id`.

-> **NOTE:** Before the conversion, make sure the instance meets the requirements: the instance is VPC-connected, a classic public IP address is allocated to the instance, the public bandwidth is at least 1 Mbit/s, the instance is in the Running or Stopped state, the account has no overdue payments, and, for subscription instances, the billing method of the public network bandwidth is PayByTraffic and the subscription does not expire within 24 hours. An instance that already has an EIP address is not converted again; the apply succeeds without calling the API. An apply that races a conversion performed outside Terraform (for instance a concurrent `ConvertNatPublicIpToEip` call) reports the same success once the converted EIP address becomes visible on the instance, instead of failing the apply. After the conversion, the classic public bandwidth is removed from the instance: `internet_max_bandwidth_out` becomes `0` and `internet_charge_type` is cleared, while the instance continues to access the Internet through the converted EIP address, which is billed separately. If the instance is also managed by an `alicloud_instance` resource, remove or clear `internet_max_bandwidth_out` and `internet_charge_type` from that configuration after the conversion, or add the two fields to `ignore_changes` on the instance resource, and manage the public bandwidth on the EIP address instead; otherwise the next apply of `alicloud_instance` detects the change and re-allocates public bandwidth for the instance.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example"
}

variable "instance_type" {
  default = "ecs.g7.large"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_instance_type     = var.instance_type
  available_resource_creation = "VSwitch"
}

data "alicloud_images" "default" {
  most_recent  = true
  owners       = "system"
  architecture = "x86_64"
  os_type      = "linux"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = var.instance_type
  security_groups            = alicloud_security_group.default.*.id
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_charge_type       = "PostPaid"
  system_disk_category       = "cloud_essd"
  vswitch_id                 = alicloud_vswitch.default.id
  instance_name              = var.name
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "5"
  spot_strategy              = "NoSpot"

  # The conversion clears the public bandwidth of the instance: ignore the two
  # fields on the instance after the conversion, as described in the NOTE above.
  lifecycle {
    ignore_changes = [internet_charge_type, internet_max_bandwidth_out]
  }
}

resource "alicloud_ecs_instance_public_ip_to_eip" "default" {
  instance_id = alicloud_instance.default.id
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, ForceNew, String, Available since v2.9.0) The ID of the ECS instance whose classic public IP address is converted to an EIP address. **Note:** Changing this field triggers replacement: the state record of the previous instance is removed and the classic public IP address of the new instance is converted.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is the same as `instance_id`.
* `ip_address` - (Computed, String, Available since v2.9.0) The public IP address of the instance: the classic public IP address before the conversion and the EIP address after the conversion. The conversion keeps the IP address unchanged. Right after the conversion, the EIP address can be reported by the instance with a delay; while the allocation ID is already visible but the address is not, the state keeps the last known address, which the conversion never changes. When the instance reports no public address and no allocation ID at all, `ip_address` is recorded as empty together with `allocation_id` (see below).
* `allocation_id` - (Computed, String, Available since v2.9.0) The allocation ID of the converted EIP address. Pass it to `terraform import alicloud_eip_address.<name>` to take the EIP address over into Terraform management, as described in [Handing the converted EIP over to `alicloud_eip_address`](#handing-the-converted-eip-over-to-alicloud_eip_address) below. This resource never releases the EIP address. When a refresh finds that the instance no longer has the address (the EIP address was released or unbound outside of Terraform), both `ip_address` and `allocation_id` are recorded as empty in the state instead of keeping the stale values, so the drift is visible in the plan.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Values use Go duration strings such as `30s`, `10m`, or `1h`.

* `create` - (Defaults to 10 minutes) Used when converting the classic public IP address of the instance, including the state checks before the conversion and the wait for the EIP address to become visible after the conversion.

## Handing the converted EIP over to `alicloud_eip_address`

The converted EIP address is **required to be taken over by an `alicloud_eip_address` resource** after the conversion, because this resource never releases it: as long as the EIP address is not managed by any other resource, it stays allocated and billed with nothing in Terraform tracking it. An EIP address that is only converted and never taken over is a leaked and billed resource.

The takeover is a `terraform import` of the EIP address by its allocation ID:

1. Read the allocation ID of the converted EIP address from the `allocation_id` attribute of this resource, either from the state or from the `terraform state show` output:

   ```shell
   $ terraform state show alicloud_ecs_instance_public_ip_to_eip.default
   ```

2. Declare an empty `alicloud_eip_address` resource for the EIP address. Every argument of `alicloud_eip_address` is optional and computed, so the resource block needs no arguments:

   ```terraform
   resource "alicloud_eip_address" "converted" {}
   ```

3. Import the EIP address with the allocation ID:

   ```shell
   $ terraform import alicloud_eip_address.converted <allocation_id>
   ```

4. Run a plan to reconcile the imported state with the configuration:

   ```shell
   $ terraform plan
   ```

   The import records what the API reports; non-Computed attributes that the remote EIP address does not report (for example `tags` when no tag is set) stay null in the state, so the plan shows them as an in-place update of the EIP address. Review those differences and align the configuration with the intended values before applying, instead of letting the next apply drift the address.

5. Remove `alicloud_ecs_instance_public_ip_to_eip` from the configuration. The destroy of this resource removes only the state record; the EIP address stays allocated and is now managed by `alicloud_eip_address`, which from here on owns the billing, the bandwidth and the release of the address.

After the takeover, a `terraform destroy` of the stack destroys the instance and the EIP address in whatever order the state graph allows. With no dependency edge between them the two destroys run in parallel: releasing the EIP address fails with IncorrectEipStatus while the instance is still unbinding it, the provider retries until the unbind finishes and the destroy converges. Declare an explicit `depends_on` on the instance (or apply the destroy in two steps, removing the instance first) when the EIP address must be released only after the instance is gone. Releasing the EIP address fails while it is bound to any instance, also outside of a destroy: unbind it first. Without the takeover, the destroy of the stack leaves the EIP address allocated and billed.

## Import

ECS Instance Public Ip To Eip can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_instance_public_ip_to_eip.example <instance_id>
```

Import the resource for an instance whose classic public IP address is already converted to an EIP address: the refresh reads the EIP address and its allocation ID into the state and the resource tracks them. When the imported instance still has its classic public IP address, the import only records the instance and later applies do not call `ConvertNatPublicIpToEip`; taint the resource or remove it from the configuration and declare it again to run the conversion.
