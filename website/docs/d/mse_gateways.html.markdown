---
subcategory: "Microservice Engine (MSE)"
layout: "alicloud"
page_title: "Alicloud: alicloud_mse_gateways"
sidebar_current: "docs-alicloud-datasource-mse-gateways"
description: |-
  Provides a list of Mse Gateways to the user.
---

# alicloud_mse_gateways

This data source provides the Mse Gateways of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.157.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_mse_gateways" "ids" {
  ids = ["example_id"]
}
output "mse_gateway_id_1" {
  value = data.alicloud_mse_gateways.ids.gateways.0.id
}

data "alicloud_mse_gateways" "nameRegex" {
  name_regex = "^my-Gateway"
}
output "mse_gateway_id_2" {
  value = data.alicloud_mse_gateways.nameRegex.gateways.0.id
}

data "alicloud_mse_gateways" "status" {
  status = "2"
}
output "mse_gateway_id_3" {
  value = data.alicloud_mse_gateways.status.gateways.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `gateway_name` - (Optional, String) The name of the Gateway.
* `ids` - (Optional, Computed, List)  A list of Gateway IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Gateway name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the gateway. Valid values: `0`, `1`, `2`, `3`, `4`, `6`, `8`, `9`, `10`, `11`, `12`, `13`.
* `vpc_id` - (Optional, String) The ID of the VPC.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Gateway names.
* `gateways` - A list of Mse Gateways.

---

### `gateways`

The gateways supports the following attributes:

* `backup_vswitch_id` - (String) The backup vswitch id.
* `gateway_name` - (String) The name of the Gateway.
* `gateway_unique_id` - (String) Gateway unique identification.
* `id` - (String) The ID of the Gateway.
* `payment_type` - (String) The payment type of the resource.
* `replica` - (String) Number of Gateway Nodes.
* `spec` - (String) Gateway Node Specifications.
* `status` - (String) The status of the gateway.
* `vpc_id` - (String) The ID of the vpc.
* `vswitch_id` - (String) The ID of the vswitch.
* `slb_list` - A list of gateway Slb.

---

### `gateways-slb_list`

The slb_list supports the following attributes:

* `associate_id` - (String) The associate id.
* `slb_id` - (String) The ID of the gateway slb.
* `slb_ip` - (String) The ip of the gateway slb.
* `slb_port` - (String) The port of the gateway slb.
* `type` - (String) The type of the gateway slb.
* `gmt_create` - (String) The creation time of the gateway slb.
* `gateway_slb_mode` - (String) The Mode of the gateway slb.
* `gateway_slb_status` - (String) The Status of the gateway slb.
