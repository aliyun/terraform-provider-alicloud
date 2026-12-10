---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_monitor_groups"
sidebar_current: "docs-alicloud-datasource-cms-monitor-groups"
description: |-
  Provides a list of Cms Monitor Groups to the user.
---

# alicloud_cms_monitor_groups

This data source provides the Cms Monitor Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.113.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_cms_monitor_groups" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_cms_monitor_group_id" {
  value = data.alicloud_cms_monitor_groups.example.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `dynamic_tag_rule_id` - (Optional, String) The ID of the tag rule.
* `ids` - (Optional, Computed, List)  A list of Monitor Group IDs.
* `include_template_history` - (Optional, Bool) The include template history.
* `keyword` - (Optional, String) The keyword to be matched.
* `monitor_group_name` - (Optional, String) The name of the application group.
* `name_regex` - (Optional, String) A regex string to filter results by Monitor Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `select_contact_groups` - (Optional, Bool) The select contact groups.
* `tags` - (Optional, Map) A mapping of tags to filter the Cms Monitor Group.
* `type` - (Optional, String) The type of the application group. Valid values: `custom`, `ehpc_cluster`, `kubernetes`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Monitor Group names.
* `groups` - A list of Cms Monitor Groups.

---

### `groups`

The groups supports the following attributes:

* `bind_url` - (String) The URL of the Kubernetes cluster from which the application group is synchronized.
* `contact_groups` - (List) The list of  alert groups that receive alert notifications for the application group.
* `dynamic_tag_rule_id` - (String) The ID of the tag rule.
* `gmt_create` - (Int) The time when the application group was created.
* `gmt_modified` - (Int) The time when the application group was modified.
* `group_id` - (String) The ID of the application group.
* `id` - (String) The ID of the Monitor Group.
* `monitor_group_name` - (String) The name of the application group.
* `service_id` - (String) The ID of the Alibaba Cloud service.
* `tags` - (Map) A map of tags assigned to the Cms Monitor Group.
* `template_ids` - (List) The alert templates applied to the application group.
* `type` - (String) The type of the application group.
