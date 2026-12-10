---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_vaults"
sidebar_current: "docs-alicloud-datasource-hbr-vaults"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) Backup vaults to the user.
---

# alicloud_hbr_vaults

This data source provides the Hbr Vaults of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.129.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_vaults" "ids" {
  name_regex = "^my-Vault"
}

output "hbr_vault_id_1" {
  value = data.alicloud_hbr_vaults.ids.vaults.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Vault IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Vault name.
* `vault_type` - (Optional, String) VaultType. Valid values: `STANDARD`,`OTS_BACKUP`.
  - `STANDARD` - used in OSS, NAS and ECS File backup.
  - `OTS_BACKUP` -  used in OTS backup.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of Vault. Valid values: `CREATED`, `ERROR`, `UNKNOWN`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of vault names.
* `vaults` - A list of Hbr vaults.

---

### `vaults`

The vaults supports the following attributes:

* `id` - (String) The ID of vault.
* `vault_id` - (String) The ID of vault, same as `id`.
* `vault_name` - (String) The name of vault.
* `description` - (String) The description of the vault.
* `vault_storage_class` - (String) The storage class of vault. Valid values: `STANDARD`.
* `vault_type` - (String) The type of Vault. Valid values: `STANDARD`,`OTS_BACKUP`.
* `vault_status_message` - (String) Error status information of Vault. Only valid for remote backup warehouses. Only the remote backup warehouse is valid.
* `storage_size` - (String) Backup vault storage usage. The unit is Byte.
* `bucket_name` - (String) The name of the OSS bucket of the Vault.
* `bytes_done` - (String) The amount of backup data. The unit is Byte.
* `created_time` - (String) The creation time of the Vault. UNIX time in seconds.
* `updated_time` - (String) The update time of the Vault. UNIX time in seconds.
* `latest_replication_time` - (String) The time of the last remote backup synchronization.
* `status` - (String) The status of Vault. Valid values: `CREATED`, `ERROR`, `UNKNOWN`.
* `payment_type` - (String) Billing model, possible values: `FREE` is not billed, `V1` common vault billing model, including back-end storage capacity, client licenses and other billing items, `V2` new version of metering mode, `AEGIS` Billing method for cloud security use, `UNI_BACKUP` the backup of deduplication database, `ARCHIVE` archive library.
* `replication` - (Bool) Whether it is a remote backup warehouse. It's a boolean value.
* `replication_source_region_id` - (String) The region ID to which the remote backup Vault belongs.
* `replication_source_vault_id` - (String) The source vault ID of the remote backup Vault.
* `dedup` - (Bool) (Internal use) Whether to enable the deduplication function for the database backup Vault.
* `retention` - (String) (Not yet open) Warehouse-level data retention days, only valid for archive libraries.
* `search_enabled` - (Bool) (Not yet open) Whether to enable the backup search function.
* `source_types` - (List) The list of data source types supported by the vault.
* `index_available` - (Bool) (Not yet open) Index available.
* `index_level` - (String) (Not yet open) Index level.
* `index_update_time` - (String) (Not yet open) Index update time.
