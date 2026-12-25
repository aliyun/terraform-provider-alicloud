---
subcategory: "PrivateZone"
layout: "alicloud"
page_title: "Alicloud: alicloud_pvtz_custom_line"
description: |-
  Provides an Alicloud Private Zone Custom Line resource.
---

# alicloud_pvtz_custom_line

Provides a Private Zone Custom Line resource. A custom line groups IPv4 address segments so that Private Zone records can return different answers to queries from different source addresses.

For information about Private Zone Custom Line and how to use it, see [AddCustomLine](https://next.api.aliyun.com/api/pvtz/2018-01-01/AddCustomLine).

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_pvtz_custom_line" "default" {
  custom_line_name = var.name
  ipv4s            = ["192.0.2.0-192.0.2.255", "198.51.100.0-198.51.100.255"]
}
```

## Argument Reference

The following arguments are supported:

* `custom_line_name` - (Required, String) The name of the custom line. Changing this argument updates the custom line in place.
* `ipv4s` - (Required, List) The IPv4 address segments of the custom line. Each entry is an IPv4 address or an IPv4 range in `StartIP-EndIP` form, for example `198.51.100.10` or `192.0.2.0-192.0.2.255`. The list contains at least `1` and at most `100` entries. Address segments must not overlap across any custom line in the same account; the service rejects overlapping segments. Changing this argument updates the custom line in place.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The resource ID in terraform of the custom line. It is the `line_id`.
* `line_id` - (String) The ID of the custom line. Use this value as the resolution line when configuring a record on this custom line.
* `create_time` - (String) The time when the custom line was created. It uses UTC, formatted as `yyyy-MM-ddTHH:mmZ`.
* `update_time` - (String) The time when the custom line was last updated. It uses UTC, formatted as `yyyy-MM-ddTHH:mmZ`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Values use Go duration strings such as `30s`, `5m`, or `1h`.

* `create` - (Defaults to 5 minutes) Used when creating the custom line.
* `update` - (Defaults to 5 minutes) Used when updating the custom line.
* `delete` - (Defaults to 5 minutes) Used when deleting the custom line and waiting for it to disappear.

## Import

Private Zone Custom Line can be imported using the id, e.g.

```shell
$ terraform import alicloud_pvtz_custom_line.example <line_id>
```
