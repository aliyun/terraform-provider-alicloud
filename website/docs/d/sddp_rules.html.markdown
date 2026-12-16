---
subcategory: "Data Security Center (SDDP)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sddp_rules"
sidebar_current: "docs-alicloud-datasource-sddp-rules"
description: |-
  Provides a list of Sddp Rules to the user.
---

# alicloud_sddp_rules

This data source provides the Sddp Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.132.0.

## Example Usage

Basic Usage

```terraform
resource "alicloud_sddp_rule" "default" {
  category      = "0"
  content       = "content"
  rule_name     = "rule_name"
  risk_level_id = "4"
  product_code  = "ODPS"
}

data "alicloud_sddp_rules" "default" {
  ids = [alicloud_sddp_rule.default.id]
}
output "sddp_rule_id" {
  value = data.alicloud_sddp_rules.default.id
}
```

## Argument Reference

The following arguments are supported:

* `category` - (Optional, Int) Sensitive Data Identification Rules for the Type of. Valid values:
  * `0`: Keyword.
  * `2`: Regular expression.
* `content_category` - (Optional, String) The content category. Supported values:
  - `1`: SQL injection exploitation attempt.
  - `2`: SQL injection bypass attempt.
  - `3`: Stored procedure abuse.
  - `4`: Buffer overflow.
  - `5`: Error-based SQL injection.
* `custom_type` - (Optional, Int)  Sensitive Data Identification Rules of Type. Valid values:
  * `0`: the Built-in.
  * `1`: The User-Defined.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Rule IDs.
* `name` - (Optional, String) The name of rule.
* `name_regex` - (Optional, String) A regex string to filter results by Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `product_id` - (Optional, String) Product ID. Valid values:
  * `1`:MaxCompute.
  * `2`:OSS.
  * `5`:RDS.
* `risk_level_id` - (Optional, String) Sensitive Data Identification Rules of Risk Level ID. Valid values:
  * `2`:S1, Weak Risk Level.
  * `3`:S2, Medium Risk Level.
  * `4`:S3 High Risk Level.
  * `5`:S4, the Highest Risk Level.
* `rule_type` - (Optional, Int) The rule type. Valid values: `1`, `2`, `3`.
* `status` - (Optional, String) Sensitive Data Identification Rules Detection State of. Valid values: `0`, `1`.
* `warn_level` - (Optional, Int) The Level of Risk. Valid values:
  * `1`: Weak warn Level.
  * `2`: Medium Risk Level.
  * `3`: High Risk Level.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Rule names.
* `rules` - A list of Sddp Rules.

---

### `rules`

The rules supports the following attributes:

* `category` - (Int) Sensitive Data Identification Rules for the Type of.
* `category_name` - (String) Sensitive Data Identification Rules Belongs Type Name.
* `content` - (String) Sensitive Data Identification Rules the Content.
* `content_category` - (String) The Content Classification.
* `create_time` - (String) Sensitive Data Identification Rules the Creation Time of the Number of Milliseconds.
* `custom_type` - (Int) Sensitive Data Identification Rules of Type. 0: the Built-in 1: The User-Defined.
* `description` - (String) Sensitive Data Identification a Description of the Rule Information.
* `display_name` - (String) Sensitive Data Identification Rules, Founder of Account Display Name.
* `gmt_modified` - (String) Sensitive Data Identification Rules to the Modified Time of the Number of Milliseconds.
* `id` - (String) The ID of the Rule.
* `login_name` - (String) Sensitive Data Identification Rules, Founder Of Account Login.
* `major_key` - (String) The Primary Key.
* `name` - (String) The name of rule.
* `product_code` - (String) Product Code.
* `product_id` - (String) Product ID.
* `risk_level_id` - (String) Sensitive Data Identification Rules of Risk Level ID. Valid values: `1` (S1, weak risk level), `2` (S2, medium risk level), `3` (S3, high risk level) and `4` (S4, the highest risk level).
* `risk_level_name` - (String) Sensitive Data Identification Rules the Risk Level of. S1: Weak Risk Level S2: Moderate Risk Level S3: High Risk Level S4: the Highest Risk Level.
* `rule_id` - (String) The first ID of the resource.
* `stat_express` - (String) Triggered the Alarm Conditions.
* `status` - (Int) Sensitive Data Identification Rules Detection State of.
* `target` - (String) The Target.
* `user_id` - (String) The User ID.
* `warn_level` - (Int) The Level of Risk.
