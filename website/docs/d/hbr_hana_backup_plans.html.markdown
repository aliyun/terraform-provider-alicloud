---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_hana_backup_plans"
sidebar_current: "docs-alicloud-datasource-hbr-hana-backup-plans"
description: |-
  Provides a list of Hbr Hana Backup Plans to the user.
---

# alicloud_hbr_hana_backup_plans

This data source provides the Hbr Hana Backup Plans of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.179.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_hana_backup_plans" "ids" {
  cluster_id = "example_value"
  ids        = ["example_value-1", "example_value-2"]
}
output "hbr_hana_backup_plan_id_1" {
  value = data.alicloud_hbr_hana_backup_plans.ids.plans.0.id
}
```

## Argument Reference

The following arguments are supported:

* `database_name` - (Optional, String) The name of the database.
* `ids` - (Optional, Computed, List) A list of Hana Backup Plan IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `vault_id` - (Optional, String) The id of the vault.
* `name_regex` - (Optional, String) A regex string to filter results by Hana Backup Plan name.
* `cluster_id` - (Required, String) The ID of the SAP HANA instance.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Hbr Hana Backup Plan names.
* `plans` - A list of Hbr Hana Backup Plans.

---

### `plans`

The plans supports the following attributes:

* `backup_prefix` - (String) The backup prefix.
* `backup_type` - (String) The backup type.
* `cluster_id` - (String) The ID of the SAP HANA instance.
* `database_name` - (String) The name of the database.
* `status` - (String) The status of the resource.
* `id` - (String) The ID of the resource.
* `page_total` - (String) The total number of pages.
* `plan_id` - (String) The ID of the backup plan.
* `plan_name` - (String) The name of the backup plan.
* `schedule` - (String) The backup policy.
* `vault_id` - (String) The ID of the backup vault.
