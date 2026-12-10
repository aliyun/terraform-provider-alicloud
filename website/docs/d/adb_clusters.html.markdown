---
subcategory: "AnalyticDB for MySQL (ADB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_adb_clusters"
sidebar_current: "docs-alicloud-datasource-adb-clusters"
description: |-
  Provides a collection of ADB clusters according to the specified filters.
---

# alicloud_adb_clusters

The `alicloud_adb_clusters` data source provides a collection of ADB clusters available in Alibaba Cloud account.
Filters support regular expression for the cluster description, searches by tags, and other filters which are listed below.

-> **DEPRECATED:** This data source has been deprecated from version `1.121.0`. Please use new datasource [alicloud_adb_db_clusters](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/adb_db_clusters).

## Example Usage

Basic Usage

```terraform
data "alicloud_adb_clusters" "example" {
  description_regex = "example"
}

output "first_adb_cluster_id" {
  value = data.alicloud_adb_clusters.example.clusters.0.id
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of DBCluster.
* `description_regex` - (Optional, String) A regex string to filter results by DBCluster description.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of DBCluster IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `status` - (Optional, String) The status of the resource. Valid values: `ClassChanging`, `Creating`, `Deleting`, `NetAddressCreating`, `NetAddressDeleting`, `Preparing`, `Restoring`, `Running`.
* `tags` - (Optional, Map) A map of tags assigned to the cluster.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `descriptions` - (List) A list of DBCluster descriptions.
* `clusters` - A list of Adb Db Clusters.

---

### `clusters`

The clusters supports the following attributes:

* `auto_renew_period` - (Int) Auto-renewal period of an cluster, in the unit of the month.
* `commodity_code` - (String) The name of the service.
* `compute_resource` - (String) The specifications of computing resources in elastic mode. The increase of resources can speed up queries. AnalyticDB for MySQL automatically scales computing resources.
* `connection_string` - (String) The endpoint of the cluster.
* `create_time` - (String) The CreateTime of the ADB cluster.
* `db_cluster_category` - (String) The db cluster category.
* `db_cluster_id` - (String) The db cluster id.
* `db_cluster_network_type` - (String) The db cluster network type.
* `network_type` - (String) The db cluster network type.
* `db_cluster_type` - (String) The db cluster type.
* `db_cluster_version` - (String) The db cluster version.
* `db_node_class` - (String) The db node class.
* `db_node_count` - (Int) The db node count.
* `db_node_storage` - (Int) The db node storage.
* `description` - (String) The description of DBCluster.
* `disk_type` - (String) The type of the disk.
* `dts_job_id` - (String) The ID of the data synchronization task in Data Transmission Service (DTS). This parameter is valid only for analytic instances.
* `elastic_io_resource` - (Int) The elastic io resource.
* `engine` - (String) The engine of the database.
* `engine_version` - (String) The engine version of the database.
* `executor_count` - (String) The number of nodes. The node resources are used for data computing in elastic mode.
* `expire_time` - (String) The time when the cluster expires.
* `expired` - (String) Indicates whether the cluster has expired.
* `id` - (String) The ID of the DBCluster.
* `lock_mode` - (String) The lock mode of the cluster.
* `lock_reason` - (String) The reason why the cluster is locked.
* `maintain_time` - (String) The maintenance window of the cluster.
* `payment_type` - (String) The payment type of the resource.
* `charge_type` - (String) The payment type of the resource.
* `port` - (Int) The port that is used to access the cluster.
* `rds_instance_id` - (String) The ID of the ApsaraDB RDS instance from which data is synchronized to the cluster. This parameter is valid only for analytic instances.
* `renewal_status` - (String) The status of renewal.
* `resource_group_id` - (String) The ID of the resource group.
* `security_ips` - (List) List of IP addresses allowed to access all databases of an cluster.
* `status` - (String) The status of the resource.
* `storage_resource` - (String) The specifications of storage resources in elastic mode. The resources are used for data read and write operations. The increase of resources can improve the read and write performance of your cluster.
* `tags` - (Map) The tags of the resource.
* `vpc_cloud_instance_id` - (String) The vpc cloud instance id.
* `vpc_id` - (String) The vpc id.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The zone ID  of the resource.
* `region_id` - (String) The region ID  of the resource.
* `mode` - (String) The lock mode of the cluster.
* `kernel_version` - (String) The minor version of the cluster. Example: 3.1.8.
* `available_kernel_versions` - The minor versions to which you can update the current minor version of the cluster.

---

### `clusters-available_kernel_versions`

The available_kernel_versions supports the following attributes:

* `kernel_version` - (String) The minor version. Example: 3.1.9.
* `release_date` - (String) The time when the minor version was released.
* `expire_date` - (String) The maintenance expiration time of the version
