---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_explicit_proxy_config"
description: |-
  Provides a Alicloud Cloud Firewall Explicit Proxy Config resource.
---

# alicloud_cloud_firewall_explicit_proxy_config

Provides a Cloud Firewall Explicit Proxy Config resource.

For information about Cloud Firewall Explicit Proxy Config and how to use it, see [What is Explicit Proxy Config](https://next.api.alibabacloud.com/document/Cloudfw/2017-12-07/CreateExplicitProxyConfig).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** The optional attributes keep their previous value when they are removed from the configuration, because the API always reports them on read; set `description` to an empty string to clear it. Updating `header_rewrite_rules` replaces the whole rule list, and the provider reads the config back to verify it was applied. Removing the whole block is rejected before any update request is sent, and no other attributes are changed by that rejected apply. Keep at least one rule in the configuration, or delete and recreate the config.

-> **NOTE:** Create uses a stable `ClientToken` for bounded idempotent retries. If the initial result is uncertain but the retry returns the config ID, the provider keeps that ID in state and returns the original error so Terraform marks the resource as tainted; the next apply can replace or destroy it. If the retry also cannot return an ID, the provider makes a bounded exact-name query and returns all matching ConfigIds as candidates for manual verification and cleanup. Because duplicate names are allowed and the query cannot prove which candidate this Create committed, the provider does not adopt or automatically delete any candidate. The provider never adopts an existing config by name.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_cloud_firewall_explicit_proxy_config" "default" {
  config_name            = var.name
  default_action         = "DENY"
  app_id_enabled         = true
  description            = var.name
  header_rewrite_enabled = true

  header_rewrite_rules {
    type         = "ADD"
    header_name  = "X-Terraform-Example"
    header_value = "added-by-terraform"
  }
}
```

## Argument Reference

The following arguments are supported:

* `config_name` - (Required, String) The name of the explicit proxy config. The name can be up to 128 characters in length.
* `default_action` - (Optional, Computed, String) The default action applied to the traffic that does not match any access control rule of the explicit proxy. Valid values: `ALLOW`, `MONITOR`, `DENY`. When omitted, the value reported by the API is used.
* `app_id_enabled` - (Optional, Computed, Bool) Specifies whether to enable application identification for the traffic forwarded by the explicit proxy.
* `description` - (Optional, Computed, String) The description of the explicit proxy config. The description can be up to 256 characters in length.
* `header_rewrite_enabled` - (Optional, Computed, Bool) Specifies whether to enable HTTP header rewriting for the traffic forwarded by the explicit proxy.
* `header_rewrite_rules` - (List) A list of HTTP header rewrite rules. The complete list is sent on every update, and the provider reads the config back to verify it was applied. Removing the whole block is rejected before any update request is sent. See [`header_rewrite_rules`](#header_rewrite_rules) below.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

---

### `header_rewrite_rules`

* `type` - (Required, String) The rewrite type of the header. Valid values: `ADD`, `DELETE`.
* `header_name` - (Required, String) The name of the HTTP header to rewrite.
* `header_value` - (Optional, String) The value of the HTTP header. It is required and must not be empty when `type` is `ADD`; the API rejects an `ADD` rule without a value. A `DELETE` rule must not set a non-empty value.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The ID of the explicit proxy config. Its value is same as `ConfigId`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Optional, String) Used when creating the Explicit Proxy Config. Defaults to `5m`.
* `update` - (Optional, String) Used when updating the Explicit Proxy Config. Defaults to `5m`.
* `delete` - (Optional, String) Used when deleting the Explicit Proxy Config. Defaults to `5m`.

## Import

The API does not distinguish an omitted `header_value` from an explicitly empty value for a `DELETE` rule. Import normalizes either form to an omitted value; applying a configuration that explicitly sets `header_value = ""` after import performs one update to restore that representation, after which refreshes remain stable.

Cloud Firewall Explicit Proxy Config can be imported using the id, e.g.

```shell
$ terraform import alicloud_cloud_firewall_explicit_proxy_config.example <id>
```
