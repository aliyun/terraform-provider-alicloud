---
subcategory: "Actiontrail"
layout: "alicloud"
page_title: "Alicloud: alicloud_actiontrail_trail"
description: |-
  Provides a Alicloud Actiontrail Trail resource.
---

# alicloud_actiontrail_trail

Provides a Actiontrail Trail resource.

Trail of ActionTrail. After creating a trail, you need to enable the trail through StartLogging.

For information about Actiontrail Trail and how to use it, see [What is Trail](https://www.alibabacloud.com/help/en/actiontrail/latest/api-actiontrail-2020-07-06-createtrail).

-> **NOTE:** Available since v1.95.0.

-> **NOTE:** At least one of `oss_bucket_name`, `sls_project_arn`, and `max_compute_project_arn` must be specified to define the delivery target of the trail. Omitting all three is rejected by the ActionTrail `CreateTrail`/`UpdateTrail` API at apply time, so set one of them to avoid an apply-time error.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_actiontrail_trail&exampleId=d2a88cfe-eebd-1ea8-4f3f-d2bf3fe500bd248a0ebd&activeTab=example&spm=docs.r.actiontrail_trail.0.d2a88cfeee&intl_lang=EN_US" target="_blank">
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

data "alicloud_regions" "default" {
  current = true
}

data "alicloud_account" "default" {
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_log_project" "default" {
  project_name = "${var.name}-${random_integer.default.result}"
  description  = "tf actiontrail example"
}

data "alicloud_ram_roles" "default" {
  name_regex = "AliyunServiceRoleForActionTrail"
}

resource "alicloud_actiontrail_trail" "default" {
  trail_name         = var.name
  sls_write_role_arn = data.alicloud_ram_roles.default.roles.0.arn
  sls_project_arn    = "acs:log:${data.alicloud_regions.default.regions.0.id}:${data.alicloud_account.default.id}:project/${alicloud_log_project.default.project_name}"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_actiontrail_trail&spm=docs.r.actiontrail_trail.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `data_event_trail_region` - (Optional, String, Available since v1.264.0) The regions where the trail tracks data events, as a comma-separated string of region IDs. Required when configuring `event_selectors`. Configure both arguments together.
* `event_rw` - (Optional, Computed, String) The read/write type of the events to be delivered. Default value: `All`. Valid values: `Read`, `Write`, `All`.
* `event_selectors` - (Optional, String, Available since v1.264.0) The data event selectors as a JSON string encoding an array of up to 20 objects. Use `jsonencode` and configure `data_event_trail_region` with it. Each object identifies a supported service with `ServiceName`. `ReadWriteType` selects the data event type. Valid values: `Read`, `Write`, `All`. The `EventName` and `ResourceArn` filters use `Equals` and `NotEquals` arrays, with at most 10 values in total per filter. See [PutDataEventSelector](https://www.alibabacloud.com/help/en/actiontrail/developer-reference/api-actiontrail-2020-07-06-putdataeventselector) for supported selector structure.
* `is_organization_trail` - (Optional, ForceNew, Bool) Specifies whether to create a multi-account trail. Default value: `false`. Valid values:
  - `true`: Creates a multi-account trail.
  - `false`: Creates a single-account trail.
* `max_compute_project_arn` - (Optional, String, Available since v1.256.0) The ARN of the MaxCompute project to which you want to deliver events.
* `max_compute_write_role_arn` - (Optional, Computed, String, Available since v1.256.0) The ARN of the role that is assumed by ActionTrail to deliver events to the MaxCompute project.
* `oss_bucket_name` - (Optional, String) The OSS bucket to which the trail delivers logs.
* `oss_key_prefix` - (Optional, String) The prefix of the file name in the OSS bucket to which the trail delivers logs.
* `oss_write_role_arn` - (Optional, String) The name of the RAM role that the user allows ActionTrail to access OSS service.
* `sls_project_arn` - (Optional, String) The ARN of the Simple Log Service project to which the trail delivers logs.
* `sls_write_role_arn` - (Optional, Computed, String) The ARN of the role that ActionTrail assumes to deliver operation events to the Simple Log Service project.
* `status` - (Optional, Computed, String) The status of the trail. Default value: `Enable`. Valid values: `Enable`, `Disable`.
* `trail_name` - (Optional, Computed, ForceNew, String, Available since v1.95.0) The trail name, unique within the account. It must be 6 to 36 characters long, start with a lowercase letter, and contain only lowercase letters, digits, hyphens (-), and underscores (_). Specify exactly one of `trail_name` and the deprecated `name` argument. Changing the name replaces the trail.
* `trail_region` - (Optional, Computed, String) The region of the trail.
* `name` - (Optional, ForceNew, Deprecated since v1.95.0, String) Field `name` has been deprecated from provider version 1.95.0. New field `trail_name` instead.
* `role_name` - (Deprecated since v1.118.0, String) Field `role_name` has been deprecated from provider version 1.118.0.
* `mns_topic_arn` - (Deprecated since v1.118.0, String) Field `mns_topic_arn` has been deprecated from provider version 1.118.0.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String, Available since v1.256.0) The time when the trail was created.
* `region_id` - (String, Available since v1.256.0) The home region of the trail.

## Timeouts

-> **NOTE:** Available since v1.256.0.

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Trail.
* `delete` - (Defaults to 5 mins) Used when delete the Trail.
* `update` - (Defaults to 5 mins) Used when update the Trail.

## Import

Actiontrail Trail can be imported using the id, e.g.

```shell
$ terraform import alicloud_actiontrail_trail.example <id>
```
