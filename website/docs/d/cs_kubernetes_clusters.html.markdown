---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_kubernetes_clusters"
sidebar_current: "docs-alicloud-datasource-cs-kubernetes-clusters"
description: |-
  Provides a list of Container Service Kubernetes Clusters to be used by the alicloud_cs_kubernetes_clusters resource.
---

# alicloud_cs_kubernetes_clusters

-> **DEPRECATED:** This data source has been deprecated since v1.276.0 and will be removed in a future release. Please use `alicloud_cs_clusters` instead.

This data source provides a list Container Service Kubernetes Clusters on Alibaba Cloud.

-> **NOTE:** Available since v1.34.0.

-> **NOTE:** From version 1.177.0+, We supported batch export of clusters' kube config information by `kube_config_file_prefix`.

## Example Usage

```terraform
# Declare the data source
data "alicloud_cs_kubernetes_clusters" "k8s_clusters" {
  name_regex              = "my-first-k8s"
  output_file             = "my-first-k8s-json"
  kube_config_file_prefix = "~/.kube/k8s"
}

output "output" {
  value = "${data.alicloud_cs_kubernetes_clusters.k8s_clusters.clusters}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) Cluster IDs to filter.
* `name_regex` - (Optional, String) A regex string to filter results by cluster name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Boolean, false by default, only `id` and `name` are exported. Set to true if more details are needed, e.g., `master_disk_category`, `slb_internet_enabled`, `connections`. See full list in attributes.
* `kube_config_file_prefix` - (Optional, Deprecated from v1.243.0, String) The path prefix of kube config. You could store kube config in a specified directory by specifying this field, like `~/.kube/k8s`, then it will be named with `~/.kube/k8s-clusterID-kubeconfig`. From version 1.243.0, `kube_config` will not export `kube_config` if this field is not set. Please use the attribute [`output_file`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_cluster_credential#output_file) of new DataSource `alicloud_cs_cluster_credential` to replace it.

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
* `availability_zone` - (String) The ID of availability zone.
* `key_name` - (String) The keypair of ssh login cluster node, you have to create it first.
* `worker_numbers` - (List) The ECS instance node number in the current container cluster.
* `vswitch_ids` - (List) The ID of VSwitches where the current cluster is located.
* `vpc_id` - (String) The ID of VPC where the current cluster is located.
* `slb_internet_enabled` - (Bool) Whether internet load balancer for API Server is created
* `security_group_id` - (String) The ID of security group where the current cluster worker node is located.
* `image_id` - (String) The ID of node image.
* `nat_gateway_id` - (String) The ID of nat gateway used to launch kubernetes cluster.
* `master_instance_types` - (List) The instance type of master node.
* `worker_instance_types` - (List) The instance type of worker node.
* `master_disk_category` - (String) The system disk category of master node.
* `master_disk_size` - (Int) The system disk size of master node.
* `worker_disk_category` - (String) The system disk category of worker node.
* `worker_disk_size` - (Int) The system disk size of worker node.
* `worker_data_disk_category` - (String) The data disk size of worker node.
* `worker_data_disk_size` - (Int) The data disk category of worker node.
* `master_nodes` - List of cluster master nodes. It contains several attributes to `Block Nodes`.
* `worker_nodes` - List of cluster worker nodes. It contains several attributes to `Block Nodes`.
* `connections` - A list of kubernetes cluster connection information.
* `node_cidr_mask` - (Int) The network mask used on pods for each node.
* `log_config` - A list of one element containing information about the associated log store.
* `master_instance_charge_type` - (String) Master payment type.
* `worker_period` - (Int) Worker payment period.
* `worker_period_unit` - (String) Worker payment period unit.
* `master_auto_renew` - (Bool) Whether to enable master payment auto-renew
* `master_auto_renew_period` - (Int) Master payment auto-renew period.
* `worker_instance_charge_type` - (String) Worker payment type
* `worker_auto_renew` - (Bool) Whether to enable worker payment auto-renew.
* `worker_auto_renew_period` - (Int) Worker payment auto-renew period
* `service_cidr` - (String) The CIDR block for the service network.
* `master_period` - (Int) Master payment period.
* `master_period_unit` - (String) Master payment period unit.
* `pod_cidr` - (String) The CIDR block for the pod network.
* `cluster_network_type` - (String) The cluster network type.

---

### `clusters-master_nodes`

The master_nodes supports the following attributes:

* `id` - (String) ID of the node.
* `name` - (String) Node name.
* `private_ip` - (String) The private IP address of node.

---

### `clusters-worker_nodes`

The worker_nodes supports the following attributes:

* `id` - (String) ID of the node.
* `name` - (String) Node name.
* `private_ip` - (String) The private IP address of node.

---

### `clusters-connections`

The connections supports the following attributes:

* `api_server_internet` - (String) API Server Internet endpoint.
* `api_server_intranet` - (String) API Server Intranet endpoint.
* `master_public_ip` - (String) Master node SSH IP address.
* `service_domain` - (String) Service Access Domain.

---

### `clusters-log_config`

The log_config supports the following attributes:

* `type` - (String) Type of collecting logs.
* `project` - (String) Log Service project name.
