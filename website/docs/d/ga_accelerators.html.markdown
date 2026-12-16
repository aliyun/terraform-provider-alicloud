---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_accelerators"
sidebar_current: "docs-alicloud-datasource-ga-accelerators"
description: |-
  Provides a list of Global Accelerator (GA) Accelerators to the user.
---

# alicloud_ga_accelerators

This data source provides the Global Accelerator (GA) Accelerators of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.111.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_accelerators" "example" {
  name_regex = "tf"
}

output "first_ga_accelerator_id" {
  value = data.alicloud_ga_accelerators.example.accelerators.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Accelerator IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Accelerator name.
* `status` - (Optional, String) The status of the GA instance. Valid values: `active`, `binding`, `configuring`, `deleting`, `finacialLocked`, `init`, `unbinding`.
* `bandwidth_billing_type` - (Optional, String, Available since v1.217.1) The bandwidth billing method. Default value: `BandwidthPackage`. Valid values:
  - `BandwidthPackage`: billed based on bandwidth plans.
  - `CDT`: billed based on data transfer.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Accelerator names.
* `accelerators` - A list of Ga Accelerators.

---

### `accelerators`

The accelerators supports the following attributes:

* `bandwidth` - (Int) The bandwidth value of the GA instance.
* `bandwidth_billing_type` - (String) The bandwidth billing type of the GA instance.
* `ip_set_config` - The IP set configuration of the GA instance.
* `accelerator_id` - (String) The ID of the GA instance to query.
* `accelerator_name` - (String) The Name of the GA instance.
* `basic_bandwidth_package` - Details of the basic bandwidth package bound to the global acceleration instance.
* `cen_id` - (String) The cloud enterprise network instance ID bound to the global acceleration instance.
* `cross_domain_bandwidth_package` - Details of the cross-domain acceleration package bound to the global acceleration instance.
* `ddos_id` - (String) DDoS high-defense instance ID that is unbound from the global acceleration instance.
* `description` - (String) Descriptive information of the global acceleration instance.
* `dns_name` - (String) CNAME address assigned by Global Acceleration instance.
* `expired_time` - (Int) Time when the global acceleration instance expires.
* `id` - (String) The ID of the Accelerator.
* `payment_type` - (String) The billing method of the GA instance. Valid values: `POSTPAY`, `PREPAY`. This data source returns the API values `POSTPAY` (pay-as-you-go) and `PREPAY` (subscription). The corresponding `payment_type` values on the `alicloud_ga_accelerator` resource are `PayAsYouGo` and `Subscription`, respectively.
* `second_dns_name` - (String) CNAME of the Global Acceleration Linkage DDoS High Defense Instance.
* `spec` - (String) The instance type of the GA instance.
* `status` - (String) The status of the GA instance.

---

### `accelerators-ip_set_config`

The ip_set_config supports the following attributes:

* `access_mode` - (String) The access mode of the IP set.

---

### `accelerators-basic_bandwidth_package`

The basic_bandwidth_package supports the following attributes:

* `bandwidth` - (Int) The bandwidth value of the basic bandwidth package.
* `bandwidth_type` - (String) The bandwidth type of the basic bandwidth package.
* `instance_id` - (String) Instance ID of the basic bandwidth package.

---

### `accelerators-cross_domain_bandwidth_package`

The cross_domain_bandwidth_package supports the following attributes:

* `instance_id` - (String) Instance ID of the cross-domain acceleration package.
* `bandwidth` - (Int) Bandwidth value of cross-domain acceleration package.
