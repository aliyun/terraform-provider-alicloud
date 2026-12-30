---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_file_system"
description: |-
  Provides a Alicloud File Storage (NAS) File System resource.
---

# alicloud_nas_file_system

Provides a File Storage (NAS) File System resource.

File System Instance.

For information about File Storage (NAS) File System and how to use it, see [What is File System](https://www.alibabacloud.com/help/en/nas/developer-reference/api-nas-2017-06-26-createfilesystem).

-> **NOTE:** Available since v1.33.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_nas_file_system&exampleId=e4c2e56e-d616-5a3d-e56d-56aa3caacf29cd5c0a18&activeTab=example&spm=docs.r.nas_file_system.0.e4c2e56ed6&intl_lang=EN_US" target="_blank">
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

data "alicloud_nas_zones" "default" {
  file_system_type = "standard"
}

resource "alicloud_nas_file_system" "default" {
  protocol_type    = "NFS"
  storage_type     = "Capacity"
  description      = var.name
  encrypt_type     = 1
  file_system_type = "standard"
  recycle_bin {
    status        = "Enable"
    reserved_days = "10"
  }
  nfs_acl {
    enabled = true
  }
  zone_id = data.alicloud_nas_zones.default.zones.0.zone_id
}
```

CPFS Usage

A CPFS file system is created inside a VPC, so `vpc_id` and `vswitch_id` are required. `capacity` and `zone_id` are also required for CPFS.

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_nas_file_system&exampleId=88a4c7e1-1b7d-80e1-393c-0807b82608b0552656ad&activeTab=example&spm=docs.r.nas_file_system.1.88a4c7e11b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "alicloud_nas_file_system" "cpfs" {
  protocol_type    = "cpfs"
  storage_type     = "advance_100"
  file_system_type = "cpfs"
  capacity         = 3600
  zone_id          = "cn-hangzhou-i"
  # vpc_id and vswitch_id are required when file_system_type = cpfs
  vpc_id     = "vpc-xxxxxxxxxxxxxxxxxxxxx"
  vswitch_id = "vsw-xxxxxxxxxxxxxxxxxxxxx"
}
```

AgenticFS Usage

An AgenticFS file system uses the `standard` file system type with `storage_type = "Agentic"`. The general-purpose NAS features `recycle_bin`, `nfs_acl` and `smb_acl` are not supported.

```terraform
resource "alicloud_nas_file_system" "agentic" {
  protocol_type    = "NFS"
  storage_type     = "Agentic"
  file_system_type = "standard"
  description      = "terraform-example"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_nas_file_system&spm=docs.r.nas_file_system.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `auto_upgrade_config` - (Optional, Computed, List, Available since v2.1.0) The automatic capacity expansion configuration. Only cpfsse file systems support this feature. See [`auto_upgrade_config`](#auto_upgrade_config) below.

* `capacity` - (Optional, Computed, Int, Available since v1.140.0) File system capacity.

  Unit: GiB, required and valid when FileSystemType = extreme or cpfs.

  For optional values, please refer to the actual specifications on the purchase page:
  - [Fast NAS Pay-As-You-Go Page](https://common-buy.aliyun.com/?commodityCode=nas_extreme_post#/buy)
  - [Fast NAS Package Monthly Purchase Page](https://common-buy.aliyun.com/?commodityCode=nas_extreme#/buy)
  - [Parallel File System CPFS Pay-As-You-Go Purchase Page](https://common-buy.aliyun.com/?commodityCode=nas_cpfs_post#/buy)
  - [Parallel File System CPFS Package Monthly Purchase Page](https://common-buy.aliyun.com/?commodityCode=cpfs#/buy)

* `description` - (Optional, String) File system description.

  Restrictions:
  - 2~128 English or Chinese characters in length.
  - Must start with upper and lower case letters or Chinese, and cannot start with 'http://' and `https`.
  - Can contain numbers, colons (:), underscores (_), or dashes (-).

  -> **NOTE:** For `standard` file system types, the NAS server writes `description` asynchronously after the file system is created. The Provider waits for this field to be persisted before the first read so that the value is correctly populated in state.

* `encrypt_type` - (Optional, ForceNew, Computed, Int, Available since v1.121.2) Whether the file system is encrypted.

  Use the KMS service hosting key to encrypt and store the file system disk data. When reading and writing encrypted data, there is no need to decrypt it.

  Defaults to `0`. Valid values:
  - `0`: not encrypted.
  - `1`: NAS managed key. NAS managed keys are supported when FileSystemType = standard or extreme.
  - `2`: User management key. You can manage keys only when FileSystemType = extreme.

* `file_system_type` - (Optional, ForceNew, Computed, String, Available since v1.140.0) File system type.

  Defaults to `standard`. Valid values:
  - `standard`: Universal NAS
  - `extreme`: extreme NAS
  - `cpfs`: file storage CPFS
  - `cpfsse`: file storage CPFS Smart Edition

  -> **NOTE:** Whether the network fields `vpc_id` and `vswitch_id` must be configured depends on `file_system_type`. Only CPFS file systems create a resource inside a VPC; for `standard` and `extreme` these fields are reserved by the interface and have not taken effect, so they should be left unset. The configuration rule for each `file_system_type` is as follows:
  - `standard` / `extreme`: do not configure `vpc_id` or `vswitch_id` (reserved by the interface, not effective).
  - `cpfs`: both `vpc_id` and `vswitch_id` are required.
  - `cpfsse`: `vpc_id` is required; `vswitch_id` is not required.

* `keytab` - (Optional, String, Available since v1.248.0) String of keytab file content encrypted by base64

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.

* `keytab_md5` - (Optional, String, Available since v1.248.0) String of the keytab file content encrypted by MD5

  -> **NOTE:** This parameter only applies during resource update. If modified in isolation without other property changes, Terraform will not trigger any action.

* `kms_key_id` - (Optional, ForceNew, Computed, String, Available since v1.140.0) The ID of the KMS key.

  This parameter is required only when EncryptType = 2.

* `nfs_acl` - (Optional, Computed, List, Available since v1.236.0) NFS ACL See [`nfs_acl`](#nfs_acl) below.

* `options` - (Optional, Computed, List, Available since v1.248.0) Option. See [`options`](#options) below.

* `protocol_type` - (Required, ForceNew, String) File transfer protocol type. Valid values: `NFS`, `SMB`, `cpfs`.
  - When FileSystemType = standard, the values are NFS and SMB.
  - When FileSystemType = extreme, the value is NFS.
  - When FileSystemType = cpfs, the value is cpfs.

* `recycle_bin` - (Optional, Computed, List) Recycle Bin See [`recycle_bin`](#recycle_bin) below.

* `redundancy_type` - (Optional, ForceNew, Computed, String, Available since v1.267.0) Storage redundancy type. Only effective for General CPFS. Options: Locally Redundant Storage (LRS), Zone-Redundant Storage (ZRS). Defaults to `LRS`. Valid values: `LRS`, `ZRS`.

* `redundancy_vswitch_ids` - (Optional, ForceNew, List, Available since v1.267.0) Redundancy vSwitch ID list. Only set when the file system's storage redundancy type is Zone-Redundant Storage (ZRS), and must set vSwitch IDs from three different availability zones under the same VPC.

* `resource_group_id` - (Optional, Computed, String, Available since v1.236.0) The ID of the resource group.

  -> **NOTE:** For `standard` file system types, the NAS server writes `resource_group_id` asynchronously after the file system is created. The Provider waits for this field to be persisted before the first read so that the value is correctly populated in state.

* `smb_acl` - (Optional, Computed, List, Available since v1.248.0) SMB ACL See [`smb_acl`](#smb_acl) below.

* `snapshot_id` - (Optional, String, Available since v1.236.0) Only extreme NAS is supported.

  -> **NOTE:** A file system is created from a snapshot. The version of the created file system is the same as that of the snapshot source file system. For example, if the source file system version of the snapshot is 1 and you need to create A file system of version 2, you can first create A file system A from the snapshot, then create A file system B that meets the configuration of version 2, copy the data in file system A to file system B, and migrate the business to file system B after the copy is completed.

  -> **NOTE:** The parameter is immutable after resource creation. It only applies during resource creation and has no effect when modified post-creation.

* `storage_type` - (Required, ForceNew, String) The storage type. Valid values: `Performance`, `Capacity`, `standard`, `advance`, `advance_100`, `advance_200`, `Premium`, `Agentic`.
  - When FileSystemType = standard, the values are Performance, Capacity, Premium, and Agentic.
  - When FileSystemType = extreme, the value is standard or advance.
  - When FileSystemType = cpfs, the values are advance_100(100MB/s/TiB baseline) and advance_200(200MB/s/TiB baseline).
  - When storage_type = Agentic, the general-purpose NAS features `recycle_bin`, `nfs_acl` and `smb_acl` are not supported and must be omitted; Agentic file systems are currently in whitelist mode and you must submit a ticket to apply for the feature before use.

* `tags` - (Optional, Map, Available since v1.153.0) Label information collection.

* `vswitch_id` - (Optional, ForceNew, Computed, String, Available since v1.153.0) The ID of the switch.

  This parameter must be configured when FileSystemType = cpfs. When the FileSystemType is standard or extreme, this parameter is reserved for the interface and has not taken effect yet. You do not need to configure it.

  -> **NOTE:** This `vswitch_id` configures the network of the CPFS file system itself and is different from `vswitch_id` in [`alicloud_nas_mount_target`](nas_mount_target.html.markdown), which specifies the vSwitch of the mount target used by clients to access a NAS file system. A mount target still requires its own `vswitch_id` regardless of `file_system_type`.

  -> **NOTE:** For `standard` or `extreme` file systems, `vswitch_id` is reserved by the interface and has no effect; the NAS API does not return it for these file system types, so any configured value is suppressed from the plan diff and will not force a replacement. It is still recommended to leave it unset for `standard` or `extreme` file systems.

* `vpc_id` - (Optional, ForceNew, Computed, String, Available since v1.153.0) The ID of the VPC network.

  This parameter must be configured when FileSystemType = cpfs. When the FileSystemType is standard or extreme, this parameter is reserved for the interface and has not taken effect yet. You do not need to configure it.

  -> **NOTE:** For `standard` or `extreme` file systems, `vpc_id` is reserved by the interface and has no effect; the NAS API does not return it for these file system types, so any configured value is suppressed from the plan diff and will not force a replacement. It is still recommended to leave it unset for `standard` or `extreme` file systems.

* `zone_id` - (Optional, ForceNew, Computed, String) The zone ID.

  The usable area refers to the physical area where power and network are independent of each other in the same area.

  When the FileSystemType is set to standard, this parameter is optional. By default, a zone that meets the conditions is randomly selected based on the ProtocolType and StorageType configurations. This parameter is required when FileSystemType = extreme or FileSystemType = cpfs.

  -> **NOTE:** file systems in different zones in the same region communicate with ECS cloud servers.

  -> **NOTE:** We recommend that the file system and the ECS instance belong to the same zone to avoid cross-zone latency.

---

### `auto_upgrade_config`

The auto_upgrade_config supports the following:

* `capacity_used_ratio` - (Optional, Computed, Int, Available since v2.1.0) The capacity usage threshold. Valid values: `1` to `99`. Unit: percent.

* `enabled` - (Optional, Computed, Bool, Available since v2.1.0) Whether to enable automatic capacity expansion.

* `step` - (Optional, Computed, Int, Available since v2.1.0) The capacity expansion step. Unit: GiB.

* `time` - (Optional, Computed, Int, Available since v2.1.0) The duration threshold. Unit: minutes.

  -> **NOTE:** Automatic capacity expansion is a modify-time feature: it is applied through the NAS ModifyFileSystem API after the file system has been created.

  -> **NOTE:** This block is Optional and Computed. Removing the entire block from the configuration does **not** disable automatic capacity expansion or send a disable request to the server; the previous server value is retained as a computed value and the plan stays stable. To disable automatic capacity expansion, set `enabled = false` explicitly. When only `enabled` is configured, the other attributes (`capacity_used_ratio`, `step`, `time`) become computed and are read back from the server.

---

### `nfs_acl`

The nfs_acl supports the following:

* `enabled` - (Optional, Computed, Bool) Whether the NFS ACL function is enabled.

---

### `options`

The options supports the following:

* `enable_oplock` - (Optional, Computed, Bool, Available since v1.248.0) Whether to enable the OpLock function. Valid values:
  - `true`: On.
  - `false`: does not turn on.

  -> **NOTE:** Description Only file systems of the SMB protocol type are supported.

---

### `recycle_bin`

The recycle_bin supports the following:

* `reserved_days` - (Optional, Computed, Int) Retention time of files in the Recycle Bin. Unit: days.

* `status` - (Optional, Computed, String) Recycle Bin Status

---

### `smb_acl`

The smb_acl supports the following:

* `enable_anonymous_access` - (Optional, Computed, Bool, Available since v1.248.0) Whether to allow anonymous access. Defaults to `false`.
  - `true`: Allow anonymous access.
  - `false`: Anonymous access is not allowed.

* `enabled` - (Optional, Computed, Bool, Available since v1.248.0) Whether SMB ACL is enabled

* `encrypt_data` - (Optional, Bool, Available since v1.248.0) Whether transmission encryption is enabled. Defaults to `false`.
  - `true`: Enables encryption in transit.
  - `false`: Transport encryption is not enabled.

* `home_dir_path` - (Optional, String, Available since v1.248.0) The user directory home path for each user. The file path format is as follows:
  - A forward slash (/) or backslash (\) as a separator.
  - Each paragraph cannot contain ":|? *.
  - The length of each segment ranges from 0 to 255.
  - The total length range is 0~32767.

  For example, if the user directory is/home, the file system will automatically create A directory of/home/A when user A logs in. Skip if/home/A already exists.

  -> **NOTE:** Explain that user A needs to have the permission to create A directory, otherwise the/home/A directory cannot be created.

* `reject_unencrypted_access` - (Optional, Bool, Available since v1.248.0) Whether to reject non-encrypted clients. Defaults to `false`.
  - `true`: Deny non-encrypted clients.
  - `false`: Non-encrypted clients are not rejected.

* `super_admin_sid` - (Optional, String, Available since v1.248.0) The ID of the Super User. The ID rules are as follows:
  - Must start with S and no other letters can appear after the S at the beginning.
  - At least three dashes (-) apart.

  Such as S-1-5-22 or S-1-5-22-23.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) CreateTime
* `recycle_bin` - Recycle Bin
* `region_id` - (String) RegionId
* `status` - (String) File system status. Includes:(such as creating a mount point) can only be performed when the file system is in the Running state.

---

### `recycle_bin`

The recycle_bin supports the following attributes:

* `enable_time` - (String) Recycle Bin open time
* `secondary_size` - (Int) Amount of low-frequency data stored in the recycle bin. Unit: Byte.
* `size` - (Int) The amount of files stored in the Recycle Bin. Unit: Byte.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 20 mins) Used when create the File System.
* `delete` - (Defaults to 20 mins) Used when delete the File System.
* `update` - (Defaults to 10 mins) Used when update the File System.

## Import

File Storage (NAS) File System can be imported using the id, e.g.

```shell
$ terraform import alicloud_nas_file_system.example <id>
```
