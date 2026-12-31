---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_access_point"
description: |-
  Provides a Alicloud File Storage (NAS) Access Point resource.
---

# alicloud_nas_access_point

Provides a File Storage (NAS) Access Point resource.

For information about NAS Access Point and how to use it, see [What is Access Point](https://www.alibabacloud.com/help/zh/nas/developer-reference/api-nas-2017-06-26-createaccesspoint).

-> **NOTE:** Available since v1.224.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_nas_access_point&exampleId=f6698004-1118-7c1b-fea3-020deb3be985b4cb4417&activeTab=example&spm=docs.r.nas_access_point.0.f669800411&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "azone" {
  default = "cn-hangzhou-g"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_vpc" "defaultkyVC70" {
  cidr_block  = "172.16.0.0/12"
  description = "接入点测试noRootDirectory"
}

resource "alicloud_vswitch" "defaultoZAPmO" {
  vpc_id     = alicloud_vpc.defaultkyVC70.id
  zone_id    = data.alicloud_zones.default.zones.0.id
  cidr_block = "172.16.0.0/24"
}

resource "alicloud_nas_access_group" "defaultBbc7ev" {
  access_group_type = "Vpc"
  access_group_name = "${var.name}-${random_integer.default.result}"
  file_system_type  = "standard"
}

resource "alicloud_nas_file_system" "defaultVtUpDh" {
  storage_type     = "Performance"
  zone_id          = var.azone
  encrypt_type     = "0"
  protocol_type    = "NFS"
  file_system_type = "standard"
  description      = "AccessPointnoRootDirectory"
}

resource "alicloud_nas_access_point" "default" {
  vpc_id            = alicloud_vpc.defaultkyVC70.id
  access_group      = alicloud_nas_access_group.defaultBbc7ev.access_group_name
  vswitch_id        = alicloud_vswitch.defaultoZAPmO.id
  file_system_id    = alicloud_nas_file_system.defaultVtUpDh.id
  access_point_name = var.name
  posix_user {
    posix_group_id = "123"
    posix_user_id  = "123"
  }
  root_path_permission {
    owner_group_id = "1"
    owner_user_id  = "1"
    permission     = "0777"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_nas_access_point&spm=docs.r.nas_access_point.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `access_group` - (Optional, Computed, String) The name of the permission group. This argument is required for general-purpose NAS file systems and is not supported for Agentic file systems. If omitted, the value returned by the service is retained in state; removing this argument from the configuration does not clear it.
* `access_point_name` - (Optional, String) The name of the access point. Modifying this argument is not supported for Agentic file systems.
* `agentic_space_id` - (Optional, ForceNew, Computed, String, Available since v2.9.0) The ID of the AgenticSpace used by the access point. This argument is required for Agentic file systems, which are available only in specific regions and zones; contact Alibaba Cloud support to confirm the supported zones. The AgenticSpace ID is returned by the NAS AgenticSpace service; create or query an AgenticSpace in the NAS console or with the `CreateAgenticSpace` and `GetAgenticSpace` APIs. When this argument is omitted or removed from the configuration, the value already stored in state is retained and the access point is not unbound or replaced; setting a different value forces resource replacement.
* `enabled_ram` - (Optional, Bool) Specifies whether to enable the RAM policy. Defaults to `false`. Valid values:
  - `true`: The RAM policy is enabled. This value is required when the file system is an Agentic file system.
  - `false`: The RAM policy is disabled. Modifying this argument is not supported for Agentic file systems (set it to `true` when creating an Agentic access point).
* `file_system_id` - (Required, ForceNew, String) The ID of the file system.
* `posix_user` - (Optional, ForceNew, Computed, List) The Posix user. Not supported for Agentic file systems. See [`posix_user`](#posix_user) below.
* `root_path` - (Optional, ForceNew, Computed, String) The root directory of the access point. Not supported for Agentic file systems.
* `root_path_permission` - (Optional, ForceNew, Computed, List) Root permissions. Not supported for Agentic file systems. See [`root_path_permission`](#root_path_permission) below.
* `vswitch_id` - (Required, ForceNew, String) The vSwitch ID.
* `vpc_id` - (Required, ForceNew, String) The ID of the VPC.

---

### `posix_user`

The posix_user supports the following:

* `posix_group_id` - (Optional, ForceNew, Computed, Int) The ID of the Posix user group.
* `posix_secondary_group_ids` - (Optional, ForceNew, Computed, List, Available since v2.9.0) The IDs of the secondary Posix user groups. Configuring this argument is supported since v2.9.0; the list is sent only at creation as a comma-separated `PosixSecondaryGroupIds` value. The service returns the IDs in ascending order, so member order does not affect the resulting state. Changing this argument forces resource replacement. Removing this argument from the configuration keeps the value already stored in state; to clear the groups, set an explicit empty list, which forces resource replacement.
* `posix_user_id` - (Optional, ForceNew, Computed, Int) The Posix user ID.

---

### `root_path_permission`

The root_path_permission supports the following:

* `owner_group_id` - (Optional, ForceNew, Computed, Int) The ID of the primary user group.
* `owner_user_id` - (Optional, ForceNew, Computed, Int) The owner user ID.
* `permission` - (Optional, ForceNew, String) The Portable Operating System Interface for UNIX (POSIX) permission.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<file_system_id>:<access_point_id>`.
* `access_point_id` - (String) The ID of the access point.
* `arn` - (String, Available since v2.9.0) The ARN of the access point.
* `create_time` - (String) The time when the access point was created.
* `domain_name` - (String, Available since v2.9.0) The domain name of the access point.
* `modify_time` - (String, Available since v2.9.0) The time when the access point was modified.
* `posix_user` - The Posix user.
* `region_id` - (String, Available since v1.254.0) The region ID.
* `root_path_status` - (String, Available since v2.9.0) The status of the root directory of the access point. Valid values: `0` (the root directory status is unknown), `1` (the root directory does not exist), `2` (the root directory is normal).
* `status` - (String) The status of the access point. Valid values: `active`, `inactive`, `pending`, `deleting`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Access Point.
* `delete` - (Defaults to 5 mins) Used when delete the Access Point.
* `update` - (Defaults to 5 mins) Used when update the Access Point.

## Import

File Storage (NAS) Access Point can be imported using the id, which consists of file_system_id and access_point_id, e.g.

```shell
$ terraform import alicloud_nas_access_point.example <file_system_id>:<access_point_id>
```
