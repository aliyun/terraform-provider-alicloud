---
subcategory: "KMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_kms_instance"
description: |-
  Provides a Alicloud KMS Instance resource.
---

# alicloud_kms_instance

Provides a KMS Instance resource.

For information about KMS Instance and how to use it, see [What is Instance](https://www.alibabacloud.com/help/zh/key-management-service/latest/kms-instance-management).

-> **NOTE:** Available since v1.210.0.

## Example Usage

Create a subscription kms instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_kms_instance&exampleId=50f16f43-baa1-2b6c-6234-cf91838823c60b3149b2&activeTab=example&spm=docs.r.kms_instance.0.50f16f43ba&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = var.region
}
variable "region" {
  default = "cn-hangzhou"
}
variable "name" {
  default = "terraform-example"
}

data "alicloud_account" "current" {}
resource "alicloud_vpc" "vpc-amp-instance-example" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "vswitch" {
  vpc_id     = alicloud_vpc.vpc-amp-instance-example.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vswitch" "vswitch-j" {
  vpc_id     = alicloud_vpc.vpc-amp-instance-example.id
  zone_id    = "cn-hangzhou-j"
  cidr_block = "172.16.2.0/24"
}

resource "alicloud_vpc" "shareVPC" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%s3", var.name)
}

resource "alicloud_vswitch" "shareVswitch" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vpc" "share-VPC2" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%s5", var.name)
}

resource "alicloud_vswitch" "share-vswitch2" {
  vpc_id     = alicloud_vpc.share-VPC2.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vpc" "share-VPC3" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%s7", var.name)
}

resource "alicloud_vswitch" "share-vsw3" {
  vpc_id     = alicloud_vpc.share-VPC3.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_kms_instance" "default" {
  vpc_num         = "7"
  key_num         = "1000"
  secret_num      = "0"
  spec            = "1000"
  renew_status    = "ManualRenewal"
  product_version = "3"
  renew_period    = "3"
  vpc_id          = alicloud_vswitch.vswitch.vpc_id
  zone_ids        = ["cn-hangzhou-k", "cn-hangzhou-j"]
  vswitch_ids     = [alicloud_vswitch.vswitch-j.id]
  bind_vpcs {
    vpc_id       = alicloud_vswitch.shareVswitch.vpc_id
    region_id    = var.region
    vswitch_id   = alicloud_vswitch.shareVswitch.id
    vpc_owner_id = data.alicloud_account.current.id
  }
  bind_vpcs {
    vpc_id       = alicloud_vswitch.share-vswitch2.vpc_id
    region_id    = var.region
    vswitch_id   = alicloud_vswitch.share-vswitch2.id
    vpc_owner_id = data.alicloud_account.current.id
  }
  bind_vpcs {
    vpc_id       = alicloud_vswitch.share-vsw3.vpc_id
    region_id    = var.region
    vswitch_id   = alicloud_vswitch.share-vsw3.id
    vpc_owner_id = data.alicloud_account.current.id
  }
  log          = "0"
  period       = "1"
  log_storage  = "0"
  payment_type = "Subscription"
}
```

Create a pay-as-you-go kms instance

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_kms_instance&exampleId=20570abd-25c8-8f37-382f-db85438021960c9477b3&activeTab=example&spm=docs.r.kms_instance.1.20570abd25&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = var.region
}
variable "region" {
  default = "cn-hangzhou"
}
variable "name" {
  default = "terraform-example"
}

data "alicloud_account" "current" {}
resource "alicloud_vpc" "vpc-amp-instance-example" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "vswitch" {
  vpc_id     = alicloud_vpc.vpc-amp-instance-example.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vswitch" "vswitch-j" {
  vpc_id     = alicloud_vpc.vpc-amp-instance-example.id
  zone_id    = "cn-hangzhou-j"
  cidr_block = "172.16.2.0/24"
}

resource "alicloud_vpc" "shareVPC" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%s3", var.name)
}

resource "alicloud_vswitch" "shareVswitch" {
  vpc_id     = alicloud_vpc.shareVPC.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vpc" "share-VPC2" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%s5", var.name)
}

resource "alicloud_vswitch" "share-vswitch2" {
  vpc_id     = alicloud_vpc.share-VPC2.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_vpc" "share-VPC3" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = format("%s7", var.name)
}

resource "alicloud_vswitch" "share-vsw3" {
  vpc_id     = alicloud_vpc.share-VPC3.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_kms_instance" "default" {
  payment_type                = "PayAsYouGo"
  product_version             = 3
  vpc_id                      = alicloud_vswitch.vswitch.vpc_id
  zone_ids                    = [alicloud_vswitch.vswitch.zone_id, alicloud_vswitch.vswitch-j.zone_id]
  vswitch_ids                 = [alicloud_vswitch.vswitch.id]
  force_delete_without_backup = true
  bind_vpcs {
    vpc_id       = alicloud_vswitch.shareVswitch.vpc_id
    region_id    = var.region
    vswitch_id   = alicloud_vswitch.shareVswitch.id
    vpc_owner_id = data.alicloud_account.current.id
  }
  bind_vpcs {
    vpc_id       = alicloud_vswitch.share-vswitch2.vpc_id
    region_id    = var.region
    vswitch_id   = alicloud_vswitch.share-vswitch2.id
    vpc_owner_id = data.alicloud_account.current.id
  }
  bind_vpcs {
    vpc_id       = alicloud_vswitch.share-vsw3.vpc_id
    region_id    = var.region
    vswitch_id   = alicloud_vswitch.share-vsw3.id
    vpc_owner_id = data.alicloud_account.current.id
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_kms_instance&spm=docs.r.kms_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `bind_vpcs` - (Optional, Set) Aucillary VPCs used to access this KMS instance See [`bind_vpcs`](#bind_vpcs) below.
* `deletion_protection` - (Optional, Bool, Available since v1.277.0) Specifies whether to enable deletion protection. Default value: `false`. Valid values:
  - `true`: enables deletion protection.
  - `false`: disables deletion protection.
* `force_delete_without_backup` - (Optional, String, Available since v1.223.2) Whether to force deletion even without backup. Valid values: `true`, `false`.

  -> **NOTE:** This parameter only takes effect when deletion is triggered.

* `instance_name` - (Optional, Computed, String) The name of the resource
* `key_num` - (Optional, Int) Maximum number of stored keys. Valid values: `100` to `100000`. A subscription instance includes `1000` keys by default. Software key management instances expand the quota in increments of `10` keys on the International site and `100` keys on the China site, up to `100000` keys on both sites; hardware key management instances do not support key quota expansion. The attribute is valid when the attribute `payment_type` is `Subscription`.
* `log` - (Optional, Computed, String) Instance Audit Log Switch. This attribute was limited to Subscription (prepaid) payment type before v1.264.0. As of v1.264.0, it is also supported for PayAsYouGo (postpaid) instances. Valid values: `0`, `1`.
* `log_storage` - (Optional, Computed, Int) Instance log capacity. Unit: GB. Valid values: `0`, or `1000` to `500000` in increments of `1000`. This attribute was limited to Subscription (prepaid) payment type before v1.264.0. As of v1.264.0, it is also supported for PayAsYouGo (postpaid) instances.
* `payment_type` - (Optional, ForceNew, Computed, String) The billing method. Valid values:

  - `Subscription`: the subscription billing method.
  - `PayAsYouGo`: the pay-as-you-go billing method.
* `period` - (Optional, Int) The subscription duration. Unit: month. The value must be an integral multiple of 12. Default Value: `1`.

  -> **NOTE:**   This parameter is required if you create a subscription instance.

  -> **NOTE:** This parameter only applies during resource creation, update. If modified in isolation without other property changes, Terraform will not trigger any action.

  -> **NOTE:** An imported instance records no `period` in the state. The provider never submits the duration outside creation, so the default value showing up against the empty imported state is not reported as a change. The suppression applies only to an instance that already exists; it never applies while the instance is being created, which keeps the duration in the create request.

* `product_version` - (Optional, Computed, String) KMS Instance commodity type. Valid values:

  - `3`: software key management instance. Used with `spec` values `1000`, `2000` and `4000`.
  - `5`: accepted by this resource.

  Values other than `3` and `5` are rejected by this resource. Hardware key management instances can only be enabled in the KMS console; they cannot be created or enabled through the KMS API or Terraform.
* `renew_period` - (Optional, Int) The auto-renewal period, in months. Valid values: `0` to `36`.

  -> **NOTE:**   This parameter is required if the `RenewalStatus` parameter is set to `AutoRenewal`.

  -> **NOTE:** While `renew_status` is `ManualRenewal` the backend reports the period as `0`, because a manual-renewal instance acts on no period. The provider suppresses that zero only while the configured value is still the one recorded at the last apply, so an explicit change to `renew_period` keeps showing up as a change and is pushed to the instance. The configured period also acts on the instance once `renew_status` switches to `AutoRenewal`.
* `renew_status` - (Optional, Computed, String) The renewal status of the specified instance. Valid values:

  - `AutoRenewal`: The instance is automatically renewed.
  - `ManualRenewal`: The instance is manually renewed.
* `renewal_period_unit` - (Optional, String, Available since v1.257.0) Automatic renewal period unit, value:
  - `M`: Month.
  - `Y`: Year.

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.

* `secret_num` - (Optional, Int) Maximum number of Secrets. Valid values: `0` to `100000`, in increments of `100`. The attribute is valid when the attribute `payment_type` is `Subscription`.
* `spec` - (Optional, Int) The computation performance level of the KMS instance. Valid values: `0`, `200`, `1000`, `2000` and `4000`. The attribute is valid when the attribute `payment_type` is `Subscription`. Valid values `1000` and above require a KMS 3.0 instance (`product_version` = `3`): a legacy instance with `spec` = `200` cannot be directly upgraded to a higher spec, and the instance must be upgraded to KMS 3.0 first. For more information, see [How to enable, view, upgrade, and renew KMS instances](https://www.alibabacloud.com/help/en/kms/key-management-service/user-guide/manage-kms-instances).
* `tags` - (Optional, Map, Available since v1.259.0) The tag of the resource
* `vpc_id` - (Required, ForceNew, String) The ID of the virtual private cloud (VPC) that is associated with the KMS instance.
* `vpc_num` - (Optional, Int) The number of managed accesses. The maximum number of VPCs that can access this KMS instance. Valid values: `1` to `1000`, in increments of `1`. The attribute is valid when the attribute `payment_type` is `Subscription`.
* `vswitch_ids` - (Required, ForceNew, List) The IDs of the vSwitches that the KMS instance is bound to. Every vSwitch must reside in a zone declared in `zone_ids`, and that zone must be available for KMS.
* `zone_ids` - (Required, ForceNew, List) The IDs of the zones in which the KMS instance is deployed. Each zone must be available for KMS.

  -> **NOTE:** A KMS instance is always deployed across two zones, so `zone_ids` must list both of them. Two combinations are supported, written here as the number of `vswitch_ids` to the number of `zone_ids`: `1:2` and `2:2`. With `2:2` the two lists are paired by position - the first zone hosts the first vSwitch, the second zone hosts the second vSwitch - so order them consistently. With a single vSwitch the order carries no meaning, because the API derives that vSwitch's own zone.

  ~> **NOTE:** Do not declare a single zone. The API accepts it and picks the second zone itself, so the created instance spans two zones while the configuration lists one. A difference in the number of zones is a real difference, not an ordering one, so it is not suppressed. Starting from v2.8.0, a normal `terraform apply` records the applied configuration in the `*_last_applied` attributes: on state written by this version the backend-picked second zone is treated as a standby entry, so subsequent plans of an unchanged configuration converge to no change. On legacy state without these records, or right after `terraform import`, the first plan still proposes to destroy and recreate the instance (see the note under Attributes Reference); one real apply then records the configuration, and subsequent plans of an unchanged configuration converge.

  ~> **NOTE:** Since v1.290.0 `vswitch_ids` and `zone_ids` are ordered lists instead of sets. Previously the provider reordered each list independently before submitting it, which could pair a vSwitch with a zone it does not belong to. The change applies to instances created from v1.290.0 on. Existing instances are not replaced by the upgrade and keep the pairing they were created with: the API does not report the order back, so a difference in order alone never produces a diff, and reordering either list in the configuration of an existing instance has no effect. Re-pairing an existing instance means recreating it, with `terraform apply -replace`.

---

### `bind_vpcs`

The bind_vpcs supports the following:

* `region_id` - (Optional, String) region id
* `vswitch_id` - (Optional, String) vswitch id
* `vpc_id` - (Optional, String) VPC ID
* `vpc_owner_id` - (Optional, String) VPC owner root user ID

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `ca_certificate_chain_pem` - (String) KMS instance certificate chain in PEM format.
* `create_time` - (String) The creation time of the resource.
* `end_date` - (String, Available since v1.233.1) Instance expiration time.
* `status` - (String) Instance status.
* `renew_period_last_applied` - (Int, Available since v2.8.0) The `renew_period` of the last applied configuration. Read-only bookkeeping: while `renew_status` is `ManualRenewal` the backend reports no period, so this record is what tells the provider that a reported `0` is the backend's placeholder rather than the configured value, while an explicit change to `renew_period` stays a real change.
* `vswitch_ids_last_applied` - (List, Available since v2.8.0) The `vswitch_ids` of the last applied configuration. Read-only bookkeeping: it lets the provider tell a configured entry that was removed from the configuration apart from the standby entries the backend appends to `vswitch_ids` and `zone_ids`, so removing a configured entry still forces a replacement instead of being silently swallowed.
* `zone_ids_last_applied` - (List, Available since v2.8.0) The `zone_ids` of the last applied configuration. Read-only bookkeeping for `zone_ids`, same purpose as `vswitch_ids_last_applied`.

  ~> **NOTE:** State written by provider versions without these attributes, or by `terraform import`, has no recorded configuration. The first Read of such a state seeds `renew_period_last_applied` from the period the order query reports and the two list attributes from the deployment the API reports, so a configuration that matches that deployment converges immediately. A configuration that differs from it keeps proposing a replacement, because the plan cannot tell backend-appended standby entries apart from entries removed from the configuration; one real apply then records the configuration, and subsequent plans of an unchanged configuration converge to no change. A replacement can always be forced explicitly with `terraform apply -replace`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 60 mins) Used when create the Instance.
* `delete` - (Defaults to 10 mins) Used when delete the Instance.
* `update` - (Defaults to 60 mins) Used when update the Instance.

## Import

KMS Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_kms_instance.example <id>
```
