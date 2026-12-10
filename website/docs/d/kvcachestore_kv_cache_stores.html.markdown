---
subcategory: "Kvcachestore"
layout: "alicloud"
page_title: "Alicloud: alicloud_kvcachestore_kv_cache_stores"
sidebar_current: "docs-alicloud-datasource-kvcachestore-kv-cache-stores"
description: |-
  Provides a list of Kvcachestore Kv Cache Store owned by an Alibaba Cloud account.
---

# alicloud_kvcachestore_kv_cache_stores

This data source provides Kvcachestore Kv Cache Store available to the user. [What is Kv Cache Store](https://next.api.alibabacloud.com/document/Kvcachestore/2026-06-17/CreateKVCacheStore)

-> **NOTE:** Available since v1.294.0.

## Example Usage

```terraform
data "alicloud_kvcachestore_kv_cache_stores" "default" {
  name = "terraform-example"
}

output "first_store_id" {
  value = data.alicloud_kvcachestore_kv_cache_stores.default.stores.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Kv Cache Store IDs.
* `kvcs_ids` - (Optional, String) The ID of the Kv Cache Store used to filter the results.
* `name` - (Optional, String) The instance name used to filter the results.
* `status` - (Optional, String) The instance status used to filter the results. Valid values: `Creating`, `Available`, `InUse`, `Stopping`, `Stopped`, `Deleting`.
* `zone_id` - (Optional, String) The zone ID used to filter the results.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `stores` - A list of Kv Cache Store entries.

---

### `stores`

The stores supports the following attributes:

* `id` - (String) The ID of the instance. The value is the same as `kvcs_id`.
* `kvcs_id` - (String) The ID of the instance.
* `capacity` - (Int) The storage capacity of the instance. Unit: GiB.
* `create_time` - (String) The creation time of the instance (ISO 8601).
* `description` - (String) The description of the instance.
* `hpn_zone` - (String) The cluster ID (HPN zone) of the instance.
* `name` - (String) The name of the instance.
* `payment_type` - (String) The payment type of the instance.
* `region_id` - (String) The region ID of the instance.
* `status` - (String) The status of the instance.

  -> **NOTE:** This field is only available when `enable_details` is `true`.
* `zone_id` - (String) The zone ID of the instance.
