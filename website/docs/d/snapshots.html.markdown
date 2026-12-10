---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_snapshots"
sidebar_current: "docs-alicloud-datasource-snapshots"
description: |-
  Provides a data source to get a list of snapshot according to the specified filters.
---

# alicloud_snapshots

-> **DEPRECATED:** This datasource has been renamed to [alicloud_ecs_snapshots](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/ecs_snapshots) from version 1.120.0.

Use this data source to get a list of snapshot according to the specified filters in an Alibaba Cloud account.

For information about snapshot and how to use it, see [Snapshot](https://www.alibabacloud.com/help/doc-detail/25460.html).

-> **NOTE:** Available since v1.40.0.

## Example Usage

```terraform
data "alicloud_snapshots" "snapshots" {
  ids        = ["s-123456890abcdef"]
  name_regex = "tf-testAcc-snapshot"
}
```

## Argument Reference

The following arguments are supported:

* `encrypted` - (Optional, Bool) Queries the encrypted snapshots. Optional values: `true`: Encrypted snapshots. `false`: No encryption attribute limit. Default value: `false`.
* `ids` - (Optional, Computed, List)  A list of snapshot IDs.
* `name_regex` - (Optional, String) A regex string to filter results by snapshot name.
* `status` - (Optional, String) The specified snapshot status. Default value: `all`. Optional values:
  * `progressing`: The snapshots are being created.
  * `accomplished`: The snapshots are ready to use.
  * `failed`: The snapshot creation failed.
  * all: All status.
* `type` - (Optional, String) The snapshot category. Default value: `all`. Optional values:
  * auto: Auto snapshots.
  * user: Manual snapshots.
  * all: Auto and manual snapshots.
* `source_disk_type` - (Optional, String) The type of source disk:
  * `System`: The snapshots are created for system disks.
  * `Data`: The snapshots are created for data disks.
* `usage` - (Optional, String) The usage of the snapshot:
  * `image`: The snapshots are used to create custom images.
  * `disk`: The snapshots are used to CreateDisk.
  * `image_disk`: The snapshots are used to create custom images and data disks.
  * `none`: The snapshots are not used yet.
* `tags` - (Optional, Map) A map of tags assigned to snapshots.
* `output_file` - (Optional, String) The name of output file that saves the filter results.
* `category` - (Optional, String) The category of the snapshot. Valid values: `flash`, `standard`.
* `dry_run` - (Optional, Bool) Whether to check validity without making the request.
* `kms_key_id` - (Optional, String) The KMS key ID.
* `resource_group_id` - (Optional, String) The resource group ID.
* `snapshot_link_id` - (Optional, String) The snapshot link ID.
* `snapshot_name` - (Optional, String) The name of the snapshot.
* `snapshot_type` - (Optional, String) The type of the snapshot. Valid values: `auto`, `user`, `all`. Default Value: `all`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of snapshot IDs.
* `names` - (List) A list of snapshots names.
* `snapshots` - A list of snapshots.

---

### `snapshots`

The snapshots supports the following attributes:

* `id` - (String) ID of the snapshot.
* `name` - (String) Name of the snapshot.
* `description` - (String) Description of the snapshot.
* `encrypted` - (Bool) Whether the snapshot is encrypted or not.
* `progress` - (String) Progress of snapshot creation, presented in percentage.
* `source_disk_id` - (String) Source disk ID, which is retained after the source disk of the snapshot is deleted.
* `source_disk_size` - (String) Size of the source disk, measured in GB.
* `source_disk_type` - (String) Source disk attribute. Value range: `System`,`Data`.
* `product_code` - (String) Product code on the image market place.
* `retention_days` - (Int) The number of days that an automatic snapshot retains in the console for your instance.
* `remain_time` - (Int) The remaining time of a snapshot creation task, in seconds.
* `creation_time` - (String) Creation time. Time of creation. It is represented according to ISO8601, and UTC time is used. Format: YYYY-MM-DDThh:mmZ.
* `status` - (String) The snapshot status. Value range: `progressing`, `accomplished` and `failed`.
* `usage` - (String) Whether the snapshots are used to create resources or not. Value range: `image`, `disk`, `image_disk` and `none`.
* `tags` - (Map) A map of tags assigned to the snapshot.
* `category` - (String) The category of the snapshot.
* `disk_id` - (String) The source disk ID.
* `instant_access` - (Bool) Whether instant access is enabled.
* `instant_access_retention_days` - (Int) The retention days of instant access.
* `resource_group_id` - (String) The resource group ID.
* `snapshot_id` - (String) The ID of the snapshot.
* `snapshot_name` - (String) The name of the snapshot.
* `snapshot_sn` - (String) The SN of the snapshot.
* `snapshot_type` - (String) The type of the snapshot.
* `type` - (String) The type of the snapshot.
* `source_storage_type` - (String) The source storage type.
