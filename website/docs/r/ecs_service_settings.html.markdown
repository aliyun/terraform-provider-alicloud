---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_service_settings"
description: |-
  Provides an Alicloud Ecs Service Settings resource.
---

# alicloud_ecs_service_settings

Provides an Ecs Service Settings resource.

Manages the Cloud Assistant agent upgrade configuration and the Cloud Assistant agent resource usage configuration for an Alibaba Cloud account. The resource identity and API requests are scoped to one region, but `agent_upgrade_disable_upgrade` is an account-wide switch.

For information about Ecs Service Settings and how to use it, see [What is Cloud Assistant Service Settings](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/ModifyCloudAssistantSettings).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** `agent_upgrade_disable_upgrade` applies to every ECS instance in the account and does not support per-instance exemptions. Terraform resources in different regions or state files do not have independent disable-upgrade switches and can overwrite one another. Use one authoritative configuration for this argument and avoid concurrent management.

-> **NOTE:** The Cloud Assistant Session Manager switch is managed by the existing `alicloud_ecs_session_manager_status` resource and is not part of this resource.

-> **NOTE:** The settings have no delete API. `terraform destroy` only removes the resource from the Terraform state and the current settings remain on the cloud. Set the attributes to the documented default values in your configuration before destroying if they must be reset.

-> **NOTE:** Only attributes present in the configuration are sent to the API. Removing an attribute from the configuration keeps its current value on the cloud; it does not reset the attribute to its default.

-> **NOTE:** The resource usage configuration takes effect only when the Cloud Assistant Agent version is not lower than `2.1.4.1065` on Windows or `2.2.4.1065` on Linux.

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

resource "alicloud_ecs_service_settings" "default" {
  agent_upgrade_disable_upgrade       = false
  agent_upgrade_bootstrap_upgrade     = true
  resource_usage_cpu_limit            = 20
  resource_usage_memory_limit         = "50MB"
  resource_usage_overload_limit       = 3
  resource_usage_log_file_count_limit = 30
  resource_usage_log_size_limit       = "100MB"
  resource_usage_keep_script_file     = false
}
```

## Argument Reference

The following arguments are supported:

* `region_id` - (Optional, Computed, ForceNew, String, Available since v2.9.0) The region ID of the service settings. If omitted, the provider `region` is used. Changing this forces a new resource to be created.
* `agent_upgrade_disable_upgrade` - (Optional, Computed, Bool, Available since v2.9.0) Whether the Cloud Assistant Agent is prohibited from checking and performing updates. This account-wide setting applies to every ECS instance in the account, does not support per-instance exemptions, and competes across regions and Terraform state files. Defaults to `false`. Takes effect only when the Cloud Assistant Agent version is not lower than `2.1.4.1065` on Windows or `2.2.4.1065` on Linux.
* `agent_upgrade_bootstrap_upgrade` - (Optional, Computed, Bool, Available since v2.9.0) Whether the Cloud Assistant Agent checks the version and updates immediately when it starts. Defaults to `true`. Takes effect only when the Cloud Assistant Agent version is not lower than `2.1.4.1065` on Windows or `2.2.4.1065` on Linux.
* `resource_usage_cpu_limit` - (Optional, Computed, Int, Available since v2.9.0) The maximum CPU usage of the Cloud Assistant Agent main process in percentage. Valid values: `10`-`95`. Defaults to `20`.
* `resource_usage_memory_limit` - (Optional, Computed, String, Available since v2.9.0) The maximum memory usage of the Cloud Assistant Agent main process. The unit (`B`, `KB` or `MB`) must be specified. Valid values: `35MB`-`1024MB`. Defaults to `50MB`.
* `resource_usage_overload_limit` - (Optional, Computed, Int, Available since v2.9.0) The maximum number of consecutive times that the CPU or memory usage exceeds the limit before the Cloud Assistant Agent terminates. Minimum value: `3`. Defaults to `3`.
* `resource_usage_log_file_count_limit` - (Optional, Computed, Int, Available since v2.9.0) The maximum number of Cloud Assistant log files to keep. Valid values: `7`-`365`. Defaults to `30`.
* `resource_usage_log_size_limit` - (Optional, Computed, String, Available since v2.9.0) The size limit of a single Cloud Assistant log file. The unit (`B`, `KB` or `MB`) must be specified. Valid values: `10MB`-`1024MB`. Defaults to `100MB`.
* `resource_usage_keep_script_file` - (Optional, Computed, Bool, Available since v2.9.0) Whether to keep the script file in the Cloud Assistant directory after the command is executed. Defaults to `false`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above. The value is the region ID.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when modifying the Service Settings.
* `update` - (Defaults to 5 mins) Used when updating the Service Settings.

## Import

Ecs Service Settings can be imported using the region ID, e.g.

```shell
$ terraform import alicloud_ecs_service_settings.example cn-hangzhou
```
