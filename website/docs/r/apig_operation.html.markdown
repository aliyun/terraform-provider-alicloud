---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_operation"
description: |-
  Provides an Alicloud APIG Operation resource.
---

# alicloud_apig_operation

Provides an APIG Operation resource, which is an API operation (HttpApiOperation) of an APIG HTTP API.

For information about APIG Operation and how to use it, see [What is Operation](https://next.api.aliyun.com/api/APIG/2024-03-27/CreateHttpApiOperation).

-> **NOTE:** Available since v2.8.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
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
  description    = "example operation"
  mock = [
    {
      enable           = true
      response_code    = 200
      response_content = "{\"code\":200}"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

* `http_api_id` - (Required, ForceNew, String) The ID of the HTTP API that the operation belongs to.
* `operation_name` - (Required, String) The name of the operation.
* `method` - (Required, String) The HTTP method of the operation. Valid values: `GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `OPTIONS`, `PATCH`, `TRACE` and `CONNECT`.
* `path` - (Required, String) The path of the operation. The length is 1 to 2048 characters.
* `description` - (Optional, String) The description of the operation. The length is 1 to 2000 characters. Omit it to leave the description unset; an empty string is not allowed.
* `mock` - (Optional, List) The mock configuration of the operation. It takes effect only when the HTTP API publication scenario is `Mock`; this resource does not manage the publication scenario. Must contain exactly one element when set; all of its attributes are required. See [`mock`](#mock) below. Removing the `mock` block clears the mock configuration on the server; set `enable = false` in the block to keep the block while disabling mocking.

---

### `mock`

The `mock` supports the following:

* `enable` - (Required, Bool) Whether to enable mock.
* `response_code` - (Required, Int) The mock response status code.
* `response_content` - (Required, String) The mock response content.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the operation, in the format `<http_api_id>:<operation_id>`.
* `operation_id` - (String) The ID of the operation.
* `create_time` - (Int) The creation timestamp of the operation, in milliseconds.
* `region_id` - (String) The region ID of the operation.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Operation.
* `read` - (Defaults to 5 mins) Used when read the Operation.
* `update` - (Defaults to 5 mins) Used when update the Operation.
* `delete` - (Defaults to 5 mins) Used when delete the Operation.

## Import

APIG Operation can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_operation.example <http_api_id>:<operation_id>
```
