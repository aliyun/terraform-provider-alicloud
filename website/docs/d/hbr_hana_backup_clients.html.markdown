---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_hana_backup_clients"
sidebar_current: "docs-alicloud-datasource-hbr-hana-backup-clients"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) Hana Backup Clients to the user.
---

# alicloud_hbr_hana_backup_clients

This data source provides the Hybrid Backup Recovery (HBR) Hana Backup Clients of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.198.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_hana_backup_clients" "ids" {
  ids      = ["example_id"]
  vault_id = "your_vault_id"
}

output "hbr_hana_backup_clients_id_1" {
  value = data.alicloud_hbr_hana_backup_clients.ids.hana_backup_clients.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Hana Backup Client IDs.
* `vault_id` - (Required, String) The ID of the backup vault.
* `client_id` - (Optional, String) The ID of the backup client.
* `cluster_id` - (Optional, String) The ID of the SAP HANA instance.
* `status` - (Optional, String) The status of the Hana Backup Client. Valid Values: `REGISTERED`, `ACTIVATED`, `DEACTIVATED`, `INSTALLING`, `INSTALL_FAILED`, `NOT_INSTALLED`, `UPGRADING`, `UPGRADE_FAILED`, `UNINSTALLING`, `UNINSTALL_FAILED`, `STOPPED`, `UNKNOWN`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `hana_backup_clients` - A list of Hana Backup Clients.

---

### `hana_backup_clients`

The hana_backup_clients supports the following attributes:

* `id` - (String) The id of the Hana Backup Client. It formats as `<vault_id>:<client_id>`.
* `vault_id` - (String) The ID of the backup vault.
* `client_id` - (String) The ID of the backup client.
* `client_name` - (String) The name of the backup client.
* `client_type` - (String) The type of the backup client.
* `client_version` - (String) The version number of the backup client.
* `max_version` - (String) The maximum version number of the backup client.
* `cluster_id` - (String) The ID of the SAP HANA instance.
* `instance_id` - (String) The ID of the instance.
* `instance_name` - (String) The name of the ECS instance.
* `alert_setting` - (String) The alert settings.
* `use_https` - (Bool) Indicates whether data is transmitted over HTTPS.
* `network_type` - (String) The network type.
* `status_message` - (String) The status information.
* `status` - (String) The status of the backup client.
