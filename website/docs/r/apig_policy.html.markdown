---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_policy"
description: |-
  Provides a Alicloud APIG Policy resource.
---

# alicloud_apig_policy

Provides a APIG Policy resource.

For information about APIG Policy and how to use it, see [What is Policy](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreatePolicy).

-> **NOTE:** Available since v1.292.0.

-> **NOTE:** The resource supports two creation modes. Omitting `attach_resource_type` and `attach_resource_ids` creates a standalone policy, whose mount points are managed by [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment); setting both fields creates the policy and attaches it in one step through the CreateAndAttachPolicy API. The two fields must be set together or omitted together. The two resources manage disjoint bindings: the create-and-attach mode creates one attachment record covering every id in `attach_resource_ids` — a record that covers several resources is managed only here (or outside Terraform), while [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) models a single binding and rejects such a record on create, import and refresh. Do not declare the same mount point in both resources.

-> **NOTE:** Importing backfills the four attachment attributes from the policy's listed attachments (`ListPolicies` with attachments): `attach_resource_ids` aggregates the resource ids that share one attachment scope, while `attach_resource_type`, `gateway_id` and `environment_id` reflect that scope. Declaring the same values in the configuration therefore plans no replacement after an import, and a changed `policy_config` or `policy_name` updates the policy in place. The attributes are computed, so a standalone policy — whose mounts are managed by [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) — also imports and refreshes without a plan diff while the configuration omits them. When the attachment state cannot be verified, or the attachment listing is incomplete, the import fails with an explicit error instead of leaving the `ForceNew` attributes empty; retry once the attachment listing is readable. The import therefore also needs `apig:ListPolicies` permission. An `environment_id` declared for an environment-independent mount is not restored by import (the API reports `*` and the sentinel is never written to the attribute), so it still plans a replacement: omit it, or manage that mount with [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment).

-> **NOTE:** `environment_id` and `gateway_id` are also computed, so removing either from the configuration produces no plan diff; the API request keeps carrying the last known value, and the only way to change the attachment through this resource is to replace it. While the configuration omits them, they follow the live attachment scope, so a mount that moves to another environment or gateway converges instead of forcing a replacement on every plan.

-> **NOTE:** `attach_resource_ids` and `attach_resource_type` are computed as well: changing their declared values replaces the policy (`ForceNew`). The id list compares as a set, so reordering the ids — or importing a policy whose listed ids come back in another order — plans no change, while adding or removing ids still replaces the policy. An explicitly declared empty attach pair (`attach_resource_type = ""` and `attach_resource_ids = []`) is treated like omitting both fields (standalone mode). Removing both fields from a configuration drops the create-and-attach declaration, keeps the recorded mounts in the state and re-applies the standalone rules (a standalone policy requires `policy_name`). To detach the mounts of a create-and-attach policy, replace (taint) the resource or destroy it; the mounts of a standalone policy are detached through [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment).

-> **NOTE:** The delete routes by ownership: the policy is deleted through the v1 `DetachAndDeletePolicy` API only while this resource owns its attachment through the create-and-attach mode — the configuration declares the attach pair, or a successful create/update recorded that this resource wrote the policy through that API (`attach_managed = "managed"` together with the owned scope in `attach_owned_resource_type`, `attach_owned_resource_ids`, `attach_owned_gateway_id` and `attach_owned_environment_id`) — and every listed attachment stays inside that owned scope. A standalone or imported policy, or a policy whose listed attachments include mounts created elsewhere, is deleted through the v2 `DeletePolicy` API, which never detaches foreign mounts; a policy that still has such mounts fails the delete, so remove them first (for example by destroying their [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) resources). The backfilled attachment fields follow the remote state and never widen the owned scope: a mount that replaced the owned one outside Terraform makes the delete fail explicitly instead of detaching it. Deleting such a policy therefore also needs `apig:ListPolicies`: an unverifiable attachment list fails the delete explicitly instead of detaching mounts blindly.

-> **NOTE:** When a policy carries attachments in several scopes (for example a create-and-attach mount plus mounts managed by [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) on other mount points), the single-valued fields can only represent one scope: `attach_resource_type`, `gateway_id`, `environment_id` and `attach_resource_ids` follow the scope this resource declares (or the only listed scope on import), and mounts of another scope neither enlarge `attach_resource_ids` nor overwrite the declared scalars. A policy whose listed attachments span several scopes without a recorded scope leaves the four attributes empty, because no single scope describes them; importing such a policy therefore leaves them empty as well, and a configuration declaring the attach pair plans a replacement.

-> **NOTE:** Some attach points are environment-independent: a `ServiceTls` policy mounted on a `GatewayService` is reported with `environmentId` `"*"` covering every environment of the gateway, whatever environment the mount was declared with. Declare `environment_id = "*"` for such attach points in [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment); a concrete environment fails with an explicit error at creation time. The `"*"` sentinel is never written to `environment_id`; an attachment that becomes environment independent out of band keeps a recorded `environment_id` until the policy is replaced.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_apig_policy&exampleId=23d427ad-45c7-608b-659a-72e2b0f7aed302096f46&activeTab=example&spm=docs.r.apig_policy.0.23d427ad45&intl_lang=EN_US" target="_blank">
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
  vpc_name   = "${var.name}-vpc"
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = "${var.name}-vsw"
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-b"
  cidr_block   = "192.168.15.0/24"
}

resource "alicloud_apig_gateway" "default" {
  gateway_name = "${var.name}-gw"
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  spec         = "apigw.small.x1"
  network_access_config {
    type = "Intranet"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  zone_config {
    select_option = "Auto"
  }
}

resource "alicloud_apig_service" "default" {
  service_name = "${var.name}-svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.default.id
  addresses    = ["httpbin.org:8080"]
}

resource "alicloud_apig_policy" "default" {
  policy_name          = var.name
  policy_class_name    = "ServiceTls"
  policy_config        = "{\"enable\":true,\"mode\":\"SIMPLE\",\"sni\":\"aaaa\"}"
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_type = "GatewayService"
  attach_resource_ids  = [alicloud_apig_service.default.id]
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_apig_policy&spm=docs.r.apig_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `attach_resource_ids` - (Optional, ForceNew, Computed, List) The Mount point id list. Required only in the create-and-attach mode, where the policy is created and attached in one step; omit it to create a standalone policy whose mounts are managed by [`alicloud_apig_policy_attachment`](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment). Must be set together with `attach_resource_type`. **Note: The parameter is immutable after resource creation, and the list order is not significant: only a different set of ids replaces the policy. On import it is backfilled from the policy's listed attachments; a policy without listed attachments leaves it empty.**
* `attach_resource_type` - (Optional, ForceNew, Computed, String) Policies support mount point types. Required only in the create-and-attach mode and must be set together with `attach_resource_ids`. **Note: The parameter is immutable after resource creation. On import it is backfilled from the policy's listed attachments; a policy without listed attachments leaves it empty.**
  - `HttpApi`: HttpApi.
  - `Operation`: the Operation of the HttpApi.
  - `GatewayRoute`: Gateway route.
  - `GatewayService`: Gateway service.
  - `GatewayServicePort`: The Gateway service port.
  - `Domain`: The Gateway Domain name.
  - `Gateway`: Gateway.

  These are the values documented for the create-and-attach API family (`CreateAndAttachPolicy`). Mounting through [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) uses the `CreatePolicyAttachment` API instead, whose value set differs: it accepts `Route`, `Service`, `ServicePort` and `LLMApi` and does not accept `GatewayServicePort`.
* `environment_id` - (Optional, ForceNew, Computed, String) Environment id. Only used when the policy is created and attached in one step, i.e. when `attach_resource_type` and `attach_resource_ids` are set; it is not sent to the API for a standalone policy. The ForceNew applies regardless: changing the value in the create-and-attach mode, or adding it to a standalone policy together with the attach fields, triggers a replacement of the policy — so omit it for standalone policies instead of relying on it being ignored. The API reports `*` for environment-independent attachments; the sentinel is never written to the attribute, which keeps its configured value or stays unset when the configuration omits it.
* `gateway_id` - (Optional, ForceNew, Computed, String) Gateway id. Only used when the policy is created and attached in one step, i.e. when `attach_resource_type` and `attach_resource_ids` are set; it is not sent to the API for a standalone policy. The ForceNew applies regardless: changing the value in the create-and-attach mode, or adding it to a standalone policy together with the attach fields, triggers a replacement of the policy — so omit it for standalone policies instead of relying on it being ignored.
* `policy_class_name` - (Required, ForceNew, String) policy class name
* `policy_config` - (Required, String) The policy configuration as a JSON string. See [Policy configuration formats](https://www.alibabacloud.com/help/en/api-gateway/cloud-native-api-gateway/user-guide/policy-creation-api-guide).
* `policy_name` - (Optional, String) The policy name. Required for standalone policies. In create-and-attach mode, if `policy_class_name` is `IpAccessControl`, `JWTAuth`, `OIDCAuth`, or `ExternalZAuth`, the name is required and must be unique within the same gateway under the current account.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `policy_class_id` - policy class id.
* `attach_declared_resource_type` - (Computed, String, Available since v2.9.0) The `attach_resource_type` the configuration declared on the last create or update. Only a declared scope field is binding: the backfill keeps it while the live mounts match it and never overwrites it.
* `attach_declared_gateway_id` - (Computed, String, Available since v2.9.0) The `gateway_id` the configuration declared on the last create or update, or empty when the configuration omits it.
* `attach_declared_environment_id` - (Computed, String, Available since v2.9.0) The `environment_id` the configuration declared on the last create or update, or empty when the configuration omits it.
* `attach_managed` - (Computed, String, Available since v2.9.0) The attachment ownership recorded by this resource: `managed` after a create or update wrote the policy through the create-and-attach API family, `standalone` after a create through the standalone family, and `imported` after an import. It is empty for a state written before the marker existed, which is classified once on the next read from the recorded attach pair. Only a `managed` policy may be deleted through `DetachAndDeletePolicy`.
* `attach_owned_resource_type` - (Computed, String, Available since v2.9.0) The `attach_resource_type` the resource recorded for its owned attachment. Only a managed policy records it.
* `attach_owned_resource_ids` - (Computed, List, Available since v2.9.0) The mount point ids the resource recorded for its owned attachment. The delete trusts this record instead of the backfilled `attach_resource_ids`, so a refresh never widens the scope the joint detach may touch.
* `attach_owned_gateway_id` - (Computed, String, Available since v2.9.0) The `gateway_id` the resource recorded for its owned attachment.
* `attach_owned_environment_id` - (Computed, String, Available since v2.9.0) The `environment_id` the resource recorded for its owned attachment.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Policy.
* `delete` - (Defaults to 5 mins) Used when delete the Policy.
* `update` - (Defaults to 5 mins) Used when update the Policy.

## Import

APIG Policy can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_policy.example <policy_id>
```
