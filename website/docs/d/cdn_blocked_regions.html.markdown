---
subcategory: "CDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_cdn_blocked_regions"
sidebar_current: "docs-alicloud-datasource-cdn-blocked-regions"
description: |-
  Provides a list of Cdn Blocked Regions to the user.
---

# alicloud_cdn_blocked_regions

This data source provides the Cdn blocked regions.

-> **NOTE:** Available since v1.173.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cdn_blocked_regions" "example" {
  language = "zh"
}
```

## Argument Reference

The following arguments are supported:

* `language` - (Required, String) The language. Valid values: `zh`, `en`, `jp`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `regions` - A list of Cdn Blocked Regions.

---

### `regions`

The regions supports the following attributes:

* `continent` - (String) The region to which the country belongs.
* `countries_and_regions` - (String) National region abbreviation.
* `countries_and_regions_name` - (String) The name of the country and region.
