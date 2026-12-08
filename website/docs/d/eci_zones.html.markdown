---
subcategory: "Elastic Container Instance (ECI)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eci_zones"
sidebar_current: "docs-alicloud-datasource-eci-zones"
description: |-
  Provides a list of ECI available zones to the user.
---

# alicloud_eci_zones

This data source provides the available zones with the Elastic Container Instance (ECI) of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.145.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_eci_zones" "default" {}

output "first_eci_zones_id" {
  value = data.alicloud_eci_zones.default.zones.0.zone_ids.0
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `zones` - A list of eci Instance zones.

---

### `zones`

The zones supports the following attributes:

* `zone_ids` - (List) The list of available zone ids.
* `region_endpoint` - (String) The endpoint of the region.
