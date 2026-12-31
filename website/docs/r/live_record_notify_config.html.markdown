---
subcategory: "Live"
layout: "alicloud"
page_title: "Alicloud: alicloud_live_record_notify_config"
description: |-
  Provides a Alicloud Live Record Notify Config resource.
---

# alicloud_live_record_notify_config

Provides a Live Record Notify Config resource.

Manages the record event notify configuration of a live streaming domain. The configuration is a domain-level singleton: each domain has at most one record notify configuration, and it is created, read, updated and deleted by domain name.

For information about Live Record Notify Config and how to use it, see [What is Record Notify Config](https://next.api.alibabacloud.com/document/live/2016-11-01/AddLiveRecordNotifyConfig).

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** Destroying this resource removes only the record notify configuration. The live domain it belongs to is not deleted.

-> **NOTE:** The live domain referenced by `domain_name` must already exist in the account and be available for record notifications. Create it with `alicloud_live_domain` or reuse an existing domain.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "domain_name" {
  description = "An existing live streaming domain owned by the account. Leave it empty to skip creating the example configuration."
  type        = string
  default     = ""
}

resource "alicloud_live_record_notify_config" "default" {
  count = var.domain_name == "" ? 0 : 1

  domain_name        = var.domain_name
  notify_url         = "http://example.com/record/notify"
  need_status_notify = true
  on_demand_url      = "http://example.com/record/on-demand"
  notify_req_auth    = true
  notify_auth_key    = "1234567890abcdef"
}
```

Set `domain_name` to a live streaming domain that already belongs to the account to create the configuration; the empty domain default keeps the configuration valid when no such domain is available.

## Argument Reference

The following arguments are supported:

* `domain_name` - (Required, ForceNew, String) The live streaming domain name that owns the record notify configuration. Changing this forces a new resource to be created.
* `notify_url` - (Required, String) The callback URL for record event notifications. The URL must use the `http://` or `https://` scheme.
* `need_status_notify` - (Optional, Bool) Whether to send notifications when the recording status changes. Defaults to `false` when creating; removing the argument keeps the current value.
* `on_demand_url` - (Optional, String) The callback URL for on-demand recording notifications. It must use the `http://` or `https://` scheme, or be `*` to restore the default value. When omitted, the service default is used and returned as `*`; removing the argument keeps the current value.
* `notify_req_auth` - (Optional, Bool) Whether callback requests require authentication. Defaults to `false` when creating; removing the argument keeps the current value. Setting it to `false` clears the stored authentication key.
* `notify_auth_key` - (Optional, String, Sensitive) The authentication key used for callbacks. It is required when `notify_req_auth` is `true`, and its length must be `16` to `32` characters containing only letters and digits. When `notify_req_auth` stays `true` and this argument is omitted, the stored key is reused; set a new value to rotate it. When `notify_req_auth` is `false`, the service clears the stored key and this argument must not be set.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. It equals `domain_name`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Defaults to 10 mins) Used when creating the record notify configuration.
* `read` - (Defaults to 10 mins) Used when reading the record notify configuration.
* `update` - (Defaults to 10 mins) Used when updating the record notify configuration.
* `delete` - (Defaults to 10 mins) Used when deleting the record notify configuration.

## Import

Live Record Notify Config can be imported using the domain name, e.g.

```shell
$ terraform import alicloud_live_record_notify_config.example demo.alicloud.com
```

The import ID is the live streaming domain name that owns the configuration.
