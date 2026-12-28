---
subcategory: "Bastion Host"
layout: "alicloud"
page_title: "Alicloud: alicloud_bastionhost_policies"
description: |-
  Provides a list of Bastion Host policies to the user.
---

# alicloud_bastionhost_policies

This data source provides the policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.7.0.

## Example Usage

Basic Usage

```terraform
variable "instance_id" {
  description = "ID of the bastion host instance whose policies are listed"
  type        = string
}

data "alicloud_bastionhost_policies" "default" {
  instance_id = var.instance_id
}

output "bastionhost_policy_ids" {
  value = data.alicloud_bastionhost_policies.default.ids
}

output "bastionhost_policy_names" {
  value = data.alicloud_bastionhost_policies.default.names
}
```

Filter the policies by a name regex:

```terraform
data "alicloud_bastionhost_policies" "nameRegex" {
  instance_id = var.instance_id
  name_regex  = "^my-Policy"
}

output "bastionhost_policy_names_by_regex" {
  value = data.alicloud_bastionhost_policies.nameRegex.names
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of policy IDs. Each element is the bare policy ID, or the composite ID (`instance_id:policy_id`) exported by the `alicloud_bastionhost_policy` resource, whose policy ID part is used for matching. An element whose policy ID part is empty matches no policy: a configured list whose every element normalizes this way returns an empty result, not every policy of the instance.
* `instance_id` - (Required, String) The ID of the bastion host instance whose policies are listed.
* `name_regex` - (Optional, String) A regex string to filter results by policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `policy_name` - (Optional, String) Filter by exact policy name.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of policy names.
* `policies` - A list of Bastion Host policies. Each element contains the following attributes:

---

### `policies`

The `policies` supports the following attributes:

* `comment` - (String) The comment of the policy.
* `id` - (String) The ID of the policy.
* `instance_id` - (String) The ID of the bastion host instance the policy belongs to.
* `policy_id` - (String) The ID of the policy.
* `policy_name` - (String) The name of the policy.
* `priority` - (Int) The priority of the policy.
