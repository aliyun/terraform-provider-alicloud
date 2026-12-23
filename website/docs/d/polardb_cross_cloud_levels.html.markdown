---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_cross_cloud_levels"
description: |-
    Provides a list of PolarDB cross-cloud supported specifications.
---

# alicloud_polardb_cross_cloud_levels

This data source provides a list of PolarDB cross-cloud supported specifications (levels) of a cross-cloud resource pool. The resource pool ID (`project_id`) can be queried with the `alicloud_polardb_cross_cloud_regions` data source.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
data "alicloud_polardb_cross_cloud_regions" "default" {
  cloud_provider = "HuaweiCloud"
  db_type        = "MySQL"
}

data "alicloud_polardb_cross_cloud_levels" "default" {
  for_each = toset([for region in data.alicloud_polardb_cross_cloud_regions.default.regions : region.project_id])

  project_id   = each.value
  db_type      = "MySQL"
  storage_type = "SharedStorage"
}

output "polardb_cross_cloud_levels" {
  value = { for project_id, levels in data.alicloud_polardb_cross_cloud_levels.default : project_id => levels.levels }
}
```

## Argument Reference

The following arguments are supported:

* `project_id` - (Required, String) The ID of the cross-cloud resource pool. Query available resource pool IDs with the `alicloud_polardb_cross_cloud_regions` data source.
* `db_type` - (Required, String) The database engine type. Valid values: `MySQL`, `PostgreSQL`, `Oracle`.
* `storage_type` - (Required, String) The storage type. Valid values: `LocalSsd`, `SharedStorage`.
* `db_version` - (Optional, String) The version of the database engine. MySQL valid values: `5.6`, `5.7`, `8.0`; PostgreSQL valid values: `11`, `14`, `15`. It must not be an empty string.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of level codes.
* `levels` - (List) A list of cross-cloud supported specifications. See [`levels`](#levels) below.

---

### `levels`

The levels supports the following attributes:

* `db_type` - (String) The database engine type.
* `level_name` - (String) The name of the specification.
* `level_code` - (String) The code of the specification.
