---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_store"
description: |-
  Provides a Alicloud SLS Log Store resource.
---

# alicloud_log_store

Provides a SLS Log Store resource.

For information about SLS Log Store and how to use it, see [What is Log Store](https://www.alibabacloud.com/help/doc-detail/48874.htm).

-> **NOTE:** Available since v1.0.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_store&exampleId=8fcf56ea-25cf-1ce2-e494-a4b69272608acdc4d2b1&activeTab=example&spm=docs.r.log_store.0.8fcf56ea25&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "example" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
}

resource "alicloud_log_store" "example" {
  project_name          = alicloud_log_project.example.project_name
  logstore_name         = "example-store"
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}
```

Encrypt Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_log_store&exampleId=1daa56ae-4ca5-3928-4d97-af94a3ad60a05638954f&activeTab=example&spm=docs.r.log_store.1.1daa56ae4c&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "region" {
  description = "The region of kms key."
  default     = "cn-hangzhou"
}

provider "alicloud" {
  region  = var.region
  profile = "default"
}

data "alicloud_account" "example" {
}

resource "random_integer" "default" {
  max = 99999
  min = 10000
}

data "alicloud_vpcs" "default" {
  name_regex = "^default-NODELETING$"
}

data "alicloud_vswitches" "default" {
  vpc_id = data.alicloud_vpcs.default.ids.0
}

resource "alicloud_kms_instance" "default" {
  product_version = "3"
  vpc_id          = data.alicloud_vpcs.default.ids.0
  zone_ids = [
    data.alicloud_vswitches.default.vswitches.0.zone_id,
    data.alicloud_vswitches.default.vswitches.1.zone_id
  ]
  vswitch_ids = [
    data.alicloud_vswitches.default.ids.0
  ]
  vpc_num                     = "1"
  key_num                     = "1000"
  secret_num                  = "0"
  spec                        = "1000"
  force_delete_without_backup = true
  payment_type                = "PayAsYouGo"
}

resource "alicloud_kms_key" "example" {
  description            = "terraform-example"
  pending_window_in_days = "7"
  status                 = "Enabled"
  dkms_instance_id       = alicloud_kms_instance.default.id
}

resource "alicloud_log_project" "example" {
  project_name = "terraform-example-${random_integer.default.result}"
  description  = "terraform-example"
}

resource "alicloud_log_store" "example" {
  project_name          = alicloud_log_project.example.project_name
  logstore_name         = "example-store"
  shard_count           = 1
  auto_split            = true
  max_split_shard_count = 60
  encrypt_conf {
    enable       = true
    encrypt_type = "default"
    user_cmk_info {
      cmk_key_id = alicloud_kms_key.example.id
      arn        = "acs:ram::${data.alicloud_account.example.id}:role/aliyunlogdefaultrole"
      region_id  = var.region
    }
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_log_store&spm=docs.r.log_store.example&intl_lang=EN_US)

## Module Support

You can use the existing [sls module](https://registry.terraform.io/modules/terraform-alicloud-modules/sls/alicloud)
to create SLS project, store and store index one-click, like ECS instances.

## Argument Reference

The following arguments are supported:

* `append_meta` - (Optional, Bool) Whether to append the log receive time and client IP address to logs. Defaults to `true`.
* `auto_split` - (Optional, Bool) Determines whether to automatically split a shard. Default to `false`.
* `client_ip_headers` - (Optional, List of String) Ordered HTTP request header names used to extract the client IP address when writing logs. Names are case-insensitive. A non-empty list requires `append_meta = true`. Set `[]` to clear the list, or omit the argument to leave the service configuration unmanaged. This argument is not supported when `telemetry_type = "Metrics"`. Managing it requires `log:GetLogStoreConfig` and `log:PutLogStoreConfig` permissions.
* `enable_modify` - (Optional, Computed, ForceNew, Bool) Enables modification and deletion of individual log entries. Only supported at creation for Logstores, not for `telemetry_type = "Metrics"`. Changing this value replaces the Logstore and can delete its stored logs. Omit this argument to use the service default when creating a Logstore.
* `enable_web_tracking` - (Optional, Bool) Whether open webtracking. webtracking network tracing, support the collection of HTML log, H5, Ios and android platforms.
* `encrypt_conf` - (Optional, Computed, List, Available since 1.124.0) Encrypted storage of data, providing data static protection capability, `encrypt_conf` can be updated since 1.188.0 (only enable change is supported when updating logstore). See [`encrypt_conf`](#encrypt_conf) below.
* `hot_ttl` - (Optional, Int, Available since 1.202.0) The ttl of hot storage. Default to `30`, at least 30, hot storage ttl must be less than ttl.
* `infrequent_access_ttl` - (Optional, Int, Available since v1.229.0) Low frequency storage time
* `ingest_processor` - (Optional) Associates an existing write processor in the same Project. See [`ingest_processor`](#ingest_processor) below. Not supported with `telemetry_type = "Metrics"`.
* `logstore_name` - (Optional, ForceNew, Computed, String, Available since v1.215.0) The log store, which is unique in the same project. You need to specify one of the attributes: `logstore_name`, `name`.
* `max_split_shard_count` - (Optional, Int) The maximum number of shards for automatic split, which is in the range of 1 to 256. You must specify this parameter when autoSplit is true.
* `metering_mode` - (Optional, Computed, String, Available since v1.215.0) Metering mode. The default metering mode of ChargeByFunction, ChargeByDataIngest traffic mode.
* `mode` - (Optional, Computed, String, Available since 1.202.0) The mode of storage. Default to `standard`, must be `standard` or `query`, `lite`.
* `multimodal_status` - (Optional, String) Controls the Logstore's multimodal configuration. Valid values are `Enabled` and `Disabled`. Updating the status does not replace the Logstore. Omit or remove the argument to leave the service setting unmanaged, including on import. Set `Disabled` to turn it off. This argument does not configure anonymous writes and is not supported when `telemetry_type = "Metrics"`. Managing it requires `log:GetLogStoreMultimodalConfiguration` and `log:PutLogStoreMultimodalConfiguration` permissions.
* `project_name` - (Optional, ForceNew, Computed, String, Available since v1.215.0) The project name to the log store belongs. You need to specify one of the attributes: `project_name`, `project`.
* `resource_group_id` - (Optional, Computed, ForceNew, String) Resource group ID to associate with the Logstore at creation. Omit it to use the service default. Not supported when `telemetry_type = "Metrics"`. The Logstore API does not support moving an existing Logstore to another resource group; changing this argument can replace the Logstore and delete its stored logs.
* `retention_period` - (Optional, Int) The data retention period in days. Valid values: `1` to `3650`. Defaults to `30`. A value of `3650` retains data permanently.
* `shard_count` - (Optional, ForceNew, Int) The initial number of shards. Defaults to `2`. Use the [shard split or merge operations](https://www.alibabacloud.com/help/zh/sls/product-overview/shard) to change the shard count.
* `sharding_policy` - (Optional) Hash routing policy for writing logs. See [`sharding_policy`](#sharding_policy) below. Not supported when `telemetry_type = "Metrics"`. Omit or remove the block to leave the existing policy unmanaged, including on import. To turn off an existing policy, set `enabled = false` in the block.
* `telemetry_type` - (Optional, ForceNew, String, Available since 1.179.0) Determines whether store type is metric. `Metrics` means metric store, empty means log store.

The following arguments will be discarded. Please use new fields as soon as possible:

* `project` - (Deprecated since v1.215.0, String). Field `project` has been deprecated from provider version 1.215.0. New field `project_name` instead.
* `name` - (Deprecated since v1.215.0, String). Field `name` has been deprecated from provider version 1.215.0. New field `logstore_name` instead.

---

### `encrypt_conf`

The encrypt_conf supports the following:

* `enable` - (Optional, Computed, Bool) Enable encryption. Default false.
* `encrypt_type` - (Optional, ForceNew, Computed, String) Supported encryption type, only supports `default`(AES), `m4`.
* `user_cmk_info` - (Optional, ForceNew, Computed, List) User bring your own key (BYOK) encryption Refer to details, the format is as follows. See `user_cmk_info` below. `{ "cmk_key_id": "your_cmk_key_id", "arn": "your_role_arn", "region_id": "you_cmk_region_id" }`. See [`user_cmk_info`](#encrypt_conf-user_cmk_info) below.

---

### `encrypt_conf-user_cmk_info`

The encrypt_conf-user_cmk_info supports the following:

* `arn` - (Optional, ForceNew, Computed, String) Role arn.
* `cmk_key_id` - (Optional, ForceNew, Computed, String) User master key id.
* `region_id` - (Optional, ForceNew, Computed, String) Region id where the user master key id is located.

---

### `ingest_processor`

* `processor_id` - (Required, String) The short name of a write processor in the same project, not its Terraform resource ID (`<project_name>:<processor_name>`). Set it to `""` to detach the processor without replacing the Logstore. Omit or remove the entire block to leave the association unmanaged, including on import.

If your Provider version includes `alicloud_sls_ingest_processor`, reference its `processor_name` to use a processor managed by Terraform:

```hcl
ingest_processor {
  processor_id = alicloud_sls_ingest_processor.example.processor_name
}
```

The processor must exist before the Logstore is created or updated. Changes to the association on an existing Logstore require `log:UpdateLogStoreProcessor`. A processor can transform or drop incoming logs; review its configuration before attaching it.

---

### `sharding_policy`

* `enabled` - (Required, Bool) Whether to enable hash routing. When `false`, omit the remaining fields.
* `shard_group_keys` - (Optional, List) Ordered log field names for first-level hashing. Required when enabled.
* `shard_group_count` - (Optional, Int) Number of groups. Required when enabled. Must be a power of two and less than the number of shards.
* `shard_hash_keys` - (Optional, List) Ordered log field names for second-level hashing. Required when enabled.
* `max_hash_count` - (Optional, Int) Number of hash attempts: `1`, `2`, or `4`. Required when enabled.

The two key lists are case-sensitive and must not contain duplicate entries within a list. Shard hash ranges must be uniform before enabling the policy. Review the impact on write throughput before making changes.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<project_name>:<logstore_name>`.
* `client_ip_headers_managed` - (Bool) Whether Terraform manages `client_ip_headers` for this Logstore. An explicit empty list is still managed; removing the argument stops management without changing the service configuration.
* `shards` - The shard attribute.
* `create_time` - (Int) Log library creation time. Unix timestamp format that represents the number of seconds from 1970-1-1 00:00:00 UTC calculation.

---

### `shards`

The shards supports the following attributes:

* `id` - (Int) The ID of the shard.
* `status` - (String) Shard status, only two status of `readwrite` and `readonly`.
* `begin_key` - (String) The begin value of the shard range(MD5), included in the shard range.
* `end_key` - (String) The end value of the shard range(MD5), not included in shard range.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Log Store.
* `delete` - (Defaults to 5 mins) Used when delete the Log Store.
* `update` - (Defaults to 5 mins) Used when update the Log Store.

## Import

SLS Log Store can be imported using the id, which consists of project_name and logstore_name, e.g.

```shell
$ terraform import alicloud_log_store.example <project_name>:<logstore_name>
```
