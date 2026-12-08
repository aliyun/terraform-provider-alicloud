---
subcategory: "Tair (Redis OSS-Compatible) And Memcache (KVStore)"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvstore_accounts"
sidebar_current: "docs-alicloud-datasource-kvstore-accounts"
description: |-
  Provides a list of Tair (Redis OSS-Compatible) And Memcache (KVStore) Accounts to the user.
---

# alicloud_kvstore_accounts

This data source provides the Tair (Redis OSS-Compatible) And Memcache (KVStore) Accounts of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.102.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_kvstore_accounts" "example" {
  instance_id = "example_value"
}

output "first_kvstore_account_id" {
  value = data.alicloud_kvstore_accounts.example.accounts.0.id
}
```

## Argument Reference

The following arguments are supported:

* `account_name` - (Optional, String) The name of the account.
* `instance_id` - (Required, String) The Id of instance in which account belongs.
* `status` - (Optional, String) The status of Tair (Redis OSS-Compatible) And Memcache (KVStore) Account. Valid Values: `Available`, `Unavailable`.
* `name_regex` - (Optional, String) A regex string to apply to the account name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Account IDs.
* `names` - (List) A list of Account names.
* `accounts` - A list of Kvstore Accounts.

---

### `accounts`

The accounts supports the following attributes:

* `id` - (String) The ID of the Account.
* `account_name` - (String) The name of the account.
* `account_privilege` - (String) The privilege of account access database.
* `account_type` - (String) Privilege type of account.
* `description` - (String) The description of account.
* `instance_id` - (String) The Id of instance in which account belongs.
* `status` - (String) The status of account.
