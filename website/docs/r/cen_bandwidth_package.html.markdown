---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_bandwidth_package"
description: |-
  Provides a Alicloud CEN bandwidth package resource.
---

# alicloud_cen_bandwidth_package

Provides a CEN bandwidth package resource. The CEN bandwidth package is an abstracted object that includes an interconnection bandwidth and interconnection areas. To buy a bandwidth package, you must specify the areas to connect. An area consists of one or more Alibaba Cloud regions. The areas in CEN include Mainland China, Asia Pacific, North America, and Europe.

For information about CEN and how to use it, see [Manage bandwidth packages](https://www.alibabacloud.com/help/en/cen/developer-reference/api-cbn-2017-09-12-createcenbandwidthpackage).

-> **NOTE:** Available since v1.18.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cen_bandwidth_package&exampleId=af9941dc-7b32-fad5-25ab-d125a19110be0c3a64f1&activeTab=example&spm=docs.r.cen_bandwidth_package.0.af9941dc7b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_cen_bandwidth_package" "example" {
  bandwidth                  = 5
  cen_bandwidth_package_name = "tf_example"
  geographic_region_a_id     = "China"
  geographic_region_b_id     = "China"
}
```

### Deleting `alicloud_cen_bandwidth_package` or removing it from your configuration

The `alicloud_cen_bandwidth_package` resource allows you to manage `payment_type = "PrePaid"` bandwidth package, but Terraform cannot destroy it.
Deleting the subscription resource or removing it from your configuration will remove it from your statefile and management, but will not destroy the Bandwidth Package.
You can resume managing the subscription bandwidth package via the AlibabaCloud Console.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cen_bandwidth_package&spm=docs.r.cen_bandwidth_package.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

-> **NOTE:** PrePaid mode will deduct fees from the account directly and the bandwidth package can't be deleted before expired time.

* `bandwidth` - (Required, Int) The bandwidth in Mbps of the bandwidth package. Cannot be less than 2Mbps.
* `geographic_region_ids` - (Required, Deprecated from 1.98.0+, Set) Field `geographic_region_ids` has been deprecated from version 1.97.0. Use `geographic_region_a_id` and `geographic_region_b_id` instead. This parameter conflicts with `geographic_region_a_id`, `geographic_region_b_id`.
* `name` - (Optional, Deprecated from 1.98.0+, String) Field `name` has been deprecated from version 1.97.0. Use `cen_bandwidth_package_name` and instead.
* `description` - (Optional, String) The description of the bandwidth package. Default to `null`.
* `charge_type` - (Optional, Deprecated from 1.98.0+, String) Field `charge_type` has been deprecated from version 1.97.0. Use `payment_type` and instead. Valid values: `PostPaid`, `PrePaid`. This parameter conflicts with `payment_type`.
* `period` - (Optional, Int) The purchase period in month. Valid value: `1`, `2`, `3`, `6`, `12`.

  -> **NOTE:** The attribute `period` is only used to create Subscription instance or modify the PayAsYouGo instance to Subscription. Once effect, it will not be modified that means running `terraform apply` will not effect the resource.
* `geographic_region_a_id` - (Optional, ForceNew, Computed, String, Available since v1.98.0) The area A to which the network instance belongs. Valid values: `China` | `North-America` | `Asia-Pacific` | `Europe` | `Australia` | `Middle-East` | `South-America`.
* `geographic_region_b_id` - (Optional, ForceNew, Computed, String, Available since v1.98.0) The area B to which the network instance belongs. Valid values: `China` | `North-America` | `Asia-Pacific` | `Europe` | `Australia` | `Middle-East` | `South-America`.
* `payment_type` - (Optional, ForceNew, Computed, String, Available since v1.98.0) The billing method. Valid value: `PostPaid` | `PrePaid`. Default to `PrePaid`. If set to PrePaid, the bandwidth package can't be deleted before expired time. Valid values: `PostPaid`, `PrePaid`. This parameter conflicts with `charge_type`.
* `cen_bandwidth_package_name` - (Optional, Computed, String, Available since v1.98.0) The name of the bandwidth package. Defaults to `null`.
* `auto_renew` - (Optional, Bool, Available since v1.267.0) Whether to enable auto-renewal for the bandwidth package. Only applicable when `payment_type` is `PrePaid`. Valid values: `true`, `false`. Default to `false`.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.
* `auto_renew_duration` - (Optional, ForceNew, Int) The duration of each auto-renewal period, in months. Only applicable when `auto_renew` is set to `true`. Valid values: `1` to `12`. Default to `1`.

  -> **NOTE:** The parameter only takes effect during resource creation and is not refreshed from the API. Explicitly modifying it forces the bandwidth package to be recreated, while importing an existing package whose state does not hold the attribute does not trigger a replacement.
* `tags` - (Optional, Map) The tags of the resource.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the bandwidth package.
* `expired_time` - (String) The time of the bandwidth package to expire.
* `status` - (String) The association status of the bandwidth package.
* `tags` - (Optional, Map) The tags of the resource.

## Timeouts

-> **NOTE:** Available since v1.98.0.
The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 11 mins) Used when creating the CEN bandwidth package. (until it reaches the initial `Idle` status).
* `delete` - (Defaults to 11 mins) Used when delete the CEN bandwidth package.
* `update` - (Defaults to 5 mins) Used when update the CEN bandwidth package. (until it reaches the initial `Idle` status).

## Import

CEN bandwidth package can be imported using the id, e.g.

```shell
$ terraform import alicloud_cen_bandwidth_package.example cenbwp-abc123456
```
