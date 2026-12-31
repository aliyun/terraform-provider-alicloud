---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_kubernetes_node_pool"
description: |-
  Provides a Alicloud Container Service for Kubernetes (ACK) Nodepool resource.
---

# alicloud_cs_kubernetes_node_pool

Provides a Container Service for Kubernetes (ACK) Nodepool resource.

This resource will help you to manage node pool in Kubernetes Cluster, see [What is kubernetes node pool](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/developer-reference/api-create-node-pools).

-> **NOTE:** Available since v1.97.0.

-> **NOTE:** From version 1.109.1, support managed node pools, but only for the professional managed clusters.

-> **NOTE:** From version 1.109.1, support remove node pool nodes.

-> **NOTE:** From version 1.111.0, support auto scaling node pool. For more information on how to use auto scaling node pools, see [Use Terraform to create an elastic node pool](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/developer-reference/api-create-node-pools). With auto-scaling is enabled, the nodes in the node pool will be labeled with `k8s.aliyun.com=true` to prevent system pods such as coredns, metrics-servers from being scheduled to elastic nodes, and to prevent node shrinkage from causing business abnormalities.

-> **NOTE:** ACK adds a new RamRole (AliyunCSManagedAutoScalerRole) for the permission control of the node pool with auto-scaling enabled. If you are using a node pool with auto scaling, please click [AliyunCSManagedAutoScalerRole](https://ram.console.aliyun.com/role/authorization?request=%7B%22Services%22%3A%5B%7B%22Service%22%3A%22CS%22%2C%22Roles%22%3A%5B%7B%22RoleName%22%3A%22AliyunCSManagedAutoScalerRole%22%2C%22TemplateId%22%3A%22AliyunCSManagedAutoScalerRole%22%7D%5D%7D%5D%2C%22ReturnUrl%22%3A%22https%3A%2F%2Fcs.console.aliyun.com%2F%22%7D) to complete the authorization.

-> **NOTE:** ACK adds a new RamRole（AliyunCSManagedNlcRole） for the permission control of the management node pool. If you use the management node pool, please click [AliyunCSManagedNlcRole](https://ram.console.aliyun.com/role/authorization?spm=5176.2020520152.0.0.387f16ddEOZxMv&request=%7B%22Services%22%3A%5B%7B%22Service%22%3A%22CS%22%2C%22Roles%22%3A%5B%7B%22RoleName%22%3A%22AliyunCSManagedNlcRole%22%2C%22TemplateId%22%3A%22AliyunCSManagedNlcRole%22%7D%5D%7D%5D%2C%22ReturnUrl%22%3A%22https%3A%2F%2Fcs.console.aliyun.com%2F%22%7D) to complete the authorization.

-> **NOTE:** From version 1.123.1, supports the creation of a node pool of spot instance.

-> **NOTE:** It is recommended to create a cluster with zero worker nodes, and then use a node pool to manage the cluster nodes.

-> **NOTE:** From version 1.127.0, support for adding existing nodes to the node pool. In order to distinguish automatically created nodes, it is recommended that existing nodes be placed separately in a node pool for management.

-> **NOTE:** From version 1.149.0, support for specifying deploymentSet for node pools.

-> **NOTE:** From version 1.158.0, Support for specifying the desired size of nodes for the node pool, for more information, visit [Modify the expected number of nodes in a node pool](https://www.alibabacloud.com/help/en/doc-detail/160490.html#title-mpp-3jj-oo3)

-> **NOTE:** From version 1.166.0, Support configuring system disk encryption.

-> **NOTE:** From version 1.177.0+, Support `kms_encryption_context`, `rds_instances`, `system_disk_snapshot_policy_id` and `cpu_policy`, add spot strategy `SpotAsPriceGo` and `NoSpot`.

-> **NOTE:** From version 1.180.0+, Support worker nodes customized kubelet parameters by field `kubelet_configuration` and `rollout_policy`.

-> **NOTE:** From version 1.185.0+, Field `rollout_policy` will be deprecated and please use field `rolling_policy` instead.

For information about Container Service for Kubernetes (ACK) Nodepool and how to use it, see [What is Nodepool](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/developer-reference/api-create-node-pools).

-> **NOTE:** Available since v1.97.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cs_kubernetes_node_pool&exampleId=66279bbd-218c-c7d1-b075-cf3d0013a3536bfa116b&activeTab=example&spm=docs.r.cs_kubernetes_node_pool.0.66279bbd21&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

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

resource "random_integer" "default" {
  max = 99999
  min = 10000
}

variable "name" {
  default = "terraform-example"
}

data "alicloud_enhanced_nat_available_zones" "enhanced" {
}

data "alicloud_instance_types" "cloud_efficiency" {
  availability_zone    = data.alicloud_enhanced_nat_available_zones.enhanced.zones.0.zone_id
  cpu_core_count       = 4
  memory_size          = 8
  kubernetes_node_role = "Worker"
  system_disk_category = "cloud_efficiency"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}
resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  cidr_block   = "10.4.0.0/24"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = data.alicloud_enhanced_nat_available_zones.enhanced.zones.0.zone_id
}

resource "alicloud_cs_managed_kubernetes" "default" {
  name_prefix          = "terraform-example-${random_integer.default.result}"
  cluster_spec         = "ack.pro.small"
  vswitch_ids          = [alicloud_vswitch.default.id]
  new_nat_gateway      = true
  pod_cidr             = cidrsubnet("10.0.0.0/8", 8, 36)
  service_cidr         = cidrsubnet("172.16.0.0/16", 4, 7)
  slb_internet_enabled = true
  enable_rrsa          = true
}

resource "alicloud_key_pair" "default" {
  key_pair_name = "terraform-example-${random_integer.default.result}"
}

# The management node pool below needs both add-ons installed before it is
# created, so they are pinned to their minimum supported versions. Installing
# them here makes the example self-contained on a freshly created cluster.
resource "alicloud_cs_kubernetes_addon" "nlc" {
  cluster_id = alicloud_cs_managed_kubernetes.default.id
  name       = "node-lifecycle-controller"
  version    = "v2.3.13-b581b592"
}

resource "alicloud_cs_kubernetes_addon" "npd" {
  cluster_id = alicloud_cs_managed_kubernetes.default.id
  name       = "ack-node-problem-detector"
  version    = "1.2.41"
}

resource "alicloud_cs_kubernetes_node_pool" "default" {
  node_pool_name       = var.name
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  key_name             = alicloud_key_pair.default.key_pair_name
  // define with multi-labels by defining with labels blocks
  labels {
    key   = "test1"
    value = "nodepool"
  }
  labels {
    key   = "test2"
    value = "nodepool"
  }
  // define with multi-taints by defining with taints blocks
  taints {
    key    = "tf"
    effect = "NoSchedule"
    value  = "example"
  }
  taints {
    key    = "tf2"
    effect = "NoSchedule"
    value  = "example2"
  }
}

#The parameter `node_count` is deprecated from version 1.158.0. Please use the new parameter `desired_size` instead, you can update it as follows.
resource "alicloud_cs_kubernetes_node_pool" "desired_size" {
  node_pool_name       = "desired_size"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  key_name             = alicloud_key_pair.default.key_pair_name
  desired_size         = 0
}

# Create a managed node pool. If you need to enable maintenance window, you need to set the maintenance window in `alicloud_cs_managed_kubernetes`.
# The management features below require the node-lifecycle-controller add-on at version
# v2.3.13-b581b592 or later and the ack-node-problem-detector add-on at version 1.2.41 or later.
# The service validates the installed versions and rejects the request when an add-on is
# missing or too old, so install or upgrade them with alicloud_cs_kubernetes_addon first.
# alicloud_cs_kubernetes_addon.nlc and alicloud_cs_kubernetes_addon.npd above satisfy
# the requirement; the lifecycle precondition below references them so Terraform
# installs both add-ons before creating this pool.
resource "alicloud_cs_kubernetes_node_pool" "maintenance" {
  node_pool_name       = "maintenance"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40

  lifecycle {
    precondition {
      condition     = alicloud_cs_kubernetes_addon.nlc.id != "" && alicloud_cs_kubernetes_addon.npd.id != ""
      error_message = "Install the node-lifecycle-controller and ack-node-problem-detector add-ons before creating this management node pool."
    }
  }

  # only key_name is supported in the management node pool
  key_name = alicloud_key_pair.default.key_pair_name

  # you need to specify the number of nodes in the node pool, which can be zero
  desired_size = 1

  # management node pool configuration.
  management {
    enable = true
    # Setting auto_repair to false suspends automatic repair without clearing
    # auto_repair_policy: the policy id is retained and only stops taking effect,
    # so claiming or listing the policy no longer reports this node pool.
    # Turning auto_repair back on makes the retained policy take effect again.
    auto_repair = true
    auto_repair_policy {
      # The builtin policies are r-repair-sys-comp-failure (restart the node when
      # needed) and r-repair-sys-comp-failure-without-reboots. They replace the
      # deprecated restart_node switch: auto_repair_policy_id =
      # "r-repair-sys-comp-failure" is equivalent to restart_node = true, and
      # "r-repair-sys-comp-failure-without-reboots" to restart_node = false.
      auto_repair_policy_id = "r-repair-sys-comp-failure"
    }
    auto_upgrade = true
    auto_upgrade_policy {
      auto_upgrade_kubelet = true
      auto_upgrade_runtime = true
    }
    auto_vul_fix = true
    auto_vul_fix_policy {
      vul_level    = "asap"
      restart_node = true
    }
    max_unavailable = 1
  }

  # Enable with automatic scaling node pool configuration.
  # With auto-scaling is enabled, the nodes in the node pool will be labeled with `k8s.aliyun.com=true` to prevent system pods such as coredns, metrics-servers from being scheduled to elastic nodes, and to prevent node shrinkage from causing business abnormalities.
  #  scaling_config {
  #    min_size = 1
  #    max_size = 10
  #    type     = "cpu"
  #  }
}

#Create a node pool with spot instance.
resource "alicloud_cs_kubernetes_node_pool" "spot_instance" {
  node_pool_name       = "spot_instance"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id, data.alicloud_instance_types.cloud_efficiency.instance_types.1.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  key_name             = alicloud_key_pair.default.key_pair_name

  # you need to specify the number of nodes in the node pool, which can be 0
  desired_size = 1

  # spot config
  spot_strategy = "SpotWithPriceLimit"
  spot_price_limit {
    instance_type = data.alicloud_instance_types.cloud_efficiency.instance_types.0.id
    # Different instance types have different price caps
    price_limit = "0.70"
  }
  // define with multi-spot_price_limit by defining with spot_price_limit blocks
  spot_price_limit {
    instance_type = data.alicloud_instance_types.cloud_efficiency.instance_types.1.id
    price_limit   = "0.72"
  }
}


#Use Spot instances to create a node pool with auto-scaling enabled
resource "alicloud_cs_kubernetes_node_pool" "spot_auto_scaling" {
  node_pool_name       = "spot_auto_scaling"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  key_name             = alicloud_key_pair.default.key_pair_name

  # automatic scaling node pool configuration.
  scaling_config {
    min_size = 1
    max_size = 10
    type     = "spot"
  }
  # spot price config
  spot_strategy = "SpotWithPriceLimit"
  spot_price_limit {
    instance_type = data.alicloud_instance_types.cloud_efficiency.instance_types.0.id
    price_limit   = "0.70"
  }
}

#Create a `PrePaid` node pool.
resource "alicloud_cs_kubernetes_node_pool" "prepaid_node" {
  node_pool_name       = "prepaid_node"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  key_name             = alicloud_key_pair.default.key_pair_name
  # use PrePaid
  instance_charge_type = "PrePaid"
  period               = 1
  period_unit          = "Month"
  auto_renew           = true
  auto_renew_period    = 1

  # open cloud monitor
  install_cloud_monitor = true
}

##Create a node pool with customized kubelet parameters
resource "alicloud_cs_kubernetes_node_pool" "customized_kubelet" {
  node_pool_name       = "customized_kubelet"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_efficiency.instance_types.0.id]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  instance_charge_type = "PostPaid"
  desired_size         = 0

  # kubelet configuration parameters
  kubelet_configuration {
    registry_pull_qps     = 10
    registry_burst        = 5
    event_record_qps      = 10
    event_burst           = 5
    serialize_image_pulls = true
    eviction_hard = {
      "memory.available"  = "1024Mi"
      "nodefs.available"  = "10%"
      "nodefs.inodesFree" = "5%"
      "imagefs.available" = "10%"
    }
    system_reserved = {
      "cpu"               = "1"
      "memory"            = "1Gi"
      "ephemeral-storage" = "10Gi"
    }
    kube_reserved = {
      "cpu"    = "500m"
      "memory" = "1Gi"
    }
    container_log_max_size  = "200Mi"
    container_log_max_files = 3
    max_pods                = 100
    read_only_port          = 0
    allowed_unsafe_sysctls  = ["net.ipv4.route.min_pmtu"]
  }

  # containerd configuration parameters
  containerd_config {
    max_concurrent_downloads    = 10
    ignore_image_defined_volume = "true"
    limit_core                  = "10"
    limit_no_file               = "1024"
    limit_mem_lock              = "65536"

    # Each string follows the format: "registry=mirror1[&override_path],mirror2[&override_path],..."
    registry_mirrors = [
      "docker.io=https://registry.cn-hangzhou.aliyuncs.com,https://mirror2.example.com&override_path",
      "gcr.io=https://gcr-mirror.example.com&override_path"
    ]

    insecure_registries = ["registry.example.com", "192.168.1.1:5000"]
  }

  # rolling policy: works when updating
  rolling_policy {
    max_parallelism = 1
  }
}
```

## Create a node pool with node components

```terraform
data "alicloud_instance_types" "cloud_essd" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  kubernetes_node_role = "Worker"
  system_disk_category = "cloud_essd"
  instance_type_family = "ecs.c7"
  sorted_by            = "Price"
}

# Query components available for a node pool before creation.
data "alicloud_cs_kubernetes_node_pool_components" "available" {
  cluster_id     = alicloud_cs_managed_kubernetes.default.id
  nodepool_type  = "ess"
  instance_types = [data.alicloud_instance_types.cloud_essd.instance_types.0.id]
  image_type     = "AliyunLinux4ContainerOptimized"
}

resource "alicloud_cs_kubernetes_node_pool" "with_node_components" {
  node_pool_name       = "with_node_components"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_types       = [data.alicloud_instance_types.cloud_essd.instance_types.0.id]
  system_disk_category = "cloud_essd"
  system_disk_size     = 40
  image_type           = "AliyunLinux4ContainerOptimized"
  desired_size         = 1

  node_components {
    name    = data.alicloud_cs_kubernetes_node_pool_components.available.components[0].name
    version = data.alicloud_cs_kubernetes_node_pool_components.available.components[0].version

    config {
      custom_config = jsonencode({
        cacheSizeGB = 16
      })
    }
  }
}
```

NodePool with resource_pool_options (private pool):

Create Target mode private pools with `alicloud_ecs_capacity_reservation` and `alicloud_ecs_elasticity_assurance`, then reference them in the node pool via `resource_pool_options`. To use a private pool, the node pool must specify `instance_types` that include the private pool's instance type, and its vSwitch must be in the same zone as the private pool.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cs_kubernetes_node_pool&exampleId=3fbf422e-4652-b0a9-429d-81a4b1071e7ad5019e74&activeTab=example&spm=docs.r.cs_kubernetes_node_pool.1.3fbf422e46&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tf-example-resource-pool-options"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_instance_types" "cloud_essd" {
  availability_zone    = data.alicloud_zones.default.zones.0.id
  kubernetes_node_role = "Worker"
  system_disk_category = "cloud_essd"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  cidr_block = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  zone_id    = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_cs_managed_kubernetes" "default" {
  name_prefix          = var.name
  cluster_spec         = "ack.pro.small"
  vswitch_ids          = [alicloud_vswitch.default.id]
  new_nat_gateway      = true
  pod_cidr             = cidrsubnet("10.0.0.0/8", 8, 36)
  service_cidr         = cidrsubnet("172.16.0.0/16", 4, 7)
  slb_internet_enabled = true
}

# Target mode private pool generated by a capacity reservation service.
resource "alicloud_ecs_capacity_reservation" "default" {
  description               = var.name
  platform                  = "linux"
  capacity_reservation_name = var.name
  end_time_type             = "Unlimited"
  instance_amount           = 1
  instance_type             = data.alicloud_instance_types.cloud_essd.instance_types.0.id
  match_criteria            = "Target"
  zone_ids                  = [data.alicloud_zones.default.zones.0.id]
}

# Target mode private pool generated by an elasticity assurance service.
resource "alicloud_ecs_elasticity_assurance" "default" {
  instance_amount                     = 1
  description                         = var.name
  zone_ids                            = [data.alicloud_zones.default.zones.0.id]
  private_pool_options_name           = var.name
  period                              = 1
  private_pool_options_match_criteria = "Target"
  instance_type                       = [data.alicloud_instance_types.cloud_essd.instance_types.0.id]
  period_unit                         = "Month"
  assurance_times                     = "Unlimited"
}

# PrivatePoolFirst: prefer the specified private pool, and fall back to the public pool when it is unavailable.
resource "alicloud_cs_kubernetes_node_pool" "private_pool_first" {
  node_pool_name       = "${var.name}-first"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_charge_type = "PostPaid"
  system_disk_category = "cloud_essd"
  system_disk_size     = 120
  multi_az_policy      = "PRIORITY"
  desired_size         = 0
  instance_types       = [data.alicloud_instance_types.cloud_essd.instance_types.0.id]

  resource_pool_options {
    strategy         = "PrivatePoolFirst"
    private_pool_ids = [alicloud_ecs_capacity_reservation.default.id]
  }
}

# PrivatePoolOnly: use the specified private pools only; private_pool_ids is required.
resource "alicloud_cs_kubernetes_node_pool" "private_pool_only" {
  node_pool_name       = "${var.name}-only"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = [alicloud_vswitch.default.id]
  instance_charge_type = "PostPaid"
  system_disk_category = "cloud_essd"
  system_disk_size     = 120
  multi_az_policy      = "PRIORITY"
  desired_size         = 0
  instance_types       = [data.alicloud_instance_types.cloud_essd.instance_types.0.id]

  resource_pool_options {
    strategy = "PrivatePoolOnly"
    private_pool_ids = [
      alicloud_ecs_capacity_reservation.default.id,
      alicloud_ecs_elasticity_assurance.default.elasticity_assurance_id,
    ]
  }
}
```

ACK Auto Mode NodePool:

ACK nodepool with Auto Mode
Nodepools enable Auto Mode can only be created in Auto Mode clusters. An Auto Mode cluster automatically creates a Auto Mode node pool when creating cluster, which you can import using terraform import. You can also create a new Auto Mode node pool using the following code.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cs_kubernetes_node_pool&exampleId=c5601ff1-e32a-cd27-cd93-52aa3e24ae143cb018a1&activeTab=example&spm=docs.r.cs_kubernetes_node_pool.2.c5601ff1e3&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = var.region_id
}

variable "region_id" {
  type    = string
  default = "cn-hangzhou"
}

variable "cluster_spec" {
  type        = string
  description = "The cluster specifications of kubernetes cluster,which can be empty. Valid values:ack.standard : Standard managed clusters; ack.pro.small : Professional managed clusters."
  default     = "ack.pro.small"
}

variable "availability_zone" {
  description = "The availability zones of vswitches."
  default     = ["cn-hangzhou-i", "cn-hangzhou-j", "cn-hangzhou-k"]
}

variable "node_vswitch_ids" {
  description = "List of existing node vswitch ids for terway."
  type        = list(string)
  default     = []
}

variable "node_vswitch_cidrs" {
  description = "List of cidr blocks used to create several new vswitches when 'node_vswitch_ids' is not specified."
  type        = list(string)
  default     = ["172.16.0.0/23", "172.16.2.0/23", "172.16.4.0/23"]
}

variable "terway_vswitch_ids" {
  description = "List of existing pod vswitch ids for terway."
  type        = list(string)
  default     = []
}

variable "terway_vswitch_cidrs" {
  description = "List of cidr blocks used to create several new vswitches when 'terway_vswitch_ids' is not specified."
  type        = list(string)
  default     = ["172.16.208.0/20", "172.16.224.0/20", "172.16.240.0/20"]
}

variable "cluster_addons" {
  type = list(object({
    name     = string
    config   = optional(string)
    disabled = optional(bool, false)
  }))
  default = [
    { name = "metrics-server" },
    { name = "managed-coredns" },
    { name = "managed-security-inspector" },
    { name = "ack-cost-exporter" },
    {
      name   = "terway-controlplane"
      config = "{\"ENITrunking\":\"true\"}"
    },
    {
      name   = "terway-eniip"
      config = "{\"NetworkPolicy\":\"false\",\"ENITrunking\":\"true\",\"IPVlan\":\"false\"}"
    },
    { name = "csi-plugin" },
    { name = "managed-csiprovisioner" },
    {
      name   = "storage-operator"
      config = "{\"CnfsOssEnable\":\"false\",\"CnfsNasEnable\":\"false\"}"
    },
    {
      name   = "loongcollector"
      config = "{\"IngressDashboardEnabled\":\"true\"}"
    },
    {
      name   = "ack-node-problem-detector"
      config = "{\"sls_project_name\":\"\"}"
    },
    {
      name     = "nginx-ingress-controller"
      disabled = true
    },
    {
      name   = "alb-ingress-controller"
      config = "{\"albIngress\":{\"CreateDefaultALBConfig\":false}}"
    },
    {
      name   = "arms-prometheus"
      config = "{\"prometheusMode\":\"default\"}"
    },
    { name = "alicloud-monitor-controller" },
    { name = "managed-aliyun-acr-credential-helper" },
  ]
}

variable "k8s_name_prefix" {
  description = "The name prefix used to create managed kubernetes cluster."
  default     = "tf-ack-hangzhou"
}

locals {
  k8s_name_terway = substr(join("-", [var.k8s_name_prefix, "terway"]), 0, 63)
  new_vpc_name    = "tf-vpc-172-16"
  nodepool_name   = "default-nodepool"
}

resource "alicloud_vpc" "default" {
  vpc_name   = local.new_vpc_name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "vswitches" {
  count      = length(var.node_vswitch_ids) > 0 ? 0 : length(var.node_vswitch_cidrs)
  vpc_id     = alicloud_vpc.default.id
  cidr_block = element(var.node_vswitch_cidrs, count.index)
  zone_id    = element(var.availability_zone, count.index)
}

resource "alicloud_vswitch" "terway_vswitches" {
  count      = length(var.terway_vswitch_ids) > 0 ? 0 : length(var.terway_vswitch_cidrs)
  vpc_id     = alicloud_vpc.default.id
  cidr_block = element(var.terway_vswitch_cidrs, count.index)
  zone_id    = element(var.availability_zone, count.index)
}

resource "alicloud_cs_managed_kubernetes" "default" {
  name            = local.k8s_name_terway
  cluster_spec    = var.cluster_spec
  vswitch_ids     = split(",", join(",", alicloud_vswitch.vswitches.*.id))
  pod_vswitch_ids = split(",", join(",", alicloud_vswitch.terway_vswitches.*.id))
  new_nat_gateway = true
  # Auto Mode clusters are created with deletion protection enabled by default.
  # Disable it explicitly so the example can be destroyed cleanly.
  deletion_protection          = false
  service_cidr                 = "10.11.0.0/16"
  slb_internet_enabled         = true
  enable_rrsa                  = true
  control_plane_log_components = ["apiserver", "kcm", "scheduler", "ccm"]
  dynamic "addons" {
    for_each = var.cluster_addons
    content {
      name     = lookup(addons.value, "name", var.cluster_addons)
      config   = lookup(addons.value, "config", var.cluster_addons)
      disabled = lookup(addons.value, "disabled", var.cluster_addons)
    }
  }

  auto_mode {
    enabled = true
  }

  maintenance_window {
    duration         = "3h"
    weekly_period    = "Monday"
    enable           = true
    maintenance_time = "2025-07-07T00:00:00.000+08:00"
  }

  operation_policy {
    cluster_auto_upgrade {
      channel = "stable"
      enabled = true
    }
  }
}

# Auto Mode node pools are managed node pools: the service validates that the
# ack-node-problem-detector add-on is installed at 1.2.41 or later before the
# pool can be created, so it is installed explicitly with a pinned version and
# the pool lifecycle precondition references it to be installed first.
resource "alicloud_cs_kubernetes_addon" "npd" {
  cluster_id = alicloud_cs_managed_kubernetes.default.id
  name       = "ack-node-problem-detector"
  version    = "1.2.41"
}

resource "alicloud_cs_kubernetes_node_pool" "auto_mode_example" {
  node_pool_name = local.nodepool_name
  cluster_id     = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids    = split(",", join(",", alicloud_vswitch.vswitches.*.id))

  lifecycle {
    precondition {
      condition     = alicloud_cs_kubernetes_addon.npd.id != ""
      error_message = "Install the ack-node-problem-detector add-on before creating the Auto Mode node pool."
    }
  }

  auto_mode {
    enabled = true
  }

  # Configure modifiable parameters
  scaling_config {
    max_size = 50
    min_size = 0
  }

  # instance_types and instance_patterns are mutually exclusive - use only one of them
  instance_patterns {
    min_cpu_cores           = 4
    max_cpu_cores           = 16
    min_memory_size         = 8
    max_memory_size         = 32
    instance_family_level   = "EnterpriseLevel"
    instance_type_families  = ["ecs.u1", "ecs.g6", "ecs.c6", "ecs.r6", "ecs.g7", "ecs.c7", "ecs.r7", "ecs.g8i", "ecs.c8i", "ecs.r8i"]
    excluded_instance_types = ["ecs.c6t.*", "ecs.g6t.*", "ecs.t5.*", "ecs.t6.*", "ecs.vgn.*", "ecs.sgn.*"] # ACK not support instance families
    instance_categories     = ["General-purpose"]
    cpu_architectures       = ["X86"]
  }

  data_disks {
    size      = 120
    encrypted = "false"
    category  = "cloud_essd"
  }

  labels {
    key   = "example1"
    value = "nodepool"
  }
  labels {
    key   = "example2"
    value = "nodepool"
  }

  taints {
    key    = "tf"
    effect = "NoSchedule"
    value  = "example"
  }
  taints {
    key    = "tf2"
    effect = "NoSchedule"
    value  = "example2"
  }


  # Alternative: use instance_types instead of instance_patterns
  # instance_types = ["ecs.c6.large"]

  # Ignore service-side default values to prevent configuration drift.
  # In Auto Mode nodepools, the parameters in ignore_changes below are not supported and must not be specified. Please do not remove them from the ignore_changes list.
  lifecycle {
    ignore_changes = [
      management,
      install_cloud_monitor,
      cpu_policy,
      node_name_mode,
      runtime_name,
      runtime_version,
      unschedulable,
      user_data,
      pre_user_data,
      auto_renew,
      auto_renew_period,
      cis_enabled,
      compensate_with_on_demand,
      deployment_set_id,
      image_id,
      image_type,
      instance_charge_type,
      instance_metadata_options,
      internet_charge_type,
      internet_max_bandwidth_out,
      key_name,
      login_as_non_root,
      password,
      multi_az_policy,
      on_demand_base_capacity,
      on_demand_percentage_above_base_capacity,
      period,
      period_unit,
      platform,
      private_pool_options,
      resource_pool_options,
      ram_role_name,
      rds_instances,
      scaling_policy,
      security_group_id,
      security_group_ids,
      security_hardening_os,
      soc_enabled,
      spot_instance_pools,
      spot_instance_remedy,
      spot_price_limit,
      spot_strategy,
      system_disk_category,
      system_disk_categories,
      system_disk_size,
      system_disk_bursting_enabled,
      system_disk_performance_level,
      system_disk_encrypted,
      system_disk_kms_key,
      system_disk_snapshot_policy_id,
      system_disk_encrypt_algorithm,
      system_disk_provisioned_iops,
      tee_config,
    ]
  }
}

#Upgrade a node pool with upgrade_policy and rolling_policy
resource "alicloud_cs_kubernetes_node_pool" "upgrade_nodepool" {
  node_pool_name       = "upgrade_nodepool"
  cluster_id           = alicloud_cs_managed_kubernetes.default.id
  vswitch_ids          = split(",", join(",", alicloud_vswitch.vswitches.*.id))
  instance_types       = ["ecs.c6.xlarge"]
  system_disk_category = "cloud_efficiency"
  system_disk_size     = 40
  desired_size         = 2

  # Set initial runtime and image_id for the node pool
  runtime_name    = "containerd"
  runtime_version = "1.6.39"
  image_id        = "aliyun_3_x64_20G_container_optimized_alibase_20250629.vhd"

  # upgrade_policy configuration - This is a process parameter used during update
  # Note: Parameters in upgrade_policy (runtime, image_id, runtime_version) must match
  # the corresponding node pool configuration settings (runtime_name, image_id, runtime_version)
  # to ensure consistency during the upgrade process
  upgrade_policy {
    # IMPORTANT: image_id must match the node pool's image_id value
    image_id = "aliyun_3_x64_20G_container_optimized_alibase_20250629.vhd"

    # IMPORTANT: runtime must match the node pool's runtime_name value
    runtime = "containerd"

    # IMPORTANT: runtime_version must match the node pool's runtime_version value
    runtime_version = "1.6.39"

    # Kubernetes version to upgrade to, cannot be greater than the control plane version
    kubernetes_version = alicloud_cs_managed_kubernetes.default.version

    # Whether to use replacement disk upgrade
    use_replace = true
  }

  # rolling_policy configuration - Controls the rolling upgrade strategy
  # This parameter only applies during resource update
  rolling_policy {
    # Maximum number of nodes that can be unavailable during the rolling upgrade
    max_parallelism = 1

    # Batch interval in minutes between upgrading batches of nodes
    batch_interval = 1

    # Pause policy for the rolling upgrade process
    pause_policy = "NotPause"

    # Specific node names to be upgraded
    # node_names = []
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cs_kubernetes_node_pool&spm=docs.r.cs_kubernetes_node_pool.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_mode` - (Optional, ForceNew, Computed, Set, Available since v1.266.0) Whether to enable auto mode. When enabled, the system will automatically manage the node pool with optimized default configurations.

  -> **NOTE:** When `auto_mode` is enabled, many parameters will be automatically set to default values and cannot be modified. See `auto_mode.enable` below for details. See [`auto_mode`](#auto_mode) below.
* `auto_renew` - (Optional, Bool) Whether to enable automatic renewal for nodes in the node pool takes effect only when `instance_charge_type` is set to `PrePaid`. Defaults to `false`. Valid values:
  - `true`: Automatic renewal.
  - `false`: Do not renew automatically.
* `auto_renew_period` - (Optional, Int) The automatic renewal period of nodes in the node pool takes effect only when you select Prepaid and Automatic Renewal, and is a required value. When `PeriodUnit = Month`, the value range is {1, 2, 3, 6, 12}. Defaults to `1`.
* `cis_enabled` - (Optional, ForceNew, Deprecated since v1.223.1, Bool) Whether enable worker node to support cis security reinforcement, its valid value `true` or `false`. Default to `false` and apply to AliyunLinux series. Use `security_hardening_os` instead.
* `cluster_id` - (Required, ForceNew, String) The id of kubernetes cluster.
* `compensate_with_on_demand` - (Optional, Bool) Specifies whether to automatically create pay-as-you-go instances to meet the required number of ECS instances if preemptible instances cannot be created due to reasons such as cost or insufficient inventory. This parameter takes effect when you set `multi_az_policy` to `COST_OPTIMIZED`. Valid values: `true`: automatically creates pay-as-you-go instances to meet the required number of ECS instances if preemptible instances cannot be created. `false`: does not create pay-as-you-go instances to meet the required number of ECS instances if preemptible instances cannot be created.
* `cpu_policy` - (Optional, Computed, String) Node CPU management policies. Defaults to `none`. When the cluster version is 1.12.6 or later, the following two policies are supported:
  - `static`: allows pods with certain resource characteristics on the node to enhance its CPU affinity and exclusivity.
  - `none`: Enables the existing default CPU affinity scheme.
* `data_disks` - (Optional, List) Configure the data disk of the node in the node pool. See [`data_disks`](#data_disks) below.
* `deployment_set_id` - (Optional, ForceNew, String) The deployment set of node pool. Specify the deploymentSet to ensure that the nodes in the node pool can be distributed on different physical machines.
* `desired_size` - (Optional, String) Number of expected nodes in the node pool. This parameter conflicts with `instances`, `node_count`.
* `eflo_node_group` - (Optional, Set, Available since v1.252.0) Lingjun node pool configuration. See [`eflo_node_group`](#eflo_node_group) below.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `force_delete` - (Optional, Bool) Whether to force deletion.

  -> **NOTE:** This parameter only takes effect when deletion is triggered.

* `image_id` - (Optional, Computed, String) The custom image ID. The system-provided image is used by default.
* `image_type` - (Optional, Computed, String, Available since v1.236.0) The operating system image type and the `platform` parameter can be selected from the following values:
  - `AliyunLinux` : Alinux2 image.
  - `AliyunLinux3` : Alinux3 image.
  - `AliyunLinux3Arm64` : Alinux3 image ARM version.
  - `AliyunLinuxUEFI` : Alinux2 Image UEFI version.
  - `CentOS` : CentOS image.
  - `Windows` : Windows image.
  - `WindowsCore` : WindowsCore image.
  - `ContainerOS` : container-optimized image.
  - `AliyunLinuxSecurity` : Alinux security-hardened image.
  - `Ubuntu`: Ubuntu image.
  - `AliyunLinux3ContainerOptimized`: Alinux3 container-optimized image.
  - `Custom`：Custom image.
  - `AliyunLinux4ContainerOptimized`：Alinux4 container-optimized image.
  - `AliyunLinux4`: Alinux4 image.
  - `AliyunLinux4Arm64`: Alinux4 image ARM version.
  - `AliyunLinux4Security`: Alinux4 security-hardened image.
  - `AliyunLinux4ContainerOptimizedArm64`: Alinux4 container-optimized image ARM version.
* `install_cloud_monitor` - (Optional, Bool) Whether to install cloud monitoring on the ECS node. After installation, you can view the monitoring information of the created ECS instance in the cloud monitoring console and recommend enable it. Defaults to `true`. Valid values:
  - `true` : install cloud monitoring on the ECS node.
  - `false` : does not install cloud monitoring on the ECS node.
* `instance_charge_type` - (Optional, Computed, String) Node payment type. Valid values: `PostPaid`, `PrePaid`, default is `PostPaid`. If value is `PrePaid`, the arguments `period`, `period_unit`, `auto_renew` and `auto_renew_period` are required.

  -> **NOTE:** Deleting a node pool, scaling in a node pool, or removing nodes in a node pool does not automatically release the subscription (`PrePaid`) nodes. To release the subscription nodes, first convert them to pay-as-you-go nodes by following the instructions in [Switch from subscription to pay-as-you-go](https://help.aliyun.com/en/ecs/change-the-billing-method-of-an-instance-from-subscription-to-pay-as-you-go-1), and then release the instances in the ECS console.
* `instance_metadata_options` - (Optional, ForceNew, Computed, Set, Available since v1.266.0) ECS instance metadata access configuration. See [`instance_metadata_options`](#instance_metadata_options) below.
* `instance_patterns` - (Optional, List, Available since v1.266.0) Instance property configuration. See [`instance_patterns`](#instance_patterns) below.
* `instance_types` - (Optional, List) In the node instance specification list, you can select multiple instance specifications as alternatives. When each node is created, it will try to purchase from the first specification until it is created successfully. The final purchased instance specifications may vary with inventory changes.
* `internet_charge_type` - (Optional, String) The billing method for network usage. Valid values `PayByBandwidth` and `PayByTraffic`. Conflict with `eip_internet_charge_type`, EIP and public network IP can only choose one.
* `internet_max_bandwidth_out` - (Optional, Int) The maximum bandwidth of the public IP address of the node. The unit is Mbps(Mega bit per second). The value range is:\[1,100\]
* `key_name` - (Optional, String) The name of the key pair. When the node pool is a managed node pool, only `key_name` is supported.
* `kubelet_configuration` - (Optional, Set) Kubelet configuration parameters for worker nodes. See [`kubelet_configuration`](#kubelet_configuration) below. More information in [Kubelet Configuration](https://kubernetes.io/docs/reference/config-api/kubelet-config.v1beta1/). See [`kubelet_configuration`](#kubelet_configuration) below.
* `containerd_config` - (Optional, Set, Available since v1.288.0) Containerd configuration parameters for worker nodes.

  -> **NOTE:** Setting `containerd_config` at creation time takes effect through an extra node_config update call issued after the node pool has been created. Removing the whole `containerd_config` block clears all custom containerd configuration on the cloud side (the API uses full-replacement semantics); an empty block is equivalent to omitting the parameter. See [`containerd_config`](#containerd_config) below.
* `labels` - (Optional, List) A List of Kubernetes labels to assign to the nodes . Only labels that are applied with the ACK API are managed by this argument. Detailed below. More information in [Labels](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/). See [`labels`](#labels) below.
* `login_as_non_root` - (Optional, ForceNew, Bool) Whether the ECS instance is logged on as a ecs-user user. Valid value: `true` and `false`.
* `management` - (Optional, Computed, Set) Managed node pool configuration. See [`management`](#management) below.
* `multi_az_policy` - (Optional, Computed, String) The scaling policy for ECS instances in a multi-zone scaling group. Valid value: `PRIORITY`, `COST_OPTIMIZED` and `BALANCE`. `PRIORITY`: scales the capacity according to the virtual switches you define (VSwitchIds.N). When an ECS instance cannot be created in the zone where the higher-priority vSwitch is located, the next-priority vSwitch is automatically used to create an ECS instance. `COST_OPTIMIZED`: try to create by vCPU unit price from low to high. When the scaling configuration is configured with multiple instances of preemptible billing, preemptible instances are created first. You can continue to use the `CompensateWithOnDemand` parameter to specify whether to automatically try to create a preemptible instance by paying for it. It takes effect only when the scaling configuration has multi-instance specifications or preemptible instances. `BALANCE`: distributes ECS instances evenly among the multi-zone specified by the scaling group. If the zones become unbalanced due to insufficient inventory, you can use the API [RebalanceInstances](~~ 71516 ~~) to balance resources. Valid values: `PRIORITY`, `COST_OPTIMIZED`, `BALANCE`.
* `node_components` - (Optional, List, Available since v2.8.0) Node components to install in the node pool. See [`node_components`](#node_components) below.

  -> **NOTE:** Node component operations apply to all nodes in the node pool. Adding, updating, or removing a component calls the corresponding node component API. Configuring `config` for the `kubelet` or `containerd` component conflicts with `kubelet_configuration` or `containerd_config`, respectively.
* `node_name_mode` - (Optional, ForceNew, Computed, String) Each node name consists of a prefix, its private network IP, and a suffix, separated by commas. The input format is `customized,,ip,`.
  - The prefix and suffix can be composed of one or more parts separated by '.', each part can use lowercase letters, numbers and '-', and the beginning and end of the node name must be lowercase letters and numbers.
  - The node IP address is the complete private IP address of the node.
  - For example, if the string `customized,aliyun,ip,com` is passed in (where `customized` and `ip` are fixed strings, `aliyun` is the prefix, and `com` is the suffix), the name of the node is `aliyun192.168.xxx.xxxcom`.
* `node_pool_name` - (Optional, Computed, String) The name of node pool.
* `on_demand_base_capacity` - (Optional, String) The minimum number of pay-as-you-go instances that must be kept in the scaling group. Valid values: `0` to `1000`. If the number of pay-as-you-go instances is less than the value of this parameter, Auto Scaling preferably creates pay-as-you-go instances.
* `on_demand_percentage_above_base_capacity` - (Optional, String) The percentage of pay-as-you-go instances among the extra instances that exceed the number specified by `on_demand_base_capacity`. Valid values: `0` to `100`.
* `password` - (Optional, Sensitive, String) The password of ssh login. You have to specify one of `password` and `key_name` fields. The password rule is 8 to 30 characters and contains at least three items (upper and lower case letters, numbers, and special symbols). This parameter conflicts with `key_name`, `kms_encrypted_password`.
* `period` - (Optional, Int) Node payment period. Its valid value is one of {1, 2, 3, 6, 12}.
* `period_unit` - (Optional, String) Node payment period unit, valid value: `Month`. Default is `Month`. Valid values: `Month`.
* `platform` - (Optional, Computed, Deprecated since v1.145.0, String) Operating system release, using `image_type` instead. Valid values: `CentOS`, `AliyunLinux`, `Windows`, `WindowsCore`.
* `pre_user_data` - (Optional, String, Available since v1.232.0) Node pre custom data, base64-encoded, the script executed before the node is initialized.
* `private_pool_options` - (Optional, Set) Private node pool configuration. See [`private_pool_options`](#private_pool_options) below.
* `resource_pool_options` - (Optional, List, Available since v1.292.0) The resource pool and resource pool strategy used when launching instances. See [`resource_pool_options`](#resource_pool_options) below. It conflicts with `private_pool_options`.

  -> **NOTE:** `resource_pool_options` only takes effect when creating PostPaid (pay-as-you-go) instances, and it cannot be set together with `private_pool_options.private_pool_options_match_criteria` and `private_pool_options.private_pool_options_id`.
* `ram_role_name` - (Optional, ForceNew, Computed, String, Available since v1.242.0) The name of the Worker RAM role.
* If it is empty, the default Worker RAM role created in the cluster will be used.
* If the specified RAM role is not empty, the specified RAM role must be a **Common Service role**, and its **trusted service** configuration must be **cloud server**. For more information, see [Create a common service role](https://help.aliyun.com/document_detail/116800.html). If the specified RAM role is not the default Worker RAM role created in the cluster, the role name cannot start with `KubernetesMasterRole-` or `KubernetesWorkerRole-`.

  -> **NOTE:**  This parameter is only supported for ACK-managed clusters of 1.22 or later versions.

* `rds_instances` - (Optional, List) The list of RDS instances.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group
* `rolling_policy` - (Optional, Set) Rotary configuration. See [`rolling_policy`](#rolling_policy) below.

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.

* `runtime_name` - (Optional, Computed, String) The runtime name of containers. If not set, the cluster runtime will be used as the node pool runtime. If you select another container runtime, see [Comparison of Docker, containerd, and Sandboxed-Container](https://www.alibabacloud.com/help/doc-detail/160313.htm).
* `runtime_version` - (Optional, Computed, String) The runtime version of containers. If not set, the cluster runtime will be used as the node pool runtime.
* `scaling_config` - (Optional, Computed, Set) Automatic scaling configuration. See [`scaling_config`](#scaling_config) below. This parameter conflicts with `instances`, `node_count`.
* `scaling_policy` - (Optional, Computed, String) Scaling group mode. Defaults to `release`. Valid values:
  - `release`: in the standard mode, scaling is performed by creating and releasing ECS instances based on the usage of the application resource value.
  - `recycle`: in the speed mode, scaling is performed through creation, shutdown, and startup to increase the speed of scaling again (computing resources are not charged during shutdown, only storage fees are charged, except for local disk models).
* `security_group_id` - (Optional, ForceNew, Computed, Deprecated since v1.145.0, String) The security group ID of the node pool. This field has been replaced by `security_group_ids`, please use the `security_group_ids` field instead.
* `security_group_ids` - (Optional, ForceNew, Computed, Set) Multiple security groups can be configured for a node pool. If both `security_group_ids` and `security_group_id` are configured, `security_group_ids` takes effect. This field cannot be modified.
* `security_hardening_os` - (Optional, ForceNew, Bool) Alibaba Cloud OS security reinforcement. Defaults to `false`. Valid values:
  -`true`: enable Alibaba Cloud OS security reinforcement.
  -`false`: does not enable Alibaba Cloud OS security reinforcement.
* `soc_enabled` - (Optional, ForceNew, Bool) Whether enable worker node to support soc security reinforcement, its valid value `true` or `false`. Default to `false` and apply to AliyunLinux series. See [SOC Reinforcement](https://help.aliyun.com/document_detail/196148.html).

  -> **NOTE:**  It is forbidden to set both `security_hardening_os` and `soc_enabled` to `true` at the same time.

* `spot_instance_pools` - (Optional, Int) The number of instance types that are available. Auto Scaling creates preemptible instances of multiple instance types that are available at the lowest cost. Valid values: `1` to `10`.
* `spot_instance_remedy` - (Optional, Bool) Specifies whether to supplement preemptible instances when the number of preemptible instances drops below the specified minimum number. If you set the value to true, Auto Scaling attempts to create a new preemptible instance when the system notifies that an existing preemptible instance is about to be reclaimed. Valid values: `true`: enables the supplementation of preemptible instances. `false`: disables the supplementation of preemptible instances.
* `spot_price_limit` - (Optional, List) The current single preemptible instance type market price range configuration. See [`spot_price_limit`](#spot_price_limit) below.
* `spot_strategy` - (Optional, Computed, String) The preemptible instance type. Valid values:
  - `NoSpot` : Non-preemptible instance.
  - `SpotWithPriceLimit` : Set the upper limit of the preemptible instance price.
  - `SpotAsPriceGo` : The system automatically bids, following the actual price of the current market.
* `system_disk_bursting_enabled` - (Optional, Bool) Specifies whether to enable the burst feature for system disks. Valid values:`true`: enables the burst feature. `false`: disables the burst feature. This parameter is supported only when `system_disk_category` is set to `cloud_auto`.
* `system_disk_categories` - (Optional, Computed, List) The multi-disk categories of the system disk. When a high-priority disk type cannot be used, Auto Scaling automatically tries to create a system disk with the next priority disk category. Valid values see `system_disk_category`.
* `system_disk_category` - (Optional, Computed, String) The category of the system disk for nodes. Defaults to `cloud_efficiency`. Valid values:
  - `cloud`: basic disk.
  - `cloud_efficiency`: ultra disk.
  - `cloud_ssd`: standard SSD.
  - `cloud_essd`: ESSD.
  - `cloud_auto`: ESSD AutoPL disk.
  - `cloud_essd_entry`: ESSD Entry disk.
  - `cloud_essd_xc0`: ESSD XC0 disk.
* `system_disk_encrypt_algorithm` - (Optional, String) The encryption algorithm used by the system disk. Value range: aes-256. Valid values: `aes-256`.
* `system_disk_encrypted` - (Optional, Bool) Whether to encrypt the system disk. Value range: `true`: encryption. `false`: Do not encrypt.
* `system_disk_kms_key` - (Optional, String) The ID of the KMS key used by the system disk.
* `system_disk_performance_level` - (Optional, String) The system disk performance of the node takes effect only for the ESSD disk.
  - `PL0`: maximum random read/write IOPS 10000 for a single disk.
  - `PL1`: maximum random read/write IOPS 50000 for a single disk.
  - `PL2`: highest random read/write IOPS 100000 for a single disk.
  - `PL3`: maximum random read/write IOPS 1 million for a single disk.
* `system_disk_provisioned_iops` - (Optional, Int) The predefined IOPS of a system disk. Valid values: `0` to min{50,000, 1,000 × Capacity - Baseline IOPS}. Baseline IOPS = min{1,800 + 50 × Capacity, 50,000}. This parameter is supported only when `system_disk_category` is set to `cloud_auto`.
* `system_disk_size` - (Optional, Int) The size of the system disk. Unit: GiB. The value of this parameter must be at least 1 and greater than or equal to the image size. Defaults to `40` or the size of the image, whichever is larger.
  - Basic disk: 20 to 500.
  - `ESSD` (cloud_essd): The valid values vary based on the performance level of the ESSD. PL0 ESSD: 1 to 2048. PL1 ESSD: 20 to 2048. PL2 ESSD: 461 to 2048. PL3 ESSD: 1261 to 2048.
  - ESSD AutoPL disk (cloud_auto): 1 to 2048.
  - Other disk categories: 20 to 2048.
* `system_disk_snapshot_policy_id` - (Optional, String) The ID of the automatic snapshot policy used by the system disk.
* `tags` - (Optional, Map) Add tags only for ECS instances. The maximum length of the tag key is 128 characters. The tag key and value cannot start with aliyun or acs:, or contain https:// or http://.
* `taints` - (Optional, List) A List of Kubernetes taints to assign to the nodes. Detailed below. More information in [Taints and Toleration](https://kubernetes.io/docs/concepts/scheduling-eviction/taint-and-toleration/). See [`taints`](#taints) below.
* `tee_config` - (Optional, ForceNew, Computed, Set) The configuration about confidential computing for the cluster. See [`tee_config`](#tee_config) below.
* `type` - (Optional, ForceNew, Computed, String, Available since v1.252.0) Node pool type, value range:
  -`ess`: common node pool (including hosting function and auto scaling function).
  -`lingjun`: Lingjun node pool.
* `unschedulable` - (Optional, Bool) Whether the node after expansion can be scheduled.
* `update_nodes` - (Optional, Bool) Synchronously update node labels and taints.

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.

* `upgrade_policy` - (Optional, Set, Available since v1.269.0) Configuration block for node pool upgrade operations. This is a transient parameter that triggers node pool upgrades when specified. Once the upgrade completes, this block should be removed from your configuration to prevent unintended re-upgrades on subsequent applies. See [`upgrade_policy`](#upgrade_policy) below.

  -> **NOTE:** This parameter only applies during resource update.

* `user_data` - (Optional, String) The custom data of the node, which is a script in cloud-init format and runs after the node joins the cluster. The value can be the script itself or its Base64-encoded form, and the provider encodes the value automatically when it is not valid Base64. The size is subject to the UserData length limit of the node pool. For example, `IyEvYmluL2Jhc2gKCmVjaG8gInRoaXMgaXMgYW4gZXhhbXBsZSI=` is a Base64-encoded shell script.
* `vswitch_ids` - (Optional, List) The vswitches used by node pool workers.

* `kms_encrypted_password` - (Optional, Sensitive, String, Available since v1.177.0) An KMS encrypts password used to a cs kubernetes. You have to specify one of `password` `key_name` `kms_encrypted_password` fields.
* `kms_encryption_context` - (Optional, Map, Available since v1.177.0) An KMS encryption context used to decrypt `kms_encrypted_password` before creating or updating a cs kubernetes with `kms_encrypted_password`. See [Encryption Context](https://www.alibabacloud.com/help/doc-detail/42975.htm). It is valid when `kms_encrypted_password` is set.
* `format_disk` - (Optional, Computed, Bool, Available since v1.127.0) After you select this check box, if data disks have been attached to the specified ECS instances and the file system of the last data disk is uninitialized, the system automatically formats the last data disk to ext4 and mounts the data disk to /var/lib/docker and /var/lib/kubelet. The original data on the disk will be cleared. Make sure that you back up data in advance. If no data disk is mounted on the ECS instance, no new data disk will be purchased. Default is `false`.
* `instances` - (Optional, List, Available since v1.127.0) The instance list. Add existing nodes under the same cluster VPC to the node pool. This parameter conflicts with `node_count`, `scaling_config`, `desired_size`.
* `node_count` - (Optional, Deprecated, Int) The worker node number of the node pool. From version 1.111.0, `node_count` is not required. This parameter conflicts with `instances`, `desired_size`.
* `keep_instance_name` - (Optional, Computed, Bool, Available since v1.127.0) Add an existing instance to the node pool, whether to keep the original instance name. It is recommended to set to `true`.

The following arguments will be discarded. Please use new fields as soon as possible:

* `name` - (Deprecated since v1.219.0, String). Field `name` has been deprecated from provider version 1.219.0. New field `node_pool_name` instead.

---

### `auto_mode`

The auto_mode supports the following:

* `enabled` - (Optional, ForceNew, Bool) Whether to enable auto mode. Valid values:
  - `true`: enables Smart Managed Configuration.
  - `false`: disables Smart Managed Configuration.

  -> **NOTE:** When `auto_mode.enable` is set to `true`, the system will automatically manage the node pool with optimized default configurations. **All parameters except the following can be specified or modified:**

**Parameters That Can Be Specified or Modified:**

* `scaling_config.max_size`: default `50`, can be specified during creation and modified afterward
* `scaling_config.min_size`: default `0`, can be specified during creation and modified afterward
* `instance_types`: can be specified during creation and modified afterward.

  -> **NOTE:** `instance_types` and `instance_patterns` are mutually exclusive - you can only specify one of them.
* `instance_patterns`: has default instance specification configuration (4-16 CPU cores, 8-32GB memory, etc.), can be specified during creation and modified afterward.

  -> **NOTE:** `instance_patterns` and `instance_types` are mutually exclusive - you can only specify one of them.
* `data_disks`: can be specified during creation and modified afterward. If not specified during creation, default data disk configuration will be used (120GB size, supports cloud_auto, cloud_essd, cloud_ssd types). When specified, can configure `size`, `category`, `categories`, `performance_level`, `provisioned_iops`, `bursting_enabled`
* `resource_group_id`: can be specified during creation and modified afterward
* `vswitch_ids`: can be modified during creation and modified afterward
* `tags`: can be modified during creation and modified afterward
* `labels`: can be specified during creation and modified afterward (in Node Kubernetes Config)
* `taints`: can be specified during creation and modified afterward (in Node Kubernetes Config)

**All Other Parameters:**

All other parameters (including but not limited to `management`, `scaling_config.enable`, `scaling_config.type`, `install_cloud_monitor`, `cpu_policy`, `node_name_mode`, `runtime_name`, `runtime_version`, `unschedulable`, `user_data`, `pre_user_data`, `auto_renew`, `auto_renew_period`, `cis_enabled`, `compensate_with_on_demand`, `deployment_set_id`, `image_id`, `image_type`, `instance_charge_type`, `instance_metadata_options`, `internet_charge_type`, `internet_max_bandwidth_out`, `key_name`, `login_as_non_root`, `password`, `multi_az_policy`, `on_demand_base_capacity`, `on_demand_percentage_above_base_capacity`, `period`, `period_unit`, `platform`, `private_pool_options`, `ram_role_name`, `rds_instances`, `scaling_policy`, `security_group_id`, `security_group_ids`, `security_hardening_os`, `soc_enabled`, `spot_instance_pools`, `spot_instance_remedy`, `spot_price_limit`, `spot_strategy`, all `system_disk_*` parameters, `tee_config`, `kubelet_configuration`, etc.) will be automatically set to default values during node pool creation (user-specified values will be ignored), and cannot be modified after creation.

---

### `data_disks`

The data_disks supports the following:

* `auto_format` - (Optional, String, Available since v1.229.0) Whether to automatically mount the data disk. Valid values: `true` and `false`.
* `auto_snapshot_policy_id` - (Optional, String) The ID of the automatic snapshot policy that you want to apply to the system disk.
* `bursting_enabled` - (Optional, Bool) Whether the data disk is enabled with Burst (performance Burst). This is configured when the disk type is `cloud_auto`.
* `category` - (Optional, String) The type of data disk. Defaults to `cloud_efficiency`. Valid values:
  - `cloud`: basic disk.
  - `cloud_efficiency`: ultra disk.
  - `cloud_ssd`: standard SSD.
  - `cloud_essd`: Enterprise SSD (ESSD).
  - `cloud_auto`: ESSD AutoPL disk.
  - `cloud_essd_entry`: ESSD Entry disk.
  - `elastic_ephemeral_disk_premium`: premium elastic ephemeral disk.
  - `elastic_ephemeral_disk_standard`: standard elastic ephemeral disk.
* `device` - (Optional, String) The mount target of data disk N. Valid values of N: 1 to 16. If you do not specify this parameter, the system automatically assigns a mount target when Auto Scaling creates ECS instances. The name of the mount target ranges from /dev/xvdb to /dev/xvdz.
* `encrypted` - (Optional, String) Specifies whether to encrypt data disks. Valid values: `true` and `false`. Default to `false`.
* `file_system` - (Optional, String, Available since v1.229.0) The type of the mounted file system. Works when `auto_format` is true. Optional value: `ext4`, `xfs`.
* `kms_key_id` - (Optional, String) The kms key id used to encrypt the data disk. It takes effect when `encrypted` is true.
* `mount_target` - (Optional, String, Available since v1.229.0) The Mount path. Works when `auto_format` is true.
* `name` - (Optional, Computed, String) The length is 2~128 English or Chinese characters. It must start with an uppercase or lowr letter or a Chinese character and cannot start with http:// or https. Can contain numbers, colons (:), underscores (_), or dashes (-). It will be overwritten if `auto_format` is set.
* `performance_level` - (Optional, String) Worker node data disk performance level, when `category` values `cloud_essd`, the optional values are `PL0`, `PL1`, `PL2` or `PL3`, but the specific performance level is related to the disk capacity. For more information, see [Enhanced SSDs](https://www.alibabacloud.com/help/doc-detail/122389.htm). Default is `PL1`.
* `provisioned_iops` - (Optional, Int) The read/write IOPS preconfigured for the data disk, which is configured when the disk type is `cloud_auto`.
* `size` - (Optional, Int) The size of a data disk, Its valid value range [40~32768] in GB. Default to `40`.
* `snapshot_id` - (Optional, String) The ID of the snapshot that you want to use to create data disk N. Valid values of N: 1 to 16. If you specify this parameter, DataDisk.N.Size is ignored. The size of the disk is the same as the size of the specified snapshot. If you specify a snapshot that is created on or before July 15, 2013, the operation fails and InvalidSnapshot.TooOld is returned.

---

### `eflo_node_group`

The eflo_node_group supports the following:

* `cluster_id` - (Optional, String, Available since v1.252.0) The ID of the associated Lingjun cluster is required when creating a Lingjun node pool.
* `group_id` - (Optional, String) When creating a Lingjun node pool, you need the Lingjun group ID of the associated Lingjun cluster.

---

### `instance_metadata_options`

The instance_metadata_options supports the following:

* `http_tokens` - (Optional, ForceNew, String, Available since v1.266.0) ECS instance metadata access mode configuration. Value range:

  - `optional`: Compatible with both normal mode and reinforced mode.
  - `required`: Enables only hardening mode (IMDSv2). When enabled, applications in the node cannot access the ECS instance metadata in normal mode. Ensure that the component and operating system versions in the cluster meet the minimum version requirements. For more information, see [accessing ECS instance metadata in hardened mode only](https://www.alibabacloud.com/help/ack/ack-managed-and-ack-dedicated/security-and-compliance/secure-access-to-ecs-instance-metadata).

Defaults to `optional`.

 This parameter is only supported for ACK-managed clusters of 1.28 or later versions.

---

### `instance_patterns`

The instance_patterns supports the following:

* `cores` - (Optional, Int, Available since v1.266.0) The number of vCPU cores of the instance type. Example value: 8.
* `cpu_architectures` - (Optional, List, Available since v1.266.0) The CPU architecture of the instance. Value range:
  - X86
  - ARM
* `excluded_instance_types` - (Optional, List, Available since v1.266.0) Instance specifications to be excluded. You can exclude individual specifications or entire specification families by using the wildcard character (*). For example:
  - `ecs.c6.large`: indicates that the ecs.c6.large instance type is excluded.
  - ecs.c6. *: indicates that the instance specification of the entire c6 specification family is excluded.
* `instance_categories` - (Optional, List, Available since v1.266.0) Instance classification. Value range:
  - `General-purpose`: Universal.
  - `Compute-optimized`: Compute type.
  - `Memory-optimized`: Memory type.
  - Big data: Big data type.
  - Local SSDs: Local SSD type.
  - High Clock Speed: High frequency type.
  - `Enhanced`: Enhanced.
  - `Shared`: Shared.
  - ECS Bare Metal: elastic Bare Metal server.
  - High Performance Compute: High Performance Compute.
* `instance_family_level` - (Required, String, Available since v1.266.0) Instance specification family level, value range:
  - `EntryLevel`: entry-level, that is, shared instance specifications. The cost is lower, but the stability of instance computing performance cannot be guaranteed. Applicable to business scenarios with low CPU usage. For more information, see Shared.
  - `EnterpriseLevel`: Enterprise level. Stable performance and exclusive resources, suitable for business scenarios that require high stability. For more information, see Instance Specification Family.
* `instance_type_families` - (Optional, List, Available since v1.266.0) Specifies the instance type family. Example values:["ecs.g8i","ecs.c8i"]
* `max_cpu_cores` - (Optional, Int, Available since v1.266.0) The maximum number of vCPU cores of the instance type. Example value: 8. MaxCpuCores cannot exceed 4 times of MinCpuCores.
* `max_memory_size` - (Optional, Float, Available since v1.266.0) The maximum memory of the instance type. Unit: GiB, example value: 8,MaxMemoryCores does not support more than 4 times MinMemoryCores.
* `memory` - (Optional, Float, Available since v1.266.0) The memory size of the instance type, in GiB. Example value: 8.
* `min_cpu_cores` - (Optional, Int, Available since v1.266.0) The minimum number of vCPU cores of the instance type. Example value: 4. MaxCpuCores cannot exceed 4 times of MinCpuCores.
* `min_memory_size` - (Optional, Float, Available since v1.266.0) The minimum memory of the instance type. Unit: GiB, example value: 4,MaxMemoryCores does not support more than 4 times MinMemoryCores.

---

### `kubelet_configuration`

The kubelet_configuration supports the following:

* `allowed_unsafe_sysctls` - (Optional, List) Allowed sysctl mode whitelist.
* `cluster_dns` - (Optional, List, Available since v1.242.0) The list of IP addresses of the cluster DNS servers.
* `container_log_max_files` - (Optional, String) The maximum number of log files that can exist in each container.
* `container_log_max_size` - (Optional, String) The maximum size that can be reached before a log file is rotated.
* `container_log_max_workers` - (Optional, String, Available since v1.242.0) Specifies the maximum number of concurrent workers required to perform log rotation operations.
* `container_log_monitor_interval` - (Optional, String, Available since v1.242.0) Specifies the duration for which container logs are monitored for log rotation.
* `cpu_cfs_quota` - (Optional, String, Available since v1.242.0) CPU CFS quota constraint switch.
* `cpu_cfs_quota_period` - (Optional, String, Available since v1.242.0) CPU CFS quota period value.
* `cpu_manager_policy` - (Optional, String) Same as cpuManagerPolicy. The name of the policy to use. Requires the CPUManager feature gate to be enabled. Valid value is `none` or `static`.
* `event_burst` - (Optional, String) Same as eventBurst. The maximum size of a burst of event creations, temporarily allows event creations to burst to this number, while still not exceeding `event_record_qps`. It is only used when `event_record_qps` is greater than 0. Valid value is `[0-100]`.
* `event_record_qps` - (Optional, String) Same as eventRecordQPS. The maximum event creations per second. If 0, there is no limit enforced. Valid value is `[0-50]`.
* `eviction_hard` - (Optional, Map) Same as evictionHard. The map of signal names to quantities that defines hard eviction thresholds. For example: `{"memory.available" = "300Mi"}`.
* `eviction_soft` - (Optional, Map) Same as evictionSoft. The map of signal names to quantities that defines soft eviction thresholds. For example: `{"memory.available" = "300Mi"}`.
* `eviction_soft_grace_period` - (Optional, Map) Same as evictionSoftGracePeriod. The map of signal names to quantities that defines grace periods for each soft eviction signal. For example: `{"memory.available" = "30s"}`.
* `feature_gates` - (Optional, Map) Feature switch to enable configuration of experimental features.
* `image_gc_high_threshold_percent` - (Optional, String, Available since v1.242.0) If the image usage exceeds this threshold, image garbage collection will continue.
* `image_gc_low_threshold_percent` - (Optional, String, Available since v1.242.0) Image garbage collection is not performed when the image usage is below this threshold.
* `kube_api_burst` - (Optional, String) Same as kubeAPIBurst. The burst to allow while talking with kubernetes api-server. Valid value is `[0-100]`.
* `kube_api_qps` - (Optional, String) Same as kubeAPIQPS. The QPS to use while talking with kubernetes api-server. Valid value is `[0-50]`.
* `kube_reserved` - (Optional, Map) Same as kubeReserved. The set of ResourceName=ResourceQuantity (e.g. cpu=200m,memory=150G) pairs that describe resources reserved for kubernetes system components. Currently, cpu, memory and local storage for root file system are supported. See [compute resources](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/) for more details.
* `max_pods` - (Optional, String) The maximum number of running pods.
* `memory_manager_policy` - (Optional, String, Available since v1.242.0) The policy to be used by the memory manager.
* `pod_pids_limit` - (Optional, String, Available since v1.242.0) The maximum number of PIDs that can be used in a Pod.
* `read_only_port` - (Optional, String) Read-only port number.
* `registry_burst` - (Optional, String) Same as registryBurst. The maximum size of burst pulls, temporarily allows pulls to burst to this number, while still not exceeding `registry_pull_qps`. Only used if `registry_pull_qps` is greater than 0. Valid value is `[0-100]`.
* `registry_pull_qps` - (Optional, String) Same as registryPullQPS. The limit of registry pulls per second. Setting it to `0` means no limit. Valid value is `[0-50]`.
* `reserved_memory` - (Optional, List, Available since v1.242.0) Reserve memory for NUMA nodes. See [`reserved_memory`](#kubelet_configuration-reserved_memory) below.
* `serialize_image_pulls` - (Optional, String) Same as serializeImagePulls. When enabled, it tells the Kubelet to pull images one at a time. We recommend not changing the default value on nodes that run docker daemon with version < 1.9 or an Aufs storage backend. Valid value is `true` or `false`.
* `server_tls_bootstrap` - (Optional, Bool, Available since v1.266.0) Used to enable the kubelet server certificate signing and rotation via CSR.
* `system_reserved` - (Optional, Map) Same as systemReserved. The set of ResourceName=ResourceQuantity (e.g. cpu=200m,memory=150G) pairs that describe resources reserved for non-kubernetes components. Currently, only cpu and memory are supported. See [compute resources](https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/) for more details.
* `topology_manager_policy` - (Optional, String, Available since v1.242.0) Name of the Topology Manager policy used.
* `tracing` - (Optional, Set) OpenTelemetry tracks the configuration information for client settings versioning. See [`tracing`](#kubelet_configuration-tracing) below.

---

### `kubelet_configuration-reserved_memory`

The kubelet_configuration-reserved_memory supports the following:

* `limits` - (Optional, Map, Available since v1.242.0) Memory resource limit.
* `numa_node` - (Optional, Int) The NUMA node.

---

### `kubelet_configuration-tracing`

The kubelet_configuration-tracing supports the following:

* `endpoint` - (Optional, String, Available since v1.242.0) The endpoint of the collector.
* `sampling_rate_per_million` - (Optional, String) Number of samples to be collected per million span.

---

### `containerd_config`

-> **NOTE:** The CreateNodePool API does not support `containerd_config`. When `containerd_config` is set at creation time, it takes effect through an extra node_config update call issued after the node pool has been created.

-> **NOTE:** The API uses full-replacement semantics for `containerd_config`: removing the whole `containerd_config` block clears all custom containerd configuration on the cloud side, and an empty block is equivalent to omitting the parameter.

The containerd_config supports the following:

* `max_concurrent_downloads` - (Optional, Int) The maximum number of concurrent downloads for container images. Valid values: `1` to `20`.
* `ignore_image_defined_volume` - (Optional, String) Whether to ignore volumes defined in the image. Valid values: `lowercase` `"true"`, `"false"` or `""`. If not set (or set to `""`), this option is not written to the node containerd configuration. Explicitly setting it (including `"false"`) writes the key to the containerd configuration. Removing this field from the configuration removes the key from the cloud-side containerd configuration.
* `limit_core` - (Optional, String) The coredump size limit. Valid values: `""` or a canonical decimal integer string from `"0"` to `"9007199254740991"` (e.g. `"0"`, `"1024"`; forms like `"+10"` or `"010"` are not accepted). If not set (or set to `""`), this option is not written to the node containerd configuration. Explicitly setting it (including `"0"`) writes the corresponding value. Removing this field from the configuration removes the key from the cloud-side containerd configuration.
* `limit_no_file` - (Optional, String) The maximum number of file handles. Valid values: `""` or a canonical decimal integer string from `"1024"` to `"9007199254740991"` (forms like `"+2048"` or `"02048"` are not accepted). If not set (or set to `""`), this option is not written to the node containerd configuration. Removing this field from the configuration removes the key from the cloud-side containerd configuration.
* `limit_mem_lock` - (Optional, String) The maximum locked memory limit. Valid values: `""` or a canonical decimal integer string from `"65536"` to `"9007199254740991"` (forms like `"+65536"` or `"065536"` are not accepted). If not set (or set to `""`), this option is not written to the node containerd configuration. Removing this field from the configuration removes the key from the cloud-side containerd configuration.
* `registry_mirrors` - (Optional, List of String) Configure mirror sites for container image registries to accelerate image pulls. Each string follows the format `registry=mirror1[&override_path],mirror2[&override_path],...`. The part before `=` is the container image registry, which must be a domain name or IP address without protocol prefix (optionally including a port number), e.g., `docker.io`, `192.168.1.1:5000`. The part after `=` is one or more mirror sites separated by commas; each mirror must start with `http://` or `https://` followed by an IP address or domain name (optionally including a port number), e.g., `https://registry.cn-hangzhou.aliyuncs.com`. Append `&override_path` to a mirror to enable path override for that mirror.
* `insecure_registries` - (Optional, List) Allow the container runtime to skip TLS certificate verification when pulling images. Typically used in test environments with self-signed certificate registries. The format is domain name or IP address without protocol prefix (e.g., `registry.example.com`, `192.168.1.1:5000`).

---

### `labels`

The labels supports the following:

* `key` - (Required, String) The label key.
* `value` - (Optional, String) The label value.

---

### `management`

The management supports the following:

* `auto_repair` - (Optional, Computed, Bool) Whether to enable automatic repair. Valid values: `true`: Automatic repair. `false`: not automatically repaired. Setting it to `false` suspends automatic repair without clearing the bound policy: `auto_repair_policy.auto_repair_policy_id` is retained, the policy just stops taking effect, and the policy no longer reports this node pool in `resource_ids` when it is queried. Turning `auto_repair` back on makes the retained policy take effect again. When `auto_repair` is `true`, this feature requires the `node-lifecycle-controller` add-on at version `v2.3.13-b581b592` or later and the `ack-node-problem-detector` add-on at version `1.2.41` or later; the service validates the installed versions and the error message contains the required minimum when an add-on is missing or too old. See [`cs_kubernetes_addon`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/cs_kubernetes_addon) for installation.
* `auto_repair_policy` - (Optional, Computed, Set) Automatic repair node policy. See [`auto_repair_policy`](#management-auto_repair_policy) below.
* `auto_upgrade` - (Optional, Computed, Bool) Specifies whether to enable auto update. Valid values: `true`: enables auto update. `false`: disables auto update.
* `auto_upgrade_policy` - (Optional, Computed, Set) The auto update policy. See [`auto_upgrade_policy`](#management-auto_upgrade_policy) below.
* `auto_vul_fix` - (Optional, Computed, Bool) Specifies whether to automatically patch CVE vulnerabilities. Valid values: `true`, `false`.
* `auto_vul_fix_policy` - (Optional, Computed, Set) The auto CVE patching policy. See [`auto_vul_fix_policy`](#management-auto_vul_fix_policy) below.
* `enable` - (Optional, Bool) Specifies whether to enable the managed node pool feature. Defaults to `true`. Valid values: `true`: enables the managed node pool feature. `false`: disables the managed node pool feature. Other parameters in this section take effect only when you specify enable=true.
* `max_unavailable` - (Optional, Int) Maximum number of unavailable nodes. Defaults to `1`. Value range:\[1,1000\].
* `surge` - (Optional, Int, Deprecated since v1.219.0) Number of additional nodes. You have to specify one of surge, `surge_percentage`.
* `surge_percentage` - (Optional, Int, Deprecated since v1.219.0) Proportion of additional nodes. You have to specify one of surge, `surge_percentage`.

---

### `management-auto_repair_policy`

The management-auto_repair_policy supports the following:

* `auto_repair_policy_id` - (Optional, Computed, String, Available since v2.3.0) The ID of the auto repair policy bound to the node pool. It takes precedence over `restart_node`. The value is only sent when it is non-empty: Terraform treats an empty attribute value as unset, so to suspend automatic repair set `auto_repair` to `false` instead of clearing this field. The binding is retained while auto repair is off and takes effect again when `auto_repair` is turned back on. Once a policy ID has been bound explicitly, removing the argument from the configuration does not unbind the policy. You can use `alicloud_cs_auto_repair_policy` to create a custom policy, or reference a builtin policy returned by the `alicloud_cs_auto_repair_policies` data source. The builtin policies are `r-repair-sys-comp-failure` (repair, restarting the node when needed) and `r-repair-sys-comp-failure-without-reboots` (repair without restarting the node). They replace the deprecated `restart_node` switch: `r-repair-sys-comp-failure` is equivalent to `restart_node = true` and `r-repair-sys-comp-failure-without-reboots` to `restart_node = false`. The policy subtype must match the node pool type (`ess` or `lingjun`).
* `restart_node` - (Optional, Computed, Deprecated since v2.3.0, Bool) The legacy switch that selects a builtin policy when `auto_repair_policy_id` is not set. It takes effect only when the managed node pool is enabled and auto repair is on: `true` binds `r-repair-sys-comp-failure`, `false` binds `r-repair-sys-comp-failure-without-reboots`. Use `auto_repair_policy_id = "r-repair-sys-comp-failure"` instead of `restart_node = true`, and `auto_repair_policy_id = "r-repair-sys-comp-failure-without-reboots"` instead of `restart_node = false`. When both are configured, `auto_repair_policy_id` wins and `restart_node` is ignored; the provider reports a warning in that case.
* `max_parallel_repairing_nodes` - (Optional, Computed, String, Available since v2.3.0) The maximum number of nodes that can be repaired simultaneously. Valid values are integers in the range of `1` to `100000`, or a percentage in the range of `(0%, 100%]` (decimals such as `2.5%` are accepted). Defaults to `1`. An empty value is treated as unset by Terraform and is not sent.
* `max_unhealthy_nodes_threshold` - (Optional, Computed, String, Available since v2.3.0) The circuit breaker threshold for auto repair. When the number of unhealthy nodes in the node pool reaches this threshold, the node pool stops starting new repair actions. Valid values are integers in the range of `1` to `100000`, or a percentage in the range of `(0%, 100%]`. It must be greater than or equal to `max_parallel_repairing_nodes` when both are given in the same form (both a count or both a percentage). Defaults to `100%`. An empty value is treated as unset by Terraform and is not sent.

  -> **NOTE:** An auto repair policy can only be bound to a managed node pool of an ACK Pro cluster, and Auto mode node pools do not support auto repair policies. Binding a policy requires the `node-lifecycle-controller` add-on at version `v2.3.13-b581b592` or later; automatic fault diagnosis additionally requires `ack-node-problem-detector` at version `1.2.41` or later. The service validates the installed versions on every request and rejects requests whose add-on version is below the minimum, so install or upgrade the add-ons with [cs_kubernetes_addon](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/cs_kubernetes_addon) before enabling these features.

---

### `management-auto_upgrade_policy`

The management-auto_upgrade_policy supports the following:

* `auto_upgrade_kubelet` - (Optional, Computed, Bool) Specifies whether  to automatically update the kubelet. Valid values: `true`: yes; `false`: no.
* `auto_upgrade_runtime` - (Optional, Computed, Bool, Available since v2.9.0) Specifies whether to automatically update the node runtime. Valid values: `true`: yes; `false`: no. This parameter takes effect only when `auto_upgrade` is set to `true`. Defaults to `true`.

---

### `management-auto_vul_fix_policy`

The management-auto_vul_fix_policy supports the following:

* `restart_node` - (Optional, Computed, Bool) Specifies whether to automatically restart nodes after patching CVE vulnerabilities. Valid values: `true`, `false`.
* `vul_level` - (Optional, Computed, String) The severity levels of vulnerabilities that is allowed to automatically patch. Multiple severity levels are separated by commas (,).

---

### `node_components`

The node_components supports the following:

* `name` - (Required) The name of the node component. Names must be unique within `node_components`.
* `version` - (Required) The version of the node component.
* `config` - (Optional, List, MaxItems: 1) Custom configuration for the node component. See [`config`](#node_components-config) below.

### `node_components-config`

The config supports the following:

* `custom_config` - (Optional) A custom configuration JSON object encoded as a string, for example `jsonencode({ maxPods = 100 })`. Equivalent JSON with different whitespace or key order does not produce a diff. Removing the `config` block or setting `custom_config` to `"{}"` clears the custom configuration on update; when only `version` changes and the configuration is unchanged, the existing configuration is preserved.

---

### `private_pool_options`

The private_pool_options supports the following:

* `private_pool_options_id` - (Optional, String) The ID of the private node pool.
* `private_pool_options_match_criteria` - (Optional, String) The type of private node pool. This parameter specifies the type of the private pool that you want to use to create instances. A private node pool is generated when an elasticity assurance or a capacity reservation service takes effect. The system selects a private node pool to launch instances. Valid values: `Open`: specifies an open private node pool. The system selects an open private node pool to launch instances. If no matching open private node pool is available, the resources in the public node pool are used. `Target`: specifies a private node pool. The system uses the resources of the specified private node pool to launch instances. If the specified private node pool is unavailable, instances cannot be started. `None`: no private node pool is used. The resources of private node pools are not used to launch the instances.

---

### `resource_pool_options`

The resource pool and resource pool strategy used when launching instances. A resource pool consists of the private pools generated after an elasticity assurance service or a capacity reservation service takes effect, and the public pool, for instances to select from when they start.

-> **NOTE:** `resource_pool_options` only takes effect when creating PostPaid (pay-as-you-go) instances, and it cannot be set together with `private_pool_options.private_pool_options_match_criteria` and `private_pool_options.private_pool_options_id`. To disable the resource pool strategy, set `strategy = "None"`. This is the only supported way to disable it; removing the whole `resource_pool_options` block is not supported and may cause a permanent diff.

The resource_pool_options supports the following:

* `strategy` - (Optional, String) The resource pool strategy used when launching instances. Defaults to `None`. Valid values:
  - `PrivatePoolFirst`: Private pool first. When this strategy is selected and `resource_pool_options.private_pool_ids` is specified, the specified private pools are used first. If no private pool is specified or the specified private pool does not have enough capacity, an Open type private pool is automatically matched. If no eligible private pool is available, the public pool is used to launch instances.
  - `PrivatePoolOnly`: Private pool only. When this strategy is selected, `resource_pool_options.private_pool_ids` must be specified. If the specified private pool does not have enough capacity, the instances fail to start.
  - `None`: Do not use the resource pool strategy.
* `private_pool_ids` - (Optional, List) The list of private pool IDs, that is, the IDs of elasticity assurance services or capacity reservation services. Only Target mode private pool IDs can be passed in. The value of N ranges from 1 to 20. For example, `eap-bp67acfmxazb4****`.

---

### `rolling_policy`

The rolling_policy supports the following:

* `batch_interval` - (Optional, String, Available since v1.269.0) The upgrade interval time between batches, in minutes. This parameter only takes effect when `pause_policy` is set to `NotPause`.
* `max_parallelism` - (Optional, Int) The maximum number of nodes that can be upgraded in parallel per batch when updating nodes in the node pool.
* `node_names` - (Optional, List, Available since v1.269.0) Specify the list of nodes to be upgraded.
* `pause_policy` - (Optional, String, Available since v1.269.0) The auto-pause policy during node upgrade. Valid values:
  - `FirstBatch`: Pause after the first batch is completed.
  - `EveryBatch`: Pause after each batch is completed.
  - `NotPause`: Do not pause during the upgrade process.

---

### `scaling_config`

The scaling_config supports the following:

* `eip_bandwidth` - (Optional, Int) Peak EIP bandwidth. Its valid value range [1~500] in Mbps. It works if `is_bond_eip=true`. Default to `5`. This parameter conflicts with `internet_charge_type`.
* `eip_internet_charge_type` - (Optional, String) EIP billing type. `PayByBandwidth`: Charged at fixed bandwidth. `PayByTraffic`: Billed as used traffic. Default: `PayByBandwidth`. It works if `is_bond_eip=true`, conflict with `internet_charge_type`. EIP and public network IP can only choose one. Valid values: `PayByBandwidth`, `PayByTraffic`.
* `enable` - (Optional, Bool) Whether to enable automatic scaling. Valid values:
  - `true`: enables the node pool auto-scaling function.
  - `false`: Auto scaling is not enabled. When the value is false, other `auto_scaling` configuration parameters do not take effect.
* `is_bond_eip` - (Optional, Bool) Whether to bind EIP for an instance. Default: `false`. This parameter conflicts with `internet_charge_type`.
* `max_size` - (Optional, Int) Max number of instances in a auto scaling group, its valid value range [0~1000]. `max_size` has to be greater than `min_size`.
* `min_size` - (Optional, Int) Min number of instances in a auto scaling group, its valid value range [0~1000].
* `type` - (Optional, String) Instance classification, not required. Vaild value: `cpu`, `gpu`, `gpushare` and `spot`. Default: `cpu`. The actual instance type is determined by `instance_types`.

---

### `spot_price_limit`

The spot_price_limit supports the following:

* `instance_type` - (Optional, String) The type of the preemptible instance.
* `price_limit` - (Optional, String) The maximum price of a single instance.

---

### `taints`

The taints supports the following:

* `effect` - (Optional, String) The scheduling policy.
* `key` - (Required, String) The key of a taint.
* `value` - (Optional, String) The value of a taint.

---

### `tee_config`

The tee_config supports the following:

* `tee_enable` - (Optional, ForceNew, Bool) Specifies whether to enable confidential computing for the cluster.

---

### `upgrade_policy`

The upgrade_policy supports the following:

* `image_id` - (Optional, String, Available since v1.269.0) Node system Image ID
* `kubernetes_version` - (Optional, String, Available since v1.269.0) Node Kubernetes version
* `runtime` - (Optional, String, Available since v1.269.0) Node runtime type
* `runtime_version` - (Optional, String, Available since v1.269.0) Node Runtime Version
* `use_replace` - (Optional, Bool, Available since v1.269.0) Whether to use replacement disk upgrade. Valid values:
  - `true`: Use replacement disk upgrade. Nodes in the node pool will be upgraded by replacing the system disk, and ACK will reinitialize the nodes according to the current node pool configuration (such as node login method, labels, taints, OS image, and runtime version).
  - `false`: Do not use replacement disk upgrade.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<cluster_id>:<node_pool_id>`.
* `node_pool_id` - (String) The first ID of the resource.
* `scaling_group_id` - (String) The ID of the scaling group.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 90 mins) Used when create the Nodepool.
* `delete` - (Defaults to 60 mins) Used when delete the Nodepool.
* `update` - (Defaults to 60 mins) Used when update the Nodepool.

## Import

Container Service for Kubernetes (ACK) Nodepool can be imported using the id, which consists of cluster_id and node_pool_id, e.g.

```shell
$ terraform import alicloud_cs_kubernetes_node_pool.example <cluster_id>:<node_pool_id>
```
