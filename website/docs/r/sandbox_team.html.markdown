---
subcategory: "Agent Sandbox"
layout: "alicloud"
page_title: "Alicloud: alicloud_sandbox_team"
description: |-
  Provides an Alibaba Cloud Agent Sandbox Team resource.
---

# alicloud_sandbox_team

Provides an Agent Sandbox Team resource. A team is the top-level management unit of Agent Sandbox; it owns a plan (tier), sandboxes, templates, volumes, API keys and quotas.

For information about Agent Sandbox Team and how to use it, see [CreateTeam](https://api.alibabacloud.com/document/Sandbox/2026-08-20/CreateTeam).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** Team deletion is asynchronous: after `terraform destroy` the team transitions `active` -> `deleting` -> (gone | `delete_failed`). The provider waits until the team is removed or reports `delete_failed`.

-> **NOTE:** `team_name` can only be updated when the team's `allow_update_team_name` is `true`; otherwise the API rejects the rename. This flag is read-only and set by the service.

-> **NOTE:** UpdateTeam is a patch API: only explicitly passed fields are updated. Setting `description` to `""` keeps an empty description, and removing `description` from the configuration clears the description server-side (an empty string is sent explicitly).

-> **NOTE:** `resource_group_id` only takes effect at creation. This provider does not support changing the resource group of an existing team, so a configuration change forces the team to be destroyed and recreated. When omitted at creation, the team falls back to the account default resource group.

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
  region = "cn-beijing"
}

resource "alicloud_sandbox_team" "default" {
  team_name   = "terraform-example-team"
  plan        = "std"
  description = "managed by terraform"
}
```

## Argument Reference

The following arguments are supported:

* `team_name` - (Required, String) The name of the team.
* `plan` - (Required, String) The plan (tier) of the team. Valid values: `eco`, `std`, `pro`, `ent`.
* `description` - (Optional, String) The description of the team.
* `resource_group_id` - (Optional, ForceNew, Computed, String) The ID of the resource group to which the team belongs. When omitted at creation, the team falls back to the account default resource group. Changing this value forces the team to be destroyed and recreated; this provider does not support updating the resource group of an existing team.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource, which equals `team_id`.
* `team_id` - The UUID of the team.
* `status` - The status of the team. Valid values: `active`, `deleting`, `delete_failed`.
* `created_time` - The creation time of the team, in RFC 3339 format.
* `user_id` - The UUID of the user who created the team.
* `read_only` - Whether the current caller has read-only access to the team.
* `allow_update_team_name` - Whether the team name can be updated.

## Import

Sandbox Team can be imported using the id, e.g.

```shell
$ terraform import alicloud_sandbox_team.example <team_id>
```
