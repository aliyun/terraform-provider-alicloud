---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_monitor_group_instanceses"
sidebar_current: "docs-alicloud-datasource-cms-monitor-group-instanceses"
description: |-
  Provides a list of Cms Monitor Group Instanceses to the user.
---

# alicloud_cms_monitor_group_instanceses

This data source provides the Cms Monitor Group Instanceses of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.115.0.

-> **NOTE:** This data source is the legacy alias of `alicloud_cms_monitor_group_instances` and shares the same implementation.

## Example Usage

Basic Usage

```terraform
resource "alicloud_cms_monitor_group" "example" {
  monitor_group_name = "tf-example-accmonitorgroup"
}

data "alicloud_cms_monitor_group_instanceses" "example" {
  ids = [alicloud_cms_monitor_group.example.id]
}

output "first_cms_monitor_group_instances" {
  value = data.alicloud_cms_monitor_group_instanceses.example.instances.0.instances
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Required, List) A list of Monitor Group Instances IDs.
* `keyword` - (Optional, String) The keyword.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `instances` - A list of Cms Monitor Group Instances.

---

### `instances`

The instances supports the following attributes:

* `instances` - Instance information added to the Cms Group.

---

### `instances-instances`

The instances supports the following attributes:

* `category` - (String) The category of instance.
* `instance_id` - (String) The id of instance.
* `instance_name` - (String) The name of instance.
* `region_id` - (String) The region id of instance.
