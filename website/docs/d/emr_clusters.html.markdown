---
subcategory: "E-MapReduce (EMR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_emr_clusters"
sidebar_current: "docs-alicloud-datasource-emr-clusters"
description: |-
  Provides a list of Emr Clusters to the user.
---

# alicloud_emr_clusters

This data source provides the Emr Clusters of the current Alibaba Cloud user.

-> **DEPRECATED:**  This datasource has been deprecated from version `1.204.0`. Please use new datasource [emrv2_clusters](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/emrv2_clusters).

-> **NOTE:** Available since v1.146.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf-acc-clusters"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

data "alicloud_emr_main_versions" "default" {}

data "alicloud_emr_instance_types" "default" {
  destination_resource  = "InstanceType"
  cluster_type          = data.alicloud_emr_main_versions.default.main_versions.0.cluster_types.0
  support_local_storage = false
  instance_charge_type  = "PostPaid"
  support_node_type     = ["MASTER", "CORE", "TASK"]
}

data "alicloud_emr_disk_types" "data_disk" {
  destination_resource = "DataDisk"
  cluster_type         = data.alicloud_emr_main_versions.default.main_versions.0.cluster_types.0
  instance_charge_type = "PostPaid"
  instance_type        = data.alicloud_emr_instance_types.default.types.0.id
  zone_id              = data.alicloud_emr_instance_types.default.types.0.zone_id
}

data "alicloud_emr_disk_types" "system_disk" {
  destination_resource = "SystemDisk"
  cluster_type         = data.alicloud_emr_main_versions.default.main_versions.0.cluster_types.0
  instance_charge_type = "PostPaid"
  instance_type        = data.alicloud_emr_instance_types.default.types.0.id
  zone_id              = data.alicloud_emr_instance_types.default.types.0.zone_id
}

resource "alicloud_security_group" "default" {
  name   = var.name
  vpc_id = data.alicloud_vpcs.default.ids.0
}


data "alicloud_vpcs" "default" {
  name_regex = "default-NODELETING"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = data.alicloud_emr_instance_types.default.types.0.zone_id
}

resource "alicloud_ram_role" "default" {
  name        = var.name
  document    = <<EOF
    {
        "Statement": [
        {
            "Action": "sts:AssumeRole",
            "Effect": "Allow",
            "Principal": {
            "Service": [
                "emr.aliyuncs.com",
                "ecs.aliyuncs.com"
            ]
            }
        }
        ],
        "Version": "1"
    }
    EOF
  description = "this is a role test."
  force       = true
}

resource "alicloud_emr_cluster" "default" {
  name    = var.name
  emr_ver = data.alicloud_emr_main_versions.default.main_versions.0.emr_version

  cluster_type = data.alicloud_emr_main_versions.default.main_versions.0.cluster_types.0

  host_group {
    host_group_name   = "master_group"
    host_group_type   = "MASTER"
    node_count        = "2"
    instance_type     = data.alicloud_emr_instance_types.default.types.0.id
    disk_type         = data.alicloud_emr_disk_types.data_disk.types.0.value
    disk_capacity     = data.alicloud_emr_disk_types.data_disk.types.0.min > 160 ? data.alicloud_emr_disk_types.data_disk.types.0.min : 160
    disk_count        = "1"
    sys_disk_type     = data.alicloud_emr_disk_types.system_disk.types.0.value
    sys_disk_capacity = data.alicloud_emr_disk_types.system_disk.types.0.min > 160 ? data.alicloud_emr_disk_types.system_disk.types.0.min : 160
  }

  host_group {
    host_group_name   = "core_group"
    host_group_type   = "CORE"
    node_count        = "3"
    instance_type     = data.alicloud_emr_instance_types.default.types.0.id
    disk_type         = data.alicloud_emr_disk_types.data_disk.types.0.value
    disk_capacity     = data.alicloud_emr_disk_types.data_disk.types.0.min > 160 ? data.alicloud_emr_disk_types.data_disk.types.0.min : 160
    disk_count        = "4"
    sys_disk_type     = data.alicloud_emr_disk_types.system_disk.types.0.value
    sys_disk_capacity = data.alicloud_emr_disk_types.system_disk.types.0.min > 160 ? data.alicloud_emr_disk_types.system_disk.types.0.min : 160
  }

  host_group {
    host_group_name   = "task_group"
    host_group_type   = "TASK"
    node_count        = "2"
    instance_type     = data.alicloud_emr_instance_types.default.types.0.id
    disk_type         = data.alicloud_emr_disk_types.data_disk.types.0.value
    disk_capacity     = data.alicloud_emr_disk_types.data_disk.types.0.min > 160 ? data.alicloud_emr_disk_types.data_disk.types.0.min : 160
    disk_count        = "4"
    sys_disk_type     = data.alicloud_emr_disk_types.system_disk.types.0.value
    sys_disk_capacity = data.alicloud_emr_disk_types.system_disk.types.0.min > 160 ? data.alicloud_emr_disk_types.system_disk.types.0.min : 160
  }

  high_availability_enable  = true
  zone_id                   = data.alicloud_emr_instance_types.default.types.0.zone_id
  security_group_id         = alicloud_security_group.default.id
  is_open_public_ip         = true
  charge_type               = "PostPaid"
  vswitch_id                = data.alicloud_vswitches.default.ids.0
  user_defined_emr_ecs_role = alicloud_ram_role.default.name
  ssh_enable                = true
  master_pwd                = "ABCtest1234!"
  tags = {
    Created = "TF"
    For     = "acceptance test"
  }
}

data "alicloud_emr_clusters" "ids" {}
output "emr_cluster_id_1" {
  value = data.alicloud_emr_clusters.ids.clusters.0.id
}

data "alicloud_emr_clusters" "nameRegex" {
  name_regex = alicloud_emr_cluster.default.name
}
output "emr_cluster_id_2" {
  value = data.alicloud_emr_clusters.nameRegex.clusters.0.id
}

```

## Argument Reference

The following arguments are supported:

* `cluster_name` - (Optional, String) The cluster name.
* `cluster_type_list` - (Optional, List) The cluster type list.
* `create_type` - (Optional, String) How to create a cluster. Valid values: `ON-DEMAND`, `MANUAL`.
* `default_status` - (Optional, Bool) The default status.
* `deposit_type` - (Optional, String) The hosting type of the cluster. Valid values: `HALF_MANAGED`, `MANAGED`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Cluster IDs.
* `is_desc` - (Optional, Bool) The is desc.
* `machine_type` - (Optional, String) The host type of the cluster. The default is ECS. Valid values: `DOCKER`, `ECS`, `PYHSICAL_MACHINE`, `ECS_FROM_ECM_HOSTPOOL`.
* `name_regex` - (Optional, String) A regex string to filter results by Cluster name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The Resource Group ID.
* `status_list` - (Optional, List) The status list. Valid values: `ABNORMAL`, `CREATE_FAILED`, `CREATING`, `IDLE`, `RELEASED`, `RELEASE_FAILED`, `RELEASING`, `RUNNING`, `WAIT_FOR_PAY`.
* `vpc_id` - (Optional, String) The VPC ID.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Cluster IDs.
* `names` - (List) A list of Cluster names.
* `clusters` - A list of Emr Clusters.
* `total_count` - Total count of clusters.

---

### `clusters`

The clusters supports the following attributes:

* `access_info` - Cluster connection information.
* `auto_scaling_allowed` - (Bool) Whether flexible expansion is allowed.
* `auto_scaling_by_load_allowed` - (Bool) Whether to allow expansion by load.
* `auto_scaling_enable` - (Bool) Whether to enable elastic expansion.
* `auto_scaling_spot_with_limit_allowed` - (Bool) Whether to allow the use of elastic scaling bidding instances.
* `bootstrap_action_list` - List of boot actions.
* `bootstrap_failed` - (Bool) The result of the boot operation.
* `cluster_id` - (String) The first ID of the resource.
* `cluster_name` - (String) The ClusterName.
* `create_resource` - (String) Cluster tag, no need to pay attention.
* `create_time` - (String) The creation time of the resource.
* `create_type` - (String) How to create a cluster.
* `deposit_type` - (String) The hosting type of the cluster.
* `eas_enable` - (Bool) High security cluster.
* `expired_time` - (String) The expiration time of the cluster.
* `type` - (String) The type of the cluster.
* `has_uncompleted_order` - (Bool) Whether the cluster has an uncompleted order.
* `extra_info` - (String) Additional information for Stack.
* `high_availability_enable` - (Bool) High availability cluster.
* `host_group_list` - List of cluster machine groups.
* `host_pool_info` - Machine pool information.
* `id` - (String) The ID of the Cluster.
* `image_id` - (String) The ID of the image used to create the cluster.
* `local_meta_db` - (Bool) Whether to use Hive local Metabase.
* `machine_type` - (String) The host type of the cluster. The default is ECS.
* `meta_store_type` - (String) Metadata type.
* `net_type` - (String) Cluster network type.
* `payment_type` - (String) The payment type of the resource.
* `period` - (Int) The package year and month time of the machine group. The Valid Values: `1`, `2`, `3`, `4`, `5`, `6`, `7`, `8`, `9`, `12`, `24`, `36`.
* `relate_cluster_info` - The information of the primary cluster associated with the Gateway.
* `resize_disk_enable` - (Bool) Whether to allow disk expansion.
* `running_time` - (Int) The time (in seconds) that has been running.
* `security_group_id` - (String) The ID of the security group.
* `security_group_name` - (String) The name of the security group.
* `software_info` - Service list.
* `start_time` - (String) Cluster startup time.
* `status` - (String) The cluster status.
* `stop_time` - (String) Cluster stop time.
* `tags` - (Map) A mapping of tags to assign to the resource.
* `user_defined_emr_ecs_role` - (String) The EMR permission name used.
* `user_id` - (String) The user ID.
* `vpc_id` - (String) The VPC ID.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The zone ID.

---

### `clusters-access_info`

The access_info supports the following attributes:

* `zk_links` - Link address information list of ZooKeeper.

---

### `clusters-access_info-zk_links`

The zk_links supports the following attributes:

* `link` - (String) The access link address of ZooKeeper.
* `port` - (String) The port of ZooKeeper.

---

### `clusters-bootstrap_action_list`

The bootstrap_action_list supports the following attributes:

* `arg` - (String) Parameters of the boot operation.
* `name` - (String) The name of the boot operation.
* `path` - (String) Boot operation script path.

---

### `clusters-host_group_list`

The host_group_list supports the following attributes:

* `band_width` - (String) Bandwidth.
* `charge_type` - (String) Payment Type.
* `cpu_core` - (Int) The number of CPU cores.
* `disk_capacity` - (Int) Data disk capacity.
* `disk_count` - (Int) The number of data disks.
* `disk_type` - (String) System disk type.
* `host_group_change_type` - (String) The current operation type of the machine Group.
* `host_group_id` - (String) The ID of the machine group.
* `host_group_name` - (String) The name of the machine group.
* `host_group_type` - (String) Role of host in cluster.
* `instance_type` - (String) Machine Group instance.
* `memory_capacity` - (Int) Memory size.
* `node_count` - (Int) The number of machine group nodes.
* `nodes` - Machine node.
* `period` - (String) Package year and month time (days).

---

### `clusters-host_group_list-nodes`

The nodes supports the following attributes:

* `create_time` - (String) Creation time.
* `disk_infos` - Disk information.
* `emr_expired_time` - (String) The timeout of the EMR.
* `expired_time` - (String) Timeout time.
* `inner_ip` - (String) The Intranet IP of the EMR.
* `instance_id` - (String) The ID of the ECS instance.
* `pub_ip` - (String) Public IP address.
* `status` - (String) Status.
* `support_ipv6` - (Bool) Whether IPV6 is supported.
* `zone_id` - (String) The zone ID.

---

### `clusters-host_group_list-nodes-disk_infos`

The disk_infos supports the following attributes:

* `device` - (String) The disk name.
* `disk_id` - (String) The ID of the disk.
* `disk_name` - (String) The disk name.
* `size` - (Int) Disk capacity.
* `type` - (String) Disk type.

---

### `clusters-host_pool_info`

The host_pool_info supports the following attributes:

* `hp_biz_id` - (String) Machine pool ID.
* `hp_name` - (String) The name of the machine pool.

---

### `clusters-relate_cluster_info`

The relate_cluster_info supports the following attributes:

* `cluster_id` - (String) The ID of the associated cluster.
* `cluster_name` - (String) The name of the associated cluster.
* `cluster_type` - (String) The cluster type of the associated cluster.
* `status` - (String) The status of the associated cluster.

---

### `clusters-software_info`

The software_info supports the following attributes:

* `cluster_type` - (String) Cluster type.
* `emr_ver` - (String) E-MapReduce version number.
* `softwares` - Service list.

---

### `clusters-software_info-softwares`

The softwares supports the following attributes:

* `display_name` - (String) The name of the service.
* `name` - (String) The internal name of the service.
* `only_display` - (Bool) Whether it shows.
* `start_tpe` - (Int) Startup type.
* `version` - (String) Service version.
