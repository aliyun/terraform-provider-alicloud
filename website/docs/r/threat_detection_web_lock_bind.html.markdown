---
subcategory: "Security Center"
layout: "alicloud"
page_title: "Alicloud: alicloud_threat_detection_web_lock_bind"
description: |-
  Provides a Alicloud Threat Detection Web Lock Bind resource.
---

# alicloud_threat_detection_web_lock_bind

Provides a Threat Detection Web Lock Bind resource. It binds a server to web tamper protection and manages the protected directory, the protection mode and the server-level protection status.

-> **NOTE:** The resource removes only the protection configuration of the configured `dir`. Other protection configurations on the same server, including those managed by `alicloud_threat_detection_web_lock_config`, are preserved. The server-level binding is removed only when no protection configuration remains on the server.

-> **NOTE:** The protection `status` is a server-level switch shared by every Web Lock configuration on the server. Do not manage the same server's `status` from multiple resources; the last apply wins and changing `status` affects all protected directories on the server. When the service requires protection to be off to remove one directory while other configurations remain on the server, the provider turns protection off temporarily and restores the original status afterwards.

-> **NOTE:** The service allows one protection configuration per directory on a server. Replacing a resource while keeping the same `uuid` and `dir` (for example while changing `mode`) works with the default destroy-before-create order; with `create_before_destroy` the new configuration may be rejected because the existing directory configuration still exists.

-> **NOTE:** Do not manage the same server with both this resource and `alicloud_threat_detection_web_lock_config`. That legacy resource removes the whole server binding on destroy, which also removes the configurations managed by this resource.

For information about Threat Detection Web Lock Bind and how to use it, see [What is Web Lock Bind](https://www.alibabacloud.com/help/en/security-center/developer-reference/api-sas-2018-12-03-modifyweblockstart).

-> **NOTE:** Available since v2.9.0.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_threat_detection_assets" "default" {
  machine_types = "ecs"
}

resource "alicloud_threat_detection_web_lock_bind" "default" {
  uuid                = data.alicloud_threat_detection_assets.default.ids.0
  dir                 = "/opt/terraform-web-lock-bind-example"
  mode                = "whitelist"
  defence_mode        = "audit"
  local_backup_dir    = "/usr/local/aegis/bak"
  inclusive_file_type = "php;jsp;asp;aspx;js;cgi;html;htm;xml;shtml;shtm;jpg"
  status              = "on"
}
```

## Argument Reference

The following arguments are supported:

* `uuid` - (Required, ForceNew, String) The UUID of the server to bind the web tamper protection to. You can call the `DescribeWebLockBindList` operation to query the servers that already have protection configured.
* `dir` - (Required, ForceNew, String) The protected directory. Separate multiple directories with commas. The service stores the path with a trailing slash, so `/data` and `/data/` are treated as the same directory and do not trigger a replacement.
* `mode` - (Required, ForceNew, String) The protection mode. Valid values: `whitelist`, `blacklist`.
* `defence_mode` - (Required, ForceNew, String) The defence mode. Valid values: `block`, `audit`.
* `local_backup_dir` - (Required, ForceNew, String) The local backup directory used to back up the protected directory.
* `exclusive_dir` - (Optional, ForceNew, String) The excluded directories that do not require protection, separated by commas. Required when `mode` is `blacklist`. Do not use a JSON array string.
* `exclusive_file` - (Optional, ForceNew, String) The excluded files that do not require protection, separated by commas. Required when `mode` is `blacklist`. Do not use a JSON array string.
* `exclusive_file_type` - (Optional, ForceNew, String) The excluded file types. Required when `mode` is `blacklist`. Separate multiple types with semicolons. Valid values: `php`, `jsp`, `asp`, `aspx`, `js`, `cgi`, `html`, `htm`, `xml`, `shtml`, `shtm`, `jpg`, `gif`, `png`.
* `inclusive_file_type` - (Optional, ForceNew, String) The protected file types. Required when `mode` is `whitelist`. Separate multiple types with semicolons. Valid values: `php`, `jsp`, `asp`, `aspx`, `js`, `cgi`, `html`, `htm`, `xml`, `shtml`, `shtm`, `jpg`, `gif`, `png`.
* `status` - (Optional, Computed, String) The server-level protection status. Valid values: `on`, `off`. The status is shared by all protection configurations on the server. When omitted, the status reported by the service is kept.
* `lang` - (Optional, String) The language of the request and response used when changing the protection status. Valid values: `zh`, `en`. This is a write-only request parameter and is not returned by the API, so it is not restored after import.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The `uuid` of the server the protection is bound to.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Optional, String) Used when creating the Web Lock Bind resource. Defaults to `5m`.
* `update` - (Optional, String) Used when updating the Web Lock Bind resource. Defaults to `5m`.
* `delete` - (Optional, String) Used when deleting the Web Lock Bind resource. Defaults to `10m`.

## Import

Threat Detection Web Lock Bind can be imported using the `uuid` of the server when the server has a single protection configuration. When the server has multiple protection configurations, append the protected directory with `:` to select one, e.g.

```shell
$terraform import alicloud_threat_detection_web_lock_bind.example <uuid>
$terraform import alicloud_threat_detection_web_lock_bind.example <uuid>:<dir>
```
