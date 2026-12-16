---
subcategory: "OSS"
layout: "alicloud"
page_title: "Alicloud: alicloud_oss_bucket_inventories"
sidebar_current: "docs-alicloud-datasource-oss-bucket-inventories"
description: |-
  Provides a list of Oss Bucket Inventory owned by an Alibaba Cloud account.
---

# alicloud_oss_bucket_inventories

This data source provides Oss Bucket Inventory available to the user.[What is Bucket Inventory](https://next.api.alibabacloud.com/document/Oss/2019-05-17/PutBucketInventory)

-> **NOTE:** Available since v1.284.0.

## Example Usage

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

data "alicloud_oss_bucket_inventories" "default" {
  ids    = ["${alicloud_oss_bucket_inventory.default.id}"]
  bucket = alicloud_oss_bucket.CreateBucket.id
}

output "alicloud_oss_bucket_inventory_example_id" {
  value = data.alicloud_oss_bucket_inventories.default.inventories.0.id
}
```

## Argument Reference

The following arguments are supported:

* `bucket` - (Required, String) The name of the bucket.
* `ids` - (Optional, Computed, List) A list of Bucket Inventory IDs. The value is formulated as `<bucket>:<inventory_id>`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Bucket Inventory IDs.
* `inventories` - A list of Bucket Inventory Entries.

---

### `inventories`

The inventories supports the following attributes:

* `destination` - Holds the container that holds the location of the inventory results.
* `filter` - Container for inventory filtering rules.
* `included_object_versions` - (String) Whether the Object version information is included in the list.
* `incremental_inventory` - Configuration container for incremental inventory.
* `inventory_id` - (String) The ID of the inventory rule.
* `is_enabled` - (Bool) Identification of whether the manifest feature is enabled.
* `optional_fields` - Sets the configuration items included in the manifest results.
* `schedule` - Container for storing inventory export cycle information.
* `id` - (String) The ID of the resource supplied above.

---

### `inventories-destination`

The destination supports the following attributes:

* `oss_bucket_destination` - The Bucket information stored after the list result is exported.

---

### `inventories-destination-oss_bucket_destination`

The oss_bucket_destination supports the following attributes:

* `account_id` - (String) The account ID granted by the Bucket owner.
* `bucket` - (String) The Bucket where the exported manifest file is stored.
* `encryption` - The encryption method of the manifest file.
* `format` - (String) The file format of the manifest file.
* `prefix` - (String) The storage path prefix for the manifest file.
* `role_arn` - (String) The name of the role that has the permission to read all files in the source Bucket and write files to the target Bucket.

---

### `inventories-destination-oss_bucket_destination-encryption`

The encryption supports the following attributes:

* `ssekms` - The container that holds the SSE-KMS encryption key.
* `sseoss` - (String) The container that holds the SSE-OSS encryption method.

---

### `inventories-destination-oss_bucket_destination-encryption-ssekms`

The ssekms supports the following attributes:

* `key_id` - (String) KMS key ID.

---

### `inventories-filter`

The filter supports the following attributes:

* `last_modify_begin_time_stamp` - (Int) The start timestamp of the last modification time of the filter file, in seconds.
* `last_modify_end_time_stamp` - (Int) The end timestamp of the last modification time of the filter file, in seconds.
* `lower_size_bound` - (Int) The minimum size of the filter file, in B.
* `prefix` - (String) The match prefix of the filter rule.
* `storage_class` - (String) The storage type of the filter file.
* `upper_size_bound` - (Int) The maximum size of the filter file, in B.

---

### `inventories-incremental_inventory`

The incremental_inventory supports the following attributes:

* `is_enabled` - (Bool) Incremental inventory enabled.
* `optional_fields` - Configuration container for incremental manifest file properties.
* `schedule` - Incremental inventory export cycle container.

---

### `inventories-incremental_inventory-optional_fields`

The optional_fields supports the following attributes:

* `field` - (List) Incremental inventory export field list.

---

### `inventories-incremental_inventory-schedule`

The schedule supports the following attributes:

* `frequency` - (Int) Describes the period of incremental inventory file export, in seconds, currently fixed at 10 minutes.

---

### `inventories-optional_fields`

The optional_fields supports the following attributes:

* `field` - (List) The configuration items contained in the manifest results.

---

### `inventories-schedule`

The schedule supports the following attributes:

* `frequency` - (String) Period for manifest file export.
