---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_db_account"
sidebar_current: "docs-alicloud-resource-db-account"
description: |-
  Provides an RDS account resource.
---

# alicloud_db_account

Provides an RDS account resource and used to manage databases.

-> **DEPRECATED:**  This resource  has been deprecated from version `1.120.0`. Please use new resource [alicloud_rds_account](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/rds_account).

## Example Usage

```terraform
variable "creation" {
  default = "Rds"
}

variable "name" {
  default = "dbaccountmysql"
}

data "alicloud_zones" "default" {
  available_resource_creation = var.creation
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "172.16.0.0/24"
  zone_id      = data.alicloud_zones.default.zones[0].id
  vswitch_name = var.name
}

resource "alicloud_db_instance" "instance" {
  engine           = "MySQL"
  engine_version   = "5.6"
  instance_type    = "rds.mysql.s1.small"
  instance_storage = "10"
  vswitch_id       = alicloud_vswitch.default.id
  instance_name    = var.name
}

resource "alicloud_db_account" "account" {
  instance_id = alicloud_db_instance.instance.id
  name        = "tfaccountnormal"
  password    = "Test12345"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_db_account&spm=docs.r.db_account.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Optional, ForceNew, Computed, String) The ID of the instance.
* `instance_id` - (Optional, ForceNew, Deprecated from v1.120.0, String) The attribute has been deprecated from 1.120.0 and using `db_instance_id` instead.
* `name` - (Optional, ForceNew, Deprecated from v1.120.0, String) Operation account requiring a uniqueness check. It may consist of lower case letters, numbers, and underlines, and must start with a letter and have no more than 16 characters. The attribute has been deprecated from 1.120.0 and using `account_name` instead.
* `account_name` - (Optional, ForceNew, Computed, String) The name of the account. It conflicts with `name` and is ignored when `name` is set.
* `password` - (Optional, Sensitive, Deprecated from v1.120.0, String) Operation password. It may consist of letters, digits, or underlines, with a length of 6 to 32 characters. You have to specify one of `password` and `kms_encrypted_password` fields. The attribute has been deprecated from 1.120.0 and using `account_password` instead. This parameter conflicts with `account_password`, `kms_encrypted_password`, `account_password_wo`. At least one of `password`, `account_password`, `kms_encrypted_password`, `account_password_wo` must be specified.
* `account_password` - (Optional, Sensitive, String) The password of the account. It conflicts with `password`, `kms_encrypted_password` and `account_password_wo`, and one of the four password sources must be set.
* `account_password_wo` - (Optional, WriteOnly, String) The write-only password of the account. It conflicts with `password` and `kms_encrypted_password`, and must be specified together with `account_password_wo_version`.
* `account_password_wo_version` - (Optional, Int) The version of the write-only password. It must be specified together with `account_password_wo`.
* `kms_encrypted_password` - (Optional, String, Available in 1.57.1+) An KMS encrypts password used to a db account. If the `password` is filled in, this field will be ignored. This parameter conflicts with `account_password`, `password`, `account_password_wo`. At least one of `kms_encrypted_password`, `account_password`, `password`, `account_password_wo` must be specified.
* `kms_encryption_context` - (Optional, MapString, Available in 1.57.1+) An KMS encryption context used to decrypt `kms_encrypted_password` before creating or updating a db account with `kms_encrypted_password`. See [Encryption Context](https://www.alibabacloud.com/help/doc-detail/42975.htm). It is valid when `kms_encrypted_password` is set.
* `account_description` - (Optional, Computed, String) The description of the account. The value must be 2 to 256 characters in length. The value can contain letters, digits, underscores (_), and hyphens (-), and must start with a letter. It conflicts with `description` and is ignored when `description` is set.
* `description` - (Optional, Deprecated from v1.120.0, String) Database description. It cannot begin with https://. It must start with a Chinese character or English letter. It can include Chinese and English characters, underlines (_), hyphens (-), and numbers. The length may be 2-256 characters. The attribute has been deprecated from 1.120.0 and using `account_description` instead.
* `type` - (Optional, ForceNew, Deprecated from v1.120.0, String) Privilege type of account. The SQLServer engine does not support create high privilege accounts. Valid values: `Normal`, `Super`. This parameter conflicts with `account_type`.
  - Normal: Common privilege.
  - Super: High privilege.

    Default to `Normal`. The attribute has been deprecated from 1.120.0 and using `account_type` instead.
* `account_type` - (Optional, ForceNew, Computed, String) The account type. Valid values: `Normal`/`Super`/`Sysadmin`. This parameter conflicts with `type`.
* `reset_permission_flag` - (Optional, Bool, Available in v1.198.0+) Resets permissions flag of the privileged account. Default to `false`. Set it to `true` can resets permissions of the privileged account.
* `check_policy` - (Optional, Bool, Available since v1.266.0) Whether to apply password policy.
* `status` - (Optional, Computed, String) The status of the resource. Valid values: `Available`, `Unavailable`.

## Attributes Reference

The following attributes are exported:

* `id` - The current account resource ID. Composed of instance ID and account name with format `<instance_id>:<name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 30 mins) Used when create the resource.
* `delete` - (Defaults to 5 mins) Used when delete the resource.
* `update` - (Defaults to 6 mins) Used when update the resource.

## Import

RDS account can be imported using the id, e.g.

```shell
$ terraform import alicloud_db_account.example "rm-12345:tf_account"
```
