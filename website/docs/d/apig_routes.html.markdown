---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_routes"
sidebar_current: "docs-alicloud-datasource-apig-routes"
description: |-
  Provides a list of Apig Route owned by an Alibaba Cloud account.
---

# alicloud_apig_routes

This data source provides Apig Route available to the user.[What is Route](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateHttpApiRoute)

-> **NOTE:** Available since v1.287.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_apig_http_api" "route_httpapi_arr" {
  http_api_name = "cspec-route-arr-httpapi"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "array test httpapi"
  base_path     = "/cspec-route-arr"
}


resource "alicloud_apig_route" "default" {
  backend {
    services {
      version    = "v1.0"
      port       = "8080"
      protocol   = "HTTP"
      weight     = "70"
      service_id = "svc-a"
    }
    services {
      version    = "v1.0"
      port       = "8081"
      protocol   = "HTTP"
      weight     = "30"
      service_id = "svc-b"
    }
    scene = "SingleService"
  }
  description = "array route description"
  route_name  = "cspec-arr-route"
  domain_infos {
  }
  domain_infos {
  }
  http_api_id = alicloud_apig_http_api.route_httpapi_arr.id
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

data "alicloud_apig_routes" "default" {
  ids         = ["${alicloud_apig_route.default.id}"]
  name_regex  = alicloud_apig_route.default.route_name
  http_api_id = alicloud_apig_http_api.route_httpapi_arr.id
  route_name  = "cspec-arr-route"
}

output "alicloud_apig_route_example_id" {
  value = data.alicloud_apig_routes.default.routes.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Route IDs. The value is formulated as `<http_api_id>:<route_id>`.
* `name_regex` - (Optional, String) A regex string to filter results by Route name.
* `environment_info` - (Optional) The environment information of the route. See [`environment_info`](#environment_info) below.
* `http_api_id` - (Required, String) The ID of the HTTP API to which the route belongs.
* `route_name` - (Optional, String) The name of the route.
* `status` - (Optional, String) The deployment status of the route. Supported values:
  - `Deploying`: Deploying.
  - `DeployedWithChanges`: Deployed with changes.
  - `Undeploying`: Undeploying.
  - `NotDeployed`: Not deployed.
  - `Deployed`: Deployed.
  - `UndeployFailed`: Undeploy failed.
  - `DeployFailed`: Deploy failed.

  -> **NOTE:** When `status` is used as a filter, it is sent as the `deployStatuses` query parameter; the filter may accept only a subset of the status values returned in the response.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

---

### `environment_info`

The environment_info supports the following:

* `environment_id` - (Optional, String) The environment ID.
* `alias` - (Computed, String) The alias of the environment name.
* `name` - (Computed, String) The environment name.
* `gateway_info` - (Computed) The gateway instance information corresponding to the environment. See [`gateway_info`](#environment_info-gateway_info) below.
* `sub_domains` - (Computed) The default second-level domain names of the environment. See [`sub_domains`](#environment_info-sub_domains) below.

---

### `environment_info-gateway_info`

The environment_info-gateway_info supports the following:

* `gateway_edition` - (Computed, String) The edition of the gateway instance.
* `gateway_id` - (Computed, String) The ID of the Cloud-native API Gateway.
* `name` - (Computed, String) The name of the gateway.

---

### `environment_info-sub_domains`

The environment_info-sub_domains supports the following:

* `domain_id` - (Computed, String) The ID of the second-level domain name.
* `network_type` - (Computed, String) The domain access type, such as Intranet or Internet.
* `protocol` - (Computed, String) The domain protocol, such as HTTP or HTTPS.
* `name` - (Computed, String) The name of the second-level domain name.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Route IDs.
* `names` - (List) A list of name of Routes.
* `routes` - A list of Route Entries.

---

### `routes`

The routes supports the following attributes:

* `backend` - Backend service.
* `builtin` - (String) Indicates whether the route is a built-in route.
* `create_time` - (String) The creation time in UTC format: yyyy-MM-ddTHH:mm:ssZ.
* `description` - (String) The description of the route.
* `domain_infos` - The domain name information.
* `environment_info` - The environment information of the route.
* `gateway_status` - (Map) The publishing status of the route on each gateway.
* `match` - The route match rule.
* `route_id` - (String) The route ID.
* `route_name` - (String) The name of the route.
* `status` - (String) The deployment status of the route.
* `update_time` - (String) The update time in Greenwich Mean Time (GMT).
* `id` - (String) The ID of the resource supplied above.

---

### `routes-backend`

The backend supports the following attributes:

* `scene` - (String) The backend service scenario.
* `services` - Backend service.

---

### `routes-backend-services`

The services supports the following attributes:

* `name` - (String) The name of the service.
* `port` - (Int) Service port.
* `protocol` - (String) Service protocol.
* `service_id` - (String) Service ID.
* `version` - (String) Service version.
* `weight` - (Int) The percentage value of the traffic ratio.

---

### `routes-domain_infos`

The domain_infos supports the following attributes:

* `domain_id` - (String) The domain name ID.
* `name` - (String) The domain name.
* `protocol` - (String) The domain name protocol: HTTPS or HTTP.

---

### `routes-environment_info`

The environment_info supports the following attributes:

* `alias` - (String) The alias of the environment name.
* `environment_id` - (String) The environment ID.
* `gateway_info` - The gateway instance information corresponding to the environment.
* `name` - (String) The environment name.
* `sub_domains` - The default second-level domain names of the environment.

---

### `routes-environment_info-gateway_info`

The gateway_info supports the following attributes:

* `gateway_edition` - (String) The edition of the gateway instance.
* `gateway_id` - (String) The ID of the Cloud-native API Gateway.
* `name` - (String) The name of the gateway.

---

### `routes-environment_info-sub_domains`

The sub_domains supports the following attributes:

* `domain_id` - (String) The ID of the second-level domain name.
* `name` - (String) The name of the second-level domain name.
* `network_type` - (String) The domain access type, such as Intranet or Internet.
* `protocol` - (String) The domain protocol, such as HTTP or HTTPS.

---

### `routes-match`

The match supports the following attributes:

* `headers` - The list of HTTP request header matching rules.
* `ignore_uri_case` - (Bool) Specifies whether the path is case-sensitive.
* `methods` - (List) The request method.
* `path` - The path rule.
* `query_params` - The matching rules for query parameters.

---

### `routes-match-headers`

The headers supports the following attributes:

* `name` - (String) The header name.
* `type` - (String) The header matching rule type.
* `value` - (String) The header value.

---

### `routes-match-path`

The path supports the following attributes:

* `type` - (String) The path matching type.
* `value` - (String) The path value.

---

### `routes-match-query_params`

The query_params supports the following attributes:

* `name` - (String) The parameter name.
* `type` - (String) The matching rule for the query parameter.
* `value` - (String) The parameter value.
