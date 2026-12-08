---
subcategory: "Cloud Control"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_control_prices"
sidebar_current: "docs-alicloud-datasource-cloud-control-prices"
description: |-
  Provides a list of Cloud Control Price owned by an Alibaba Cloud account.
---

# alicloud_cloud_control_prices

This data source provides Cloud Control Price available to the user.[What is Price](https://next.api.aliyun.com/document/cloudcontrol/2022-08-30/GetPrice)

-> **NOTE:** Available since v1.241.0.

-> **NOTE:** `desire_attributes` only accepts a flat map of string values. When the pricing attributes contain nested objects or arrays, such as the `SystemDisk` of an ECS instance, use `desire_attributes_json` instead. The two attributes conflict with each other and cannot be configured together.

## Example Usage

### Flat attributes

Use `desire_attributes` when all pricing attributes are flat key-value pairs, such as the price of an SLB LoadBalancer:

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_cloud_control_prices" "default" {
  desire_attributes = {
    AddressType = "internet"
    PaymentType = "PayAsYouGo"
  }
  product       = "SLB"
  resource_code = "LoadBalancer"
}

output "alicloud_cloud_control_price_example_id" {
  value = data.alicloud_cloud_control_prices.default.prices.0.discount_price
}
```

### Nested attributes

Use `desire_attributes_json` when the pricing attributes contain nested objects or arrays, such as the `SystemDisk` of an ECS instance:

```terraform
data "alicloud_cloud_control_prices" "default" {
  desire_attributes_json = jsonencode({
    InstanceType = "ecs.g7.large"
    SystemDisk = {
      Category = "cloud_essd"
    }
  })
  product       = "ECS"
  resource_code = "Instance"
}
```

## Argument Reference

The following arguments are supported:

* `desire_attributes` - (Optional, Map) This property represent the detailed configuration of the Resource which you are going to get price.  Give same content as DesireAttributes of the `Resource` Resource when start Create operation. `PaymentType` is necessary when in DesireAttributes.  Here is a probably example when you get the price of SLB LoadBalancer:

  ```json
  {"LoadBalancerName": "cc-test","Bandwidth": 6,"PaymentType": "PayAsYouGo","AddressType": "internet","LoadBalancerSpec": "slb.s3.small","InternetChargeType": "paybybandwidth"}
  ```

  Only flat string values are supported. It conflicts with `desire_attributes_json`.
* `desire_attributes_json` - (Optional, String, Available since v1.295.0) The desired attributes in JSON format, which supports nested objects and arrays, such as the `SystemDisk` of an ECS instance. It has the same purpose as `desire_attributes` and conflicts with it. Here is a probably example when you get the price of an ECS instance:

  ```json
  {"InstanceType": "ecs.g7.large", "SystemDisk": {"Category": "cloud_essd"}}
  ```

* `product` - (Required, String) The product Code represents the product to be operated. Currently supported products and resources can be queried at the following link: [supported-services-and-resource-types](https://help.aliyun.com/zh/cloud-control-api/product-overview/supported-services-and-resource-types).
* `resource_code` - (Required, String) Resource Code, if there is a parent resource, split with `::`, such as VPC::VSwitch. The supported resource Code can be obtained from the following link: [supported-services-and-resource-types](https://help.aliyun.com/zh/cloud-control-api/product-overview/supported-services-and-resource-types).
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `prices` - A list of Price Entries. Each element contains the following attributes:

---

### `prices`

The prices supports the following attributes:

* `currency` - (String) Currency. Value range: CNY: RMB. USD: USD. JPY: Japanese yen.
* `discount_price` - (Float) Discount
* `module_details` - Pricing Module Price Details
* `original_price` - (Float) Original Price
* `promotion_details` - Offer Details
* `trade_price` - (Float) Preferential price

---

### `prices-module_details`

The module_details supports the following attributes:

* `cost_after_discount` - (Float) Preferential price.
* `invoice_discount` - (Float) Discount.
* `module_code` - (String) Valuation Module Identification.
* `module_name` - (String) Pricing Module Name.
* `original_cost` - (Float) Original Price.
* `price_type` - (String) Price Type.

---

### `prices-promotion_details`

The promotion_details supports the following attributes:

* `promotion_desc` - (String) Offer Description.
* `promotion_id` - (Int) Offer logo.
* `promotion_name` - (String) Offer Name.
