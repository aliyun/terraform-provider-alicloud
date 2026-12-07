---
subcategory: "Application Real-Time Monitoring Service (ARMS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_arms_alert_contact_groups"
sidebar_current: "docs-alicloud-datasource-arms-alert-contact-groups"
description: |-
  Provides a list of Arms Alert Contact Groups to the user.
---

# alicloud_arms_alert_contact_groups

This data source provides the Arms Alert Contact Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.131.0.

## Example Usage

Basic Usage

```terraform

data "alicloud_arms_alert_contact_groups" "nameRegex" {
  name_regex = "^my-AlertContactGroup"
}
output "arms_alert_contact_group_id" {
  value = data.alicloud_arms_alert_contact_groups.nameRegex.groups.0.id
}

```

## Argument Reference

The following arguments are supported:

* `alert_contact_group_name` - (Optional, String) The name of the resource.
* `contact_id` - (Optional, String) The contact id.
* `contact_name` - (Optional, String) The contact name.
* `ids` - (Optional, Computed, List)  A list of Alert Contact Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Alert Contact Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Alert Contact Group names.
* `groups` - A list of Arms Alert Contact Groups.

---

### `groups`

The groups supports the following attributes:

* `alert_contact_group_id` - (String) The first ID of the resource.
* `alert_contact_group_name` - (String) The name of the resource.
* `contact_ids` - (List) contact ids.
* `create_time` - (String) The creation time of the resource.
* `id` - (String) The ID of the Alert Contact Group.
