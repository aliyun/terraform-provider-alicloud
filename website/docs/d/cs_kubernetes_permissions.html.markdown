---
subcategory: "Container Service for Kubernetes (ACK)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cs_kubernetes_permissions"
sidebar_current: "docs-alicloud-datasource-cs-kubernetes-permissions"
description: |-
  Provides a list of Ram user permissions.
---

# alicloud_cs_kubernetes_permissions

This data source provides a list of Ram user permissions.

-> **NOTE:** Available since v1.122.0.

## Example Usage

```terraform
# Declare the data source
data "alicloud_ram_users" "default" {
}

# permissions
data "alicloud_cs_kubernetes_permissions" "default" {
  uid = data.alicloud_ram_users.default.users.0.id
}

output "permissions" {
  value = data.alicloud_cs_kubernetes_permissions.default.permissions
}
```

## Argument Reference

The following arguments are supported.

* `uid` - (Required, String) The ID of the RAM user. If you want to query the permissions of a RAM role, specify the ID of the RAM role.

## Attributes Reference

* `id` - Resource ID.
* `uid` - (String) The ID of the RAM user. If you want to query the permissions of a RAM role, specify the ID of the RAM role.
* `permissions` - A list of user permission. See [`permissions`](#permissions) below.

---

### `permissions`

The permissions mapping supports the following:

* `resource_id` - (String) The permission settings to manage ACK clusters.
* `resource_type` - (String) The authorization type. Valid values `cluster`, `namespace` and `console`.
* `role_name` - (String) The name of the predefined role. If a custom role is assigned, the value is the name of the assigined custom role.
* `role_type` - (String) The predefined role. Valid values `all-clusters`, `cluster`, `namespace`.
* `is_owner` - (Bool) Indicates whether the permissions are granted to the cluster owner. Valid values `false`, `true`.
* `is_ram_role` - (Bool) Indicates whether the permissions are granted to the RAM role. Valid values `false`, `true`.
