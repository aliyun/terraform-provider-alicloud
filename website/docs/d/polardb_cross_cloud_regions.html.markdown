---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_cross_cloud_regions"
description: |-
    Provides a list of PolarDB cross-cloud opened regions.
---

# alicloud_polardb_cross_cloud_regions

This data source provides a list of PolarDB cross-cloud opened regions, optionally filtered by cloud provider and database engine. Each region belongs to a cross-cloud resource pool, whose ID is required by the `alicloud_polardb_cross_cloud_levels` data source.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
data "alicloud_polardb_cross_cloud_regions" "default" {
  cloud_provider = "HuaweiCloud"
  db_type        = "MySQL"
}

output "polardb_cross_cloud_regions" {
  value = data.alicloud_polardb_cross_cloud_regions.default.regions
}

output "polardb_cross_cloud_resource_pool_ids" {
  value = data.alicloud_polardb_cross_cloud_regions.default.regions[*].project_id
}
```

## Argument Reference

The following arguments are supported:

* `cloud_provider` - (Optional, String) The cloud provider. Valid values: `HuaweiCloud`, `Azure`. If omitted, regions of all cloud providers are returned.
* `db_type` - (Optional, String) The database engine type. Valid values: `MySQL`, `PostgreSQL`, `Oracle`. If omitted, regions of all database engines are returned.
* `cross_cloud_region_id` - (Optional, String) The region ID of the third-party cloud used to filter the results. It must not be an empty string.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of cross-cloud region IDs.
* `regions` - (List) A list of cross-cloud opened regions. See [`regions`](#regions) below.

---

### `regions`

The regions supports the following attributes:

* `project_id` - (String) The ID of the cross-cloud resource pool the region belongs to.
* `cross_cloud_region_id` - (String) The region ID of the third-party cloud.
* `cross_cloud_region_name` - (String) The region name of the third-party cloud.
* `cross_cloud_zone_list` - (List) A list of zones in the region. See [`cross_cloud_zone_list`](#regions-cross_cloud_zone_list) below.

---

### `regions-cross_cloud_zone_list`

The cross_cloud_zone_list supports the following attributes:

* `cross_cloud_zone_id` - (String) The zone ID of the third-party cloud.
* `cross_cloud_zone_name` - (String) The zone name of the third-party cloud.
