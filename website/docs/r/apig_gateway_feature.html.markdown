---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway_feature"
description: |-
  Provides a Alicloud APIG Gateway Feature resource.
---

# alicloud_apig_gateway_feature

Provides a gateway feature of an API Gateway (APIG) instance.

For information about APIG Gateway Feature and how to use it, see [What is Gateway Feature](https://next.api.alibabacloud.com/document/APIG/2024-03-27/UpdateGatewayFeature).

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-gateway-feature"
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
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, ForceNew, String) The ID of the gateway.
* `feature_name` - (Required, ForceNew, String) The name of the gateway feature, as returned by the `ListGatewayFeatures` API (for example, `enable-gzip`, `zip-algorithm` or `log-request-response`). The `log-config` feature is managed by the `log_config` argument of `alicloud_apig_gateway` and must not be managed by this resource.
* `value` - (Required, String) The configuration value of the feature. The value is passed through to the `UpdateGatewayFeature` API verbatim: boolean features take `true` or `false`, numeric features take the number as a string, and JSON features take a JSON document. JSON values are compared semantically, so a formatting-only difference does not produce a diff.
* `timeouts` - (Optional, Block) See [Timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for more details.
  - `create` - (Optional, String) The operation timeout of the create operation. Default value: `5m`.
  - `read` - (Optional, String) The operation timeout of the read operation. Default value: `5m`.
  - `update` - (Optional, String) The operation timeout of the update operation. Default value: `5m`.
  - `delete` - (Optional, String) The operation timeout of the delete operation. Default value: `5m`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Gateway Feature. The value is in the format `<gateway_id>:<feature_name>`.

  -> **NOTE:** `UpdateGatewayFeature` has no delete or reset action. Destroying this resource restores the `definition.defaultValue` published by `ListGatewayFeatures` and verifies it through the same API; it does not remove the feature. Destroying a feature that is marked `readOnly`, or one whose definition publishes no default value, fails with an explicit error instead of silently leaving the configured value in place.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the resource.
* `read` - (Defaults to 5 mins) Used when reading the resource.
* `update` - (Defaults to 5 mins) Used when updating the resource.
* `delete` - (Defaults to 5 mins) Used when deleting the resource.

## Import

APIG Gateway Feature can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_gateway_feature.example <gateway_id>:<feature_name>
```

-> **NOTE:** The `log-config` feature cannot be imported into this resource because it is managed by the `log_config` argument of `alicloud_apig_gateway`.
