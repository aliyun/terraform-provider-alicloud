---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_hana_instances"
sidebar_current: "docs-alicloud-datasource-hbr-hana-instances"
description: |-
  Provides a list of Hbr Hana Instances to the user.
---

# alicloud_hbr_hana_instances

This data source provides the Hbr Hana Instances of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.178.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_hana_instances" "ids" {
  ids = ["example_id"]
}
output "hbr_hana_instance_id_1" {
  value = data.alicloud_hbr_hana_instances.ids.instances.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Hana Instance IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Hana Instance name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `vault_id` - (Optional, String) The id of the vault.
* `status` - (Optional, String) The status of the SAP HANA instance. Valid values:
  - `INITIALIZING`: The instance is being initialized.
  - `INITIALIZED`: The instance is registered.
  - `INVALID_HANA_NODE`: The instance is invalid.
  - `INITIALIZE_FAILED`: The client fails to be installed on the instance.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Hbr Hana Instance names.
* `instances` - A list of Hbr Hana Instances.

---

### `instances`

The instances supports the following attributes:

* `alert_setting` - (String) The alert settings. Valid value: `INHERITED`, which indicates that the backup client sends alert notifications in the same way as the backup vault.
* `hana_instance_id` - (String) The ID of the SAP HANA instance.
* `hana_name` - (String) The name of the SAP HANA instance.
* `host` - (String) The private or internal IP address of the host where the primary node of the SAP HANA instance resides.
* `id` - (String) The ID of the Hana Instance. The value formats as `<vault_id>:<hana_instance_id>`.
* `instance_number` - (Int) The instance number of the SAP HANA system.
* `resource_group_id` - (String) The ID of the resource group.
* `status` - (String) The status of the SAP HANA instance.
* `status_message` - (String) The status information.
* `use_ssl` - (Bool) Indicates whether the SAP HANA instance is connected over Secure Sockets Layer (SSL).
* `user_name` - (String) The username of the SYSTEMDB database.
* `validate_certificate` - (Bool) Indicates whether the SSL certificate of the SAP HANA instance is verified.
* `vault_id` - (String) The ID of the backup vault.
