---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_custom_role"
description: |-
  Provides an Alicloud Realtime Compute Custom Role resource.
---

# alicloud_realtime_compute_custom_role

Provides a Realtime Compute custom role resource. A custom role belongs to one project namespace of a Realtime Compute workspace and carries the policies granted directly to it and the policies denied directly by it.

For information about Realtime Compute custom roles and how to use them, see [CreateCustomRole](https://next.api.alibabacloud.com/document/ververica/2022-07-18/CreateCustomRole).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** The composite identifier is `<workspace>:<namespace>:<role_id>`. `workspace`, `namespace` and `role_name` cannot be changed in place: `UpdateCustomRole` does not accept a role name, so changing any of them forces a new role and deletes the old one.

-> **NOTE:** `policy_ids` are the policies granted directly to the role. The computed `policies` attribute reports the effective view, which also contains policies pulled in by the recursive expansion of a direct grant (`source = "SUB_POLICY"`). Obtain policy IDs from the workspace `ListPolicies` API or the Realtime Compute console.

-> **NOTE:** `denied_policy_ids` are the policies denied directly by the role. Denials are not expanded into sub-policies by the service.

-> **NOTE:** `ListCustomRoles` also returns the roles predefined by Realtime Compute (`pre_defined = true`). The resource does not guard them: whether a predefined role can be updated or deleted is decided by the service. Review the `pre_defined` attribute before importing a role, because `terraform apply` and `terraform destroy` will issue `UpdateCustomRole` and `DeleteCustomRole` for imported roles regardless.

## Example Usage

The role is created inside an existing namespace. Policy IDs come from the workspace policy list; the example below expects them as input because they are assigned by the product.

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "vvp_workspace_id" {
  description = "Workspace ID of the Realtime Compute workspace that owns the namespace; for a workspace created by alicloud_realtime_compute_vvp_instance this is its resource_id attribute"
}

variable "vvp_namespace" {
  description = "Name of the project namespace that owns the custom role"
}

variable "policy_ids" {
  description = "IDs of the policies granted directly to the custom role"
  type        = set(string)
}

resource "alicloud_realtime_compute_custom_role" "default" {
  workspace         = var.vvp_workspace_id
  namespace         = var.vvp_namespace
  role_name         = "terraform-example-role"
  description       = "Custom role managed by Terraform"
  policy_ids        = var.policy_ids
  denied_policy_ids = []
}
```

## Argument Reference

The following arguments are supported:

* `workspace` - (Required, ForceNew, String) The ID of the Realtime Compute workspace that owns the namespace, sent as the `workspace` request header. For a workspace created by `alicloud_realtime_compute_vvp_instance`, use its `resource_id` attribute, not its `id`. Leading or trailing whitespace is rejected and is not silently trimmed.
* `namespace` - (Required, ForceNew, String) The name of the project namespace that owns the custom role. The name must start with a lowercase letter, contain only lowercase letters, digits and hyphens, and cannot end with a hyphen.
* `role_name` - (Required, ForceNew, String) The name of the custom role. `UpdateCustomRole` does not accept a role name, so changing it forces a new role and deletes the old one. Leading or trailing whitespace is rejected and is not silently trimmed.
* `policy_ids` - (Required, Set) The IDs of the policies granted directly to the custom role. The role is created with exactly these direct grants. The set is sent as the complete direct-grant set on every update, so removing a member removes that grant. The order of the members is not significant.
* `description` - (Optional, String) The description of the custom role. It can be changed in place; the empty string clears the description. Removing the argument keeps the empty string.
* `denied_policy_ids` - (Optional, Set) The IDs of the policies denied directly by the custom role. It can be changed in place; an empty set removes every direct denial. Removing the argument keeps the empty set.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above. The value is formulated as `<workspace>:<namespace>:<role_id>`.
* `role_id` - (String) The ID assigned to the custom role by Realtime Compute. It is stable for the lifetime of the role.
* `pre_defined` - (Bool) Whether the role is predefined by Realtime Compute.
* `created_at` - (Int) The creation time of the custom role, as a Unix timestamp in seconds.
* `modified_at` - (Int) The last modification time of the custom role, as a Unix timestamp in seconds. It changes in place after each update.
* `policies` - (List) The effective policies of the custom role. See [`policies`](#policies) below.
* `denied_policies` - (List) The directly denied policies of the custom role. See [`denied_policies`](#denied_policies) below.

---

### `policies`

The `policies` element supports the following:

* `policy_id` - (String) The ID of the policy.
* `policy_name` - (String) The name of the policy, for example `SECURITY__LIST_CUSTOM_ROLES`.
* `source` - (String) How the policy became effective. `DIRECT` means the policy was granted directly to the role; `SUB_POLICY` means it was pulled in by the recursive expansion of a directly granted policy's sub-policies. This attribute is read only.

---

### `denied_policies`

The `denied_policies` element supports the following:

* `policy_id` - (String) The ID of the denied policy.
* `policy_name` - (String) The name of the denied policy.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Values use the Go duration syntax, for example `10m` or `1h`; an operation that is not set uses the default shown below:

* `create` - (String, Defaults to `5 mins`) Used when creating the custom role.
* `update` - (String, Defaults to `5 mins`) Used when updating the custom role.
* `delete` - (String, Defaults to `5 mins`) Used when deleting the custom role.

## Import

Realtime Compute Custom Role can be imported using the id, e.g.

```shell
$ terraform import alicloud_realtime_compute_custom_role.example <workspace>:<namespace>:<role_id>
```
