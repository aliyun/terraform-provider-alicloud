---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_policy_versions"
sidebar_current: "docs-alicloud-datasource-resource-manager-policy-versions"
description: |-
    Provides a list of Resource Manager Policy Versions to the user.
---

# alicloud_resource_manager_policy_versions

This data source provides the Resource Manager Policy Versions of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.85.0.

## Example Usage

```terraform
data "alicloud_resource_manager_policy_versions" "default" {
  policy_name = "tf-example"
  policy_type = "Custom"
}

output "first_policy_version_id" {
  value = "${data.alicloud_resource_manager_policy_versions.default.versions.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of policy version IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `policy_name` - (Required, String) The name of the policy.
* `policy_type` - (Required, String) The type of the policy. Valid values:`Custom` and `System`.
* `enable_details` -(Optional, Bool, Available in v1.114.0+) Default to `false`. Set it to true can output more details.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of policy version IDs.
* `versions` - A list of policy versions.

---

### `versions`

The versions supports the following attributes:

* `id` - (String) The ID of the resource, the value is `<policy_name>`:`<version_id>`.
* `version_id`- (String) The ID of the policy version.
* `is_default_version`- (Bool) Indicates whether the policy version is the default version.
* `policy_document`- (String, Available in v1.114.0+) The policy document of the policy version.
