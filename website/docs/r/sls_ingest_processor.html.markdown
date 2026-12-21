---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_ingest_processor"
description: |-
  Provides a Log Service (SLS) Ingest Processor resource.
---

# alicloud_sls_ingest_processor

Provides a Log Service (SLS) Ingest Processor resource.

For information about Log Service (SLS) Ingest Processor and how to use it, see [What is Ingest Processor](https://next.api.alibabacloud.com/document/Sls/2020-12-30/PutIngestProcessor).

-> **NOTE:** Available since v2.8.0.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
    random = {
      source = "hashicorp/random"
    }
  }
}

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
  description  = "terraform example project for ingest processor"
}

resource "alicloud_sls_ingest_processor" "default" {
  project_name   = alicloud_log_project.default.project_name
  processor_name = "parse-nginx-log"
  display_name   = "Nginx log parsing"
  description    = "Parse the Nginx access log with SPL."

  configuration {
    spl        = "* | project content"
    parse_fail = "keep"
  }
}
```

## Argument Reference

The following arguments are supported:

* `configuration` - (Required, List) The SPL processing configuration of the ingest processor. Exactly one `configuration` block is required. See [`configuration`](#configuration) below.
* `description` - (Optional, Computed, String) The description of the ingest processor. Defaults to `""`. When omitted or set to an empty string, the description is cleared.
* `display_name` - (Required, String) The display name of the ingest processor.
* `processor_name` - (Required, ForceNew, String) The name of the ingest processor. It must be unique within the project. Changing this forces a new resource to be created.
* `project_name` - (Required, ForceNew, String) The name of the Log Service (SLS) project that contains the ingest processor. The project must already exist; use `alicloud_log_project` to create it. Changing this forces a new resource to be created.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `configuration`

* `spl` - (Required, String) The SPL statement used to transform the ingested data. For example, `* | project content` keeps only the `content` field.
* `parse_fail` - (Optional, Computed, String) The action taken when the SPL statement fails to process a record. Valid values: `keep` and `drop`. `keep` retains the original data and `drop` discards the original data. When omitted, the value reported by the service is used; removing the attribute after it has been set retains its current value.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the ingest processor. The value is formulated as `<project_name>:<processor_name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Optional, String) Used when creating the Ingest Processor. Defaults to `5m`.
* `update` - (Optional, String) Used when updating the Ingest Processor. Defaults to `5m`.
* `delete` - (Optional, String) Used when deleting the Ingest Processor. Defaults to `5m`.

## Import

Log Service (SLS) Ingest Processor can be imported using the ID, e.g.

```shell
$ terraform import alicloud_sls_ingest_processor.example <project_name>:<processor_name>
```
