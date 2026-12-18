---
subcategory: "Cloud Monitor Service"
layout: "alicloud"
page_title: "Alicloud: alicloud_cms_alert_webhook"
description: |-
  Provides a Alicloud Cms Alert Webhook resource.
---

# alicloud_cms_alert_webhook

Provides a Cms 2.0 alert webhook resource. An alert webhook is an HTTP receiver that notification channels use to deliver alert events. Use its `id` in a notification policy's `notify_strategy.routes.channels.receivers` list when `channel_type` is `WEBHOOK`.

For information about Cms Alert Webhook and how to use it, see [CreateAlertWebhook](https://next.api.alibabacloud.com/document/Cms/2024-03-30/CreateAlertWebhook).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** A webhook belongs to the workspace named by `workspace` when that argument is set. Keep the webhook, its notification policy and the subscription in the same workspace and provider region. Changing an explicitly configured `workspace` replaces the webhook; omitting the argument does not force replacement when the service backfills a value.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example-cms-webhook"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_alert_webhook" "default" {
  name         = var.name
  url          = "https://example.invalid/cms-events"
  workspace    = alicloud_cms_workspace.default.workspace_name
  method       = "POST"
  content_type = "JSON"
  headers = {
    X-Event-Source = "terraform"
  }
  lang = "zh_CN"
}

output "webhook_id" {
  value = alicloud_cms_alert_webhook.default.id
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String) The display name of the webhook receiver.
* `url` - (Required, String) The HTTP or HTTPS callback URL to which Cms sends alert events.
* `workspace` - (Optional, Computed, String, ForceNew) The name of the Cms 2.0 workspace that owns the webhook. Omit it for a webhook outside a named workspace. Changing an explicitly configured value destroys and recreates the webhook; omitting the argument does not force replacement.
* `method` - (Optional, String) The HTTP method used for the callback request. Valid values: `GET`, `POST`. Defaults to `POST`.
* `content_type` - (Optional, String) The payload format of the callback request. Valid values: `JSON`, `FORM`. Defaults to `JSON`.
* `headers` - (Optional, Computed, Map) The HTTP headers sent with the callback request. Every value must be a string. Omitting this argument during an update preserves the remote headers; set an explicit empty map to clear previously configured headers.
* `lang` - (Optional, Computed, String) The language of the callback content. Valid values: `zh_CN`, `en_US`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The unique `webhookId` assigned by Cms. Use this value as a `WEBHOOK` receiver in notification policy channels.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the webhook.
* `read` - (Defaults to 5 mins) Used when refreshing or importing the webhook.
* `update` - (Defaults to 5 mins) Used when updating the webhook.
* `delete` - (Defaults to 5 mins) Used when deleting the webhook.

## Import

Cms Alert Webhook can be imported using its `webhookId`.

```shell
$ terraform import alicloud_cms_alert_webhook.example <webhookId>
```
