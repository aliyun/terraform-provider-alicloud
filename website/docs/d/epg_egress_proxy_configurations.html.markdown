---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_configurations"
description: |-
  Provides a list of Alicloud Egress Proxy Configurations.
---

# alicloud_epg_egress_proxy_configurations

This data source provides the Egress Proxy Configurations of the current Alibaba Cloud account.

For information about Egress Proxy Gateway (EPG) and how to use it, see [What is Egress Proxy Gateway](https://www.alibabacloud.com/help/en/epg/what-is-epg).

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example-data-source"
}

resource "alicloud_epg_egress_proxy_configuration" "default" {
  egress_proxy_configuration_name = var.name
  default_rule_phase_actions = {
    pre_dns     = "Allow"
    pre_request = "Deny"
    # Deny requires a service version that supports PostResponse=Deny.
    post_response = "Allow"
  }
}

data "alicloud_epg_egress_proxy_configurations" "default" {
  ids = [alicloud_epg_egress_proxy_configuration.default.id]
}

output "configuration_ids" {
  value = data.alicloud_epg_egress_proxy_configurations.default.ids
}

output "configurations" {
  value = data.alicloud_epg_egress_proxy_configurations.default.configurations
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List of String) A list of configuration IDs used to filter the results. Omitting `ids` or setting it to `[]` disables the ID filter; other filters still apply. The value must be known when the data source is read. The returned IDs are sorted in ascending order.
* `name` - (Optional, String) The configuration name, matched exactly.
* `name_regex` - (Optional, String) A regular expression matched against the configuration names. The filter is applied on the provider side after all pages are read.
* `status` - (Optional, String) The configuration status to filter. Valid values: `Provisioning`, `Available` and `Configuring`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the returned configuration IDs so that it stays stable while the result set is unchanged.
* `ids` - (List of String) A list of configuration IDs, sorted in ascending order.
* `configurations` - (List) A list of configurations that match the configured filters, sorted in ascending order of configuration ID. See [`configurations`](#configurations) below.

---

### `configurations`

* `id` - (String) The ID of the configuration.
* `egress_proxy_configuration_id` - (String) The ID of the configuration.
* `egress_proxy_configuration_name` - (String) The name of the configuration.
* `description` - (String) The description of the configuration.
* `status` - (String) The status of the configuration. Valid values: `Provisioning`, `Available` and `Configuring`.
* `create_time` - (String) The time the configuration was created, in UTC.
* `resource_group_id` - (String) The ID of the resource group.
* `tags` - (Map of String) The tags of the configuration.
