---
subcategory: "Bailian (Model Studio)"
layout: "alicloud"
page_title: "Alicloud: alicloud_bailian_model_permission"
description: |-
  Provides a Bailian (Model Studio) model permission resource.
---

# alicloud_bailian_model_permission

Provides a Bailian (Model Studio) model permission resource. Model permissions are scoped per workspace, so the resource id is the `workspace_id` and there is at most one configuration per workspace. Create and update call UpdateModelPermissions with the full per-model list; read uses ListModelPermissions.

For information about Model Studio model permissions and how to use them, see [Manage model permissions](https://www.alibabacloud.com/help/en/model-studio/developer-reference/api-modelstudio-2026-02-10-updatemodelpermissions).

-> **NOTE:** Available since v2.7.0. The Model Studio model permission APIs are only available in `cn-beijing`.

-> **NOTE:** When the executing account loses the workspace permission — or the parent workspace is deleted — the Model Studio permission APIs answer HTTP 403 code `10110438` ("Current account has no workspace permission"). Terraform deliberately treats that denial as a real permission failure, not as "the resource is gone": refresh surfaces the error and keeps the resource in state instead of removing it, and destroy fails instead of silently reporting success. Restore the workspace permission for the executing account before applying again; if the workspace was truly deleted, remove the resource from the configuration and state (`terraform state rm alicloud_bailian_model_permission.<name>`) before operating.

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

variable "name" {
  default = "terraform-example-perm"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = var.name
  service_site   = "global"
}

resource "alicloud_bailian_model_permission" "default" {
  workspace_id = alicloud_bailian_workspace.default.id
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    },
    {
      model     = "qwen-max"
      inference = true
      fine_tune = true
      deploy    = false
    }
  ]
}
```

### Grant all models

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = "terraform-example-all"
}

resource "alicloud_bailian_model_permission" "all" {
  workspace_id        = alicloud_bailian_workspace.default.id
  access_all_entities = "OPEN"
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
```

-> **NOTE:** While `access_all_entities` is `OPEN`, `models` tracks only the explicitly configured subset. The bulk action grants every model, so the grant-all scope is expressed by `access_all_entities` itself and the extra models the read-back then returns are not folded into `models` — state stays at the configured subset and applies stay consistent. `models` always mirrors exactly the configured entries, in every `access_all_entities` mode: a model granted out of band (by an earlier apply, another workspace admin, or the bulk `OPEN` action) never enters `models` and never drifts the state. To bring an out-of-band grant under management, add an entry for it; to revoke it, set that entry's actions to `false` or switch to `CLOSE` (see "Revoke unlisted models").

### Revoke unlisted models

```terraform
provider "alicloud" {
  region = "cn-beijing"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = "terraform-example-closed"
}

resource "alicloud_bailian_model_permission" "closed" {
  workspace_id        = alicloud_bailian_workspace.default.id
  access_all_entities = "CLOSE"
  models = [
    {
      model     = "qwen-plus"
      inference = true
      fine_tune = false
      deploy    = false
    }
  ]
}
```

-> **NOTE:** `CLOSE` is a default deny: it revokes every model not granted by a `models` entry, while the listed entries are still applied — a listed model keeps the actions set to `true`. `CLOSE` with a non-empty `models` therefore expresses authorizing exactly the listed grants; it does not revoke the grants carried by the listed entries. To revoke every model permission, destroy the resource: its delete issues the bulk `CLOSE` action alone, which clears all grants.

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, ForceNew, String) The workspace id. Model permissions are scoped per workspace. Changing this creates a new resource.
* `access_all_entities` - (Optional, String) One-shot bulk-action trigger: `OPEN` grants all models, `CLOSE` revokes every model not granted by a `models` entry, `KEEP` keeps per-model grants. Defaults to `KEEP`. `CLOSE` is a default deny, not a revoke-all: the `models` entries are still applied alongside it, so a listed model keeps the actions set to `true` — `CLOSE` with `models` expresses authorizing exactly the listed grants (see the note under "Revoke unlisted models"). To revoke every model permission, destroy the resource: delete issues the bulk `CLOSE` action alone and clears all grants. ListModelPermissions does not return this value, so it is preserved from configuration across refresh; set it then change or remove it to perform the action again. When omitted, no bulk action is sent (KEEP). `models` always keeps exactly the configured entries in every mode — models granted out of band or by the bulk `OPEN` action never enter the list (see the note under "Grant all models").
* `models` - (Required, List) The per-model permission list. Each element has the fields below. An explicitly empty list is rejected at plan time: the flat form encoding drops empty entries (indistinguishable from omitting them), so an empty list cannot be expressed on the wire. An entry with every action `false` expresses an explicitly revoked model; entries are applied alongside `access_all_entities`, so with `CLOSE` the listed grants are kept and every other model is revoked. To revoke every model permission, destroy the resource. The list always mirrors exactly the configured entries: a model granted out of band never enters `models` and never drifts the state — add an entry for it to manage it, or revoke it with an all-false entry or a `CLOSE` apply. See [`models`](#models) below.

---

### `models`

ListModelPermissions (`authorizationScope=AUTHORIZED`) only returns models with at least one granted action, so an entry whose permissions are all `false` is read back as all-false rather than dropped — an all-false entry in the configuration converges instead of drifting on every plan.

* `model` - (Required, String) The model identifier.
* `inference` - (Required, Bool) Whether inference is allowed.
* `fine_tune` - (Required, Bool) Whether fine-tuning is allowed.
* `deploy` - (Required, Bool) Whether deployment is allowed.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of the model permission. It is equal to the `workspace_id` (model permissions are per workspace).

## Import

Bailian model permission can be imported using the id, e.g.

```shell
terraform import alicloud_bailian_model_permission.example <workspace_id>
```
