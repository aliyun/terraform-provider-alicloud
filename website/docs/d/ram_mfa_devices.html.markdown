---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_mfa_devices"
description: |-
  Provides a list of Alibaba Cloud RAM virtual MFA devices.
---

# alicloud_ram_mfa_devices

Provides a list of RAM virtual MFA devices available to the caller in the current Alibaba Cloud account.

For information about RAM Virtual MFA Device and how to use it, see [ListVirtualMFADevices](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ram-2015-05-01-listvirtualmfadevices).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The list API does not return the device name. `virtual_mfa_device_name` is derived from the serial number (`acs:ram::<account_id>:mfa/<device_name>`), and `name_regex` matches that derived name.

## Example Usage

```terraform
data "alicloud_ram_mfa_devices" "default" {
  name_regex = "terraform-example"
}

output "first_mfa_serial_number" {
  value = try(data.alicloud_ram_mfa_devices.default.mfa_devices[0].serial_number, null)
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string to filter results by the MFA device name. The name is derived from the serial number. The filter is applied on the provider side after the list is read.
* `ids` - (Optional, Computed, List) A list of MFA device serial numbers to filter results. When configured, the list is used as the serial number filter even when it is empty: an explicitly empty list matches no devices and keeps `ids` empty in state. Configured values, order, and unmatched entries are preserved in state. When omitted, every matching MFA device is returned and this attribute lists the matched serial numbers.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, a hash of the matched device serial numbers.
* `ids` - (List) When configured, the configured values, order, and unmatched entries are preserved in state. When omitted, this list contains the matched MFA device serial numbers sorted by serial number.
* `mfa_devices` - (List) A list of MFA devices that match the configured filters, sorted by serial number. See [`mfa_devices`](#mfa_devices) below.

---

### `mfa_devices`

The `mfa_devices` object supports the following attributes:

* `serial_number` - (String) The serial number of the MFA device.
* `virtual_mfa_device_name` - (String) The name of the MFA device, derived from the serial number.
* `activate_date` - (String) The activation time of the MFA device, in RFC 3339 format. It is empty while the device is not bound to a RAM user and activated.

## Timeouts

The `timeouts` block supports `read`. Its value uses Go duration format, such as `30s`, `1m` or `2h45m`, and defaults to `2m`. The configured budget covers the entire read operation, including retries and the `ListVirtualMFADevices` request.
