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

-> **NOTE:** A standalone policy requires `policy_name`: the CreatePolicy and UpdatePolicy APIs always send the name, so a configuration without it — creating a standalone policy, or removing the name of an existing one — is rejected at plan time. `policy_name` stays optional in the create-and-attach mode.

-> **NOTE:** Importing reads back the policy itself, without the attach fields. Mount points of an imported policy are managed by [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) resources. An imported policy is therefore updated and deleted through the standalone (v2) APIs — the update body carries only `policy_name` and `policy_config` — even when the policy was originally created in the create-and-attach mode. To keep managing an imported policy in a configuration that still declares `gateway_id`, `environment_id`, `attach_resource_type` or `attach_resource_ids`, list those ForceNew fields in `lifecycle.ignore_changes`: otherwise re-declaring them after the import plans a replacement, because the imported state does not carry them. Changing `policy_config` or `policy_name` on an imported policy then updates in place and leaves the existing mount points untouched. Deleting an imported policy whose mount points still exist fails with `Conflict.PolicyAttachmentExist`: the v2 DeletePolicy API the imported state drives refuses to delete an attached policy, so remove the mounts — through [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) resources or otherwise — before destroying it.

-> **NOTE:** Some attach points are environment-independent: a `ServiceTls` policy mounted on a `GatewayService` is reported with `environmentId` `"*"` covering every environment of the gateway, whatever environment the mount was declared with. Declare `environment_id = "*"` for such attach points in [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment); a concrete environment fails with an explicit error at creation time.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_apig_policy&exampleId=23d427ad-45c7-608b-659a-72e2b0f7aed302096f46&activeTab=example&spm=docs.r.apig_policy.0.23d427ad45&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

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

resource "alicloud_apig_service" "default" {
  service_name = "${var.name}svc"
  source_type  = "DNS"
  gateway_id   = alicloud_apig_gateway.default.id
  addresses    = ["httpbin.org:8080"]
}

resource "alicloud_apig_policy" "default" {
  policy_name       = "${var.name}policy"
  policy_class_name = "ServiceTls"
  policy_config     = "{\"enable\":true,\"mode\":\"SIMPLE\",\"sni\":\"aaaa\"}"
}

# A ServiceTls policy mounted on a GatewayService is environment-independent:
# the service reports the attachment's environmentId as "*", covering every
# environment of the gateway.
resource "alicloud_apig_policy_attachment" "default" {
  policy_id            = alicloud_apig_policy.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  environment_id       = "*"
  attach_resource_id   = alicloud_apig_service.default.id
  attach_resource_type = "GatewayService"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_apig_policy&spm=docs.r.apig_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `attach_resource_ids` - (Optional, ForceNew, List) The Mount point id list. Required only in the create-and-attach mode, where the policy is created and attached in one step; omit it to create a standalone policy whose mounts are managed by [`alicloud_apig_policy_attachment`](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment). Must be set together with `attach_resource_type`. **Note: The parameter is immutable after resource creation. It is not returned by the API: after an import the field is absent from state, so a configuration that re-declares it must list it in `lifecycle.ignore_changes` (see the import note above) or Terraform plans a replacement.**
* `attach_resource_type` - (Optional, ForceNew, String) Policies support mount point types. Required only in the create-and-attach mode and must be set together with `attach_resource_ids`. **Note: The parameter is immutable after resource creation. It is not returned by the API: after an import the field is absent from state, so a configuration that re-declares it must list it in `lifecycle.ignore_changes` (see the import note above) or Terraform plans a replacement.**
  - `HttpApi`: HttpApi.
  - `Operation`: the Operation of the HttpApi.
  - `GatewayRoute`: Gateway route.
  - `GatewayService`: Gateway service.
  - `GatewayServicePort`: The Gateway service port.
  - `Domain`: The Gateway Domain name.
  - `Gateway`: Gateway.

  These are the values documented for the create-and-attach API family (`CreateAndAttachPolicy`). Mounting through [alicloud_apig_policy_attachment](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy-attachment) uses the `CreatePolicyAttachment` API instead, whose value set differs: it accepts `Route`, `Service`, `ServicePort` and `LLMApi` and does not accept `GatewayServicePort`.
* `environment_id` - (Optional, ForceNew, String) Environment id. Only used when the policy is created and attached in one step, i.e. when `attach_resource_type` and `attach_resource_ids` are set; it is not sent to the API for a standalone policy. The ForceNew applies regardless: changing the value in the create-and-attach mode, or adding it to a standalone policy together with the attach fields, triggers a replacement of the policy — so omit it for standalone policies instead of relying on it being ignored.
* `gateway_id` - (Optional, ForceNew, String) Gateway id. Only used when the policy is created and attached in one step, i.e. when `attach_resource_type` and `attach_resource_ids` are set; it is not sent to the API for a standalone policy. The ForceNew applies regardless: changing the value in the create-and-attach mode, or adding it to a standalone policy together with the attach fields, triggers a replacement of the policy — so omit it for standalone policies instead of relying on it being ignored.
* `policy_class_name` - (Required, ForceNew, String) policy class name
* `policy_config` - (Required, String) Policy Configuration. The value is a JSON object whose fields depend on `policy_class_name`. For `RateLimit` it holds `unit` (for example `Second` or `Minute`), `limit` (the maximum number of requests allowed per unit, as an integer) and `responseStatusCode` (the status code returned after the limit is exceeded, for example `429`), for example `{"unit":"Second","limit":100,"responseStatusCode":429}`. For `ServiceTls` it holds `mode` (for example `SIMPLE`), `sni` (the Server Name Indication to match) and `enable` (whether the rule takes effect), for example `{"mode":"SIMPLE","sni":"aaaa","enable":true}`.
* `policy_name` - (Optional, String) Policy Name. Required when `attach_resource_type` and `attach_resource_ids` are omitted (standalone mode): the CreatePolicy and UpdatePolicy APIs always carry the name, so a standalone policy must keep one on every write and removing it is rejected at plan time. Optional in the create-and-attach mode.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `policy_class_id` - policy class id.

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
