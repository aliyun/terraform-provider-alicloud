---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_basic_accelerators"
sidebar_current: "docs-alicloud-datasource-ga-basic-accelerators"
description: |-
  Provides a list of Global Accelerator (GA) Basic Accelerators to the user.
---

# alicloud_ga_basic_accelerators

This data source provides the Global Accelerator (GA) Basic Accelerators of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.194.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_basic_accelerators" "default" {
  status = "active"
}

output "ga_basic_accelerator_id_1" {
  value = data.alicloud_ga_basic_accelerators.default.accelerators.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Global Accelerator Basic Accelerator IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Global Accelerator Basic Accelerator name.
* `accelerator_id` - (Optional, String) The ID of the Global Accelerator Basic Accelerator instance.
* `bandwidth_billing_type` - (Optional, String, Available since v1.243.0) The bandwidth billing method. Valid values:
  - `BandwidthPackage`: billed based on bandwidth plans.
  - `CDT`: billed through Cloud Data Transfer (CDT) and based on data transfer.
  - `CDT95`: billed through CDT and based on the 95th percentile bandwidth. This bandwidth billing method is available only for users that are included in the whitelist.
* `status` - (Optional, String) The status of the Global Accelerator Basic Accelerator instance. Valid Value: `init`, `active`, `configuring`, `binding`, `unbinding`, `deleting`, `finacialLocked`. Valid values: `init`, `active`, `configuring`, `binding`, `unbinding`, `deleting`, `finacialLocked`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Global Accelerator Basic Accelerator names.
* `accelerators` - A list of Global Accelerator Basic Accelerators.

---

### `accelerators`

The accelerators supports the following attributes:

* `id` - (String) The id of the Global Accelerator Basic Accelerator.
* `basic_accelerator_id` - (String) The id of the Global Accelerator Basic Accelerator instance.
* `basic_accelerator_name` - (String) The name of the Global Accelerator Basic Accelerator instance.
* `basic_endpoint_group_id` - (String) The ID of the endpoint group that is associated with the Global Accelerator Basic Accelerator instance.
* `basic_ip_set_id` - (String) The ID of the acceleration region.
* `bandwidth_billing_type` - (String) The bandwidth billing method.
* `instance_charge_type` - (String) The billing method of the Global Accelerator Basic Accelerator instance.
* `description` - (String) The description of the Global Accelerator Basic Accelerator instance.
* `region_id` - (String) The ID of the region where the Global Accelerator Basic Accelerator instance is deployed.
* `create_time` - (Int) The timestamp that indicates when the Global Accelerator Basic Accelerator instance was created.
* `expired_time` - (Int) The timestamp that indicates when the Global Accelerator Basic Accelerator instance was expired.
* `status` - (String) The status of the Global Accelerator Basic Accelerator instance.
* `basic_bandwidth_package` - The details about the basic bandwidth plan that is associated with the Global Accelerator Basic Accelerator instance.
* `cross_domain_bandwidth_package` - The details about the cross-region acceleration bandwidth plan that is associated with the Global Accelerator Basic Accelerator instance.

  -> **NOTE:** This array is returned only for Global Accelerator Basic Accelerator instances that are created on the International site.

---

### `accelerators-basic_bandwidth_package`

The basic_bandwidth_package supports the following attributes:

* `instance_id` - (String) The ID of the basic bandwidth plan.
* `bandwidth` - (Int) The bandwidth value of the basic bandwidth plan. Unit: Mbit/s.
* `bandwidth_type` - (String) The type of the bandwidth that is provided by the basic bandwidth plan.

---

### `accelerators-cross_domain_bandwidth_package`

The cross_domain_bandwidth_package supports the following attributes:

* `instance_id` - (String) The ID of the cross-region acceleration bandwidth plan.
* `bandwidth` - (Int) The bandwidth value of the cross-region acceleration bandwidth plan. Unit: Mbit/s.
