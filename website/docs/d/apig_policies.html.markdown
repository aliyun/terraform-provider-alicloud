---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_policies"
sidebar_current: "docs-alicloud-datasource-apig-policies"
description: |-
  Provides a list of Apig Policy owned by an Alibaba Cloud account.
---

# alicloud_apig_policies

This data source provides Apig Policy available to the user.[What is Policy](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreateAndAttachPolicy)

-> **NOTE:** Available since v1.292.0.

## Example Usage

```terraform
variable "gateway_id" {
  description = "The ID of an existing APIG gateway"
  type        = string
}

data "alicloud_apig_policies" "default" {
  gateway_id = var.gateway_id
}

output "first_policy_id" {
  value = data.alicloud_apig_policies.default.policies[0].policy_id
}
```

## Argument Reference

The following arguments are supported:

* `attach_resource_ids` - (Optional, String) The ID of the attach point resource to filter policies by.
* `attach_resource_type` - (Optional, String) Policies support mount point types. Valid values: `HttpApi`, `Operation`, `GatewayRoute`, `GatewayService`, `GatewayServicePort`, `Domain`, `Gateway`.
* `environment_id` - (Optional, String) Environment id.
* `gateway_id` - (Optional, String) Gateway id.
* `ids` - (Optional, Computed, List) A list of Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` to output more details about resource attributes that belong to this policy.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Policy names.
* `policies` - A list of Policy Entries.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) The ID of the Policy.
* `policy_id` - (String) The first ID of the resource.
* `policy_name` - (String) Policy name.
* `policy_class_id` - (String) Policy class id.
* `policy_class_name` - (String) Policy class name.
* `policy_config` - (String) Policy configuration.
* `attach_resource_ids` - (List) The Mount point id list.
* `attach_resource_type` - (String) The mount point type of the policy.
* `environment_id` - (String) Environment id.
* `gateway_id` - (String) Gateway id.
* `policy_attachment_id` - (String) Policy attachment id.
