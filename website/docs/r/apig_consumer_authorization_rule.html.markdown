---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_consumer_authorization_rule"
description: |-
  Provides a Alicloud APIG Consumer Authorization Rule resource.
---

# alicloud_apig_consumer_authorization_rule

Provides a APIG Consumer Authorization Rule resource.

Consumer Authorization Rule.

For information about APIG Consumer Authorization Rule and how to use it, see [What is Consumer Authorization Rule](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateConsumerAuthorizationRules).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** When the configuration omits `parent_resource_id` or `resources`, the server derives them from the authorized route and the derived values are kept in the state, so an omitted configuration stays converged instead of failing or replacing the rule. See the import section for adopting an existing rule whose read response omits context the configuration sets.

-> **NOTE:** Although the `resource_type` enum of CreateConsumerAuthorizationRules also lists `HttpApi`, the deployed APIG service currently rejects that value with `InvalidParameter.WithValue`. Authorize an HTTP API through one of its routes instead: set `resource_type = "HttpApiRoute"`, `resource_id` to the route ID and `parent_resource_id` to the HTTP API ID.

## Example Usage

### Authorize a consumer group

The following rule grants access to members of the group. The authentication policy checks the credentials on this route. For an individual grant instead, replace `consumer_group_id` in the rule with `consumer_id = alicloud_apig_consumer.default.id` and omit the group and membership. A separate direct grant on the same route would continue to authorize the consumer after removal from the group.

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
  type          = "Http"
  description   = "http api for the consumer authorization rule example"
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

  deploy = true
}

resource "alicloud_apig_consumer" "default" {
  name         = "${var.name}consumer"
  description  = "consumer for the authorization rule example"
  gateway_type = "API"
  enable       = true

  ak_sk_identity_configs {
    generate_mode = "System"
  }
}

resource "alicloud_apig_consumer_group" "partners" {
  name         = "${var.name}partners"
  gateway_type = "API"
}

resource "alicloud_apig_consumer_group_consumer" "member" {
  consumer_group_id = alicloud_apig_consumer_group.partners.id
  consumer_id       = alicloud_apig_consumer.default.id
}

resource "alicloud_apig_policy" "auth" {
  policy_name       = "${var.name}auth"
  policy_class_name = "Authentication"
  policy_config     = jsonencode({ authenticationType = "AkSk", enable = true })
}

resource "alicloud_apig_policy_attachment" "auth" {
  policy_id            = alicloud_apig_policy.auth.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_type = "GatewayRoute"
  attach_resource_id   = alicloud_apig_route.default.route_id
}

resource "alicloud_apig_consumer_authorization_rule" "partners" {
  consumer_group_id  = alicloud_apig_consumer_group.partners.id
  resource_type      = "HttpApiRoute"
  resource_id        = alicloud_apig_policy_attachment.auth.attach_resource_id
  parent_resource_id = alicloud_apig_http_api.default.id
  environment_id     = alicloud_apig_gateway.default.environments.0.environment_id
  expire_mode        = "LongTerm"
}
```

## Argument Reference

The following arguments are supported:

* `consumer_id` - (Optional, ForceNew) The ID of the individual consumer. Specify exactly one of `consumer_id` and `consumer_group_id`.
* `consumer_group_id` - (Optional, ForceNew, Available since v2.9.0) The ID of the consumer group. The grant applies to its members. Changing the principal replaces the rule.
* `resource_type` - (Required, ForceNew) The type of the authorized resource, such as `HttpApiRoute`. The deployed service currently rejects `HttpApi` even though the API enum lists it; authorize an HTTP API through one of its routes together with `parent_resource_id`. Changes to this field trigger replacement.
* `resource_id` - (Required, ForceNew) The ID of the authorized resource; the ID prefix must match the resource type, for example an `hr-***` route ID for `HttpApiRoute`. Changes to this field trigger replacement.
* `environment_id` - (Optional, Computed, ForceNew) The ID of the environment that the resource is authorized in. The value is also returned through the rule's environment info on refresh.
* `parent_resource_id` - (Optional, Computed, ForceNew) The ID of the parent resource, for example the HTTP API that a route belongs to. The field is only sent on creation and is recovered from the rule on refresh. When the configuration omits it, the server derives the parent resource from the authorized route and echoes it back; the derived value is kept in the state instead of forcing a replacement.
* `resources` - (Optional, Computed) The set of authorized resources, e.g. the tool names for MCP Tool scenarios. This is the only field that can be updated in place, and it is compared by membership: the server may reorder or deduplicate the elements it echoes, which no longer produces a plan diff. The set is recovered from the rule on refresh, and a configuration that omits it keeps the server-derived values. Clearing the set explicitly is rejected by the API; remove the rule and recreate it instead.
* `expire_mode` - (Optional, Computed, ForceNew) The expiration mode of the authorization rule. Valid values: `LongTerm`. Changes to this field trigger replacement.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Consumer Authorization Rule. The format is `<consumer_id>:<consumer_authorization_rule_id>` for individual consumers and `group:<consumer_group_id>:<consumer_authorization_rule_id>` for groups.
* `principal_type` - The principal type of the authorization rule, either `Consumer` or `ConsumerGroup`.
* `expire_status` - The expiration status of the authorization rule.
* `expire_timestamp` - (Number) The expiration time of the authorization rule, in milliseconds, stamped by the server. While only `LongTerm` is supported the server writes its own far-future timestamp, so the value cannot be set from the configuration and never triggers a replacement.
* `deploy_status` - The deployment status of the API in the current environment.
* `create_timestamp` - (Number) The creation timestamp of the authorization rule, in milliseconds.
* `update_timestamp` - (Number) The update timestamp of the authorization rule, in milliseconds.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Consumer Authorization Rule.
* `update` - (Defaults to 5 mins) Used when update the Consumer Authorization Rule.
* `read` - (Defaults to 5 mins) Used when retrieve the Consumer Authorization Rule.
* `delete` - (Defaults to 5 mins) Used when delete the Consumer Authorization Rule.

## Import

APIG Consumer Authorization Rule can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_consumer_authorization_rule.example <consumer_id>:<consumer_authorization_rule_id>
```

For a consumer group, include the literal `group:` prefix.

```shell
$ terraform import alicloud_apig_consumer_authorization_rule.partners group:csg-example:acr-example
```

The post-import refresh recovers `environment_id`, `parent_resource_id` and `resources` from the `QueryConsumerAuthorizationRules` response, so a configuration that sets those ForceNew fields keeps the imported rule in place.

When a rule's response omits part of that context and the configuration still sets it, import the rule with the JSON form, which restores the context explicitly:

```shell
$ terraform import alicloud_apig_consumer_authorization_rule.example '{"consumer_id":"c-xxx","rule_id":"acr-xxx","environment_id":"env-xxx","parent_resource_id":"api-xxx","resources":["weather_query"]}'
```

Specify `rule_id` and exactly one of `consumer_id` and `consumer_group_id`. The fields `environment_id`, `parent_resource_id` and `resources` are optional and may be omitted when the configuration does not set them. Unknown keys are rejected, and `resources` may not repeat an element — the attribute is a set. The imported rule is still verified through the API during the import, and the `environment_id` the rule actually carries wins over the imported one, so a mismatch shows up as a plan diff instead of being hidden.
