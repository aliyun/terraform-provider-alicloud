---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_clusters"
sidebar_current: "docs-alicloud-datasource-polardb-clusters"
description: |-
    Provides a collection of PolarDB clusters according to the specified filters.
---

# alicloud_polardb_clusters

The `alicloud_polardb_clusters` data source provides a collection of PolarDB clusters available in Alibaba Cloud account.
Filters support regular expression for the cluster description, searches by tags, and other filters which are listed below.

-> **NOTE:** Available since v1.66.0+.

-> **NOTE:** The data source calls `DescribeDBClusterEndpoints` for each matched cluster to fill `connection_string` and `port`, so the RAM user must be granted the `polardb:DescribeDBClusterEndpoints` action in addition to `polardb:DescribeDBClusters`. If that endpoint query fails with a permission, throttling, network or other service error, the whole data source query fails instead of returning empty values. Only a cluster that really has no private endpoint keeps both attributes empty.

## Example Usage

```terraform
data "alicloud_polardb_node_classes" "this" {
  db_type    = "MySQL"
  db_version = "8.0"
  pay_type   = "PostPaid"
  category   = "Normal"
}

locals {
  node_classes = data.alicloud_polardb_node_classes.this.classes[0].supported_engines[0].available_resources
  # Prefer the general-purpose x4 family so the example does not depend on a
  # particular node class being orderable in the selected zone.
  x4_node_classes = [
    for item in local.node_classes : item.db_node_class
    if can(regex("^polar\\.mysql\\.x4\\.", item.db_node_class))
  ]
}

resource "alicloud_vpc" "default" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_polardb_node_classes.this.classes[0].zone_id
  vswitch_name = "terraform-example"
}

resource "alicloud_polardb_cluster" "cluster" {
  db_type       = "MySQL"
  db_version    = "8.0"
  pay_type      = "PostPaid"
  db_node_count = "2"
  db_node_class = try(local.x4_node_classes[0], local.node_classes[0].db_node_class)
  vswitch_id    = alicloud_vswitch.default.id
  description   = "terraform-example"
}

data "alicloud_polardb_clusters" "polardb_clusters_ds" {
  description_regex = alicloud_polardb_cluster.cluster.description
  status            = "Running"
}

output "first_polardb_cluster_id" {
  value = data.alicloud_polardb_clusters.polardb_clusters_ds.clusters.0.id
}
```

## Argument Reference

The following arguments are supported:

* `description_regex` - (Optional, String) A regex string to filter results by cluster description.
* `ids` - (Optional, Computed, List) A list of PolarDB cluster IDs.
* `status` - (Optional, String) status of the cluster.
* `db_type` - (Optional, String) Database type. If no value is specified, all types are returned. Supported values:
  - `MySQL`: PolarDB for MySQL.
  - `PostgreSQL`: PolarDB for PostgreSQL.
  - `Oracle`: PolarDB for Oracle.
* `tags` - (Optional, Map, Available in v1.68.0+) A mapping of tags to assign to the resource.
      - Key: It can be up to 64 characters in length. It cannot begin with "aliyun", "acs:", "http://", or "https://". It cannot be a null string.
      - Value: It can be up to 128 characters in length. It cannot begin with "aliyun", "acs:", "http://", or "https://". It can be a null string.

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of RDS cluster IDs.
* `descriptions` - (List) A list of RDS cluster descriptions.
* `clusters` - A list of PolarDB clusters.

---

### `clusters`

The clusters supports the following attributes:

* `id` - (String) The ID of the PolarDB cluster.
* `description` - (String) The description of the PolarDB cluster.
* `charge_type` - (String) Billing method. Value options: `PostPaid` for Pay-As-You-Go and `PrePaid` for subscription.
* `network_type` - (String) The DBClusterNetworkType of the PolarDB cluster.
* `region_id` - (String) Region ID the cluster belongs to.
* `zone_id` - (String) The ZoneId of the PolarDB cluster.
* `expire_time` - (String) Expiration time. Pay-As-You-Go clusters never expire.
* `expired` - (String) The expired of the PolarDB cluster.
* `status` - (String) Status of the cluster.
* `engine` - (String) The database engine of the cluster, example: POLARDB.
* `db_type` - (String) Database type. Supported values:
  - `MySQL`: PolarDB for MySQL.
  - `PostgreSQL`: PolarDB for PostgreSQL.
  - `Oracle`: PolarDB for Oracle.
* `db_version` - (String) The DBVersion of the PolarDB cluster.
* `lock_mode` - (String) The LockMode of the PolarDB cluster.
* `delete_lock` - (Int) The DeleteLock of the PolarDB cluster.
* `create_time` - (String) The CreateTime of the PolarDB cluster.
* `vpc_id` - (String) ID of the VPC the cluster belongs to.
* `db_node_number` - (Int) The DBNodeNumber of the PolarDB cluster.
* `db_node_class` - (String) The DBNodeClass of the PolarDB cluster.
* `storage_used` - (Int) The StorageUsed of the PolarDB cluster.
* `connection_string` - (String) The private connection string of the cluster endpoint. When the cluster endpoint has no private address, the private address of the primary endpoint is returned. It is empty when the cluster has no private address.
* `port` - (String) The port of the private connection string returned in `connection_string`.
* `db_nodes` - The DBNodes of the PolarDB cluster.

---

### `clusters-db_nodes`

The db_nodes supports the following attributes:

* `db_node_class` - (String) The `db_node_class` of the `db_nodes`.
* `max_iops` - (Int) The `max_iops` of the `db_nodes`.
* `region_id` - (String) The `region_id` of the `db_nodes`.
* `db_node_role` - (String) The `db_node_role` of the `db_nodes`.
* `max_connections` - (Int) The `max_connections` of the `db_nodes`.
* `zone_id` - (String) The `zone_id` of the `db_nodes`.
* `db_node_status` - (String) The `db_node_status` of the `db_nodes`.
* `db_node_id` - (String) The `db_node_id` of the `db_nodes`.
* `create_time` - (String) The `create_time` of the `db_nodes`.
