---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_aggregate_remediation"
description: |-
  Provides a Alicloud Cloud Config (Config) Aggregate Remediation resource.
---

# alicloud_config_aggregate_remediation

Provides a Cloud Config (Config) Aggregate Remediation resource.

Rule remediation in multi-account scenarios.

For information about Cloud Config (Config) Aggregate Remediation and how to use it, see [What is Aggregate Remediation](https://next.api.alibabacloud.com/document/Config/2020-09-07/CreateAggregateRemediation).

-> **NOTE:** Available since v1.267.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_config_aggregate_remediation&exampleId=9b27e002-2161-22af-7709-c90709e23eda9fab0a3b&activeTab=example&spm=docs.r.config_aggregate_remediation.0.9b27e00221&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_config_aggregator" "create-agg" {
  aggregator_name = "rd"
  description     = "rd"
  aggregator_type = "RD"
}

resource "alicloud_config_aggregate_config_rule" "create-rule" {
  source_owner               = "ALIYUN"
  source_identifier          = "required-tags"
  aggregate_config_rule_name = "agg-rule-name"
  config_rule_trigger_types  = "ConfigurationItemChangeNotification"
  risk_level                 = "1"
  resource_types_scope       = ["ACS::OSS::Bucket"]
  aggregator_id              = alicloud_config_aggregator.create-agg.id
  input_parameters = {
    tag1Key   = "aaa"
    tag1Value = "bbb"
  }
}


resource "alicloud_config_aggregate_remediation" "default" {
  config_rule_id          = alicloud_config_aggregate_config_rule.create-rule.config_rule_id
  remediation_template_id = "ACS-TAG-TagResources"
  remediation_source_type = "ALIYUN"
  invoke_type             = "MANUAL_EXECUTION"
  remediation_type        = "OOS"
  aggregator_id           = alicloud_config_aggregator.create-agg.id
  remediation_origin_params = jsonencode({
    properties = [
      {
        name          = "regionId"
        type          = "String"
        value         = "{regionId}"
        allowedValues = []
        description   = "region ID"
      },
      {
        name          = "tags"
        type          = "Json"
        value         = "{\"aaa\":\"bbb\"}"
        allowedValues = []
        description   = "resource tags (for example,{\"k1\":\"v1\",\"k2\":\"v2\"})."
      },
      {
        name          = "resourceType"
        type          = "String"
        value         = "{resourceType}"
        allowedValues = []
        description   = "resource type"
      },
      {
        name          = "resourceIds"
        type          = "ARRAY"
        value         = "[{\"resources\":[]}]"
        allowedValues = []
        description   = "Resource ID List"
      }
    ]
  })
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_config_aggregate_remediation&spm=docs.r.config_aggregate_remediation.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `aggregator_id` - (Required, ForceNew, String) The account Group ID.
For more information about how to obtain the account group ID, see [ListAggregators](~~ 255797 ~~).
* `config_rule_id` - (Required, ForceNew, String) The rule ID.
For more information about how to obtain the rule ID, see [ListAggregateConfigRules].
* `invoke_type` - (Required, String) The execution mode of the remediation. Supported values:
  - `NON_EXECUTION`: Not executed.
  - `AUTO_EXECUTION`: Automatically executed.
  - `MANUAL_EXECUTION`: Execute manually.
  - `NOT_CONFIG`: Not set.
* `remediation_origin_params` - (Required, String) The parameters of the remediation settings, as a JSON object. The object contains a `properties` array, and each element describes one template parameter with the following keys:
  - `name` - (String) The name of the parameter.
  - `type` - (String) The type of the parameter. Supported values:
    * `String`: a string.
    * `Json`: a JSON string.
    * `ARRAY`: a JSON array string.
  - `value` - (String) The value of the parameter. For `Json`, the value is a JSON string, for example `"{\"k1\":\"v1\"}"`; for `ARRAY`, a JSON array string, for example `"[\"{resourceId}\"]"`.
  - `allowedValues` - (List) The values accepted by the parameter. An empty array means that the parameter is not restricted.
  - `description` - (String) The description of the parameter.

  For example, `{"properties":[{"name":"regionId","type":"String","value":"{regionId}","allowedValues":[],"description":"region ID"}]}`.

  For more information about how to obtain the parameters of remediation settings, see the `Template definition` parameter in [ListRemediationTemplates](~~ 416781 ~~).
* `remediation_source_type` - (Optional, ForceNew, String) The source of the template to perform the correction. Defaults to `ALIYUN`. Valid values:
  - `ALIYUN`: Official website template.
  - `CUSTOM`: CUSTOM template.
  - `NONE`: NONE.
* `remediation_template_id` - (Required, String) The ID of the correction template.
* `remediation_type` - (Required, ForceNew, String) Remediation type. Supported values:
  - `OOS`: Operation and maintenance orchestration (template correction).
  - `FC`: Function Compute (custom correction).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<aggregator_id>:<remediation_id>`.
* `remediation_id` - (String) Multi-account remediation ID

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Aggregate Remediation.
* `delete` - (Defaults to 5 mins) Used when delete the Aggregate Remediation.
* `update` - (Defaults to 5 mins) Used when update the Aggregate Remediation.

## Import

Cloud Config (Config) Aggregate Remediation can be imported using the id, which consists of aggregator_id and remediation_id, e.g.

```shell
$ terraform import alicloud_config_aggregate_remediation.example <aggregator_id>:<remediation_id>
```
