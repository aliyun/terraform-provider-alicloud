---
subcategory: "API Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_api_gateway_api"
description: |-
  Provides a Alicloud Api Gateway Api Resource.
---

# alicloud_api_gateway_api

Provides an api resource.When you create an API, you must enter the basic information about the API, and define the API request information, the API backend service and response information.

For information about Api Gateway Api and how to use it, see [Create an API](https://www.alibabacloud.com/help/en/api-gateway/latest/api-cloudapi-2016-07-14-createapi)

-> **NOTE:** Available since v1.22.0.

-> **NOTE:** Terraform will auto build api while it uses `alicloud_api_gateway_api` to build api.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_api_gateway_api&exampleId=efb02e53-1ba1-7435-c04d-29fbb459a7e2e612d86a&activeTab=example&spm=docs.r.api_gateway_api.0.efb02e531b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_api_gateway_group" "example" {
  name        = "tf-example"
  description = "tf-example"
  base_path   = "/"
}

resource "alicloud_api_gateway_api" "example" {
  group_id          = alicloud_api_gateway_group.example.id
  name              = "tf-example"
  description       = "tf-example"
  auth_type         = "APP"
  force_nonce_check = false

  request_config {
    protocol = "HTTP"
    method   = "GET"
    path     = "/example/path"
    mode     = "MAPPING"
  }

  service_type = "HTTP"

  http_service_config {
    address   = "http://apigateway-backend.alicloudapi.com:8080"
    method    = "GET"
    path      = "/web/cloudapi"
    timeout   = 12
    aone_name = "cloudapi-openapi"
  }

  request_parameters {
    name         = "example"
    type         = "STRING"
    required     = "OPTIONAL"
    in           = "QUERY"
    in_service   = "QUERY"
    name_service = "exampleservice"
  }

  stage_names = [
    "RELEASE",
    "TEST",
  ]
}

```

Backend Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_api_gateway_api&exampleId=23b70d51-13cd-9308-f798-0a2040ca44b364605d8b&activeTab=example&spm=docs.r.api_gateway_api.1.23b70d5113&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_api_gateway_group" "example" {
  name        = "tf-example"
  description = "tf-example"
  base_path   = "/"
}

resource "alicloud_api_gateway_backend" "example" {
  backend_name = "tf-example-backend"
  backend_type = "HTTP"
  description  = "tf-example"
}

resource "alicloud_api_gateway_api" "example" {
  group_id          = alicloud_api_gateway_group.example.id
  name              = "tf-example"
  description       = "tf-example"
  auth_type         = "APP"
  force_nonce_check = false

  request_config {
    protocol = "HTTP"
    method   = "GET"
    path     = "/example/path"
    mode     = "MAPPING"
  }

  service_type = "HTTP"

  http_service_config {
    address = ""
    method  = "GET"
    path    = "/web/cloudapi"
    timeout = 12
  }

  backend_id      = alicloud_api_gateway_backend.example.id
  backend_enabled = true
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_api_gateway_api&spm=docs.r.api_gateway_api.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) The name of the api gateway api. Defaults to `null`.
* `group_id` - (Required, ForceNew, String) The api gateway that the api belongs to. Defaults to `null`.
* `description` - (Required, String) The description of the api. Defaults to `null`.
* `auth_type` - (Required, String) The authorization Type including APP and ANONYMOUS. Defaults to `null`.
* `app_code_auth_type` - (Optional, Computed, String, Available since v1.292.0) The App Code authentication type, only valid when `auth_type` is `APP`. Valid values: `DEFAULT`, `DISABLE`, `HEADER` and `HEADER_QUERY`. If not set, the default value `DEFAULT` is used, which follows the group setting.
* `disable_internet` - (Optional, Bool, Available since v2.8.0) Specifies whether to disable internet access to the API. If set to `true`, the API can only be called through the internal network. If set to `false`, the API can be called from both the internet and the internal network. Removing this attribute from the configuration reverts the setting to the default `false`, because ModifyApi applies the service default when the parameter is absent.
* `request_config` - (Required, List) The `request_config` block defines how users can send requests to your API. See [`request_config`](#request_config) below.
* `service_type` - (Required, String) The type of backend service. Valid values: `MOCK`, `HTTP-VPC`, `FunctionCompute`, `HTTP`.
* `http_service_config` - (Optional, List) `http_service_config` defines the config when `service_type` selected `HTTP`. See [`http_service_config`](#http_service_config) below.
* `http_vpc_service_config` - (Optional, List) `http_vpc_service_config` defines the config when `service_type` selected `HTTP-VPC`. See [`http_vpc_service_config`](#http_vpc_service_config) below.
* `fc_service_config` - (Optional, List) `fc_service_config` defines the config when `service_type` selected `FunctionCompute`. See [`fc_service_config`](#fc_service_config) below.
* `mock_service_config` - (Optional, List) `http_service_config` defines the config when `service_type` selected `MOCK`. See [`mock_service_config`](#mock_service_config) below.
* `request_parameters` - (Optional, List) `request_parameters` defines the request parameters of the api. See [`request_parameters`](#request_parameters) below.
* `constant_parameters` - (Optional, List) `constant_parameters` defines the constant parameters of the api. See [`constant_parameters`](#constant_parameters) below.
* `system_parameters` - (Optional, List) `system_parameters` defines the system parameters of the api. See [`system_parameters`](#system_parameters) below.
* `stage_names` - (Optional, Type: list, Set) Stages that the api need to be deployed. Valid values: `RELEASE`, `PRE`, `TEST`, or any custom stage name created via `alicloud_api_gateway_stage_model`.
* `force_nonce_check` - (Optional, Computed, Type: bool, Bool, Available since v1.140) Whether to prevent API replay attack. Defaults to `false`.
* `backend_id` - (Optional, String, Available since v1.279.0) The ID of the API Gateway Backend. When specified, the API references an existing backend created by `alicloud_api_gateway_backend`.
* `backend_enabled` - (Optional, Bool, Available since v1.279.0) Specifies whether to enable the backend service. When set to `true`, the `backend_id` will be sent to the API.

---

### `request_config`

The request_config mapping supports the following:

* `protocol` - (Required, String) The protocol of api which supports values of `HTTP`,`HTTPS` or 'HTTP,HTTPS'.
* `method` - (Required, String) The method of the api, including `GET`,`POST`,`PUT` etc.
* `path` - (Required, String) The request path of the api.
* `mode` - (Required, String) The mode of the parameters between request parameters and service parameters, which support the values of `MAPPING` and `PASSTHROUGH`.
* `body_format` - (Optional, String) The body format of the api, which support the values of `STREAM` and `FORM`.

---

### `http_service_config`

The http_service_config mapping supports the following:

* `address` - (Required, String) The address of backend service.
* `path` - (Required, String) The path of backend service.
* `method` - (Required, String) The http method of backend service.
* `timeout` - (Required, Int) Backend service time-out time; unit: millisecond.
* `aone_name` - (Optional, String) The name of aone.
* `content_type_category` - (Optional, Computed, String, Available since v1.228.0) The content type category of backend service which supports values of `DEFAULT`,`CUSTOM` and `CLIENT`.
* `content_type_value` - (Optional, Computed, String, Available since v1.228.0) The content type value of backend service.

---

### `http_vpc_service_config`

The http_vpc_service_config mapping supports the following:

* `name` - (Required, String) The name of vpc instance.
* `path` - (Required, String) The path of backend service.
* `method` - (Required, String) The http method of backend service.
* `timeout` - (Required, Int) Backend service time-out time. Unit: millisecond.
* `aone_name` - (Optional, String) The name of aone.
* `vpc_scheme` - (Optional, String, Available since v1.228.0) The vpc scheme of backend service which supports values of `HTTP` and `HTTPS`.
* `content_type_category` - (Optional, Computed, String, Available since v1.228.0) The content type category of backend service which supports values of `DEFAULT`,`CUSTOM` and `CLIENT`.
* `content_type_value` - (Optional, Computed, String, Available since v1.228.0) The content type value of backend service.

---

### `fc_service_config`

The fc_service_config mapping supports the following:

* `function_version` - (Optional, String) The function compute version of function compute service. Supports values of `2.0`, `3.0`. Defaults to `2.0`.
* `function_type` - (Optional, String, Available since v1.219.0) The type of function compute service. Supports values of `FCEvent`,`HttpTrigger`. Defaults to `FCEvent`. Valid values: `FCEvent`, `HttpTrigger`.
* `region` - (Required, String) The region that the function compute service belongs to.
* `function_name` - (Optional, String) The function name of function compute service. Required if `function_type` is `FCEvent`.
* `service_name` - (Optional, String) The service name of function compute service. Required if `function_type` is `FCEvent` and `function_version` is `2.0`.
* `qualifier` - (Optional, String, Available since v1.219.0) The qualifier of function name of compute service.
* `function_base_url` - (Optional, String, Available since v1.219.0) The base url of function compute service. Required if `function_type` is `HttpTrigger`.
* `path` - (Optional, String, Available since v1.219.0) The path of function compute service. Required if `function_type` is `HttpTrigger`.
* `method` - (Optional, Computed, String, Available since v1.219.0) The http method of function compute service. Required if `function_type` is `HttpTrigger`.
* `only_business_path` - (Optional, Bool, Available since v1.219.0) Whether to filter path in `function_base_url`. Optional if `function_type` is `HttpTrigger`.
* `arn_role` - (Required, String) RAM role arn attached to the Function Compute service. This governs both who / what can invoke your Function, as well as what resources our Function has access to. See [User Permissions](https://www.alibabacloud.com/help/doc-detail/52885.htm) for more details.
* `timeout` - (Required, Int) Backend service time-out time; unit: millisecond.
* `content_type_category` - (Optional, Computed, String, Available since v1.281.0) The strategy for setting the Content-Type header when calling an HTTP backend service. Valid values:
  - `DEFAULT`: Use the default value provided by API Gateway.
  - `CUSTOM`: Use a custom value.
  - `CLIENT`: Use the Content-Type header from the client request.
* `content_type_value` - (Optional, Computed, String, Available since v1.281.0) The value of the Content-Type header when `content_type_category` is `DEFAULT` or `CUSTOM`. This field is ignored when `content_type_category` is set to `CLIENT`.

---

### `mock_service_config`

The mock_service_config mapping supports the following:

* `result` - (Required, String) The result of the mock service.
* `aone_name` - (Optional, String) The name of aone.

---

### `request_parameters`

The request_parameters mapping supports the following:

* `name` - (Required, String) Request's parameter name.
* `type` - (Required, String) Parameter type which supports values of `STRING`,`INT`,`BOOLEAN`,`LONG`,"FLOAT" and "DOUBLE".
* `required` - (Required, String) Parameter required or not; values: REQUIRED and OPTIONAL.
* `in` - (Required, String) Request's parameter location; values: BODY, HEAD, QUERY, and PATH.
* `in_service` - (Required, String) Backend service's parameter location; values: BODY, HEAD, QUERY, and PATH.
* `name_service` - (Required, String) Backend service's parameter name.
* `description` - (Optional, String) The description of parameter.
* `default_value` - (Optional, String) The default value of the parameter.

---

### `constant_parameters`

The constant_parameters mapping supports the following:

* `name` - (Required, String) Constant parameter name.
* `in` - (Required, String) Constant parameter location; values: `HEAD` and `QUERY`.
* `value` - (Required, String) Constant parameter value.
* `description` - (Optional, String) The description of Constant parameter.

---

### `system_parameters`

The system_parameters mapping supports the following:

* `name` - (Required, String) System parameter name which supports values including in [system parameter list](https://www.alibabacloud.com/help/doc-detail/43677.html).
* `in` - (Required, String) System parameter location; values: `HEAD` and `QUERY`.
* `name_service` - (Required, String) Backend service's parameter name.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the api resource of api gateway.
* `api_id` - (String) The ID of the api of api gateway.

## Import

Api gateway api can be imported using the id.Format to `<API Group Id>:<API Id>` e.g.

```shell
$ terraform import alicloud_api_gateway_api.example "ab2351f2ce904edaa8d92a0510832b91:e4f728fca5a94148b023b99a3e5d0b62"
```
