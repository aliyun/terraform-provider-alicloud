---
subcategory: "Service Catalog"
layout: "alicloud"
page_title: "Alicloud: alicloud_service_catalog_provisioned_product"
sidebar_current: "docs-alicloud-resource-service-catalog-provisioned-product"
description: |-
  Provides an Alicloud Service Catalog Provisioned Product resource.
---

# alicloud_service_catalog_provisioned_product

Provides a Service Catalog Provisioned Product resource.

For information about Service Catalog Provisioned Product and how to use it, see [What is Provisioned Product](https://www.alibabacloud.com/help/en/service-catalog/developer-reference/api-servicecatalog-2021-09-01-launchproduct).

-> **NOTE:** Available since v1.196.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_service_catalog_provisioned_product&exampleId=97b49d20-126a-25ac-ed2a-04905f3a8799d37cd879&activeTab=example&spm=docs.r.service_catalog_provisioned_product.0.97b49d2012&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-accServiceCatalogProvisionedProduct"
}

resource "alicloud_service_catalog_provisioned_product" "default" {
  provisioned_product_name = var.name
  stack_region_id          = "cn-hangzhou"
  product_version_id       = "pv-bp1d7dxy2pcc1g"
  product_id               = "prod-bp1u3dkc282cwd"
  portfolio_id             = "port-bp119dvn27jccw"
  tags = {
    "v1" = "tf-test"
  }
  parameters {
    parameter_key   = "role_name"
    parameter_value = var.name
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_service_catalog_provisioned_product&spm=docs.r.service_catalog_provisioned_product.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `parameters` - (Optional) Template parameters entered by the user.The maximum value of N is 200.See [`parameters`](#parameters) below.
* `portfolio_id` - (Optional, String) Product mix ID.> When there is a default Startup option, there is no need to fill in the portfolio. When there is no default Startup option, you must fill in the portfolio.
* `product_id` - (Required, String) Product ID.
* `product_version_id` - (Required, String) Product version ID.
* `provisioned_product_id` - (Optional, Computed, String) The ID of the instance.
* `provisioned_product_name` - (Required, ForceNew, String) The name of the instance.The length is 1~128 characters.
* `stack_region_id` - (Required, ForceNew, String) The ID of the region to which the resource stack of the Alibaba Cloud resource orchestration service (ROS) belongs.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

---

### `parameters`

The parameters support the following:

* `parameter_key` - (Optional, String) The name of the parameter defined in the template.
* `parameter_value` - (Optional, String) The Template parameter value entered by the user.

## Attributes Reference

The following attributes are exported:

* `id` - The `key` of the resource supplied above.
* `create_time` - (String) The creation time of the product instance
* `last_provisioning_task_id` - (String) The ID of the last instance operation task
* `last_successful_provisioning_task_id` - (String) The ID of the last successful instance operation task
* `last_task_id` - (String) The ID of the last task
* `outputs` - The output value of the template.
* `owner_principal_id` - (String) The RAM entity ID of the owner
* `owner_principal_type` - (String) The RAM entity type of the owner
* `product_name` - (String) The name of the product
* `product_version_name` - (String) The name of the product version
* `provisioned_product_arn` - (String) The ARN of the product instance
* `provisioned_product_type` - (String) Instance type.The value is RosStack, which indicates the stack of Alibaba Cloud resource orchestration service (ROS).
* `stack_id` - (String) The ID of the ROS stack
* `status` - (String) Instance status
* `status_message` - (String) The status message of the product instance

---

### `outputs`

The outputs supports the following attributes:

* `description` - (String) Description of the output value defined in the template.
* `output_key` - (String) The name of the output value defined in the template.
* `output_value` - (String) The content of the output value defined in the template.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 3 mins) Used when create the Provisioned Product.
* `delete` - (Defaults to 24 mins) Used when delete the Provisioned Product.
* `update` - (Defaults to 24 mins) Used when update the Provisioned Product.

## Import

Service Catalog Provisioned Product can be imported using the id, e.g.

```shell
$terraform import alicloud_service_catalog_provisioned_product.example <id>
```
