---
subcategory: "Cloud Firewall"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_firewall_explicit_proxy_configs"
sidebar_current: "docs-alicloud-datasource-cloud-firewall-explicit-proxy-configs"
description: |-
  Provides a list of Cloud Firewall Explicit Proxy Configs to the user.
---

# alicloud_cloud_firewall_explicit_proxy_configs

This data source provides the Cloud Firewall Explicit Proxy Configs of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** The header rewrite settings (`header_rewrite_enabled` and `header_rewrite_rules`) are only returned by GetExplicitProxyConfig and are not part of the `configs` output of this data source.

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
  config_name    = var.name
  default_action = "DENY"
  description    = var.name
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "ids" {
  ids = [alicloud_cloud_firewall_explicit_proxy_config.default.id]
}

output "cloud_firewall_explicit_proxy_config_id_1" {
  value = data.alicloud_cloud_firewall_explicit_proxy_configs.ids.configs.0.config_id
}
```

Filter by name regex

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_cloud_firewall_explicit_proxy_configs" "nameRegex" {
  name_regex = "^terraform-example"
}

output "cloud_firewall_explicit_proxy_config_names" {
  value = data.alicloud_cloud_firewall_explicit_proxy_configs.nameRegex.names
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of explicit proxy config IDs used to filter the results. When omitted or empty, no ID filter is applied. It is also exported as the IDs of the matched configs.
* `name_regex` - (Optional, String) A regex string to filter results by config name.

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (Computed, String) An identifier derived from `name_regex` and the matched config IDs.
* `names` - (Computed, List) A list of config names that match the filters.
* `total_count` - (Computed, Int) The total number of explicit proxy configs reported by the API, before the provider-side `name_regex` and `ids` filters are applied.
* `configs` - (Computed, List) A list of explicit proxy configs. See [`configs`](#configs) below.

---

### `configs`

* `config_id` - (Computed, String) The ID of the explicit proxy config.
* `config_name` - (Computed, String) The name of the explicit proxy config.
* `default_action` - (Computed, String) The default action of the explicit proxy config.
* `app_id_enabled` - (Computed, Bool) Whether application identification is enabled.
* `description` - (Computed, String) The description of the explicit proxy config.
