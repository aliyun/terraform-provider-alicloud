---
subcategory: "ClickHouse"
layout: "alicloud"
page_title: "Alicloud: alicloud_click_house_enterprise_db_cluster_account"
description: |-
  Provides a Alicloud Click House Enterprise Db Cluster Account resource.
---

# alicloud_click_house_enterprise_db_cluster_account

Provides a Click House Enterprise Db Cluster Account resource.

Clickhouse enterprise instance account.

For information about Click House Enterprise Db Cluster Account and how to use it, see [What is Enterprise Db Cluster Account](https://next.api.alibabacloud.com/document/clickhouse/2023-05-22/CreateAccount).

-> **NOTE:** Available since v1.247.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_click_house_enterprise_db_cluster_account&exampleId=76541049-20f5-fd0d-3784-2722cd0b7be390911d2c&activeTab=example&spm=docs.r.click_house_enterprise_db_cluster_account.0.7654104920&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "region_id" {
  default = "cn-beijing"
}

variable "vsw_ip_range_i" {
  default = "172.16.1.0/24"
}

variable "vsw_ip_range_l" {
  default = "172.16.2.0/24"
}

variable "vsw_ip_range_k" {
  default = "172.16.3.0/24"
}

variable "vpc_ip_range" {
  default = "172.16.0.0/12"
}

variable "zone_id_i" {
  default = "cn-beijing-i"
}

variable "zone_id_l" {
  default = "cn-beijing-l"
}

variable "zone_id_k" {
  default = "cn-beijing-k"
}

resource "alicloud_vpc" "defaultktKLuM" {
  cidr_block = var.vpc_ip_range
}

resource "alicloud_vswitch" "defaultTQWN3k" {
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  zone_id    = var.zone_id_i
  cidr_block = var.vsw_ip_range_i
}

resource "alicloud_vswitch" "defaultylyLu8" {
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  zone_id    = var.zone_id_l
  cidr_block = var.vsw_ip_range_l
}

resource "alicloud_vswitch" "defaultRNbPh8" {
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  zone_id    = var.zone_id_k
  cidr_block = var.vsw_ip_range_k
}

resource "alicloud_click_house_enterprise_db_cluster" "defaultWrovOd" {
  zone_id    = var.zone_id_i
  vpc_id     = alicloud_vpc.defaultktKLuM.id
  scale_min  = "8"
  scale_max  = "16"
  vswitch_id = alicloud_vswitch.defaultTQWN3k.id

  multi_zones {
    zone_id     = var.zone_id_i
    vswitch_ids = [alicloud_vswitch.defaultTQWN3k.id]
  }
  multi_zones {
    zone_id     = var.zone_id_l
    vswitch_ids = [alicloud_vswitch.defaultylyLu8.id]
  }
  multi_zones {
    zone_id     = var.zone_id_k
    vswitch_ids = [alicloud_vswitch.defaultRNbPh8.id]
  }
}


resource "alicloud_click_house_enterprise_db_cluster_account" "default" {
  account        = "abc"
  description    = "example_desc"
  db_instance_id = alicloud_click_house_enterprise_db_cluster.defaultWrovOd.id
  account_type   = "NormalAccount"
  password       = "abc123456!"
  dml_auth_setting {
    dml_authority      = "0"
    ddl_authority      = true
    allow_dictionaries = ["*"]
    allow_databases    = ["*"]
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_click_house_enterprise_db_cluster_account&spm=docs.r.click_house_enterprise_db_cluster_account.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `account` - (Required, ForceNew, String) The name of the database account.
* `account_type` - (Required, ForceNew, String) The type of the database account. Valid values:
  - `NormalAccount`: Normal account number.
  - `SuperAccount`: The privileged account.

  -> **NOTE:** A `SuperAccount` cannot be deleted on its own: the cloud side only removes it together with its cluster. While the cluster is retained, removing the account resource from the configuration fails the apply with the original cloud rejection, and the account is kept in the Terraform state, which matches the cloud side where it still exists. To remove the account, release the cluster first: destroy the `alicloud_click_house_enterprise_db_cluster` resource or release the cluster out of band, then refresh the state. Once the cluster is released, the account is removed on the cloud side and the account resource is removed from the state automatically on the next refresh. A whole-stack `terraform destroy` fails for the same reason: the account is destroyed before the cluster (reverse creation order, so the cluster necessarily still exists at that point) and its rejected delete stops the apply before the cluster is destroyed. A `NormalAccount` delete is not affected. To let a single-run whole-stack `terraform destroy` succeed, opt the account out of the account delete with `deletion_policy = "ABANDON"`: the account delete then returns success before the account delete request is built and the destroy continues with the cluster release, which collects the account on the cloud side together with the released cluster.
* `db_instance_id` - (Required, ForceNew, String) The cluster ID.
* `deletion_policy` - (Optional, String) The provider-local opt-out of the account delete. Defaults to `DELETE`. Valid values:
  - `DELETE`: The account is deleted through the account delete API when the resource is destroyed. A `SuperAccount` delete is still rejected while its cluster is retained, see the `account_type` note above.
  - `ABANDON`: The account is not deleted: destroying the resource returns success before the account delete request is built, so the account is removed from the Terraform state while the cloud account keeps existing.

  The policy is provider-local: it is never sent to the cloud side, and changing it on an existing account only updates the state in place, without any account mutation API. Apply `ABANDON` once to an existing account (or declare it at creation) and a later removal of the resource block, or a whole-stack `terraform destroy`, skips the account delete. A state written before this field existed carries no value and is treated as `DELETE`; the first refresh and an import fill the default into the state, keeping the post-import plan clean.

  -> **NOTE:** With `ABANDON` applied, both of the following leave the privileged account live on the cloud side and no longer tracked by Terraform: removing only the account resource from the configuration, and a cluster release that subsequently fails. In both cases the account stays on the cloud side until its cluster is actually released, which collects it together with the cluster, and re-adding the resource block with the same account name fails while the account still exists.
* `description` - (Optional, String) Note information.
* `dml_auth_setting` - (Optional, List) Authorization information. See [`dml_auth_setting`](#dml_auth_setting) below.
* `password` - (Required, Sensitive, String) Database account password. This parameter is not returned by the API and must be manually configured after import. Set the following rules.
  - Consists of at least three of uppercase letters, lowercase letters, numbers, and special characters.
  - Oh-! @#$%^& *()_+-= is a special character.
  - Length is 8~32 characters.

---

### `dml_auth_setting`

The dml_auth_setting supports the following:

* `allow_databases` - (Optional, List) The list of databases that require authorization. If there are more than one, separate them with commas (,).
* `allow_dictionaries` - (Optional, List) List of dictionaries that require authorization. If there are more than one, separate them with commas (,).
* `ddl_authority` - (Required, Bool) Whether to grant the DDL permission to the database account. Value description:
  - `true`: allows DDL.
  - `false`: DDL is disabled.
* `dml_authority` - (Required, Int) Whether to grant the DML permission to the database account. The values are as follows:
  - `0`: Queries that allow reading, writing, and changing settings
  - `1`: Only queries for reading data are allowed.
  - `2`: allows queries to read data and change settings.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<db_instance_id>:<account>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Enterprise Db Cluster Account.
* `delete` - (Defaults to 5 mins) Used when delete the Enterprise Db Cluster Account.
* `update` - (Defaults to 5 mins) Used when update the Enterprise Db Cluster Account.

## Import

Click House Enterprise Db Cluster Account can be imported using the id, which consists of db_instance_id and account, e.g.

```shell
$ terraform import alicloud_click_house_enterprise_db_cluster_account.example <db_instance_id>:<account>
```
