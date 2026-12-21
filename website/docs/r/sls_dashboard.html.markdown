---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_dashboard"
description: |-
  Provides a Alicloud Log Service (SLS) Dashboard resource.
---

# alicloud_sls_dashboard

Provides a Log Service (SLS) Dashboard resource. A dashboard is a visualization canvas in a project that holds chart definitions.

For information about SLS Dashboard and how to use it, see [What is Dashboard](https://next.api.alibabacloud.com/document/Sls/2020-12-30/CreateDashboard).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** This resource and the legacy `alicloud_log_dashboard` resource manage the same SLS Dashboard objects; use only one of them for a given dashboard.

-> **NOTE:** If a dashboard with the same name already exists in the project, creating this resource fails without modifying the existing dashboard. Use `terraform import` to bring the existing dashboard under management instead.

## Example Usage

Basic Usage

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
  description  = "terraform example project for sls dashboard"
}

resource "alicloud_sls_dashboard" "default" {
  project_name   = alicloud_log_project.default.project_name
  dashboard_name = "${var.name}-dashboard"
  display_name   = "${var.name}-dashboard"
  description    = "created by terraform"

  attribute = {
    type = "grid"
  }

  charts {
    title = "example-chart"
    type  = "linepro"
    search = jsonencode({
      logstore = "example-logstore"
      query    = "* | select count(*) as count"
      start    = "-1h"
      end      = "now"
    })
    display = jsonencode({
      xAxis  = ["time"]
      yAxis  = ["count"]
      xPos   = 0
      yPos   = 0
      width  = 10
      height = 8
    })
    action = jsonencode({
      type = "drilldown"
    })
  }
}
```

## Argument Reference

The following arguments are supported:

* `project_name` - (Required, ForceNew, String) The name of the SLS project that contains the dashboard.
* `dashboard_name` - (Required, ForceNew, String) The name of the dashboard. It must be unique within the project.
* `display_name` - (Required, String) The display name of the dashboard.
* `description` - (Optional, Computed, String) The description of the dashboard. When omitted, the value returned by the service is used; removing it keeps the current remote value. Set it to an empty string to clear it.
* `attribute` - (Optional, Computed, Map) The dashboard attributes, such as the layout type, as a map of non-null string values. When omitted, the value returned by the service is used; removing the attribute from the configuration keeps the current remote value. Set it to an empty map to clear the attributes. If non-string values are stored remotely outside Terraform, Read and Import store their JSON encoding as strings, and a subsequent Update sends those strings to conform to the API's `map<string,string>` wire contract.
* `charts` - (Set) The charts included in the dashboard. Every chart requires `title`, `type`, `search`, `display` and `action`; the full set is sent on create and every update. Omit the block to manage a dashboard with no charts. See [`charts`](#charts) below.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `charts`

The `charts` block supports:

* `title` - (Required, String) The chart title. It supports letters, digits, underscores and hyphens, must start and end with a letter or digit, and must be 2 to 64 characters long.
* `type` - (Required, String) The chart type, for example `linepro` or `map`.
* `search` - (Required, String) The query configuration of the chart as a JSON object. The `search`, `display` and `action` keys are always sent in the CreateDashboard and UpdateDashboard requests. An empty object `jsonencode({})` is valid and sent as-is. Use `jsonencode` to build the object, for example `jsonencode({ logstore = "example-logstore", query = "* | select count(*)", start = "-1h", end = "now" })`.
* `display` - (Required, String) The display configuration of the chart as a JSON object. An empty object `jsonencode({})` is valid and sent as-is. Use `jsonencode` to build the object.
* `action` - (Required, String) The action configuration of the chart as a JSON object. An empty object `jsonencode({})` is valid and sent as-is. Use `jsonencode` to build the object.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the dashboard. It formats as `<project_name>:<dashboard_name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Optional, String) Used when creating the Dashboard. Defaults to `5m`.
* `update` - (Optional, String) Used when updating the Dashboard. Defaults to `5m`.
* `delete` - (Optional, String) Used when deleting the Dashboard. Defaults to `5m`.

## Import

SLS Dashboard can be imported using the ID, which consists of `project_name` and `dashboard_name`, e.g.

```shell
$ terraform import alicloud_sls_dashboard.example <project_name>:<dashboard_name>
```
