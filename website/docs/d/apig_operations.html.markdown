---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_operations"
description: |-
  Provides a Alicloud APIG Operations data source.
---

# alicloud_apig_operations

Provides a list of operations (HttpApiOperation) that belong to an APIG HTTP API.

For information about APIG Operation and how to use it, see [What is Operation](https://next.api.aliyun.com/api/APIG/2024-03-27/ListHttpApiOperations).

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = var.name
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/example"
}

resource "alicloud_apig_operation" "default" {
  http_api_id    = alicloud_apig_http_api.default.id
  operation_name = var.name
  method         = "GET"
  path           = "/example"
}

data "alicloud_apig_operations" "default" {
  http_api_id = alicloud_apig_http_api.default.id
  method      = "GET"
  name_like   = var.name
}
```

## Argument Reference

The following arguments are supported:

* `http_api_id` - (Required, String) The ID of the HTTP API whose operations are listed.
* `method` - (Optional, String) Filter results by HTTP method, for example `GET`. Valid values: `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `PATCH`, `TRACE` and `CONNECT`.
* `name` - (Optional, String) Filter results by exact operation name, sent to the server as the `name` filter.
* `name_like` - (Optional, String) Filter results by operation name prefix, sent to the server as the `nameLike` filter.
* `path_like` - (Optional, String) Filter results by operation path prefix, sent to the server as the `pathLike` filter.
* `ids` - (Optional, Computed, List) A list of operation IDs in the format `<http_api_id>:<operation_id>` to keep. When omitted, the IDs of every matching operation are returned; when set, the result is intersected with the listed IDs.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the filters and the returned operation IDs.
* `ids` - (List) A list of operation IDs in the format `<http_api_id>:<operation_id>` that match the configured filters.
* `operations` - (List) A list of operations that match the configured filters. See [`operations`](#operations) below.

---

### `operations`

The `operations` supports the following:

* `id` - (String) The ID of the operation, in the format `<http_api_id>:<operation_id>`.
* `http_api_id` - (String) The ID of the HTTP API that the operation belongs to.
* `operation_id` - (String) The ID of the operation.
* `operation_name` - (String) The name of the operation.
* `method` - (String) The HTTP method of the operation.
* `path` - (String) The path of the operation.
* `description` - (String) The description of the operation.
* `create_time` - (Int) The creation timestamp of the operation, in milliseconds.
