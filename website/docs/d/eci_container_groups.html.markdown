---
subcategory: "Elastic Container Instance (ECI)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eci_container_groups"
sidebar_current: "docs-alicloud-datasource-eci-container-groups"
description: |-
  Provides a list of Eci Container Groups to the user.
---

# alicloud_eci_container_groups

This data source provides the Eci Container Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.111.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_eci_container_groups" "example" {
  ids = ["example_value"]
}

output "first_eci_container_group_id" {
  value = data.alicloud_eci_container_groups.example.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `container_group_name` - (Optional, String) The name of ContainerGroup.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List) A list of Container Group IDs.
* `limit` - (Optional, Int) The maximum number of resources returned in the response. Default value: `20`. Maximum value: `20`. The number of returned results is no greater than the specified number.
* `name_regex` - (Optional, String) A regex string to filter results by Container Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group to which the container group belongs. If you have not specified a resource group for the container group, it is added to the default resource group.
* `status` - (Optional, String) The status list. For more information, see the description of ContainerGroup arrays. Valid values: `Pending`, `Running`, `ScheduleFailed`, `Scheduling`, `Succeeded`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `vswitch_id` - (Optional, String) The ID of the vSwitch. Currently, container groups can only be deployed in VPC networks.
* `with_event` - (Optional, Bool) Whether to return container group events.
* `zone_id` - (Optional, String) The ID of the zone where you want to deploy the container group. If no value is specified, the system assigns a zone to the container group. By default, no value is specified.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Container Group names.
* `groups` - A list of Eci Container Groups.

---

### `groups`

The groups supports the following attributes:

* `container_group_id` - (String) The id if ContainerGroup.
* `container_group_name` - (String) The name of ContainerGroup.
* `containers` - A list of containers.
* `cpu` - (Float) The amount of CPU resources allocated to the container group.
* `dns_config` - The DNS settings.
* `eci_security_context` - The security context of the container group.
* `eni_instance_id` - (String) The ID of the ENI instance.
* `events` - The events of the container group. Maximum: `50`.
* `expired_time` - (String) The time when the container group failed to run due to overdue payments. The timestamp follows the UTC and RFC3339 formats.
* `failed_time` - (String) The time when the container failed to run tasks. The timestamp follows the UTC and RFC3339 formats.
* `host_aliases` - The mapping between host names and IP addresses for a container in the container group.
* `id` - (String) The ID of the Container Group.
* `init_containers` -  A list of init containers.
* `instance_type` - (String) The type of the ECS instance.
* `internet_ip` - (String) The public IP address of the container group.
* `intranet_ip` - (String) The internal IP address of the container group.
* `ipv6_address` - (String) The IPv6 address.
* `memory` - (Float) The amount of memory resources allocated to the container group.
* `discount` - (Int) The discount of the container group.
* `ram_role_name` - (String) The RAM role that the container group assumes. ECI and ECS share the same RAM role.
* `resource_group_id` - (String) The ID of the resource group to which the container group belongs. If you have not specified a resource group for the container group, it is added to the default resource group.
* `restart_policy` - (String) The restart policy of the container group.
* `security_group_id` - (String) The ID of the security group.
* `status` - (String) The status of container.
* `succeeded_time` - (String) The time when all containers in the container group completed running the specified tasks. The timestamp follows the UTC and RFC 3339 formats. For example, 2018-08-02T15:00:00Z.
* `tags` - (Map) The tags attached to the container group. Each tag is a key-value pair. You can attach up to 20 tags to a container group.
* `volumes` - The information about the mounted volume. You can mount up to 20 volumes.
* `vpc_id` - (String) The if of vpc.
* `vswitch_id` - (String) The vswitch id.
* `zone_id` - (String) The IDs of the zones where the container groups are deployed. If this parameter is not set, the system automatically selects the zones. By default, no value is specified.

---

### `groups-containers`

The containers supports the following attributes:

* `ready` - (Bool) Indicates whether the container is ready.
* `commands` - (List) The commands run by the container. You can define a maximum of 20 commands. Minimum length per string: 256 characters.
* `cpu` - (Float) The amount of CPU resources allocated to the container.
* `ports` - The list of exposed ports and protocols. Maximum: 100.
* `volume_mounts` - The list of volumes mounted to the container.
* `args` - (List) The arguments passed to the commands. Maximum: `10`.
* `image_pull_policy` - (String) The policy for pulling an image.
* `working_dir` - (String) The working directory of the container.
* `image` - (String) The image of the container.
* `memory` - (Float) The amount of memory resources allocated to the container.
* `name` - (String) The name of the container.
* `restart_count` - (Int) The number of times that the container has restarted.
* `environment_vars` - The environment variables.
* `gpu` - (Int) The amount of GPU resources allocated to the container.

---

### `groups-containers-ports`

The ports supports the following attributes:

* `port` - (Int) The port number. Valid values: `1` to `65535`.
* `protocol` - (String) Valid values: `TCP` and `UDP`.

---

### `groups-containers-volume_mounts`

The volume_mounts supports the following attributes:

* `mount_path` - (String) The directory of the mounted volume. Data under this directory will be overwritten by the data in the volume.
* `name` - (String) The name of the volume. The name is the same as the volume you selected when you purchased the container.
* `read_only` - (Bool) Default value: `false`.

---

### `groups-containers-environment_vars`

The environment_vars supports the following attributes:

* `key` - (String) The name of the variable.
* `value` - (String) The value of the variable.

---

### `groups-dns_config`

The dns_config supports the following attributes:

* `name_servers` - (List) The list of DNS server IP addresses.
* `options` - The list of objects. Each object is a name-value pair. The value is optional.
* `searches` - (List) The list of DNS lookup domains.

---

### `groups-dns_config-options`

The options supports the following attributes:

* `name` - (String) The name of the object variable.
* `value` - (String) The value of the object variable.

---

### `groups-eci_security_context`

The eci_security_context supports the following attributes:

* `sysctls` - The system information.

---

### `groups-eci_security_context-sysctls`

The sysctls supports the following attributes:

* `name` - (String) The name of the variable.
* `value` - (String) The value of the variable.

---

### `groups-events`

The events supports the following attributes:

* `count` - (Int) The number of events.
* `first_timestamp` - (String) The time when the event started.
* `last_timestamp` - (String) The time when the event ended.
* `message` - (String) The content of the event.
* `name` - (String) The name of the object to which the event belongs.
* `reason` - (String) The name of the event.
* `type` - (String) The type of the event. Valid values: `Normal` and `Warning`.

---

### `groups-host_aliases`

The host_aliases supports the following attributes:

* `hostnames` - (List) The name of the host.
* `ip` - (String) The IP address of the container.

---

### `groups-init_containers`

The init_containers supports the following attributes:

* `image_pull_policy` - (String) The policy for pulling an image.
* `ports` - The exposed ports and protocols. Maximum: `100`.
* `volume_mounts` - The list of volumes mounted to the container.
* `working_dir` - (String) The working directory of the container.
* `commands` - (List) The commands run by the container.
* `cpu` - (Float) The amount of CPU resources allocated to the container.
* `environment_vars` - The environment variables.
* `gpu` - (Int) The amount of GPU resources allocated to the container.
* `memory` - (Float) The amount of memory resources allocated to the container.
* `args` - (List) The arguments passed to the commands.
* `image` - (String) The image of the container.
* `restart_count` - (Int) The number of times that the container has restarted.
* `name` - (String) The name of the init container.
* `ready` - (Bool) Indicates whether the container is ready.

---

### `groups-init_containers-ports`

The ports supports the following attributes:

* `port` - (Int) The port number. Valid values: `1` to `65535`.
* `protocol` - (String) Valid values: `TCP` and `UDP`.

---

### `groups-init_containers-volume_mounts`

The volume_mounts supports the following attributes:

* `mount_path` - (String) The directory of the mounted volume. Data under this directory will be overwritten by the data in the volume.
* `name` - (String) The name of the volume. The name is the same as the volume you selected when you purchased the container.
* `read_only` - (Bool) Default value: `false`.

---

### `groups-init_containers-environment_vars`

The environment_vars supports the following attributes:

* `value` - (String) The value of the variable.
* `key` - (String) The name of the variable.

---

### `groups-volumes`

The volumes supports the following attributes:

* `disk_volume_disk_id` - (String) The ID of DiskVolume.
* `disk_volume_fs_type` - (String) The type of DiskVolume.
* `flex_volume_driver` - (String) The name of the FlexVolume driver.
* `flex_volume_options` - (String) The list of FlexVolume objects.
* `nfs_volume_path` - (String) The path to the NFS volume.
* `nfs_volume_read_only` - (Bool) Default value: `false`.
* `nfs_volume_server` - (String) The address of the NFS server.
* `config_file_volume_config_file_to_paths` - The list of configuration file paths.
* `flex_volume_fs_type` - (String) The type of the mounted file system. The default value is determined by the script of FlexVolume.
* `name` - (String) The name of the volume.
* `type` - (String) The type of the volume. Currently, the following types of volumes are supported: EmptyDirVolume, NFSVolume, ConfigFileVolume, and FlexVolume.

---

### `groups-volumes-config_file_volume_config_file_to_paths`

The config_file_volume_config_file_to_paths supports the following attributes:

* `content` - (String) The content of the configuration file. Maximum size: 32 KB.
* `path` - (String) The relative file path.
