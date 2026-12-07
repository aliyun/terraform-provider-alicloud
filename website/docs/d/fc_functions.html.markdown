---
subcategory: "Function Compute Service (FC)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fc_functions"
sidebar_current: "docs-alicloud-datasource-fc-functions"
description: |-
    Provides a list of FC functions to the user.
---

# alicloud_fc_functions

This data source provides the Function Compute functions of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.17.0.

## Example Usage

```terraform
data "alicloud_fc_functions" "functions_ds" {
  service_name = "sample_service"
  name_regex   = "sample_fc_function"
}

output "first_fc_function_name" {
  value = "${data.alicloud_fc_functions.functions_ds.functions.0.name}"
}
```

## Argument Reference

The following arguments are supported:

* `service_name` - (Required, String) Name of the service that contains the functions to find.
* `name_regex` - (Optional, String) A regex string to filter results by function name.
* `ids` (Optional, Computed, List, Available in 1.53.0+) - A list of functions ids.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of functions ids.
* `names` - (List) A list of functions names.
* `functions` - A list of functions.

---

### `functions`

The functions supports the following attributes:

* `id` - (String) Function ID.
* `name` - (String) Function name.
* `description` - (String) Function description.
* `runtime` - (String) Function runtime. The list of possible values is [available here](https://www.alibabacloud.com/help/doc-detail/52077.htm).
* `handler` - (String) Function [entry point](https://www.alibabacloud.com/help/doc-detail/62213.htm) in the code.
* `timeout` - (Int) Maximum amount of time the function can run in seconds.
* `memory_size` - (Int) Amount of memory in MB the function can use at runtime.
* `code_size` - (Int) Function code size in bytes.
* `code_checksum` - (String) Checksum (crc64) of the function code.
* `creation_time` - (String) Function creation time.
* `last_modification_time` - (String) Function last modification time.
* `environment_variables` -  (Map) A map that defines environment variables for the function.
* `initializer` - (String) The entry point of the function's [initialization](https://www.alibabacloud.com/help/doc-detail/157704.htm).
* `initialization_timeout` - (Int) The maximum length of time, in seconds, that the function's initialization should be run for.
* `instance_type` - (String) The instance type of the function.
* `instance_concurrency` - (Int) The maximum number of requests can be executed concurrently within the single function instance.
* `ca_port` - (Int) The port that the function listen to, only valid for [custom runtime](https://www.alibabacloud.com/help/doc-detail/132044.htm) and [custom container runtime](https://www.alibabacloud.com/help/doc-detail/179368.htm).
* `custom_container_config` - (Optional) The configuration for custom container runtime, at most 1 item. The data source Read backfills this block from the server response when the function uses a custom container;.

---

### `functions-custom_container_config`

The custom_container_config supports the following attributes:

* `image` - (String) The container image address.
* `command` - (String) The entry point of the container, which specifies the actual command run by the container.
* `args` - (String) The args field specifies the arguments passed to the command.
