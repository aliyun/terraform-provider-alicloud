---
subcategory: "Function Compute Service V3 (FCV3)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fcv3_provision_config"
description: |-
  Provides a Alicloud FCV3 Provision Config resource.
---

# alicloud_fcv3_provision_config

Provides a FCV3 Provision Config resource.

Function Reservation Configuration.

For information about FCV3 Provision Config and how to use it, see [What is Provision Config](https://www.alibabacloud.com/help/en/functioncompute/fc-3-0/developer-reference/api-fc-2023-03-30-putprovisionconfig).

-> **NOTE:** Available since v1.230.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_fcv3_provision_config&exampleId=cb9245ba-4fea-f37a-f548-4c559f5a5e8674cd4c17&activeTab=example&spm=docs.r.fcv3_provision_config.0.cb9245ba4f&intl_lang=EN_US" target="_blank">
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

provider "alicloud" {
  region = "cn-shanghai"
}

variable "name" {
  type        = string
  description = "Use a distinct lowercase prefix for each deployment in the same account."
  default     = "tf-fcv3-provision"
}

data "alicloud_account" "current" {}

locals {
  example_name = "${var.name}-${data.alicloud_account.current.id}"
}

resource "alicloud_log_project" "default" {
  project_name = local.example_name
  description  = var.name
}

resource "alicloud_log_store" "default" {
  project_name          = alicloud_log_project.default.project_name
  logstore_name         = local.example_name
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_fcv3_function" "function" {
  memory_size   = "512"
  cpu           = 0.5
  handler       = "index.handler"
  function_name = local.example_name
  runtime       = "python3.10"
  disk_size     = "512"
  code {
    zip_file = "UEsDBBQACAAIAAAAAAAAAAAAAAAAAAAAAAAIAAAAaW5kZXgucHmEkEFKxEAQRfd9ig9ZTCJOooIwDMwNXLqXnnQlaalUhU5lRj2KZ/FOXkESGR114bJ/P/7jV4b1xRq1hijtFpM1682cuNgPmgysbRulPT0fRxXnMtwrSPyeCdYRokSLnuMLJTTkbUqEvDMbxm1VdcRD6Tk+T1LW2ldB66knsYdA5iNX17ebm6tN2VnPhcswMPmREPuBacb+CiapLarAj9gT6/H97dVlCNScY3mtYvRkxdZlwDKDEnanPWVLdrdkeXEGlFEazVdfPVHaVeHc3N15CUwppwOJXeK7HshAB8NuOU7J6sP4SRXuH/EvbUfMiqMmDqv5M5FNSfAj/wgAAP//UEsHCPl//NYAAQAArwEAAFBLAQIUABQACAAIAAAAAAD5f/zWAAEAAK8BAAAIAAAAAAAAAAAAAAAAAAAAAABpbmRleC5weVBLBQYAAAAAAQABADYAAAA2AQAAAAA="
  }
  log_config {
    enable_instance_metrics = true
    enable_request_metrics  = true
    project                 = alicloud_log_project.default.project_name
    logstore                = alicloud_log_store.default.logstore_name
    log_begin_rule          = "None"
  }
}

resource "alicloud_fcv3_provision_config" "default" {
  target = "1"
  target_tracking_policies {
    name          = "t1"
    start_time    = "2030-10-10T10:10:10Z"
    end_time      = "2035-10-10T10:10:10Z"
    min_capacity  = "0"
    max_capacity  = "1"
    metric_target = "1"
    metric_type   = "ProvisionedConcurrencyUtilization"
  }
  target_tracking_policies {
    metric_target = "1"
    metric_type   = "ProvisionedConcurrencyUtilization"
    name          = "t2"
    start_time    = "2030-10-10T10:10:10Z"
    end_time      = "2035-10-10T10:10:10Z"
    min_capacity  = "0"
    max_capacity  = "1"
  }
  target_tracking_policies {
    metric_type   = "ProvisionedConcurrencyUtilization"
    time_zone     = "Asia/Shanghai"
    name          = "t3"
    start_time    = "2030-10-10T10:10:10"
    end_time      = "2035-10-10T10:10:10"
    min_capacity  = "0"
    max_capacity  = "1"
    metric_target = "1"
  }

  scheduled_actions {
    target              = "0"
    name                = "s1"
    start_time          = "2030-10-10T10:10:10Z"
    end_time            = "2035-10-10T10:10:10Z"
    schedule_expression = "cron(0 0 4 * * *)"
  }
  scheduled_actions {
    name                = "s2"
    start_time          = "2030-10-10T10:10:10Z"
    end_time            = "2035-10-10T10:10:10Z"
    schedule_expression = "cron(0 0 6 * * *)"
    target              = "1"
  }
  scheduled_actions {
    start_time          = "2030-10-10T10:10:10"
    end_time            = "2035-10-10T10:10:10"
    schedule_expression = "cron(0 0 7 * * *)"
    target              = "0"
    time_zone           = "Asia/Shanghai"
    name                = "s3"
  }

  qualifier           = "LATEST"
  always_allocate_gpu = "true"
  function_name       = alicloud_fcv3_function.function.function_name
  always_allocate_cpu = "true"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_fcv3_provision_config&spm=docs.r.fcv3_provision_config.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `always_allocate_cpu` - (Optional, Computed, Bool) Whether the CPU is always allocated. Defaults to `true`. If you omit the argument, the value returned by the service is stored and no diff is generated; removing the argument does not trigger an update.
* `always_allocate_gpu` - (Optional, Computed, Bool) Whether to always assign GPU to function instance. Defaults to `true`. For a function without GPU, the service keeps this value consistent with `always_allocate_cpu`, so configure both arguments with the same value in that case; different values produce a persistent diff. If you omit the argument, the value returned by the service is stored and no diff is generated; removing the argument does not trigger an update.
* `function_name` - (Required, ForceNew, String) The name of the function. If this parameter is not specified, the provisioned configurations of all functions are listed.
* `qualifier` - (Optional, String) The function alias or `LATEST`. Defaults to `LATEST`. Omitting it is equivalent to setting it explicitly, and switching between those forms does not replace the resource. Changing between different qualifiers plans a replacement: Terraform deletes the old qualifier's configuration and creates the new one. Replacement requires `function_name` and `qualifier` to be known during planning. Planning rejects the switch if the target qualifier already has an independent provision configuration. Replacement checks again before deleting the old configuration, including for tainted state, and creation checks once more before calling the upsert API so an existing target is not overwritten. Changing `target` or other mutable arguments within the same qualifier remains an in-place update. The resource ID remains the function name for state and import compatibility, so do not manage multiple qualifiers of the same function as separate resources.
* `scheduled_actions` - (Optional, List) Timing policy configuration See [`scheduled_actions`](#scheduled_actions) below.
* `target` - (Optional, Computed, Int) Default number of reserved instances. Valid values: `0-10000`. The API requires `target` on every write, so set it when you create the resource; creating the resource without `target` fails. This argument maps to the API `defaultTarget` and is written through both the required `target` field and `defaultTarget`. While a target tracking policy or a scheduled action is active, the service reports the policy-computed runtime target separately and Read does not map that runtime value into `target`, so an update triggered by another argument keeps the configured default instead of turning the temporary policy target into the new default. If an older Provider version already stored a runtime value in state, that legacy value can remain until an authoritative default is available; the next update recovers the default from the same qualifier instead of trusting the legacy value. Omitting the argument is supported only for an existing resource (for example after an import, or after you remove the argument from the configuration), where the next update reads the current default from the same qualifier instead of `0`. If the service response omits `defaultTarget` and no safe fallback is available, the update fails instead of writing `0` as the new default; set `target` explicitly in that case.
* `target_tracking_policies` - (Optional, List) Metric tracking scaling policy configuration See [`target_tracking_policies`](#target_tracking_policies) below.

---

### `scheduled_actions`

The scheduled_actions supports the following:

* `end_time` - (Optional, String) Policy expiration time
* `name` - (Optional, String) Policy Name
* `schedule_expression` - (Optional, String) Timing Configuration
* `start_time` - (Optional, String) Policy effective time
* `target` - (Optional, Int) Number of reserved target resources
* `time_zone` - (Optional, String) Time zone.

---

### `target_tracking_policies`

The target_tracking_policies supports the following:

* `end_time` - (Optional, String) Policy expiration time
* `max_capacity` - (Optional, Int) Maximum value of expansion
* `metric_target` - (Optional, Float) Tracking value of the indicator
* `metric_type` - (Optional, String) Provisionedconcurrency utilization: Concurrency utilization of reserved mode instances. CPU utilization: CPU utilization. GPUMemUtilization:GPU utilization
* `min_capacity` - (Optional, Int) Minimum Shrinkage
* `name` - (Optional, String) Policy Name
* `start_time` - (Optional, String) Policy Effective Time
* `time_zone` - (Optional, String) Time zone.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `current` - (Int, Available since v1.234.0) Number of actual resources
* `current_error` - (String, Available since v1.234.0) Error message when a Reserved Instance creation fails
* `function_arn` - (String, Available since v1.234.0) Resource Description of the function

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Provision Config.
* `delete` - (Defaults to 5 mins) Used when delete the Provision Config.
* `update` - (Defaults to 5 mins) Used when update the Provision Config.

## Import

FCV3 Provision Config can be imported using the function name, e.g.

```shell
$ terraform import alicloud_fcv3_provision_config.example <function_name>
```

A function-name import reads the `LATEST` provision configuration and stores `qualifier = "LATEST"`. Existing state with an omitted qualifier remains compatible and is not replaced. A function name alone does not identify or import a named alias's configuration.
