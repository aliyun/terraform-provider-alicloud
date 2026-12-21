---
subcategory: "ECS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ecs_diagnostic_report"
description: |-
  Provides a Alicloud ECS Diagnostic Report resource.
---

# alicloud_ecs_diagnostic_report

Provides a ECS Diagnostic Report resource.

For information about ECS Diagnostic Report and how to use it, see [What is Diagnostic Report](https://next.api.alibabacloud.com/document/Ecs/2014-05-26/CreateDiagnosticReport).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The API has no update operation. Changing `resource_id`, `additional_options`, `metric_set_id`, `start_time` or `end_time` destroys the existing diagnostic report and creates a new one. A change limited to the `timeouts` block is applied to state in place without calling the API.

-> **NOTE:** `additional_options` is only sent to `CreateDiagnosticReport` and is not returned by `DescribeDiagnosticReportAttributes`. It cannot be refreshed after creation. After import, setting `additional_options` in the configuration replaces the diagnostic report.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_zones" "default" {
  available_disk_category     = "cloud_essd"
  available_resource_creation = "Instance"
}

data "alicloud_images" "default" {
  most_recent  = true
  owners       = "system"
  architecture = "x86_64"
  os_type      = "linux"
}

data "alicloud_instance_types" "default" {
  availability_zone = data.alicloud_zones.default.zones.0.id
  image_id          = data.alicloud_images.default.images.0.id
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "192.168.192.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_security_group" "default" {
  security_group_name = var.name
  vpc_id              = alicloud_vpc.default.id
}

resource "alicloud_instance" "default" {
  image_id                   = data.alicloud_images.default.images.0.id
  instance_type              = data.alicloud_instance_types.default.instance_types.0.id
  security_groups            = alicloud_security_group.default.*.id
  internet_charge_type       = "PayByTraffic"
  internet_max_bandwidth_out = "10"
  availability_zone          = data.alicloud_zones.default.zones.0.id
  instance_charge_type       = "PostPaid"
  vswitch_id                 = alicloud_vswitch.default.id
  instance_name              = var.name
}

resource "alicloud_ecs_diagnostic_report" "default" {
  resource_id = alicloud_instance.default.id

  additional_options = {
    env  = "prod"
    mode = "full"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ecs_diagnostic_report&spm=docs.r.ecs_diagnostic_report.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `resource_id` - (Required, ForceNew, String) The ID of the ECS instance to diagnose. Changing this value destroys the existing report and creates a new one.
* `additional_options` - (Optional, ForceNew, Map) The additional options of the diagnostic report, as a JSON object. The map is sent to `CreateDiagnosticReport` as the `AdditionalOptions` query parameter. Changing this value destroys the existing report and creates a new one.
* `end_time` - (Optional, Computed, ForceNew, String) The end of the time range to diagnose, in ISO 8601 format with the UTC time zone, for example `2022-07-11T14:00Z`. It only takes effect for diagnostic metrics that do not require running Cloud Assistant commands inside the guest OS. If omitted, no end time is sent and the API applies its default time range (observed as the creation time); the computed value reflects the value returned by Describe, and removing the argument after creation keeps the value already stored in state. Changing this value destroys the existing report and creates a new one.
* `metric_set_id` - (Optional, Computed, ForceNew, String) The ID of the diagnostic metric set. If omitted, the default metric set `dms-instancedefault` is used; the computed value reflects the effective metric set returned by the API. Changing this value destroys the existing report and creates a new one.
* `start_time` - (Optional, Computed, ForceNew, String) The start of the time range to diagnose, in ISO 8601 format with the UTC time zone, for example `2022-07-11T12:00Z`. It only takes effect for diagnostic metrics that do not require running Cloud Assistant commands inside the guest OS. If omitted, no start time is sent and the API applies its default time range (observed as two days before creation); the computed value reflects the value returned by Describe, and removing the argument after creation keeps the value already stored in state. Changing this value destroys the existing report and creates a new one.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `10m` or `1h`:

* `create` - (Defaults to `5m`.) Used when creating the diagnostic report, including the read-back after creation.
* `read` - (Defaults to `1m`.) Used when refreshing the diagnostic report.
* `delete` - (Defaults to `10m`.) Used when deleting the diagnostic report, including waiting until it is no longer visible.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the diagnostic report.

## Import

ECS Diagnostic Report can be imported using the id, e.g.

```shell
$ terraform import alicloud_ecs_diagnostic_report.example <report_id>
```
