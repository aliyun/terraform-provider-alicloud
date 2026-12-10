---
subcategory: "Microservice Engine (MSE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_mse_clusters"
sidebar_current: "docs-alicloud-resource-mse-clusters"
description: |-
    Provides a collection of MSE Clusters to the specified filters.
---

# alicloud_mse_clusters

This data source provides a list of MSE Clusters in an Alibaba Cloud account according to the specified filters.

-> **NOTE:** Available since v1.94.0.

## Example Usage

```terraform
# Create resource
data "alicloud_zones" "example" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.17.3.0/24"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = "terraform-example"
  cidr_block   = "172.17.3.0/24"
  vpc_id       = alicloud_vpc.example.id
  zone_id      = data.alicloud_zones.example.zones.0.id
}

resource "alicloud_mse_cluster" "example" {
  cluster_specification = "MSE_SC_1_2_60_c"
  cluster_type          = "Nacos-Ans"
  cluster_version       = "NACOS_2_0_0"
  instance_count        = 3
  net_type              = "privatenet"
  pub_network_flow      = "1"
  connection_type       = "slb"
  cluster_alias_name    = "terraform-example"
  mse_version           = "mse_pro"
  vswitch_id            = alicloud_vswitch.example.id
  vpc_id                = alicloud_vpc.example.id
}

# Declare the data source
data "alicloud_mse_clusters" "example" {
  enable_details = "true"
  ids            = [alicloud_mse_cluster.example.id]
  status         = "INIT_SUCCESS"
  name_regex     = alicloud_mse_cluster.example.cluster_alias_name
}

output "instance_id" {
  value = data.alicloud_mse_clusters.example.clusters.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of MSE Cluster ids. It is formatted to `<instance_id>`
* `name_regex` - (Optional, String) A regex string to filter the results by the cluster alias name.
* `cluster_alias_name` - (Optional, String) The alias name of MSE Cluster.
* `status` - (Optional, String) The status of MSE Cluster. Valid: `DESTROY_FAILED`, `DESTROY_ING`, `DESTROY_SUCCESS`, `INIT_FAILED`, `INIT_ING`, `INIT_SUCCESS`, `INIT_TIME_OUT`, `RESTART_FAILED`, `RESTART_ING`, `RESTART_SUCCESS`, `SCALE_FAILED`, `SCALE_ING`, `SCALE_SUCCESS` Valid values: `DESTROY_FAILED`, `DESTROY_ING`, `DESTROY_SUCCESS`, `INIT_FAILED`, `INIT_ING`, `INIT_SUCCESS`, `INIT_TIME_OUT`, `RESTART_FAILED`, `RESTART_ING`, `RESTART_SUCCESS`, `SCALE_FAILED`, `SCALE_ING`, `SCALE_SUCCESS`.
* `request_pars` - (Optional, String) The extended request parameters. The JSON format is supported.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` -  (List) A list of MSE Cluster ids.
* `names` -  (List) A list of MSE Cluster names.
* `clusters` - A list of MSE Clusters.

---

### `clusters`

The clusters supports the following attributes:

* `id` - (String) ID of the MSE Cluster.
* `app_version` - (String) The version of app.
* `cluster_id` - (String) ID of the MSE Cluster.
* `cluster_name` - (String) ID of the OOS Executions.
* `cluster_type` - (String) The type of MSE Cluster.
* `instance_id` - (String) ID of the MSE Cluster.
* `internet_address` - (String) The address of public network.
* `internet_domain` - (String) The domain of public network.
* `intranet_address` - (String) The address of private network.
* `intranet_domain` - (String) The domain of private network.
* `instance_models` - The list of instance nodes.
* `status` - (String) The status of MSE Cluster.
* `acl_id` - (String) The id of acl.
* `cpu` - (Int) The num of cpu.
* `health_status` - (String) The health status of MSE Cluster.
* `init_cost_time` - (Int) Time-consuming to create.
* `instance_count` - (Int) The count of instance.
* `internet_port` - (String) The port of public network.
* `intranet_port` - (String) The port of private network.
* `memory_capacity` - (Int) The memory size.
* `pay_info` - (String) The type of payment.
* `pub_network_flow` - (String) The public network bandwidth.

---

### `clusters-instance_models`

The instance_models supports the following attributes:

* `health_status` - (String) The health status of the instance.
* `vip` - (String) The virtual IP address of the instance node.
* `internet_ip` - (String) The public IP address.
* `single_tunnel_vip` - (String) The single-thread IP address.
* `pod_name` - (String) The name of the pod.
* `role` - (String) The role.
* `ip` - (String) The IP address of the instance.
* `instance_type` - (String) The type of the instance node.
