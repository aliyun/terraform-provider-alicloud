---
subcategory: "EDAS"
layout: "alicloud"
page_title: "Alicloud: alicloud_edas_clusters"
sidebar_current: "docs-alicloud-datasource-edas-clusters"
description: |-
    Provides a list of EDAS clusters available to the user.
---

# alicloud_edas_clusters

This data source provides a list of EDAS clusters in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.82.0+.

## Example Usage

```terraform
data "alicloud_edas_clusters" "clusters" {
  logical_region_id = "cn-shenzhen:xxx"
  ids               = ["addfs-dfsasd"]
  output_file       = "clusters.txt"
}

output "first_cluster_name" {
  value = data.alicloud_alikafka_consumer_groups.clusters.clusters.0.cluster_name
}
```

## Argument Reference

The following arguments are supported:

* `logical_region_id` - (Required, String) ID of the namespace in EDAS.
* `ids` - (Optional, Computed, List) An ids string to filter results by the cluster id.
* `name_regex` - (Optional, String) A regex string to filter results by the cluster name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `ids` - (List) A list of cluster IDs.
* `names` - (List) A list of cluster names.
* `clusters` - A list of clusters.

---

### `clusters`

The clusters supports the following attributes:

* `cluster_id` - (String) The ID of the cluster that you want to create the application.
* `cluster_name` - (String) The name of the cluster.
* `cluster_type` - (Int) The type of the cluster, Valid values: `1`: Swarm cluster. 2: ECS cluster. 3: Kubernetes cluster.
* `create_time` - (Int) Cluster's creation time.
* `update_time` - (Int) The time when the cluster was last updated.
* `cpu` - (Int) The total number of CPUs in the cluster.
* `cpu_used` - (Int) The number of used CPUs in the cluster.
* `mem` - (Int) The total amount of memory in the cluser. Unit: MB.
* `mem_used` - (Int) The amount of used memory in the cluser. Unit: MB.
* `network_mode` - (Int) The network type of the cluster. Valid values: `1`: classic network. 2: VPC.
* `node_num` - (Int) The number of the Elastic Compute Service (ECS) instances that are deployed to the cluster.
* `vpc_id` - (String) The ID of the Virtual Private Cloud (VPC) for the cluster.
* `region_id` - (String) The ID of the namespace the application belongs to.
