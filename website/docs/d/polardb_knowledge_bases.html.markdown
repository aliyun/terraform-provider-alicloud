---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_knowledge_bases"
sidebar_current: "docs-alicloud-datasource-polardb-knowledge-bases"
description: |-
  Provides a list of PolarDB Knowledge Bases.
---

# alicloud_polardb_knowledge_bases

Provides a list of PolarDB Knowledge Bases.

-> **NOTE:** Available since v2.7.0.

## Example Usage

Pass the ID of an existing PolarDB AI Knowledge Space as `knowledge_space_id`, and optionally filter by `keyword`, `status` or `ids`; the matched knowledge base IDs are backfilled into the state.

## Argument Reference

* `knowledge_space_id` - (Optional, String) The ID of the knowledge space whose knowledge bases are queried.
* `keyword` - (Optional, String) The keyword used to filter knowledge bases. The DescribeKnowledgeBases contract publishes no matching semantics for this parameter, so no matching behavior is guaranteed here.
* `status` - (Optional, String) The status of the knowledge bases to query. Valid values:
  - `Activation`
* `ids` - (Optional, Computed, List) A list of knowledge base IDs used to filter the results. When omitted, the matched knowledge base IDs are backfilled into the state. A configured empty list matches no knowledge base.

## Attributes Reference

* `id` - (String) The ID of the data source. It is the hash of the matched knowledge base IDs, so it changes whenever the returned result set changes.
* `bases` - (List) A list of knowledge bases. See [`bases`](#bases) below.

---

### `bases`

The bases supports the following attributes:

* `knowledge_base_id` - (String) The ID of the knowledge base.
* `name` - (String) The name of the knowledge base.
* `description` - (String) The description of the knowledge base.
* `knowledge_space_id` - (String) The ID of the knowledge space that the knowledge base belongs to.
* `knowledge_base_type` - (String) The type of the knowledge base.
* `status` - (String) The status of the knowledge base.
* `total_docs` - (Int) The total number of documents in the knowledge base.
* `total_size_bytes` - (Int) The total size of the knowledge base documents, in bytes.
* `binding_app_count` - (Int) The number of AI applications bound to the knowledge base.
* `creation_time` - (String) The creation time of the knowledge base.
