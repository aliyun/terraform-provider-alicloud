---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_response_rules"
description: |-
  Provides a list of Threat Detection Response Rule owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_response_rules

This data source provides Threat Detection Response Rule available to the user.[What is Response Rule](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-cloud-siem-2024-12-12-createresponserule)

-> **NOTE:** Available since v2.8.0.

## Example Usage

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
}

data "alicloud_threat_detection_response_rules" "default" {
  ids        = ["${alicloud_threat_detection_response_rule.default.id}"]
  name_regex = alicloud_threat_detection_response_rule.default.response_rule_name
}

output "alicloud_threat_detection_response_rule_example_id" {
  value = data.alicloud_threat_detection_response_rules.default.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Response Rule IDs used to filter the results on the provider side. When omitted or empty, no ID filter is applied. The attribute is also an output holding the IDs of the matched rules.
* `name_regex` - (Optional, String) A regex string to filter results by rule name on the provider side, after all pages have been read.
* `response_rule_name` - (Optional, String) The exact rule name passed to the list API.
* `response_rule_type` - (Optional, String) The rule type passed to the list API. Valid values: `preset` and `custom`.
* `response_rule_status` - (Optional, Int) The rule status passed to the list API. Valid values: `0` and `100`.
* `response_action_type` - (Optional, String) The action type passed to the list API. Valid values: `doPlaybook`, `changeEventStatus`, `changeThreatLevel`, `addEventTag`, `deleteEventTag` and `alertWhitelist`.
* `response_trigger_type` - (Optional, String) The trigger type passed to the list API. Valid values: `event`, `event_update` and `alert`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Response Rule IDs.
* `names` - (List) A list of Response Rule names.
* `total_count` - (Int) The number of rules returned by the list API before the provider-side `ids` and `name_regex` filters are applied.
* `rules` - A list of Response Rule Entries. See [`rules`](#rules) below. String fields returned by the API as empty strings remain empty strings in this list, including `response_rule_name`, consistent with `names`.

---

### `rules`

The rules supports the following attributes:

* `id` - (String) The ID of the response rule.
* `response_rule_id` - (String) The ID of the response rule.
* `response_rule_name` - (String) The name of the response rule.
* `response_rule_priority` - (Int) The execution priority of the response rule.
* `response_execution_condition` - (String) The trigger condition of the response rule as the JSON string returned by the list API. The document has the same structure as the `response_execution_condition` argument of `alicloud_threat_detection_response_rule`: a root object with `logic` and `conditions`, whose groups and conditions are serialized as JSON objects, or a flat condition array for preset rules.
* `response_action_type` - (String) The action type of the response rule.
* `response_trigger_type` - (String) The trigger type of the response rule.
* `response_action_config` - (String) The action configuration of the response rule as the JSON string returned by the list API.
* `response_rule_status` - (Int) The status of the response rule.
* `response_rule_type` - (String) The type of the response rule.
* `response_rule_remark` - (String) The remark of the response rule.
