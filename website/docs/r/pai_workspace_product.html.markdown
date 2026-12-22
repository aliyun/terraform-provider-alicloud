---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_product"
description: |-
  Provides a Alicloud PAI Workspace Product resource.
---

# alicloud_pai_workspace_product

Provides a PAI Workspace Product resource. The resource places a pay-as-you-go product order with `CreateProductOrders` and manages the purchased product by its product code. It does not manage individual order transactions; the API's `OrderId` is not the resource ID.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The product order API has no cancel or delete operation. Destroying this resource only removes it from the Terraform state; the ordered product remains active on the account and cannot be cancelled through Terraform. Changing the content of any order argument replaces the resource and places a new order, so the previous order remains on the account as well. Removing an explicitly configured order argument also plans a replacement, even when the value the provider sends instead is the same effective default. Changing only `timeouts` updates local operation settings and does not place a new order. Reordering `instance_properties` without changing its elements likewise updates only local state and does not call the order API.

-> **NOTE:** `charge_type`, `order_type`, `pricing_cycle`, `duration`, `auto_pay`, `auto_renew` and `instance_properties` are create-only order arguments that `ListProducts` does not return, so an imported resource does not restore them. A configuration that omits them plans no change on an imported resource; declaring any of them after import plans a replacement.

-> **NOTE:** If the catalog read fails after an order with a known purchase identity is placed, Create returns a warning and retains that identity in state without tainting it. Resolve the read failure and refresh the existing address rather than importing it again or placing another order. Catalog attributes, including `product_id`, remain null until that read succeeds. If a successful `CreateProductOrders` response lacks a usable `ProductIds[0]`, the provider uses the configured product code as the purchase identity and requires `ListProducts` to confirm `IsPurchased=true`. If purchase confirmation is false, missing or unavailable, Create returns an error and retains the recovered identity and catalog state. Terraform Core marks that resource as tainted, so the next plan is DestroyBeforeCreate and its Create would place another order. Check the existing order in the PAI console and run `terraform untaint alicloud_pai_workspace_product.<resource>` before refreshing the address; do not apply the tainted replacement. A successful `ListProducts` response without the configured product code and purchase identity does not prove that an irreversible order is absent: Read returns an error and retains state. Check the PAI console and restore catalog visibility before applying; do not place another order. If the outcome of `CreateProductOrders` itself is unknown, check the PAI console before retrying and import the purchased product by its product code instead of placing another order.

-> **NOTE:** All configured order arguments must be known before Create places an order. When changing an existing resource, every order argument, including `product_code`, the scalar order options and `instance_properties`, must be known during planning. If a value is unknown, apply the referenced values first or rerun `terraform plan` after it becomes known. The provider rejects the operation rather than sending a different value, guessing between a local reorder and replacement, or replacing an irreversible order from an unresolved value.

## Example Usage

An executable example is intentionally omitted because applying this resource places a real product order that cannot be cancelled. The documented product code and scalar order values are validated during planning, so unsupported values are rejected before `CreateProductOrders` is called. Configure `product_code` with one of the pay-as-you-go product codes accepted by the service, and add `instance_properties` when the selected product requires extra order parameters. The arguments `charge_type`, `order_type`, `auto_pay` and `auto_renew` are sent with `POSTPAY`, `BUY`, `false` and `false` when they are omitted, while `pricing_cycle` and `duration` are sent only when they are configured. All of these arguments are create-only: because the service does not provide an update API, the provider plans a replacement for any content change. A pure `instance_properties` reorder instead preserves the configured order in local state without an API call.

For example, order the PAI pay-as-you-go product by setting `product_code` to `PAI_share`; the remaining arguments can be omitted because `PAI_share` needs no instance properties and only supports the `POSTPAY` and `BUY` values.

## Argument Reference

The following arguments are supported:

* `auto_pay` - (Optional, ForceNew, Bool) Whether to automatically pay for the product when the order is placed. When omitted, `false` is sent.
* `auto_renew` - (Optional, ForceNew, Bool) Whether the product is renewed automatically. When omitted, `false` is sent.
* `charge_type` - (Optional, ForceNew, String) The billing type of the order. Valid values: `POSTPAY`. Defaults to `POSTPAY` when omitted.
* `duration` - (Optional, ForceNew, Int) The purchase duration, used together with `pricing_cycle`. The service currently supports only `1`. When omitted, it is not sent.
* `instance_properties` - (ForceNew, List) The optional instance properties required by some products. `DataWorks_share` needs the `region` property; `OSS_share` needs the `commodity_type` and `ord_time` properties; `MaxCompute_share` needs the `region` and `ord_time` properties; `PAI_share` needs none. Values must be known during planning when changing an existing resource. See [`instance_properties`](#instance_properties) below.
* `order_type` - (Optional, ForceNew, String) The order type. Valid values: `BUY`. Defaults to `BUY` when omitted.
* `pricing_cycle` - (Optional, ForceNew, String) The pricing cycle. `DataWorks_share` supports only `Month`; `OSS_share` and `MaxCompute_share` support only `Hour`; `PAI_share` does not require it. When omitted, it is not sent.
* `product_code` - (Required, ForceNew, String) The code of the product to order. Valid values: `PAI_share` (PAI pay-as-you-go), `DataWorks_share` (DataWorks pay-as-you-go), `MaxCompute_share` (MaxCompute pay-as-you-go) and `OSS_share` (OSS pay-as-you-go).

---

### `instance_properties`

The following arguments are supported:

* `code` - (Optional, String) The code of the instance property, such as `region`.
* `name` - (Optional, String) The display name of the instance property.
* `value` - (Optional, String) The value of the instance property, such as `cn-hangzhou` for the `region` property.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The purchase identifier returned by `CreateProductOrders`; for the supported pay-as-you-go products this is the product code.
* `has_permission_to_purchase` - (Bool) Whether the current account has permission to purchase the product.
* `is_purchased` - (Bool) Whether the product is already purchased.
* `product_id` - (String) The product ID returned by `ListProducts`; it can differ from the resource ID.
* `purchase_url` - (String) The purchase URL of the product.
* `region_id` - (String) The ID of the region where the order is placed.

## Timeouts

The `timeouts` block allows you to specify operation timeouts in Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 5 mins) Used for order creation and the subsequent catalog read.
* `read` - (Defaults to 2 mins) Used when refreshing or importing the product.

## Import

PAI Workspace Product can be imported using the product code, e.g.

```shell
$ terraform import alicloud_pai_workspace_product.example <product_code>
```
