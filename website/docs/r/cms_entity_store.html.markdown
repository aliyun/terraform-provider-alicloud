---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_entity_store"
description: |-
  Provides a Cloud Monitor (CMS) 2.0 Entity Store resource.
---

# alicloud_cms_entity_store

Provides a Cloud Monitor (CMS) 2.0 Entity Store resource. An entity store is the storage of the entities and relations of a CMS 2.0 workspace, and each workspace has exactly one entity store.

For the API used to create a Cloud Monitor (CMS) 2.0 Entity Store, see the [CreateEntityStore API documentation](https://next.api.alibabacloud.com/document/CMS/2024-03-30/CreateEntityStore).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The entity store is a singleton of its workspace, so manage at most one `alicloud_cms_entity_store` resource per workspace; import the existing entity store instead of creating another one. Destroying the entity store does not delete the workspace.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-cms-entity-store"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_entity_store" "default" {
  workspace_name = alicloud_cms_workspace.default.workspace_name
}
```

## Argument Reference

The following arguments are supported:

* `workspace_name` - (Required, ForceNew, String) The name of the CMS workspace the entity store belongs to. The entity store is a singleton of its workspace, so the value is immutable after creation and changing it replaces the resource. The workspace must exist before the entity store is created.
* `dry_run` - (Optional, Bool, Available since v2.9.0) Whether to only pre-check the initial create request. When `true`, `CreateEntityStore` validates the request without creating or changing the entity store and returns `DryRunOperation`; the Terraform apply fails with that error and does not persist this resource. Applying `true` to an existing managed entity store returns an error without changing or deleting it. When `false` or omitted, the entity store is created normally. Switching between `false` and omitted only updates the local request setting and does not replace the entity store. When an existing entity store is updated or replaced, `dry_run` must be known during planning so an unresolved value cannot delete the old object before resolving to `true`. The API does not return this value, so it must be manually configured after import when required.
* `timeouts` - (Optional, Block) Configures operation timeouts. See [`timeouts`](#timeouts) below.

---

### `timeouts`

The `timeouts` block accepts Go duration strings such as `30s` or `5m` and supports the following arguments:

* `create` - (Optional, String) The timeout for creating the entity store, including the post-create read-back. Defaults to `5m`.
* `delete` - (Optional, String) The timeout for deleting the entity store. Defaults to `5m`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the entity store. Same as `workspace_name`.
* `region_id` - (String) The region ID of the entity store, as reported by the API.

## Import

Cloud Monitor (CMS) 2.0 Entity Store can be imported using the workspace name, e.g.

```shell
$ terraform import alicloud_cms_entity_store.example <workspace_name>
```
