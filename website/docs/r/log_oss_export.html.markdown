---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_oss_export"
sidebar_current: "docs-alicloud-resource-log-oss-export"
description: |-
  Provides a Alicloud log oss export resource.
---

# alicloud_log_oss_export

Log service data delivery management, this service provides the function of delivering data in logstore to oss product storage. [Refer to details](https://www.alibabacloud.com/help/en/log-service/latest/ship-logs-to-oss-new-version).

-> **NOTE:** This resource is no longer maintained. It is recommended to use the new resource alicloud_sls_oss_export_sink.
[Refer to details](https://www.alibabacloud.com/help/en/terraform/alicloud-sls-oss-export-sink).

-> **NOTE:** Available since v1.187.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_oss_export&exampleId=a3c3c919-1643-aff7-cfdd-5905a13ccd7c1524c14e&activeTab=example&spm=docs.r.log_oss_export.0.a3c3c91916&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
  tags = {
    Created = "TF",
    For     = "example",
  }
}

resource "alicloud_log_store" "example" {
  project_name          = alicloud_log_project.example.project_name
  logstore_name         = "example-store"
  retention_period      = 3650
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_log_oss_export" "example" {
  project_name      = alicloud_log_project.example.project_name
  logstore_name     = alicloud_log_store.example.logstore_name
  export_name       = "terraform-example"
  display_name      = "terraform-example"
  bucket            = "example-bucket"
  prefix            = "root"
  suffix            = ""
  buffer_interval   = 300
  buffer_size       = 250
  compress_type     = "none"
  path_format       = "%Y/%m/%d/%H/%M"
  content_type      = "json"
  json_enable_tag   = true
  role_arn          = "role_arn_for_oss_write"
  log_read_role_arn = "role_arn_for_sls_read"
  time_zone         = "+0800"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_log_oss_export&spm=docs.r.log_oss_export.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, ForceNew, String) The name of the log project. It is the only in one Alicloud account.
* `logstore_name` - (Required, ForceNew, String) The name of the log logstore.
* `export_name` - (Required, ForceNew, String) Delivery configuration name, it can only contain lowercase letters, numbers, dashes `-` and underscores `_`. It must start and end with lowercase letters or numbers, and the name must be 2 to 128 characters long.
* `display_name` - (Optional, String) The display name for oss export. Note: although this argument is marked as Optional in the schema, it is required on the server side. The SLS OSS export API rejects the delivery job if no display name is specified, so we recommend that you always set `display_name` explicitly. The corresponding `display_name` argument of the new resource `alicloud_sls_oss_export_sink` is declared as Required.
* `from_time` - (Optional, Int) The log from when to export to oss.
* `prefix` - (Optional, String) The data synchronized from Log Service to OSS will be stored in this directory of Bucket.
* `suffix` - (Optional, String) The suffix for the objects in which the shipped data is stored.
* `bucket` - (Required, String) The name of the oss bucket.
* `buffer_interval` - (Required, Int) How often is it delivered every interval.
* `buffer_size` - (Required, Int) Automatically control the creation interval of delivery tasks and set the upper limit of an OSS object size (calculated in uncompressed), unit: `MB`.
* `role_arn` - (Optional, String) Used to write to oss bucket, the OSS Bucket owner creates the role mark which has the oss bucket write policy, such as `acs:ram::13234:role/logrole`.
* `log_read_role_arn` - (Optional, String, Available since v1.188.0) Used for logstore reading, the role should have log read policy, such as `acs:ram::13234:role/logrole`, if `log_read_role_arn` is not set, `role_arn` is used to read logstore.
* `compress_type` - (Optional, Computed, String) OSS data storage compression method, support: `none`, `snappy`, `zstd`, `gzip`. Among them, none means that the original data is not compressed, and snappy means that the data is compressed using the snappy algorithm, which can reduce the storage space usage of the `OSS Bucket`. Valid values: `none`, `zstd`, `gzip`, `snappy`.
* `path_format` - (Required, String) The OSS Bucket directory is dynamically generated according to the creation time of the export task, it cannot start with a forward slash `/`, the default value is `%Y/%m/%d/%H/%M`.
* `time_zone` - (Required, String) This time zone that is used to format the time, `+0800` e.g.
* `content_type` - (Required, String) Storage format, only supports three types: `json`, `parquet`, `orc`, `csv`. Valid values: `json`, `parquet`, `csv`, `orc`.
  **According to the different format, please select the following parameters**
* `json_enable_tag` - (Optional, Bool) Whether to deliver the label when `content_type` = `json`.
* `csv_config_delimiter` - (Optional, String) Separator configuration in csv `content_type`.
* `csv_config_columns` - (Optional, List) Field configuration in csv `content_type`.
* `csv_config_null` - (Optional, String) Invalid field content in csv `content_type`.
* `csv_config_quote` - (Optional, String) The quote character in csv `content_type`, used to enclose fields that contain the `csv_config_delimiter` or other special characters.
* `csv_config_header` - (Optional, Bool) Indicates whether to write the field name to the CSV file, the default value is `false`.
* `csv_config_linefeed` - (Optional, String) The line feed character in csv `content_type`. The provider sends an empty string when this argument is omitted, and the server treats the empty string as a valid value instead of applying the `\n` default. Set `csv_config_linefeed = "\n"` explicitly if a newline is required.
* `csv_config_escape` - (Optional, String) The escape character in csv `content_type`, used to escape the `csv_config_quote` character when it occurs inside a quoted field. This argument exists only in the old OSS export interface. The new interface used by `alicloud_sls_oss_export_sink` has no escape field in the csv contentDetail, where `quote` is used to specify the custom escape character.
* `config_columns` - (Optional) Configure columns when `content_type` is `parquet` or `orc`. See [`config_columns`](#config_columns) below.

---

### `config_columns`

* `name` - (Required, String) The name of the key.
* `type` - (Required, String) Type of configuration name.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the log oss export.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 1 mins) Used when Creating LogOssexport instance.
* `update` - (Defaults to 1 mins) Used when Updating LogOssexport instance.
* `delete` - (Defaults to 1 mins) Used when terminating the LogOssexport instance.

## Import

Log oss export can be imported using the id or name, e.g.

```shell
$ terraform import alicloud_log_oss_export.example tf-log-project:tf-log-logstore:tf-log-export
```
