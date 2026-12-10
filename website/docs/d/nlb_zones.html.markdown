---
subcategory: "Network Load Balancer (NLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nlb_zones"
sidebar_current: "docs-alicloud-datasource-nlb-zones"
description: |-
  Provides a list of Network Load Balancer (NLB) instance available zones to the user.
---

# alicloud_nlb_zones

This data source provides the available zones with the Network Load Balancer (NLB) Instance of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.191.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_nlb_zones" "example" {}

output "first_nlb_zones_id" {
  value = data.alicloud_nlb_zones.example.zones.0.zone_id
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of nlb instance zone IDs.
* `zones` - A list of nlb Instance zones.

---

### `zones`

The zones supports the following attributes:

* `id` - (String) The ID of zone.
* `zone_id` - (String) The zone ID.
* `local_name` - (String) The local name.
