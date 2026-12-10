---
subcategory: "Event Bridge"
layout: "alicloud"
page_title: "Alicloud: alicloud_event_bridge_rules"
sidebar_current: "docs-alicloud-datasource-event-bridge-rules"
description: |-
  Provides a list of Event Bridge Rules to the user.
---

# alicloud_event_bridge_rules

This data source provides the Event Bridge Rules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.129.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_event_bridge_rules" "example" {
  event_bus_name = "example_value"
  ids            = ["example_value"]
  name_regex     = "the_resource_name"
}

output "first_event_bridge_rule_id" {
  value = data.alicloud_event_bridge_rules.example.rules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `event_bus_name` - (Required, String) The name of event bus.
* `ids` - (Optional, Computed, List)  A list of Rule IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `rule_name_prefix` - (Optional, String) The rule name prefix.
* `status` - (Optional, String) Rule status, either Enable or Disable. Valid values: `DISABLE`, `ENABLE`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Rule names.
* `rules` - A list of Event Bridge Rules.

---

### `rules`

The rules supports the following attributes:

* `description` - (String) The description of rule.
* `event_bus_name` - (String) The name of event bus.
* `filter_pattern` - (String) The pattern to match interested events.
* `id` - (String) The ID of the Rule.
* `rule_name` - (String) The name of rule.
* `status` - (String) Rule status, either Enable or Disable.
* `targets` - The target for rule.

---

### `rules-targets`

The targets supports the following attributes:

* `endpoint` - (String) The endpoint.
* `target_id` - (String) The id of target.
* `type` - (String) The type of target.
