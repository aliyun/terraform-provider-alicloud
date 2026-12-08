---
subcategory: "Serverless Workflow (FnF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fnf_schedules"
sidebar_current: "docs-alicloud-datasource-fnf-schedules"
description: |-
  Provides a list of Fnf Schedules to the user.
---

# alicloud_fnf_schedules

This data source provides the Fnf Schedules of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.105.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_fnf_schedules" "example" {
  flow_name  = "example_value"
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_fnf_schedule_id" {
  value = data.alicloud_fnf_schedules.example.schedules.0.id
}
```

## Argument Reference

The following arguments are supported:

* `flow_name` - (Required, String) The name of the flow bound to the time-based schedule you want to create.
* `ids` - (Optional, Computed, List) A list of Schedule IDs.
* `limit` - (Optional, Int, Available in v1.110.0+) The number of resource queries.
* `name_regex` - (Optional, String) A regex string to filter results by Schedule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Schedule names.
* `schedules` - A list of Fnf Schedules.

---

### `schedules`

The schedules supports the following attributes:

* `cron_expression` - (String) The CRON expression of the time-based schedule to be created.
* `description` - (String) The description of the time-based schedule to be created.
* `enable` - (Bool) Specifies whether to enable the time-based schedule you want to create.
* `id` - (String) The ID of the Schedule.
* `last_modified_time` - (String) The time when the time-based schedule was last updated.
* `payload` - (String) The trigger message of the time-based schedule to be created. It must be in JSON object format.
* `schedule_id` - (String) The ID of the time-based schedule.
* `schedule_name` - (String) The name of the time-based schedule to be created.
