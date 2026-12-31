---
subcategory: "OSS"
layout: "alicloud"
page_title: "Alicloud: alicloud_oss_bucket_inventory"
description: |-
  Provides a Alicloud OSS Bucket Inventory resource.
---

# alicloud_oss_bucket_inventory

Provides a OSS Bucket Inventory resource.

The inventory rule of an OSS bucket. Inventory periodically exports object metadata from a bucket.

For information about OSS Bucket Inventory and how to use it, see [What is Bucket Inventory](https://next.api.alibabacloud.com/document/Oss/2019-05-17/PutBucketInventory).

-> **NOTE:** Available since v1.284.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_oss_bucket_inventory&exampleId=e3a72e6a-b1b7-0fef-57a4-009efbfc1470b9dde9dd&activeTab=example&spm=docs.r.oss_bucket_inventory.0.e3a72e6ab1&intl_lang=EN_US" target="_blank">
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

data "alicloud_account" "current" {
}

resource "alicloud_oss_bucket" "CreateBucket" {
  storage_class = "Standard"
}

resource "alicloud_oss_bucket" "DestinationBucket" {
  storage_class = "Standard"
}

resource "alicloud_ram_role" "default" {
  role_name                   = "${var.name}-inventory"
  description                 = "The role that OSS assumes to export the inventory manifest."
  force                       = true
  assume_role_policy_document = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "oss.aliyuncs.com"
        ]
      }
    }
  ],
  "Version": "1"
}
EOF
}

resource "alicloud_ram_policy" "default" {
  policy_name     = "${var.name}-inventory"
  force           = true
  policy_document = <<EOF
{
  "Statement": [
    {
      "Action": ["oss:GetObject", "oss:ListObjects", "oss:PutObject", "oss:AbortMultipartUpload"],
      "Effect": "Allow",
      "Resource": [
        "acs:oss:*:*:${alicloud_oss_bucket.CreateBucket.id}",
        "acs:oss:*:*:${alicloud_oss_bucket.CreateBucket.id}/*",
        "acs:oss:*:*:${alicloud_oss_bucket.DestinationBucket.id}/*"
      ]
    }
  ],
  "Version": "1"
}
EOF
}

resource "alicloud_ram_role_policy_attachment" "default" {
  policy_name = alicloud_ram_policy.default.policy_name
  policy_type = alicloud_ram_policy.default.type
  role_name   = alicloud_ram_role.default.role_name
}

resource "alicloud_oss_bucket_inventory" "default" {
  destination {
    oss_bucket_destination {
      format     = "CSV"
      account_id = data.alicloud_account.current.id
      role_arn   = "acs:ram::${data.alicloud_account.current.id}:role/${alicloud_ram_role_policy_attachment.default.role_name}"
      bucket     = "acs:oss:::${alicloud_oss_bucket.DestinationBucket.id}"
      prefix     = "inventory/"
    }
  }
  optional_fields {
    field = ["Size", "LastModifiedDate", "ETag"]
  }
  bucket                   = alicloud_oss_bucket.CreateBucket.id
  included_object_versions = "Current"
  schedule {
    frequency = "Daily"
  }
  inventory_id = "report01"
  is_enabled   = true
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_oss_bucket_inventory&spm=docs.r.oss_bucket_inventory.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `bucket` - (Required, ForceNew, String) The name of the bucket.
* `destination` - (Optional, Set) Holds the container that holds the location of the inventory results.

  -> **NOTE:** The parameter is immutable after resource creation and the exported storage location cannot be modified without recreating the rule. See [`destination`](#destination) below.

  -> **NOTE:** OSS requires the inventory results to have a storage location, so `destination.oss_bucket_destination` must be configured even though the block is optional in the schema. Omitting it makes `PutBucketInventory` fail with `MalformedXML`. The destination bucket must be in the same region as the source bucket.
* `filter` - (Optional, Set) Container for inventory filtering rules. See [`filter`](#filter) below.
* `included_object_versions` - (Optional, String) Whether the Object version information is included in the list. Valid values: `All`: export All version information of the Object. Current: exports the Current version of the Object.
* `incremental_inventory` - (Optional, Set) Configuration container for incremental inventory.

  -> **NOTE:** The parameter is immutable after resource creation; OSS fixes the incremental export cycle server-side. See [`incremental_inventory`](#incremental_inventory) below.
* `inventory_id` - (Required, ForceNew, String) The ID of the inventory rule. The ID must be unique in the bucket.
* `is_enabled` - (Optional, Bool) Identification of whether the manifest feature is enabled. Valid values: `true`: Enable the inventory feature. false: Do not enable the manifest feature.
* `optional_fields` - (Optional, Set) Sets the configuration items included in the manifest results. See [`optional_fields`](#optional_fields) below.
* `schedule` - (Optional, Set) Container for storing inventory export cycle information. See [`schedule`](#schedule) below.

---

### `destination`

The destination supports the following:

* `oss_bucket_destination` - (Optional, Set) The Bucket information stored after the list result is exported. See [`oss_bucket_destination`](#destination-oss_bucket_destination) below.

---

### `destination-oss_bucket_destination`

The destination-oss_bucket_destination supports the following:

* `account_id` - (Optional, String) The account ID granted by the Bucket owner.
* `bucket` - (Optional, String) The Bucket where the exported manifest file is stored.
* `encryption` - (Optional, Set) The encryption method of the manifest file. Valid value: `SSE-OSS`: Use the OSS fully managed key for encryption and decryption. SSE-KMS: Use the default KMS-managed CMK(Customer Master Key) or a specified CMK for encryption and decryption. See [`encryption`](#destination-oss_bucket_destination-encryption) below.
* `format` - (Optional, String) The file format of the manifest file.
* `prefix` - (Optional, String) The storage path prefix for the manifest file.
* `role_arn` - (Optional, String) The name of the role that has the permission to read all files in the source Bucket and write files to the target Bucket. The format is acs:ram::uid:role/rolename.

---

### `destination-oss_bucket_destination-encryption`

The destination-oss_bucket_destination-encryption supports the following:

* `ssekms` - (Optional, Set) The container that holds the SSE-KMS encryption key. See [`ssekms`](#destination-oss_bucket_destination-encryption-ssekms) below.
* `sseoss` - (Optional, String) The container that holds the SSE-OSS encryption method. Set it to an empty string when OSS-managed keys are used.

---

### `destination-oss_bucket_destination-encryption-ssekms`

The destination-oss_bucket_destination-encryption-ssekms supports the following:

* `key_id` - (Optional, String) KMS key ID.

---

### `filter`

The filter supports the following:

* `last_modify_begin_time_stamp` - (Optional, Int) The start timestamp of the last modification time of the filter file, in seconds. Value range:[1262275200, 253402271999]
* `last_modify_end_time_stamp` - (Optional, Int) The end timestamp of the last modification time of the filter file, in seconds. Value range:[1262275200, 253402271999]
* `lower_size_bound` - (Optional, Int) The minimum size of the filter file, in B. Value range: greater than or equal to 0 B, less than or equal to 48.8 TB.
* `prefix` - (Optional, String) The match prefix of the filter rule.
* `storage_class` - (Optional, String) The storage type of the filter file. Multiple storage types can be specified. Defaults to `All`. Valid values: `Standard`: Standard storage, `IA`: low-frequency access, `Archive`: Archive storage, `ColdArchive`: cold Archive storage, `All`: All storage types.
* `upper_size_bound` - (Optional, Int) The maximum size of the filter file, in B. Value range: greater than 0 B, less than or equal to 48.8 TB.

---

### `incremental_inventory`

The incremental_inventory supports the following:

* `is_enabled` - (Optional, Bool) Incremental inventory enabled
* `optional_fields` - (Optional, Set) Configuration container for incremental manifest file properties See [`optional_fields`](#incremental_inventory-optional_fields) below.
* `schedule` - (Optional, Set) Incremental inventory export cycle container See [`schedule`](#incremental_inventory-schedule) below.

---

### `incremental_inventory-optional_fields`

The incremental_inventory-optional_fields supports the following:

* `field` - (Optional, List) Incremental inventory export field list

---

### `incremental_inventory-schedule`

The incremental_inventory-schedule supports the following:

* `frequency` - (Optional, Int) Describes the period of incremental inventory file export, in seconds, currently fixed at 10 minutes.

---

### `optional_fields`

The optional_fields supports the following:

* `field` - (Optional, List) The configuration items contained in the manifest results.

---

### `schedule`

The schedule supports the following:

* `frequency` - (Optional, String) Period for manifest file export.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above. The value is formulated as `<bucket>:<inventory_id>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Bucket Inventory.
* `delete` - (Defaults to 5 mins) Used when delete the Bucket Inventory.
* `update` - (Defaults to 5 mins) Used when update the Bucket Inventory.

## Import

OSS Bucket Inventory can be imported using the id, which consists of bucket and inventory_id, e.g.

```shell
$ terraform import alicloud_oss_bucket_inventory.example <bucket>:<inventory_id>
```
