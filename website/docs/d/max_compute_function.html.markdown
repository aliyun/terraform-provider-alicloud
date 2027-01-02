---
subcategory: "MaxCompute"
layout: "alicloud"
page_title: "Alicloud: alicloud_max_compute_function"
description: |-
  Provides information about an Alibaba Cloud MaxCompute function.
---

# alicloud_max_compute_function

The `alicloud_max_compute_function` data source reads the metadata of an existing MaxCompute function by its project name and function name. This data source is read-only: it does not create, update, or delete functions.

For information about the API and its fields, see [GetFunctionInfo](https://next.api.alibabacloud.com/document/MaxCompute/2022-01-04/GetFunctionInfo).

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "project_name" {
  description = "The name of the MaxCompute project that contains the function."
  type        = string
  nullable    = false
}

variable "function_name" {
  description = "The name of the existing MaxCompute function."
  type        = string
  nullable    = false
}

data "alicloud_max_compute_function" "example" {
  project_name  = var.project_name
  function_name = var.function_name
}

output "function_owner" {
  value = data.alicloud_max_compute_function.example.owner
}

output "function_create_time" {
  value = data.alicloud_max_compute_function.example.create_time
}
```

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, String) The name of the MaxCompute project that contains the function. This is the `projectName` path parameter of the GetFunctionInfo API.
* `function_name` - (Required, String) The name of the MaxCompute function. This is the `functionName` path parameter of the GetFunctionInfo API.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (Read-Only, String) The ID of the data source, in the format `<project_name>:<function_name>`.
* `owner` - (Read-Only, String) The Alibaba Cloud account ID of the function owner.
* `schema` - (Read-Only, String) The name of the Schema to which the function belongs.
* `create_time` - (Read-Only, String) The creation time of the function in UTC, in RFC3339 format with millisecond precision, for example `2027-01-01T09:08:19.000Z`.
* `class` - (Read-Only, String) The class path that implements the function.
* `resources` - (Read-Only, String) The full names of the resources referenced by the function, returned as a string, for example `[example_project.example_schema.example.jar]`.
