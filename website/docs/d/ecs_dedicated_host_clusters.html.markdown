---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_dedicated_host_clusters"
sidebar_current: "docs-alicloud-datasource-ecs-dedicated-host-clusters"
description: |-
  Provides a list of Ecs Dedicated Host Clusters to the user.
---

# alicloud_ecs_dedicated_host_clusters

This data source provides the Ecs Dedicated Host Clusters of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.146.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_dedicated_host_clusters" "ids" {
  ids = ["example_id"]
}
output "ecs_dedicated_host_cluster_id_1" {
  value = data.alicloud_ecs_dedicated_host_clusters.ids.clusters.0.id
}

data "alicloud_ecs_dedicated_host_clusters" "nameRegex" {
  name_regex = "^my-DedicatedHostCluster"
}
output "ecs_dedicated_host_cluster_id_2" {
  value = data.alicloud_ecs_dedicated_host_clusters.nameRegex.clusters.0.id
}

data "alicloud_ecs_dedicated_host_clusters" "zoneId" {
  zone_id = "example_value"
}
output "ecs_dedicated_host_cluster_id_3" {
  value = data.alicloud_ecs_dedicated_host_clusters.zoneId.clusters.0.id
}

data "alicloud_ecs_dedicated_host_clusters" "clusterName" {
  dedicated_host_cluster_name = "example_value"
}
output "ecs_dedicated_host_cluster_id_4" {
  value = data.alicloud_ecs_dedicated_host_clusters.clusterName.clusters.0.id
}

data "alicloud_ecs_dedicated_host_clusters" "clusterIds" {
  dedicated_host_cluster_ids = ["example_id"]
}
output "ecs_dedicated_host_cluster_id_5" {
  value = data.alicloud_ecs_dedicated_host_clusters.clusterIds.clusters.0.id
}

```

## Argument Reference

The following arguments are supported:

* `dedicated_host_cluster_ids` - (Optional, List) The IDs of dedicated host clusters.
* `dedicated_host_cluster_name` - (Optional, String) The name of the dedicated host cluster.
* `ids` - (Optional, Computed, List)  A list of Dedicated Host Cluster IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Dedicated Host Cluster name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `zone_id` - (Optional, String) The zone ID of the dedicated host cluster.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Dedicated Host Cluster names.
* `clusters` - A list of Ecs Dedicated Host Clusters.

---

### `clusters`

The clusters supports the following attributes:

* `dedicated_host_cluster_id` - (String) The ID of the dedicated host cluster.
* `dedicated_host_cluster_name` - (String) The name of the dedicated host cluster.
* `description` - (String) The description of the dedicated host cluster.
* `id` - (String) The ID of the Dedicated Host Cluster.
* `resource_group_id` - (String) The ID of the resource group to which the dedicated host cluster belongs.
* `zone_id` - (String) The zone ID of the dedicated host cluster.
* `tags` - (Map) A mapping of tags to assign to the resource.
* `dedicated_host_ids` - (List) The IDs of dedicated hosts in the dedicated host cluster.
* `dedicated_host_cluster_capacity` - The capacity of the dedicated host cluster.

---

### `clusters-dedicated_host_cluster_capacity`

The dedicated_host_cluster_capacity supports the following attributes:

* `available_memory` - (Int) The available memory size. Unit: `GiB`.
* `available_vcpus` - (Int) The number of available vCPUs.
* `total_memory` - (Int) The total memory size. Unit: `GiB`.
* `total_vcpus` - (Int) The total number of vCPUs.
* `local_storage_capacities` - The local storage.

---

### `clusters-dedicated_host_cluster_capacity-local_storage_capacities`

The local_storage_capacities supports the following attributes:

* `available_disk` - (Int) The available capacity of the local disk. Unit: `GiB`.
* `data_disk_category` - (String) The category of the data disk. Valid values:`cloud`, `cloud_efficiency`, `cloud_ssd`, `ephemeral_ssd`, `cloud_essd`.
* `total_disk` - (Int) The total capacity of the local disk. Unit: `GiB`.
