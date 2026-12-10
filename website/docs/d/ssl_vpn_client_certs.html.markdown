---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_vpn_client_certs"
sidebar_current: "docs-alicloud-datasource-ssl-vpn-client-certs"
description: |-
    Provides a list of SSL-VPN client certificates which owned by an Alicloud account.
---

# alicloud_ssl_vpn_client_certs

The SSL-VPN client certificates data source lists lots of SSL-VPN client certificates resource information owned by an Alicloud account.

-> **NOTE:** Available since v1.39.0+.

## Example Usage

```terraform
data "alicloud_ssl_vpn_client_certs" "foo" {
  ids               = ["fake-cert-id"]
  ssl_vpn_server_id = "fake-server-id"
  output_file       = "/tmp/clientcert"
  name_regex        = "^foo"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) IDs of the SSL-VPN client certificates.
* `ssl_vpn_server_id` - (Optional, String) Use the SSL-VPN server ID as the search key.
* `name_regex` - (Optional, String) A regex string of SSL-VPN client certificate name.
* `output_file` - (Optional, String) Save the result to the file.

## Attributes Reference

The following attributes are exported:

* `ids` - (List) A list of SSL-VPN client cert IDs.
* `names` - (List) A list of SSL-VPN client cert names.
* `certs` - A list of SSL-VPN client certificates.

---

### `certs`

The certs supports the following attributes:

* `id` - (String) ID of the SSL-VPN client certificate.
* `ssl_vpn_server_id` - (String) ID of the SSL-VPN Server.
* `name` - (String) The name of the SSL-VPN client certificate.
* `create_time` - (String) The time of creation.
* `end_time` - (Int) The expiration time of the client certificate.
* `status` - (String) The status of the client certificate. valid values: `expiring-soon`, `normal` and `expired`.
