---
subcategory: "EIP Bandwidth Plan (CBWP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_common_bandwidth_packages"
sidebar_current: "docs-alicloud-datasource-common-bandwidth-packages"
description: |-
    Provides a list of Common Bandwidth Packages owned by an Alibaba Cloud account.
---

# alicloud_common_bandwidth_packages

This data source provides a list of Common Bandwidth Packages owned by an Alibaba Cloud account.

-> **NOTE:** Available since v1.36.0+.

## Example Usage

```terraform
data "alicloud_common_bandwidth_packages" "foo" {
  name_regex = "^tf-example.*"
  ids        = ["${alicloud_common_bandwidth_package.foo.id}"]
}

resource "alicloud_common_bandwidth_package" "foo" {
  bandwidth   = "2"
  name        = "tf-exampleCommonBandwidthPackage"
  description = "tf-exampleCommonBandwidthPackage"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Common Bandwidth Packages IDs.
* `name_regex` - (Optional, String) A regex string to filter results by name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String, Available in 1.58.0+) The Id of resource group which the common bandwidth package belongs.
* `bandwidth_package_name` - (Optional, String, Available in 1.120.0+) The name of bandwidth package.
* `dry_run` - (Optional, Bool, Available in 1.120.0+) Specifies whether to precheck only the request.
* `include_reservation_data` - (Optional, Bool, Available in 1.120.0+) Specifies whether to return data of orders that have not taken effect.
* `status` - (Optional, String, Available in 1.120.0+) The status of bandwidth package. Valid values: `Available` and `Pending`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (Optional, List) A list of Common Bandwidth Packages IDs.
* `names` - (List) A list of Common Bandwidth Packages names.
* `packages` - A list of Common Bandwidth Packages.

---

### `packages`

The packages supports the following attributes:

* `id` - (String) ID of the Common Bandwidth Package.
* `bandwidth` - (String) The peak bandwidth of the Internet Shared Bandwidth instance.
* `status` - (String) Status of the Common Bandwidth Package.
* `name` - (String) Name of the Common Bandwidth Package.
* `description` - (String) The description of the Common Bandwidth Package instance.
* `business_status` - (String) The business status of the Common Bandwidth Package instance.
* `isp` - (String) ISP of the Common Bandwidth Package.
* `public_ip_addresses` - The `public_ip_addresses` mapping.
* `resource_group_id` - (String) The Id of resource group which the common bandwidth package belongs.
* `bandwidth_package_id` - (String) The resource ID of bandwidth package.
* `bandwidth_package_name` - (String) The name of bandwidth package.
* `deletion_protection` - (Bool) The deletion protection of bandwidth package.
* `expired_time` - (String) The expired time of bandwidth package.
* `has_reservation_data` - (Bool) Is has reservation data.
* `internet_charge_type` - (String) The internet charge type of bandwidth package.
* `payment_type` - (String) The payment type of bandwidth package.
* `ratio` - (Int) The ratio of bandwidth package.
* `reservation_active_time` - (String) The active time of reservation.
* `reservation_bandwidth` - (String) The bandwidth of reservation.
* `reservation_internet_charge_type` - (String) The charge type of reservation internet.
* `reservation_order_type` - (String) The type of reservation order.
* `service_managed` - (Int) The service managed.

---

### `packages-public_ip_addresses`

The public_ip_addresses supports the following attributes:

* `ip_address` - (String) The address of the EIP.
* `allocation_id` - (String) The ID of the EIP instance.
* `bandwidth_package_ip_relation_status` - (String) The IP relation status of bandwidth package.
