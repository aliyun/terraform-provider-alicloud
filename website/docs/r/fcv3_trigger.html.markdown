---
subcategory: "Function Compute Service V3 (FCV3)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fcv3_trigger"
description: |-
  Provides a Alicloud FCV3 Trigger resource.
---

# alicloud_fcv3_trigger

Provides a FCV3 Trigger resource.

A trigger is a way of triggering the execution of a function. In the event-driven computing model, the event source is the producer of the event, the function is the handler of the event, and the trigger provides a centralized and unified way to manage different event sources. In the event source, when the event occurs, if the rules defined by the trigger are met,.

For information about FCV3 Trigger and how to use it, see [What is Trigger](https://www.alibabacloud.com/help/en/functioncompute/api-fc-2023-03-30-createtrigger).

-> **NOTE:** Available since v1.228.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_fcv3_trigger&exampleId=27eb3c9b-5693-567a-b806-d095e2f839501d608279&activeTab=example&spm=docs.r.fcv3_trigger.0.27eb3c9b56&intl_lang=EN_US" target="_blank">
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

variable "function_name" {
  default = "TerraformTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TerraformTrigger_CDN"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}

data "alicloud_account" "current" {
}

resource "alicloud_fcv3_trigger" "default" {
  trigger_type    = "cdn_events"
  trigger_name    = var.name
  description     = "create"
  qualifier       = "LATEST"
  trigger_config  = jsonencode({ "eventName" : "CachedObjectsPushed", "eventVersion" : "1.0.0", "notes" : "example", "filter" : { "domain" : ["example.com"] } })
  source_arn      = "acs:cdn:*:${data.alicloud_account.current.id}"
  invocation_role = "acs:ram::${data.alicloud_account.current.id}:role/aliyuncdneventnotificationrole"
  function_name   = alicloud_fcv3_function.function.function_name
}
```

HTTP Trigger

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_fcv3_trigger&exampleId=17b0b99e-bc39-9405-cad2-50772d0586c71bba4d44&activeTab=example&spm=docs.r.fcv3_trigger.1.17b0b99ebc&intl_lang=EN_US" target="_blank">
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

variable "function_name" {
  default = "TerraformTriggerResourceAPI"
}

variable "trigger_name" {
  default = "TerraformTrigger_HTTP"
}

resource "alicloud_fcv3_function" "function" {
  memory_size = "512"
  cpu         = 0.5
  handler     = "index.Handler"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  function_name = var.name
  runtime       = "python3.9"
  disk_size     = "512"
  log_config {
    log_begin_rule = "None"
  }
}

data "alicloud_account" "current" {
}

resource "alicloud_fcv3_trigger" "default" {
  trigger_type   = "http"
  trigger_name   = var.name
  description    = "create"
  qualifier      = "LATEST"
  trigger_config = jsonencode({ "authType" : "anonymous", "methods" : ["GET", "POST"] })
  function_name  = alicloud_fcv3_function.function.function_name
}


output "output_calicloud_fcv3_trigger_internet" {
  value = resource.alicloud_fcv3_trigger.default.http_trigger[0].url_internet
}

output "output_calicloud_fcv3_trigger_intranet" {
  value = resource.alicloud_fcv3_trigger.default.http_trigger[0].url_intranet
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_fcv3_trigger&spm=docs.r.fcv3_trigger.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `description` - (Optional, String) Description of the trigger
* `function_name` - (Required, ForceNew, String) Function Name
* `invocation_role` - (Optional, String) The role required by the event source (such as OSS) to call the function.
* `qualifier` - (Required, ForceNew, String) The version or alias of the function
* `source_arn` - (Optional, ForceNew, Computed, String) Trigger Event source ARN
* `trigger_config` - (Optional, String) The configuration of the trigger, in JSON format. The keys depend on `trigger_type`:
  - `http` - The HTTP trigger configuration. It contains `methods` (the HTTP methods, such as `GET`, `POST`, `PUT` and `DELETE`), `authType` (`anonymous` or `function`) and `disableURLInternet` (whether to disable the public URL), for example `{"methods":["GET","POST"],"authType":"anonymous","disableURLInternet":false}`.
  - `timer` - The timer trigger configuration. It contains `payload` (the event payload), `cronExpression` (the schedule expression, such as `@every 1m`) and `enable` (whether to enable the trigger), for example `{"payload":"hello","cronExpression":"@every 1m","enable":true}`.
  - `oss` - The OSS trigger configuration. It contains `events` (the event types, such as `oss:ObjectCreated:PutObject`) and the object key filters `filter.key.prefix` and `filter.key.suffix`.

  ~> **WARNING:** **Removing a declared key does not clear it on the trigger.** Function Compute merges the submitted configuration into the existing trigger configuration:<br>
  &nbsp;&nbsp;- An omitted key keeps its current value; setting it to `null` does not clear it either.<br>
  &nbsp;&nbsp;- Set the key to the desired value to update it, or recreate the trigger to remove it.<br>
  &nbsp;&nbsp;- Removing the whole `trigger_config` argument leaves the current configuration unchanged.

  -> **NOTE:** **Keys added by the service are ignored when planning.** The attribute reports the JSON document declared in the configuration:<br>
  &nbsp;&nbsp;- Keys added by the service are not exposed by the attribute.<br>
  &nbsp;&nbsp;- **After import**, the attribute reports the configuration returned by the service until the next apply normalizes it to the configured value.
* `trigger_name` - (Optional, ForceNew, Computed, String) Trigger Name
* `trigger_type` - (Required, ForceNew, String) The type of the trigger. Currently, the supported types include oss, log, http, timer, tablestore, `cdn_events`, `mns_topic` and eventbridge.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<function_name>:<trigger_name>`.
* `create_time` - (String) Creation time
* `http_trigger` - (Available since v1.234.0) HTTP trigger information
* `last_modified_time` - (String, Available since v1.234.0) The last modified time of the trigger
* `status` - (String) The state of the trigger
* `target_arn` - (String, Available since v1.234.0) Resource identity of the function
* `trigger_id` - (String, Available since v1.234.0) Trigger ID

---

### `http_trigger`

The http_trigger supports the following attributes:

* `url_internet` - (String) The public domain name address. On the Internet, you can access the HTTP Trigger through the HTTP protocol or HTTPS protocol.
* `url_intranet` - (String) The private domain name address. In a VPC, you can access the HTTP Trigger through HTTP or HTTPS.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Trigger.
* `delete` - (Defaults to 5 mins) Used when delete the Trigger.
* `update` - (Defaults to 5 mins) Used when update the Trigger.

## Import

FCV3 Trigger can be imported using the id, which consists of function_name and trigger_name, e.g.

```shell
$ terraform import alicloud_fcv3_trigger.example <function_name>:<trigger_name>
```
