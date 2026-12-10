---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_network_interface_permissions"
sidebar_current: "docs-alicloud-datasource-ecs-network-interface-permissions"
description: |-
  Provides a list of Ecs Network Interface Permissions to the user.
---

# alicloud_ecs_network_interface_permissions

This data source provides the Ecs Network Interface Permissions of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.166.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_ecs_network_interface_permissions" "ids" {
  ids                  = ["example_value"]
  network_interface_id = "example_value"
}
output "ecs_network_interface_permission_id_1" {
  value = data.alicloud_ecs_network_interface_permissions.ids.permissions.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Network Interface Permission IDs.
* `network_interface_id` - (Required, String) The ID of the network interface.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The Status of the Network Interface Permissions. Valid values: `Granted`, `Pending`, `Revoked`, `Revoking`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `permissions` - A list of Ecs Network Interface Permissions.

---

### `permissions`

The permissions supports the following attributes:

* `account_id` - (String) Alibaba Cloud Partner (Certified ISV) account ID or individual user ID.
* `id` - (String) The ID of the Network Interface Permission.
* `network_interface_id` - (String) The ID of the network interface.
* `network_interface_permission_id` - (String) The ID of the Network Interface Permissions.
* `permission` - (String) The permissions of the Network Interface.
* `service_name` - (String) Alibaba Cloud service name.
* `status` - (String) The Status of the Network Interface Permissions.
