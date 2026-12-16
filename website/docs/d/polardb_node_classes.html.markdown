---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_node_classes"
sidebar_current: "docs-alicloud-datasource-polardb-node-classes"
description: |-
    Provides a list of PolarDB node classes info.
---

# alicloud_polardb_node_classes

This data source provides the PolarDB node classes resource available info of Alibaba Cloud.

-> **NOTE:** Available since v1.81.0+

## Example Usage

```terraform
data "alicloud_polardb_node_classes" "resources" {
  pay_type   = "PostPaid"
  db_type    = "MySQL"
  db_version = "5.6"
}

output "polardb_node_classes" {
  value = data.alicloud_polardb_node_classes.resources.classes
}

output "polardb_available_zone_id" {
  value = data.alicloud_polardb_node_classes.resources.classes[0].zone_id
}
```

## Argument Reference

The following arguments are supported:

* `pay_type` - (Required, String) Filter the results by charge type. Valid values: `PrePaid` and `PostPaid`.
* `db_type` - (Optional, String) Database type. If `db_type` is set, `db_version` also needs to be set. Supported values:
  - `MySQL`: PolarDB for MySQL.
  - `PostgreSQL`: PolarDB for PostgreSQL.
  - `Oracle`: PolarDB for Oracle.
* `db_version` - (Optional, String) Database version required by the user. Value options can refer to the latest docs [detail info](https://www.alibabacloud.com/help/doc-detail/98169.htm) `DBVersion`. If `db_version` is set, `db_type` also needs to be set.
* `db_node_class` - (Optional, String) The PolarDB node class. The available specifications vary by region, zone, engine, and engine version. Refer to `DescribeDBClusterAvailableResources` and its `AvailableZones[].SupportedEngines[].AvailableResources[].DBNodeClass` field for the supported values; this data source returns them in `classes`.
* `category` - (Optional, String) The PolarDB node cluster series. Valid values: `Normal`, `Basic`, `ArchiveNormal`, `NormalMultimaster`, `SENormal`.
* `region_id` - (Optional, String) The Region to launch the PolarDB cluster.
* `zone_id` - (Optional, String) The Zone to launch the PolarDB cluster.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform apply`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `classes` - A list of PolarDB node classes.

---

### `classes`

The classes supports the following attributes:

* `zone_id` - (String) The Zone to launch the PolarDB cluster.
* `supported_engines` - A list of PolarDB node classes in the zone.

---

### `classes-supported_engines`

The supported_engines supports the following attributes:

* `engine` - (String) In the zone, the database type supports classes in the following `available_resources`.
* `available_resources` - A list of PolarDB node available classes.

---

### `classes-supported_engines-available_resources`

The available_resources supports the following attributes:

* `db_node_class` - (String) PolarDB node available class.
