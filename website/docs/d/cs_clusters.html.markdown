---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_clusters"
sidebar_current: "docs-alicloud-datasource-cs-clusters"
description: |-
  Provides a list of Ack Cluster owned by an Alibaba Cloud account.
---

# alicloud_cs_clusters

This data source provides Ack Cluster available to the user.[What is Cluster](https://next.api.alibabacloud.com/document/CS/2015-12-15/CreateCluster)

-> **NOTE:** Available since v1.269.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example"
}

variable "zone_1" {
  default = "cn-hangzhou-k"
}

variable "zone_2" {
  default = "cn-hangzhou-g"
}

variable "vsw1_cidr" {
  default = "10.1.0.0/24"
}

variable "vsw2_cidr" {
  default = "10.1.1.0/24"
}

variable "container_cidr" {
  default = "172.17.3.0/24"
}

variable "service_cidr" {
  default = "172.17.2.0/24"
}

resource "alicloud_vpc" "default" {
  cidr_block = "10.0.0.0/8"
}

resource "alicloud_security_group" "default" {
  vpc_id              = alicloud_vpc.default.id
  security_group_name = "tf-example-security-group"
  security_group_type = "normal"
}


resource "alicloud_vswitch" "default0" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = var.vsw1_cidr
  zone_id    = var.zone_1
}

resource "alicloud_vswitch" "default1" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = var.zone_2
  cidr_block = var.vsw2_cidr
}

resource "alicloud_cs_managed_kubernetes" "default" {
  pod_cidr          = var.container_cidr
  vswitch_ids       = ["${alicloud_vswitch.default0.id}", "${alicloud_vswitch.default1.id}"]
  service_cidr      = var.service_cidr
  security_group_id = alicloud_security_group.default.id
  cluster_spec      = "ack.pro.small"
}

data "alicloud_cs_clusters" "default" {
  ids            = ["${alicloud_cs_managed_kubernetes.default.id}"]
  name_regex     = alicloud_cs_managed_kubernetes.default.name
  enable_details = true
}

output "alicloud_cs_managed_kubernetes_example_id" {
  value = data.alicloud_cs_clusters.default.clusters.0.id
}

output "alicloud_cs_managed_kubernetes_example_api_server_internet" {
  value = data.alicloud_cs_clusters.default.clusters.0.connections.0.api_server_internet
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Optional, String) The cluster ID.
* `cluster_name` - (Optional, String) Custom cluster name.
* `cluster_spec` - (Optional, String) The specification of the clusters to query. Valid values:
  - `ack.standard`: ACK Basic clusters.
  - `ack.pro.small`: ACK Pro clusters.
  - `ack.pro.xlarge`: ACK Pro Provisioned Control Plane (Pro XL).
  - `ack.pro.2xlarge`: ACK Pro Provisioned Control Plane (Pro 2XL).
  - `ack.pro.4xlarge`: ACK Pro Provisioned Control Plane (Pro 4XL).

  ACK Pro Provisioned Control Plane (Pro XL/2XL/4XL) tiers pre-allocate and dedicate control plane resources to ensure consistently high API concurrency and pod scheduling performance, making them suitable for AI training/inference, ultra-large-scale clusters, and mission-critical workloads. For details, see [Cluster management fees](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/product-overview/cluster-management-fee) and [ACK Pro Provisioned Control Plane](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/user-guide/ack-pro-provisioned-control-plane).
* `cluster_type` - (Optional, String) The type of the clusters to query. Valid values:
  - `Kubernetes`: ACK dedicated clusters.
  - `ManagedKubernetes`: ACK managed clusters. ACK managed clusters include ACK Basic clusters, ACK Pro clusters, ACK Serverless Basic clusters, ACK Serverless Pro clusters, ACK Edge Basic clusters, ACK Edge Pro clusters, and ACK Lingjun Pro clusters.
  - `ExternalKubernetes`: registered clusters.
* `profile` - (Optional, String) The subtype of the clusters to query. Valid values:
  - `Default`: ACK managed clusters. ACK managed clusters include ACK Basic clusters and ACK Pro clusters.
  - `Edge`: ACK Edge clusters. ACK Edge clusters include ACK Edge Basic clusters and ACK Edge Pro clusters.
  - `Serverless`: ACK Serverless clusters. ACK Serverless clusters include ACK Serverless Basic clusters and ACK Serverless Pro clusters.
  - `Lingjun`: ACK Lingjun Pro clusters.
* `ids` - (Optional, Computed, List) A list of Cluster IDs.
* `name_regex` - (Optional, String) A regex string to filter results by cluster name.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Cluster IDs.
* `names` - (List) A list of name of Clusters.
* `clusters` - A list of Cluster Entries.

---

### `clusters`

The clusters supports the following attributes:

* `auto_mode` - Intelligent managed mode configuration.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `cluster_domain` - (String) The local domain name of the cluster.
* `cluster_id` - (String) The cluster ID.
* `cluster_name` - (String) Custom cluster name.
* `cluster_spec` - (String) The cluster specification.
* `cluster_type` - (String) The cluster type.
* `connections` - (Available since v2.3.0)

  -> **NOTE:** This field is only available when `enable_details` is `true`. The connection information of the cluster.

* `current_version` - (String) The current version of the cluster.
* `deletion_protection` - (Bool) Cluster deletion protection prevents accidental deletion of the cluster through the console or API.
* `ip_stack` - (String) The IP protocol stack of the cluster.
* `maintenance_window` - Cluster maintenance window.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `node_cidr_mask` - (String) The number of IP addresses per node, determined by specifying the CIDR block of the network.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `operation_policy` - The automatic operations and maintenance policy for the cluster.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `pod_cidr` - (String) The CIDR block for the pod network.
* `profile` - (String) ACK managed cluster profile.
* `proxy_mode` - (String) kube-proxy proxy mode.
* `region_id` - (String) The region ID where the cluster is deployed.
* `resource_group_id` - (String) The resource group ID of the cluster.
* `security_group_id` - (String) The security group ID for the control plane.
* `service_cidr` - (String) The Service CIDR block.
* `state` - (String) Cluster operational status.
* `tags` - (Map) Cluster resource tags.
* `timezone` - (String) Cluster time zone.
* `vpc_id` - (String) The Virtual Private Cloud (VPC) used by the cluster.
* `vswitch_ids` - (List) Virtual switches for the cluster control plane.
* `id` - (String) The ID of the resource supplied above.

---

### `clusters-auto_mode`

The auto_mode supports the following attributes:

* `enabled` - (Bool) Specifies whether to enable the intelligent managed mode.

---

### `clusters-connections`

The connections supports the following attributes:

* `api_server_internet` - (String) The public API Server endpoint of the cluster.
* `api_server_intranet` - (String) The internal API Server endpoint of the cluster.
* `master_public_ip` - (String) The public IP address of the master node.
* `service_domain` - (String) The service domain of the cluster.

---

### `clusters-maintenance_window`

The maintenance_window supports the following attributes:

* `duration` - (String) The duration of the maintenance window.
* `enable` - (Bool) Indicates whether to enable the maintenance window.
* `maintenance_time` - (String) Maintenance start time.
* `recurrence` - (String) The recurrence rule for the maintenance window, defined using RFC5545 Recurrence Rule syntax.
* `weekly_period` - (String) The maintenance cycle.

---

### `clusters-operation_policy`

The operation_policy supports the following attributes:

* `cluster_auto_upgrade` - Cluster automatic upgrade.

---

### `clusters-operation_policy-cluster_auto_upgrade`

The cluster_auto_upgrade supports the following attributes:

* `channel` - (String) Cluster automatic upgrade frequency.
* `enabled` - (Bool) Whether to enable cluster automatic upgrade.
