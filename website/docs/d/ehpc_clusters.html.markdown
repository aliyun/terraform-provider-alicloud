---
subcategory: "Elastic High Performance Computing (Ehpc)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ehpc_clusters"
sidebar_current: "docs-alicloud-datasource-ehpc-clusters"
description: |-
  Provides a list of Ehpc Clusters to the user.
---

# alicloud_ehpc_clusters

This data source provides the Ehpc Clusters of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.173.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ehpc_clusters" "ids" {
  ids = ["example_id"]
}
output "ehpc_cluster_id_1" {
  value = data.alicloud_ehpc_clusters.ids.clusters.0.id
}

data "alicloud_ehpc_clusters" "nameRegex" {
  name_regex = "^my-Cluster"
}
output "ehpc_cluster_id_2" {
  value = data.alicloud_ehpc_clusters.nameRegex.clusters.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Cluster IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Cluster name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `creating`, `exception`, `initing`, `releasing`, `running`, `stopped`, `uninit`.
  * `uninit`: The cluster is not initialized.
  * `creating`: The cluster is being created.
  * `initing`: Accepted by the current Provider, but does not match clusters whose API status is `init`.
  * `running`: The cluster is running.
  * `exception`: The cluster encounters an exception.
  * `releasing`: The cluster is being released.

  -> **NOTE:** The `ListClusters` API returns `init` for a cluster that is being initialized. The current Provider accepts only `initing` and compares it literally with the API response. Therefore, no supported `status` value currently selects initializing clusters.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Cluster names.
* `clusters` - A list of Ehpc Clusters.

---

### `clusters`

The clusters supports the following attributes:

* `account_type` - (String) The server type of the account.
* `client_version` - (String) The version number of the client used by the cluster.
* `cluster_id` - (String) The id of E-HPC Cluster.
* `cluster_name` - (String) The name of E-HPC cluster.
* `compute_count` - (Int) The number of compute nodes in the cluster.
* `compute_instance_type` - (String) Cluster compute node specifications.
* `create_time` - (String) The creation time of the resource.
* `deploy_mode` - (String) Cluster deployment mode. Possible values:
  - Standard: separate deployment of account nodes, scheduling nodes, login nodes, and compute nodes.
  - Advanced:HA mode deployment.
  - Simple: the account node and the scheduling node are deployed on one node, and the login node and the compute node are deployed separately.
  - Tiny: account nodes, scheduling nodes, and login nodes are deployed on one node, and compute nodes are deployed separately.
  - OneBox: account node, scheduling node, login node and compute node are deployed on one node.
* `description` - (String) The description of E-HPC cluster.
* `ha_enable` - (Bool) Whether to turn on high availability. > If high availability is enabled, each control role in the cluster will use two primary and secondary instances.
* `id` - (String) The ID of the Cluster.
* `image_id` - (String) The ID of the Image.
* `image_owner_alias` - (String) The type of the image.
* `login_count` - (Int) The number of cluster login nodes. Only configuration 1 is supported.
* `login_instance_type` - (String) Cluster login node specifications.
* `manager_instance_type` - (String) The instance type of manager nodes.
* `os_tag` - (String) The image tag of the operating system.
* `remote_directory` - (String) Mount the remote directory of the shared storage.
* `scc_cluster_id` - (String) The SccCluster ID used by the cluster. If the cluster is not an SCC model, it is empty.
* `scheduler_type` - (String) Dispatch server type.
* `security_group_id` - (String) The ID of the security group.
* `status` - (String) The status of the resource.
* `volume_id` - (String) The ID of the NAS instance. Currently, you cannot automatically create an Alibaba Cloud NAS instance.
* `volume_mountpoint` - (String) The mount target of the file system. Mount targets cannot be automatically created for NAS file systems.
* `volume_protocol` - (String) The type of the protocol that is used by the file system.
* `volume_type` - (String) The type of the network shared storage. Valid value: `NAS`.
* `vpc_id` - (String) The ID of the VPC network.
* `vswitch_id` - (String) The vswitch id.
* `manager_count` - (Int) The number of control nodes.
* `application` - A list of clustered applications.
* `zone_id` - (String) The available zone ID.
* `post_install_script` - List of post-installation scripts.

---

### `clusters-application`

The application supports the following attributes:

* `tag` - (String) Application Tags.

---

### `clusters-post_install_script`

The post_install_script supports the following attributes:

* `url` - (String) The download path of the script.
* `args` - (String) The parameters of the script.
