---
subcategory: "Global Accelerator (GA)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ga_bandwidth_packages"
sidebar_current: "docs-alicloud-datasource-ga-bandwidth-packages"
description: |-
  Provides a list of Global Accelerator (GA) Bandwidth Packages to the user.
---

# alicloud_ga_bandwidth_packages

This data source provides the Global Accelerator (GA) Bandwidth Packages of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.112.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ga_bandwidth_packages" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_ga_bandwidth_package_id" {
  value = data.alicloud_ga_bandwidth_packages.example.packages.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Bandwidth Package IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Bandwidth Package name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the bandwidth plan. Valid values: `active`, `binded`, `binding`, `finacialLocked`, `init`, `unbinding`, `updating`.
* `type` - (Optional, String) The type of the bandwidth plan. Valid values: `Basic`, `CrossDomain`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Bandwidth Package names.
* `packages` - A list of Ga Bandwidth Packages.

---

### `packages`

The packages supports the following attributes:

* `bandwidth` - (Int) The bandwidth value of bandwidth packet.
* `bandwidth_package_id` - (String) The Resource ID of the bandwidth.
* `bandwidth_package_name` - (String) The name of the bandwidth packet.
* `bandwidth_type` - (String) The bandwidth type of the bandwidth.
* `cbn_geographic_region_ida` - (String) Interworking area A of cross domain acceleration package. Only international stations support returning this parameter.
* `cbn_geographic_region_idb` - (String) Interworking area B of cross domain acceleration package. Only international stations support returning this parameter.
* `description` - (String) The description of bandwidth package.
* `expired_time` - (String) Bandwidth package expiration time.
* `id` - (String) The ID of the Bandwidth Package.
* `payment_type` - (String) The payment type of the bandwidth.
* `status` - (String) The status of the bandwidth plan.
* `type` - (String) The type of the bandwidth packet. China station only supports return to basic.
