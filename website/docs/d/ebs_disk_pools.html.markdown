---
subcategory: "Elastic Block Storage (EBS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ebs_disk_pools"
description: |-
  Provides a list of Alicloud Elastic Block Storage(EBS) DiskPools to the user.
---

# alicloud_ebs_disk_pools

This data source provides the Agentic DiskPools of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
data "alicloud_ebs_disk_pools" "default" {
  zone_id = "cn-hangzhou-k"
}

output "disk_pool_ids" {
  value = data.alicloud_ebs_disk_pools.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List of String) A list of DiskPool IDs to filter results.
* `region_id` - (Optional, String) The region ID of the DiskPools. It must match the region configured on the provider; a mismatch is rejected because the requests are signed and routed for the provider region. If not set, the region configured on the provider is used.
* `zone_id` - (Optional, String) The zone ID used to filter DiskPools.
* `disk_pool_name` - (Optional, String) The DiskPool name used to filter results.
* `status` - (Optional, String) The DiskPool status used to filter results. Valid values: `Creating`, `Running` and `Deleting`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source, derived from the returned DiskPool IDs.
* `ids` - A list of the DiskPool IDs that match the configured filters.
* `pools` - A list of DiskPools. Each element contains the following attributes:
  - `id` - The ID of the DiskPool.
  - `disk_pool_id` - The ID of the DiskPool.
  - `region_id` - The region ID of the DiskPool.
  - `zone_id` - The zone ID of the DiskPool.
  - `capacity_gb` - The capacity of the DiskPool in GB.
  - `type` - The type of the DiskPool.
  - `disk_pool_name` - The name of the DiskPool.
  - `enable_auto_expand` - Whether automatic capacity expansion is enabled.
  - `expand_target_threshold` - The target usage threshold used by automatic capacity expansion, read back from the `AutoResizePolicy` of the DiskPool.
  - `expand_trigger_free_threshold` - The free-space threshold that triggers automatic capacity expansion, read back from the `AutoResizePolicy` of the DiskPool.
  - `status` - The status of the DiskPool.
