---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_aggregate_config_rule"
sidebar_current: "docs-alicloud-resource-config-aggregate-config-rule"
description: |-
  Provides a Alicloud Cloud Config Aggregate Config Rule resource.
---

# alicloud_config_aggregate_config_rule

Provides a Cloud Config Aggregate Config Rule resource.

For information about Cloud Config Aggregate Config Rule and how to use it, see [What is Aggregate Config Rule](https://www.alibabacloud.com/help/en/cloud-config/latest/api-config-2020-09-07-createaggregateconfigrule).

-> **NOTE:** Available since v1.124.0.

## Example Usage

Basic Usage

Run this example with a Resource Directory management account or a Cloud Config delegated administrator. Choose an existing account group whose members you are authorized to evaluate. The example looks up a group named `tf-example-config-rules`. Set the exact name filter below to match your dedicated group. See [Create an account group](https://www.alibabacloud.com/help/en/cloud-config/latest/create-an-account-group) for the prerequisites.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_config_aggregate_config_rule&exampleId=0b57245e-ee44-f056-7a35-37474e3366b6c5230193&activeTab=example&spm=docs.r.config_aggregate_config_rule.0.0b57245eee&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_version = ">= 1.2"

  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
    random = {
      source = "hashicorp/random"
    }
  }
}

resource "random_integer" "suffix" {
  min = 100000
  max = 999999
}

data "alicloud_config_aggregators" "example" {
  name_regex = "^tf-example-config-rules$"
  status     = "Normal"

  lifecycle {
    postcondition {
      condition     = length(self.ids) == 1
      error_message = "Select exactly one active Cloud Config account group dedicated to this example."
    }
  }
}

resource "alicloud_config_aggregate_config_rule" "default" {
  aggregate_config_rule_name = "contains-tag-${random_integer.suffix.result}"
  aggregator_id              = one(data.alicloud_config_aggregators.example.ids)
  config_rule_trigger_types  = "ConfigurationItemChangeNotification"
  source_owner               = "ALIYUN"
  source_identifier          = "contains-tag"
  risk_level                 = 1
  resource_types_scope       = ["ACS::ECS::Instance"]
  input_parameters = {
    key   = "example"
    value = "example"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_config_aggregate_config_rule&spm=docs.r.config_aggregate_config_rule.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `aggregate_config_rule_name` - (Required, ForceNew, String) The name of the rule.
* `aggregator_id` - (Required, ForceNew, String) The Aggregator Id.
* `config_rule_trigger_types` - (Required, String) The trigger type of the rule. Valid values:
  - `ConfigurationItemChangeNotification`: The rule is triggered by configuration changes.
  - `ScheduledNotification`: The rule is periodically triggered.

  -> **NOTE:** Separate multiple trigger types with commas (,).
* `description` - (Optional, String) The description of the rule.
* `exclude_resource_ids_scope` - (Optional, String) The rule monitors excluded resource IDs, multiple of which are separated by commas, only applies to rules created based on managed rules, , custom rule this field is empty.
* `exclude_tags_scope` - (Optional, List) Tag key-value pairs used to exclude resources from evaluation. Applies only to managed rules. See [`exclude_tags_scope`](#exclude_tags_scope) below for details.
* `input_parameters` - (Optional, Map) The input parameter names and values required by the selected rule template.
* `source_identifier`- (Required, ForceNew, String) The identifier of the rule. For a managed rule, the value is the identifier of the managed rule. For a custom rule, the value is the ARN of the custom rule. Using managed rules, refer to [List of Managed rules.](https://www.alibabacloud.com/help/en/doc-detail/127404.htm)
* `source_owner`- (Required, ForceNew, String) Specifies whether you or Alibaba Cloud owns and manages the rule. Valid values: `ALIYUN`, `CUSTOM_FC`. `ALIYUN`: The rule is a managed rule and Alibaba Cloud owns the rule.
* `maximum_execution_frequency` - (Optional, Computed, String) The frequency of the compliance evaluations. Valid values:  `One_Hour`, `Three_Hours`, `Six_Hours`, `Twelve_Hours`, `TwentyFour_Hours`. System default value is `TwentyFour_Hours` and valid when the `config_rule_trigger_types` is `ScheduledNotification`.
* `region_ids_scope` - (Optional, String) The rule monitors region IDs, separated by commas, only applies to rules created based on managed rules.
* `resource_group_ids_scope` - (Optional, String) The rule monitors resource group IDs, separated by commas, only applies to rules created based on managed rules.
* `resource_types_scope` - (Required, List) The resource types to evaluate, such as `["ACS::ECS::Instance"]`. [Alibaba Cloud services that support Cloud Config.](https://www.alibabacloud.com/help/en/doc-detail/127411.htm)
* `risk_level` - (Required, Int) The risk level of the resources that are not compliant with the rule. Valid values:  `1`: critical `2`: warning `3`: info.
* `tag_key_scope` - (Optional, String) The rule monitors the tag key, only applies to rules created based on managed rules.
* `tag_value_scope` - (Optional, String) The rule monitors the tag value, use with the `tag_key_scope` options. only applies to rules created based on managed rules.
* `status` - (Optional, Computed, String, Available since v1.145.0) The rule status. The valid values: `ACTIVE`, `INACTIVE`.

---

### `exclude_tags_scope`

The exclude_tags_scope supports the following:

* `tag_key` - (Optional, String) The key of the tag to be excluded.
* `tag_value` - (Optional, String) The value of the tag to be excluded.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of Aggregate Config Rule. The value is formatted `<aggregator_id>:<config_rule_id>`.
* `config_rule_id` - (String, Available since v1.141.0) The rule ID of Aggregate Config Rule.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when create the Aggregate Config Rule.
* `update` - (Defaults to 10 mins) Used when update the Aggregate Config Rule.

## Import

Cloud Config Aggregate Config Rule can be imported using the id, which consists of aggregator_id and config_rule_id, e.g.

```shell
$ terraform import alicloud_config_aggregate_config_rule.example "<aggregator_id>:<config_rule_id>"
```
