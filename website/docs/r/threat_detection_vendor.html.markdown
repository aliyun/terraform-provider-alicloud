---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_vendor"
description: |-
  Provides a Threat Detection Vendor resource.
---

# alicloud_threat_detection_vendor

Provides a Threat Analysis (cloud-siem) Vendor resource.

For information about Threat Detection Vendor and how to use it, see [What is Vendor](https://next.api.alibabacloud.com/document/cloud-siem/2024-12-12/CreateVendor).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The cloud-siem service is served from the `cn-shanghai` and `ap-southeast-1` gateways only, and there is no central `cloud-siem.aliyuncs.com` endpoint. The provider resolves the gateway from the configured `region`, and derives the request data center from it: mainland regions use `cn-hangzhou` and overseas regions (including `cn-hongkong`) use `ap-southeast-1`.

-> **NOTE:** A valid Threat Analysis (cloud-siem) service order must exist for the account. Otherwise `CreateVendor` fails with an order error.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_threat_detection_vendor" "default" {
  vendor_name = var.name
}
```

## Argument Reference

The following arguments are supported:

* `vendor_name` - (Required, String) The name of the vendor.
* `role_for` - (Optional, ForceNew, Int) The user ID the administrator switches to when the vendor is read or written. Use the member account's Alibaba Cloud account UID from the Threat Analysis multi-account management member list; a non-zero member user ID is forwarded to the API. `0` means the administrator's own view, is not sent, and is equivalent to omitting this argument (observed service calls reject an explicit `RoleFor=0` with HTTP 400/403). Changing between a member view and the administrator view forces a new resource because the vendor is only visible in the view that created it. A vendor that is no longer reported in the configured view is removed from state on refresh, matching destroy. The API does not return this value, so it must be supplied on import as `<VendorId>:<RoleFor>` for a member-view vendor. Must be a non-negative integer; negative values are rejected during validation.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the vendor (`VendorId`).
* `vendor_type` - (String) The type of the vendor. Valid values:
  - `preset`
  - `custom`
* `create_time` - (Int) The creation time of the vendor, as a Unix timestamp in milliseconds.
* `update_time` - (Int) The last modification time of the vendor, as a Unix timestamp in milliseconds.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when creating the vendor.
* `read` - (Defaults to 5 mins) Used when reading the vendor.
* `update` - (Defaults to 10 mins) Used when updating the vendor.
* `delete` - (Defaults to 10 mins) Used when deleting the vendor.

## Import

Threat Detection Vendor can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_vendor.example <id>
```

A vendor created in a member view must be imported with its view user ID as `<id>:<role_for>`, where `<role_for>` is the member account's Alibaba Cloud account UID from the Threat Analysis multi-account management member list, e.g.

```shell
$ terraform import alicloud_threat_detection_vendor.example vd-xxxxxxxxxxxx:1234567890
```

`<id>` imports a configuration that omits `role_for`. When the configuration sets `role_for = 0`, import with `<id>:0` so the imported state matches the configuration.

```shell
$ terraform import alicloud_threat_detection_vendor.example vd-xxxxxxxxxxxx:0
```
