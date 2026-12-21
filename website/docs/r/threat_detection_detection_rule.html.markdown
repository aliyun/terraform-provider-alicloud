---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_detection_rule"
description: |-
  Provides a Threat Detection Detection Rule resource.
---

# alicloud_threat_detection_detection_rule

Provides a Threat Detection detection rule resource. The rule is created from a detection rule template and manages the rule metadata and alert settings that the service returns.

For information about Threat Detection and how to use it, see [What is Threat Detection](https://www.alibabacloud.com/help/en/security-center/user-guide/detection-rules).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** Rules are created `disabled`. The provider then applies a non-disabled `detection_rule_status` with a follow-up update. When an `enabled` or `testing` rule is modified, the provider disables it, applies the changes and restores the desired status. If `detection_rule_status` is omitted during modification, the status from before the update is preserved. After a failed modification of a previously `enabled` or `testing` rule that must remain non-disabled, the provider makes a bounded attempt to restore the status from before the update and reports any compensation failure with the original error. Deleting an `enabled` or `testing` rule also disables it first. Intermediate states are retained if a later step or compensation fails.

-> **NOTE:** The `apt_shell_execution` template has rejected enable transitions in service testing. If a template rejects enabling, the provider retains the created rule ID and actual `disabled` state; use a template that supports enabled rules.

-> **NOTE:** The rule body (SQL expression, log schema and ATT&CK fields) is inherited from the template referenced by `detection_rule_template_id` and `detection_rule_template_version`. Before an update, the resource preserves additional rule-body fields returned by the service. Removing `alert_type`, `alert_level`, `schedule_max_retries` or `schedule_max_timeout` retains the current value. Removing `alert_type_mapping`, `alert_level_mapping` or `alert_att_ck_mapping` explicitly clears that mapping. Other removable optional fields, such as `detection_rule_description`, may read back as an omitted field or JSON `null`.

-> **NOTE:** If a Create request fails with an unknown outcome, the provider does not adopt a listed rule based on its name or template. Inspect `ListDetectionRules`, then import the exact ID created by the request or delete that rule before retrying.

-> **NOTE:** The service serves the China mainland data management center `cn-hangzhou` and the international data management center `ap-southeast-1`. The provider selects the management center from the provider region: a region starting with `cn-` uses `cn-hangzhou`, any other region uses `ap-southeast-1`.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_threat_detection_detection_rule" "default" {
  detection_rule_name             = var.name
  detection_rule_description      = "Detect local system group discovery"
  detection_rule_template_id      = "apt_shell_execution"
  detection_rule_template_version = "v1.0.0"
  detection_rule_status           = "disabled"
  alert_type                      = "WebShell"
  alert_level                     = "4"
  alert_threshold_period          = "5m"
  alert_threshold_count           = 10
  alert_threshold_group           = "[\"alert_type\",\"ip\"]"
  alert_type_mapping              = "process_anomaly"
  alert_level_mapping             = "4"
  alert_att_ck_mapping            = "T1083"
}
```

## Argument Reference

The following arguments are supported:

* `detection_rule_name` - (Required, String) The name of the detection rule. The name is up to 128 characters long.
* `detection_rule_description` - (Optional, String) The description of the detection rule. The description is up to 2000 characters long and must be non-empty when configured. Removing this argument explicitly clears the description.
* `detection_rule_type` - (Optional, Computed, String) The type of the detection rule. Only `custom` is supported because rules are created from a custom rule template. Defaults to `custom`.
* `detection_rule_status` - (Optional, Computed, String) The status of the detection rule. Valid values: `enabled`, `disabled`, `testing`. Rules are created `disabled` before the desired status is applied. `enabled` or `testing` rules are disabled for modification and restored afterward. Omitting this argument during modification preserves the status from before the update.
* `detection_expression_type` - (Optional, Computed, String) The expression type of the detection rule. Valid values: `sql`, `playbook`, `graphical`. The value is inherited from the rule template when omitted.
* `alert_type` - (Optional, Computed, String) The alert type of the detection rule, for example `WebShell`. It must be non-empty when configured. Removing this argument retains the current service value.
* `alert_level` - (Optional, Computed, String) The alert severity level. Valid values: `1` (informational), `2` (low), `3` (medium), `4` (high), `5` (critical). Removing this argument retains the current service value.
* `alert_threshold_period` - (Required, String) The alert threshold period, for example `5m`.
* `alert_threshold_count` - (Optional, Computed, Int) The alert threshold count. The value is inherited from the rule template when available; otherwise it may be absent from read results.
* `alert_threshold_group` - (Optional, Computed, String) The alert threshold fields as a JSON string array, for example `["alert_type","ip"]`. The value is inherited from the rule template when available; otherwise it may be absent from read results. It must be non-empty when configured.
* `alert_type_mapping` - (Optional, String) The alert type mapping of the detection rule, for example `process_anomaly`. It must be non-empty when configured. Removing this argument clears the mapping.
* `alert_level_mapping` - (Optional, String) The alert level mapping of the detection rule, for example `4`. It must be non-empty when configured. Removing this argument clears the mapping.
* `alert_att_ck_mapping` - (Optional, String) The MITRE ATT&CK technique mapping of the detection rule, for example `T1083`. It must be non-empty when configured. Removing this argument clears the mapping.
* `schedule_max_retries` - (Optional, Computed, Int) The maximum number of retries of the scheduling task. Valid values: `1` to `100`. The service does not support clearing this field. Removing this argument retains the current service value.
* `schedule_max_timeout` - (Optional, Computed, Int) The timeout of the scheduling task, in seconds. Valid values: `60` to `1800`. The service does not support clearing this field. Removing this argument retains the current service value.
* `detection_rule_template_id` - (Required, ForceNew, String) The ID of the detection rule template the rule is created from, for example `apt_shell_execution`. Changing this argument creates a new rule.
* `detection_rule_template_version` - (Required, ForceNew, String) The version of the detection rule template, for example `v1.0.0`. Changing this argument creates a new rule.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the detection rule.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the detection rule.
* `update` - (Defaults to 5 mins) Used when updating the detection rule.
* `delete` - (Defaults to 5 mins) Used when deleting the detection rule.

## Import

Threat Detection detection rules can be imported using the ID, e.g.

```shell
$ terraform import alicloud_threat_detection_detection_rule.example <id>
```
