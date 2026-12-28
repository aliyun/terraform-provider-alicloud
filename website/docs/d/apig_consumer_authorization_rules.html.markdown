---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_authorization_rules"
description: |-
  Provides a list of Apig Consumer Authorization Rules owned by an Alibaba Cloud account.
---

# alicloud_apig_consumer_authorization_rules

This data source provides Apig Consumer Authorization Rule available to the user.[What is Consumer Authorization Rule](https://next.api.alibabacloud.com/document/APIG/2024-03-27/QueryConsumerAuthorizationRules)

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The listing walks the QueryConsumerAuthorizationRules pages of the consumer (50 rules per page) and stops at the first short page. A consumer whose rules span more than 1,000 pages — above the largest published per-instance quota — cannot be listed, and the read fails with an explicit scan-limit error instead of silently truncating the result; narrow the query with `api_name_like` in that case.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}

resource "alicloud_vswitch" "default" {
  vpc_id     = alicloud_vpc.default.id
  zone_id    = "cn-hangzhou-k"
  cidr_block = "172.16.1.0/24"
}

resource "alicloud_apig_gateway" "default" {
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

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  description   = "http api for the consumer authorization rules example"
  base_path     = "/${var.name}"
}

resource "alicloud_apig_route" "default" {
  http_api_id = alicloud_apig_http_api.default.id
  route_name  = "${var.name}route"

  environment_info {
    environment_id = alicloud_apig_gateway.default.environments.0.environment_id
  }

  backend {
    scene = "Mock"
  }

  match {
    path {
      type  = "Prefix"
      value = "/example"
    }
    methods         = ["GET"]
    ignore_uri_case = "false"
  }
}

resource "alicloud_apig_consumer" "default" {
  name         = "${var.name}consumer"
  description  = "consumer for the authorization rules example"
  gateway_type = "API"

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

resource "alicloud_apig_consumer_authorization_rule" "default" {
  consumer_id        = alicloud_apig_consumer.default.id
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_route.default.route_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}

data "alicloud_apig_consumer_authorization_rules" "default" {
  consumer_id = alicloud_apig_consumer.default.id
  ids         = [alicloud_apig_consumer_authorization_rule.default.id]
}

output "rule_ids" {
  value = data.alicloud_apig_consumer_authorization_rules.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `consumer_id` - (Required) The ID of the consumer whose authorization rules are listed.
* `api_name_like` - (Optional) The fuzzy name of the authorized API to query. The API only returns rules whose API name contains this string.
* `ids` - (Optional, Computed) A list of Consumer Authorization Rule IDs, each formatted as `<consumer_id>:<consumer_authorization_rule_id>`.
* `name_regex` - (Optional) A regex string to filter results by the name of the authorized API.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - A list of Consumer Authorization Rule IDs.
* `names` - A list of names of the authorized APIs; entries without API info contribute an empty string, so the list stays index-aligned with `ids` and `rules`.
* `rules` - A list of Consumer Authorization Rule Entries. Each element contains the following attributes:
  - `id` - The ID of the Consumer Authorization Rule, formatted as `<consumer_id>:<consumer_authorization_rule_id>`.
  - `consumer_authorization_rule_id` - The consumer authorization rule ID.
  - `consumer_id` - The consumer ID.
  - `resource_id` - The ID of the authorized resource.
  - `resource_type` - The type of the authorized resource.
  - `api_name` - The name of the authorized API.
  - `expire_mode` - The expiration mode of the authorization rule.
  - `expire_timestamp` - (Number) The expiration time of the authorization rule, in milliseconds.
  - `expire_status` - The expiration status of the authorization rule.
  - `deploy_status` - The deployment status of the API in the current environment.
  - `create_timestamp` - (Number) The creation timestamp of the authorization rule, in milliseconds.
  - `update_timestamp` - (Number) The update timestamp of the authorization rule, in milliseconds.
