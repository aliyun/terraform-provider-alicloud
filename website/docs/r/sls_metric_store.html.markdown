---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_metric_store"
description: |-
  Provides a Alicloud SLS MetricStore resource.
---

# alicloud_sls_metric_store

Provides a SLS MetricStore resource. A MetricStore is a dedicated time-series data store in Simple Log Service for storing and querying metrics.

For information about SLS MetricStore and how to use it, see [MetricStore](https://www.alibabacloud.com/help/en/sls/developer-reference/api-sls-2020-12-30-dir-metricstore/).

-> **NOTE:** Available since v1.291.0.

-> **NOTE:** MetricStore uses pay-by-feature billing. [Pay-by-ingested-data billing](https://www.alibabacloud.com/help/en/sls/billing-per-amount-of-data-written) is not supported.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_sls_metric_store&exampleId=9a5fc871-39c1-f072-c24f-ad5ea2d8fc7144e454ec&activeTab=example&spm=docs.r.sls_metric_store.0.9a5fc87139&intl_lang=EN_US" target="_blank">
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

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_log_project" "default" {
  project_name = "${var.name}-${random_integer.default.result}"
  description  = "terraform example project for metric store"
}

resource "alicloud_sls_metric_store" "default" {
  project_name          = alicloud_log_project.default.project_name
  metric_store_name     = "${var.name}-metric-store"
  ttl                   = 30
  shard_count           = 2
  auto_split            = true
  max_split_shard_count = 64
  append_meta           = false
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_sls_metric_store&spm=docs.r.sls_metric_store.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, ForceNew, String) The name of the SLS project.
* `metric_store_name` - (Required, ForceNew, String) The name of the MetricStore.
* `ttl` - (Required, Int) The data retention period in days. Minimum value is 1.
* `shard_count` - (Required, ForceNew, Int) The number of shards for the MetricStore.
* `auto_split` - (Optional, Bool) Specifies whether to automatically split shards. Defaults to `true`.
* `max_split_shard_count` - (Optional, Int) The maximum number of shards to split when auto-split is enabled. Defaults to `64`. Valid values: `0` to `256`.
* `append_meta` - (Optional, Bool) Specifies whether to record the IP address of the requester. Defaults to `false`.
* `hot_ttl` - (Optional, Computed, Int) The data retention period in the hot storage tier, in days. Minimum value is `7`. Set to `-1` to retain data in the hot storage tier for the entire TTL.
* `infrequent_access_ttl` - (Optional, Int) The data retention period in the Infrequent Access (IA) storage tier, in days. It must be greater than `60`, and `hot_ttl + infrequent_access_ttl` must not be greater than `ttl`.
* `mode` - (Optional, ForceNew, Computed, String) The type of the MetricStore. Defaults to `standard`. Valid values: `standard`.
* `ingest_processor` - (Optional) Associates an existing write processor in the same Project. See [`ingest_processor`](#ingest_processor) below.
* `sharding_policy` - (Optional) Hash routing policy for writes. See [`sharding_policy`](#sharding_policy) below. Omit or remove the block to leave the existing policy unmanaged, including on import. To turn off an existing policy, set `enabled = false` in the block. Managing the policy requires `log:GetMetricStore` in addition to the existing create and update permissions.
* `encrypt_conf` - (Optional, Computed, List) The encryption configuration. See [`encrypt_conf`](#encrypt_conf) below.

---

### `encrypt_conf`

The `encrypt_conf` block supports:

* `enable` - (Required, Bool) Specifies whether to enable encryption.
* `encrypt_type` - (Optional, ForceNew, String) The encryption algorithm. Valid values: `default`.
* `user_cmk_info` - (Optional, ForceNew, List) The BYOK (Bring Your Own Key) configuration. See [`user_cmk_info`](#encrypt_conf-user_cmk_info) below.

---

### `encrypt_conf-user_cmk_info`

The encrypt_conf-user_cmk_info supports the following:

* `cmk_key_id` - (Optional, ForceNew, Computed, String) The ID of the CMK (Customer Master Key).
* `arn` - (Optional, Computed, String) The ARN of the RAM role that is authorized to use the CMK.
* `region_id` - (Optional, ForceNew, Computed, String) The region ID of the CMK.

---

### `ingest_processor`

* `processor_id` - (Required, String) The short name of a write processor in the same project, not its Terraform resource ID (`<project_name>:<processor_name>`). Set it to `""` to detach the processor without replacing the MetricStore. Omit or remove the entire block to leave the association unmanaged, including on import.

If your Provider version includes `alicloud_sls_ingest_processor`, reference its `processor_name` to use a processor managed by Terraform:

```hcl
ingest_processor {
  processor_id = alicloud_sls_ingest_processor.example.processor_name
}
```

Terraform uses `log:UpdateMetricStoreProcessor` to set the association after creating the MetricStore or when it changes, and `log:GetMetricStore` to read it. A processor can transform or drop incoming data; review its configuration before attaching it.

---

### `sharding_policy`

* `enabled` - (Required, Bool) Whether to enable hash routing. When `false`, omit the remaining fields.
* `shard_group_keys` - (Optional, List) Ordered field names for first-level hashing. Required when enabled.
* `shard_group_count` - (Optional, Int) Number of groups. Required when enabled. Must be a power of two and less than the number of shards.
* `shard_hash_keys` - (Optional, List) Ordered field names for second-level hashing. Required when enabled.
* `max_hash_count` - (Optional, Int) Number of hash attempts: `1`, `2`, or `4`. Required when enabled.

The two key lists are case-sensitive and must not contain duplicate entries within a list. Shard hash ranges must be uniform before enabling the policy. Review the impact on write throughput before making changes.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the MetricStore. The value is formatted as `<project_name>:<metric_store_name>`.
* `create_time` - (Int) The time when the MetricStore was created.
* `last_modify_time` - (Int) The time when the MetricStore was last modified.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 minutes) Used when creating the MetricStore.
* `update` - (Defaults to 5 minutes) Used when updating the MetricStore.
* `delete` - (Defaults to 5 minutes) Used when deleting the MetricStore.

## Import

SLS MetricStore can be imported using the id, e.g.

```shell
$ terraform import alicloud_sls_metric_store.example <project_name>:<metric_store_name>
```
