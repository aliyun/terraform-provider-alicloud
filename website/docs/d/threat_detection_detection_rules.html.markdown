---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_detection_rules"
description: |-
  Provides a list of Threat Detection Detection Rules to the user.
---

# alicloud_threat_detection_detection_rules

This data source provides the Threat Detection detection rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The service serves the China mainland data management center `cn-hangzhou` and the international data management center `ap-southeast-1`. The provider selects the management center from the provider region: a region starting with `cn-` uses `cn-hangzhou`, any other region uses `ap-southeast-1`.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name             = var.name
  detection_rule_template_id      = "apt_shell_execution"
  detection_rule_template_version = "v1.0.0"
  detection_rule_status           = "disabled"
  alert_threshold_period          = "5m"
}

data "alicloud_threat_detection_detection_rules" "default" {
  detection_rule_name = alicloud_threat_detection_detection_rule.default.detection_rule_name
}

output "first_detection_rule_id" {
  value = data.alicloud_threat_detection_detection_rules.default.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of non-empty detection rule IDs to filter. The matched rule IDs are also returned in `ids`. An empty list matches no rules; empty-string elements are invalid.
* `detection_rule_name` - (Optional, String) The name of the detection rule to filter.
* `detection_rule_type` - (Optional, String) The type of the detection rules to filter. Valid values: `preset`, `custom`, `custom_template`. Defaults to `custom`.
* `detection_rule_status` - (Optional, String) The status of the detection rules to filter. Valid values: `enabled`, `disabled`, `testing`.
* `alert_type` - (Optional, String) The alert type of the detection rules to filter, for example `WebShell`.
* `alert_level` - (Optional, String) The alert severity level of the detection rules to filter. Valid values: `1`, `2`, `3`, `4`, `5`.
* `alert_tactic_id` - (Optional, String) The alert tactic ID of the detection rules to filter, for example `TA0042`.
* `alert_att_ck` - (Optional, String) The ATT&CK technique of the detection rules to filter, for example `Discovery`.
* `incident_aggregation_type` - (Optional, String) The incident aggregation type of the detection rules to filter. Valid values: `none`, `graph_compute`, `expert`, `passthrough`, `window`.
* `log_category_id` - (Optional, String) The log normalization category ID of the detection rules to filter. The provider also applies this filter locally, so a listed rule without an exact matching value is excluded even if the service ignores the request filter.
* `log_schema_id` - (Optional, String) The log normalization schema ID of the detection rules to filter. The provider also applies this filter locally, so a listed rule without an exact matching value is excluded even if the service ignores the request filter.
* `detection_expression_type` - (Optional, String) The expression type of the detection rules to filter. Valid values: `sql`, `playbook`, `graphical`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The data source ID derived from the matched rule IDs.
* `ids` - (List) A list of matched detection rule IDs.
* `rules` - (List) A list of detection rules. See [`rules`](#rules) below.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) The ID of the detection rule.
* `detection_rule_name` - (String) The name of the detection rule.
* `detection_rule_description` - (String) The description of the detection rule.
* `detection_rule_type` - (String) The type of the detection rule. Valid values: `preset`, `custom`, `custom_template`.
* `detection_rule_status` - (String) The status of the detection rule. Valid values: `enabled`, `disabled`, `testing`.
* `detection_expression_type` - (String) The expression type of the detection rule. Valid values: `sql`, `playbook`, `graphical`.
* `alert_type` - (String) The alert type of the detection rule.
* `alert_level` - (String) The alert severity level. Valid values: `1`, `2`, `3`, `4`, `5`.
* `alert_threshold_period` - (String) The alert threshold period.
* `alert_threshold_count` - (Int) The alert threshold count.
* `alert_threshold_group` - (String) The alert threshold fields as a JSON string array, for example `["alert_type","ip"]`.
* `alert_type_mapping` - (String) The alert type mapping of the detection rule.
* `alert_level_mapping` - (String) The alert level mapping of the detection rule.
* `alert_att_ck_mapping` - (String) The MITRE ATT&CK technique mapping of the detection rule.
* `schedule_max_retries` - (Int) The maximum number of retries of the scheduling task.
* `schedule_max_timeout` - (Int) The timeout of the scheduling task, in seconds.
* `detection_rule_template_id` - (String) The ID of the detection rule template the rule was created from.
* `detection_rule_template_version` - (String) The version of the detection rule template the rule was created from.
