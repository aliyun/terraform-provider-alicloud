---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_rule"
description: |-
  Provides a Alicloud Config Rule resource.
---

# alicloud_config_rule

Provides a Config Rule resource.

For information about Config Rule and how to use it, see [What is Rule](https://www.alibabacloud.com/help/en/cloud-config/latest/api-config-2020-09-07-createconfigrule).

-> **NOTE:** Available since v1.204.0.

## Example Usage

Basic Usage

This example uses the [contains-tag managed rule](https://help.aliyun.com/en/document_detail/209624.html), whose input parameters are `key` and `value`.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_config_rule&exampleId=3bd93541-7a3b-d7e0-aabd-67deb758585b69c25058&activeTab=example&spm=docs.r.config_rule.0.3bd935417a&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "alicloud_config_rule" "default" {
  description               = "Check that ECS instances have the Environment tag set to production."
  source_owner              = "ALIYUN"
  source_identifier         = "contains-tag"
  risk_level                = 1
  config_rule_trigger_types = "ConfigurationItemChangeNotification"
  resource_types_scope      = ["ACS::ECS::Instance"]
  rule_name                 = "contains-tag-example"
  input_parameters = {
    key   = "Environment"
    value = "production"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_config_rule&spm=docs.r.config_rule.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `config_rule_trigger_types` - (Optional, Computed, String) The trigger type of the rule. Specify exactly one of this argument and the deprecated `source_detail_message_type`. Valid values: `ConfigurationItemChangeNotification` for configuration changes, `ScheduledNotification` for scheduled evaluations, and `ConfigurationItemChangeNotification,ScheduledNotification` to enable both triggers.
* `description` - (Optional, String) The description of the rule.
* `evaluation_trigger` - (Optional, String, Available since v2.9.0) An auxiliary one-time action rather than a rule property. Changing this argument starts one evaluation of the rule by calling `StartConfigRuleEvaluation`; to run another evaluation, set a new value such as an incrementing sequence or a timestamp. Setting it during creation starts an evaluation after the rule is created. Removing it does not start an evaluation. When the rule is `INACTIVE` (already disabled or set to `INACTIVE` in the same apply), the evaluation is not started. The value is kept only in the Terraform state, is not returned by the API, and is not restored by import; the evaluation result and the rule `status` are reported by the service. If the evaluation request fails or returns `Result=false`, the apply fails.
* `exclude_resource_ids_scope` - (Optional, String) The rule monitors excluded resource IDs, multiple of which are separated by commas, only applies to rules created based on managed rules, , custom rule this field is empty.
* `input_parameters` - (Optional, Map) The settings of the input parameters for the rule.
* `maximum_execution_frequency` - (Optional, Computed, String) The interval between scheduled evaluations. Set this argument when `config_rule_trigger_types` includes `ScheduledNotification`. It conflicts with the deprecated `source_maximum_execution_frequency`. Valid values: `One_Hour`, `Three_Hours`, `Six_Hours`, `Twelve_Hours`, `TwentyFour_Hours`. It has no effect for a rule triggered only by configuration changes.
* `region_ids_scope` - (Optional, String) The rule monitors region IDs, separated by commas, only applies to rules created based on managed rules.
* `resource_group_ids_scope` - (Optional, String) The rule monitors resource group IDs, separated by commas, only applies to rules created based on managed rules.
* `resource_types_scope` - (Optional, Computed, List) The resource types to evaluate, such as `["ACS::ECS::Instance"]`. Specify exactly one of this argument and the deprecated `scope_compliance_resource_types`, which accepts a comma-separated string.
* `risk_level` - (Required, Int) The risk level of the resources that are not compliant with the rule. Valid values:  `1`: critical `2`: warning `3`: info
* `rule_name` - (Required, ForceNew, String) The name of the rule.
* `source_identifier` - (Required, ForceNew, String) The identifier of the rule.  For a managed rule, the value is the name of the managed rule. For a custom rule, the value is the ARN of the custom rule.
* `source_owner` - (Required, ForceNew, String) Specifies whether you or Alibaba Cloud owns and manages the rule. Valid values:  `CUSTOM_FC`: The rule is a custom rule and you own the rule. `ALIYUN`: The rule is a managed rule and Alibaba Cloud owns the rule
* `status` - (Optional, Computed, String) The desired state of the rule. Valid values: `ACTIVE` to enable the rule, and `INACTIVE` to disable it. If omitted, Terraform reads the current state. `EVALUATING` and `DELETING_RESULTS` are service-reported states, not configurable targets; while the service reports `EVALUATING` for a rule whose status is already `ACTIVE` or `INACTIVE`, the stable status is kept in state so a triggered evaluation does not create a transient diff.
* `tag_key_scope` - (Optional, String) The rule monitors the tag key, only applies to rules created based on managed rules.
* `tag_value_scope` - (Optional, String) The rule monitors the tag value, only applies to rules created based on managed rules.

The following arguments will be discarded. Please use new fields as soon as possible:

* `source_detail_message_type` - (Deprecated, String) Field `source_detail_message_type` has been deprecated from provider version 1.124.1. New field `config_rule_trigger_types` instead.
* `source_maximum_execution_frequency` - (Deprecated, String) Field `source_maximum_execution_frequency` has been deprecated from provider version 1.124.1. New field `maximum_execution_frequency` instead.
* `scope_compliance_resource_types` - (Deprecated, String) Field `scope_compliance_resource_types` has been deprecated from provider version 1.124.1. New field `resource_types_scope` instead.

## Attributes Reference

The following attributes are exported:

* `id` - The `key` of the resource supplied above.
* `account_id` - (Int) The ID of Alicloud account.
* `compliance` - compliance information.
* `compliance_pack_id` - (String) Compliance Package ID.
* `config_rule_arn` - (String) config rule arn.
* `config_rule_id` - (String) The ID of the rule.
* `create_time` - (Int) The timestamp when the rule was created.
* `event_source` - (String) The event source of the rule.
* `modified_timestamp` - (Int) The timestamp when the rule was last modified.

---

### `compliance`

The compliance supports the following attributes:

* `compliance_type` - (String) The type of compliance. Valid values: `COMPLIANT`, `NON_COMPLIANT`, `NOT_APPLICABLE`, `INSUFFICIENT_DATA`.
* `count` - (Int) The count of compliance.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Rule.
* `delete` - (Defaults to 10 mins) Used when delete the Rule.
* `update` - (Defaults to 5 mins) Used when update the Rule.

## Import

Config Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_config_rule.example <id>
```
