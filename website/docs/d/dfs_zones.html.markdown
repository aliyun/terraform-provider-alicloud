---
subcategory: "Apsara File Storage for HDFS (DFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dfs_zones"
sidebar_current: "docs-alicloud-datasource-dfs-zones"
description: |-
    Provides a list of DFS Zones And Configurations to the user.
---

# alicloud_dfs_zones

This data source provides the DFS Zones And Configurations of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.140.0.

## Example Usage

Basic Usage

```terraform

data alicloud_dfs_zones "default" {}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `zones` - A list of HDFS Zones And Configurations.

---

### `zones`

The zones supports the following attributes:

* `zone_id` - (String) The zone ID.
* `options` -  A list of available configurations of the Zone.

---

### `zones-options`

The options supports the following attributes:

* `storage_type` - (String) The storage specifications of the File system. Valid values: `PERFORMANCE`, `STANDARD`.
* `protocol_type` - (String) The protocol type. Valid values: `HDFS`.
