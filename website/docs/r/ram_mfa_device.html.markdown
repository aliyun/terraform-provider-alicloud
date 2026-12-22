---
subcategory: "RAM"
layout: "alicloud"
page_title: "Alicloud: alicloud_ram_mfa_device"
description: |-
  Provides an Alibaba Cloud RAM virtual MFA device resource.
---

# alicloud_ram_mfa_device

Provides a RAM virtual MFA device resource. The device is created as an unbound virtual MFA device: it is not bound to any RAM user and has no activation time until it is bound outside this resource.

For information about RAM Virtual MFA Device and how to use it, see [CreateVirtualMFADevice](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ram-2015-05-01-createvirtualmfadevice).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** Binding the device to a RAM user and activating it (`BindMFADevice`) is outside this resource's lifecycle. `activate_date` stays empty while the device is unbound.

-> **NOTE:** `CreateVirtualMFADevice` also returns the TOTP seed and provisioning QR code. This resource treats them as secret material: they are neither exposed as attributes nor stored in state, and the resource manages only the unbound device identity.

## Example Usage

```terraform
resource "alicloud_ram_mfa_device" "default" {
  virtual_mfa_device_name = "terraform-example"
}
```

## Argument Reference

The following arguments are supported:

* `virtual_mfa_device_name` - (Required, ForceNew, String) The name of the virtual MFA device. The name must be 1 to 64 characters in length and can contain letters, digits, periods (.) and hyphens (-). The name is set at creation and cannot be changed; changing it forces replacement.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, which is the serial number of the virtual MFA device, for example `acs:ram::<account_id>:mfa/<device_name>`. When `CreateVirtualMFADevice` accepts the request but the device is not yet visible in the list (the list is eventually consistent after a write, and the create response may also omit the serial number), the state temporarily records `mfa-device-name:<device_name>` until the device becomes visible in the list, when it is replaced by the serial number. The pending identity remains in state while the device is not visible; Read resolves it by name instead of treating a single list miss as a deleted device, and Delete waits for visibility and otherwise attempts deletion with the serial number derived from the account ID and device name, keeping the pending identity only when neither visibility nor derivation is available. Only an exact `EntityNotExist.VirtualMFADevice` response is treated as the device already being deleted; any other delete error surfaces and keeps the state.
* `activate_date` - (String) The activation time of the MFA device, in RFC 3339 format. It is empty while the device is not bound to a RAM user and activated.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the virtual MFA device.
* `read` - (Defaults to 2 mins) Used when reading the virtual MFA device.
* `delete` - (Defaults to 5 mins) Used when deleting the virtual MFA device.

## Import

RAM Virtual MFA Device can be imported using the serial number, e.g.

```shell
$ terraform import alicloud_ram_mfa_device.example acs:ram::1234567890123456:mfa/terraform-example
```

The import ID must be the device serial number. The internal pending identity `mfa-device-name:<device_name>` recorded in state while a newly created device is not yet visible in the list cannot be imported.
