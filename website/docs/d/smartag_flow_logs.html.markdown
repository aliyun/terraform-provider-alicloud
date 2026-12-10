---
subcategory: "Smart Access Gateway (Smartag)"
layout: "alicloud"
page_title: "Alicloud: alicloud_smartag_flow_logs"
sidebar_current: "docs-alicloud-datasource-smartag-flow-logs"
description: |-
  Provides a list of Smartag Flow Logs to the user.
---

# alicloud_smartag_flow_logs

This data source provides the Smartag Flow Logs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.168.0+

## Example Usage

Basic Usage

```terraform
data "alicloud_smartag_flow_logs" "ids" {
  ids = ["example_id"]
}
output "smartag_flow_log_id_1" {
  value = data.alicloud_smartag_flow_logs.ids.logs.0.id
}

data "alicloud_smartag_flow_logs" "nameRegex" {
  name_regex = "^my-FlowLog"
}
output "smartag_flow_log_id_2" {
  value = data.alicloud_smartag_flow_logs.nameRegex.logs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of the flow log.
* `ids` - (Optional, Computed, List)  A list of Flow Log IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Flow Log name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the flow log. Valid values:  `Active`, `Inactive`. `Inactive`: The flow log is disabled.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Flow Log names.
* `logs` - A list of Smartag Flow Logs.

---

### `logs`

The logs supports the following attributes:

* `active_aging` - (Int) The time interval at which log data of active connections is collected. Valid values: `60` to `6000`. Default value: `300`. Unit: second.
* `description` - (String) The description of the flow log.
* `flow_log_id` - (String) The ID of the flow log.
* `flow_log_name` - (String) The name of the flow log.
* `id` - (String) The ID of the Flow Log.
* `inactive_aging` - (Int) The time interval at which log data of inactive connections is connected. Valid values: `10` to `600`. Default value: `15`. Unit: second.
* `logstore_name` - (String) The name of the Log Service Logstore.
* `netflow_server_ip` - (String) The IP address of the NetFlow collector where the flow log is stored.
* `netflow_server_port` - (Int) The port of the NetFlow collector. Default value: `9995`.
* `netflow_version` - (String) The NetFlow version. Default value: `V9`.
* `output_type` - (String) The location where the flow log is stored. Valid values:  `sls`: The flow log is stored in Log Service. netflow: The flow log is stored on a NetFlow collector. all: The flow log is stored both in Log Service and on a NetFlow collector.
* `project_name` - (String) The name of the Log Service project.
* `resource_group_id` - (String) The ID of the resource group.
* `sls_region_id` - (String) The ID of the region where Log Service is deployed.
* `status` - (String) The status of the flow log. Valid values:  `Active`: The flow log is enabled. `Inactive`: The flow log is disabled.
* `total_sag_num` - (Int) The number of Smart Access gateway (SAG) instances with which the flow log is associated.
