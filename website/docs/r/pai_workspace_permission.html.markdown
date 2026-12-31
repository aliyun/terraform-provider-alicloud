---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_permission"
description: |-
  Provides a Alicloud PAI Workspace Permission resource.
---

# alicloud_pai_workspace_permission

Provides a PAI Workspace Permission resource. The resource reads the rules of one permission code in a workspace. It does not create, update or delete any cloud object.

For information about PAI Workspace Permission and how to use it, see [What is Permission](https://www.alibabacloud.com/help/en/pai/developer-reference/api-aiworkspace-2021-02-04-getpermission).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The PAI Workspace Permission API is read-only. Creating this resource records the selected `workspace_id` and `permission_code` in Terraform state and reads the permission rules from the cloud. Destroying it removes the resource from Terraform state only; it does not delete the permission or any other cloud object.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform_example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.name
  display_name   = var.name
  workspace_name = "${var.name}_${random_integer.default.result}"
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_permission" "default" {
  workspace_id    = alicloud_pai_workspace_workspace.default.id
  permission_code = "PaiDLC:ListJobs"
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, ForceNew, String) The ID of the PAI workspace. Changing this forces a new resource.
* `permission_code` - (Required, ForceNew, String) The region-unique code of the permission, for example `PaiDLC:ListJobs`. See [ListPermissions](https://www.alibabacloud.com/help/en/pai/developer-reference/api-aiworkspace-2021-02-04-listpermissions) for the available codes. Changing this forces a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the resource, in the format `<workspace_id>:<permission_code>`.
* `permission_rule_accessibilities` - (Computed, List) The `Accessibility` values of the permission rules, in the same order as `permission_rule_entity_access_types`. Valid values: `PUBLIC`, `PRIVATE`, `ANY`. `PUBLIC` allows every member of the workspace to access the instance, `PRIVATE` allows only the creator, and `ANY` allows both the creator and other members.
* `permission_rule_entity_access_types` - (Computed, List) The `EntityAccessType` values of the permission rules, in the same order as `permission_rule_accessibilities`. Valid values: `CREATOR`, `ANY`, `OTHERS`, `ALL`. `CREATOR` grants access only to the creator, `ANY` grants access to both the creator and other members, `OTHERS` grants access to resources created by other members, and `ALL` grants access to all resources. When the paired `Accessibility` is `PUBLIC`, this value is not used.

## Import

PAI Workspace Permission can be imported using the ID, which consists of `workspace_id` and `permission_code` separated by a colon, e.g.

```shell
$ terraform import alicloud_pai_workspace_permission.example <workspace_id>:<permission_code>
```

Because `permission_code` can itself contain a colon (for example `PaiDLC:ListJobs`), the import ID is split at the first colon.
