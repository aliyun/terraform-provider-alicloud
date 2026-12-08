---
subcategory: "Time Series Database (TSDB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_tsdb_zones"
sidebar_current: "docs-alicloud-datasource-tsdb-zones"
description: |-
  Provides a list of Time Series Database (TSDB) instance available zones to the user.
---

# alicloud_tsdb_zones

This data source provides the available zones with the Time Series Database (TSDB) Instance of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.112.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_tsdb_zones" "example" {}

output "first_tsdb_zones_id" {
  value = data.alicloud_tsdb_zones.example.zones.0.zone_id
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of TSDB instance zone IDs.
* `zones` - A list of TSDB Instance zones.

---

### `zones`

The zones supports the following attributes:

* `id` - (String) The ID of zone.
* `zone_id` - (String) The zone ID.
* `local_name` - (String) The local name.
