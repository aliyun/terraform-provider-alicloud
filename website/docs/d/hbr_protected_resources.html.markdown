---
subcategory: "Hybrid Backup Recovery (HBR)"
layout: "alicloud"
page_title: "Alicloud: alicloud_hbr_protected_resources"
description: |-
  Provides a list of Hybrid Backup Recovery (HBR) protected resources to the user.
---

# alicloud_hbr_protected_resources

This data source provides the HBR protected resources of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.7.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_hbr_protected_resources" "default" {
  source_type = "CPFS"
}
```

Filter by Snapshot Presence

```terraform
data "alicloud_hbr_protected_resources" "filtered" {
  source_type  = "CPFS"
  has_snapshot = true
}
```

To filter by a specific file system, set `resource_id` to the CPFS file system ID.

## Argument Reference

The following arguments are supported:

* `source_type` - (Optional, String) The backup source type used to filter the protected resources. Valid values: `ECS_FILE`, `COMMON_FILE_SYSTEM`, `COMMON_NAS`, `File`, `NAS`, `OSS`, `OTS`, `UDM_ECS`, `CPFS`.
* `resource_id` - (Optional, String) The ID of the protected resource. When `source_type` is `CPFS`, the value is a CPFS file system ID.
* `has_snapshot` - (Optional, Bool) Filters protected resources by snapshot presence. Set to `true` to return only resources with snapshots, `false` to return only resources without snapshots, or omit it to apply no snapshot-presence filter.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the data source, derived from the filters.
* `total_count` - (Int) The total number of protected resources that match the configured filters, including the provider-side filtering.
* `resources` - (List) A list of protected resources that match the configured filters. See [resources](#resources) below.

---

### `resources`

The resources supports the following attributes:

* `protected_resource_id` - (String) The ID of the protected resource, for example `pr-*`.
* `source_type` - (String) The backup source type.
* `resource_id` - (String) The ID of the underlying protected source resource. When `source_type` is `CPFS`, the value is a CPFS file system ID.
* `resource_owner_id` - (Int) The ID of the Alibaba Cloud account to which the protected resource belongs.
* `created_by_product` - (String) The product capability that created the protected resource, for example `HBR` or `BASIC`.
* `snapshot_count` - (Int) The number of backup snapshots.
* `protected_data_size` - (Int) The size of the protected data, in bytes.
* `resource_region_id` - (String) The region ID of the protected resource.
* `backup_plan_count` - (Int) The number of backup plans.

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `5m`. The configured budget covers the entire read operation, including retries and every `ListProtectedResources` page. Each page uses only the remaining budget rather than restarting it.
