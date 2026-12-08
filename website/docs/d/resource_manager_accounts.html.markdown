---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_accounts"
description: |-
  Provides a list of Resource Manager Accounts to the user.
---

# alicloud_resource_manager_accounts

This data source provides the Resource Manager Accounts of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.86.0.

## Example Usage

```terraform
data "alicloud_resource_manager_accounts" "default" {
}

output "resource_manager_account_id_0" {
  value = data.alicloud_resource_manager_accounts.default.accounts.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Account IDs.
* `status` - (Optional, String, Available since v1.114.0) The status of account. Valid values: `CreateCancelled`, `CreateExpired`, `CreateFailed`, `CreateSuccess`, `CreateVerifying`, `InviteSuccess`, `PromoteCancelled`, `PromoteExpired`, `PromoteFailed`, `PromoteSuccess`, `PromoteVerifying`.
* `tags` - (Optional, ForceNew, Map, Available since v1.259.0) A mapping of tags to assign to the resource.
* `enable_details` - (Optional, Bool, Available since v1.124.3) Whether to query the detailed list of resource attributes. Default value: `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `accounts` - A list of accounts.

---

### `accounts`

The accounts supports the following attributes:

* `id` - (String) The ID of the Account.
* `account_id`- (String) The Alibaba Cloud account ID of the member.
* `display_name`- (String) The display name of the member.
* `type` - (String) The type of the member.
* `folder_id` - (String) The ID of the folder.
* `resource_directory_id` - (String) The ID of the resource directory.
* `status` - (String) The status of the member.
* `tags` - (Map, Available since v1.259.0) The tags that are added to the member.
* `account_name` - (String, Available since v1.125.0) The Alibaba Cloud account name of the member.

  -> **NOTE:** `account_name` takes effect only if `enable_details` is set to `true`.
* `payer_account_id` - (String, Available since v1.124.3) The ID of the settlement account.

  -> **NOTE:** `payer_account_id` takes effect only if `enable_details` is set to `true`.
* `join_method` - (String) The way in which the member joins the resource directory.
* `join_time` - (String) The time when the member joined the resource directory.
* `modify_time` - (String) The time when the member was modified.
* `deletion_status` - (String, Available since v1.264.0) The deletion status of the member.
