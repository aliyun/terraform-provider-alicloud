---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_plugin_attachments"
description: |-
  Provides a list of Alicloud APIG Plugin Attachments.
---

# alicloud_apig_plugin_attachments

This data source provides the APIG Plugin Attachments available to the user.

For information about APIG Plugin Attachment and how to use it, see [What is PluginAttachment](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreatePluginAttachment).

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "10.0.0.0/8"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-hangzhou-i"
  cidr_block   = "10.0.0.0/24"
  vswitch_name = var.name
}

data "alicloud_apig_plugin_classes" "default" {
  name_regex = "DeGraphQL"
}

resource "alicloud_apig_gateway" "default" {
  network_access_config {
    type = "Internet"
  }
  vswitch {
    vswitch_id = alicloud_vswitch.default.id
  }
  zone_config {
    select_option = "Auto"
  }
  vpc {
    vpc_id = alicloud_vpc.default.id
  }
  gateway_type = "API"
  payment_type = "PayAsYouGo"
  gateway_name = var.name
  spec         = "apigw.small.x1"
  log_config {
    sls {
      enable = true
    }
  }
}

resource "alicloud_apig_plugin" "default" {
  gateway_id      = alicloud_apig_gateway.default.id
  plugin_class_id = data.alicloud_apig_plugin_classes.default.classes.0.id
}

resource "alicloud_apig_http_api" "default" {
  http_api_name = var.name
  protocols     = ["HTTP"]
  type          = "Rest"
  base_path     = "/v1"
}

resource "alicloud_apig_plugin_attachment" "default" {
  plugin_id            = alicloud_apig_plugin.default.id
  gateway_id           = alicloud_apig_gateway.default.id
  attach_resource_ids  = [alicloud_apig_http_api.default.id]
  attach_resource_type = "HttpApi"
  environment_id       = alicloud_apig_gateway.default.environments.0.environment_id
  enable               = true
}

data "alicloud_apig_plugin_attachments" "default" {
  ids = [alicloud_apig_plugin_attachment.default.id]
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of plugin attachment IDs. When omitted, all attachments that match the other filters are returned; when set, the result is the intersection of the configured IDs and the other filters.
* `plugin_id` - (Optional, String) The ID of the plugin.
* `gateway_id` - (Optional, String) The ID of the gateway instance, used as a server-side filter. It narrows the result set and is not exported per item.

  -> **NOTE:** The gateway ID is only used as the `gateway_id` filter; it is not exported for each attachment. Use the `gateway_id` filter to narrow the results to one gateway.
* `environment_id` - (Optional, String) The ID of the APIG environment.
* `attach_resource_type` - (Optional, String) The type of the attachment targets. Multiple types can be passed as a comma-separated string, for example `HttpApi,Operation`. Valid values: `HttpApi`, `Operation`, `GatewayRoute`, `Gateway`, `GatewayDomain`. A single `Operation` or `GatewayRoute` value also requests `withParentResource=true` so `attach_resource_parent_ids` is populated.
* `attach_resource_id` - (Optional, String) The ID of an attachment target.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `id` - (Computed, String) The ID of the data source, derived from the filters so that it stays stable across refreshes.
* `attachments` - (Computed, List) A list of plugin attachments that match the configured filters. Each item contains the attachment identity, its targets and the plugin information. `attach_resource_parent_ids` is populated for a single `Operation` or `GatewayRoute` `attach_resource_type` filter. See [`attachments`](#attachments) below.

---

### `attachments`

The `attachments` supports the following attributes:

* `plugin_attachment_id` - (Computed, String) The ID of the plugin attachment.
* `plugin_id` - (Computed, String) The ID of the attached plugin.
* `plugin_config` - (Computed, String) The base64-encoded plugin configuration.
* `attach_resource_type` - (Computed, String) The type of the attachment targets.
* `environment_id` - (Computed, String) The ID of the APIG environment the attachment belongs to.
* `attach_resource_ids` - (Computed, List) The IDs of the resources the plugin is attached to.
* `attach_resource_id` - (Computed, String) The ID of the first attachment target.
* `attach_resource_names` - (Computed, List) The names of the attachment targets.
* `attach_resource_parent_ids` - (Computed, List) The parent resource IDs of the attachment targets. Populated when `attach_resource_type` is a single `Operation` or `GatewayRoute` value (the provider requests `withParentResource=true`); for other or multiple types it may be empty.
* `enable` - (Computed, Bool) Whether the plugin attachment is enabled.
* `plugin_class_name` - (Computed, String) The plugin class name.
* `plugin_class_type` - (Computed, String) The plugin class type.
* `execute_stage` - (Computed, String) The execution stage of the plugin.
* `execute_priority` - (Computed, String) The execution priority of the plugin.
