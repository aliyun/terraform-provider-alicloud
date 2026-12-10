---
subcategory: "Api Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_api_gateway_models"
sidebar_current: "docs-alicloud-datasource-api-gateway-models"
description: |-
  Provides a list of Api Gateway Models to the user.
---

# alicloud_api_gateway_models

This data source provides the Api Gateway Models of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.187.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_api_gateway_models" "ids" {
  ids      = ["example_id"]
  group_id = "example_group_id"
}

output "api_gateway_model_id_1" {
  value = data.alicloud_api_gateway_models.ids.models.0.id
}

data "alicloud_api_gateway_models" "group_id" {
  group_id = "example_group_id"
}

output "api_gateway_model_id_2" {
  value = data.alicloud_api_gateway_models.group_id.models.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Model IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Model name.
* `group_id` - (Required, String) The ID of the api group.
* `model_name` - (Optional, String) The name of the Model.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Model names.
* `models` - A list of Api Gateway Models.

---

### `models`

The models supports the following attributes:

* `id` - (String) The ID of the Api Gateway Model.
* `group_id` - (String) The group of the model belongs to.
* `model_name` - (String) The name of the Model.
* `schema` - (String) The schema of the model.
* `description` - (String) The description of the model.
* `model_id` - (String) The id of the model.
* `model_ref` - (String) The reference of the model.
* `modified_time` - (String) The modified time of the model.
* `create_time` - (String) The creation time of the model.
