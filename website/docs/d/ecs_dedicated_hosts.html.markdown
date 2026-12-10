---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_dedicated_hosts"
sidebar_current: "docs-alicloud-datasource-ecs-dedicated-hosts"
description: |-
  Provides a list of ECS Dedicated Hosts to the user.
---

# alicloud_ecs_dedicated_hosts

This data source provides the ECS Dedicated Hosts of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.91.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_ecs_dedicated_host" "default" {
  dedicated_host_type   = "ddh.c5"
  description           = "From_Terraform"
  dedicated_host_name   = var.name
  action_on_maintenance = "Migrate"
  tags = {
    Create = "TF"
    For    = "ddh-test",
  }
}

data "alicloud_ecs_dedicated_hosts" "ids" {
  ids = [alicloud_ecs_dedicated_host.default.id]
}

output "ecs_dedicated_host_id_0" {
  value = data.alicloud_ecs_dedicated_hosts.ids.hosts.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of ECS Dedicated Host ids.
* `name_regex` - (Optional, String) A regex string to filter results by the ECS Dedicated Host name.
* `dedicated_host_id` - (Optional, String) The ID of ECS Dedicated Host.
* `dedicated_host_name` - (Optional, String) The name of ECS Dedicated Host.
* `dedicated_host_type` - (Optional, String) The type of the dedicated host.
* `operation_locks` - (Optional, Available since v1.123.1) The reason why the dedicated host resource is locked. See [`operation_locks`](#operation_locks) below.
* `resource_group_id` - (Optional, String) The ID of the resource group to which the ECS Dedicated Host belongs.
* `status` - (Optional, String) The status of the ECS Dedicated Host. Valid Value: `Available`, `Creating`, `PermanentFailure`, `Released`, `UnderAssessment`. Valid values: `Available`, `Creating`, `PermanentFailure`, `Released`, `UnderAssessment`.
* `zone_id` - (Optional, String) The zone ID of the ECS Dedicated Host.
* `tags` - (Optional, ForceNew, Map) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) Save the result to the file.

---

### `operation_locks`

The operation_locks supports the following:

* `lock_reason` - (Optional, String) The reason why the dedicated host resource is locked.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` -  (List) A list of ECS Dedicated Host names.
* `hosts` - A list of ECS Dedicated Hosts.

---

### `hosts`

The hosts supports the following attributes:

* `id` - (String) ID of the ECS Dedicated Host.
* `action_on_maintenance` - (String) The policy used to migrate the instances from the dedicated host when the dedicated host fails or needs to be repaired online.
* `auto_placement` - (String) Specifies whether to add the dedicated host to the resource pool for automatic deployment.
* `auto_release_time` - (String) The automatic release time of the dedicated host.
* `cores` - (Int) A mapping of tags to assign to the resource.
* `dedicated_host_id` - (String) ID of the ECS Dedicated Host.
* `dedicated_host_name` - (String) The name of the dedicated host.
* `dedicated_host_type` - (String) The type of the dedicated host.
* `description` - (String) The description of the dedicated host.
* `expired_time` - (String) The expiration time of the subscription dedicated host.
* `gpu_spec` - (String) The GPU model.
* `machine_id` - (String) The machine code of the dedicated host.
* `payment_type` - (String) The billing method of the dedicated host.
* `physical_gpus` - (Int) The number of physical GPUs.
* `resource_group_id` - (String) The ID of the resource group to which the dedicated host belongs.
* `sale_cycle` - (String) The unit of the subscription billing method.
* `sockets` - (Int) The number of physical CPUs.
* `status` - (String) The service status of the dedicated host.
* `supported_instance_types_list` - (List) The list of ECS instance.
* `tags` - (Map) The tags of the dedicated host.
* `zone_id` - (String) The zone id of the dedicated host.
* `capacity` - (Available since v1.123.1) A collection of proprietary host performance indicators.
* `cpu_over_commit_ratio` - (Float, Available since v1.123.1) CPU oversold ratio.
* `network_attributes` - dedicated host network parameters.
* `operation_locks` - (Available since v1.123.1) The `operation_locks`.
* `supported_instance_type_families` - (List, Available since v1.123.1) ECS instance type family supported by the dedicated host.
* `supported_custom_instance_type_families` - (List, Available since v1.123.1) A custom instance type family supported by a dedicated host.
* `instances` - (Available since v1.250.0) The ECS instances that were created on the dedicated host.

---

### `hosts-capacity`

The capacity supports the following attributes:

* `available_local_storage` - (Int) The remaining local disk capacity. Unit: GiB.
* `available_memory` - (Float) The remaining memory capacity, unit: GiB.
* `available_vcpus` - (Int) The number of remaining vCPU cores.
* `available_vgpus` - (Int) The number of available virtual GPUs.
* `local_storage_category` - (String) Local disk type.
* `total_local_storage` - (Int) The total capacity of the local disk, in GiB.
* `total_memory` - (Float) The total memory capacity, unit: GiB.
* `total_vcpus` - (Int) The total number of vCPU cores.
* `total_vgpus` - (Int) The total number of virtual GPUs.

---

### `hosts-network_attributes`

The network_attributes supports the following attributes:

* `slb_udp_timeout` - (Int) The timeout period for a UDP session between Server Load Balancer (SLB) and the dedicated host. Unit: seconds.
* `udp_timeout` - (Int, Available since v1.123.1) The timeout period for a UDP session between a user and an Alibaba Cloud service on the dedicated host. Unit: seconds.

---

### `hosts-operation_locks`

The operation_locks supports the following attributes:

* `lock_reason` - (String) The reason why the dedicated host resource is locked.

---

### `hosts-instances`

The instances supports the following attributes:

* `instance_id` - (String) The ID of the ECS instance.
* `instance_type` - (String) The instance type of the ECS instance that was created on the dedicated host.
* `socket_id` - (String) The ID of the socket to which the ECS instance belongs.
* `instance_owner_id` - (Int) The ID of the ECS instance owner.
