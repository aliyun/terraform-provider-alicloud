---
subcategory: "File Storage (NAS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nas_file_systems"
description: |-
  Provides a list of FileSystems owned by an Alibaba Cloud account.
---

# alicloud_nas_file_systems

This data source provides FileSystems available to the user.

-> **NOTE:** Available since v1.35.0+

## Example Usage

```terraform
data "alicloud_nas_file_systems" "fs" {
  protocol_type     = "NFS"
  file_system_type  = "standard"
  description_regex = "example"
}

output "alicloud_nas_file_systems_id" {
  value = try(data.alicloud_nas_file_systems.fs.systems[0].id, null)
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of FileSystemId.
* `storage_type` - (Optional, String) The storage type of the file system.
  - Valid values:
    * `Performance` (Available when the `file_system_type` is `standard`)
    * `Capacity` (Available when the `file_system_type` is `standard`)
    * `Agentic` (Available since v2.9.0 and when the `file_system_type` is `standard`)
    * `standard` (Available in v1.140.0+ and when the `file_system_type` is `extreme`)
    * `advance` (Available in v1.140.0+ and when the `file_system_type` is `extreme`)
* `protocol_type` - (Optional, String) The protocol type of the file system.
                                     Valid values:
                                           `NFS`,
                                           `SMB` (Available when the `file_system_type` is `standard`).
* `description_regex` - (Optional, String) A regex string to filter the results by the ：FileSystem description.
* `file_system_type` - (Optional, String, Available in v1.140.0+) The type of the file system. Filter file systems by the specified type. If not specified, all file system types are returned.
                                      Valid values:
                                            `standard`,
                                            `extreme`,
                                            `cpfs`,
                                            `cpfsse`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of FileSystem Id.
* `descriptions` - (List) A list of FileSystem descriptions.
* `systems` - A list of VPCs.

---

### `systems`

The systems supports the following attributes:

* `id` - (String) ID of the FileSystem.
* `auto_upgrade_config` - (List, Available since v2.1.0) The automatic capacity expansion configuration.
* `region_id` - (String) ID of the region where the FileSystem is located.
* `description` - (String) Description of the FileSystem.

  -> **NOTE:** For `standard` file system types, the NAS server writes `description` asynchronously after the file system is created. The resource Provider waits for this field to be persisted before the first read so that the value is correctly populated in state.

* `protocol_type` - (String) ProtocolType block of the FileSystem
* `storage_type` - (String) StorageType block of the FileSystem.
* `metered_size` - (Int) MeteredSize of the FileSystem.
* `create_time` - (String) Time of creation.
* `capacity` - (Computed, Int, Available in v1.140.0+) The capacity of the file system.
* `file_system_type` - (Computed, String, Available in v1.140.0+) The type of the file system.
                          Valid values:
                          `standard`,
                          `extreme`,
                          `cpfs`,
                          `cpfsse`.
* `encrypt_type` - (Computed, Int, Available in v1.121.2+) Whether the file system is encrypted. Valid values: `0` (The file system is not encrypted), `1` (The file system is encrypted with a managed secret key), `2` (User management key).
* `kms_key_id` - (Computed, String, Available in v1.140.0+) The id of the KMS key.
* `zone_id` - (Computed, String, Available in v1.140.0+) The id of the zone. Each region consists of multiple isolated locations known as zones. Each zone has an independent power supply and network.
* `status` - (Computed, String, Available since v2.7.0) The status of the file system.
* `vpc_id` - (Computed, String, Available since v2.7.0) The ID of the VPC. This parameter is returned only when a mount target is created for the file system.
* `resource_group_id` - (Computed, String, Available since v2.7.0) The ID of the resource group.
* `tags` - (Computed, Map, Available since v2.7.0) The tags of the file system. Only the tags carried by the `DescribeFileSystems` response are returned; tags with the `aliyun`, `acs:`, `http://`, `https://` or `sae.do.not.delete` system prefixes are filtered out.
* `redundancy_type` - (Computed, String, Available since v2.7.0) The redundancy type of the file system. Valid values: `LRS`, `ZRS`.
* `bandwidth` - (Computed, Int, Available since v2.7.0) The maximum throughput of the file system. Unit: MB/s. This parameter is returned only when the `file_system_type` is `cpfs`.
* `charge_type` - (Computed, String, Available since v2.7.0) The billing method of the file system. Valid values: `PayAsYouGo`, `Subscription`.
* `expired_time` - (Computed, String, Available since v2.7.0) The expiration time of the file system. This parameter is empty for pay-as-you-go file systems.
* `version` - (Computed, String, Available since v2.7.0) The version of the file system. This parameter is returned only when the `file_system_type` is `cpfs`.
* `quorum_vsw_id` - (Computed, String, Available since v2.7.0) The vswitch ID of the quorum node. This parameter is returned only when the `file_system_type` is `cpfs`.

---

### `systems-auto_upgrade_config`

The auto_upgrade_config supports the following attributes:

* `capacity_used_ratio` - (Int, Available since v2.1.0) The capacity usage threshold. Unit: percent.
* `enabled` - (Bool, Available since v2.1.0) Whether automatic capacity expansion is enabled.
* `step` - (Int, Available since v2.1.0) The capacity expansion step. Unit: GiB.
* `time` - (Int, Available since v2.1.0) The duration threshold. Unit: minutes.
