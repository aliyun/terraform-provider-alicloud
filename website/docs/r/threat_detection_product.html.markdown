---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_product"
description: |-
  Provides a Alicloud Threat Detection Product resource.
---

# alicloud_threat_detection_product

Provides a Threat Detection (CTDR) ingestion product resource. A product describes a cloud product whose logs are ingested into Threat Analysis and Response.

-> **NOTE:** Only products whose `product_type` is `custom` can be updated, deleted or imported. Products whose `product_type` is `preset` are managed by the service and reject update and delete requests, and they cannot be imported.

-> **NOTE:** The data management center region is derived from the provider region: mainland China regions and `cn-hongkong` use `cn-hangzhou`; overseas regions use `ap-southeast-1`. It is not a configurable argument.

-> **NOTE:** `ListProducts` does not return `vendor_name` or `lang`, so an imported product leaves `vendor_name` unset (configure it after import) and uses the default `lang` (`zh`). Imported `product_name` is recovered from `ProductName`, falling back to `ProductAlias`.

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "my_custom_product"
}

resource "alicloud_threat_detection_product" "default" {
  product_name = var.name
  vendor_name  = "my_vendor"
}
```

## Argument Reference

The following arguments are supported:

* `product_name` - (Required, String) The name of the ingestion product. It is sent as `ProductName` when the product is created and updated. It must contain a non-whitespace character and must not start or end with whitespace.
* `vendor_name` - (Required, String) The name of the vendor that owns the product. The service rejects a create whose `VendorName` or `ProductName` is empty, so both are required. It is sent as `VendorName` when the product is created or updated. It must not start or end with whitespace. This parameter is not returned by the API and must be manually configured after import.
* `lang` - (Optional, Computed, String) The language of the API response messages. Valid values: `zh` and `en`. Defaults to `zh`. It is sent as `Lang` on every request. Removing the argument keeps the previously configured value.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals the `product_id` returned by `CreateProduct`.
* `product_id` - (String) The ID of the ingestion product.
* `product_type` - (String) The type of the product. Valid values: `custom` and `preset`.
* `product_alias` - (String) The alias of the product.
* `vendor_id` - (String) The ID of the vendor that owns the product.
* `create_time` - (Int) The time the product was created, represented as a Unix timestamp in milliseconds.
* `update_time` - (Int) The time the product was last updated, represented as a Unix timestamp in milliseconds.
* `active_time` - (Int) The time the product last became active, represented as a Unix timestamp in milliseconds.
* `total_data_ingestion_count` - (Int) The total number of data ingestion configurations that use the product.
* `enabled_data_ingestion_count` - (Int) The number of enabled data ingestion configurations that use the product.
* `abnormal_data_ingestion_count` - (Int) The number of abnormal data ingestion configurations that use the product.
* `allow_add_data_ingestion` - (Bool) Whether data ingestion configurations can be added for the product.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when creating the product.
* `read` - (Defaults to 10 mins) Used when refreshing the product.
* `update` - (Defaults to 10 mins) Used when updating the product.
* `delete` - (Defaults to 10 mins) Used when deleting the product.

## Import

Threat Detection Product can be imported using the product ID, e.g.

```shell
$ terraform import alicloud_threat_detection_product.example <product_id>
```
