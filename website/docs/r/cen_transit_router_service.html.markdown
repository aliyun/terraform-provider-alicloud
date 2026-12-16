---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_service"
description: |-
  Provides a Alicloud CEN Transit Router Service resource.
---

# alicloud_cen_transit_router_service

Provides a CEN Transit Router Service resource.

The CEN transit router service is opened once per account. Creating this resource opens the service for the current account, and `enabled` reports whether it is opened.

For information about CEN Transit Router Service and how to use it, see [What is Transit Router Service](https://www.alibabacloud.com/help/en/cloud-enterprise-network/developer-reference/api-cbn-2017-09-12-opentransitrouterservice).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The CEN transit router service cannot be closed once it has been opened. Destroying this resource only removes it from the Terraform state; the service remains opened for the account.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_cen_transit_router_service" "default" {
}
```

### Deleting `alicloud_cen_transit_router_service` or removing it from your configuration

Terraform cannot close the CEN transit router service. Terraform will remove this resource from the state file, however the service may remain.

## Argument Reference

The following arguments are supported:

* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals the ID of the account that opened the CEN transit router service.
* `enabled` - (Bool) Whether the CEN transit router service has been opened for the account.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when open the Service.

## Import

CEN Transit Router Service can be imported using the account ID, e.g.

```shell
$ terraform import alicloud_cen_transit_router_service.example 1234567890
```
