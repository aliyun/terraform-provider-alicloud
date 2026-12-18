---
subcategory: "Web Application Firewall (WAF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_wafv3_defense_rules"
sidebar_current: "docs-alicloud-datasource-wafv3-defense-rules"
description: |-
  Provides a list of Wafv3 Defense Rule owned by an Alibaba Cloud account.
---

# alicloud_wafv3_defense_rules

This data source provides Wafv3 Defense Rule available to the user.[What is Defense Rule](https://next.api.alibabacloud.com/document/waf-openapi/2021-10-01/CreateDefenseRule)

-> **NOTE:** Available since v1.283.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "region_id" {
  default = "cn-hangzhou"
}

resource "alicloud_wafv3_instance" "defaultnxb04D" {
}

resource "alicloud_wafv3_defense_template" "defaultfIoHt5" {
  status                = "1"
  description           = "testCreate"
  instance_id           = alicloud_wafv3_instance.defaultnxb04D.id
  defense_template_name = "1782219650"
  template_origin       = "custom"
  defense_scene         = "custom_acl"
  template_type         = "user_custom"
}

resource "alicloud_wafv3_address_book" "default9dtEmt" {
  description       = "test"
  instance_id       = alicloud_wafv3_instance.defaultnxb04D.id
  address_book_name = "1782219650"
  address_list      = ["100.100.100.100/32", "101.101.101.101/32", "102.102.102.102/32"]
  address_book_type = "ip"
}

resource "alicloud_wafv3_address_book" "defaultSB0uHV" {
  description       = "test"
  instance_id       = alicloud_wafv3_instance.defaultnxb04D.id
  address_book_name = "1782219650"
  address_list      = ["100.100.100.100/32", "101.101.101.101/32", "102.102.102.102/32"]
  address_book_type = "ip"
}


resource "alicloud_wafv3_defense_rule" "default" {
  defense_origin = "custom"
  instance_id    = alicloud_wafv3_instance.defaultnxb04D.id
  config {
    rule_action = "block"
    conditions {
      op_value = "contain"
      values   = "abc"
      key      = "URL"
    }
    conditions {
      op_value = "contain"
      values   = "abc"
      key      = "URLPath"
    }
    conditions {
      op_value = "contain"
      values   = "1.1.1.2"
      key      = "IP"
    }
    conditions {
      key      = "IP"
      op_value = "in-list"
      values   = alicloud_wafv3_address_book.default9dtEmt.address_book_id
    }
    cc_status = "0"
    cc_effect = "service"
    rate_limit {
      target    = "remote_addr"
      interval  = "16"
      threshold = "204"
      ttl       = "68"
      status {
        code  = "414"
        count = "333"
      }
      sub_key = "testky1"
    }
    gray_status = "1"
    gray_config {
      gray_target = "remote_addr"
      gray_rate   = "80"
    }
    time_config {
      time_scope = "period"
      time_zone  = "8"
      time_periods {
        start = "1760174804000"
        end   = "1760175804000"
      }
      time_periods {
        start = "1760171804000"
        end   = "1760172804000"
      }
      time_periods {
        start = "1760176804000"
        end   = "1760177804000"
      }
      time_periods {
        start = "1760178804000"
        end   = "1760179804000"
      }
      time_periods {
        start = "1760170804000"
        end   = "1760171804000"
      }
    }
  }
  defense_scene = "custom_acl"
  rule_status   = "1"
  defense_type  = "template"
  template_id   = alicloud_wafv3_defense_template.defaultfIoHt5.defense_template_id
  rule_name     = "custom_acl-create"
}

data "alicloud_wafv3_defense_rules" "default" {
  ids          = ["${alicloud_wafv3_defense_rule.default.id}"]
  defense_type = "template"
  instance_id  = alicloud_wafv3_instance.defaultnxb04D.id
}

output "alicloud_wafv3_defense_rule_example_id" {
  value = data.alicloud_wafv3_defense_rules.default.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `defense_type` - (Optional, String) The protection rule type. Value:
  - `template` (default): indicates the template protection rule.
  - `resource`: indicates the rule of the protected object dimension.
* `instance_id` - (Required, String) The ID of the Web Application Firewall (WAF) instance.
* `query` - (Optional, String) The query condition is converted into a string in JSON format constructed with a series of parameters.

  -> **NOTE:**  The results of the protection rules vary according to different query conditions. For more information, see **Query parameter description**.

* `rule_type` - (Optional, String) The protection rule type. Value:
  - `whitelist`: whitelist rules
  - `defense` (default): protection rules
* `ids` - (Optional, Computed, List) A list of Defense Rule IDs. The value is formulated as `<instance_id>:<defense_type>:<rule_id>`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` to call the per-rule `DescribeDefenseRule` API and fetch the full `config` block for each rule.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Defense Rule IDs.
* `rules` - A list of Defense Rule Entries.

---

### `rules`

The rules supports the following attributes:

* `config` - Rule configuration content, in JSON format, constructed with a series of parameters.
* `defense_origin` - (String) Sources of protection.
* `defense_scene` - (String) The WAF protection scenario to be created.
* `defense_type` - (String) The protection rule type.
* `gmt_modified` - (String) The modification time of the protection rule.
* `resource` - (String) The protection object corresponding to the rule to be queried.
* `rule_id` - (Int) The protection rule ID.
* `rule_name` - (String) The rule name.
* `rule_status` - (Int) Protection rule status.
* `template_id` - (Int) The protection template ID of the protection rule to be created.
* `id` - (String) The ID of the resource supplied above.

---

### `rules-config`

The config supports the following attributes:

* `abroad_regions` - (String) The regions outside China from which you want to block requests.
* `account_identifiers` - The policies for account extraction.
* `auto_update` - (Bool) Whether the new Web core protection rules are automatically updated.
* `bypass_regular_rules` - (Set) The list of regular rule IDs that are not detected.
* `bypass_regular_types` - (Set) The regular rule type is not detected.
* `bypass_tags` - (Set) The modules to which the whitelist applies.
* `cc_effect` - (String) Set the effective range of the speed limit.
* `cc_status` - (Int) Whether to open the speed limit.
* `cn_regions` - (String) The regions in China from which you want to block requests.
* `codec_list` - (Set) The type to enable decoding.
* `conditions` - The traffic characteristics of ACL, which are described in JSON format.
* `gray_config` - The canary release configuration for the rule.
* `gray_status` - (Int) Specifies whether to enable canary release for the rule.
* `mode` - (Int) The HTTP flood protection mode.
* `protocol` - (String) The protocol type of the cached page address.
* `rate_limit` - The detailed speed limit configuration, which is described in the JSON string format.
* `remote_addr` - (Set) The IP addresses that you want to add to the blacklist.
* `rule_action` - (String) Protection rule action.
* `throttle_threhold` - (Int) The throttling threshold.
* `throttle_type` - (String) The throttling method.
* `time_config` - The scheduled rule configuration.
* `ua` - (String) The User-Agent string that is allowed for access to the address.
* `url` - (String) The address of the cached page.
* `waf_base_config` - The configuration of the Web core protection rules to be modified.

---

### `rules-config-account_identifiers`

The account_identifiers supports the following attributes:

* `decode_type` - (String) The authentication mode.
* `key` - (String) The field from which you want to extract account information.
* `position` - (String) The field that stores the decoded account information.
* `priority` - (Int) The priority of the current extraction configuration.
* `sub_key` - (String) The child match field.

---

### `rules-config-conditions`

The conditions supports the following attributes:

* `key` - (String) Match field.
* `op_value` - (String) Logical character.
* `sub_key` - (String) Custom child match fields.
* `values` - (String) Match the content and fill in the corresponding content as needed.

---

### `rules-config-gray_config`

The gray_config supports the following attributes:

* `gray_rate` - (Int) The percentage of traffic for which the canary release takes effect.
* `gray_sub_key` - (String) The sub-feature of the statistical object.
* `gray_target` - (String) The type of the canary release object.

---

### `rules-config-rate_limit`

The rate_limit supports the following attributes:

* `interval` - (Int) The statistical period, in seconds.
* `status` - Response code frequency setting.
* `sub_key` - (String) The characteristics of the statistical object.
* `target` - (String) The type of the statistical object.
* `threshold` - (Int) The maximum number of requests that can be sent from a statistical object.
* `ttl` - (Int) The period of time during which you want the specified action to be valid.

---

### `rules-config-rate_limit-status`

The status supports the following attributes:

* `code` - (Int) Required.
* `count` - (Int) The threshold for the number of occurrences.
* `ratio` - (Int) The threshold for the proportion of occurrences (percentage).

---

### `rules-config-time_config`

The time_config supports the following attributes:

* `time_periods` - The time period during which the rule is effective.
* `time_scope` - (String) The effective period of the rule.
* `time_zone` - (Int) The time zone in which the rule is effective.
* `week_time_periods` - The periodic time period during which the rule is effective.

---

### `rules-config-time_config-time_periods`

The time_periods supports the following attributes:

* `end` - (Int) The end time of the rule.
* `start` - (Int) The start time of the rule.

---

### `rules-config-time_config-week_time_periods`

The week_time_periods supports the following attributes:

* `day` - (String) The time period of each day when the rule is effective.
* `day_periods` - The time period of each day when the rule is effective.

---

### `rules-config-time_config-week_time_periods-day_periods`

The day_periods supports the following attributes:

* `end` - (Int) The end time of each day when the rule is effective.
* `start` - (Int) The start time of each day when the rule is effective.

---

### `rules-config-waf_base_config`

The waf_base_config supports the following attributes:

* `rule_batch_operation_config` - (String) The batch operation on rules.
* `rule_detail` - The configuration of the Web core protection rules to be modified.
* `rule_type` - (String) The type of the rule.

---

### `rules-config-waf_base_config-rule_detail`

The rule_detail supports the following attributes:

* `rule_action` - (String) Web core protection rule action.
* `rule_id` - (String) The ID of the core Web protection rule.
* `rule_status` - (Int) The status of Web core protection rules.
