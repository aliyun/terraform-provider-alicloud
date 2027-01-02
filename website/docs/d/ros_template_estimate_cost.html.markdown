---
subcategory: "ROS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ros_template_estimate_cost"
description: |-
  Estimates the cost of the resources declared in a ROS template.
---

# alicloud_ros_template_estimate_cost

This data source estimates the cost of the resources declared in a ROS template by calling the ROS `GetTemplateEstimateCost` API. The template can be specified by body, URL, ID or template scratch ID; when a stack ID is provided, the inquiry estimates the cost of the stack reconfiguration instead. This data source is read-only: it never creates, updates or destroys resources.

-> **NOTE:** Available since v1.295.0.

-> **NOTE:** Template scratches of the `ResourceImport` type are not supported by the inquiry API; use an `ArchitectureReplication` scratch instead. The inquiry of a template scratch takes more than ten seconds server-side.

-> **NOTE:** Free resources do not appear in the inquiry results, and a stack reconfiguration that does not change the price returns an empty `resources` list.

## Example Usage

Estimate a template body:

```terraform
data "alicloud_ros_template_estimate_cost" "default" {
  template_body = jsonencode({
    ROSTemplateFormatVersion = "2015-09-01"
    Resources = {
      Eip = {
        Type       = "ALIYUN::VPC::EIP"
        Properties = { Bandwidth = 5 }
      }
    }
  })
}

output "eip_trade_amount" {
  value = data.alicloud_ros_template_estimate_cost.default.resources.0.result.order.trade_amount
}
```

Estimate a Terraform template wrapped in the `Aliyun::Terraform-v1.2` transform:

```terraform
data "alicloud_ros_template_estimate_cost" "tf" {
  template_body = jsonencode({
    ROSTemplateFormatVersion = "2015-09-01"
    Transform                = "Aliyun::Terraform-v1.2"
    Workspace = {
      "main.tf" = "provider \"alicloud\" { region = \"cn-hangzhou\" }\nresource \"alicloud_eip\" \"default\" { bandwidth = 5 }\n"
    }
  })
}
```

Estimate the reconfiguration of an existing stack:

```terraform
resource "alicloud_ros_stack" "default" {
  stack_name = "tf-example-estimate"
  // The stack policy and the parameterless template keep the refresh of
  // alicloud_ros_stack stable.
  stack_policy_body = jsonencode({
    Statement = [{
      Action    = "Update:Delete"
      Resource  = "*"
      Effect    = "Allow"
      Principal = "*"
    }]
  })
  template_body = jsonencode({ ROSTemplateFormatVersion = "2015-09-01" })
}

data "alicloud_ros_template_estimate_cost" "default" {
  stack_id = alicloud_ros_stack.default.id
  template_body = jsonencode({
    ROSTemplateFormatVersion = "2015-09-01"
    Parameters               = { Bandwidth = { Type = "Number", Default = 5 } }
  })
  parameters {
    parameter_key   = "Bandwidth"
    parameter_value = "10"
  }
}
```

To estimate the cost of a template scratch, specify `template_scratch_id` with `template_scratch_region_id` instead; a template is not required in that case.

## Argument Reference

The following arguments are supported:

* `template_body` - (Optional, String) The ROS template body that contains the resources to estimate. Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.
* `template_url` - (Optional, String) The URL of the template that contains the resources to estimate, up to 536,870,912 Bytes in length. Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.
* `template_id` - (Optional, String) The ID of the template that contains the resources to estimate, with a maximum length of 200 characters. Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.
* `template_version` - (Optional, String) The version of the template. If this parameter is not specified, the default template version is used.
* `template_scratch_id` - (Optional, String) The ID of the template scratch. Template scratches of the `ResourceImport` type are not supported. Exactly one of `template_body`, `template_url`, `template_id` and `template_scratch_id` must be specified.
* `template_scratch_region_id` - (Optional, String) The region of the template scratch. This parameter takes effect only when `template_scratch_id` is specified.
* `stack_id` - (Optional, String) The ID of the stack for the reconfiguration inquiry. When specified, the inquiry estimates the price of reconfiguring this stack towards the specified template; a template is still required. If this parameter is not specified, the inquiry estimates the cost of a new resource stack.
* `client_token` - (Optional, String) The idempotency token that is used to guarantee the idempotency of the inquiry request.
* `parameters` - (Optional, List) The parameters of the template, up to 200 entries. See [`parameters`](#parameters) below.
* `output_file` - (Optional, String) The local path where the inquiry result is saved in JSON format.

---

### `parameters`

The parameters support the following:

* `parameter_key` - (Optional, String) The name of the template parameter.
* `parameter_value` - (Optional, String) The value of the template parameter.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source, a hash of the inquiry request.
* `resources` - The inquiry results. Free resources do not appear in the results, and a reconfiguration that does not change the price returns an empty list. See [`resources`](#resources) below.

---

### `resources`

The inquiry results support the following:

* `logical_id` - (String) The logical resource ID declared in the template.
* `type` - (String) The resource type declared in the template.
* `success` - (Bool) Whether the inquiry of the resource succeeded.
* `result` - The inquiry result of the resource. See [`result`](#resources-result) below.

---

### `resources-result`

The inquiry result supports the following:

* `inquiry_type` - (String) The type of the inquiry. Valid values: `Buy` and `ModificationBuy`.
* `order` - The order of the resource. See [`order`](#resources-result-order) below.
* `order_supplement` - The supplementary order information of the resource. See [`order_supplement`](#resources-result-order_supplement) below.
* `rules` - The pricing rules of the resource. See [`rules`](#resources-result-rules) below.

---

### `resources-result-order`

The order supports the following:

* `currency` - (String) The currency of the order amounts.
* `original_amount` - (Float) The original amount of the order.
* `discount_amount` - (Float) The discount amount of the order.
* `trade_amount` - (Float) The amount that is actually payable for the order.
* `tax_amount` - (Float) The tax amount of the order.
* `rule_ids` - (List) The IDs of the pricing rules that the order applied.

---

### `resources-result-order_supplement`

The order supplement supports the following:

* `auto_renew` - (Bool) Whether the order renews automatically.
* `charge_type` - (String) The billing method of the order.
* `period` - (Int) The subscription period of the order.
* `period_unit` - (String) The unit of the subscription period.
* `price_type` - (String) The price type of the order.
* `quantity` - (Int) The purchased quantity of the resource.

---

### `resources-result-rules`

The rules support the following:

* `name` - (String) The name of the pricing rule.
* `rule_desc_id` - (Int) The description ID of the pricing rule.
