---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_managed_kubernetes"
sidebar_current: "docs-alicloud-resource-cs-managed-kubernetes"
description: |-
  Provides a Alicloud resource to manage container managed kubernetes cluster.
---

# alicloud_cs_managed_kubernetes

This resource will help you to manage a ManagedKubernetes Cluster in Alibaba Cloud Kubernetes Service.

-> **NOTE:** Available since v1.26.0.

-> **NOTE:** It is recommended to create a cluster with zero worker nodes, and then use a node pool to manage the cluster nodes.

-> **NOTE:** Kubernetes cluster only supports VPC network and it can access internet while creating kubernetes cluster.
A Nat Gateway and configuring a SNAT for it can ensure one VPC network access internet. If there is no nat gateway in the
VPC, you can set `new_nat_gateway` to "true" to create one automatically.

-> **NOTE:** Creating kubernetes cluster need to install several packages and it will cost about 15 minutes. Please be patient.

-> **NOTE:** From version 1.9.4, the provider supports to download kube config, client certificate, client key and cluster ca certificate
after creating cluster successfully, and you can put them into the specified location, like '~/.kube/config'.

-> **NOTE:** From version 1.20.0, the provider supports disabling internet load balancer for API Server by setting `false` to `slb_internet_enabled`.

-> **NOTE:** If you want to manage Kubernetes, you can use [Kubernetes Provider](https://registry.terraform.io/providers/hashicorp/kubernetes/latest).

-> **NOTE:** You need to activate several other products and confirm Authorization Policy used by Container Service before using this resource.
Please refer to the `Authorization management` and `Cluster management` sections in the [Document Center](https://www.alibabacloud.com/help/doc-detail/86488.htm).

-> **NOTE:** From version 1.72.0, Some parameters have been removed from resource,You can check them below and re-import the cluster if necessary.

-> **NOTE:** From version 1.120.0, Support for cluster migration from Standard cluster to professional.

-> **NOTE:** From version 1.177.0, `runtime`,`enable_ssh`,`rds_instances`,`exclude_autoscaler_nodes`,`worker_number`,`worker_instance_types`,`password`,`key_name`,`kms_encrypted_password`,`kms_encryption_context`,`worker_instance_charge_type`,`worker_period`,`worker_period_unit`,`worker_auto_renew`,`worker_auto_renew_period`,`worker_disk_category`,`worker_disk_size`,`worker_data_disks`,`node_name_mode`,`node_port_range`,`os_type`,`platform`,`image_id`,`cpu_policy`,`user_data`,`taints`,`worker_disk_performance_level`,`worker_disk_snapshot_policy_id`,`install_cloud_monitor` are deprecated.
We Suggest you using resource `alicloud_cs_kubernetes_node_pool` to manage your cluster worker nodes.

-> **NOTE:** From version 1.212.0, `runtime`,`enable_ssh`,`rds_instances`,`exclude_autoscaler_nodes`,`worker_number`,`worker_instance_types`,`password`,`key_name`,`kms_encrypted_password`,`kms_encryption_context`,`worker_instance_charge_type`,`worker_period`,`worker_period_unit`,`worker_auto_renew`,`worker_auto_renew_period`,`worker_disk_category`,`worker_disk_size`,`worker_data_disks`,`node_name_mode`,`node_port_range`,`os_type`,`platform`,`image_id`,`cpu_policy`,`user_data`,`taints`,`worker_disk_performance_level`,`worker_disk_snapshot_policy_id`,`install_cloud_monitor`,`kube_config`,`availability_zone` are removed.
Please use resource `alicloud_cs_kubernetes_node_pool` to manage your cluster worker nodes.

## Example Usage

ACK cluster
<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cs_managed_kubernetes&exampleId=b0eb1ce5-600c-72f9-4f22-48dd1a98bae886cee4d4&activeTab=example&spm=docs.r.cs_managed_kubernetes.0.b0eb1ce560&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example-"
}

# leave it to empty would create a new one
variable "vpc_id" {
  description = "Existing vpc id used to create several vswitches and other resources."
  default     = ""
}

variable "vpc_cidr" {
  description = "The cidr block used to launch a new vpc when 'vpc_id' is not specified."
  default     = "10.0.0.0/8"
}

# leave it to empty then terraform will create several vswitches
variable "vswitch_ids" {
  description = "List of existing vswitch id."
  type        = list(string)
  default     = []
}


variable "vswitch_cidrs" {
  description = "List of cidr blocks used to create several new vswitches when 'vswitch_ids' is not specified."
  type        = list(string)
  default     = ["10.1.0.0/16", "10.2.0.0/16"]
}

# options: ipvs|iptables
variable "proxy_mode" {
  description = "Proxy mode is option of kube-proxy."
  default     = "ipvs"
}

variable "service_cidr" {
  description = "The kubernetes service cidr block. It cannot be equals to vpc's or vswitch's or pod's and cannot be in them."
  default     = "192.168.0.0/16"
}

variable "terway_vswitch_ids" {
  description = "List of existing vswitch ids for terway."
  type        = list(string)
  default     = []
}

variable "terway_vswitch_cidrs" {
  description = "List of cidr blocks used to create several new vswitches when 'terway_vswitch_cidrs' is not specified."
  type        = list(string)
  default     = ["10.4.0.0/16", "10.5.0.0/16"]
}

data "alicloud_enhanced_nat_available_zones" "enhanced" {}

data "alicloud_kms_keys" "default" {
  filters = "[{\"Key\":\"KeyState\",\"Values\":[\"Enabled\"]},{\"Key\":\"KeySpec\",\"Values\":[\"Aliyun_AES_256\"]},{\"Key\":\"KeyUsage\",\"Values\":[\"ENCRYPT/DECRYPT\"]},{\"Key\":\"CreatorType\",\"Values\":[\"User\"]}]"
}

# If there is not specifying vpc_id, the module will launch a new vpc
resource "alicloud_vpc" "vpc" {
  count      = var.vpc_id == "" ? 1 : 0
  cidr_block = var.vpc_cidr
}

# According to the vswitch cidr blocks to launch several vswitches
resource "alicloud_vswitch" "vswitches" {
  count      = length(var.vswitch_ids) > 0 ? 0 : length(var.vswitch_cidrs)
  vpc_id     = var.vpc_id == "" ? join("", alicloud_vpc.vpc.*.id) : var.vpc_id
  cidr_block = element(var.vswitch_cidrs, count.index)
  zone_id    = data.alicloud_enhanced_nat_available_zones.enhanced.zones[count.index].zone_id
}

# According to the vswitch cidr blocks to launch several vswitches
resource "alicloud_vswitch" "terway_vswitches" {
  count      = length(var.terway_vswitch_ids) > 0 ? 0 : length(var.terway_vswitch_cidrs)
  vpc_id     = var.vpc_id == "" ? join("", alicloud_vpc.vpc.*.id) : var.vpc_id
  cidr_block = element(var.terway_vswitch_cidrs, count.index)
  zone_id    = data.alicloud_enhanced_nat_available_zones.enhanced.zones[count.index].zone_id
}

resource "alicloud_cs_managed_kubernetes" "k8s" {
  name_prefix  = var.name
  cluster_spec = "ack.pro.small"
  # version can not be defined in variables.tf.
  # version                        = "1.26.3-aliyun.1"
  vswitch_ids                    = length(var.vswitch_ids) > 0 ? split(",", join(",", var.vswitch_ids)) : length(var.vswitch_cidrs) < 1 ? [] : split(",", join(",", alicloud_vswitch.vswitches.*.id))
  pod_vswitch_ids                = length(var.terway_vswitch_ids) > 0 ? split(",", join(",", var.terway_vswitch_ids)) : length(var.terway_vswitch_cidrs) < 1 ? [] : split(",", join(",", alicloud_vswitch.terway_vswitches.*.id))
  new_nat_gateway                = true
  proxy_mode                     = var.proxy_mode
  service_cidr                   = var.service_cidr
  skip_set_certificate_authority = true
  encryption_provider_key        = data.alicloud_kms_keys.default.keys[0].key_id

  addons {
    name = "terway-eniip"
  }
  addons {
    name = "csi-plugin"
  }
  addons {
    name = "csi-provisioner"
  }
  addons {
    name = "logtail-ds"
    config = jsonencode({
      IngressDashboardEnabled = "true"
    })
  }
  addons {
    name = "nginx-ingress-controller"
    config = jsonencode({
      IngressSlbNetworkType = "internet"
    })
    # to disable install nginx-ingress-controller automatically
    # disabled = true
  }
  addons {
    name = "arms-prometheus"
  }
  addons {
    name = "ack-node-problem-detector"
    config = jsonencode({
      # sls_project_name = "your-sls-project"
    })
  }
}
```

ACK Cluster with Auto Mode
<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cs_managed_kubernetes&exampleId=60e29c41-4080-b619-5a95-b85ec420a8a4e95bb70b&activeTab=example&spm=docs.r.cs_managed_kubernetes.1.60e29c4140&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "auto-mode"
}

variable "proxy_mode" {
  description = "Proxy mode is option of kube-proxy."
  default     = "ipvs"
}

variable "service_cidr" {
  description = "The kubernetes service cidr block."
  default     = "192.168.0.0/16"
}

data "alicloud_enhanced_nat_available_zones" "enhanced" {}

resource "alicloud_cs_managed_kubernetes" "auto-mode" {
  name                           = var.name
  cluster_spec                   = "ack.pro.small"
  zone_ids                       = [data.alicloud_enhanced_nat_available_zones.enhanced.zones.0.zone_id]
  new_nat_gateway                = true
  is_enterprise_security_group   = true
  slb_internet_enabled           = false
  skip_set_certificate_authority = true
  proxy_mode                     = var.proxy_mode
  service_cidr                   = var.service_cidr
  ip_stack                       = "ipv4"
  deletion_protection            = true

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

  control_plane_log_components = [
    "apiserver",
    "kcm",
    "scheduler",
    "ccm",
    "controlplane-events",
    "alb",
    "ack-goatscaler",
    "coredns",
    "gatekeeper"
  ]
  control_plane_log_ttl = "30"

  audit_log_config {
    enabled = true
  }

  addons {
    name = "metrics-server"
  }

  addons {
    name = "managed-coredns"
  }

  addons {
    name = "managed-security-inspector"
  }

  addons {
    name = "ack-cost-exporter"
  }

  addons {
    name = "terway-controlplane"
    config = jsonencode({
      ENITrunking = "true"
    })
  }

  addons {
    name = "terway-eniip"
    config = jsonencode({
      NetworkPolicy = "false"
      ENITrunking   = "true"
      IPVlan        = "false"
    })
  }

  addons {
    name = "csi-plugin"
  }

  addons {
    name = "managed-csiprovisioner"
  }

  addons {
    name = "storage-operator"
    config = jsonencode({
      CnfsOssEnable = "false"
      CnfsNasEnable = "false"
    })
  }

  addons {
    name = "loongcollector"
    config = jsonencode({
      IngressDashboardEnabled = "true"
    })
  }

  addons {
    name = "ack-node-problem-detector"
    config = jsonencode({
      sls_project_name = ""
    })
  }

  addons {
    name     = "nginx-ingress-controller"
    disabled = true
  }

  addons {
    name = "alb-ingress-controller"
    config = jsonencode({
      albIngress = {
        CreateDefaultALBConfig = false
      }
    })
  }

  addons {
    name = "arms-prometheus"
    config = jsonencode({
      prometheusMode = "default"
    })
  }

  addons {
    name = "alicloud-monitor-controller"
  }

  addons {
    name = "managed-aliyun-acr-credential-helper"
  }
}

```

ACK Cluster with an automatically created private NLB

When `load_balancer_id` is omitted, ACK automatically creates and manages a private NLB for the cluster API server endpoint, so there is no need to create an `alicloud_nlb_load_balancer` resource. The cluster must span at least two zones so that the auto-created NLB gets a valid zone list.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cs_managed_kubernetes&exampleId=d7768390-cf8f-03db-c010-4a05267c2a3dbf058138&activeTab=example&spm=docs.r.cs_managed_kubernetes.2.d7768390cf&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example-auto-nlb"
}

variable "service_cidr" {
  description = "The kubernetes service cidr block."
  default     = "172.23.0.0/16"
}

data "alicloud_nlb_zones" "default" {}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.1.0.0/21"
}

resource "alicloud_vswitch" "default_1" {
  vswitch_name = "${var.name}-1"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.1.1.0/24"
  zone_id      = data.alicloud_nlb_zones.default.zones.0.id
}

resource "alicloud_vswitch" "default_2" {
  vswitch_name = "${var.name}-2"
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.1.2.0/24"
  zone_id      = data.alicloud_nlb_zones.default.zones.1.id
}

resource "alicloud_cs_managed_kubernetes" "default" {
  name                         = var.name
  cluster_spec                 = "ack.pro.small"
  vswitch_ids                  = [alicloud_vswitch.default_1.id, alicloud_vswitch.default_2.id]
  pod_vswitch_ids              = [alicloud_vswitch.default_1.id, alicloud_vswitch.default_2.id]
  new_nat_gateway              = false
  service_cidr                 = var.service_cidr
  is_enterprise_security_group = true

  addons {
    name = "terway-eniip"
  }

  control_plane_endpoints_config {
    # load_balancer_id is left empty so ACK creates a private NLB automatically.
    load_balancers_config {
      endpoint_type = "private"
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cs_managed_kubernetes&spm=docs.r.cs_managed_kubernetes.example&intl_lang=EN_US)

### Extended version support

Set `support_policy = "Extended"` on an ACK Pro cluster to enable extended version support. The same argument can be added to an existing cluster to update its policy without recreating it.

```terraform
data "alicloud_cs_kubernetes_version" "extended" {
  cluster_type       = "ManagedKubernetes"
  profile            = "Default"
  support_policy     = "Extended"
  kubernetes_version = var.kubernetes_version
}

# Add these arguments to your alicloud_cs_managed_kubernetes resource:
# cluster_spec   = "ack.pro.small"
# support_policy = "Extended"
# version        = var.kubernetes_version
```

Query results depend on ACK's current version lifecycle and regional availability. Use the exact version you intend to deploy rather than a fixed index into the metadata list.

## Argument Reference

The following arguments are supported:

Global params

* `name` - (Optional, Computed, String) The kubernetes cluster's name. It is unique in one Alicloud account.
* `zone_ids` - (Optional, List, Available since v1.243.0) The IDs of the zone in which the cluster control plane is deployed. ACK automatically creates a VPC in the region and vSwitches in the specified zones. Only works for **Create** Operation. Do not specify this with `vswitch_ids` together.
* `worker_vswitch_ids` - (Optional, Deprecated since v1.241.0, List) The vSwitches used by control plane. Modification after creation will not take effect. Please use `vswitch_ids` to managed control plane vSwitches, which supports modifying control plane vSwitches.
* `vswitch_ids` - (Optional, Computed, List, Available since v1.241.0) The vSwitches of the control plane. Exactly one of `vswitch_ids`, `worker_vswitch_ids`, `zone_ids` must be specified.

  -> **NOTE:** Please take of note before updating the `vswitch_ids`:
  * This parameter overwrites the existing configuration. You must specify all vSwitches of the control plane.
  * The control plane restarts during the change process. Exercise caution when you perform this operation.
  * Ensure that all security groups of the cluster, including the security groups of the control plane, all node pools, and container network, are allowed to access the CIDR blocks of the new vSwitches. This ensures that the nodes and containers can connect to the API server.
  * If the new vSwitches of the control plane are configured with an ACL, ensure that the ACL allows communication between the new vSwitches and CIDR blocks such as those of the cluster nodes and the container network.
* `name_prefix` - (Optional, String) The kubernetes cluster name's prefix. It is conflict with `name`. If it is specified, terraform will use it to build the only cluster name. Default to `Terraform-Creation`.
* `timezone` - (Optional, String, Available since v1.103.2) Cluster timezone, works for control plane and Worker nodes.

  -> **NOTE:** Please take of note before updating the `timezone`:
  * After modifying the timezone, cluster inspection configurations will adopt the new timezone.
  * During timezone updates, the cluster control plane and managed components (e.g., terway-controlplane) will restart briefly. Perform this operation during off-peak hours.
  * After updating the timezone: Newly scaled-out nodes will automatically apply the new timezone. Existing nodes remain unaffected. Reset the node to apply changes to existing nodes.
* `resource_group_id` - (Optional, Computed, String, Available since v1.101.0) The ID of the resource group,by default these cloud resources are automatically assigned to the default resource group.
* `version` - (Optional, Computed, String, Available since 1.70.1) Desired Kubernetes version. If you do not specify a value, the latest available version at resource creation is used and no upgrades will occur except you set a higher version number. The value must be configured and increased to upgrade the version when desired. Downgrades are not supported by ACK. Do not specify if cluster auto upgrade is enabled, see [`cluster_auto_upgrade`](#operation_policy-cluster_auto_upgrade) for more information.
* `security_group_id` - (Optional, Computed, String, Available since v1.91.0) The ID of the security group to which the ECS instances in the cluster belong. If it is not specified, a new Security group will be built.

  -> **NOTE:** Please take of note before updating the `security_group_id`:
  * If block rules are configured in the security group, ensure the security group rules allow traffic for protocols and ports required by the cluster. For recommended security group rules, see [Configure and manage security groups for an ACK cluster](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/user-guide/configure-security-group-rules-to-enforce-access-control-on-ack-clusters).
  * During security group updates, the cluster control plane and managed components (e.g., terway-controlplane) will restart briefly. Perform this operation during off-peak hours.
  * After updating the control plane security group, the Elastic Network Interfaces (ENIs) used by the control plane and managed components will automatically join the new security group.
* `is_enterprise_security_group` - (Optional, Computed, Bool, Available since v1.91.0) Enable to create advanced security group. default: `false`. Only works for **Create** Operation. See [Advanced security group](https://www.alibabacloud.com/help/doc-detail/120621.htm). It conflicts with `security_group_id`.
* `proxy_mode` - (Optional, ForceNew, String) kube-proxy proxy mode. Default: `ipvs`. Options: `iptables`, `ipvs`, `nftables`.
  * `iptables`: A mature and stable kube-proxy mode. Kubernetes Service discovery and load balancing use iptables rules. Performance is moderate and scales poorly with large numbers of Services. Suitable for clusters with few Services.
  * `ipvs`: A high-performance kube-proxy mode. Kubernetes Service discovery and load balancing use the Linux IPVS module. Suitable for clusters with many Services requiring high-performance load balancing.
  * `nftables`: A next-generation kube-proxy mode based on Linux nftables for Service discovery and load balancing. It is a modern replacement for iptables, offering better network performance, rule update efficiency, and scalability for large Service counts.
Supported only for clusters running Kubernetes 1.35 or later. The Kubernetes community deprecated IPVS starting in version 1.35. We recommend using nftables for new clusters to ensure long-term community support.
* `cluster_domain` - (Optional, ForceNew, String, Available since v1.103.2) Cluster local domain name, Default to `cluster.local`. A domain name consists of one or more sections separated by a decimal point (.), each of which is up to 63 characters long, and can be lowercase, numerals, and underscores (-), and must be lowercase or numerals at the beginning and end.
* `custom_san` - (Optional, String, Available since v1.103.2) Customize the certificate SAN, multiple IP or domain names are separated by English commas (,).

  -> **NOTE:** Make sure you have specified all certificate SANs before updating. Updating this field will lead APIServer to restart.
* `user_ca` - (Optional, String) The path of customized CA cert, you can use this CA to sign client certs to connect your cluster.
* `deletion_protection` - (Optional, Computed, Bool, Available since v1.103.2)  Whether to enable cluster deletion protection.
* `enable_rrsa` - (Optional, Bool, Available since v1.171.0) Whether to enable cluster to support RRSA for kubernetes version 1.22.3+. Default to `false`. Once the RRSA function is turned on, it is not allowed to turn off. If your cluster has enabled this function, please manually modify your tf file and add the rrsa configuration to the file, learn more [RAM Roles for Service Accounts](https://www.alibabacloud.com/help/zh/container-service-for-kubernetes/latest/use-rrsa-to-enforce-access-control).
* `service_account_issuer` - (Optional, ForceNew, String, Available since v1.92.0) The issuer of the Service Account token for [Service Account Token Volume Projection](https://www.alibabacloud.com/help/doc-detail/160384.htm), corresponds to the `iss` field in the token payload. Set this to `"https://kubernetes.default.svc"` to enable the Token Volume Projection feature (requires specifying `api_audiences` as well). From cluster version 1.22, Service Account Token Volume Projection will be enabled by default.
* `api_audiences` - (Optional, ForceNew, List, Available since v1.92.0) A list of API audiences for [Service Account Token Volume Projection](https://www.alibabacloud.com/help/doc-detail/160384.htm). Set this to `["https://kubernetes.default.svc"]` if you want to enable the Token Volume Projection feature (requires specifying `service_account_issuer` as well. From cluster version 1.22, Service Account Token Volume Projection will be enabled by default.
* `tags` - (Optional, Map, Available since v1.97.0) Default nil, A map of tags assigned to the kubernetes cluster and work nodes. See [`tags`](#tags) below.
* `support_policy` - (Optional, Computed, String, Available since v2.3.0) Kubernetes version support policy. Valid values: `Standard` and `Extended`. `Extended` is available only for ACK Pro clusters using the Default profile. When omitted during creation, ACK chooses its configured default; Terraform reads the effective value from the cluster. Existing clusters can change the policy without recreation. ACK validates whether disabling extended support is allowed for the current version. Enabling this policy may incur extended support charges when the version enters its extended support period.
* `cluster_spec` - (Optional, Computed, String, Available since v1.101.0) The cluster specifications of kubernetes cluster, which can be empty. Valid values:
  * `ack.standard` : Basic managed clusters.
  * `ack.pro.small` : Professional managed clusters.
  * `ack.pro.xlarge` : ACK Pro Provisioned Control Plane (Pro XL).
  * `ack.pro.2xlarge` : ACK Pro Provisioned Control Plane (Pro 2XL).
  * `ack.pro.4xlarge` : ACK Pro Provisioned Control Plane (Pro 4XL). Requires whitelist access from customer service.

  ACK Pro Provisioned Control Plane (Pro XL/2XL/4XL) tiers pre-allocate and dedicate control plane resources to ensure consistently high API concurrency and pod scheduling performance, making them suitable for AI training/inference, ultra-large-scale clusters, and mission-critical workloads. For details, see [Cluster management fees](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/product-overview/cluster-management-fee) and [ACK Pro Provisioned Control Plane](https://www.alibabacloud.com/help/en/ack/ack-managed-and-ack-dedicated/user-guide/ack-pro-provisioned-control-plane).
* `profile` - (Optional, ForceNew, Computed, String, Available since v1.250.0) The profile of cluster. Valid values:
  * `Default`: ACK managed cluster. ACK managed clusters include ACK Basic clusters and ACK Pro clusters.
  * `Edge`: ACK Edge cluster. ACK Edge clusters include ACK Edge Basic clusters and ACK Edge Pro clusters.
  * `Serverless`: ACK Serverless cluster. ACK Serverless clusters include ACK Serverless Basic clusters and ACK Serverless Pro clusters.
  * `Acs`: ACS cluster.
* `encryption_provider_key` - (Optional, String, Available since v1.103.2) The ID of the Key Management Service (KMS) key that is used to encrypt Kubernetes Secrets.

  -> **NOTE:** To enable encryption, you must specify both `encryption_provider_key` and `disable_encryption = false`. When `disable_encryption` is set to `true`, changes to `encryption_provider_key` will be ignored.
* `disable_encryption` - (Optional, Computed, Bool, Available since v1.275.0) Whether to disable encryption for Kubernetes Secrets. Default value is `false`. Set to `true` to disable encryption.

  -> **NOTE:** When enabling encryption, you must explicitly set `disable_encryption = false` along with `encryption_provider_key`. When disabling encryption, you only need to set `disable_encryption = true`, and the `encryption_provider_key` will be ignored.
* `maintenance_window` - (Optional, Computed, Available since v1.109.1) The cluster maintenance window. Managed node pool will use it. See [`maintenance_window`](#maintenance_window) below.
* `operation_policy` - (Optional, Computed, Available since v1.232.0) The cluster automatic operation policy, only works when `maintenance_window` is enabled. See [`operation_policy`](#operation_policy) below.
* `load_balancer_spec` - (Optional, Deprecated since v1.232.0, String) The cluster api server load balancer instance specification. For more information on how to select a LB instance specification, see [SLB instance overview](https://help.aliyun.com/document_detail/85931.html). Only works for **Create** Operation. The spec will not take effect because the charge of the load balancer has been changed to PayByCLCU. Valid values: `slb.s1.small`, `slb.s2.small`, `slb.s2.medium`, `slb.s3.small`, `slb.s3.medium`, `slb.s3.large`.
* `control_plane_log_ttl` - (Optional, Computed, String, Available since v1.141.0) Control plane log retention duration (unit: day). Default `30`. If control plane logs are to be collected, `control_plane_log_ttl` and `control_plane_log_components` must be specified.
* `control_plane_log_components` - (Optional, List, Available since v1.141.0) List of target components for which logs need to be collected. Supports `apiserver`, `kcm`, `scheduler`, `ccm` and `controlplane-events`.
* `control_plane_log_project` - (Optional, Computed, String, Available since v1.141.0) Control plane log project. If this field is not set, a log service project named k8s-log-{ClusterID} will be automatically created.
* `audit_log_config` - (Optional, Computed, Available since v1.250.0) Audit log configuration. See [`audit_log_config`](#audit_log_config) below.
* `auto_mode` - (Optional, ForceNew, Available since v1.254.0) Auto mode cluster configuration. See [`auto_mode`](#auto_mode) below.
* `control_plane_endpoints_config` - (Optional, Computed, Available since v1.286.0) The cluster access configuration. See [`control_plane_endpoints_config`](#control_plane_endpoints_config) below.
* `retain_resources` - (Optional, List, Available since v1.141.0) Resources that are automatically created during cluster creation, including NAT gateways, SNAT rules, SLB instances, and RAM Role, will be deleted. Resources that are manually created after you create the cluster, such as SLB instances for Services, will also be deleted. If you need to retain resources, please configure with `retain_resources`. There are several aspects to pay attention to when using `retain_resources` to retain resources. After configuring `retain_resources` into the terraform configuration manifest file, you first need to run `terraform apply`.Then execute `terraform destroy`.
* `delete_options` - (Optional, Available since v1.223.2) Delete options, only work for deleting resource. Make sure you have run `terraform apply` to make the configuration applied. See [`delete_options`](#delete_options) below.
* `addons` - (Optional, Available since v1.88.0) The addon you want to install in cluster. See [`addons`](#addons) below. Only works for **Create** Operation, use [resource `cs_kubernetes_addon`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/cs_kubernetes_addon) to manage addons if cluster is created.
* `skip_set_certificate_authority` - (Optional, Bool) Configure whether to save certificate authority data for your cluster to attribute `certificate_authority`. For cluster security, recommended configuration as `true`. Will be removed with attribute `certificate_authority` removed.
* `upgrade_policy` - (Optional, Set, Available since v1.269.0) Configuration block for cluster upgrade operations. See [`upgrade_policy`](#upgrade_policy) below.

  -> **NOTE:** This parameter only applies during resource update.

Network params

* `pod_cidr` - (Optional, ForceNew, String) [Flannel Specific] The CIDR block for the pod network when using Flannel.
* `pod_vswitch_ids` - (Optional, List) [Terway Specific] The vswitches for the pod network when using Terway. It is recommended that `pod_vswitch_ids` is not belong to `vswitch_ids` but must be in same availability zones. Only works for **Create** Operation.
* `new_nat_gateway` - (Optional, Bool) Whether to create a new nat gateway while creating kubernetes cluster. Default to `true`. Then openapi in Alibaba Cloud are not all on intranet, So turn this option on is a good choice. Only works for **Create** Operation.
* `service_cidr` - (Optional, ForceNew, String) The CIDR block for the service network. It cannot be duplicated with the VPC CIDR and CIDR used by Kubernetes cluster in VPC, cannot be modified after creation.
* `node_cidr_mask` - (Optional, ForceNew, Int) The node cidr block to specific how many pods can run on single node. 24-28 is allowed. 24 means 2^(32-24)-1=255 and the node can run at most 255 pods. default: `24`
* `slb_internet_enabled` - (Optional, Bool) Whether to create internet load balancer for API Server. Default to `true`. Only works for **Create** Operation.
* `ip_stack` - (Optional, ForceNew, Computed, String, Available since v1.243.0) The IP address family that the cluster network uses. Valid values:
  * `ipv4`: IPv4 stack.
  * `dual`: IPv4/IPv6 dual stack. IPv4 addresses are used for communication between worker nodes and the control plane. The VPC used by the cluster must support IPv4 and IPv6 dual-stack. This feature is only supported for Kubernetes version 1.22 and later, and you must select `Terway` as CNI network plugin. If you use the shared ENI mode of `Terway`, the ECS instance type must support IPv6 addresses and the number of IPv4 addresses supported by the ECS instance type must be the same as the number of IPv6 addresses, for more information about ECS instance types, see [Overview of instance families](https://www.alibabacloud.com/help/zh/ecs/user-guide/overview-of-instance-families#concept-sx4-lxv-tdb). Dual stack is not supported if you want to use [Elastic Remote Direct Memory Access (eRDMA)](https://www.alibabacloud.com/help/zh/ack/ack-managed-and-ack-dedicated/user-guide/use-erdma-in-ack-clusters) in the cluster.

  -> **NOTE:** If you want to use `Terway` as CNI network plugin, You need to specify the `pod_vswitch_ids` field and addons with `terway-eniip`.
  If you want to use `Flannel` as CNI network plugin, You need to specify the `pod_cidr` field and addons with `flannel`.

Computed params

* `client_cert` - (Optional, Deprecated  from v1.248.0, String) From version 1.248.0, new DataSource `alicloud_cs_cluster_credential` is recommended to manage cluster's kubeconfig, you can also save the [`certificate_authority.client_cert`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_cluster_credential#client_cert) attribute content of new DataSource `alicloud_cs_cluster_credential` to an appropriate path(like ~/.kube/client-cert.pem) for replace it.
* `client_key` - (Optional, Deprecated  from v1.248.0, String) From version 1.248.0, new DataSource `alicloud_cs_cluster_credential` is recommended to manage cluster's kubeconfig, you can also save the [`certificate_authority.client_key`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_cluster_credential#client_key) attribute content of new DataSource `alicloud_cs_cluster_credential` to an appropriate path(like ~/.kube/client-key.pem) for replace it.
* `cluster_ca_cert` - (Optional, Deprecated  from v1.248.0, String) From version 1.248.0, new DataSource `alicloud_cs_cluster_credential` is recommended to manage cluster's kubeconfig, you can also save the [`certificate_authority.cluster_cert`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_cluster_credential#cluster_cert) attribute content of new DataSource `alicloud_cs_cluster_credential` to an appropriate path(like ~/.kube/cluster-ca-cert.pem) for replace it.

---

### `maintenance_window`

The following arguments are supported in the `maintenance_window` configuration block:

* `enable` - (Optional, Computed, Bool) Whether to open the maintenance window. The following parameters take effect only `enable = true`.
* `maintenance_time` - (Optional, Computed, String) Initial maintenance time, RFC3339 format. For example: "2024-10-15T12:31:00.000+08:00".
* `duration` - (Optional, Computed, String) The maintenance time, values range from 1 to 24,unit is hour. For example: "3h".
* `weekly_period` - (Optional, Computed, String) Maintenance cycle, you can set the values from Monday to Sunday, separated by commas when the values are multiple. The default is Thursday.

for example:

```text
  maintenance_window {
    enable            = true
    maintenance_time  = "2024-10-15T12:31:00.000+08:00"
    duration          = "3h"
    weekly_period     = "Monday,Friday"
  }
```

---

### `operation_policy`

* `cluster_auto_upgrade` - (Optional) Automatic cluster upgrade policy. See [`cluster_auto_upgrade`](#operation_policy-cluster_auto_upgrade) below.

---

### `operation_policy-cluster_auto_upgrade`

Automatic cluster upgrade policy. If `enabled` is set to `true`, ACK will automatically upgrade cluster depends on the `channel` value. The `version` field may show diffs if set in config, please remove the field or ignore it.

* `enabled` - (Optional, Bool) Whether to enable automatic cluster upgrade.
* `channel` - (Optional, String) The automatic cluster upgrade channel. Valid values: `patch`, `stable`, `rapid`.

for example:

```text
  operation_policy {
    cluster_auto_upgrade {
      enabled = true
      channel = "stable"
    }
  }
```

---

### `audit_log_config`

Audit log config. If `enabled` is set to `true`, a Logstore is created in the specified Simple Log Service project(SLS) to store cluster audit logs.

* `enabled` - (Optional, Computed, Bool) Whether to enable audit logging. Valid values: `true`, `false`.
* `sls_project_name` - (Optional, Computed, String) The SLS project to which the Logstore storing the cluster audit logs belongs.

---

### `auto_mode`

Auto mode cluster config.

* `enabled` - (Optional, ForceNew, Bool) Whether to enable auto mode. Valid values: `true`, `false`. Only ACK managed Pro clusters support Auto Mode.

---

### `control_plane_endpoints_config`

The cluster access configuration.

* `load_balancers_config` - (Optional, Computed) The load balancing configuration for cluster access. See [`load_balancers_config`](#control_plane_endpoints_config-load_balancers_config) below.
* `internal_dns_config` - (Optional, Computed) The cluster internal domain name configuration, applicable to ACK managed clusters. See [`internal_dns_config`](#control_plane_endpoints_config-internal_dns_config) below.

---

### `control_plane_endpoints_config-load_balancers_config`

-> **NOTE:** CLB configuration may be generated automatically after updating for an old cluster, so keep it in `load_balancers_config` unless you really intend to remove the CLB. Removing a load balancer configuration may affect access to the cluster, please proceed with caution. When a configuration is removed, its associated load balancer (SLB/NLB) instance is only disassociated from the cluster and is **not** released, you need to release it manually.

* `load_balancer_id` - (Optional, Computed, String) The ID of the SLB (NLB) instance associated with the endpoint.
* `endpoint_type` - (Optional, Computed, String) The endpoint type. Valid values: `private`, `public`.
* `endpoint` - (Computed, String) The access address.

---

### `control_plane_endpoints_config-internal_dns_config`

* `bind_vpcs` - (Optional, Computed, List) The list of VPCs where the API Server access domain name takes effect. By default, the VPC of the cluster is included.
* `enabled` - (Optional, Computed, Bool) Whether to enable the cluster internal domain name access. When enabled, node-side components (kubelet, kube-proxy) access the API Server through the cluster internal domain name. This field can only be set on update, not on create.

---

### `upgrade_policy`

Configuration block for cluster upgrade operations. This is a transient parameter that controls upgrade behavior when updating the `version` field.

* `control_plane_only` - (Optional, Bool) Whether to upgrade only the control plane without upgrading worker nodes. Valid values: `true`, `false`. When set to `true`, only the cluster control plane components will be upgraded, and worker nodes will remain at their current version. Default is `false`.

for example:

```text
  # Upgrade cluster version with control plane only
  version = "1.32.1-aliyun.1"

  upgrade_policy {
    control_plane_only = true
  }
```

-> **NOTE:** After the upgrade completes, you may remove the `upgrade_policy` block from your configuration to prevent unintended re-upgrades on subsequent applies.

---

### `addons`

The following arguments are supported in the `addons` configuration block:

* `name` - (Optional, String) This parameter specifies the name of the component.
* `config` - (Optional, String) If this parameter is left empty, no configurations are required. For more config information, see [`cs_kubernetes_addon_metadata`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_kubernetes_addon_metadata).
* `version` - (Optional, String) It specifies the version of the component.
* `disabled` - (Optional, Bool) It specifies whether to disable automatic installation.

It is a new field since 1.75.0. You can specific network plugin, log component,ingress component and so on.

You can get more information about addons on ACK web console. When you create a ACK cluster. You can get openapi-spec before creating the cluster on submission page.

`logtail-ds` - You can specify `IngressDashboardEnabled` and `sls_project_name` in config. If you switch on `IngressDashboardEnabled` and `sls_project_name`,then logtail-ds would use `sls_project_name` as default log store.

`nginx-ingress-controller` - You can specific `IngressSlbNetworkType` in config. Options: internet|intranet.

Add the following `dynamic` block to the `alicloud_cs_managed_kubernetes` resource in your `main.tf`:

```text
  dynamic "addons" {
    for_each = var.cluster_addons
    content {
      name     = lookup(addons.value, "name", var.cluster_addons)
      config   = lookup(addons.value, "config", var.cluster_addons)
      version  = lookup(addons.value, "version", var.cluster_addons)
      disabled = lookup(addons.value, "disabled", var.cluster_addons)
    }
  }
```

The `cluster_addons` variable is declared in `variables.tf` as a `list(object({ name = string, config = string }))`. It needs one network plugin and one storage plugin, plus the optional components you use:

```text
  cluster_addons = [
    {
      name   = "flannel"
      config = ""
    },
    {
      name   = "csi-plugin"
      config = ""
    },
    {
      name   = "csi-provisioner"
      config = ""
    },
  ]
```

`flannel` and `terway-eniip` conflict with each other, and so do the `csi-plugin`/`csi-provisioner` pair and `flexvolume`. Replace the network or storage entries above when your cluster uses the other plugin.

Append the optional components to the same list:

```text
    # Logs.
    {
      name   = "logtail-ds"
      config = "{\"IngressDashboardEnabled\":\"true\",\"sls_project_name\":\"your-sls-project-name\"}"
    },
    # Ingress. IngressSlbNetworkType is internet or intranet.
    {
      name   = "nginx-ingress-controller"
      config = "{\"IngressSlbNetworkType\":\"internet\"}"
    },
    # Prometheus monitoring.
    {
      name   = "arms-prometheus"
      config = ""
    },
    # Event center.
    {
      name   = "ack-node-problem-detector"
      config = "{\"sls_project_name\":\"\"}"
    },
    # ACK default alert.
    {
      name   = "alicloud-monitor-controller"
      config = "{\"group_contact_ids\":\"[159]\"}"
    },
```

To disable the automatic installation of an addon, declare the object type with an extra `disabled = bool` and set it on that entry:

```text
  cluster_addons = [
    {
      name     = "nginx-ingress-controller"
      config   = ""
      disabled = true
    },
  ]
```

---

### tags

The following example is the definition of tags block. The type of this field is map:

```text
  # for example, define three tags

  tags = {
    "key1" = "value1"
    "key2" = "value2"
    "name" = "tf"
  }
```

---

### `delete_options`

The following arguments are supported in the `delete_options` configuration block:

* `delete_mode` - (Optional, String) The deletion mode of the cluster. Different resources may have different default behavior, see `resource_type` for details. Valid values:
  - `delete`: delete resources created by the cluster.
  - `retain`: retain resources created by the cluster.
* `resource_type` - (Optional, String) The type of resources that are created by cluster. Valid values:
  - `SLB`: SLB resources created by the Nginx Ingress Service, default behavior is to delete, option to retain is available.
  - `ALB`: ALB resources created by the ALB Ingress Controller, default behavior is to retain, option to delete is available.
  - `SLS_Data`: SLS Project used by the cluster logging feature, default behavior is to retain, option to delete is available.
  - `SLS_ControlPlane`: SLS Project used for the managed cluster control plane logs, default behavior is to retain, option to delete is available.

```text
  ...
  // Specify delete_options as below when deleting cluster
  // delete SLB resources created by the Nginx Ingress Service
  delete_options {
    delete_mode = "delete"
    resource_type = "SLB"
  }
  // delete ALB resources created by the ALB Ingress Controller
  delete_options {
    delete_mode = "delete"
    resource_type = "ALB"
  }
  // delete SLS Project used by the cluster logging feature
  delete_options {
    delete_mode = "delete"
    resource_type = "SLS_Data"
  }
  // delete SLS Project used for the managed cluster control plane logs
  delete_options {
    delete_mode = "delete"
    resource_type = "SLS_ControlPlane"
  }
```

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the container cluster.
* `vpc_id` - (String) The ID of VPC where the current cluster is located.
* `slb_intranet` - (String) The ID of private load balancer where the current cluster master node is located.
* `slb_internet` - (String) The public ip of load balancer.
* `slb_id` - (String) The ID of APIServer load balancer.
* `nat_gateway_id` - (String) The ID of nat gateway used to launch kubernetes cluster.
* `connections` - A list of kubernetes cluster connection information.
* `worker_ram_role_name` - (String) The RamRole Name attached to worker node.
* `certificate_authority` - (List, Deprecated from v1.248.0) Nested attribute containing certificate authority data for your cluster. Please use the attribute [`certificate_authority`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/cs_cluster_credential#certificate_authority) of new DataSource `alicloud_cs_cluster_credential` to replace it.
* `rrsa_metadata` - (Computed, Available since v1.185.0) Nested attribute containing RRSA related data for your cluster.

---

### `connections`

The connections supports the following attributes:

* `api_server_internet` - (String) API Server Internet endpoint.
* `api_server_intranet` - (String) API Server Intranet endpoint.
* `master_public_ip` - (String) Master node SSH IP address.
* `service_domain` - (String) Service Access Domain.

---

### `certificate_authority`

The certificate_authority supports the following attributes:

* `cluster_cert` - (String) The base64 encoded cluster certificate data required to communicate with your cluster. Add this to the certificate-authority-data section of the kubeconfig file for your cluster.
* `client_cert` - (String) The base64 encoded client certificate data required to communicate with your cluster. Add this to the client-certificate-data section of the kubeconfig file for your cluster.
* `client_key` - (String) The base64 encoded client key data required to communicate with your cluster. Add this to the client-key-data section of the kubeconfig file for your cluster.

---

### `rrsa_metadata`

The rrsa_metadata supports the following attributes:

* `enabled` - (Bool) Whether the RRSA feature has been enabled.
* `rrsa_oidc_issuer_url` - (String) The issuer URL of RRSA OIDC Token.
* `ram_oidc_provider_name` - (String) The name of OIDC Provider that was registered in RAM.
* `ram_oidc_provider_arn` -  (String) The arn of OIDC provider that was registered in RAM.

## Timeouts

-> **NOTE:** Available since v1.58.0.
The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 90 mins) Used when creating the kubernetes cluster (until it reaches the initial `running` status).
* `update` - (Defaults to 60 mins) Used when activating the kubernetes cluster when necessary during update.
* `delete` - (Defaults to 60 mins) Used when terminating the kubernetes cluster.

## Import

Kubernetes managed cluster can be imported using the id, e.g. Then complete the main.tf accords to the result of `terraform plan`.

```shell
$ terraform import alicloud_cs_managed_kubernetes.main cluster_id
```
