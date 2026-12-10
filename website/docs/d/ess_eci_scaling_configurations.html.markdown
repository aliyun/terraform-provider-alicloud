---
subcategory: "Auto Scaling"
layout: "alicloud"
page_title: "Alicloud: alicloud_ess_eci_scaling_configurations"
sidebar_current: "docs-alicloud_ess_eci_scaling_configurations"
description: |-
    Provides a list of ECI scaling configurations available to the user.
---

# alicloud_ess_eci_scaling_configurations

This data source provides available ECI scaling configuration resources.

-> **NOTE:** Available since v1.294.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

locals {
  name = "${var.name}-${random_integer.default.result}"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_efficiency"
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = local.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = local.name
}

resource "alicloud_security_group" "default" {
  security_group_name = local.name
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_ess_scaling_group" "default" {
  min_size           = 0
  max_size           = 1
  scaling_group_name = local.name
  removal_policies   = ["OldestInstance", "NewestInstance"]
  vswitch_ids        = [alicloud_vswitch.default.id]
  group_type         = "ECI"
}

resource "alicloud_ess_eci_scaling_configuration" "default" {
  scaling_group_id     = alicloud_ess_scaling_group.default.id
  cpu                  = 2
  memory               = 4
  security_group_id    = alicloud_security_group.default.id
  force_delete         = true
  active               = true
  container_group_name = local.name
  containers {
    name  = "container-1"
    image = "registry-vpc.cn-hangzhou.aliyuncs.com/eci_open/alpine:3.5"
  }
}

data "alicloud_ess_eci_scaling_configurations" "default" {
  scaling_group_id = alicloud_ess_scaling_group.default.id
  ids              = [alicloud_ess_eci_scaling_configuration.default.id]
  name_regex       = var.name
}

output "first_scaling_configuration" {
  value = data.alicloud_ess_eci_scaling_configurations.default.configurations[0].id
}
```

## Argument Reference

The following arguments are supported:

* `scaling_group_id` - (Optional, String) ID of the scaling group to which the scaling configurations belong.
* `name_regex` - (Optional, String) A regex string to filter scaling configurations by name.
* `ids` - (Optional, Computed, List) A list of scaling configuration IDs.
* `output_file` - (Optional, String) File name where to save data source results after running `terraform plan`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of scaling configuration IDs.
* `names` - (List) A list of scaling configuration names.
* `configurations` - A list of ECI scaling configurations.

---

### `configurations`

The configurations supports the following attributes:

* `id` - (String) ID of the scaling configuration.
* `scaling_group_id` - (String) ID of the scaling group.
* `scaling_configuration_name` - (String) Name of the scaling configuration.
* `description` - (String) Description of the scaling configuration.
* `security_group_id` - (String) ID of the security group.
* `container_group_name` - (String) Name of the container group.
* `restart_policy` - (String) Restart policy for containers.
* `cpu` - (Float) CPU size of the container group.
* `memory` - (Float) Memory size of the container group.
* `resource_group_id` - (String) ID of the resource group.
* `dns_policy` - (String) DNS policy of the container group.
* `cost_optimization` - (Bool) Whether cost optimization is enabled.
* `enable_sls` - (Bool) Whether Simple Log Service is enabled.
* `instance_family_level` - (String) Instance family level.
* `image_snapshot_id` - (String) ID of the image cache.
* `ram_role_name` - (String) Name of the RAM role.
* `termination_grace_period_seconds` - (Int) Grace period before container termination.
* `auto_match_image_cache` - (Bool) Whether to automatically match image caches.
* `ipv6_address_count` - (Int) Number of IPv6 addresses.
* `cpu_options_core` - (Int) Number of CPU cores.
* `cpu_options_threads_per_core` - (Int) Number of threads per CPU core.
* `active_deadline_seconds` - (Int) Maximum running time of the container group.
* `spot_strategy` - (String) Spot strategy.
* `spot_price_limit` - (Float) Maximum hourly spot price.
* `auto_create_eip` - (Bool) Whether to automatically create an EIP.
* `eip_bandwidth` - (Int) EIP bandwidth.
* `host_name` - (String) Hostname of the container group.
* `ingress_bandwidth` - (Int) Ingress bandwidth.
* `egress_bandwidth` - (Int) Egress bandwidth.
* `ephemeral_storage` - (Int) Ephemeral storage size.
* `load_balancer_weight` - (Int) Weight of the container group in a load balancer.
* `tags` - (Optional, Map) Tags of the scaling configuration.
* `instance_types` - (List) Instance types.
* `creation_time` - (String) Creation time of the scaling configuration.
* `lifecycle_state` - (String) Lifecycle state of the scaling configuration.
* `acr_registry_infos` - ACR registry information.
* `image_registry_credentials` - Image registry credentials.
* `dns_config_options` - DNS configuration options.
* `security_context_sysctls` - Security context sysctls.
* `containers` - Containers in the container group.
* `init_containers` - Init containers in the container group.
* `volumes` - Volumes in the container group.
* `host_aliases` - Host aliases.

---

### `configurations-acr_registry_infos`

The acr_registry_infos supports the following attributes:

* `domains` - (List) Domains of the ACR registry.
* `instance_name` - (String) Name of the ACR instance.
* `instance_id` - (String) ID of the ACR instance.
* `region_id` - (String) Region ID of the ACR instance.

---

### `configurations-image_registry_credentials`

The image_registry_credentials supports the following attributes:

* `password` - (Sensitive, String) Password of the image registry.
* `server` - (String) Server address of the image registry.
* `username` - (String) Username of the image registry.

---

### `configurations-dns_config_options`

The dns_config_options supports the following attributes:

* `name` - (String) Name of the option.
* `value` - (String) Value of the option.

---

### `configurations-security_context_sysctls`

The security_context_sysctls supports the following attributes:

* `name` - (String) Name of the sysctl.
* `value` - (String) Value of the sysctl.

---

### `configurations-containers`

The containers supports the following attributes:

* `security_context_capability_adds` - (List) Linux capabilities to add.
* `lifecycle_pre_stop_handler_execs` - (List) Commands run before the container stops.
* `security_context_read_only_root_file_system` - (Bool) Whether the root file system is read-only.
* `tty` - (Bool) Whether to allocate a TTY.
* `stdin` - (Bool) Whether to allocate stdin.
* `security_context_run_as_user` - (Int) UID to run the container as.
* `ports` - Ports exposed by the container.
* `environment_vars` - Environment variables.
* `working_dir` - (String) Working directory.
* `args` - (List) Arguments passed to the container.
* `cpu` - (Float) CPU size.
* `gpu` - (Int) Number of GPUs.
* `memory` - (Float) Memory size.
* `name` - (String) Name of the container.
* `image` - (String) Container image.
* `image_pull_policy` - (String) Image pull policy.
* `volume_mounts` - Volume mounts.
* `commands` - (List) Commands run by the container.
* `liveness_probe_exec_commands` - (List) Commands in the liveness probe.
* `liveness_probe_period_seconds` - (Int) Liveness probe period.
* `liveness_probe_http_get_path` - (String) HTTP path in the liveness probe.
* `liveness_probe_failure_threshold` - (Int) Liveness probe failure threshold.
* `liveness_probe_initial_delay_seconds` - (Int) Liveness probe initial delay.
* `liveness_probe_http_get_port` - (Int) HTTP port in the liveness probe.
* `liveness_probe_http_get_scheme` - (String) HTTP scheme in the liveness probe.
* `liveness_probe_tcp_socket_port` - (Int) TCP socket port in the liveness probe.
* `liveness_probe_success_threshold` - (Int) Liveness probe success threshold.
* `liveness_probe_timeout_seconds` - (Int) Liveness probe timeout.
* `readiness_probe_exec_commands` - (List) Commands in the readiness probe.
* `readiness_probe_period_seconds` - (Int) Readiness probe period.
* `readiness_probe_http_get_path` - (String) HTTP path in the readiness probe.
* `readiness_probe_failure_threshold` - (Int) Readiness probe failure threshold.
* `readiness_probe_initial_delay_seconds` - (Int) Readiness probe initial delay.
* `readiness_probe_http_get_port` - (Int) HTTP port in the readiness probe.
* `readiness_probe_http_get_scheme` - (String) HTTP scheme in the readiness probe.
* `readiness_probe_tcp_socket_port` - (Int) TCP socket port in the readiness probe.
* `readiness_probe_success_threshold` - (Int) Readiness probe success threshold.
* `readiness_probe_timeout_seconds` - (Int) Readiness probe timeout.

---

### `configurations-containers-ports`

The ports supports the following attributes:

* `port` - (Int) Port number.
* `protocol` - (String) Protocol of the port.

---

### `configurations-containers-environment_vars`

The environment_vars supports the following attributes:

* `key` - (String) Name of the environment variable.
* `value` - (String) Value of the environment variable.
* `field_ref_field_path` - (String) Field reference path.

---

### `configurations-containers-volume_mounts`

The volume_mounts supports the following attributes:

* `mount_path` - (String) Path where the volume is mounted.
* `mount_propagation` - (String) Mount propagation mode.
* `sub_path` - (String) Subpath within the volume.
* `name` - (String) Name of the volume.
* `read_only` - (Bool) Whether the mount is read-only.

---

### `configurations-init_containers`

The init_containers supports the following attributes:

* `security_context_capability_adds` - (List) Linux capabilities to add.
* `security_context_read_only_root_file_system` - (Bool) Whether the root file system is read-only.
* `security_context_run_as_user` - (Int) UID to run the container as.
* `ports` - Ports exposed by the init container.
* `environment_vars` - Environment variables.
* `working_dir` - (String) Working directory.
* `args` - (List) Arguments passed to the init container.
* `cpu` - (Float) CPU size.
* `gpu` - (Int) Number of GPUs.
* `memory` - (Float) Memory size.
* `name` - (String) Name of the init container.
* `image` - (String) Init container image.
* `image_pull_policy` - (String) Image pull policy.
* `volume_mounts` - Volume mounts.
* `commands` - (List) Commands run by the init container.

---

### `configurations-init_containers-ports`

The ports supports the following attributes:

* `port` - (Int) Port number.
* `protocol` - (String) Protocol of the port.

---

### `configurations-init_containers-environment_vars`

The environment_vars supports the following attributes:

* `key` - (String) Name of the environment variable.
* `value` - (String) Value of the environment variable.
* `field_ref_field_path` - (String) Field reference path.

---

### `configurations-init_containers-volume_mounts`

The volume_mounts supports the following attributes:

* `mount_path` - (String) Path where the volume is mounted.
* `mount_propagation` - (String) Mount propagation mode.
* `sub_path` - (String) Subpath within the volume.
* `name` - (String) Name of the volume.
* `read_only` - (Bool) Whether the mount is read-only.

---

### `configurations-volumes`

The volumes supports the following attributes:

* `config_file_volume_config_file_to_paths` - Files mounted from a config file volume.
* `disk_volume_disk_id` - (String) ID of the disk volume.
* `host_path_volume_type` - (String) Type of the host path volume.
* `host_path_volume_path` - (String) Path of the host path volume.
* `config_file_volume_default_mode` - (Int) Default mode of config file volume files.
* `empty_dir_volume_medium` - (String) Storage medium for the empty directory volume.
* `empty_dir_volume_size_limit` - (String) Size limit of the empty directory volume.
* `disk_volume_fs_type` - (String) File system type of the disk volume.
* `disk_volume_disk_size` - (Int) Size of the disk volume.
* `flex_volume_driver` - (String) Driver of the FlexVolume.
* `flex_volume_fs_type` - (String) File system type of the FlexVolume.
* `flex_volume_options` - (String) Options of the FlexVolume.
* `nfs_volume_path` - (String) Path of the NFS volume.
* `nfs_volume_read_only` - (Bool) Whether the NFS volume is read-only.
* `nfs_volume_server` - (String) Server of the NFS volume.
* `name` - (String) Name of the volume.
* `type` - (String) Type of the volume.

---

### `configurations-volumes-config_file_volume_config_file_to_paths`

The config_file_volume_config_file_to_paths supports the following attributes:

* `content` - (String) File content.
* `path` - (String) Destination path.
* `mode` - (Int) File mode.

---

### `configurations-host_aliases`

The host_aliases supports the following attributes:

* `hostnames` - (List) Hostnames for the alias.
* `ip` - (String) IP address for the alias.
