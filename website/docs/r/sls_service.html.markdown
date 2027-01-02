---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_service"
description: |-
  Provides an Alicloud Log Service (SLS) Service resource.
---

# alicloud_sls_service

Provides a Log Service (SLS) Service resource.

Log Service (SLS) is enabled once per Alibaba Cloud account. Creating this resource activates Log Service for the current account, and `enabled` and `status` report the live service status returned by the service status API.

-> **NOTE:** Available since v1.295.0.

-> **NOTE:** Log Service cannot be disabled through the published API. Destroying this resource only removes it from the Terraform state; Log Service remains enabled for the account.

-> **NOTE:** The resource treats `enabled = false` from the service status API as an absence of the activation and removes itself from the Terraform state on refresh.

-> **NOTE:** The service activation and status APIs are served only in the China (Shanghai) region (`cn-shanghai`) and the Singapore region (`ap-southeast-1`). Configure the provider for one of these regions.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-shanghai"
}

resource "alicloud_sls_service" "default" {
}
```

### Deleting `alicloud_sls_service` or removing it from your configuration

Terraform cannot disable Log Service. Terraform will remove this resource from the state file, however the service remains enabled for the account.

## Argument Reference

The following arguments are supported:

* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals the ID of the Alibaba Cloud account for which Log Service is enabled.
* `enabled` - (Bool) Whether Log Service is enabled for the current Alibaba Cloud account.
* `status` - (String) The current status of Log Service for the account. Valid values: `Opened` (the service is enabled), `NotExist` (the service has not been activated), `Opening` (activation is in progress), `Closed` (the service is disabled because the account is in arrears).

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when activating Log Service.

## Import

Log Service activation can be imported using the account ID, e.g.

```shell
$ terraform import alicloud_sls_service.example 1234567890
```
