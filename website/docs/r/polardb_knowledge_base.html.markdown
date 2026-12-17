---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_knowledge_base"
sidebar_current: "docs-alicloud-resource-polardb-knowledge-base"
description: |-
  Provides a PolarDB Knowledge Base resource.
---

# alicloud_polardb_knowledge_base

Provides a PolarDB Knowledge Base resource. A knowledge base is a document collection inside a PolarDB AI Knowledge Space that is used for retrieval-augmented generation by AI applications bound to it.

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The knowledge space that the knowledge base belongs to is not managed by Terraform; create it out-of-band and pass its ID (format: `pks-xxxxx`) in `knowledge_space_id`.

## Example Usage

Create the knowledge space out of band and pass its ID as `knowledge_space_id`; a knowledge base is always owned by exactly one PolarDB AI Knowledge Space. Set `name` for the knowledge base, and optionally `description`, `search_mode`, `knowledge_base_type` and `source_delete_sync_enabled`.

## Argument Reference

The following arguments are supported:

* `knowledge_space_id` - (Required, String, ForceNew) The ID of the knowledge space that the knowledge base belongs to.
* `name` - (Required, String) The name of the knowledge base.
* `description` - (Optional, Computed, String) The description of the knowledge base. The API ignores an empty description, so an existing description cannot be cleared: the value must be non-empty, and the field must be left unset rather than set to an empty string.
* `search_mode` - (Optional, Computed, String) The retrieval mode of the knowledge base. Defaults to `balanced`. Valid values:
  - `balanced`
  - `precise`
  - `semantic`
  - `knn`
  - `rrf`
* `knowledge_base_type` - (Optional, Computed, String, ForceNew) The type of the knowledge base. Defaults to `PUBLIC`. Changing this creates a new knowledge base. Valid values:
  - `PUBLIC`
  - `PERSONAL`
* `source_delete_sync_enabled` - (Optional, Computed, Bool) Whether deleting a source file also deletes its knowledge base documents. Defaults to `false`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the knowledge base. It is the same as `knowledge_base_id` returned by CreateKnowledgeBase, e.g. `pkb-xxxxx`.
* `status` - (String) The status of the knowledge base.
* `shard_count` - (Int) The number of shards in the knowledge base.
* `total_docs` - (Int) The total number of documents in the knowledge base.
* `total_size_bytes` - (Int) The total size of the knowledge base documents, in bytes.
* `binding_app_count` - (Int) The number of AI applications bound to the knowledge base.
* `creation_time` - (String) The creation time of the knowledge base, in ISO 8601 format in UTC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration-0-11/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when creating the PolarDB Knowledge Base.
* `update` - (Defaults to 10 mins) Used when updating the PolarDB Knowledge Base.
* `delete` - (Defaults to 10 mins) Used when deleting the PolarDB Knowledge Base.

## Import

PolarDB Knowledge Base can be imported using the id, e.g.

```shell
$ terraform import alicloud_polardb_knowledge_base.example pkb-abc12345678
```
