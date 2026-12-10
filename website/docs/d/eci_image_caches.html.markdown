---
subcategory: "Elastic Container Instance (ECI)"
layout: "alicloud"
page_title: "Alicloud: alicloud_eci_image_caches"
sidebar_current: "docs-alicloud-eci-image-caches"
description: |-
  Provides a collection of ECI Image Cache to the specified filters.
---

# alicloud_eci_image_caches

Provides a collection of ECI Image Cache to the specified filters.

-> **NOTE:** Available since v1.90.0.

## Example Usage

```terraform
data "alicloud_eci_image_caches" "example" {
  ids = ["imc-bp1ef0dyp7ldhb1d****"]
}

output "image_cache" {
  value = data.alicloud_eci_image_caches.example.caches.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list ids of ECI Image Cache.
* `name_regex` - (Optional, String) A regex string to filter results by the image cache name.
* `image` - (Optional, String) Find the mirror cache containing it according to the image name.
* `image_cache_name` - (Optional, String) The name of ECI Image Cache.
* `snapshot_id` - (Optional, String) The id of snapshot.
* `status` - (Optional, String) The status of ECI Image Cache. Valid values: `Creating`, `Failed`, `Preparing`, `Ready`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list ids of ECI Image Cache.
* `names` - (List) A list of ECI Image Cache names.
* `caches` - A list of caches.

---

### `caches`

The caches supports the following attributes:

* `id` - (String) The ID of the ECI Image Cache.
* `container_group_id` - (String) The id of container group.
* `expire_date_time` - (String) The time of expired.
* `image_cache_id` - (String) The id of the ECI Image Cache.
* `image_cache_name` - (String) The name of the ECI Image Cache.
* `images` - (List) The list of cached images.
* `progress` - (String) The progress of ECI Image Cache.
* `snapshot_id` - (String) The id of snapshot.
* `status` - (String) The status of ECI Image Cache.
* `events` - Image cache pulls image event information.

---

### `caches-events`

The events supports the following attributes:

* `first_timestamp` - (String) Start time.
* `last_timestamp` - (String) End time.
* `count` - (Int) Number of events.
* `message` - (String) The content of the event.
* `name` - (String) The name of event.
* `type` - (String) The type of event.
