---
subcategory: "Cloud Native API Gateway (APIG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_apig_plugin_attachment"
description: |-
  Provides an Alicloud APIG Plugin Attachment resource.
---

# alicloud_apig_plugin_attachment

Provides an APIG Plugin Attachment resource that attaches a plugin to the resources of a gateway within one environment.

For information about APIG Plugin Attachment and how to use it, see [What is PluginAttachment](https://next.api.alibabacloud.com/document/APIG/2024-03-27/CreatePluginAttachment).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** `CreatePluginAttachment` carries no idempotency token: `429 Throttling` and `409 Conflict.AppClusterIsAlreadyInChanging` are retried within the operation timeout, while a contract transient `500 InternalError` or a transport/timeout error is deliberately not retried to avoid duplicate creation and the write result stays unknown. After such an error the create path reads `ListPluginAttachments` back with the configured plugin, gateway, environment and attachment targets: a uniquely matching attachment is adopted into the state; otherwise the error names the filters to inspect and import or remove the attachment before applying again. The read-back is bound to the create lifecycle budget and waits for an abandoned create request to settle before it is taken.

-> **NOTE:** Create and update wait until the read-back reports the planned `enable`, `plugin_config` and `attach_resource_ids` before the state is written; asynchronous reconfiguration that still exposes the previous values keeps the waiter polling until the operation timeout.

-> **NOTE:** `GetPluginAttachment` does not report the environment of `Gateway` and `GatewayDomain` attachments, so after importing an attachment of those types the state carries no `environment_id`. The first plan after import therefore shows `environment_id` changing from null to the configured value and forcing a replacement of the attachment.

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
  plugin_config = base64encode(<<-EOT
timeout: 5000
endpoint: /graphql
domain: api.github.com
gql: |
  query {
    repository(owner: "alibaba", name: "higress") {
      name
    }
  }
EOT
  )
  enable = true
}
```

## Argument Reference

The following arguments are supported:

* `plugin_id` - (Required, ForceNew, String) The ID of the plugin to attach. The plugin must belong to the same gateway as `gateway_id`.
* `gateway_id` - (Required, ForceNew, String) The ID of the gateway instance the plugin is attached to.
* `attach_resource_type` - (Required, ForceNew, String) The type of the attachment targets in `attach_resource_ids`. Valid values: `HttpApi`, `Operation`, `GatewayRoute`, `Gateway`, `GatewayDomain`. The value is validated at plan time against the `CreatePluginAttachment` value set.
* `environment_id` - (Required, ForceNew, String) The ID of the APIG environment the attachment belongs to. `GetPluginAttachment` does not report the environment for `Gateway` and `GatewayDomain` attachments, so the imported state of those attachment types carries no `environment_id` and the attribute has to stay declared in the configuration.
* `attach_resource_ids` - (Required, List) The IDs of the resources the plugin is attached to. The list must contain at least one ID and can be changed in place.
* `plugin_config` - (Optional, Computed, String) The base64-encoded plugin configuration. Mutually exclusive with `plugin_config_plaintext`. Omit both to use the plugin class default or keep the stored configuration; the value reported by the API is stored in the state, so removing the attribute from the configuration keeps the stored configuration unchanged. Set it to an explicit empty string to clear the remote configuration; the empty value is preserved in the state so the write/read round trip stays stable. Refer to the [Example Usage](#example-usage) for a configuration sample.
* `plugin_config_plaintext` - (Optional, String, Available since v2.9.0) The plugin configuration in plain text, mutually exclusive with `plugin_config`. The provider base64-encodes the value into the `pluginConfig` field of the API request, and the encoded value reported by the API is stored in `plugin_config`, so the plan shows the configuration changes in plain text while `plugin_config` keeps holding the masked value. Use this attribute instead of `plugin_config` only when the configuration carries no secret: the plain text is stored in the Terraform state and shown in the plan. Removing the attribute from the configuration keeps the stored configuration; set it to an explicit empty string to clear the remote configuration. The provider never populates this attribute from the API read-back, so declare it again after an import to keep managing the configuration through this attribute. Do not pin `plugin_config` with `lifecycle.ignore_changes` while configuring `plugin_config_plaintext`: when the pinned value differs from the encoded plain text, the plan fails with an explicit error before anything is written.
* `enable` - (Optional, Computed, Bool) Whether the plugin attachment is enabled. Defaults to `false` on the server when omitted, so an attachment created without this attribute is disabled and the plugin rules do not take effect on the attached resources. Set it to `true` to enable the attachment. Valid values: `true`, `false`. Removing the attribute from the configuration keeps the stored value unchanged.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the plugin attachment, reported by the API.
* `attach_resource_id` - (Computed, String) The ID of the first attachment target, reported by the API.
* `attach_resource_names` - (Computed, List) The names of the attachment targets, reported by the API.
* `attach_resource_parent_ids` - (Computed, List) The parent resource IDs of the attachment targets, for example the HTTP API ID of an attached operation, reported by the API.
* `plugin_class_info` - (Computed, List) The plugin class information of the attached plugin. See [`plugin_class_info`](#plugin_class_info) below.

---

### `plugin_class_info`

The `plugin_class_info` supports the following attributes:

* `name` - (Computed, String) The plugin class name.
* `type` - (Computed, String) The plugin class type.
* `execute_stage` - (Computed, String) The execution stage of the plugin.
* `execute_priority` - (Computed, String) The execution priority of the plugin.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when creating the Plugin Attachment.
* `read` - (Defaults to 5 mins) Used when reading the Plugin Attachment.
* `update` - (Defaults to 5 mins) Used when updating the Plugin Attachment.
* `delete` - (Defaults to 5 mins) Used when deleting the Plugin Attachment.

## Import

APIG Plugin Attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_apig_plugin_attachment.example <id>
```

Importing a `Gateway` or `GatewayDomain` attachment leaves `environment_id` empty in the state because `GetPluginAttachment` does not report it, so the first plan after import proposes replacing the attachment.
