---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_search"
description: |-
  Provides the PolarDB Search engine information of a cluster.
---

# alicloud_polardb_search

Provides the PolarDB Search engine information attached to a cluster: the AutoETL status and links, the access whitelist, the global security IP group relations, the upload access status, the dictionary files, the plugins and the Search version.

-> **NOTE:** Available since v2.4.0.

-> **NOTE:** The Search APIs of PolarDB are released group by group. A `db_cluster_id` whose cluster no longer exists fails the data source read through the status query's not-found verdict, instead of returning an all-null result with a filled `id`. A section whose query answers a not-found error for an absent feature is returned null, and every other API error, including an API of a group not approved for the account yet, fails the data source read.

## Example Usage

Read the Search engine information of one cluster by setting `db_cluster_id`; `db_name` narrows the AutoETL status and link list to one database of that cluster.

## Argument Reference

The following arguments are supported:

* `db_cluster_id` - (Required, String) The ID of the PolarDB cluster the Search engine belongs to.
* `db_name` - (Optional, String) The database the AutoETL status and link list are filtered to.
* `type` - (Optional, String) The AutoETL link type filter sent to the status and link queries. Valid values: `view`, `sql`.
* `status` - (Optional, String) The AutoETL link status filter. Valid values: `creating`, `building`, `active`, `failed`, `dropping`, `dropped`.
* `white_list_type` - (Optional, String) The whitelist type filter. Refer to the `WhiteListType` parameter of `DescribeSearchAccessWhiteList` for the accepted values.
* `plugin_name` - (Optional, String) The plugin filter of the dictionary file list.
* `dictionary_category` - (Optional, String) The dictionary category filter of the dictionary file list. Refer to the `DictionaryCategory` parameter of `DescribeSearchDictionaryFileList` for the accepted values.
* `file_names` - (Optional, String) The file name filter of the dictionary file list.
* `page_number` - (Optional, Int) The page number of the AutoETL link list.
* `page_size` - (Optional, Int) The page size of the AutoETL link list.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - The ID of the data source, set to the cluster ID.
* `region_id` - The region of the cluster.
* `enabled` - Whether the AutoETL of the database is enabled.
* `enabled_at` - The time the AutoETL was enabled.
* `current_cluster` - The current PolarDB cluster information reported by the AutoETL status.
* `search_cluster` - The associated PolarSearch node information reported by the AutoETL status.
* `flink_cluster` - The Flink deployment information reported by the AutoETL status.
* `gdn` - The GDN information reported by the AutoETL status.
* `link_summary` - The AutoETL link summary reported by the status query.
* `total_count` - (Int) The total number of AutoETL links matching the filters.
* `auto_etl_links` - The AutoETL links. Each element contains the following attributes:
  - `sync_id` - The ID of the AutoETL link.
  - `name` - The name of the AutoETL link.
  - `status` - The status of the AutoETL link.
  - `type` - The type of the AutoETL link.
  - `flink_sql` - The Flink SQL of the AutoETL link.
  - `source_tables` - The source tables of the AutoETL link, as returned.
  - `sink_tables` - The sink tables of the AutoETL link, as returned.
  - `external_instances` - The external instances of the AutoETL link, as returned.
  - `gdn_cluster` - The GDN cluster of the AutoETL link.
  - `multi_instance` - Whether the AutoETL link spans multiple instances.
  - `create_time` - The creation time of the AutoETL link.
  - `update_time` - The last update time of the AutoETL link.
  - `message` - The message of the AutoETL link.
  - `sync_definition` - The sync definition of the AutoETL link, as returned.
* `db_search_cluster_id` - The ID of the Search cluster serving the whitelist.
* `locked` - Whether the whitelist is locked.
* `group_items` - The whitelist groups. Each element contains the following attributes:
  - `group_name` - The name of the whitelist group.
  - `group_tag` - The tag of the whitelist group.
  - `security_ip_list` - The IP list of the whitelist group.
* `security_group_names` - The names of the security groups bound to the Search cluster.
* `global_security_ip_group_relations` - The global security IP group relations. Each element contains the following attributes:
  - `g_ip_list` - The IP list of the global security IP group.
  - `global_security_group_id` - The ID of the global security IP group.
  - `region_id` - The region of the global security IP group.
  - `net_type` - The network type of the relation.
  - `global_ig_name` - The name of the global security IP group.
* `upload_enabled` - Whether data upload to the Search engine is enabled.
* `upload_type` - The upload type reported by the upload access status.
* `bucket` - The upload bucket reported by the upload access status.
* `prefix` - The upload prefix reported by the upload access status.
* `oss_region` - The region of the upload bucket.
* `has_scope` - Whether a scope is attached to the upload access.
* `scope` - The scope reported by the upload access status.
* `scope_label` - The label of the upload scope.
* `scope_display_name` - The display name of the upload scope.
* `scope_description` - The description of the upload scope.
* `plugin_scope` - The plugin scope reported by the upload access status.
* `resource_type` - The resource type reported by the upload access status.
* `resource_upload_prefix` - The resource upload prefix reported by the upload access status.
* `max_enabled_files` - The maximum number of enabled files reported by the upload access status.
* `authorized_user_ids` - The authorized user IDs reported by the upload access status, as returned.
* `dictionary_files` - The dictionary files. Each element contains the following attributes:
  - `file_name` - The name of the dictionary file.
  - `file_id` - The ID of the dictionary file.
  - `category` - The category of the dictionary file.
  - `object_key` - The object key of the dictionary file.
  - `size` - The size of the dictionary file.
  - `status` - The status of the dictionary file.
  - `gmt_created` - The creation time of the dictionary file.
  - `gmt_modified` - The last modification time of the dictionary file.
* `plugins` - The Search plugins. Each element contains the following attributes:
  - `plugin_name` - The name of the Search plugin.
  - `display_name` - The display name of the Search plugin.
  - `description` - The description of the Search plugin.
  - `status` - The status of the Search plugin.
  - `source_type` - The source type of the Search plugin.
  - `can_upload_package` - Whether the Search plugin accepts uploaded packages.
* `engine` - The engine of the Search version.
* `db_version` - The version of the Search engine.
* `db_minor_version` - The minor version of the Search engine.
* `db_revision_version` - The revision version of the Search engine.
* `db_version_status` - The status of the Search engine version.
* `db_version_type` - The type of the Search engine version.
* `db_latest_version` - The latest version of the Search engine.
* `db_latest_stable_version` - The latest stable version of the Search engine.
* `is_latest_version` - Whether the current Search engine version is the latest.
