---
subcategory: "Cloud Config (Config)"
layout: "alicloud"
page_title: "Alicloud: alicloud_config_aggregate_compliance_packs"
sidebar_current: "docs-alicloud-datasource-config-aggregate-compliance-packs"
description: |-
  Provides a list of Config Aggregate Compliance Packs to the user.
---

# alicloud_config_aggregate_compliance_packs

This data source provides the Config Aggregate Compliance Packs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.124.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_config_aggregate_compliance_packs" "example" {
  aggregator_id = "ca-3a9b626622af001d****"
  ids           = ["cp-152a626622af00bc****"]
  name_regex    = "the_resource_name"
}

output "first_config_aggregate_compliance_pack_id" {
  value = data.alicloud_config_aggregate_compliance_packs.example.packs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `aggregator_id` - (Required, String) The ID of aggregator.
* `name_regex` - (Optional, String)  A regex string to filter results by Aggregate Compliance Pack name.
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Aggregate Compliance Pack IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values `ACTIVE`, `CREATING`, `INACTIVE`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Config Aggregate Compliance Pack names.
* `packs` - A list of Config Aggregate Compliance Packs.

---

### `packs`

The packs supports the following attributes:

* `account_id` - (String) The Aliyun User Id.
* `aggregator_compliance_pack_id` - (String) The Aggregate Compliance Package Id.
* `aggregate_compliance_pack_name` -(String) The Aggregate Compliance Package Name.
* `compliance_pack_template_id` - (String) The template ID of the Compliance Package.
* `config_rules` - A list of The Aggregate Compliance Package Rules.
* `description` - (String) The description of aggregate compliance pack.
* `id` - (String) The ID of the Aggregate Compliance Pack.
* `risk_level` - (Int) The Risk Level.
* `status` - (String) The status of the resource.

---

### `packs-config_rules`

The config_rules supports the following attributes:

* `config_rule_id` - (String) The ID of the rule.
* `config_rule_parameters` - A list of parameter rules.
* `managed_rule_identifier` - (String) Managed Rule Identifier.

---

### `packs-config_rules-config_rule_parameters`

The config_rule_parameters supports the following attributes:

* `parameter_name` - (String) The Parameter Name.
* `parameter_value` - (String) The Parameter Value.
* `required` - (Bool) Required.
