---
subcategory: "HSM"
layout: "alicloud"
page_title: "Alicloud: alicloud_hsm_clusters"
description: |-
  Provides a list of HSM clusters in one region according to the specified filters.
---

# alicloud_hsm_clusters

This data source provides a list of HSM (Hardware Security Module, also known as CipherHub / 数据加密服务) clusters available in the current region of an Alicloud account.

-> **NOTE:** Available since v2.7.0. The HSM control-plane APIs use API version 2023-11-13.

## Example Usage

```terraform
data "alicloud_hsm_clusters" "default" {
  ids = ["cls-example-1", "cls-example-2"]
}

output "cluster_ids" {
  value = data.alicloud_hsm_clusters.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of cluster ids to filter by. Empty means all clusters in the region.
* `output_file` - (Optional, String) The name of the file that saves the collection of clusters after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - The ID of the data source. It is a hash of the matched cluster ids.
* `ids` - The list of matched cluster ids, sorted by cluster id.
* `clusters` - The list of matched clusters, sorted by cluster id. Each element contains the following attributes:
  - `cluster_id` - The id of the cluster.
  - `cluster_name` - The name of the cluster.
  - `status` - The status of the cluster: `NEW`, `INITIALIZED`, `DELETED`, `SYNCHRONIZING` or `TO_DELETE`.
  - `create_time` - The creation time of the cluster in milliseconds since the epoch.
  - `region_id` - The region the cluster belongs to.
  - `vpc_id` - The id of the VPC the cluster is deployed in.
  - `device_type` - The device type of the cluster's instances.
  - `cluster_mode` - The mode of the cluster.
  - `size` - The size of the cluster.
  - `kms_instance_id` - The id of the KMS instance the cluster is bound to.
  - `cert_managed` - Whether the cluster certificates are managed by KMS.
  - `entity_cert_expire_time` - The expiry time of the entity certificate.
  - `whitelist` - The IP whitelist of the cluster.
  - `zones` - The vSwitches and availability zones of the cluster. Each element contains `vswitch_id` and `zone_id`.
  - `instances` - The HSM instances deployed in the cluster. Each element contains `instance_id`, `node_id` and `master`.
