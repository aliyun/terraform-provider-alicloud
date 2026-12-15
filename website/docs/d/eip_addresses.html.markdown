---
subcategory: "Elastic IP Address (EIP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eip_addresses"
sidebar_current: "docs-alicloud-datasource-eip-addresses"
description: |-
  Provides a list of Eip Addresses to the user.
---

# alicloud_eip_addresses

This data source provides the Eip Addresses of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.126.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_eip_addresses" "example" {
  ids        = ["eip-bp1jvx5ki6c********"]
  name_regex = "the_resource_name"
}

output "first_eip_address_id" {
  value = data.alicloud_eip_addresses.example.addresses.0.id
}
```

## Argument Reference

The following arguments are supported:

* `associated_instance_id` - (Optional, String) The associated instance id.
* `associated_instance_type` - (Optional, String) The type of the associated cloud resource. Supported values:
  - `EcsInstance`: VPC-type ECS instance (default).
  - `SlbInstance`: VPC-type CLB instance.
  - `Nat`: NAT gateway.
  - `HaVip`: High-availability virtual IP address.
  - `NetworkInterface`: Secondary elastic network interface.
  - `IpAddress`: IP address.
* `dry_run` - (Optional, Bool) The dry run.
* `ip_address` - (Optional, String) The eip address.
* `address_name` - (Optional, String) The eip name.
* `enable_details` - (Optional, Bool) Default to `true`. Set it to `false` can hide the `tags` to output.
* `ids` - (Optional, Computed, List)  A list of Address IDs.
* `include_reservation_data` - (Optional, Bool) The include reservation data.
* `isp` - (Optional, String) The Internet service provider (ISP). Valid values `BGP` and `BGP_PRO`.
* `lock_reason` - (Optional, String) The lock reason.
* `name_regex` - (Optional, String) A regex string to filter results by Address name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `payment_type` - (Optional, String) The billing method of the EIP. Valid values: `Subscription` and `PayAsYouGo`.
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `segment_instance_id` - (Optional, String) The IDs of the contiguous EIPs.  This value is returned only when contiguous EIPs are specified.
* `status` - (Optional, String) The status of the EIP. Valid values:  `Associating`, `Available`, `InUse`, `Unassociating`. `Unassociating`: The EIP is being disassociated. `InUse`: The EIP is allocated. `Available`:The EIP is available.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

The following arguments will be discarded. Please use new fields as soon as possible:

* `ip_addresses` - (Deprecated since v1.126.0, List) Field `ip_addresses` has been deprecated. Please use `ip_address` instead.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Address names.
* `addresses` - A list of Eip Addresses.
* `eips` - (Deprecated since v1.126.0) A list of EIPs. This field has been deprecated. Please use `addresses` instead.

---

### `addresses`

The addresses supports the following attributes:

* `address_name` - (String) The name of the EIP.
* `allocation_id` - (String) The ID of the EIP.
* `available_regions` - (List) The ID of the region to which the EIP belongs.
* `bandwidth` - (String) The maximum bandwidth of the EIP. Unit: Mbit/s.
* `bandwidth_package_bandwidth` - (String) The bandwidth value of the EIP bandwidth plan with which the EIP is associated.
* `bandwidth_package_id` - (String) The ID of the EIP bandwidth plan.
* `bandwidth_package_type` - (String) The type of the bandwidth. Only CommonBandwidthPackage (an EIP bandwidth plan) is returned.
* `create_time` - (String) The time when the EIP was created.
* `deletion_protection` - (Bool) Indicates whether deletion protection is enabled.
* `description` - (String) The description of the EIP.
* `expired_time` - (String) The expiration date. The time follows the ISO 8601 standard and is displayed in UTC. Format: YYYY-MM-DDThh:mmZ.
* `has_reservation_data` - (String) Indicates whether renewal data is included. This parameter returns true only when the parameter IncludeReservationData is set to true, and some orders have not taken effect.
* `hd_monitor_status` - (String) Indicates whether fine-grained monitoring is enabled for the EIP.
* `id` - (String) The ID of the Address.
* `instance_id` - (String) The ID of the instance with which the EIP is associated.
* `instance_region_id` - (String) The region ID of the associated resource.
* `instance_type` - (String) The type of the instance with which the EIP is associated.
* `internet_charge_type` - (String) The metering method of the EIP.
* `ip_address` - (String) The IP address of the EIP.
* `isp` - (String) The Internet service provider (ISP).
* `operation_locks` - (List) The details about the locked EIP.
* `payment_type` - (String) The billing method of the EIP.
* `reservation_active_time` - (String) The time when the renewal takes effect.
* `reservation_bandwidth` - (String) The bandwidth after the renewal takes effect.
* `reservation_internet_charge_type` - (String) The metering method of the renewal.
* `reservation_order_type` - (String) The type of the renewal order.
* `resource_group_id` - (String) The ID of the resource group.
* `second_limited` - (Bool) Indicates whether level-2 throttling is configured.
* `segment_instance_id` - (String) The IDs of the contiguous EIPs.
* `status` - (String) The status of the EIP.
* `tags` - (Map) A mapping of tags to assign to the resource.

---

### `eips`

The eips supports the following attributes:

* `id` - (String) The ID of the EIP.
* `status` - (String) The status of the EIP.
* `ip_address` - (String) The IP address of the EIP.
* `bandwidth` - (String) The maximum bandwidth of the EIP.
* `internet_charge_type` - (String) The metering method of the EIP.
* `instance_id` - (String) The ID of the instance with which the EIP is associated.
* `instance_type` - (String) The type of the instance with which the EIP is associated.
* `creation_time` - (String) The time when the EIP was created.
* `deletion_protection` - (Bool) Indicates whether deletion protection is enabled.
