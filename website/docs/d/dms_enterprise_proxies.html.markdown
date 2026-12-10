---
subcategory: "DMS Enterprise"
layout: "alicloud"
page_title: "Alicloud: alicloud_dms_enterprise_proxies"
sidebar_current: "docs-alicloud-datasource-dms-enterprise-proxies"
description: |-
  Provides a list of Dms Enterprise Proxies to the user.
---

# alicloud_dms_enterprise_proxies

This data source provides the Dms Enterprise Proxies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.188.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_dms_enterprise_proxies" "ids" {}
output "dms_enterprise_proxy_id_1" {
  value = data.alicloud_dms_enterprise_proxies.ids.proxies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Proxy IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `tid` - (Optional, String) The ID of the tenant.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `proxies` - A list of Dms Enterprise Proxies.

---

### `proxies`

The proxies supports the following attributes:

* `creator_id` - (String) The ID of the user who enabled the secure access proxy feature.
* `creator_name` - (String) The nickname of the user who enabled the secure access proxy feature.
* `https_port` - (Int) The port that was used by HTTPS clients to connect to the database instance.
* `id` - (String) The ID of the Proxy.
* `instance_id` - (String) The ID of the database instance.
* `private_enable` - (Bool) Indicates whether the internal endpoint is enabled. Default value: `true`.
* `private_host` - (String) The internal endpoint.
* `protocol_port` - (Int) Database protocol connection port number.
* `protocol_type` - (String) Database protocol type, for example, MYSQL.
* `proxy_id` - (String) The ID of the secure access proxy.
* `public_enable` - (Bool) Indicates whether the public endpoint is enabled.
* `public_host` - (String) The public endpoint. A public endpoint is returned no matter whether the public endpoint is enabled or disabled.

  -> **NOTE:** When the public network address is in the **true** state, the returned public network address is a valid address with DNS resolution capability. When the public address is in the **false** state, the returned Public address is an invalid address without DNS resolution.
