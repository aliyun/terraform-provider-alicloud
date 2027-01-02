---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_default_workspace"
description: |-
  Provides a Alicloud PAI Workspace Default Workspace resource.
---

# alicloud_pai_workspace_default_workspace

Provides a PAI Workspace Default Workspace resource. An account has one default workspace per region; it can be created, read and imported, but its environments cannot be changed after creation, the service assigns its description, and the API has no delete operation.

For information about PAI Workspace Default Workspace and how to use it, see [What is Default Workspace](https://www.alibabacloud.com/help/pai/developer-reference/api-aiworkspace-2021-02-04-getdefaultworkspace).

-> **NOTE:** Available since v2.6.0 (the version is pending confirmation).

-> **NOTE:** The account has at most one default workspace per region. When it already exists, creating this resource adopts it only when `env_types` matches the existing value; configure the existing value, or import the workspace with `terraform import`. Creating it with a different `env_types` fails because the existing singleton cannot be modified.

-> **NOTE:** Destroying this resource only removes it from the Terraform state. The default workspace remains in the account because the API has no delete operation.

-> **NOTE:** Changing `env_types` plans a replacement. Applying that replacement removes this resource from the Terraform state and then fails because the existing default workspace cannot be modified or deleted. Revert `env_types` to the value in state, or import the existing default workspace and align the configuration with it.

## Example Usage

```terraform
resource "alicloud_pai_workspace_default_workspace" "default" {
  env_types = ["prod"]
}
```

## Argument Reference

The following arguments are supported:

* `env_types` - (Required, ForceNew, Set) The environments contained in the default workspace. A simple-mode workspace contains `prod`; a standard-mode workspace contains `dev` and `prod`. Changing it forces a replacement; because the existing default workspace cannot be modified, applying that replacement fails and removes the resource from state, so align the configuration with the existing value instead.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the default workspace, which is its `WorkspaceId`.
* `workspace_id` - (Computed, String, Available since v2.9.0) The ID of the default workspace, which is the `WorkspaceId` returned by the API and has the same value as `id`.
* `description` - (Computed, String) The description of the default workspace.

  -> **NOTE:** The service assigns this read-only attribute when the default workspace is created.
* `workspace_name` - (Computed, String) The name of the default workspace. The name is unique in the region.
* `display_name` - (Computed, String) The display name of the default workspace.
* `creator` - (Computed, String) The ID of the Alibaba Cloud account that created the default workspace.
* `owner` - (Computed, List) The owner of the default workspace. See [`owner`](#owner) below.
* `status` - (Computed, String) The status of the default workspace. Valid values: `ENABLED`, `INITIALIZING`, `FAILURE`, `DISABLED`, `FROZEN`, `UPDATING`.
* `conditions` - (Computed, List) The details of the stages in the default workspace creation process. See [`conditions`](#conditions) below.
* `gmt_create_time` - (Computed, String) The time when the default workspace was created, in ISO 8601 format.
* `gmt_modified_time` - (Computed, String) The time when the default workspace was last modified, in ISO 8601 format.

---

### `owner`

The `owner` element supports the following:

* `user_id` - (Computed, String) The owner's user UID, as returned in `UserId`.
* `user_name` - (Computed, String) The user name of the owner.
* `user_kp` - (Computed, String) The owner's user UID, as returned in `UserKp`.

---

### `conditions`

The `conditions` element supports the following:

* `type` - (Computed, String) The type of the stage. Valid values: `CREATING`, `WORKSPACE_CREATED`, `MEMBERS_ADDED`, `ENABLED`.
* `code` - (Computed, Int) The stage return code. `200` means the stage succeeded.
* `message` - (Computed, String) The error message of the stage. The value is empty when the return code is `200`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Values use the Go duration syntax, for example `10m` or `1h`; an operation that is not set uses the default shown below:

* `create` - (String, Defaults to `20 mins`) Used when create the Default Workspace.

## Import

PAI Workspace Default Workspace can be imported using the id, e.g.

```shell
$ terraform import alicloud_pai_workspace_default_workspace.example <workspace_id>
```
