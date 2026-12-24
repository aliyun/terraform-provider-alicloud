---
subcategory: "PrivateZone"
layout: "alicloud"
page_title: "Alicloud: alicloud_pvtz_custom_line"
description: |-
  Provides a Alicloud Private Zone Custom Line resource.
---

# alicloud_pvtz_custom_line

Provides a Private Zone Custom Line resource. A custom line lets records in a private zone answer by the source address of the client.

For information about Private Zone Custom Line and how to use it, see [What is Custom Line](https://www.alibabacloud.com/help/en/dns/api-pvtz-2018-01-01-addcustomline).

-> **NOTE:** Available since v2.8.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_pvtz_custom_line" "default" {
  custom_line_name = "tf-example"
  ipv4s = [
    "192.0.2.10",
    "198.51.100.0-198.51.100.255",
  ]
}
```

## Argument Reference

The following arguments are supported:

* `custom_line_name` - (Required, String) The name of the custom line.
* `ipv4s` - (Required, List) The IPv4 addresses of the custom line. Each element is a single address, such as `192.0.2.10`, or a range in the format `StartIP-EndIP`, such as `198.51.100.0-198.51.100.255`. A range with the same start and end address is the same as a single address, so `192.0.2.10-192.0.2.10` and `192.0.2.10` do not cause a difference.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Custom Line. It is the line ID.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 mins) Used when creating the Custom Line.
* `update` - (Defaults to 1 mins) Used when updating the Custom Line.
* `delete` - (Defaults to 1 mins) Used when deleting the Custom Line.

## Import

Private Zone Custom Line can be imported using the id, e.g.

```shell
$ terraform import alicloud_pvtz_custom_line.example <id>
```
