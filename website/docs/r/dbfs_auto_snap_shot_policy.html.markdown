---
subcategory: "Database File System (DBFS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dbfs_auto_snap_shot_policy"
sidebar_current: "docs-alicloud-resource-dbfs-auto-snap-shot-policy"
description: |-
  Provides a Alicloud Dbfs Auto Snap Shot Policy resource.
---

# alicloud_dbfs_auto_snap_shot_policy

-> **DEPRECATED:** This resource has been deprecated since v1.279.0 and will be removed in the future. See: [DBFS API documentation](https://next.api.alibabacloud.com/product/DBFS).

Provides a Dbfs Auto Snap Shot Policy resource.

For information about Dbfs Auto Snap Shot Policy and how to use it.

-> **NOTE:** Available since v1.202.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_dbfs_auto_snap_shot_policy&exampleId=53d9bd0f-a3bd-60c8-b444-848bd4d4b7ad654b3766&activeTab=example&spm=docs.r.dbfs_auto_snap_shot_policy.0.53d9bd0fa3&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_dbfs_auto_snap_shot_policy" "default" {
  time_points     = ["01"]
  policy_name     = "tf-example"
  retention_days  = 1
  repeat_weekdays = ["2"]
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_dbfs_auto_snap_shot_policy&spm=docs.r.dbfs_auto_snap_shot_policy.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:
* `policy_name` - (Required, String) Automatic snapshot policy name
* `repeat_weekdays` - (Required, List) A collection of automatic snapshots performed on several days of the week. Value range: 1~7, for example, `1` means Monday.
* `retention_days` - (Required, Int) Automatic snapshot retention days.
* `time_points` - (Required, List) The set of times at which the snapshot is taken on the day the automatic snapshot is executed. Value range: `00` to `23`, representing 24 time points from 00:00 to 23:00, for example, `01` indicates 01:00.

## Attributes Reference

The following attributes are exported:
* `id` - The `key` of the resource supplied above.
* `applied_dbfs_number` - (Int) The number of database file systems set by the automatic snapshot policy.
* `create_time` - (String) The creation time of the resource
* `last_modified` - (String) Last modification time of automatic snapshot policy
* `policy_id` - (String) Automatic snapshot policy ID
* `status` - (String) Automatic snapshot policy status
* `status_detail` - (String) Automatic snapshot policy status details

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:
* `create` - (Defaults to 5 mins) Used when create the Auto Snap Shot Policy.
* `delete` - (Defaults to 5 mins) Used when delete the Auto Snap Shot Policy.
* `update` - (Defaults to 5 mins) Used when update the Auto Snap Shot Policy.

## Import

Dbfs Auto Snap Shot Policy can be imported using the id, e.g.

```shell
$ terraform import alicloud_dbfs_auto_snap_shot_policy.example <id>
```
