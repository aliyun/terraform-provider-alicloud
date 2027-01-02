---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_gateway_quota_rules"
description: |-
  Provides a list of APIG Gateway Quota Rules to the user.
---

# alicloud_apig_gateway_quota_rules

This data source provides the quota rules of an API Gateway (APIG) instance.

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example-quota-rules"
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

data "alicloud_apig_gateway_quota_rules" "default" {
  gateway_id  = alicloud_apig_gateway_quota_rule.default.gateway_id
  rule_status = "enabled"
}

output "rule_names" {
  value = data.alicloud_apig_gateway_quota_rules.default.names
}
```

## Argument Reference

The following arguments are supported:

* `gateway_id` - (Required, String) The ID of the gateway whose quota rules are queried.
* `keyword` - (Optional, String) The keyword used to fuzzy match the rule name.
* `rule_status` - (Optional, String) The status of the rules. Valid values: `enabled`, `disabled`. All rules are returned when it is not set.
* `subject_name_like` - (Optional, String) The keyword used to fuzzy match the name of the bound subject.
* `ids` - (Optional, Computed, List) A list of quota rule IDs to filter the results.
* `output_file` - (Optional, String) File name where to save the data source results.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source, which is derived from the query result.
* `ids` - A list of quota rule IDs.
* `names` - A list of quota rule names.
* `rules` - A list of quota rules. See [`rules`](#rules) below.

---

### `rules`

The `rules` block contains the following attributes:

* `rule_id` - The ID of the quota rule.
* `rule_name` - The name of the quota rule.
* `quota_dimension` - The quota dimension.
* `quota_limit` - The quota limit of the rule.
* `rule_status` - The status of the rule.
* `period_type` - The quota period type.
* `period_multiplier` - The multiplier of the quota period.
* `timezone` - The time zone of the quota rule.
* `window_alignment` - The window alignment.
