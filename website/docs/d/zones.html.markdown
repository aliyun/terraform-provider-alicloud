---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_zones"
sidebar_current: "docs-alicloud-datasource-zones"
description: |-
  Provides a list of availability zones that can be used by an Alibaba Cloud account.
---

# alicloud_zones

This data source provides availability zones that can be accessed by an Alibaba Cloud account within the region configured in the provider.

-> **NOTE:** Available since v0.1.0

-> **NOTE:** If one zone is sold out, it will not be exported.

## Example Usage

```terraform
# Declare the data source
data "alicloud_zones" "zones_ds" {
  available_instance_type = "ecs.n4.large"
  available_disk_category = "cloud_ssd"
}
```

## Argument Reference

The following arguments are supported:

* `available_instance_type` - (Optional, String) Filter the results by a specific instance type. The value must start with `ecs.`, for example `ecs.g6.large`.
* `available_resource_creation` - (Optional, String) Filter the results by a specific resource type.
Valid values: `Instance`, `Disk`, `VSwitch`, `Rds`, `KVStore`, `FunctionCompute`, `Elasticsearch`, `Slb`.

-> **NOTE:** From version 1.134.0, the `available_resource_creation` value "Rds" has been deprecated.
If you want to fetch the available zones for RDS instance, you can use datasource [alicloud_db_zones](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/db_zones)

* `available_disk_category` - (Optional, String) Filter the results by a specific disk category. Can be either `cloud`, `cloud_efficiency`, `cloud_ssd`, `ephemeral_ssd`. Valid values: `all`, `cloud`, `ephemeral_ssd`, `cloud_essd`, `cloud_efficiency`, `cloud_ssd`, `local_disk`.
* `multi` - (Optional, type: bool, Bool) Indicate whether the zones can be used in a multi AZ configuration. Default to `false`. Multi AZ is usually used to launch RDS instances.
* `instance_charge_type` - (Optional, String) Filter the results by a specific ECS instance charge type. Valid values: `PrePaid` and `PostPaid`. Default to `PostPaid`.
* `network_type` - (Optional, String) Filter the results by a specific network type. Valid values: `Classic` and `Vpc`.
* `spot_strategy` - (Optional, String) Filter the results by a specific ECS spot type. Valid values: `NoSpot`, `SpotWithPriceLimit` and `SpotAsPriceGo`. Default to `NoSpot`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool, Available since 1.36.0) Default to `false` and only output `id` in the `zones` block. Set it to true can output more details.
* `available_slb_address_type` - (Optional, String, Available since 1.45.0) Filter the results by a slb instance address type. Can be either `Vpc`, `classic_internet` or `classic_intranet`
* `available_slb_address_ip_version` - (Optional, String, Available since 1.45.0) Filter the results by a slb instance address version. Can be either `ipv4`, or `ipv6`.

  -> **NOTE:** The disk category `cloud` has been outdated and can only be used by non-I/O Optimized ECS instances. Many availability zones don't support it. It is recommended to use `cloud_efficiency` or `cloud_ssd`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of zone IDs.
* `zones` - A list of availability zones.

---

### `zones`

The zones supports the following attributes:

* `id` - (String) ID of the zone.
* `local_name` - (String) Name of the zone in the local language.
* `available_instance_types` - (List) Allowed instance types.
* `available_resource_creation` - (List) Type of resources that can be created.
* `available_disk_categories` - (List) Set of supported disk categories.
* `multi_zone_ids` - (List) A list of zone ids in which the multi zone.
* `slb_slave_zone_ids` - (List) A list of slb slave zone ids in which the slb master zone.
