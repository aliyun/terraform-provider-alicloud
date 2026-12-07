---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_serverless_kubernetes_clusters"
sidebar_current: "docs-alicloud-datasource-cs-serverless-kubernetes-clusters"
description: |-
  Provides a list of Container Service Serverless Kubernetes Clusters to be used by the alicloud_cs_serverless_kubernetes_clusters resource.
---

# alicloud_cs_serverless_kubernetes_clusters

-> **DEPRECATED:** This data source has been deprecated since v1.276.0 and will be removed in a future release. Please use `alicloud_cs_clusters` instead.

This data source provides a list Container Service Serverless Kubernetes Clusters on Alibaba Cloud.

-> **NOTE:** Available since v1.58.0

-> **NOTE:** From version v1.177.0+, We supported batch export of clusters' kube config information by `kube_config_file_prefix`.

## Example Usage

```terraform
# Declare the data source
data "alicloud_cs_serverless_kubernetes_clusters" "k8s_clusters" {
  name_regex              = "my-first-k8s"
  output_file             = "my-first-k8s-json"
  kube_config_file_prefix = "~/.kube/serverless"
}

output "output" {
  value = "${data.alicloud_cs_serverless_kubernetes_clusters.k8s_clusters.clusters}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) Cluster IDs to filter.
* `name_regex` - (Optional, String) A regex string to filter results by cluster name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Boolean, false by default, only `id` and `name` are exported. Set to true if more details are needed, e.g.,  `deletion_protection`, `connections`. See full list in attributes.
* `kube_config_file_prefix` - (Optional, Deprecated from v1.243.0, String) The path prefix of kube config. You could store kube config in a specified directory by specifying this field, like `~/.kube/serverless`, then it will be named with `~/.kube/serverless-clusterID-kubeconfig`. From version 1.243.0, `kube_config` will not export `kube_config` if this field is not set. Please use the attribute [`output_file`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_cluster_credential#output_file) of new DataSource `alicloud_cs_cluster_credential` to replace it

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of matched Kubernetes clusters' ids.
* `names` - (List) A list of matched Kubernetes clusters' names.
* `clusters` - A list of matched Kubernetes clusters.

---

### `clusters`

The clusters supports the following attributes:

* `id` - (String) The ID of the container cluster.
* `name` - (String) The name of the container cluster.
* `vswitch_id` - (String) The ID of vSwitch where the current cluster is located.
* `vpc_id` - (String) The ID of VPC where the current cluster is located.
* `security_group_id` - (String) The ID of security group where the current cluster  is located.
* `nat_gateway_id` - (String) The ID of nat gateway used to launch kubernetes cluster.
* `deletion_protection` - (Bool) Whether the cluster support delete protection.
* `connections` - A list of serverless cluster connection information.
* `tags` - (Map) A map of tags assigned to the kubernetes cluster.
* `endpoint_public_access_enabled` - (Bool) Whether to create internet eip for API Server.

---

### `clusters-connections`

The connections supports the following attributes:

* `api_server_internet` - (String) API Server Internet endpoint.
* `api_server_intranet` - (String) API Server Intranet endpoint.
* `master_public_ip` - (String) Master node SSH IP address.
