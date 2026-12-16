---
subcategory: "KMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_kms_keys"
sidebar_current: "docs-alicloud-datasource-kms-keys"
description: |-
    Provides a list of available KMS Keys.
---

# alicloud_kms_keys

This data source provides a list of KMS keys in an Alibaba Cloud account according to the specified filters.

For information about KMS Key and how to use it, see [What is Key](https://www.alibabacloud.com/help/en/kms/developer-reference/api-createkey).

-> **NOTE:** Available since v1.85.0.

## Example Usage

```terraform
# Declare the data source
data "alicloud_kms_keys" "kms_keys_ds" {
  description_regex = "Hello KMS"
  output_file       = "kms_keys.json"
}

output "first_key_id" {
  value = try(data.alicloud_kms_keys.kms_keys_ds.keys[0].id, null)
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of KMS key IDs.
* `description_regex` - (Optional, String) A regex string to filter the results by the KMS key description.
* `status` - (Optional, String) Filter the results by status of the KMS keys. Valid values: `Enabled`, `Disabled`, `PendingDeletion`.
* `dkms_instance_id` - (Optional, String, Available since v2.7.0) Filter the results by the ID of the KMS instance (dedicated KMS). It is sent as the `DKMSInstanceId` filter key of the API [ListKeys](https://www.alibabacloud.com/help/en/key-management-service/latest/listkeys).
* `filters` - (Optional, String) The CMK filter. The filter consists of one or more key-value pairs.
  You can specify a maximum of 10 key-value pairs. More details see API [ListKeys](https://www.alibabacloud.com/help/en/key-management-service/latest/listkeys).
  A `filters` entry whose `Key` is `DKMSInstanceId` is replaced by the `dkms_instance_id` argument, so the merged filter never carries two entries for one key; the merged filter is still limited to 10 entries and an error is returned otherwise.
* `enable_details` - (Optional, Bool) Default to `true`. Set it to `true` can output more details about resource attributes.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` -  (List) A list of KMS key IDs.
* `keys` - A list of KMS keys.

---

### `keys`

The keys supports the following attributes:

* `id` - (String) ID of the key.
* `arn` - (String) The Alibaba Cloud Resource Name (ARN) of the key.
* `description` - (String) Description of the key.
* `status` - (String) Status of the key. Possible values: `Enabled`, `Disabled` and `PendingDeletion`.
* `creation_date` - (String) Creation date of key.
* `delete_date` - (String) Deletion date of key.
* `creator` - (String) The owner of the key.
* `automatic_rotation` -(String, Available in 1.123.1+) Specifies whether to enable automatic key rotation.
* `key_id` -(String, Available in 1.123.1+)  ID of the key.
* `key_spec` -(String, Available in 1.123.1+)  The type of the CMK.
* `key_usage` -(String, Available in 1.123.1+)  The usage of CMK.
* `last_rotation_date` -(String, Available in 1.123.1+)  The date and time the last rotation was performed.
* `material_expire_time` -(String, Available in 1.123.1+)  The time and date the key material for the CMK expires.
* `next_rotation_date` -(String, Available in 1.123.1+)  The time the next rotation is scheduled for execution.
* `origin` -(String, Available in 1.123.1+)  The source of the key material for the CMK.
* `protection_level` -(String, Available in 1.123.1+)  The protection level of the CMK.
* `rotation_interval` -(String, Available in 1.123.1+)  The period of automatic key rotation.
* `primary_key_version` -(String, Available in 1.123.1+)  The ID of the current primary key version of the symmetric CMK.
