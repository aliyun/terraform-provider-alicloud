---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_response_rule"
description: |-
  Provides an Alicloud Threat Detection Response Rule resource.
---

# alicloud_threat_detection_response_rule

Provides a Threat Detection Response Rule resource.

Automated response rules match alerts or events against structured trigger conditions and run the configured actions in order.

For information about Threat Detection Response Rule and how to use it, see [What is Response Rule](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-cloud-siem-2024-12-12-createresponserule).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The provider does not expose `RegionId` for this resource; the rule is created in the Threat Detection data centre of the account. The resource uses the same management-centre selection as `alicloud_threat_detection_detection_rule`: provider regions beginning with `cn-` (including `cn-hongkong`) use the China centre, and other regions use the international centre.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "tf_example"
}

resource "alicloud_threat_detection_response_rule" "default" {
  response_rule_name     = var.name
  response_rule_priority = 1
  response_trigger_type  = "event"
  response_action_type   = "doPlaybook"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "equals"
        right_value = "suspicious"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "block waf IP"
    playbook_uuid = "system_aliyun_waf_whole_process_book"
    dispose_param {
      period = "7d"
    }
  }

  response_rule_remark = var.name
}
```

### Multiple Condition Groups and Actions

Conditions can be grouped and combined with `AND` or `OR` at both levels: `logic` inside the `response_execution_condition` block combines the groups, and `logic` inside each `groups` block combines the conditions of that group. Actions are executed in the order they are declared.

```terraform
resource "alicloud_threat_detection_response_rule" "grouped" {
  response_rule_name     = "tf_example_grouped"
  response_rule_priority = 1
  response_trigger_type  = "event"
  response_action_type   = "doPlaybook"

  response_execution_condition {
    logic = "AND"
    groups {
      logic = "AND"
      conditions {
        left_value  = "threat_level"
        operator    = "inSet"
        right_value = "4,5"
      }
      conditions {
        left_value  = "alert_status"
        operator    = "notEquals"
        right_value = "3"
      }
    }
    groups {
      logic = "OR"
      conditions {
        left_value  = "product_code"
        operator    = "equals"
        right_value = "alibaba_cloud_sas"
      }
    }
  }

  response_action_config {
    action_type   = "doPlaybook"
    playbook_name = "block waf IP"
    playbook_uuid = "system_aliyun_waf_whole_process_book"
    entity_type   = "template-ip"
    dispose_param {
      period = "7d"
    }
    priority = 1
  }

  response_action_config {
    action_type  = "changeEventStatus"
    event_status = 10
    priority     = 2
  }
}
```

## Argument Reference

The following arguments are supported:

* `response_rule_name` - (Required, String) The name of the response rule.
* `response_rule_priority` - (Required, Int) The execution priority of the response rule. Valid values: `0` or greater; for example, `1`.
* `response_execution_condition` - (Required, List) The trigger condition of the response rule. Exactly one block is supported. See [`response_execution_condition`](#response_execution_condition) below.
  When a rule read from the service carries additional JSON members that the schema does not model (for example in a condition or action object), configuration updates keep them unchanged at the same position. A rule stored as a flat condition array (the form used by preset rules) reads back through this block, and configuration updates keep that flat form and its unmodeled members; if the configured condition can no longer be expressed as a flat array while the stored document carries unmodeled members, the update fails with an explicit error instead of rewriting the rule.
* `response_action_type` - (Required, String) The action type of the response rule. Valid values: `doPlaybook`, `changeEventStatus`, `changeThreatLevel`, `addEventTag`, `deleteEventTag` and `alertWhitelist`. See [`response_action_config`](#response_action_config) below for the action-specific fields.
* `response_trigger_type` - (Required, String) The trigger type of the response rule. Valid values: `event`, `event_update` and `alert`.
* `response_action_config` - (Required, List) The actions of the response rule. At least one block is required; multiple actions are executed in the declared order. See [`response_action_config`](#response_action_config) below.
* `response_rule_remark` - (Optional, Computed, String) The remark of the response rule. When omitted, the remark stored on the rule is kept and configuration updates do not clear it. An explicitly configured value, including an empty string, is sent to the API as is; the API stores an explicitly configured empty string as an empty remark, which clears a previously stored remark.
* `response_rule_status` - (Optional, Computed, Int) The status of the response rule. Valid values: `0` (disabled) and `100` (enabled). The parameter is only accepted by the update API; a value configured at creation is applied by a follow-up update. When omitted, a create keeps the status assigned by the service, later configuration updates keep the previously observed status, and a rule disabled outside Terraform stays disabled. Configuration updates do not change the rule status; an explicitly configured status change is applied by a separate status-only update.

---

### `response_execution_condition`

* `logic` - (Optional, String) The logical operator combining the condition groups. Valid values: `AND` and `OR`. Defaults to `AND`.
* `groups` - (Required, List) The condition groups. At least one block is required. See [`groups`](#response_execution_condition-groups) below.

---

### `response_execution_condition-groups`

* `conditions` - (List) The conditions of the group. Configure at least one block, a non-empty `nested_groups` value, or both. See [`conditions`](#response_execution_condition-groups-conditions) below.
* `logic` - (Optional, String) The logical operator combining the conditions inside the group. Valid values: `AND` and `OR`. Defaults to `AND`.
* `nested_groups` - (Optional, String) Additional condition groups nested inside this group, as a JSON array of group objects with the same `logic` and `conditions` shape. The service accepts deeper nesting than the two structured levels (`groups` and their `conditions`) exposed by the user guide; use this argument only for such structures. The nested groups are appended to the group's `conditions` array after the simple conditions when the request is serialized, and a rule created outside Terraform with deeper nesting reads back through this argument without loss. The provider keeps the configured JSON text in state and treats semantically equal JSON documents (same document, different whitespace or key order) as unchanged, so any valid JSON formatting is accepted. An empty or whitespace-only value is invalid; omit the argument to remove nested groups.

---

### `response_execution_condition-groups-conditions`

* `left_value` - (Required, String) The name of the field checked by the condition. The field is stored as the `left.value` member of the condition. The supported fields depend on the trigger type; they can be listed with the `ListResponseRuleFields` API. For example, `threat_level`, `alert_status`, `product_code` and `incident_type`.
* `operator` - (Required, String) The comparison operator, stored as the `operator` member of the condition. Valid values: `equals`, `notEquals`, `containsString`, `notContainsString`, `inSet`, `notInSet`, `isEmpty`, `notEmpty`, `regexpMatches`, `notRegexpMatches`, `inDataset`, `notInDataset`, `inIpDataset`, `notInIpDataset`, `inCidr`, `notInCidr`, `gt`, `gte`, `lt`, `lte`, `allContainsString`, `allEndsWith`, `allEquals`, `allNotContainsString`, `allNotEndsWith`, `allNotEquals`, `allNotStartsWith`, `allStartsWith`, `anyContainsString`, `anyEndsWith`, `anyEquals`, `anyNotContainsString`, `anyNotEndsWith`, `anyNotEquals`, `anyNotStartsWith` and `anyStartsWith`.
* `right_value` - (Optional, String) The value compared against the field, stored as the `right.value` member of the condition. Required for every operator except `isEmpty` and `notEmpty`, which take no right value; for those operators, omit `right_value` entirely rather than configuring an empty string. Multiple values for the set operators (`inSet`, `notInSet`, `inDataset`, `notInDataset`, `inIpDataset`, `notInIpDataset`) are comma separated, for example `4,5`.

---

### `response_action_config`

The `actionType` member of each action is `action_type`. The remaining members are written only when the corresponding argument is set:

* `action_type` - (Required, String) The type of the action, stored as `actionType`. Valid values: `doPlaybook`, `changeEventStatus`, `changeThreatLevel`, `addEventTag`, `deleteEventTag` and `alertWhitelist`.
* `playbook_name` - (Optional, String) The display name of the playbook, stored as `playbookName`. Used by a `doPlaybook` action.
* `playbook_uuid` - (Optional, String) The UUID of the playbook, stored as `playbookUuid`. Required for a `doPlaybook` action.
* `entity_type` - (Optional, String) The entity template the playbook operates on, stored as `entityType`; for example `template-ip`, `template-alert` or `template-incident` as stored on the service rules.
* `dispose_param` - (List) The disposal parameters of a `doPlaybook` action, stored as `disposeParam`. At most one block is supported. See [`dispose_param`](#response_action_config-dispose_param) below.
* `priority` - (Optional, Int) The execution order of the action, stored as `priority`.
* `event_status` - (Optional, Int) The target event status, stored as `eventStatus`. Required for a `changeEventStatus` action. The service rules returned by `ListResponseRules` use `10` for the processed status.
* `threat_level` - (Optional, String) The target threat level, stored as `threatLevel`. Required for a `changeThreatLevel` action.

The provider validates the fields required by each action type but does not add local trigger/action combination restrictions. The service validates the combination when the rule is written. In particular, `changeThreatLevel` is supported with `response_trigger_type = "alert"`, and `alertWhitelist` is supported with `response_trigger_type = "event"` or `"event_update"`.

The published API reference documents the `doPlaybook` example fields (`playbookName`, `playbookUuid` and `disposeParam`) and the service stores `response_action_config` verbatim; the other action types accept the action type and common optional fields listed above. Configure the documented or observed fields for the action type in use.

---

### `response_action_config-dispose_param`

* `period` - (Optional, String) The validity period of the disposal action, stored as `disposeParam.period`; for example `7d`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource, which is the `ResponseRuleId`.
* `response_rule_type` - (String) The type of the response rule. Valid values: `preset` and `custom`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Response Rule.
* `update` - (Defaults to 5 mins) Used when update the Response Rule.
* `delete` - (Defaults to 5 mins) Used when delete the Response Rule.

## Import

Threat Detection Response Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_threat_detection_response_rule.example <id>
```
