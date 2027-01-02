---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway_quota_rule"
description: |-
  Provides a Alicloud APIG Gateway Quota Rule resource.
---

# alicloud_apig_gateway_quota_rule

Provides a quota rule of an API Gateway (APIG) instance.

For information about APIG Gateway Quota Rule and how to use it, see [What is Gateway Quota Rule](https://next.api.alibabacloud.com/document/APIG/2024-03-27/AddGatewayQuotaRule).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The quota rule applies only to AI gateways whose engine version is greater than `2.1.21`.

-> **NOTE:** `quota_dimension`, `window_alignment`, `period_type`, `period_multiplier`, `timezone` and `subject_type` are immutable and force a new rule. `subject_type` defaults to `consumer` when creating a rule; like the other optional computed attributes (`window_alignment`, `period_multiplier`, `timezone`, `rule_status`), omitting it from the configuration of an existing or imported rule keeps the value last read from the server instead of forcing replacement.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example-quota-rule"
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
  spec         = "aigw.small.x1"
  payment_type = "PayAsYouGo"
  gateway_type = "AI"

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

resource "alicloud_apig_consumer_group" "default" {
  name         = var.name
  gateway_type = "AI"
}

resource "alicloud_apig_gateway_quota_rule" "default" {
  gateway_id         = alicloud_apig_gateway.default.id
  rule_name          = var.name
  quota_dimension    = "token"
  quota_limit        = 1000
  window_alignment   = "calendar"
  period_type        = "day"
  subject_type       = "consumer_group"
  consumer_group_ids = [alicloud_apig_consumer_group.default.id]
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, ForceNew, String) The ID of the gateway.
* `rule_name` - (Required, String) The name of the quota rule.
* `quota_dimension` - (Required, ForceNew, String) The quota dimension. Valid values: `token`, `credit`.
* `quota_limit` - (Required, Int) The quota limit of the rule.
* `window_alignment` - (Optional, Computed, ForceNew, String) The window alignment. Valid values: `calendar`, `epoch`. `epoch` rules must use `period_type = "day"` with a `period_multiplier` between 1 and 106751; `calendar` rules must not set `period_multiplier`.
* `period_type` - (Required, ForceNew, String) The quota period type. Valid values: `day`, `week`, `month`.
* `period_multiplier` - (Optional, Computed, ForceNew, Int) The number of days of a custom (`epoch`) quota period, between 1 and 106751. It must be set when `window_alignment` is `epoch` and must not be set for `calendar` rules.
* `timezone` - (Optional, Computed, ForceNew, String) The time zone of the quota rule, for example `UTC+8`.
* `subject_type` - (Optional, Computed, ForceNew, String) The subject type of the rule. Valid values: `consumer`, `consumer_group`. The server defaults to `consumer` when it is not set.
* `consumer_ids` - (Optional, Set) The IDs of the consumers bound to the rule. Used when `subject_type` is `consumer`; do not set it together with `consumer_group_ids`.
* `consumer_group_ids` - (Optional, Set) The IDs of the consumer groups bound to the rule. Used when `subject_type` is `consumer_group`; do not set it together with `consumer_ids`.
* `rule_status` - (Optional, Computed, String) The status of the rule. Valid values: `enabled`, `disabled`. The status is changed through the rule status API, not through the rule update API; changing it does not recreate the rule.
* `timeouts` - (Optional, Block) See [Timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for more details.
  - `create` - (Optional, String) The operation timeout of the create operation. Default value: `5m`.
  - `read` - (Optional, String) The operation timeout of the read operation. Default value: `5m`.
  - `update` - (Optional, String) The operation timeout of the update operation. Default value: `5m`.
  - `delete` - (Optional, String) The operation timeout of the delete operation. Default value: `5m`.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Gateway Quota Rule. The value is in the format `<gateway_id>:<rule_id>`.
* `rule_id` - The ID of the quota rule, returned by the server.
* `current_cycle_reset_at` - The time when the current quota cycle is reset.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the resource.
* `read` - (Defaults to 5 mins) Used when reading the resource.
* `update` - (Defaults to 5 mins) Used when updating the resource.
* `delete` - (Defaults to 5 mins) Used when deleting the resource.

## Import

APIG Gateway Quota Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_gateway_quota_rule.example <gateway_id>:<rule_id>
```
