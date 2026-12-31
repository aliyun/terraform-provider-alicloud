---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_vvp_instance"
description: |-
  Provides a Alicloud Realtime Compute Vvp Instance resource.
---

# alicloud_realtime_compute_vvp_instance

Provides a Realtime Compute Vvp Instance resource.

For information about Realtime Compute Vvp Instance and how to use it, see [What is Vvp Instance](https://api.aliyun.com/api/foasconsole/2021-10-28/CreateInstance?RegionId=cn-hangzhou).

-> **NOTE:** Available since v1.214.0.

-> **NOTE:** Destroying a `Subscription` instance fails with an error since v2.1.0. To destroy it, set `force_delete = true` to convert the instance to `PayAsYouGo` automatically before deletion (available since v2.9.0; see the conversion restrictions below), or unsubscribe it in the Alibaba Cloud console. To remove the instance from the state only, run `terraform state rm`.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_realtime_compute_vvp_instance&exampleId=792066f6-d31f-1430-6938-efd5b5ea05572cbef86a&activeTab=example&spm=docs.r.realtime_compute_vvp_instance.0.792066f6d3&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "zone_id" {
  default = "cn-hangzhou-k"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id  = data.alicloud_vpcs.default.ids.0
  zone_id = var.zone_id
}

resource "alicloud_oss_bucket" "defaultOSS" {
  bucket = "${var.name}-${random_integer.default.result}"
}

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  storage {
    oss {
      bucket = alicloud_oss_bucket.defaultOSS.bucket
    }
  }

  vvp_instance_name = "${var.name}-${random_integer.default.result}"
  vpc_id            = data.alicloud_vpcs.default.ids.0
  vswitch_ids = [
    "${data.alicloud_vswitches.default.ids.0}"
  ]
  payment_type = "PayAsYouGo"
}
```

### Deleting `alicloud_realtime_compute_vvp_instance` or removing it from your configuration

The `alicloud_realtime_compute_vvp_instance` resource manages `payment_type = "Subscription"` workspaces. Destroying such a workspace with `force_delete` unset or `false` fails with an error that lists the escape paths. When `force_delete` is set to `true`, destroy converts the workspace to `PayAsYouGo` and then releases it. The conversion refunds the remaining actual paid amount and stored-value card balance per the product refund policy; coupons and vouchers are not refunded. The conversion requires a running workspace that has not expired, has no arrears or unpaid conversion orders, is not an ARM (Yitian) architecture workspace, does not have cross-zone high availability enabled, and does not use hybrid billing. You can also unsubscribe the workspace in the Alibaba Cloud console.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_realtime_compute_vvp_instance&spm=docs.r.realtime_compute_vvp_instance.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_renew_duration` - (Optional, Int) The auto-renewal period of the subscription instance. It only takes effect when `payment_type = "Subscription"` and `renew_status = "AutoRenewal"`. Valid values: `1`, `2`, `3`, `6`, `12`. The unit is specified by `renewal_duration_unit`.
* `duration` - (Optional, Int) The number of subscription periods. If the payment type is PRE, this parameter is required.
* `force_delete` - (Optional, Bool, Available since v2.9.0) Used to forcibly delete a `Subscription` instance. When set to `true`, the instance is converted to `PayAsYouGo` before deletion, which refunds the remaining actual paid amount and stored-value card balance per the product refund policy (coupons and vouchers are not refunded) and then releases the workspace. The conversion requires a running workspace that has not expired, has no arrears or unpaid conversion orders, is not an ARM (Yitian) architecture workspace, does not have cross-zone high availability enabled, and does not use hybrid billing. Defaults to `false`.
* `payment_type` - (Required, ForceNew, String) The payment type of the resource. Valid values: `PayAsYouGo`, `Subscription`.
* `pricing_cycle` - (Optional, String) The subscription period. If the payment type is PRE, this parameter is required. Valid values: `Month`.
* `renew_status` - (Optional, Computed, String) The renewal status of the subscription instance. It only takes effect when `payment_type = "Subscription"`. Valid values: `AutoRenewal`, `ManualRenewal`, `NotRenewal`.
* `renewal_duration_unit` - (Optional, Computed, String) The unit of the auto-renewal period. It only takes effect when `payment_type = "Subscription"` and `renew_status = "AutoRenewal"`. Valid values: `M` (month), `Y` (year).
* `resource_group_id` - (Optional, Computed, String) The resource group to which the newly purchased instance belongs.
* `resource_spec` - (Optional, Computed, List) Resource specifications. See [`resource_spec`](#resource_spec) below.
* `storage` - (Required, ForceNew, List) Store information. See [`storage`](#storage) below.
* `default_namespace_resource_spec` - (Optional, ForceNew, List, Available since v2.2.0) The default namespace resource configuration. See [`default_namespace_resource_spec`](#default_namespace_resource_spec) below.
* `vswitch_ids` - (Required, ForceNew, List) Virtual Switch ID.
* `vpc_id` - (Required, ForceNew, String) The VPC ID of the user.
* `vvp_instance_name` - (Required, ForceNew, String) The name of the workspace.
* `tags` - (Optional, Map) The tags of the resource.
* `zone_id` - (Optional, ForceNew, Deprecated since v2.3.0, String) The zone ID of the resource. Field `zone_id` has been deprecated from version 2.3.0.

---

### `resource_spec`

The resource_spec supports the following:

* `cpu` - (Optional, Computed, Int) CPU number.
* `memory_gb` - (Optional, Computed, Int) Memory size.

---

### `storage`

The storage supports the following:

* `oss` - (Required, ForceNew, List) OSS stores information. See [`oss`](#storage-oss) below.

---

### `storage-oss`

The oss supports the following:

* `bucket` - (Required, ForceNew, String) OSS Bucket name.

---

### `default_namespace_resource_spec`

The default_namespace_resource_spec supports the following:

* `cpu` - (Optional, Int) The number of CPUs.
* `memory_gb` - (Optional, Int) The memory size.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `resource_id` - (String, Available since v1.264.0) The ID of the K8s cluster.
* `create_time` - (String) The creation time of the resource.
* `status` - (String) The status of the resource.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 35 mins) Used when create the Vvp Instance.
* `delete` - (Defaults to 35 mins) Used when delete the Vvp Instance.
* `update` - (Defaults to 35 mins) Used when update the Vvp Instance.

## Import

Realtime Compute Vvp Instance can be imported using the id, e.g.

```shell
$ terraform import alicloud_realtime_compute_vvp_instance.example <id>
```
