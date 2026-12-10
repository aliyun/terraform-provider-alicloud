---
subcategory: "DCDN"
layout: "alicloud"
page_title: "Alicloud: alicloud_dcdn_waf_rules"
sidebar_current: "docs-alicloud-datasource-dcdn-waf-rules"
description: |-
  Provides a list of Dcdn Waf Rule owned by an Alibaba Cloud account.
---

# alicloud_dcdn_waf_rules

This data source provides Dcdn Waf Rule available to the user.[What is Waf Rule](https://www.alibabacloud.com/help/en/dcdn/developer-reference/api-dcdn-2018-01-15-batchcreatedcdnwafrules)

-> **NOTE:** Available since v1.201.0.

## Example Usage

```terraform
data "alicloud_dcdn_waf_rules" "default" {
  ids = ["${alicloud_dcdn_waf_rule.default.id}"]
}

output "alicloud_dcdn_waf_rule_example_id" {
  value = data.alicloud_dcdn_waf_rules.default.waf_rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `query_args` - (Optional, String) The query conditions. The value is a string in the JSON format.
* `ids` - (Optional, Computed, List) A list of Waf Rule IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `waf_rules` - A list of Waf Rule Entries.

---

### `waf_rules`

The waf_rules supports the following attributes:

* `defense_scene` - (String) The type of protection policy. The following scenarios are supported:-`waf_group`:Web basic protection-`custom_acl`: Custom protection policy-whitelist: whitelist
* `gmt_modified` - (String) Revised the time. The date format is based on ISO8601 notation and uses UTC +0 time in the format of yyyy-MM-ddTHH:mm:ssZ.
* `policy_id` - (String) The protection policy ID.
* `rule_name` - (String) The name of the protection rule.
* `status` - (String) The status of the resource
* `waf_rule_id` - (String) The first ID of the resource
* `id` - (String) The ID of the Waf Rule.
* `action` - (String) Specifies the action of the rule.
* `cn_region_list` - (String) The blocked regions in the Chinese mainland, separated by commas (,).
* `regular_types` - (List) The type of the regular expression. If the value of the tags field contains `waf_group`, you can specify this field.
* `remote_addr` - (List) Filter by IP address.
* `waf_group_ids` - (String) The id of the waf rule group.
* `effect` - (String) The effective range of the frequency control blacklist.
* `other_region_list` - (String) The effective range of the frequency control blacklist.
* `cc_status` - (String) Whether to turn on Frequency Control, on/off
* `scenes` - (List) List of protection scenarios
* `regular_rules` - (List) The regular expression.
* `conditions` - The trigger condition of the rule.
* `rate_limit` - The rules of rate limiting.

---

### `waf_rules-conditions`

The conditions supports the following attributes:

* `key` - (String) The match field.
* `op_value` - (String) The logical symbol.
* `sub_key` - (String) The match subfield.
* `values` - (String) The match content. Separate multiple values with commas (,).

---

### `waf_rules-rate_limit`

The rate_limit supports the following attributes:

* `target` - (String) The statistical field for frequency control.
* `interval` - (Int) The statistical interval. Valid values: `5` to `1800`. Unit: seconds.
* `sub_key` - (String) The subfield of the target field.
* `threshold` - (Int) The trigger threshold of rate limiting. Valid values: `2` to `500000`. Unit: requests.
* `ttl` - (Int) The validity period of the blacklist. Valid values: `60` to `86400`. Unit: seconds.
* `status` - The information about the HTTP status code.

---

### `waf_rules-rate_limit-status`

The status supports the following attributes:

* `code` - (String) The HTTP status code returned.
* `ratio` - (Int) The percentage of HTTP status codes.
* `count` - (Int) The number of times that the HTTP status code that was returned.
