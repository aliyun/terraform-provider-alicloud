---
subcategory: "Click House"
layout: "alicloud"
page_title: "Alicloud: alicloud_click_house_regions"
sidebar_current: "docs-alicloud-datasource-click-house-regions"
description: |-
  Provides a list of Click House Regions to the user.
---

# alicloud_click_house_regions

This data source provides the Click House Regions of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.138.0.

## Example Usage

Basic Usage

```terraform
data alicloud_click_house_regions "default1" {
  current = true
}
data alicloud_click_house_regions "default2" {
  region_id = "cn-hangzhou"
}

```

## Argument Reference

The following arguments are supported:

* `region_id` - (Optional, String) You can use specified `region_id` to find the region and available zones information that supports ClickHouse. It conflicts with `current`.
* `current` - (Optional, Bool) Set to true to match only the region configured in the provider. Default value: `true`. It conflicts with `region_id`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `regions` - A list of Click House Regions.

---

### `regions`

The regions supports the following attributes:

* `region_id` - (String) The Region ID.
* `zone_ids` -  A list of available zone ids in the `region_id`.

---

### `regions-zone_ids`

The zone_ids supports the following attributes:

* `vpc_enabled` - (Bool) Whether to support vpc network.
* `zone_id` - (String) The zone ID.
