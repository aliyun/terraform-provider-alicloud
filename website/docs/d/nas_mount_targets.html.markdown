---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_mount_targets"
sidebar_current: "docs-alicloud-datasource-nas-mount-targets"
description: |-
  Provides a list of mns topic subscriptions available to the user.
---

# alicloud_nas_mount_targets

This data source provides MountTargets available to the user.

-> **NOTE:** Available since v1.35.0+.

## Example Usage

```terraform
data "alicloud_nas_zones" "default" {
  file_system_type = "extreme"
}

locals {
  count_size = length(data.alicloud_nas_zones.default.zones)
  zone_id    = data.alicloud_nas_zones.default.zones[local.count_size - 1].zone_id
}

resource "alicloud_vpc" "example" {
  vpc_name   = "terraform-example"
  cidr_block = "172.17.3.0/24"
}

resource "alicloud_vswitch" "example" {
  vswitch_name = alicloud_vpc.example.vpc_name
  cidr_block   = alicloud_vpc.example.cidr_block
  vpc_id       = alicloud_vpc.example.id
  zone_id      = local.zone_id
}

resource "alicloud_nas_file_system" "example" {
  protocol_type    = "NFS"
  storage_type     = "advance"
  file_system_type = "extreme"
  capacity         = "100"
  zone_id          = local.zone_id
}

resource "alicloud_nas_access_group" "example" {
  access_group_name = "access_group_xxx"
  access_group_type = "Vpc"
  description       = "test_access_group"
  file_system_type  = "extreme"
}

resource "alicloud_nas_mount_target" "example" {
  file_system_id    = alicloud_nas_file_system.example.id
  access_group_name = alicloud_nas_access_group.example.access_group_name
  vswitch_id        = alicloud_vswitch.example.id
  vpc_id            = alicloud_vpc.example.id
  network_type      = alicloud_nas_access_group.example.access_group_type
}

data "alicloud_nas_mount_targets" "example" {
  file_system_id    = alicloud_nas_file_system.example.id
  access_group_name = alicloud_nas_mount_target.example.access_group_name
}

output "the_first_mount_target_domain" {
  value = data.alicloud_nas_mount_targets.example.targets.0.id
}
```

## Argument Reference

The following arguments are supported:

* `file_system_id` - (Required, String) The ID of the FileSystem that owns the MountTarget.
* `access_group_name` - (Optional, String) Filter results by a specific AccessGroupName.
* `type` - (Optional, Deprecated in 1.95.0+, String) Field `type` has been deprecated from provider version 1.95.0. New field `network_type` replaces it.
* `network_type` - (Optional, String, Available 1.95.0+) Filter results by a specific network type. Supported values:
  - `Vpc`: Virtual Private Cloud.
* `mount_target_domain` - (Optional, Deprecated in 1.53.+, String) Field `mount_target_domain` has been deprecated from provider version 1.53.0. New field `ids` replaces it.
* `vpc_id` - (Optional, String) Filter results by a specific VpcId.
* `vswitch_id` - (Optional, String) Filter results by a specific VSwitchId.
* `ids` - (Optional, Computed, List, Available 1.53.0+) A list of MountTargetDomain.
* `status` - (Optional, String, Available 1.95.0+) Filter results by the status of mount target. Valid values: `Active`, `Inactive` and `Pending`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of MountTargetDomain.
* `targets` - A list of MountTargetDomains.

---

### `targets`

The targets supports the following attributes:

* `id` - (String) ID of the MountTargetDomain.
* `mount_target_domain` - (String) MountTargetDomain of the MountTarget.
* `type`- (String) Field `type` has been deprecated from provider version 1.95.0. New field `network_type` replaces it.
* `network_type`- (String, Available 1.95.0+) NetworkType of The MountTarget.
* `status`- (String, Available 1.95.0+) The status of the mount target.
* `vpc_id` - (String) VpcId of The MountTarget.
* `vswitch_id` - (String) VSwitchId of The MountTarget.
* `access_group_name` - (String) AccessGroup of The MountTarget.
* `ip_version` - (String) IPVersion of The MountTarget. Valid values: `IPv4` and `DualStack`.
* `dual_stack_mount_target_domain` - (String) DualStackMountTargetDomain of The MountTarget, which is only available when the `ip_version` is `DualStack`.
