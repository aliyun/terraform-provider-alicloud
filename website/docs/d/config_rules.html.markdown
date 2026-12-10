---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_rules"
sidebar_current: "docs-alicloud-datasource-config-rules"
description: |-
  Provides a list of Config Rules to the user.
---

# alicloud_config_rules

This data source provides the Config Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.99.0.

## Example Usage

```terraform
data "alicloud_config_rules" "example" {
  ids        = ["cr-ed4bad756057********"]
  name_regex = "tftest"
}

output "first_config_rule_id" {
  value = data.alicloud_config_rules.example.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Config Rule IDs.
* `status` - (Optional, String, Available since v1.124.1) The status of the config rule, valid values: `ACTIVE`, `DELETING`, `EVALUATING` and `INACTIVE`.
* `rule_name` - (Optional, String, Available since v1.124.1) The name of config rule.
* `risk_level` - (Optional, Int) The risk level of Config Rule. Valid values: `1`: Critical ,`2`: Warning , `3`: Info.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `name_regex` - (Optional, String) A regex string to filter results by rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `config_rule_state` - (Optional, ForceNew, Deprecated, String) Field `config_rule_state` has been deprecated from provider version 1.124.1. New field `status` instead. Valid values: `ACTIVE`, `DELETING`, `DELETING_RESULTS`, `EVALUATING`, `INACTIVE`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Config Rule IDs.
* `names` - (List) A list of Config Rule names.
* `rules` - A list of Config Rules.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) The ID of the Config Rule.
* `account_id`- (String) The ID of the Alibaba Cloud account.
* `config_rule_arn`- (String) The ARN of the Config Rule.
* `config_rule_id`- (String) The ID of the Config Rule.
* `compliance_pack_id` - (String) The compliance package ID.
* `config_rule_state`- (String) The state of the Config Rule.
* `description`- (String) The description of the Config Rule.
* `input_parameters`- (Map) The input parameters of the Config Rule.
* `modified_timestamp`- (String) the timestamp of the Config Rule modified.
* `risk_level`- (Int) The risk level of the Config Rule.
* `rule_name`- (String) The name of the Config Rule.
* `event_source` - (String) Event source of the Config Rule.
* `scope_compliance_resource_types` - (List) The types of the resources to be evaluated against the rule.
* `source_detail_message_type` - (String) Rule trigger mechanism.
* `source_maximum_execution_frequency` - (String) Rule execution cycle.
* `source_identifier`- (String) The identifier of the managed rule or the arn of the custom function.
* `source_owner`- (String) The source owner of the Config Rule.
* `compliance` - The information about the compliance evaluations based on the rule.
* `config_rule_trigger_types` - (String, Available since v1.124.1) A list of trigger types of config rule.
* `exclude_resource_ids_scope` - (String, Available since v1.124.1) The scope of exclude of resource ids.
* `maximum_execution_frequency` - (String, Available since v1.124.1) The frequency of maximum execution.
* `region_ids_scope` - (String, Available since v1.124.1) The scope of region ids.
* `resource_group_ids_scope` - (String, Available since v1.124.1) The scope of resource group ids.
* `resource_types_scope` - (List, Available since v1.124.1) The scope of resource types.
* `status` - (String, Available since v1.124.1) The status of config rule.
* `tag_key_scope` - (String, Available since v1.124.1) The scope of tag key.
* `tag_value_scope` - (String, Available since v1.124.1) The scope of tag value.

---

### `rules-compliance`

The compliance supports the following attributes:

* `compliance_type` - (String) The compliance evaluation result of the target resources.
* `count` - (Int) The number of resources with the specified compliance evaluation result.
