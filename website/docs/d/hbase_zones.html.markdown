---
subcategory: "HBase"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbase_zones"
sidebar_current: "docs-alicloud-datasource-hbase-zones"
description: |-
    Provides a list of availability zones for HBase that can be used by an Alibaba Cloud account.
---

# alicloud_hbase_zones

This data source provides availability zones for HBase that can be accessed by an Alibaba Cloud account within the region configured in the provider.

-> **NOTE:** Available since v1.73.0+.

## Example Usage

```terraform
data "alicloud_hbase_zones" "zones_ids" {}

resource "alicloud_hbase_instance" "hbase" {
  zone_id = data.alicloud_hbase_zones.zones_ids.zones[0].id

  # Other properties...
}
```

## Argument Reference

The following arguments are supported:

* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of zone IDs.
* `zones` - A list of availability zones.

---

### `zones`

The zones supports the following attributes:

* `id` - (String) ID of the zone.
