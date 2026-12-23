---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_cross_cloud_region_mappings"
description: |-
    Provides a list of PolarDB cross-cloud region mappings to Alibaba Cloud regions.
---

# alicloud_polardb_cross_cloud_region_mappings

This data source provides a list of PolarDB cross-cloud region mappings: each entry maps a region of the third-party cloud to the corresponding Alibaba Cloud region.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
data "alicloud_polardb_cross_cloud_region_mappings" "default" {
  cloud_provider = "HuaweiCloud"
}

output "polardb_cross_cloud_region_mappings" {
  value = data.alicloud_polardb_cross_cloud_region_mappings.default.mappings
}
```

## Argument Reference

The following arguments are supported:

* `cloud_provider` - (Optional, String) The cloud provider. Valid values: `HuaweiCloud`, `Azure`. If omitted, mappings of all cloud providers are returned.
* `aliyun_region_id` - (Optional, String) The Alibaba Cloud region ID used to filter the results. It must not be an empty string.
* `cross_cloud_region_id` - (Optional, String) The third-party cloud region ID used to filter the results. It must not be an empty string.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of cross-cloud region IDs.
* `mappings` - (List) A list of cross-cloud region mappings. See [`mappings`](#mappings) below.

---

### `mappings`

The mappings supports the following attributes:

* `cloud_provider` - (String) The cloud provider.
* `aliyun_region_id` - (String) The corresponding Alibaba Cloud region ID.
* `cross_cloud_region_id` - (String) The third-party cloud region ID.
