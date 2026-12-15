---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_aggregate_config_rules"
sidebar_current: "docs-alicloud-datasource-config-aggregate-config-rules"
description: |-
  Provides a list of Config Aggregate Config Rules to the user.
---

# alicloud_config_aggregate_config_rules

This data source provides the Config Aggregate Config Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.124.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_config_aggregate_config_rules" "example" {
  aggregator_id = "ca-3a9b626622af001d****"
  ids           = ["cr-5154626622af0034****"]
  name_regex    = "the_resource_name"
}

output "first_config_aggregate_config_rule_id" {
  value = data.alicloud_config_aggregate_config_rules.example.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `aggregator_id` - (Required, String) The ID of aggregator.
* `aggregate_config_rule_name` - (Optional, String) The config rule name.
* `status` - (Optional, String) The state of the config rule, valid values: `ACTIVE`, `DELETING`, `EVALUATING` and `INACTIVE`.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Aggregate Config Rule IDs.
* `risk_level` - (Optional, Int) The risk level. Supported values:
  - `1`: Critical.
  - `2`: Warning.
  - `3`: Info.
* `name_regex` - (Optional, String) A regex string to filter results by Aggregate Config Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Aggregate Config Rule names.
* `rules` - A list of Config Aggregate Config Rules.

---

### `rules`

The rules supports the following attributes:

* `account_id` - (String) The Aliyun User ID.
* `aggregate_config_rule_name` - (String) The name of the rule.
* `aggregator_id` - (String) The ID of Aggregator.
* `resource_types_scope` - (List) The types of resources evaluated by the rule.
* `compliance` -The Compliance information.
* `compliance_pack_id` - (String) The ID of Compliance Package.
* `config_rule_arn` - (String) The config rule arn.
* `config_rule_id` - (String) The ID of the rule.
* `status` - (String) The status of the rule.
* `event_source` - (String) Event source of the Config Rule.
* `description` - (String) The description of the rule.
* `id` - (String) The ID of the Aggregate Config Rule.
* `config_rule_trigger_types` - (String) The trigger types of config rules.
* `exclude_resource_ids_scope` - (String) The id of the resources to be evaluated against the rule.
* `source_identifier`- (String) The identifier of the managed rule or the arn of the custom function.
* `source_owner`- (String) The source owner of the Config Rule.
* `maximum_execution_frequency` - (String) The frequency of the compliance evaluations.
* `region_ids_scope` - (String) The scope of resource region ids.
* `resource_group_ids_scope` - (String) The scope of resource group ids.
* `tag_key_scope` - (String) The scope of tay key.
* `tag_value_scope` - (String) The scope of tay value.
* `input_parameters` - (Map) The settings of the input parameters for the rule.
* `modified_timestamp` - (String) The timestamp when the rule was last modified.
* `risk_level` - (Int) The risk level of the resources that are not compliant with the rule. Valid values: `1`: critical, `2`: warning, `3`: info.

---

### `rules-compliance`

The compliance supports the following attributes:

* `count` - (Int) The Count.
* `compliance_type` - (String) The Compliance Type.
