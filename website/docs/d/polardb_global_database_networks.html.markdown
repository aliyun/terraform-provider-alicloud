---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_global_database_networks"
description: |-
  Provides a list of PolarDB Global Database Networks to the user.
---

# alicloud_polardb_global_database_networks

This data source provides the PolarDB Global Database Networks of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.181.0+.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_polardb_node_classes" "this" {
  db_type    = "MySQL"
  db_version = "8.0"
  pay_type   = "PostPaid"
  category   = "Normal"
}

locals {
  gdn_node_class = "polar.mysql.x4.medium"
  gdn_node_class_zones = [
    for class in data.alicloud_polardb_node_classes.this.classes : class.zone_id if contains(
      flatten([
        for engine in class.supported_engines : [
          for node in engine.available_resources : node.db_node_class
        ]
      ]),
      local.gdn_node_class
    )
  ]
}

resource "alicloud_vpc" "default" {
  vpc_name   = "terraform-example"
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = local.gdn_node_class_zones[0]
  vswitch_name = "terraform-example"
}

resource "alicloud_polardb_cluster" "cluster" {
  db_type       = "MySQL"
  db_version    = "8.0"
  pay_type      = "PostPaid"
  db_node_count = "2"
  db_node_class = local.gdn_node_class
  vswitch_id    = alicloud_vswitch.default.id
}

resource "alicloud_polardb_global_database_network" "default" {
  db_cluster_id = alicloud_polardb_cluster.cluster.id
  description   = alicloud_polardb_cluster.cluster.id
  gdn_version   = "1.0"
}
data "alicloud_polardb_global_database_networks" "ids" {
  ids = [alicloud_polardb_global_database_network.default.id]
}
output "polardb_global_database_network_id_1" {
  value = data.alicloud_polardb_global_database_networks.ids.networks.0.id
}

data "alicloud_polardb_global_database_networks" "description" {
  description = alicloud_polardb_global_database_network.default.description
}
output "polardb_global_database_network_id_2" {
  value = data.alicloud_polardb_global_database_networks.description.networks.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Global Database Network IDs.
* `gdn_id` - (Optional, String)  The ID of the Global Database Network.
* `db_cluster_id` - (Optional, String) The ID of the cluster.
* `description` - (Optional, String) The description of the Global Database Network.
* `status` - (Optional, String) The status of the Global Database Network. Valid values:
  - `creating`: The Global Database Network is being created.
  - `active`: The Global Database Network is running.
  - `deleting`: The Global Database Network is being deleted.
  - `locked`: The Global Database Network is locked. If the Global Database Network is locked, you cannot perform operations on clusters in the Global Database Network.
  - `removing_member`: The secondary cluster is being removed from the Global Database Network.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `networks` - A list of PolarDB Global Database Networks.

---

### `networks`

The networks supports the following attributes:

* `id` - (String) The ID of the Global Database Network.
* `gdn_id` - (String) The ID of the Global Database Network.
* `description` - (String) The description of the Global Database Network.
* `gdn_version` - (String, Available since v2.8.0) The version of the Global Database Network.
* `db_type` - (String) The type of the database engine. Only MySQL is supported.
* `db_version` - (String) The version number of the database engine. Only the 8.0 version is supported.
* `create_time` - (String) The time when the Global Database Network was created. The time is in the YYYY-MM-DDThh:mm:ssZ format. The time is displayed in UTC.
* `status` - (String) The status of the Global Database Network.
* `db_clusters` - The details of each cluster in the Global Database Network.

---

### `networks-db_clusters`

The db_clusters supports the following attributes:

* `db_cluster_id` - (String) The ID of the PolarDB cluster.
* `role` - (String) The role of the cluster.
* `region_id` - (String) The region ID of the cluster.

## Timeouts

The `timeouts` block allows you to specify the timeout for certain actions:

* `read` - (Defaults to 5 minutes, Available since v2.8.0) Used when querying Global Database Networks. The configured budget covers list pagination and detail reads; each stage uses only the remaining budget.
