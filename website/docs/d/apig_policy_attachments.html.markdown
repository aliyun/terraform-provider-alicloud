---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_policy_attachments"
sidebar_current: "docs-alicloud-datasource-apig-policyattachments"
description: |-
  Provides a list of Apig Policy Attachments owned by an Alibaba Cloud account.
---

# alicloud_apig_policy_attachments

This data source provides Apig Policy Attachment available to the user.[What is Policy Attachment](https://next.api.alibabacloud.com/document/APIG/2024-03-27/ListPolicies)

-> **NOTE:** Available since v2.5.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

data "alicloud_apig_policy_attachments" "default" {
  attach_resource_type = "HttpApi"
}

output "policy_attachment_ids" {
  value = data.alicloud_apig_policy_attachments.default.ids
}
```

## Argument Reference

The following arguments are supported:
* `attach_resource_id` - (Optional) The ID of the attached resource.
* `attach_resource_type` - (Optional) The type of the attached resource. Valid values: `Domain`, `Gateway`, `GatewayRoute`, `GatewayService`, `HttpApi`, `Operation`, `Route`, `Service`, `ServicePort`, `LLMApi`. The value set is the `CreatePolicyAttachment` API enum and differs from the create-and-attach mode of [`alicloud_apig_policy`](https://www.alibabacloud.com/help/en/terraform/provider/resources/alicloud-apig-policy), which accepts `GatewayServicePort` and does not accept `Route`, `Service`, `ServicePort` or `LLMApi`.
* `environment_id` - (Optional) The environment ID to which the policies are attached.
* `gateway_id` - (Optional) The gateway ID to which the policies are attached.
* `ids` - (Optional, Computed) A list of Policy Attachment IDs.
* `name_regex` - (Optional) A regex string to filter results by policy name.
* `output_file` - (Optional) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:
* `attachments` - A list of Policy Attachment Entries. Each element contains the following attributes:
  * `id` - The ID of the Policy Attachment.
  * `policy_attachment_id` - The policy attachment ID.
  * `policy_id` - The policy ID.
  * `gateway_id` - The gateway ID to which the policy is attached.
  * `environment_id` - The environment ID to which the policy is attached. The value is `*` when the attached resource is environment-independent.
  * `attach_resource_id` - The ID of the attached resource. An attachment entry may carry several attached resource IDs (`attachResourceIds`); this field reports the singular `attachResourceId` when present, otherwise the first non-empty entry of the list.
  * `attach_resource_type` - The type of the attached resource.
