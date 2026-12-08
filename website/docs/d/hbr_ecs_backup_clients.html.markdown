---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_ecs_backup_clients"
sidebar_current: "docs-alicloud-datasource-hbr-ecs-backup-clients"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) Ecs Backup Clients to the user.
---

# alicloud_hbr_ecs_backup_clients

This data source provides the Hbr Ecs File Backup Clients of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.132.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_instances" "default" {
  name_regex = "ecs_instance_name"
  status     = "Running"
}

data "alicloud_hbr_ecs_backup_clients" "ids" {
  ids          = [alicloud_hbr_ecs_backup_client.default.id]
  instance_ids = [alicloud_hbr_ecs_backup_client.default.instance_id]
}

output "hbr_ecs_backup_client_id_1" {
  value = data.alicloud_hbr_ecs_backup_clients.ids.clients.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Ecs Backup Client IDs.
* `instance_ids` - (Optional, List) A list of ECS Instance IDs.
* `status` - (Optional, String) The status of the resource. Valid values: `ACTIVATED`, `DEACTIVATED`, `INSTALLING`, `INSTALL_FAILED`, `NOT_INSTALLED`, `REGISTERED`, `STOPPED`, `UNINSTALLING`, `UNINSTALL_FAILED`, `UNKNOWN`, `UPGRADE_FAILED`, `UPGRADING`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `clients` - A list of Hbr Ecs Backup Clients.

---

### `clients`

The clients supports the following attributes:

* `id` - (String) The ID of the Ecs Backup Client.
* `instance_id` - (String) The ID of ECS instance. When the client type is ECS file backup client, it indicates the ID of ECS instance. When the client type is a local file backup client, it is a hardware fingerprint generated based on system information.
* `instance_name` - (String) The name of ECS instance.
* `arch_type` - (String) The system architecture of client, only the ECS File Backup Client is available. Valid values: `AMD64` , `386`.
* `backup_status` - (String) Client protected status. Valid values: `UNPROTECTED`, `PROTECTED`.
* `client_type` - (String) The type of client. Valid values: `ECS_CLIENT` (ECS File Backup Client).
* `client_version` - (String) The version of client.
* `create_time` - (String) The creation time of client. Unix time in seconds.
* `data_network_type` - (String) The data plane access point type. Valid Values: `PUBLIC`, `VPC`, `CLASSIC`.
* `data_proxy_setting` - (String) The data plane proxy settings. Valid Values: `DISABLE`, `USE_CONTROL_PROXY`, `CUSTOM`.
  - `USE_CONTROL_PROXY` (Default, the same with control plane)
  - `CUSTOM` (Custom configuration items for the HTTP protocol).
* `ecs_backup_client_id` - (String) The first ID of the resource.
* `hostname` - (String) The hostname of ECS instance.
* `last_heart_beat_time` - (String) The last heartbeat time of client. Unix Time Seconds.
* `max_client_version` - (String) The latest version of client.
* `max_cpu_core` - (String) The number of CPU cores used by a single backup task, 0 means no restrictions.
* `max_worker` - (String) The number of concurrent jobs for a single backup task, 0 means no restrictions.
* `os_type` - (String) The operating system type of client, only the ECS File Backup Client is available. Valid values: `windows`, `linux`.
* `private_ipv4` - (String) Intranet IP address of the instance, only available for ECS file backup client.
* `proxy_host` - (String) Custom data plane proxy server host address.
* `proxy_port` - (String) Custom data plane proxy server host port.
* `proxy_user` - (String) The username of custom data plane proxy server.
* `proxy_password` -  (String) The password of custom data plane proxy server.
* `status` - (String) The status of the resource.
* `updated_time` - (String) The update time of client. Unix Time Seconds.
* `use_https` - (Bool) Indicates whether to use the HTTPS protocol. Valid values: `true`, `false`.
* `zone_id` - (String) The ID of Zone.
