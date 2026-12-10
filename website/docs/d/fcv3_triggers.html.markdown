---
subcategory: "Function Compute Service V3 (FCV3)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fcv3_triggers"
sidebar_current: "docs-alicloud-datasource-fcv3-triggers"
description: |-
  Provides a list of Fcv3 Trigger owned by an Alibaba Cloud account.
---

# alicloud_fcv3_triggers

This data source provides Fcv3 Trigger available to the user.[What is Trigger](https://next.api.alibabacloud.com/document/FC/2023-03-30/CreateTrigger)

-> **NOTE:** Available since v1.250.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-exampleTriggerResourceAPI"
}

provider "alicloud" {
  region = "cn-shanghai"
}

variable "function_name" {
  default = "terraform-exampleTriggerResourceAPI"
}

variable "trigger_name" {
  default = "exampleTrigger_HTTP"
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


resource "alicloud_fcv3_trigger" "default" {
  function_name  = alicloud_fcv3_function.function.function_name
  trigger_type   = "http"
  trigger_name   = "tf-exampleacceu-central-1fcv3trigger28547"
  description    = "create"
  qualifier      = "LATEST"
  trigger_config = jsonencode({ "authType" : "anonymous", "methods" : ["GET", "POST"] })
}

data "alicloud_fcv3_triggers" "default" {
  ids           = ["${alicloud_fcv3_trigger.default.id}"]
  name_regex    = alicloud_fcv3_trigger.default.trigger_name
  function_name = var.function_name
}

output "alicloud_fcv3_trigger_example_id" {
  value = data.alicloud_fcv3_triggers.default.triggers.0.id
}
```

## Argument Reference

The following arguments are supported:

* `function_name` - (Required, String) Function Name
* `ids` - (Optional, Computed, List) A list of Trigger IDs. The value is formulated as `<function_name>:<trigger_name>`.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Trigger IDs.
* `names` - (List) A list of name of Triggers.
* `triggers` - A list of Trigger Entries.

---

### `triggers`

The triggers supports the following attributes:

* `create_time` - (String) Creation time
* `description` - (String) Description of the trigger
* `http_trigger` - HTTP trigger information
* `invocation_role` - (String) The role required by the event source (such as OSS) to call the function.
* `last_modified_time` - (String) The last modified time of the trigger
* `qualifier` - (String) The version or alias of the function
* `source_arn` - (String) Trigger Event source ARN
* `status` - (String) The state of the trigger
* `target_arn` - (String) Resource identity of the function
* `trigger_config` - (String) Trigger configuration. The configuration varies for different types of triggers.
* `trigger_id` - (String) Trigger ID
* `trigger_name` - (String) Trigger Name
* `trigger_type` - (String) The type of the trigger. Currently, the supported types include oss, log, http, timer, tablestore, `cdn_events`, `mns_topic` and eventbridge.
* `id` - (String) The ID of the resource supplied above.

---

### `triggers-http_trigger`

The http_trigger supports the following attributes:

* `url_internet` - (String) The public domain name address. On the Internet, you can access the HTTP Trigger through the HTTP protocol or HTTPS protocol.
* `url_intranet` - (String) The private domain name address. In a VPC, you can access the HTTP Trigger through HTTP or HTTPS.
