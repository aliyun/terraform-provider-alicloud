---
subcategory: "Threat Detection"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_honey_pots"
sidebar_current: "docs-alicloud-datasource-threat-detection-honey-pots"
description: |-
  Provides a list of Threat Detection Honey Pot owned by an Alibaba Cloud account.
---

# alicloud_threat_detection_honey_pots

This data source provides Threat Detection Honey Pot available to the user.[What is Honey Pot](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-sas-2018-12-03-createhoneypot)

-> **NOTE:** Available since v1.195.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_threat_detection_honey_pots" "default" {
  ids           = ["xxxx"]
  honeypot_name = "tf-example"
  node_id       = "a44e1ab3-6945-444c-889d-5bacee7056e8"
}

output "alicloud_threat_detection_honey_pot_example_id" {
  value = data.alicloud_threat_detection_honey_pots.default.pots.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Honey Pot IDs.
* `honeypot_id` - (Optional, String) Honeypot ID.
* `honeypot_name` - (Optional, String) Honeypot custom name.
* `name_regex` - (Optional, String) A regex string to filter results by honey pot name.
* `node_id` - (Optional, String) The ID of the honeypot management node.
* `node_name` - (Optional, String) The name of the honeypot management node.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Honey Pot IDs.
* `pots` - A list of Honey Pot Entries.

---

### `pots`

The pots supports the following attributes:

* `id` - (String) Honeypot ID. The value is the same as `honeypot_id`.
* `honeypot_id` - (String) Honeypot ID.
* `honeypot_image_id` - (String) The image ID of the honeypot.
* `honeypot_image_name` - (String) Honeypot mirror name.
* `honeypot_name` - (String) Honeypot custom name.
* `node_id` - (String) The ID of the honeypot management node.
* `preset_id` - (String) The custom parameter ID of honeypot.
* `state` - (List) Honeypot status.
* `status` - (String) The status of the resource
