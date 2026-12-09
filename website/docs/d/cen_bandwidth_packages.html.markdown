---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_bandwidth_packages"
sidebar_current: "docs-alicloud-datasource-cen-bandwidth-packages"
description: |-
    Provides a list of CEN Bandwidth Packages owned by an Alibaba Cloud account.
---

# alicloud_cen_bandwidth_packages

This data source provides CEN Bandwidth Packages available to the user.

-> **NOTE:** Available since v1.18.0+

## Example Usage

```terraform
data "alicloud_cen_bandwidth_packages" "example" {
  instance_id = "cen-id1"
  name_regex  = "^foo"
}

output "first_cen_bandwidth_package_id" {
  value = data.alicloud_cen_bandwidth_packages.example.packages.0.id
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Optional, String) ID of a CEN instance.
* `ids` - (Optional, Computed, List) Limit search to a list of specific CEN Bandwidth Package IDs.
* `name_regex` - (Optional, String) A regex string to filter CEN Bandwidth Package by name.
* `include_reservation_data` - (Optional, Bool, Available in 1.98.0+) -Indicates whether to include renewal data. Valid values: `true`: Return renewal data in the response. `false`: Do not return renewal data in the response.
* `status` - (Optional, String, Available in 1.98.0+) Status of the CEN Bandwidth Package in CEN instance, Valid value: `Idle` and `InUse`. Valid values: `Idle`, `InUse`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of specific CEN Bandwidth Package IDs.
* `names` (List, Available in 1.98.0+) - A list of CEN Bandwidth Package Names.
* `packages` - A list of CEN bandwidth package.

---

### `packages`

The packages supports the following attributes:

* `id` - (String) ID of the CEN Bandwidth Package.
* `name` - (String) Name of the CEN Bandwidth Package.
* `description` - (String) Description of the CEN Bandwidth Package.
* `business_status` - (String) Status of the CEN Bandwidth Package, including `Normal`, `FinancialLocked` and `SecurityLocked`.
* `status` - (String) Status of the CEN Bandwidth Package in CEN instance, including `Idle` and `InUse`.
* `instance_id` - (String) The ID of the CEN instance that are associated with the bandwidth package.
* `bandwidth` - (Int) The bandwidth in Mbps of the CEN bandwidth package.
* `bandwidth_package_charge_type` - (String) The billing method, including `POSTPAY` and `PREPAY`.
* `geographic_region_a_id` - (String) Region ID of the interconnected regions.
* `geographic_region_b_id` - (String) Region ID of the interconnected regions.
* `cen_bandwidth_package_id` - (String) The ID of the bandwidth package.
* `cen_bandwidth_package_name` - (String) The name of the bandwidth package.
* `cen_ids` - (List) The list of CEN instances that are associated with the bandwidth package.
* `geographic_span_id` - (String) The area ID of the cross-area connection.
* `has_reservation_data` - (String) Indicates whether renewal data is involved.
* `is_cross_border` - (Bool) Indicates whether the bandwidth package is a cross-border bandwidth package.
* `payment_type` - (String) The billing method of the bandwidth package.
* `reservation_active_time` - (String) The expiration time of the temporary upgrade.
* `reservation_bandwidth` - (String) The restored bandwidth after the temporary upgrade.
* `reservation_internet_charge_type` - (String) The billing method after the configuration change.
* `reservation_order_type` - (String) The type of the configuration change.
* `expired_time` - (String) The expiration time of the CEN Bandwidth Package.
