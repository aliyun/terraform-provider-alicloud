---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_vpn_servers"
sidebar_current: "docs-alicloud-datasource-ssl-vpn-servers"
description: |-
    Provides a list of SSL-VPN servers which owned by an Alicloud account.
---

# alicloud_ssl_vpn_servers

The SSL-VPN servers data source lists lots of SSL-VPN servers resource information owned by an Alicloud account.

-> **NOTE:** Available since v1.39.0+.

## Example Usage

```terraform
data "alicloud_ssl_vpn_servers" "foo" {
  ids            = ["fake-server-id"]
  vpn_gateway_id = "fake-vpn-id"
  output_file    = "/tmp/sslserver"
  name_regex     = "^foo"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) IDs of the SSL-VPN servers.
* `vpn_gateway_id` - (Optional, String) Use the VPN gateway ID as the search key.
* `name_regex` - (Optional, String) A regex string of SSL-VPN server name.
* `output_file` - (Optional, String) Save the result to the file.

## Attributes Reference

The following attributes are exported:

* `ids` - (List) A list of SSL-VPN server IDs.
* `names` - (List) A list of SSL-VPN server names.
* `servers` - A list of SSL-VPN servers.

---

### `servers`

The servers supports the following attributes:

* `vpn_gateway_id` - (String) The ID of the VPN gateway instance.
* `id` - (String) The ID of the SSL-VPN server.
* `name` - (String) The name of the SSL-VPN server.
* `create_time` - (String) The time of creation.
* `compress` - (Bool) Whether to compress.
* `cipher` - (String) The encryption algorithm used.
* `proto` - (String) The protocol used by the SSL-VPN server.
* `port` - (Int) The port used by the SSL-VPN server.
* `client_ip_pool` - (String) The IP address pool of the client.
* `local_subnet` - (String) The local subnet of the VPN connection.
* `internet_ip` - (String) The public IP.
* `connections` - (Int) The number of current connections.
* `max_connections` - (Int) The maximum number of connections.
