---
subcategory: "Bastion Host"
layout: "alicloud"
page_title: "Alicloud: alicloud_bastionhost_policy"
description: |-
  Provides a Bastion Host policy resource.
---

# alicloud_bastionhost_policy

Provides a Bastion Host policy resource. A policy groups a set of rules of a bastion host instance and places them at a common priority.

-> **NOTE:** Available since v2.7.0.

## Example Usage

Basic Usage

```terraform
variable "instance_id" {
  description = "ID of the bastion host instance that owns the policy"
  type        = string
}

variable "name" {
  default = "tf_example"
}

resource "alicloud_bastionhost_policy" "default" {
  instance_id = var.instance_id
  policy_name = var.name
  comment     = var.name
  priority    = 5
}
```

## Argument Reference

The following arguments are supported:

* `comment` - (Optional, String) The comment of the policy. It must be 0 to 500 characters in length. Removing it from the configuration leaves the comment unchanged; set `comment = ""` to clear the comment. The API keeps a cleared or never-set comment as an empty string, so a policy without a comment reads back `comment = ""`.
* `instance_id` - (Required, ForceNew, String) The ID of the bastion host instance where the policy is created.
* `policy_name` - (Required, String) The name of the policy. It must be 1 to 128 characters in length.
* `priority` - (Optional, Int) The priority of the policy. Valid values: `1` to `100`. The default value is `1`. A smaller value stands for a higher priority.
* `project_id` - (Optional, ForceNew, Int) The ID of the project the bastion host instance belongs to. `0` or omitted means the policy is not scoped to any project; values below `0` are rejected. `GetPolicy` does not return this field, so the provider keeps the applied value in the state instead of refreshing it; removing it from the configuration keeps the previously applied scope, and changing the configured value forces a new resource.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of the policy. The value formats as `<instance_id>:<policy_id>`.
* `priority` - The priority of the policy, read back from the instance.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration-0-11/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the policy.
* `update` - (Defaults to 5 mins) Used when updating the policy.
* `delete` - (Defaults to 5 mins) Used when deleting the policy.

## Import

Bastion Host policy can be imported using the id, which consists of instance_id and policy_id, e.g.

```shell
$ terraform import alicloud_bastionhost_policy.example <instance_id>:<policy_id>
```

**NOTE:** The import ID does not carry `project_id` and `GetPolicy` does not return it, so a policy scoped to a project cannot be imported correctly: the read after the import has no project scope, so a project-scoped policy is not found and the import fails. Only policies outside any project (the default `project_id = 0` scope) are importable.
