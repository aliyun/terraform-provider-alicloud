---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_flow_logs"
sidebar_current: "docs-alicloud-datasource-vpc-flow-logs"
description: |-
  Provides a list of Vpc Flow Logs to the user.
---

# alicloud_vpc_flow_logs

This data source provides the Vpc Flow Logs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.122.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_vpc_flow_logs" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_vpc_flow_log_id" {
  value = data.alicloud_vpc_flow_logs.example.logs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The Description of flow log.
* `flow_log_name` - (Optional, String) The flow log name.
* `ids` - (Optional, Computed, List)  A list of Flow Log IDs.
* `log_store_name` - (Optional, String) The log store name.
* `name_regex` - (Optional, String) A regex string to filter results by Flow Log name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `project_name` - (Optional, String) The project name.
* `resource_id` - (Optional, String) The resource id.
* `resource_type` - (Optional, String) The resource type. Valid values: `NetworkInterface`, `VPC`, `VSwitch`.
* `status` - (Optional, String) The status of  flow log. Valid values: `Active`, `Inactive`.
* `traffic_type` - (Optional, String) The traffic type. Valid values: `All`, `Allow`, `Drop`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Flow Log names.
* `logs` - A list of Vpc Flow Logs.

---

### `logs`

The logs supports the following attributes:

* `description` - (String) The Description of flow log.
* `flow_log_id` - (String) The flow log ID.
* `flow_log_name` - (String) The flow log name.
* `id` - (String) The ID of the Flow Log.
* `log_store_name` - (String) The log store name.
* `project_name` - (String) The project name.
* `resource_id` - (String) The resource id.
* `resource_type` - (String) The resource type.
* `status` - (String) The status of flow log.
* `traffic_type` - (String) The traffic type.
