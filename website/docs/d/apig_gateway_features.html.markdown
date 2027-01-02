---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway_features"
description: |-
  Provides a list of APIG Gateway Features to the user.
---

# alicloud_apig_gateway_features

This data source provides the features of an API Gateway (APIG) instance.

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example-gateway-features"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = var.name
  spec         = "apigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "API"

  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }

  network_access_config {
    type = "Intranet"
  }

  zone_config {
    select_option = "Auto"
  }

  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
}

resource "alicloud_apig_gateway_feature" "default" {
  gateway_id   = alicloud_apig_gateway.default.id
  feature_name = "enable-gzip"
  value        = "true"
}

data "alicloud_apig_gateway_features" "default" {
  gateway_id = alicloud_apig_gateway_feature.default.gateway_id
  name_regex = "^enable-gzip$"
}

output "feature_value" {
  value = data.alicloud_apig_gateway_features.default.features.0.value
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) The ID of the gateway whose features are queried.
* `ids` - (Optional, Computed, List) A list of gateway feature names to filter the results.
* `name_regex` - (Optional, String) A regex string to filter results by feature name.
* `output_file` - (Optional, String) File name where to save the data source results.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source, which is derived from the query result.
* `ids` - A list of gateway feature names.
* `names` - A list of gateway feature names.
* `features` - A list of gateway features. See [`features`](#features) below.

---

### `features`

The `features` block contains the following attributes:

* `name` - The name of the gateway feature.
* `display_name` - The display name of the gateway feature.
* `value_type` - The value type of the gateway feature, such as `bool`, `string`, `int32` or `json`.
* `value` - The current value of the gateway feature.
* `default_value` - The default value of the gateway feature.
* `read_only` - Whether the gateway feature is read-only.
* `description` - The description of the gateway feature.
* `group` - The group of the gateway feature.
* `value_state` - The value state of the gateway feature.
