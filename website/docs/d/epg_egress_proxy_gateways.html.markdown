---
subcategory: "Egress Proxy Gateway (EPG)"
layout: "alicloud"
page_title: "Alicloud: alicloud_epg_egress_proxy_gateways"
description: |-
  Provides a list of Alicloud Egress Proxy Gateways.
---

# alicloud_epg_egress_proxy_gateways

This data source provides the Egress Proxy Gateways of the current Alibaba Cloud account.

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

data "alicloud_epg_egress_proxy_gateways" "default" {
  ids = ["example_id"]
}

output "gateway_ids" {
  value = data.alicloud_epg_egress_proxy_gateways.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, List of String) A list of gateway IDs used to filter the results. An explicit empty list returns no gateways. When configured, the exported `ids` keep the configured order of the matched ids, and configured ids that do not match any gateway in the filtered result produce a warning.
* `name` - (Optional, String) The gateway name, matched exactly. An explicit empty string matches no gateway.
* `name_regex` - (Optional, String) A regular expression matched against the gateway names. The filter is applied on the provider side after all pages are read.
* `vpc_id` - (Optional, String) The ID of the VPC that the returned gateways belong to. An explicit empty string matches no gateway.
* `status` - (Optional, String) The gateway status to filter. Valid values: `Provisioning`, `Active`, `Configuring` and `Inactive`.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the data source, derived from the returned gateway IDs so that it stays stable while the result set is unchanged.
* `ids` - (List of String) A list of gateway IDs. When `ids` is not configured it is sorted by gateway ID; when `ids` is configured it follows the configured order of the matched ids.
* `gateways` - (List) A list of gateways that match the configured filters. See [`gateways`](#gateways) below.

---

### `gateways`

* `id` - (String) The ID of the gateway.
* `egress_proxy_gateway_id` - (String) The ID of the gateway.
* `egress_proxy_gateway_name` - (String) The name of the gateway.
* `description` - (String) The description of the gateway.
* `vpc_id` - (String) The ID of the VPC the gateway belongs to.
* `egress_proxy_configuration_id` - (String) The ID of the egress proxy configuration the gateway uses.
* `default_egress_proxy_ip_pool_id` - (String) The ID of the default egress proxy IP pool.
* `status` - (String) The status of the gateway. Valid values: `Provisioning`, `Active`, `Configuring` and `Inactive`.
* `create_time` - (String) The time the gateway was created, in UTC.
* `resource_group_id` - (String) The ID of the resource group.
* `tags` - (Map of String) The tags of the gateway.
