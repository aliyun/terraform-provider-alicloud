---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_policy_attachment"
description: |-
  Provides a Alicloud APIG Policy Attachment resource.
---

# alicloud_apig_policy_attachment

Provides a APIG Policy Attachment resource.

Attaches a policy to a single APIG resource such as an HTTP API, route, service, domain or the gateway itself.

For information about APIG Policy Attachment and how to use it, see [What is Policy Attachment](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreatePolicyAttachment).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** When the service reports the policy as already attached (`Conflict.PolicyAttachConflict`), the provider never takes the conflicting attachment over. It cannot prove the attachment came from this apply: `CreatePolicyAttachment` carries no idempotency token, and neither `GetPolicyAttachment` nor the `ListPolicies` attachment entries report a creation timestamp or any request attribution. A conflict that follows a create request whose response was lost (a transport failure or a client timeout, retried automatically) is therefore ambiguous — the attachment may have been created by that lost request, or may have pre-existed it, and the service offers no way to tell the two apart — while a conflict observed without any lost response means every dispatched request carried an explicit server verdict and the attachment already existed before this apply, for example one created by `alicloud_apig_policy` with `attach_resource_ids` on the same attach point. Either way the create fails with an identifiable error that names the conflicting attachment id when `ListPolicies` reports one and leaves the remote attachment untouched: taking over an attachment this configuration never declared would make a later destroy of this resource remove policy bindings the configuration never declared. Import it (`terraform import alicloud_apig_policy_attachment.<name> <id>`) to manage it in this configuration — the recovery path to use when the attachment really was created by this apply and only its response was lost — or remove it on the server, then apply again. A create whose response was lost and whose final error is not the conflict a repeat would meet reports the unknown write result the same way: the error names the attachment `ListPolicies` reports on the attach point, if any, directs the same import-or-remove recovery, and nothing is written to the state. If the conflicting attachment cannot be resolved, the error reports the full attach point so the remote attachment can be removed or imported manually. Attachments whose `ListPolicies` `environmentId` is `"*"` (environment-independent, covering every environment) are never taken over: they conflict with every environment but cannot be taken over by a resource that models a single `environment_id`, so the create fails with an explicit error describing the wildcard attachment — naming its id when `ListPolicies` reports one — instead. Attachments that cover more than the one resource declared in `attach_resource_id` are the same kind of exception, and they are where this resource's single-binding contract is enforced. `attach_resource_id` must be the ID of exactly one resource — the value is sent verbatim to `CreatePolicyAttachment`, which accepts exactly one ID, and a comma-joined value is rejected at plan time. A record that covers several resources — one created by `alicloud_apig_policy` with `attach_resource_ids`, or any attachment the server reports with a comma-joined `attachResourceId` or an `attachResourceIds` list — is never taken over: `DeletePolicyAttachment` removes the whole attachment, so managing such a record here would remove the policy bindings of every resource it covers instead of only the declared one, and the `GetPolicyAttachment` read-back would report an `attach_resource_id` the plan does not declare. The create fails with an explicit error describing the mismatching attachment scope — naming its id when `ListPolicies` reports one — and the same guard rejects the record on import and on refresh (including the refresh of a state an older revision of this resource recorded against such a record), always leaving the remote attachment untouched. Manage an attachment that must cover several resources with the create-and-attach mode of [alicloud_apig_policy](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy) and `attach_resource_ids`, or outside Terraform; do not declare the same binding in both resources.

-> **NOTE:** An environment-independent mount — for example an `IpAccessControl` policy attached to a whole `Gateway` — is declared at create time by omitting `environment_id`: the request then carries no `environmentId`, the service assigns the mount scope, and the value the service reports is recorded in the state. `ListPolicies` documents the `"*"` value of an attachment entry as covering every environment. Because the recorded value is kept while the argument stays omitted, removing `environment_id` from an existing attachment does not change its mount scope: to change the scope of an existing attachment, declare the new value or destroy and recreate the attachment. An attachment replaced for another reason (for example a changed `policy_id`) is created again with the argument still omitted, so the service assigns its new mount scope. Declaring a concrete environment for an environment-independent mount does not change what the service reports: the created attachment still reads back as environment-independent, and the create fails with an explicit error instead of silently recording a value that diverges from the server. The created attachment of a failed apply is kept trackable (its `id` is recorded and the resource is tainted), so removing `environment_id` from the configuration and applying again destroys and recreates the attachment with the environment-independent scope the server reports.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = data.alicloud_vpcs.default.ids.0
  }
  vswitch {
    vswitch_id = data.alicloud_vswitches.default.ids.0
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = "${var.name}gw"
  spec         = "apigw.small.x1"
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = "${var.name}api"
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/${var.name}"
}

# The policy is created standalone and mounted on the HTTP API below.
resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "RateLimit"
  policy_config     = "{\"limit\":100,\"responseStatusCode\":429,\"unit\":\"Second\"}"
}

resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  attach_resource_id   = alicloud_apig_http_api.default.id
  attach_resource_type = "HttpApi"
}

# A Gateway-level mount covers the whole gateway, so environment_id is
# omitted: the service assigns the environment-independent scope and the
# provider records the value it reports.
resource "alicloud_apig_policy" "gateway" {
  policy_name       = "${var.name}gateway-policy"
  policy_class_name = "IpAccessControl"
  policy_config = jsonencode({
    enable                      = true
    ipAccessControlContent      = "192.168.1.0/24,10.0.0.1"
    ipAccessControlResourceName = "${var.name}gw"
    ipAccessControlResourceType = "Gateway"
    ipAccessControlType         = "White"
    name                        = "${var.name}-ipacl"
    protocolLayer               = "L7"
  })
}

resource "alicloud_apig_policy_attachment" "gateway" {
  policy_id            = alicloud_apig_policy.gateway.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_id   = alicloud_apig_gateway.default.id
  attach_resource_type = "Gateway"
}
```

## Argument Reference

The following arguments are supported:

* `attach_resource_id` - (Required, ForceNew, String) The ID of the single resource to which the policy is attached. The value is sent verbatim to `CreatePolicyAttachment`, which accepts exactly one ID; a comma-separated value is rejected at plan time. To attach a policy to several resources in one step, use the create-and-attach mode of [`alicloud_apig_policy`](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy) with `attach_resource_ids` instead — an attachment record that covers several resources is not managed by this resource (create, import and refresh all reject it).
* `attach_resource_type` - (Required, ForceNew, String) The type of the resource to which the policy is attached. Common values accepted by `CreatePolicyAttachment` are `Domain`, `Gateway`, `GatewayRoute`, `GatewayService`, `HttpApi`, `Operation`, `Route`, `Service`, `ServicePort`, `LLMApi`. Other values such as `AgentApi`, which the API can accept and return, are also passed through: the field is not restricted at plan time. This value list differs from the create-and-attach mode of [`alicloud_apig_policy`](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy), which accepts `GatewayServicePort` and does not accept `Route`, `Service`, `ServicePort` or `LLMApi`.
* `environment_id` - (Optional, Computed, ForceNew, String) The environment ID. Omit it when creating an environment-independent mount (for example a whole `Gateway`): the create request then carries no `environmentId`, the service assigns the mount scope (see the NOTE above), and the value it reports is recorded in the state. On an existing attachment the omitted argument keeps the recorded value while the attachment is not replaced; an attachment replaced because another field changed is created again without `environmentId`, so the service assigns its new mount scope. Declare a different value or replace the attachment to change its mount scope. Changes to this field trigger replacement.
* `gateway_id` - (Required, ForceNew, String) The gateway instance ID.
* `policy_id` - (Required, ForceNew, String) The policy ID.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Policy Attachment. The value is the policy attachment ID.
* `config` - The attachment configuration of the policy, in JSON string format.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Policy Attachment.
* `delete` - (Defaults to 5 mins) Used when delete the Policy Attachment.

## Import

APIG Policy Attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_policy_attachment.example <policy_attachment_id>
```

-> **NOTE:** An attachment whose import covers several resources fails instead of recording it in the state: `GetPolicyAttachment` reports such a record with a comma-joined `attachResourceId` or an `attachResourceIds` list, forms a single binding cannot carry, and `DeletePolicyAttachment` would remove every covered binding on destroy. The remote attachment is left untouched — remove the state entry instead (`terraform state rm`) and manage multi-resource attachments with `alicloud_apig_policy` and `attach_resource_ids` or outside Terraform.
