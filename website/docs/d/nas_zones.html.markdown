---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_zones"
description: |-
    Provides a list of FileType owned by an Alibaba Cloud account.
---

# alicloud_nas_zones

Provide  a data source to retrieve the type of zone used to create NAS file system.

-> **NOTE:** Available since v1.140.0+.

## Example Usage

```terraform
data "alicloud_nas_zones" "default" {}

output "alicloud_nas_zones_id" {
  value = "${data.alicloud_nas_zones.default.zones.0.zone_id}"
}
```

## Argument Reference

The following arguments are supported:

* `file_system_type` - (Optional, String, Available in v1.152.0+) The type of the file system.  Valid values: `standard`, `extreme`, `cpfs`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `zones` - A list of availability zone information collection.

---

### `zones`

The zones supports the following attributes:

* `zone_id` - (String) String to filter results by zone id.
* `instance_types` - A list of instance type information collection

---

### `zones-instance_types`

The instance_types supports the following attributes:

* `storage_type` - (String) The storage type of the nas zones. Valid values: `Performance`, `Capacity`, `Standard`, `Advance`, `advance_100` and `advance_200`.
* `protocol_type` - (String) File transfer protocol type. Valid values: `NFS`, `SMB` and `cpfs`. The returned value is normalized to this casing regardless of the casing returned by `DescribeZones`; instance types whose protocol type is missing or not listed above (for example `NASPLUS`) are omitted from `instance_types`.
