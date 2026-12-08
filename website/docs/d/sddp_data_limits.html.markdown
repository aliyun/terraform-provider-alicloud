---
subcategory: "Data Security Center (SDDP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sddp_data_limits"
sidebar_current: "docs-alicloud-datasource-sddp-data-limits"
description: |-
  Provides a list of Sddp Data Limits to the user.
---

# alicloud_sddp_data_limits

This data source provides the Sddp Data Limits of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.159.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_sddp_data_limits" "ids" {}
output "sddp_data_limit_id_1" {
  value = data.alicloud_sddp_data_limits.ids.limits.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Data Limit IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `parent_id` - (Optional, String) The parent asset ID of the data asset.
* `resource_type` - (Optional, String) The type of the service to which the data asset belongs. Valid values: `MaxCompute`, `OSS`, `RDS`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `limits` - A list of Sddp Data Limits.

---

### `limits`

The limits supports the following attributes:

* `audit_status` - (Int) Whether to enable the log auditing feature.
* `check_status` - (Int) The status of the connectivity test between the data asset and SDDP.
* `data_limit_id` - (String) The first ID of the resource.
* `engine_type` -(String) The type of the database.
* `id` - (String) The ID of the Data Limit.
* `local_name` - (String) The name of the service to which the data asset belongs.
* `log_store_day` - (Int) The retention period of raw logs after you enable the log auditing feature.
* `parent_id` - (String) The ID of the data asset.
* `port` - (Int) The port that is used to connect to the database.
* `resource_type` - (String) The type of the service to which the data asset belongs.
* `user_name` - (String) The name of the user who owns the data asset.
