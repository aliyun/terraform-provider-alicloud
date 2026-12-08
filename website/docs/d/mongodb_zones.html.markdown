---
subcategory: "MongoDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_mongodb_zones"
sidebar_current: "docs-alicloud-datasource-mongodb-zones"
description: |-
    Provides a list of availability zones for mongoDB that can be used by an Alibaba Cloud account.
---

# alicloud_mongodb_zones

This data source provides availability zones for mongoDB that can be accessed by an Alibaba Cloud account within the region configured in the provider.

-> **NOTE:** Available since v1.73.0+.

## Example Usage

```terraform
# Declare the data source
data "alicloud_mongodb_zones" "zones_ids" {}

# Create an mongoDB instance with the first matched zone
resource "alicloud_mongodb_instance" "mongodb" {
  zone_id = data.alicloud_mongodb_zones.zones_ids.zones[0].id

  # Other properties...
}
```

## Argument Reference

The following arguments are supported:

* `multi` - (Optional, Bool) Indicate whether the zones can be used in a multi AZ configuration. Default to `false`. Multi AZ is usually used to launch MongoDB instances.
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
