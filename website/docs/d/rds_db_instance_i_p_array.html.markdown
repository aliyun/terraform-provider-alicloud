---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_db_instance_i_p_array"
description: |-
  Provides the IP whitelist groups of an ApsaraDB RDS instance.
---

# alicloud_rds_db_instance_i_p_array

The `alicloud_rds_db_instance_i_p_array` data source provides the IP whitelist groups of an ApsaraDB RDS instance. Given an instance ID, it returns the user whitelist groups of that instance, including the default group, and can filter the result by a group name or by a regular expression.

For information on the API and its fields, see [DescribeDBInstanceIPArrayList](https://www.alibabacloud.com/help/en/rds/developer-reference/api-rds-2014-08-15-describedbinstanceiparraylist).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** This data source is read-only. Both filters run in the provider because the API accepts no group name filter, and a group must match both filters when both are configured. Groups whose `attribute` is not empty, such as hidden system groups and template groups, are excluded. The data source does not expose the API's `WhitelistNetworkType` parameter, so the result covers every network type. Group identity is the exact group name reported by the API: names that differ only in case are returned as separate groups, while entries that share the exact same name are merged with their IP addresses de-duplicated and sorted. Groups are sorted by name, and a group reported more than once keeps the smallest non-empty `security_ip_type`, so the result does not depend on the order of the API response.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

data "alicloud_db_zones" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  instance_charge_type     = "PostPaid"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
}

locals {
  zone_id = data.alicloud_db_zones.default.zones.0.id
}

data "alicloud_db_instance_classes" "default" {
  zone_id                  = local.zone_id
  engine                   = "MySQL"
  engine_version           = "8.0"
  category                 = "HighAvailability"
  db_instance_storage_type = "cloud_essd"
  instance_charge_type     = "PostPaid"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  zone_id      = local.zone_id
  cidr_block   = "172.16.0.0/24"
}

resource "alicloud_db_instance" "default" {
  engine                   = "MySQL"
  engine_version           = "8.0"
  db_instance_storage_type = "cloud_essd"
  instance_type            = data.alicloud_db_instance_classes.default.instance_classes.0.instance_class
  instance_storage         = data.alicloud_db_instance_classes.default.instance_classes.0.storage_range.0.min
  instance_charge_type     = "Postpaid"
  category                 = "HighAvailability"
  vswitch_id               = alicloud_vswitch.default.id
  instance_name            = var.name
  security_ips             = ["10.0.0.1"]

  db_instance_ip_arrays {
    name         = "office"
    security_ips = ["10.10.10.0/24"]
  }
}

data "alicloud_rds_db_instance_i_p_array" "default" {
  instance_id = alicloud_db_instance.default.id
}

data "alicloud_rds_db_instance_i_p_array" "office" {
  instance_id               = alicloud_db_instance.default.id
  db_instance_ip_array_name = "office"
}

output "ip_array_names" {
  value = data.alicloud_rds_db_instance_i_p_array.default.names
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required, String) The ID of the RDS instance whose whitelist groups are queried.
* `db_instance_ip_array_name` - (Optional, String) The group name to filter by. The comparison is case-insensitive and matches every group whose name differs only in case. When omitted or empty, every user group of the instance is returned. When `name_regex` is also configured, a group must match both filters.
* `name_regex` - (Optional, String) A regex string to filter results by whitelist group name. The filter is applied on the provider side. An invalid regular expression fails at plan time. When `db_instance_ip_array_name` is also configured, a group must match both filters.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (Read-Only, String) The ID of the data source, derived from `instance_id` and the filters so that it stays stable across refreshes.
* `names` - (Read-Only, List) The whitelist group names that match the configured filters, sorted case-insensitively by name with the exact spelling breaking ties. Groups whose names differ only in case are returned as separate entries.
* `ip_arrays` - (Read-Only, List) The whitelist groups that match the configured filters, in the same order as `names`. See [`ip_arrays`](#ip_arrays) below.

---

### `ip_arrays`

The `ip_arrays` blocks support the following attributes:

* `name` - (Read-Only, String) The exact whitelist group name reported by the API.
* `security_ips` - (Read-Only, List) The IP addresses of the whitelist group, sorted lexicographically. Each entry is an IP address or a CIDR block, such as `10.0.0.1` or `172.16.0.0/24`. When the group contains no address, the list is empty rather than null.
* `security_ip_type` - (Read-Only, String) The address type of the whitelist group, such as `IPv4`, or an empty string when the API reports no type. When the API reports the same exact group name more than once, the smallest non-empty type is returned.
* `attribute` - (Read-Only, String) The attribute reported by the API for the whitelist group. It mirrors the API value, which is an empty string for user groups; groups with a non-empty attribute, such as hidden system groups and template groups, are excluded from the result.
