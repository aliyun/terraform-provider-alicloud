---
subcategory: "ESA"
layout: "alicloud"
page_title: "Alicloud: alicloud_esa_site_delivery_task"
description: |-
  Provides a Alicloud ESA Site Delivery Task resource.
---

# alicloud_esa_site_delivery_task

Provides a ESA Site Delivery Task resource.

For information about ESA Site Delivery Task and how to use it, see [What is Site Delivery Task](https://next.api.alibabacloud.com/document/ESA/2024-09-10/CreateSiteDeliveryTask).

-> **NOTE:** Available since v1.247.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_esa_site_delivery_task&exampleId=9dd75504-7387-5da4-c633-0a4f018d075f263936bb&activeTab=example&spm=docs.r.esa_site_delivery_task.0.9dd7550473&intl_lang=EN_US" target="_blank">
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

variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_esa_sites" "default" {
  plan_subscribe_type = "advancedplan"
}

resource "alicloud_esa_site_delivery_task" "default" {
  http_delivery {
    standard_auth_param {
      private_key  = "terraform-example-key"
      url_path     = "v1/log/upload"
      expired_time = "300"
    }

    transform_timeout = "10"
    max_retry         = "3"
    max_batch_mb      = "5"
    compress          = "gzip"
    log_body_suffix   = "cdnVersion:1.0"
    standard_auth_on  = "false"
    log_body_prefix   = "cdnVersion:1.0"
    dest_url          = "http://11.177.129.13:8081"
    max_batch_size    = "1000"
  }

  data_center   = "global"
  discard_rate  = "0.0"
  task_name     = "${var.name}-task"
  business_type = "dcdn_log_access_l1"
  field_name    = "ConsoleLog,CPUTime,Duration,ErrorCode,ErrorMessage,ResponseSize,ResponseStatus,RoutineName,ClientRequestID,LogTimestamp,FetchStatus,SubRequestID"
  delivery_type = "http"
  site_id       = data.alicloud_esa_sites.default.sites.0.id
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_esa_site_delivery_task&spm=docs.r.esa_site_delivery_task.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `business_type` - (Required, String) Real-time log type. The service does not apply in-place changes to this field. To change it, destroy and recreate the task; the provider rejects an in-place update instead of leaving the remote value unchanged. Defaults to `dcdn_log_access_l1`. Valid values:
  - `dcdn_log_access_l1` `: access log.
  - `dcdn_log_er`: edge function log.
  - `dcdn_log_waf`: security protection log.
  - `dcdn_log_ipa`: 4 layer acceleration log.
* `data_center` - (Required, ForceNew, String) Data Center. Valid values:
  - `cn`: Mainland China.
  - `sg`: Global (excluding Mainland China).
* `delivery_type` - (Required, ForceNew, String) Delivery Type:
  - `sls`: Alibaba Cloud Log Service.
  - `http`: Http service.
  - `aws3`: Amazon s3 service.
  - `oss`: Alibaba Cloud Object Storage Service.
  - `kafka`: Kafka service.
  - `aws3cmpt`: Amazon s3 Compatible Service.
* `discard_rate` - (Optional, Float) If the discard rate is not filled, the default value is 0.
* `field_name` - (Required, String) The list of delivery fields to be modified, separated by commas.
* `http_delivery` - (Optional, List) HTTP delivery configuration parameters. See [`http_delivery`](#http_delivery) below.

  -> **NOTE:** This block is immutable after resource creation. To change it, destroy and recreate the task; the provider rejects an in-place update instead of reporting success without applying the new configuration.

* `kafka_delivery` - (Optional, List) Kafka delivery configuration parameters. See [`kafka_delivery`](#kafka_delivery) below.

  -> **NOTE:** This block is immutable after resource creation. To change it, destroy and recreate the task; the provider rejects an in-place update instead of reporting success without applying the new configuration.

* `oss_delivery` - (Optional, List) OSS delivery configuration. See [`oss_delivery`](#oss_delivery) below.

  -> **NOTE:** This block is immutable after resource creation. To change it, destroy and recreate the task; the provider rejects an in-place update instead of reporting success without applying the new configuration.

* `s3_delivery` - (Optional, List) S3/S3 compatible delivery configuration parameters. See [`s3_delivery`](#s3_delivery) below.

  -> **NOTE:** This block is immutable after resource creation. To change it, destroy and recreate the task; the provider rejects an in-place update instead of reporting success without applying the new configuration.

* `site_id` - (Required, ForceNew, String) The site ID, which can be obtained by calling the [ListSites](https://help.aliyun.com/document_detail/2850189.html) interface.
* `sls_delivery` - (Optional, List) SLS delivery configuration. See [`sls_delivery`](#sls_delivery) below.

  -> **NOTE:** This block is immutable after resource creation. To change it, destroy and recreate the task; the provider rejects an in-place update instead of reporting success without applying the new configuration.

* `status` - (Optional, Computed, String) Task status, value:
  - `online`: push in.
  - `offline`: deactivated.
* `task_name` - (Required, ForceNew, String) The task name.

---

### `http_delivery`

The http_delivery supports the following:

* `compress` - (Optional, String)
* `dest_url` - (Optional, String)
* `header_param` - (Optional, Map)
* `log_body_prefix` - (Optional, String)
* `log_body_suffix` - (Optional, String)
* `max_batch_mb` - (Optional, Int)
* `max_batch_size` - (Optional, Int)
* `max_retry` - (Optional, Int)
* `query_param` - (Optional, Map)
* `standard_auth_on` - (Optional, Bool)
* `standard_auth_param` - (Optional, List)  See [`standard_auth_param`](#http_delivery-standard_auth_param) below.
* `transform_timeout` - (Optional, Int)

---

### `http_delivery-standard_auth_param`

The http_delivery-standard_auth_param supports the following:

* `expired_time` - (Optional, Int)
* `private_key` - (Optional, Sensitive, String)
* `url_path` - (Optional, String)

---

### `kafka_delivery`

The kafka_delivery supports the following:

* `balancer` - (Optional, String)
* `brokers` - (Optional, List)
* `compress` - (Optional, String) The compression method. By default, data is not compressed.
* `machanism_type` - (Optional, String)
* `password` - (Optional, Sensitive, String)
* `topic` - (Optional, String)
* `user_auth` - (Optional, Bool)
* `user_name` - (Optional, String)

---

### `oss_delivery`

The oss_delivery supports the following:

* `aliuid` - (Optional, String)
* `bucket_name` - (Optional, String)
* `prefix_path` - (Optional, String)
* `region` - (Optional, String) The region ID of the service.

---

### `s3_delivery`

The s3_delivery supports the following:

* `access_key` - (Optional, Sensitive, String)
* `bucket_path` - (Optional, String)
* `endpoint` - (Optional, String)
* `prefix_path` - (Optional, String)
* `region` - (Optional, String)
* `s3_cmpt` - (Optional, Bool)
* `secret_key` - (Optional, Sensitive, String)
* `server_side_encryption` - (Optional, Bool) Server-side encryption
* `vertify_type` - (Optional, String) Authentication Type

---

### `sls_delivery`

The sls_delivery supports the following:

* `sls_log_store` - (Optional, String)
* `sls_project` - (Optional, String)
* `sls_region` - (Optional, String)

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<site_id>:<task_name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Site Delivery Task.
* `delete` - (Defaults to 5 mins) Used when delete the Site Delivery Task.
* `update` - (Defaults to 5 mins) Used when update the Site Delivery Task.

## Import

ESA Site Delivery Task can be imported using the id, which consists of site_id and task_name, e.g.

```shell
$ terraform import alicloud_esa_site_delivery_task.example <site_id>:<task_name>
```

The API can omit or mask `http_delivery.standard_auth_param.private_key`, `kafka_delivery.password`, `s3_delivery.secret_key`, and `s3_delivery.access_key`. Import therefore cannot recover those credentials. After importing an HTTP, Kafka, or S3 task, run `terraform plan` and review any credential or delivery-block differences before applying.

The API can also omit non-secret values. During a normal refresh, the provider retains existing configured values for omitted response fields. It also treats the observed HTTP `max_retry = 0` and `standard_auth_param.expired_time = 0` responses, and Kafka `user_name = ""` and `machanism_type = ""` responses, as placeholders; other present response values remain authoritative. A new import has no prior configuration to retain, so it cannot faithfully reconstruct `http_delivery.max_retry`, `http_delivery.standard_auth_param.url_path`, `http_delivery.standard_auth_param.expired_time`, `oss_delivery.aliuid`, `kafka_delivery.user_name`, `kafka_delivery.machanism_type`, `s3_delivery.prefix_path`, or `s3_delivery.s3_cmpt` when the API omits them or returns these placeholders. Review those differences as well; do not suppress them in configuration.

A normal apply rejects delivery-block changes because the update API cannot apply them. To adopt the credentials and delivery configuration from Terraform, deliberately replace the imported task and its interruption window:

```shell
$ terraform apply -replace=alicloud_esa_site_delivery_task.example
```

This destroys and recreates the task with the configured delivery values. You can instead run `terraform destroy` followed by `terraform apply`. Do not suppress these differences: after a successful replacement and refresh, a subsequent plan must be empty.
