---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_honeypot_presets"
sidebar_current: "docs-alicloud-datasource-threat_detection-honeypot-presets"
description: |-
  Provides a list of Threat Detection Honeypot Preset owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_honeypot_presets

This data source provides Threat Detection Honeypot Preset available to the user.

-> **NOTE:** Available since v1.195.0.

## Example Usage

```terraform
data "alicloud_threat_detection_honeypot_presets" "default" {
  ids                 = ["${alicloud_threat_detection_honeypot_preset.default.id}"]
  honeypot_image_name = "shiro"
  node_id             = "example_value"
  preset_name         = "apiapec_example"
}

output "alicloud_threat_detection_honeypot_preset_example_id" {
  value = data.alicloud_threat_detection_honeypot_presets.default.presets.0.id
}
```

## Argument Reference

The following arguments are supported:

* `current_page` - (Optional, Int) The current page number.
* `honeypot_image_name` - (Optional, String) Honeypot mirror name
* `lang` - (Optional, String) The language.
* `node_id` - (Optional, String) Unique id of management node
* `node_name` - (Optional, String) The name of the management node.
* `preset_name` - (Optional, String) Honeypot template custom name
* `ids` - (Optional, Computed, List) A list of Honeypot Preset IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Honeypot Preset IDs.
* `presets` - A list of Honeypot Preset Entries.

---

### `presets`

The presets supports the following attributes:

* `honeypot_image_name` - (String) Honeypot mirror name.
* `honeypot_preset_id` - (String) Unique ID of honeypot Template.
* `meta` - Honeypot template custom parameters.
* `node_id` - (String) Unique id of management node.
* `preset_name` - (String) Honeypot template custom name.
* `id` - (String) The id of the Honeypot template.

---

### `presets-meta`

The meta supports the following attributes:

* `portrait_option` - (Bool) Social traceability.
* `burp` - (String) Burp counter.
* `trojan_git` - (String) Git countered.
