---
subcategory: "Elastic Block Storage (EBS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ebs_list_replica_edge_supported"
description: |-
  Provides the destination regions and zones that support EBS asynchronous replication for a zone.
---

# alicloud_ebs_list_replica_edge_supported

Provides the destination regions and zones that support EBS asynchronous replication for a zone.

The `ListReplicaEdgeSupported` API does not enable pagination parameters (`NextToken` and `MaxResults`), so this data source returns the complete response from a single request.

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
data "alicloud_regions" "current" {
  current = true
}

data "alicloud_zones" "default" {
}

data "alicloud_ebs_list_replica_edge_supported" "default" {
  region_id = data.alicloud_regions.current.regions.0.id
  zone_id   = data.alicloud_zones.default.zones.0.id
}

output "supported_regions" {
  value = data.alicloud_ebs_list_replica_edge_supported.default.supported_regions
}
```

## Argument Reference

The following arguments are supported:

* `region_id` - (Required, String) The ID of the region. It must match the region configured on the provider; the request is signed and routed for the provider region, so a different `region_id` is rejected.
* `zone_id` - (Required, String) The ID of the zone in the region. It is sent to the `ListReplicaEdgeSupported` API as the `Azone` parameter.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from `region_id` and `zone_id`.
* `supported_regions` - (List) A list of destination regions and their zones that support EBS asynchronous replication for the specified zone. See [`supported_regions`](#supported_regions) below.

---

### `supported_regions`

The supported_regions supports the following attributes:

* `region_id` - (String) The ID of the destination region.
* `zones` - (List) A list of zones in the destination region. See [`zones`](#supported_regions-zones) below.

---

### `supported_regions-zones`

The zones supports the following attributes:

* `support_rtc` - (Bool) Whether the zone supports the replication time control (RTC) feature.
* `zone_id` - (String) The ID of the zone.

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `5m`. The configured budget covers the entire read operation, including retries and the single `ListReplicaEdgeSupported` request.
