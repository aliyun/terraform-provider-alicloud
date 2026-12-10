---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_accounts"
sidebar_current: "docs-alicloud-datasource-rds-accounts"
description: |-
  Provides a list of Rds Accounts to the user.
---

# alicloud_rds_accounts

This data source provides the Rds Accounts of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.120.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_rds_accounts" "example" {
  db_instance_id = "example_value"
  name_regex     = "the_resource_name"
}

output "first_rds_account_id" {
  value = data.alicloud_rds_accounts.example.accounts.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of rds account IDs.
* `db_instance_id` - (Required, String) The db instance id.
* `name_regex` - (Optional, String) A regex string to filter results by Account name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `Available`, `Unavailable`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Account IDs.
* `names` - (List) A list of Account names.
* `accounts` - A list of Rds Accounts.

---

### `accounts`

The accounts supports the following attributes:

* `account_description` - (String) Database description.
* `account_name` - (String) Name of database account.
* `account_type` - (String) Privilege type of account.
* `database_privileges` - A list of database permissions the account has.
* `id` - (String) The ID of the Account.
* `priv_exceeded` - (String) Whether the maximum number of databases managed by the account is exceeded.
* `status` - (String) The status of the resource.

---

### `accounts-database_privileges`

The database_privileges supports the following attributes:

* `account_privilege` - (String) The type of permission for the account.
* `account_privilege_detail` - (String) The specific permissions corresponding to the type of account permissions.
* `db_name` - (String) Database name.
