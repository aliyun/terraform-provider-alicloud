---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpc_prefix_list_entry"
sidebar_current: "docs-alicloud-resource-vpc-prefix-list-entry"
description: |-
  Provides a Alicloud Vpc Prefix List Entry resource.
---

# alicloud_vpc_prefix_list_entry

Provides a Vpc Prefix List Entry resource. It manages one CIDR entry of a prefix list independently, so the entries of a single prefix list can be split across Terraform modules and states: one module creates the prefix list, other modules append their own CIDRs.

For information about Vpc Prefix List and how to use it, see [What is Prefix List](https://www.alibabacloud.com/help/zh/virtual-private-cloud/latest/creatvpcprefixlist).

-> **NOTE:** Available since v2.5.0.

~> NOTE: This resource cannot be used together with the `entrys` field of `alicloud_vpc_prefix_list` on the same prefix list. `alicloud_vpc_prefix_list` reconciles `entrys` as a full set: its read records every cloud entry of the list — including entries owned by this resource — in its `entrys` state, so a module whose `alicloud_vpc_prefix_list` does not declare `entrys` will plan the removal of the entries this resource added, and applying it will remove them. When the parent prefix list is managed in a different module or state than the entries (the pattern this resource exists for), declare `lifecycle { ignore_changes = [entrys] }` on `alicloud_vpc_prefix_list` so its plans stop tracking the entries it no longer owns.

~> NOTE: Each CIDR of a prefix list must be owned by exactly one `alicloud_vpc_prefix_list_entry` resource, in one module and one state. Creating a second resource for an existing CIDR does not add another entry: it is rejected, and re-adding a CIDR only changes its description. To start managing an existing entry from another state, use `terraform import`.

~> NOTE: `max_entries` is owned by `alicloud_vpc_prefix_list`. Reserve enough capacity there before adding entries from other modules, otherwise creation fails with `OperationFailed.CidrCountExceedMaxCount`.

~> NOTE: Every entry change re-pushes the full CIDR list to all resources associated with the prefix list (route tables, network ACLs) and waits for convergence. For large or centrally-managed lists (roughly 100+ entries), prefer the inline `entrys` field of `alicloud_vpc_prefix_list`.

~> NOTE: Concurrent writes to entries of the same prefix list are serialized only within a single `terraform apply`: an in-process lock coordinates the `count`/`for_each` instances of this resource that run in the same provider process. Entries managed by separate modules, states, or provider processes — the cross-module scenario this resource exists for — are not coordinated by any lock; their concurrent writes rely on the provider retrying the ModifyVpcPrefixList concurrency errors instead.

~> NOTE: The entry is resolved in the provider's current region. A prefix list ID that does not exist in that region — for example after a region misconfiguration — reads as not found, and the next plan removes the entry from the state without touching the cloud, the same as the SDKv2 resource.

~> NOTE: This resource applies only to user-created, non-shared prefix lists. Operations on system prefix lists or shared prefix lists are rejected with `OperationDenied.SystemPrefixList` or `OperationFailed.OperateShareResource`. Prefix lists created from ECS instances answer writes with `ResourceNotFound.PrefixList`: the backend's denial is renamed on the wire, so the code reads as "no such prefix list" even though the list exists.

## Example Usage

The following example shows the cross-module scenario this resource exists for: module `prefix-list` owns the prefix list itself, while module `app` appends the CIDRs of its own vSwitches to that list. Each module has its own state, and neither overwrites the other's entries.

Module A (`prefix-list`) — create the list and reserve capacity:

```terraform
variable "name" {
  description = "Name of the prefix list this module owns."
  type        = string
}

resource "alicloud_vpc_prefix_list" "default" {
  prefix_list_name = var.name
  ip_version       = "IPV4"
  max_entries      = 50

  lifecycle {
    ignore_changes = [entrys]
  }
}
```

Module B (`app`) — append this module's vSwitch CIDRs to the list created by module A:

```terraform
variable "prefix_list_id" {
  description = "Prefix list ID owned by module A."
  type        = string
}

variable "vswitch_cidrs" {
  type = map(string)
}

resource "alicloud_vpc_prefix_list_entry" "default" {
  for_each = var.vswitch_cidrs

  prefix_list_id = var.prefix_list_id
  cidr           = each.value
  description    = "vswitch-${each.key}"
}
```

## Argument Reference

The following arguments are supported:

* `prefix_list_id` - (Required, ForceNew, String) The ID of the prefix list that holds the entry. The prefix list must be a user-created, non-shared prefix list in the current region.
* `cidr` - (Required, ForceNew, String) The CIDR block of the entry. Its address family must match the `ip_version` of the prefix list. The API requires the canonical spelling of a CIDR, so non-canonical IPv6 forms (for example `2408:4004:0000::/48`) are sent in canonical form (`2408:4004::/48`); the configured spelling is preserved in the state and the ID, and reads match the cloud entry by network equality.
* `description` - (Optional, String) The description of the CIDR entry. It must be 1 to 128 characters in length, cannot start with `http://` or `https://`, and cannot contain line terminators or characters outside the Unicode Basic Multilingual Plane; plan-time validation rejects those spellings that the backend would reject with `IllegalParam.CidrName`. Changing the description updates the entry in place without replacing it. An entry can also be created without a description. However, clearing the description of an entry that already has one is not supported and is rejected at plan time: the API has no native way to clear a description, and emulating it by removing and re-adding the entry is not atomic.

  ~> **WARNING:** Do not remove `description` from the configuration of an entry that already has one. Terraform rejects the change with an error and sends nothing to the cloud, so the entry keeps its description. This rejection is deliberate: the API has no non-destructive way to clear a description. If you truly need an entry without a description, the only option is to delete the entry and create it again yourself (remove the resource, apply, then re-add it without `description`). That is a **destructive manual operation, not a workaround Terraform performs automatically**: the CIDR temporarily disappears from the prefix list while route tables and network ACLs associated with the list still reference it, and the delete and re-add are not atomic — if the re-add fails, the entry stays missing until you retry. Never script it as a routine description update.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in format `<prefix_list_id>#<cidr>`, for example `pl-4gw8vnh0q2b7xxxxxxxx#10.0.0.0/8`.
* `region_id` - (String) The region ID of the prefix list the entry belongs to.
* `status` - (String) The status of the parent prefix list (`Created`, `Modifying`, or `Deleted`). Entries have no status of their own; the parent list's status is the only convergence signal.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 10 mins) Used when adding the entry.
* `update` - (Defaults to 5 mins) Used when renaming the entry.
* `delete` - (Defaults to 10 mins) Used when removing the entry.

## Import

Vpc Prefix List Entry can be imported using the id, e.g.

```shell
$ terraform import alicloud_vpc_prefix_list_entry.example 'pl-4gw8vnh0q2b7xxxxxxxx#10.0.0.0/8'
```
