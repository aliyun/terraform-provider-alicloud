---
subcategory: "AnalyticDB for MySQL (ADB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_adb_db_cluster_lake_versions"
description: |-
  Provides a list of Adb DBCluster Lake Versions to the user.
---

# alicloud_adb_db_cluster_lake_versions

This data source provides the Adb DBCluster Lake Versions of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.190.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

# The example creates its own network, so it does not depend on any
# pre-existing VPC or vSwitch.
resource "alicloud_vpc" "default" {
  vpc_name   = "tf-example-lake-versions"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id    = "cn-beijing-f"
}

resource "alicloud_adb_db_cluster_lake_version" "default" {
  db_cluster_version                 = "5.0"
  vpc_id                             = alicloud_vpc.default.id
  vswitch_id                         = alicloud_vswitch.default.id
  zone_id                            = "cn-beijing-f"
  payment_type                       = "PayAsYouGo"
  product_form                       = "LegacyForm"
  compute_resource                   = "16ACU"
  storage_resource                   = "0ACU"
  routing_controller_node_size       = "4"
  routing_controller_node_count_paid = 2
}

data "alicloud_adb_db_cluster_lake_versions" "ids" {
  ids = [alicloud_adb_db_cluster_lake_version.default.id]
}

output "adb_db_cluster_lake_version_id_1" {
  value = data.alicloud_adb_db_cluster_lake_versions.ids.versions.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of DBCluster IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `status` - (Optional, String) The status of the resource. Valid values: `Preparing`, `Creating`, `Restoring`, `Running`, `Deleting`, `ClassChanging`, `NetAddressCreating`, `NetAddressDeleting`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `versions` - A list of Adb Db Clusters.

---

### `versions`

The versions supports the following attributes:

* `id` - (String) The ID of the DBCluster.
* `db_cluster_id` - (String) The ID of the DBCluster.
* `commodity_code` - (String) The name of the service.
* `compute_resource` - (String) The specifications of computing resources in elastic mode. The increase of resources can speed up queries.
* `connection_string` - (String) The endpoint of the cluster.
* `create_time` - (String) The CreateTime of the ADB cluster.
* `db_cluster_version` - (String) The db cluster version.
* `engine` - (String) The engine of the database.
* `engine_version` - (String) The engine version of the database.
* `expire_time` - (String) The time when the cluster expires.
* `expired` - (String) Indicates whether the cluster has expired.
* `lock_mode` - (String) The lock mode of the cluster.
* `lock_reason` - (String) The reason why the cluster is locked.
* `payment_type` - (String) The payment type of the resource.
* `port` - (String) The port that is used to access the cluster.
* `status` - (String) The status of the resource.
* `storage_resource` - (String) The specifications of storage resources in elastic mode. The resources are used for data read and write operations.
* `vpc_id` - (String) The vpc id.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The zone ID  of the resource.
* `resource_group_id` - (String) The ID of the resource group.
