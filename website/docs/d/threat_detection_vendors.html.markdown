---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_vendors"
description: |-
  Provides a list of Threat Detection Vendor owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_vendors

This data source provides the Threat Analysis (cloud-siem) Vendors available to the current Alibaba Cloud account.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The cloud-siem service is served from the `cn-shanghai` and `ap-southeast-1` gateways only. The provider resolves the gateway from the configured `region`, and derives the request data center from it: mainland regions use `cn-hangzhou` and overseas regions (including `cn-hongkong`) use `ap-southeast-1`.

## Example Usage

```terraform
variable "name" {
  default = "example_value"
}

resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = var.name
}

data "alicloud_threat_detection_vendors" "default" {
  ids = [alicloud_threat_detection_vendor.default.id]
}

output "alicloud_threat_detection_vendor_example_id" {
  value = data.alicloud_threat_detection_vendors.default.vendors.0.vendor_id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of vendor IDs to filter results. An explicitly empty list applies no ID restriction. When omitted, every matching vendor is returned and this attribute lists the matched vendor IDs; a configured list is preserved as-is in state.
* `name_regex` - (Optional, String) A regex string to filter results by vendor name. The filter is applied on the provider side after all pages are read.
* `vendor_type` - (Optional, String) The vendor type to filter results. Valid values:
  - `preset`
  - `custom`
* `role_for` - (Optional, Int) The user ID the administrator switches to when the vendor list is read. Use the member account's Alibaba Cloud account UID from the Threat Analysis multi-account management member list; a non-zero member user ID is forwarded to the API. `0` means the administrator's own view, is not sent, and is equivalent to omitting this argument (observed service calls reject an explicit `RoleFor=0` with HTTP 400/403). Must be a non-negative integer; negative values are rejected during validation.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the matched vendor IDs.
* `ids` - (List) A list of vendor IDs. When `ids` is omitted, it contains the matched vendor IDs.
* `names` - (List) A list of the matched vendor names.
* `vendors` - (List) A list of vendors that match the configured filters. See [`vendors`](#vendors) below.

---

### `vendors`

The following attributes are available for each element of `vendors`:

* `vendor_id` - (String) The ID of the vendor.
* `vendor_name` - (String) The name of the vendor.
* `vendor_type` - (String) The type of the vendor. Valid values:
  - `preset`
  - `custom`
* `create_time` - (Int) The creation time of the vendor, as a Unix timestamp in milliseconds.
* `update_time` - (Int) The last modification time of the vendor, as a Unix timestamp in milliseconds.
