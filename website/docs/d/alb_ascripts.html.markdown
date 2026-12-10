---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_ascripts"
sidebar_current: "docs-alicloud-datasource-alb-ascripts"
description: |-
  Provides a list of Alb Ascript owned by an Alibaba Cloud account.
---

# alicloud_alb_ascripts

This data source provides Alb Ascript available to the user.

-> **NOTE:** Available since v1.195.0.

## Example Usage

```terraform
data "alicloud_alb_ascripts" "default" {
  ids          = ["${alicloud_alb_ascript.default.id}"]
  name_regex   = alicloud_alb_ascript.default.name
  ascript_name = "example"
  listener_id  = var.listenerId
}

output "alicloud_alb_ascript_example_id" {
  value = data.alicloud_alb_ascripts.default.ascripts.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List) A list of AScript IDs.
* `ascript_name` - (Optional, String) Script name.
* `listener_id` - (Optional, String) Listener ID of script attribution
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of AScript IDs.
* `names` - (List) A list of name of AScripts.
* `ascripts` - A list of AScript Entries.

---

### `ascripts`

The ascripts supports the following attributes:

* `id` - (String) The ID of the AScript.
* `ascript_id` - (String) Script identification.
* `ascript_name` - (String) Script name.
* `enabled` - (Bool) Whether scripts are enabled.
* `ext_attribute_enabled` - (Bool) Whether extension parameters are enabled.
* `ext_attributes` - Extended attribute list.
* `listener_id` - (String) Listener ID of script attribution.
* `load_balancer_id` - (String) The ID of the load balancer to which the listener belongs.
* `position` - (String) Script execution location.
* `script_content` - (String) Script content.
* `status` - (String) Script status.

---

### `ascripts-ext_attributes`

The ext_attributes supports the following attributes:

* `attribute_key` - (String) The key of the extended attribute.
* `attribute_value` - (String) The value of the extended attribute.
