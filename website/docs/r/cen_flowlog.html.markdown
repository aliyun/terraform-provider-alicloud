---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_flowlog"
description: |-
  Provides a Alicloud CEN Flow Log resource.
---

# alicloud_cen_flowlog

Provides a CEN Flow Log resource.

For information about CEN Flow Log and how to use it, see [What is Flow Log](https://www.alibabacloud.com/help/en/cen/developer-reference/api-cbn-2017-09-12-createflowlog).

-> **NOTE:** Available since v1.73.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cen_flowlog&exampleId=efefd3ba-1366-1815-787a-eea6b0b57f21758b6048&activeTab=example&spm=docs.r.cen_flowlog.0.efefd3ba13&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
# Create a flow log for a CEN Enterprise Edition transit router and store its logs in an SLS project and Logstore.
resource "alicloud_cen_instance" "default" {
  cen_instance_name = "my-cen"
}
resource "alicloud_cen_transit_router" "default" {
  cen_id = alicloud_cen_instance.default.id
}
resource "alicloud_log_project" "default" {
  project_name = "sls-for-flowlog"
  description  = "create by terraform"
}
resource "alicloud_log_store" "default" {
  project_name          = alicloud_log_project.default.project_name
  logstore_name         = "sls-for-flowlog"
  retention_period      = 3650
  shard_count           = 3
  auto_split            = true
  max_split_shard_count = 60
  append_meta           = true
}

resource "alicloud_cen_flowlog" "default" {
  flow_log_name     = "my-flowlog"
  cen_id            = alicloud_cen_instance.default.id
  transit_router_id = alicloud_cen_transit_router.default.transit_router_id
  project_name      = alicloud_log_project.default.project_name
  log_store_name    = alicloud_log_store.default.logstore_name
  interval          = 600
  log_format_string = "$${srcaddr}$${dstaddr}$${bytes}"
}
```

The example sets `log_format_string` to record only the `srcaddr`, `dstaddr` and `bytes` fields. If you set this argument, the value must start with `${srcaddr}${dstaddr}${bytes}`, and you can append more fields after this prefix. If you omit the argument, the flow log records all default fields, but the provider reads the server-side value back into state; because the argument is ForceNew, the resulting difference on a later plan would replace the flow log. Set the argument explicitly, as the example does, to avoid that. Each placeholder in this value must be written as `$${...}`.

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cen_flowlog&spm=docs.r.cen_flowlog.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `cen_id` - (Required, ForceNew, String) cen id
* `description` - (Optional, String) The description of the flowlog.
* `flow_log_name` - (Optional, String) The name of the flowlog.
* `interval` - (Optional, Int, Available since v1.235.0) The duration of the capture window for the flow log to capture traffic. Unit: seconds. Valid values: `60` or `600`. The default value is `600`.
* `log_format_string` - (Optional, ForceNew, String, Available since v1.235.0) Log Format
* `log_store_name` - (Required, ForceNew, String) The LogStore that stores the flowlog.
* `project_name` - (Required, ForceNew, String) The Project that stores the flowlog.
* `status` - (Optional, Computed, String) The status of the flow log. Valid values:
  - `Active`: started.
  - `Inactive`: not started.
* `tags` - (Optional, Map, Available since v1.235.0) The tag of the resource
* `transit_router_attachment_id` - (Optional, ForceNew, String, Available since v1.235.0) Cross-region Connection ID or VBR connection ID.

  -> **NOTE:**  This parameter is required.

* `transit_router_id` - (Optional, ForceNew, String, Available since v1.235.0) Transit Router ID

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) CreateTime
* `region_id` - (String) region id

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Flow Log.
* `delete` - (Defaults to 5 mins) Used when delete the Flow Log.
* `update` - (Defaults to 5 mins) Used when update the Flow Log.

## Import

CEN Flow Log can be imported using the id, e.g.

```shell
$ terraform import alicloud_cen_flowlog.example <id>
```
