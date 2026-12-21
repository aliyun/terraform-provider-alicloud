---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_bandwidth_limits"
description: |-
    Provides a list of CEN Bandwidth Limits owned by an Alibaba Cloud account.
---

# alicloud_cen_bandwidth_limits

This data source provides CEN Bandwidth Limits available to the user.

-> **NOTE:** Available since v1.19.0+.

## Example Usage

```terraform
data "alicloud_cen_bandwidth_limits" "bwl" {
  instance_ids = ["cen-id1"]
}

output "first_cen_bandwidth_limits_local_region_id" {
  value = try(data.alicloud_cen_bandwidth_limits.bwl.limits[0].local_region_id, null)
}
```

## Argument Reference

The following arguments are supported:

* `instance_ids` - (Optional, List) A list of CEN instances IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `limits` - A list of CEN Bandwidth Limits.

---

### `limits`

The limits supports the following attributes:

* `instance_id` - (String) ID of the CEN instance.
* `bandwidth_package_id` - (String) The ID of the cross-region bandwidth package used by the interconnected regions.
* `bandwidth_type` - (String) The bandwidth type of the interconnected regions. Valid value: `BandwidthPackage`.
* `cen_id` - (String) The ID of the CEN instance.
* `geographic_span_id` - (String) The ID of the geographic span of the interconnected regions.
* `local_region_id` - (String) ID of local region.
* `opposite_region_id` - (String) ID of opposite region.
* `status` - (String) Status of the CEN Bandwidth Limit, including "Active" and "Modifying".
* `bandwidth_limit` - (Int) The bandwidth limit configured for the interconnected regions communication.
* `transit_router_attachment_id` - (String) The ID of the transit router attachment associated with the bandwidth limit.
