---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_data_flows"
sidebar_current: "docs-alicloud-datasource-nas-data-flows"
description: |-
  Provides a list of Nas Data Flows to the user.
---

# alicloud_nas_data_flows

This data source provides the Nas Data Flows of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.153.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_nas_data_flows" "ids" {
  file_system_id = "example_value"
  ids            = ["example_value-1", "example_value-2"]
}
output "nas_data_flow_id_1" {
  value = data.alicloud_nas_data_flows.ids.flows.0.id
}

data "alicloud_nas_data_flows" "status" {
  file_system_id = "example_value"
  status         = "Running"
}
output "nas_data_flow_id_2" {
  value = data.alicloud_nas_data_flows.status.flows.0.id
}

```

## Argument Reference

The following arguments are supported:

* `file_system_id` - (Required, String) The ID of the file system.
* `ids` - (Optional, Computed, List)  A list of Data Flow IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the Data flow. Including: `Starting`, `Running`, `Updating`, `Deleting`, `Stopping`, `Stopped`, `Misconfigured`. Valid values: `Starting`, `Running`, `Stopped`, `Updating`, `Deleting`, `Stopping`, `Misconfigured`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `flows` - A list of Nas Data Flows.

---

### `flows`

The flows supports the following attributes:

* `create_time` - (String) The time when Fileset was created. Executing the ISO8601 standard means that the return format is: 'yyyy-MM-ddTHH:mm:ssZ'.
* `data_flow_id` - (String) The ID of the Data Flow.
* `description` - (String) The Description of data flow.
* `error_message` - (String) Error message.
* `file_system_id` - (String) The ID of the file system.
* `file_system_path` - (String) The path of Fileset in the CPFS file system.
* `fset_description` - (String) Description of automatic update.
* `fset_id` - (String) The ID of the Fileset.
* `id` - (String) The resource ID of the data flow. The value formats as `<file_system_id>:<data_flow_id>`.
* `source_security_type` - (String) The security protection type of the source storage.
* `source_storage` - (String) The access path of the source store. Format: `<storage type>://<path>`.
* `status` - (String) The status of the Data flow.
* `throughput` - (Int) The maximum transmission bandwidth of data flow, unit: `MB/s`.
