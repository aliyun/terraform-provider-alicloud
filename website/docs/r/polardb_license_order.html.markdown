---
subcategory: "PolarDB"
layout: "alicloud"
page_title: "Alicloud: alicloud_polardb_license_order"
description: |-
  Provides a PolarDB license order resource.
---

# alicloud_polardb_license_order

Provides a PolarDB license order resource. The order is created by [CreateOrGetVirtualLicenseOrder](https://next.api.aliyun.com/api/polardb/2017-08-01/CreateOrGetVirtualLicenseOrder) and is free of charge.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The create is idempotent per account and engine: applying the same `engine` again reuses the existing order, and `terraform destroy` removes the order from the Terraform state only. The service has no delete operation, so the order stays in the account and is reused by the next create.

## Example Usage

Basic Usage

```terraform
resource "alicloud_polardb_license_order" "default" {
  engine = "PG"
}
```

## Argument Reference

The following arguments are supported:

* `engine` - (Required, ForceNew, String) The database engine of the license order. Valid values: `PG`, `Oracle`, `MySQL`. Changing this creates a new license order.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (String) The ID of the license order. Its value is the Aliyun order ID.
* `virtual_order_id` - (String) The virtual order ID. The `DescribeLicenseOrderDetails` response currently omits this member, so it is read from the matching `DescribeLicenseOrders` element and stays null when the order is absent from the list.
* `package_type` - (String) The type of the license package. Valid values: `single_node_subscribe`, `single_node_long_term`, `primary_backup_subscribe`, `primary_backup_long_term`, `pre_generation_long_term`.
* `package_validity` - (String) The validity period of the license package, usually `1 year` or `30 years`.
* `purchase_channel` - (String) The channel through which the order was purchased. Valid values: `aliyun_market`, `aliyun_public`.
* `activated_code_count` - (Int) The number of activation codes generated under the order.
* `activation_code_quota` - (Int) The quota of activation codes that can be applied for under the order.
* `allow_empty_system_identifier` - (Bool) Whether the order allows generating activation codes without a System Identifier.
* `is_virtual_order` - (Bool) Whether the order is a virtual order. Virtual orders allow activation codes to be pre-generated.
* `is_virtual_order_frozen` - (Bool) Whether the virtual order is frozen. A frozen virtual order cannot generate more activation codes.
* `gmt_created` - (String) The time when the order was created.
* `gmt_modified` - (String) The time when the order was last modified.

## Import

PolarDB license order can be imported using the id, e.g.

```shell
$ terraform import alicloud_polardb_license_order.example <AliyunOrderId>
```
