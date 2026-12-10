---
subcategory: "Simple Application Server"
layout: "alicloud"
page_title: "Alicloud: alicloud_simple_application_server_plans"
sidebar_current: "docs-alicloud-datasource-simple-application-server-plans"
description: |-
  Provides a list of Simple Application Server Plans to the user.
---

# alicloud_simple_application_server_plans

This data source provides the Simple Application Server Plans of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_simple_application_server_plans" "example" {
  memory    = 1
  bandwidth = 3
  disk_size = 40
  flow      = 6
  core      = 2
}
output "simple_application_server_plan_id_1" {
  value = data.alicloud_simple_application_server_plans.ids.plans.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Instance Plan IDs.
* `bandwidth` - (Optional, Int) The peak bandwidth. Unit: Mbit/s.
* `core` - (Optional, Int) The number of CPU cores.
* `disk_size` - (Optional, Int) The size of the enhanced SSD (ESSD). Unit: GB.
* `flow` - (Optional, Int) The monthly data transfer quota. Unit: GB.
* `memory` - (Optional, Float) The memory size. Unit: GB.
* `platform` - (Optional, String) Available in v1.161.0. The platform of Plan supported. Valid values: `Linux`, `Windows`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `plans` - A list of Simple Application Server Plans.

---

### `plans`

The plans supports the following attributes:

* `bandwidth` - (Int) The peak bandwidth. Unit: Mbit/s.
* `core` - (Int) The number of CPU cores.
* `disk_size` - (Int) The size of the enhanced SSD (ESSD). Unit: GB.
* `flow` - (Int) The monthly data transfer quota. Unit: GB.
* `id` - (String) The ID of the Instance Plan.
* `plan_id` - (String) The ID of the Instance Plan.
* `memory` - (Float) The memory size. Unit: GB.
* `support_platform` - (String, Available in v1.161.0) The platform of Plan supported.
