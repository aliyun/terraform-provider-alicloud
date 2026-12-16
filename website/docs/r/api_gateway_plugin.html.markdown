---
subcategory: "Api Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_api_gateway_plugin"
description: |-
  Provides a Alicloud Api Gateway Plugin resource.
---

# alicloud_api_gateway_plugin

Provides a Api Gateway Plugin resource.

For information about Api Gateway Plugin and how to use it, see [What is Plugin](https://www.alibabacloud.com/help/en/api-gateway/developer-reference/api-cloudapi-2016-07-14-createplugin).

-> **NOTE:** Available since v1.187.0.

-> **NOTE:** If you call an API through the public second-level domain name of API Gateway, the `cors` plugin is supported only in the online environment. If the API is published to the test environment, bind a test domain name to support cross-origin requests.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_api_gateway_plugin&exampleId=0459c282-24f0-8aa1-1585-b60a576f4cbc7a5bd10e&activeTab=example&spm=docs.r.api_gateway_plugin.0.0459c28224&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform_example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}


resource "alicloud_api_gateway_plugin" "default" {
  description = var.name
  plugin_name = var.name
  plugin_data = jsonencode({
    "routes" : [
      {
        "name" : "Vip",
        "condition" : "$CaAppId = 123456",
        "backend" : {
          "type" : "HTTP-VPC",
          "vpcAccessName" : "slbAccessForVip"
        }
      },
      {
        "name" : "MockForOldClient",
        "condition" : "$ClientVersion < '2.0.5'",
        "backend" : {
          "type" : "MOCK",
          "statusCode" : 400,
          "mockBody" : "This version is not supported!!!"
        }
      },
      {
        "name" : "BlueGreenPercent05",
        "condition" : "1 = 1",
        "backend" : {
          "type" : "HTTP",
          "address" : "https://beta-version.api.foo.com"
        },
        "constant-parameters" : [
          {
            "name" : "x-route-blue-green",
            "location" : "header",
            "value" : "route-blue-green"
          }
        ]
      }
    ]
  })
  plugin_type = "routing"
}
```

### CORS Plugin

```terraform
resource "alicloud_api_gateway_plugin" "cors" {
  description = "tf_example_cors"
  plugin_name = "tf_example_cors"
  plugin_type = "cors"
  plugin_data = jsonencode({
    "allowOrigins" : "api.foo.com,api2.foo.com",
    "allowMethods" : "GET,POST,OPTIONS",
    "allowHeaders" : "X-Ca-RequestId",
    "exposeHeaders" : "X-RC1,X-RC2",
    "allowCredentials" : true,
    "maxAge" : 172800
  })
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_api_gateway_plugin&spm=docs.r.api_gateway_plugin.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) The description of the plug-in, which cannot exceed 200 characters.
* `plugin_data` - (Required, String) The definition statement of the plug-in. Plug-in definition statements in the JSON and YAML formats are supported. For the `cors` plugin type, see [CORS Plugin Configuration](#cors-plugin-configuration).
* `plugin_name` - (Required, String) The name of the plug-in that you want to create. It can contain uppercase English letters, lowercase English letters, Chinese characters, numbers, and underscores (_). It must be 4 to 50 characters in length and cannot start with an underscore (_).
* `plugin_type` - (Required, ForceNew, String) The type of the plug-in. Valid values:
  - "trafficControl"
  - "ipControl"
  - "backendSignature"
  - "jwtAuth"
  - "basicAuth"
  - "cors"
  - "caching"
  - "routing"
  - "accessControl"
  - "errorMapping"
  - "circuitBreaker"
  - "remoteAuth"
  - "logMask"
  - "transformer".
* `tags` - (Optional, Map) The tag of the resource.

## CORS Plugin Configuration

When `plugin_type` is `cors`, `plugin_data` is a JSON or YAML object with the following fields. The configuration is passed as a string, so use `jsonencode` in HCL to encode strings, booleans, and numbers with the correct JSON types.

| Field | Type | Description |
| --- | --- | --- |
| `allowOrigins` | String | The allowed origins, separated by commas (`,`). Defaults to `*`. Example: `api.foo.com,api2.foo.com,*.foo.com`. |
| `allowMethods` | String | The allowed HTTP methods, separated by commas (`,`). Example: `GET,POST,PUT`. |
| `allowHeaders` | String | The allowed request headers, separated by commas (`,`). Example: `X-Ca-RequestId`. |
| `exposeHeaders` | String | The response headers exposed to the `XMLHttpRequest` object, separated by commas (`,`). Example: `X-RC1,X-RC2`. |
| `allowCredentials` | Boolean | Controls whether cookies are allowed. Example: `true`. |
| `maxAge` | Number | The cache duration of the preflight response in seconds, corresponding to `Access-Control-Max-Age`. Example: `172800`. |

The `allowOrigins`, `allowMethods`, `allowHeaders`, and `exposeHeaders` fields must be comma-separated strings, not JSON arrays. For a minimal cross-origin whitelist configuration, see the CORS plugin example in [Example Usage](#example-usage).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) Create time.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Plugin.
* `delete` - (Defaults to 5 mins) Used when delete the Plugin.
* `update` - (Defaults to 5 mins) Used when update the Plugin.

## Import

Api Gateway Plugin can be imported using the id, e.g.

```shell
$ terraform import alicloud_api_gateway_plugin.example <id>
```
