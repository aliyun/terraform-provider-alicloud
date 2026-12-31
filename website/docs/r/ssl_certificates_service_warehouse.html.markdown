---
subcategory: "Certificate Management Service (Original SSL Certificate)"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_certificates_service_warehouse"
description: |-
  Provides an Alicloud SSL Certificates Service Certificate Warehouse resource.
---

# alicloud_ssl_certificates_service_warehouse

Provides an SSL Certificates Service certificate warehouse. A warehouse groups certificates of one type so they can be managed together; it is created, listed and deleted through CreateWarehouse, ListWarehouse and DeleteWarehouse.

For information about SSL Certificates Service Certificate Warehouse and how to use it, see [What is a certificate warehouse](https://www.alibabacloud.com/help/en/ssl-certificate/developer-reference/api-cas-2020-04-07-createwarehouse).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The certificate warehouse has no update API. Changing `name`, `type` or `biz` destroys the existing warehouse and creates a new one, except that an empty `biz` (`""`) is treated as unset: switching `biz` between `""` and an omitted value only updates the state in place, while changing a non-empty value replaces the warehouse.

-> **NOTE:** ListWarehouse returns the type as `WarehouseType`. The provider refreshes `type` when the returned value is one of the values accepted by CreateWarehouse, which also recovers `type` on import. If ListWarehouse reports a value outside that set, the configured `type` is kept with a warning and an import fails because the reported type cannot be mapped. `biz` is accepted only when the warehouse is created and is never returned, so it keeps its configured value and cannot be recovered on import.

-> **NOTE:** `CreateWarehouse` has no idempotency token. If the Create request ends with an unknown outcome or returns no usable `WarehouseInstanceId`, the provider cannot prove that the request created a warehouse and does not adopt an existing warehouse by name. The error lists any matching warehouse IDs so you can import the intended one with `terraform import`.

-> **NOTE:** Some warehouse types are delete-protected. `DeleteWarehouse` returns `InvalidStatus.DeleteProtection` until the warehouse is reset; according to the certificate application warehouse guide, only a reset warehouse can be deleted and resetting is a console operation with no public API. The provider does not retry this error: reset the warehouse in the console and run `terraform destroy` again. This has been observed for the `ssl` and `personal` types.

## Example Usage

Basic Usage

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

resource "alicloud_ssl_certificates_service_warehouse" "default" {
  name = var.name
  type = "uploadedCertificate"
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, ForceNew, String) The name of the certificate warehouse.
* `type` - (Required, ForceNew, String) The type of certificates the warehouse holds. Valid values: `uploadedAuthorityCertificate` (an uploaded CA certificate), `pcaCertificate` (a certificate issued by a PCA), `uploadedCertificate` (an uploaded SSL certificate), `personal` (an SSL personal test certificate), `ssl` (an SSL certificate) and `pcaAuthorityCertificate` (the CA certificate of a PCA instance).
* `biz` - (Optional, ForceNew, String) The intended use of the certificate warehouse, for example `contract`. It is only accepted when the warehouse is created and is not returned by ListWarehouse. An empty string is treated as unset (equivalent to omitting `biz`): switching between `""` and omitted only updates the state in place without replacing the warehouse, while changing a non-empty value replaces the warehouse.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the certificate warehouse, which is its `warehouse_instance_id`.
* `warehouse_instance_id` - (Computed, String) The instance ID of the certificate warehouse, returned by CreateWarehouse.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `10m` or `1h`:

* `create` - (Defaults to `5m`.) Used when create the Warehouse.
* `read` - (Defaults to `2m`.) Used when read the Warehouse.
* `delete` - (Defaults to `5m`.) Used when delete the Warehouse.

## Import

SSL Certificates Service Certificate Warehouse can be imported using the id (the warehouse instance ID), e.g.

```shell
$ terraform import alicloud_ssl_certificates_service_warehouse.example <warehouse_instance_id>
```

After the import, `type` is recovered when ListWarehouse reports one of the values accepted by CreateWarehouse; if it reports a different value, the import fails because the reported type cannot be mapped. `biz` is never returned: omit it after an import; setting `biz = ""` is treated as unset and only updates the state in place, while setting a non-empty value plans a replacement.
