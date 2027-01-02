---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_cross_account"
description: |-
  Provides a Alicloud Hybrid Backup Recovery (HBR) Cross Account resource.
---

# alicloud_hbr_cross_account

Provides a Hybrid Backup Recovery (HBR) Cross Account resource.

The cross account is used for the cross-account backup in the Cloud Backup. The management account can back up the resources under the cross account.

For information about Hybrid Backup Recovery (HBR) Cross Account and how to use it, see [AddCrossAccount](https://www.alibabacloud.com/help/en/cloud-backup/developer-reference/api-hbr-2017-09-08-addcrossaccount) and [DeleteCrossAccount](https://www.alibabacloud.com/help/en/cloud-backup/developer-reference/api-hbr-2017-09-08-deletecrossaccount).

-> **NOTE:** Available since v1.241.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_hbr_cross_account&exampleId=2d9de846-a7bd-150a-b6c2-a4436942ce650d61451a&activeTab=example&spm=docs.r.hbr_cross_account.0.2d9de846a7&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-guangzhou"
}


data "alicloud_resource_manager_accounts" "default" {}

resource "alicloud_hbr_cross_account" "default" {
  cross_account_user_id   = data.alicloud_resource_manager_accounts.default.accounts[0].id
  cross_account_role_name = var.name
  alias                   = var.name
}
```

Resource Directory Mode

The resource-directory mode does not require `cross_account_role_name` or `alias`. The member account ID must belong to the configured resource directory.

```terraform
provider "alicloud" {
  region = "cn-guangzhou"
}

data "alicloud_resource_manager_accounts" "default" {}

locals {
  healthy_members = [
    for item in data.alicloud_resource_manager_accounts.default.accounts : item
    if contains(["CreateSuccess", "InviteSuccess", "PromoteSuccess"], item.status) &&
    try(item.deletion_status, "") != "Deleting"
  ]
  member_account_id = try(local.healthy_members[0].id, "")
}

resource "alicloud_hbr_cross_account" "resource_directory" {
  cross_account_type    = "CROSS_ACCOUNT_BY_RD"
  cross_account_user_id = local.member_account_id

  lifecycle {
    precondition {
      condition     = length(local.healthy_members) > 0
      error_message = "A healthy resource-directory member account that is not pending deletion is required."
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_hbr_cross_account&spm=docs.r.hbr_cross_account.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `alias` - (Optional, ForceNew, String) Backup account alias. It is required when `cross_account_type` is `CROSS_ACCOUNT` and must not be set when `cross_account_type` is `CROSS_ACCOUNT_BY_RD`.
* `cross_account_role_name` - (Optional, ForceNew, Computed, String) The name of the RAM role that the backup account authorizes the management account to manage its resources. It is required when `cross_account_type` is `CROSS_ACCOUNT` and must not be set when `cross_account_type` is `CROSS_ACCOUNT_BY_RD`.
* `cross_account_type` - (Optional, ForceNew, Computed, String, Available since v1.295.0) The cross-account mode. Valid values: `CROSS_ACCOUNT` (RAM-role based) and `CROSS_ACCOUNT_BY_RD` (resource-directory based). Defaults to `CROSS_ACCOUNT`.
* `cross_account_user_id` - (Required, ForceNew, Int) The uid of the backup account.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<cross_account_user_id>:<cross_account_role_name>`. In resource-directory mode the role name is empty, so the ID ends with a colon: `<cross_account_user_id>:`.
* `create_time` - (Int) Timestamp of the creation time

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Cross Account.
* `delete` - (Defaults to 5 mins) Used when delete the Cross Account.

## Import

Hybrid Backup Recovery (HBR) Cross Account can be imported using the id, which consists of cross_account_user_id and cross_account_role_name, e.g.

```shell
$ terraform import alicloud_hbr_cross_account.example <cross_account_user_id>:<cross_account_role_name>
```

For a resource-directory relationship, use `<cross_account_user_id>:` with the trailing colon preserved:

```shell
$ terraform import alicloud_hbr_cross_account.resource_directory <cross_account_user_id>:
```
