---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_polar_fs_instances"
sidebar_current: "docs-alicloud-datasource-polardb-polar-fs-instances"
description: |-
  Provides a list of PolarDB PolarFS instances.
---

# alicloud_polardb_polar_fs_instances

Provides a list of PolarDB PolarFS instances.

-> **NOTE:** Available since v2.1.0.

## Example Usage

```terraform
data "alicloud_polardb_polar_fs_instances" "example" {
  ids = [alicloud_polardb_polar_fs.example.id]
}
```

## Argument Reference

* `ids` - (Optional, List, Available since v2.1.0) A list of PolarFS instance IDs.
* `description` - (Optional, String, Available since v2.1.0) The instance description.
* `relative_db_cluster_id` - (Optional, String, Available since v2.1.0) The associated PolarDB cluster ID.
* `polar_fs_type` - (Optional, String, Available since v2.1.0) The PolarFS type filter. Supported values:
  - `PolarFS 2.0`: Matches PolarFS 2.0 instances.
  - `PolarFS 1.0`: Matches PolarFS 1.0 instances.
  - `all`: Matches instances of all PolarFS types.
* `db_cluster_id` - (Optional, String, Available since v2.1.0) The cluster ID used by the API filter.
* `tags` - (Optional, Map, Available since v2.1.0) A mapping of tags to assign to the query.

## Attributes Reference

* `polar_fs_instances` - (Available since v2.1.0) The matched instances.

---

### `polar_fs_instances`

The polar_fs_instances supports the following attributes:

* `id` - (String, Available since v2.1.0) The PolarFS instance ID.
* `path` - (String, Available since v2.1.0) The PolarFS path.
* `status` - (String, Available since v2.1.0) The instance status.
* `description` - (String, Available since v2.1.0) The instance description.
* `create_time` - (String, Available since v2.1.0) The creation time.
* `expire_time` - (String, Available since v2.1.0) The expiration time.
* `pay_type` - (String, Available since v2.1.0) The billing method.
* `region_id` - (String, Available since v2.1.0) The region ID.
* `zone_id` - (String, Available since v2.1.0) The zone ID.
* `storage_space` - (Int, Available since v2.1.0) The storage capacity.
* `storage_type` - (String, Available since v2.1.0) The storage type.
* `expired` - (String, Available since v2.1.0) Whether the instance has expired.
* `bandwidth` - (Int, Available since v2.1.0) The bandwidth.
* `polar_fs_type` - (String, Available since v2.1.0) The PolarFS type.
* `vpc_id` - (String, Available since v2.1.0) The VPC ID.
* `vswitch_id` - (String, Available since v2.1.0) The vSwitch ID.
* `security_group_id` - (String, Available since v2.1.0) The security group ID.
* `relative_db_cluster_id` - (String, Available since v2.1.0) The associated database cluster ID.
* `category` - (String, Available since v2.1.0) The product category.
* `accelerating_enable` - (String, Available since v2.1.0) Whether acceleration is enabled.
* `accelerated_storage_space` - (String, Available since v2.1.0) The accelerated storage capacity.
* `accelerate_type` - (String, Available since v2.1.0) The acceleration type.
* `tags` - (Map, Available since v2.1.0) The instance tags.
