---
subcategory: "Elastic Block Storage (EBS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ebs_dedicated_block_storage_clusters"
sidebar_current: "docs-alicloud-datasource-ebs-dedicated-block-storage-clusters"
description: |-
  Provides a list of Ebs Dedicated Block Storage Cluster owned by an Alibaba Cloud account.
---

# alicloud_ebs_dedicated_block_storage_clusters

This data source provides Ebs Dedicated Block Storage Cluster available to the user.

-> **NOTE:** Available since v1.196.0.

## Example Usage

```terraform
data "alicloud_ebs_dedicated_block_storage_clusters" "default" {
  ids        = ["example_id"]
  name_regex = alicloud_ebs_dedicated_block_storage_cluster.default.name
}

output "alicloud_ebs_dedicated_block_storage_cluster_example_id" {
  value = data.alicloud_ebs_dedicated_block_storage_clusters.default.clusters.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Dedicated Block Storage Cluster IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Dedicated Block Storage Cluster IDs.
* `names` - (List) A list of name of Dedicated Block Storage Clusters.
* `clusters` - A list of Dedicated Block Storage Cluster Entries.

---

### `clusters`

The clusters supports the following attributes:

* `id` - (String) The first ID of the Dedicated Block Storage Cluster.
* `available_capacity` - (String) The available capacity of the dedicated block storage cluster. Unit: GiB.
* `category` - (String) The type of cloud disk that can be created by a dedicated block storage cluster.
* `create_time` - (String) The creation time of the resource
* `dedicated_block_storage_cluster_id` - (String) The first ID of the resource
* `dedicated_block_storage_cluster_name` - (String) The name of the resource
* `delivery_capacity` - (String) Capacity to be delivered in GB.
* `description` - (String) The description of the dedicated block storage cluster.
* `expired_time` - (String) The expiration time of the dedicated block storage cluster, in the Unix timestamp format, in seconds.
* `performance_level` - (String) Cloud disk performance level, possible values: `PL0`, `PL1`, `PL2` and `PL3`. Only valid in SupportedCategory = `cloud_essd`.
* `resource_group_id` - (String) The ID of the resource group
* `status` - (String) The status of the resource
* `supported_category` - (String) This parameter is not supported.
* `total_capacity` - (String) The total capacity of the dedicated block storage cluster. Unit: GiB.
* `type` - (String) The dedicated block storage cluster performance type. Possible values:-Standard: Basic type. This type of dedicated block storage cluster can create an ESSD PL0 cloud disk.-Premium: performance type. This type of dedicated block storage cluster can create an ESSD PL1 cloud disk.
* `used_capacity` - (String) The used (created disk) capacity of the current cluster, in GB
* `zone_id` - (String) The zone ID  of the resource
