---
subcategory: "Bastion Host"
layout: "alicloud"
page_title: "Alicloud: alicloud_bastionhost_host_accounts"
sidebar_current: "docs-alicloud-datasource-bastionhost-host-accounts"
description: |-
  Provides a list of Bastionhost Host Accounts to the user.
---

# alicloud_bastionhost_host_accounts

This data source provides the Bastionhost Host Accounts of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_bastionhost_host_accounts" "ids" {
  host_id     = "15"
  instance_id = "example_value"
  ids         = ["1", "2"]
}
output "bastionhost_host_account_id_1" {
  value = data.alicloud_bastionhost_host_accounts.ids.accounts.0.id
}

data "alicloud_bastionhost_host_accounts" "nameRegex" {
  host_id     = "15"
  instance_id = "example_value"
  name_regex  = "^my-HostAccount"
}
output "bastionhost_host_account_id_2" {
  value = data.alicloud_bastionhost_host_accounts.nameRegex.accounts.0.id
}

```

## Argument Reference

The following arguments are supported:

* `host_account_name` - (Optional, String) Specify the new hosting account's name, support the longest 128 characters.
* `host_id` - (Required, String) Specifies the database where you want to create your hosting account's host ID.
* `ids` - (Optional, Computed, List)  A list of Host Account IDs.
* `instance_id` - (Required, String) Specifies the database where you want to create your hosting account's host bastion host ID of.
* `name_regex` - (Optional, String) A regex string to filter results by Host Account name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `protocol_name` - (Optional, String) Specify the new hosting account of the agreement name. Valid values: `SSH` and `RDP`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Host Account names.
* `accounts` - A list of Bastionhost Host Accounts.

---

### `accounts`

The accounts supports the following attributes:

* `has_password` - (Bool) Whether to set a new password.
* `host_account_id` - (String) Hosting account ID.
* `host_account_name` - (String) Specify the new hosting account's name, support the longest 128 characters.
* `host_id` - (String) Specifies the database where you want to create your hosting account's host ID.
* `id` - (String) The ID of the Host Account.
* `instance_id` - (String) Specifies the database where you want to create your hosting account's host bastion host ID of.
* `private_key_fingerprint` - (String) The situation where the private keys of the fingerprint information.
* `protocol_name` - (String) Specify the new hosting account of the agreement name. Valid values: `SSH` and `RDP`.
