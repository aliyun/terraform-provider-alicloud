---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_oss_shipper"
sidebar_current: "docs-alicloud-resource-log-oss-shipper"
description: |-
  Provides a Alicloud log oss shipper resource.
---

# alicloud_log_oss_shipper

Log service data delivery management, this service provides the function of delivering data in logstore to oss product storage.
[Refer to details](https://www.alibabacloud.com/help/en/doc-detail/43724.htm).

-> **NOTE:** Available since v1.121.0.

-> **DEPRECATED:**  This resource has been deprecated from version `1.215.0`. Please use new resource [alicloud_log_oss_export](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/resources/log_oss_export).

## Example Usage

Basic Usage

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  name        = "terraform-example-${random_integer.default.result}"
  description = "terraform-example"
  tags = {
    Created = "TF",
    For     = "example",
  }
}

resource "alicloud_log_store" "example" {
  project               = alicloud_log_project.example.name
  name                  = "example-store"
  retention_period      = 3650
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_log_oss_shipper" "example" {
  project_name    = alicloud_log_project.example.name
  logstore_name   = alicloud_log_store.example.name
  shipper_name    = "terraform-example"
  oss_bucket      = "example_bucket"
  oss_prefix      = "root"
  buffer_interval = 300
  buffer_size     = 250
  compress_type   = "none"
  path_format     = "%Y/%m/%d/%H/%M"
  format          = "json"
  json_enable_tag = true
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_log_oss_shipper&spm=docs.r.log_oss_shipper.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, ForceNew, String) The name of the log project. It is the only in one Alicloud account.
* `logstore_name` - (Required, ForceNew, String) The name of the log logstore.
* `shipper_name` - (Required, ForceNew, String) Delivery configuration name, it can only contain lowercase letters, numbers, dashes `-` and underscores `_`. It must start and end with lowercase letters or numbers, and the name must be 2 to 128 characters long.
* `oss_prefix` - (Optional, String) The data synchronized from Log Service to OSS will be stored in this directory of Bucket.
* `oss_bucket` - (Required, String) The name of the oss bucket.
* `buffer_interval` - (Required, Int) How often is it delivered every interval.
* `buffer_size` - (Required, Int) Automatically control the creation interval of delivery tasks and set the upper limit of an OSS object size (calculated in uncompressed), unit: `MB`.
* `role_arn` - (Optional, String) Used for access control, the OSS Bucket owner creates the role mark, such as `acs:ram::13234:role/logrole`
* `compress_type` - (Optional, String) OSS data storage compression method, support: none, snappy. Among them, none means that the original data is not compressed, and snappy means that the data is compressed using the snappy algorithm, which can reduce the storage space usage of the `OSS Bucket`. Default Value: `none`. Valid values: `none`, `snappy`.
* `path_format` - (Required, String) The OSS Bucket directory is dynamically generated according to the creation time of the shipper task, it cannot start with a forward slash `/`, the default value is `%Y/%m/%d/%H/%M`.
* `format` - (Required, String) Storage format, only supports three types: `json`, `parquet`, `csv`. Valid values: `json`, `parquet`, `csv`.
  **According to the different format, please select the following parameters**
* `json_enable_tag` - (Optional, Bool) Whether to deliver the label.
* `csv_config_delimiter` - (Optional, String) Separator configuration in csv configuration format.
* `csv_config_columns` - (Optional, List) Field configuration in csv configuration format.
* `csv_config_nullidentifier` - (Optional, String) Invalid field content.
* `csv_config_quote` - (Optional, String) Escape character under csv configuration.
* `csv_config_header` - (Optional, Bool) Indicates whether to write the field name to the CSV file, the default value is `false`.
* `csv_config_linefeed` - (Optional, String) lineFeed in csv configuration.
* `parquet_config` - (Optional) Configure to use parquet storage format. See [`parquet_config`](#parquet_config) below.

---

### `parquet_config`

* `name` - (Required, String) The name of the key.
* `type` - (Required, String) Type of configuration name.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the log oss shipper.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 mins) Used when Creating LogOssShipper instance.
* `update` - (Defaults to 1 mins) Used when Updating LogOssShipper instance.
* `delete` - (Defaults to 1 mins) Used when terminating the LogOssShipper instance.

## Import

Log oss shipper can be imported using the id or name, e.g.

```shell
$ terraform import alicloud_log_oss_shipper.example tf-log-project:tf-log-logstore:tf-log-shipper
```
