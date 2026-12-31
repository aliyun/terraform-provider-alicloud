---
subcategory: "PAI Studio"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_resource_group"
description: |-
  Provides an Alibaba Cloud PAI Studio Resource Group resource.
---

# alicloud_pai_resource_group

Provides a PAI Studio Resource Group resource. A resource group is the compute resource pool of PAI (Artificial Intelligence Platform), and it can be connected to a user VPC.

For information about PAI Studio Resource Group and how to use it, see [CreateResourceGroup](https://www.alibabacloud.com/help/en/pai/developer-reference/api-paistudio-2022-01-12-createresourcegroup).

-> **NOTE:** Available since v2.9.0.

-> **Warning:** If the imported resource group has an existing VPC binding, refresh writes that binding to `user_vpc` in state. To preserve the connection, add a `user_vpc` block matching the imported state before applying. Removing or omitting that bound block also requires `unbind = true`; without this explicit confirmation, the plan is rejected and the existing binding is preserved.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example-resource-group"
}

resource "alicloud_pai_resource_group" "default" {
  resource_group_name         = var.name
  description                 = "created by terraform"
  resource_type               = "Ecs"
  computing_resource_provider = "Ecs"
  version                     = "1.0"

  tags = {
    Created = "TF"
  }
}
```

## Argument Reference

The following arguments are supported:

* `resource_group_name` - (Required, String) The name of the PAI resource group.
* `description` - (Optional, String) The description of the PAI resource group. Removing the argument clears the stored description on update.
* `resource_type` - (Optional, Computed, ForceNew, String) The type of the PAI resource group. Valid values: `Ecs`, `Lingjun`. Changing this creates a new resource.
* `computing_resource_provider` - (Optional, Computed, ForceNew, String) The compute resource provider of the PAI resource group. Valid values: `Ecs`, `Lingjun`. Changing this creates a new resource.

  -> **NOTE:** `GetResourceGroup` declares this field but can return it empty. Refresh keeps the configured value when no non-empty value is returned, and `terraform import` leaves it unset in that case. Omit it from such an imported configuration unless a replacement is intended.
* `version` - (Optional, Computed, ForceNew, String) The version of the PAI resource group, effective only when `resource_type` is `Ecs`. Valid values: `1.0`, `2.0`. Changing this creates a new resource.
* `unbind` - (Optional, Bool) Whether to unbind the resource group from its connected VPC. This argument is write-only and is required to be `true` when removing a bound `user_vpc` block on update; a known null or false value is rejected during planning, while an unknown value is deferred to the apply-time guard so the existing binding cannot be detached implicitly. On a resource group without a bound VPC the value is ignored and kept in state. `unbind = true` cannot be combined with a configured `user_vpc` block: the combination is rejected at plan time for create, update and replacement instead of only at update.

  -> **NOTE:** `unbind` is never returned by the API and is not recovered by import.
* `user_vpc` - (Object) The VPC connection of the PAI resource group. When configured, `vpc_id`, `switch_id` and `security_group_id` must be set together, and `unbind` must not be set to `true`. Removing a bound block requires `unbind = true` to explicitly confirm the detach; otherwise the plan is rejected and the existing binding is preserved. After import, either configure the refreshed block to preserve the binding or remove it together with `unbind = true` to detach. The VPC binding (`vpc_id`, `switch_id`, `security_group_id`) cannot be changed while it is connected: remove the block, set `unbind = true` and apply to unbind first, then configure the new block and apply again. Connecting a VPC requires the account to have the PAI service role `AliyunPAIDLCDefaultRole`; otherwise `CreateResourceGroup` fails with `EntityNotExist.Role`. See [`user_vpc`](#user_vpc) below.
* `tags` - (Optional, Computed, Map) The tags of the PAI resource group. Removing `tags` from the configuration keeps the existing remote tags; set `tags = {}` to remove all tags.

---

### `user_vpc`

The `user_vpc` block supports the following arguments:

* `vpc_id` - (Optional, String) The ID of the VPC.
* `switch_id` - (Optional, String) The ID of the vSwitch.
* `security_group_id` - (Optional, String) The ID of the security group.
* `default_route` - (Optional, Computed, String) The default route. Valid values: `eth0` and `eth1`. `eth0` uses the default network interface to access external networks through the public gateway, while `eth1` uses the user elastic network interface to access external networks through the private gateway. When the argument is omitted during another update, the API clears it and the attribute remains unset.
* `role_arn` - (Optional, Computed, String) The RAM role ARN used for OSS access, for example `acs:ram::1234567890:role/AliyunPAIDLCDefaultRole`. When the argument is omitted during another update, the API applies its default role and the returned value is kept.
* `extended_cidrs` - (Computed, List) The extended CIDR blocks of the VPC.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the PAI resource group.
* `region_id` - (String) The region ID of the PAI resource group.
* `status` - (String) The status of the PAI resource group.
* `create_time` - (String) The time the PAI resource group was created, in ISO 8601 UTC format.
* `gmt_modified_time` - (String) The time the PAI resource group was last modified, in ISO 8601 UTC format.
* `creator_id` - (String) The ID of the user who created the PAI resource group.
* `workspace_id` - (String) The ID of the workspace the PAI resource group belongs to.
* `cluster_id` - (String) The ID of the cluster the PAI resource group belongs to.
* `support_rdma` - (Bool) Whether the PAI resource group supports RDMA.
* `resource_type_name` - (String) The resource type name used by the tagging APIs. The value is always `ResourceGroup`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the PAI resource group.
* `read` - (Defaults to 5 mins) Used when reading the PAI resource group.
* `update` - (Defaults to 5 mins) Used when updating the PAI resource group.
* `delete` - (Defaults to 5 mins) Used when deleting the PAI resource group.

## Import

PAI Studio Resource Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_pai_resource_group.example <resource_group_id>
```
