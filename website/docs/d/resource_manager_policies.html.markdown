---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_policies"
sidebar_current: "docs-alicloud-datasource-resource-manager-policies"
description: |-
    Provides a list of Resource Manager Policies to the user.
---

# alicloud_resource_manager_policies

This data source provides the Resource Manager Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.86.0.

## Example Usage

```terraform
data "alicloud_resource_manager_policies" "example" {
  name_regex  = "tftest"
  policy_type = "Custom"
}

output "first_policy_id" {
  value = "${data.alicloud_resource_manager_policies.example.policies.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Resource Manager Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `policy_type` - (Optional, String) The type of the policy. If you do not specify this parameter, the system lists all types of policies. Valid values: `Custom` and `System`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of policy IDs.
* `names` - (List) A list of policy names.
* `policies` - A list of policies.

---

### `policies`

The policies supports the following attributes:

* `id` - (String) The ID of the policy.
* `policy_name`- (String) The name of the policy.
* `policy_type`- (String) The type of the policy.
* `description` - (String) The description of the policy.
* `update_date` - (String) The time when the policy was updated.
* `default_version` - (String) The default version of the policy.
* `attachment_count` - (Int) The number of times the policy is referenced.
