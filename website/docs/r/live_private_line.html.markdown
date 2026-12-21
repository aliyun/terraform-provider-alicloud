---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_private_line"
description: |-
  Provides a Alicloud Live Private Line resource.
---

# alicloud_live_private_line

Provides a Live Private Line resource. A private line binds a Global Accelerator (GA) instance to one live stream and accelerates either its stream pulling or its stream pushing path.

For information about Live Private Line and how to use it, see [What is Live Private Line](https://next.api.alibabacloud.com/document/live/2016-11-01/CreateLivePrivateLine).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The service exposes no update API. Every argument replaces the resource when it changes, except that the first value supplied for `reuse` and `max_bandwidth` after import is adopted into state instead of replacing the line (see [Import](#import)). Once `reuse` is set, removing it from the configuration is rejected at plan time; set it to `yes` or `no` to change the line.

-> **NOTE:** The resource ID is the composite identity `domain_name:app_name:stream_name:acceleration_type`. The service returns no single resource ID, so the four identity arguments are encoded in the ID and must be known to import the resource. A `\` or `:` inside `domain_name`, `app_name` or `stream_name` is escaped as `\\` or `\:` in the ID, so a name that contains either character still round-trips. `acceleration_area` and `video_center` are not part of the ID because `DeleteLivePrivateLine` identifies the line only by the four identity arguments, so a stream has at most one line per acceleration type.

-> **NOTE:** Create and Delete each use one operation budget for the API call, confirmation reads and final-state wait. The default Create timeout is 15 minutes because the service can take 5 to 10 minutes to configure a new line; the default Delete timeout is 5 minutes.

-> **NOTE:** Destroying the resource calls `DeleteLivePrivateLine`, which only unbinds the GA instance from the live stream. When `reuse` is `no` the instance was created by this resource and is kept by the service, so release it separately in the Global Accelerator console or with `alicloud_ga_accelerator`-managed equivalents; this resource does not delete it.

## Example Usage

Basic Usage

```terraform
variable "live_domain_name" {
  type        = string
  description = "An existing live domain owned by the account. Leave it empty to skip creating the example line."
  default     = ""
}

variable "live_video_center" {
  type        = string
  description = "The live center that owns the domain, for example cn-shanghai or cn-shenzhen."
  default     = "cn-shanghai"
}

resource "alicloud_live_private_line" "default" {
  count = var.live_domain_name == "" ? 0 : 1

  domain_name       = var.live_domain_name
  app_name          = "example_app"
  stream_name       = "example_stream"
  video_center      = var.live_video_center
  acceleration_type = "play"
  acceleration_area = "cn-shanghai"
  reuse             = "no"
  max_bandwidth     = "200"
}
```

Set `live_domain_name` to a live domain that already belongs to the account and `live_video_center` to that domain's live center to create the line; the empty domain default keeps the configuration valid when no such domain is available.

Reusing an Acceleration Instance

The service only lists an acceleration instance as reusable while it is not bound to a line and reports it as `active`. To reuse an instance that was created by a `reuse = "no"` line, first remove that line (destroying it only unbinds the instance and keeps it), wait until the instance reaches `active`, then create the new line with `reuse = "yes"` and the `instance_id` read from the removed line's state. A new instance can take 5 to 10 minutes to reach `active`, which is why the resource waits for that status during create.

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, ForceNew, String) The streaming domain name. It is part of the resource ID and must already be a live domain of the account.
* `app_name` - (Required, ForceNew, String) The application name of the stream. It is part of the resource ID.
* `stream_name` - (Required, ForceNew, String) The stream name. It is part of the resource ID.
* `video_center` - (Required, ForceNew, String) The live center of the domain. Valid values: `cn-beijing`, `cn-shanghai`, `cn-shenzhen`, `cn-qingdao`, `ap-northeast-1`, `ap-southeast-5`, `eu-central-1`, `ap-southeast-1` and `ap-south-1`.
* `acceleration_type` - (Required, ForceNew, String) The acceleration type. Valid values: `play` (stream pulling acceleration) and `publish` (stream pushing acceleration).
* `acceleration_area` - (Required, ForceNew, String) The acceleration area, such as `cn-shanghai` or `ap-southeast-1`. The valid values are the regions returned for the domain by `DescribeLivePrivateLineAreas`.
* `reuse` - (Optional, String) Whether to reuse an existing acceleration instance. Valid values: `yes` (reuse the instance named by `instance_id`) and `no` (create an instance with `max_bandwidth`). Required when creating a line; after import the first configured value is adopted into state without replacing the line. Once set, removing it from the configuration is rejected at plan time; set it to `yes` or `no` to change the line. This parameter is not returned by the API and must be manually configured after import.
* `max_bandwidth` - (Optional, String) The acceleration bandwidth in Mbps. Required when `reuse` is `no`. After import the first configured value is adopted into state without replacing the line. This parameter is not returned by the API and must be manually configured after import.
* `instance_id` - (Optional, Computed, ForceNew, String) The ID of the GA instance bound to the stream. Required when `reuse` is `yes`; the instance must have been created by this API with `reuse` set to `no` and must not currently be bound to another line. When `reuse` is `no` the instance is created by the service and its ID is computed.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals `domain_name:app_name:stream_name:acceleration_type`.
* `binding_status` - (String) Whether the acceleration instance is bound to the stream. Valid values: `yes` and `no`.
* `status` - (String) The status of the acceleration instance. Valid values: `active` and `inactive`.
* `ip` - (String) The acceleration IP address of the instance.
* `uid` - (String) The UID of the Alibaba Cloud account that owns the instance.

## Timeouts

The `timeouts` block allows you to specify [operation timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for Create and Delete. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 15 mins) Used for the Create call and for waiting until the acceleration instance reports `active`.
* `delete` - (Defaults to 5 mins) Used for the Delete call and for waiting until the binding disappears.

## Import

Live Private Line can be imported using the composite identity `domain_name:app_name:stream_name:acceleration_type`, e.g.

```shell
$ terraform import alicloud_live_private_line.example example.com:example_app:example_stream:play
```

The API does not return `reuse` or `max_bandwidth`, so Read cannot recover them. Set them in the configuration to the values used when the line was created: after import, the first configured values are written into state without replacing the line, while changing them afterwards replaces it. `max_bandwidth` is required only when `reuse` is `no`. Neither value is part of the composite resource ID.
