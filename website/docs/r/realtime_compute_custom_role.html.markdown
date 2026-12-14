---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_custom_role"
description: |-
  Provides a Alicloud Realtime Compute Custom Role resource.
---

# alicloud_realtime_compute_custom_role

Provides a Realtime Compute Custom Role resource.

For information about Realtime Compute Custom Role and how to use it, see [What is Custom Role](https://next.api.alibabacloud.com/document/ververica/2022-07-18/CreateCustomRole).

-> **NOTE:** Available since v2.5.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_oss_buckets" "default" {
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  vvp_instance_name = var.name
  storage {
    oss {
      bucket = data.alicloud_oss_buckets.default.buckets.0.name
    }
  }
  vpc_id      = alicloud_vpc.default.id
  vswitch_ids = [alicloud_vswitch.default.id]
  resource_spec {
    cpu       = "8"
    memory_gb = "32"
  }
  payment_type = "PayAsYouGo"
  zone_id      = alicloud_vswitch.default.zone_id
}

resource "alicloud_realtime_compute_custom_role" "default" {
  resource_id = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace   = "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default"
  role_name   = "${var.name}-role"
  description = var.name
  policy_ids  = ["<policy_id>"]
}
```

## Argument Reference

The following arguments are supported:

* `resource_id` - (Required, ForceNew) The workspace ID.
* `namespace` - (Required, ForceNew) The name of the namespace.
* `role_name` - (Required, ForceNew) The name of the custom role.
* `description` - (Optional) The description of the custom role.
* `policy_ids` - (Required, Set) The list of IDs of the policies that are directly granted to the role.
* `denied_policy_ids` - (Optional, Set) The list of IDs of the policies that are directly denied to the role.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of Custom Role. It formats as `<resource_id>:<namespace>:<role_id>`.
* `role_id` - The ID of the custom role.
* `pre_defined` - Whether the role is a predefined role.
* `created_at` - The time when the role was created. It is a Unix timestamp in seconds.
* `modified_at` - The time when the role was last modified. It is a Unix timestamp in seconds.
* `policies` - The list of effective granted policies. Each element contains the following attributes:
  * `policy_id` - The ID of the policy.
  * `policy_name` - The name of the policy.
  * `source` - The source of the policy. Valid values: `DIRECT` (directly assigned) and `SUB_POLICY` (expanded from a sub-policy of a directly assigned policy).
* `denied_policies` - The list of directly denied policies. Each element contains the following attributes:
  * `policy_id` - The ID of the policy.
  * `policy_name` - The name of the policy.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Custom Role.
* `update` - (Defaults to 5 mins) Used when update the Custom Role.
* `delete` - (Defaults to 5 mins) Used when delete the Custom Role.

## Import

Realtime Compute Custom Role can be imported using the id, e.g.

```shell
$ terraform import alicloud_realtime_compute_custom_role.example <resource_id>:<namespace>:<role_id>
```
