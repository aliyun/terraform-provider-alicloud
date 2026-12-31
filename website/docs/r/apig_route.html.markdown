---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_route"
description: |-
  Provides a Alicloud APIG Route resource.
---

# alicloud_apig_route

Provides a APIG Route resource.

For information about APIG Route and how to use it, see [What is Route](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateHttpApiRoute).

-> **NOTE:** Available since v1.287.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_apig_route&exampleId=487c76d3-875e-c570-d6fd-6952296dc48910c65eb3&activeTab=example&spm=docs.r.apig_route.0.487c76d387&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_vpc" "default" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "route_gateway_arr" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_service" "route_svc_arr_1" {
  service_name = "${var.name}svc1"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_service" "route_svc_arr_2" {
  service_name = "${var.name}svc2"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.route_gateway_arr.id
  addresses    = ["httpbin.org:80"]
}

resource "alicloud_apig_http_api" "route_httpapi_arr" {
  http_api_name = "cspec-route-arr-httpapi"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "array example httpapi"
  base_path     = "/cspec-route-arr"
}


resource "alicloud_apig_route" "default" {
  backend {
    services {
      port       = 8080
      protocol   = "HTTP"
      weight     = 70
      service_id = alicloud_apig_service.route_svc_arr_1.id
    }
    services {
      port       = 8081
      protocol   = "HTTP"
      weight     = 30
      service_id = alicloud_apig_service.route_svc_arr_2.id
    }
    scene = "MultiServiceByRatio"
  }
  description = "array route description"
  route_name  = "cspec-arr-route"
  http_api_id = alicloud_apig_http_api.route_httpapi_arr.id
  environment_info {
    environment_id = alicloud_apig_gateway.route_gateway_arr.environments.0.environment_id
  }
  match {
    path {
      type  = "Prefix"
      value = "/arr-path"
    }
    headers {
      type  = "Exact"
      value = "v1"
      name  = "h1"
    }
    headers {
      type  = "Prefix"
      value = "v2"
      name  = "h2"
    }
    query_params {
      type  = "Exact"
      value = "v1"
      name  = "q1"
    }
    query_params {
      type  = "Prefix"
      value = "v2"
      name  = "q2"
    }
    methods         = ["GET", "POST", "PUT"]
    ignore_uri_case = false
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_apig_route&spm=docs.r.apig_route.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `backend` - (Optional, Set) Backend service. See [`backend`](#backend) below.
* `deploy` - (Optional, Bool) Specifies whether to publish (deploy) the route after it is created or updated. When it is set to `true`, the route is deployed via BatchDeployHttpApiRoutes after every creation or change, and the resource waits until the route deployment status becomes `Deployed`.

  -> **NOTE:** Available since v2.5.0.

  -> **NOTE:** Route publishing only deploys routes associated with a publishable domain (the default sub-domain of the route's environment). If `domain_ids` is not configured, the environment default sub-domain is bound to the route automatically before publishing. Explicitly configuring `domain_ids` disables this automatic binding: publishing always uses exactly the configured domains, so `domain_ids = []` clears the route's domains and a route left without any publishable domain will not reach the `Deployed` state.

  -> **NOTE:** Route publishing is rejected by the API for HTTP APIs whose type does not support route-level deployment; for example, `Rest`-type HTTP APIs return `InvalidParameter.HttpApiTypeNotSupported` on publish. For those APIs, publishing is done at the API level (DeployHttpApi) instead.

  -> **NOTE:** This resource does not take a deployed route offline. Setting `deploy` to `false` only stops Terraform from publishing the route; an already deployed route stays online. To take routes offline, undeploy the HTTP API in the console or use the UndeployHttpApi API.
* `description` - (Optional, String) The description of the route.
* `domain_ids` - (Optional, List) The list of domain name identifiers associated with this APIG route for inbound traffic routing.

  -> **NOTE:** This parameter is only evaluated during resource creation and update. Modifying it in isolation will not trigger any action.

* `environment_info` - (Optional, ForceNew, Set) The environment information of the route. See [`environment_info`](#environment_info) below.
* `http_api_id` - (Optional, ForceNew, Computed, String) The ID of the HTTP API to which the route belongs.
* `match` - (Optional, Set) The route match rule. See [`match`](#match) below.
* `route_name` - (Optional, ForceNew, String) The name of the route.

  -> **NOTE:** This parameter is immutable. Changing it after creation has no effect.

---

### `backend`

The backend supports the following:

* `scene` - (Optional, String) The backend service scenario.
  - `SingleService`: Single service.
  - `MultiServiceByRatio`: Canary release across multiple services by ratio.
  - `Mock`: Mock service.
  - `Redirect`: Redirect service.
* `services` - (Optional, List) Backend service. See [`services`](#backend-services) below.

---

### `backend-services`

The backend-services supports the following:

* `port` - (Optional, ForceNew, Int) Service port. Do not specify this parameter for dynamic ports.
* `protocol` - (Optional, ForceNew, String) Service protocol. Valid values: `HTTP`, `TCP`, and `DUBBO`.
* `service_id` - (Optional, String) The unique identifier of the backend service to which this route forwards traffic.
* `version` - (Optional, ForceNew, String) The version label of the backend service used for routing and canary release scenarios.
* `weight` - (Optional, Computed, Int) The percentage value of the traffic ratio. You can specify the weight of the service when the scenario is proportional (canary) routing. This parameter is not required in other scenarios.

---

### `environment_info`

The environment_info supports the following:

* `environment_id` - (Optional, ForceNew, String) The unique identifier of the APIG environment where this route is published and deployed.

---

### `match`

The match supports the following:

* `headers` - (Optional, List) The list of HTTP request header matching rules. See [`headers`](#match-headers) below.
* `ignore_uri_case` - (Optional, Bool) Specifies whether the path is case-sensitive.
* `methods` - (Optional, List) The request method. Valid values: `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `CONNECT`, `OPTION`, `TRACE`, and `PATCH`.
* `path` - (Optional, Set) The path rule. See [`path`](#match-path) below.
* `query_params` - (Optional, List) The matching rules for query parameters. See [`query_params`](#match-query_params) below.

---

### `match-headers`

The match-headers supports the following:

* `name` - (Optional, String) The HTTP request header name used to match incoming requests to this route.
* `type` - (Optional, String) The header matching rule type. Valid values: `Exact` (exact match), Prefix (prefix match), and Regex (regular expression match).
* `value` - (Optional, String) The HTTP request header value that incoming requests must supply to be routed.

---

### `match-path`

The match-path supports the following:

* `type` - (Optional, String) The path matching type. Valid values: `Exact` (exact match), Prefix (prefix match), and Regex (regular expression match).
* `value` - (Optional, String) The URI path pattern that incoming requests must match to be routed by this route.

---

### `match-query_params`

The match-query_params supports the following:

* `name` - (Optional, String) The query parameter name used to match incoming requests to this route.
* `type` - (Optional, String) The matching rule for the query parameter. Valid values: `Exact` (exact match), Prefix (prefix match), and Regex (regular expression match).
* `value` - (Optional, String) The query parameter value that incoming requests must supply to be routed by this route.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<http_api_id>:<route_id>`.
* `builtin` - (String) Indicates whether the route is a built-in route.
* `create_time` - (String) The creation time in UTC format: yyyy-MM-ddTHH:mm:ssZ.
* `gateway_status` - (Map) The publishing status of the route on each gateway.
* `route_id` - (String) The unique identifier of the APIG HTTP API route generated by the service backend.
* `status` - (String) The deployment status of the route.
* `update_time` - (String) The update time in Greenwich Mean Time (GMT).
* `backend` - Backend service.
* `environment_info` - The environment information of the route.

---

### `backend`

The backend supports the following attributes:

* `services` - Backend service.

---

### `backend-services`

The services supports the following attributes:

* `name` - (String) The name of the service.

---

### `environment_info`

The environment_info supports the following attributes:

* `alias` - (String) The alias of the environment name.
* `name` - (String) The human-readable name of the APIG environment where this route is published.
* `gateway_info` - The gateway instance information corresponding to the environment.
* `sub_domains` - The default second-level domain names of the environment.

---

### `environment_info-gateway_info`

The gateway_info supports the following attributes:

* `gateway_edition` - (String) The edition of the gateway instance.
* `gateway_id` - (String) The ID of the Cloud-native API Gateway.
* `name` - (String) The name of the gateway.

---

### `environment_info-sub_domains`

The sub_domains supports the following attributes:

* `domain_id` - (String) The ID of the second-level domain name.
* `network_type` - (String) The domain access type, such as Intranet or Internet.
* `protocol` - (String) The domain protocol, such as HTTP or HTTPS.
* `name` - (String) The name of the second-level domain name.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Route.
* `delete` - (Defaults to 5 mins) Used when delete the Route.
* `update` - (Defaults to 5 mins) Used when update the Route.

## Import

APIG Route can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_route.example <http_api_id>:<route_id>
```
