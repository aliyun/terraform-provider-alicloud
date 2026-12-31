---
subcategory: "Bailian (Model Studio)"
layout: "alicloud"
page_title: "Alicloud: alicloud_bailian_models"
description: |-
  Provides a list of Bailian (Model Studio) models.
---

# alicloud_bailian_models

This data source provides a list of Bailian (Model Studio) models available to the current workspace.

-> **NOTE:** Available since v2.5.0. The Model Studio control-plane APIs are available in `cn-beijing` and `ap-southeast-1`.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-beijing"
}

data "alicloud_bailian_models" "default" {
  name = "qwen"
}

output "model_ids" {
  value = data.alicloud_bailian_models.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Optional, String) A fuzzy model name filter. Only models whose name contains this substring are returned.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source.
* `ids` - A list of model ids (the model identifier).
* `names` - A list of model names.
* `models` - A list of models. Each element contains the following attributes:
  - `model` - The model identifier.
  - `name` - The model name.
  - `description` - The description of the model.
  - `provider` - The provider of the model.
  - `capabilities` - The capabilities of the model.
  - `features` - The features of the model.
  - `context_window` - The context window of the model.
  - `max_input_tokens` - The maximum input tokens of the model.
  - `max_output_tokens` - The maximum output tokens of the model.
  - `published_time` - The publish time of the model (Unix timestamp in milliseconds).
