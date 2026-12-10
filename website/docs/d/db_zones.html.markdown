---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_db_zones"
sidebar_current: "docs-alicloud-datasource-db-zones"
description: |-
    Provides a list of availability zones for RDS that can be used by an Alibaba Cloud account.
---

# alicloud_db_zones

This data source provides availability zones for RDS that can be accessed by an Alibaba Cloud account within the region configured in the provider.

-> **NOTE:** Available since v1.73.0.

## Example Usage

```terraform
data "alicloud_db_zones" "example" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "Basic"
  db_instance_storage_type = "cloud_essd"
}
```

## Argument Reference

The following arguments are supported:

* `multi` - (Deprecated, Bool) It has been deprecated from version 1.137.0 and using `multi_zone` instead. Default Value: `false`.
* `multi_zone` - (Optional, Bool, Available in 1.137.0) Indicate whether the zones can be used in a multi AZ configuration. Default to `false`. Multi AZ is usually used to launch RDS instances.
* `instance_charge_type` - (Optional, String) Filter the results by a specific instance charge type. Valid values: `PrePaid` and `PostPaid` and `Serverless`. Default to `PostPaid`.
* `engine` - (Optional, String, Available in 1.134.0) Database type. Valid values: `MariaDB`, `MySQL`, `PPAS`, `PostgreSQL`, `SQLServer`. If not set, it will match all of engines.
* `engine_version` - (Optional, String, Available in 1.134.0) Database version required by the user. Value options can refer to the latest docs [detail info](https://www.alibabacloud.com/help/doc-detail/26228.htm) `EngineVersion`.
* `category` - (Optional, String, Available in 1.134.0) DB Instance category. the value like [`Basic`, `HighAvailability`, `Finance`, `AlwaysOn`, `serverless_basic`, `serverless_standard`, `serverless_ha`, `cluster`], [detail info](https://www.alibabacloud.com/help/doc-detail/69795.htm). Valid values: `Basic`, `HighAvailability`, `AlwaysOn`, `Finance`, `serverless_basic`, `serverless_standard`, `serverless_ha`, `cluster`.
* `db_instance_storage_type` - (Optional, String, Available in 1.134.0) The DB instance storage space required by the user. Valid values: `cloud_auto`, `cloud_essd`, `cloud_essd2`, `cloud_essd3`, `cloud_ssd`, `general_essd`, `local_ssd`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of zone IDs.
* `zones` - A list of availability zones.

---

### `zones`

The zones supports the following attributes:

* `id` - (String) ID of the zone.
* `multi_zone_ids` - (List) A list of zone ids in which the multi zone.
