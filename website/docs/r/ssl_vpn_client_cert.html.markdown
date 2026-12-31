---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_ssl_vpn_client_cert"
description: |-
  Provides a Alicloud SSL VPN Client Cert resource.
---

# alicloud_ssl_vpn_client_cert

Provides a SSL VPN client cert resource.

-> **NOTE:** Terraform will auto build SSL VPN client certs while it uses `alicloud_ssl_vpn_client_cert` to build a ssl vpn client certs resource.
It depends on VPN instance and SSL VPN Server.

-> **NOTE:** Available since v1.15.0.

-> **NOTE:** A `PayAsYouGo` or `PostPaid` VPN gateway can be created only on the international site (for example `ap-southeast-1`); a China-site account can create only a `Subscription` or `PrePaid` VPN gateway, which Terraform cannot destroy.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_ssl_vpn_client_cert&exampleId=9ad0e038-db05-250a-1550-3a4658cd2c6ea72d2d9a&activeTab=example&spm=docs.r.ssl_vpn_client_cert.0.9ad0e038db&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "ap-southeast-1"
}

variable "name" {
  default = "terraform-example"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/16"
}

resource "alicloud_vswitch" "default0" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 0)
  zone_id      = data.alicloud_zones.default.ids.0
  vswitch_name = var.name
}

resource "alicloud_vswitch" "default1" {
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 1)
  zone_id      = data.alicloud_zones.default.ids.1
  vswitch_name = var.name
}

resource "alicloud_vpn_gateway" "default" {
  vpn_gateway_name             = var.name
  vpc_id                       = alicloud_vpc.default.id
  bandwidth                    = "10"
  enable_ssl                   = true
  description                  = var.name
  payment_type                 = "PayAsYouGo"
  vswitch_id                   = alicloud_vswitch.default0.id
  disaster_recovery_vswitch_id = alicloud_vswitch.default1.id
}

resource "alicloud_ssl_vpn_server" "default" {
  name           = var.name
  vpn_gateway_id = alicloud_vpn_gateway.default.id
  client_ip_pool = "192.168.0.0/16"
  local_subnet   = cidrsubnet(alicloud_vpc.default.cidr_block, 8, 8)
  protocol       = "UDP"
  cipher         = "AES-128-CBC"
  port           = "1194"
  compress       = "false"
}

resource "alicloud_ssl_vpn_client_cert" "default" {
  ssl_vpn_server_id        = alicloud_ssl_vpn_server.default.id
  ssl_vpn_client_cert_name = var.name
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_ssl_vpn_client_cert&spm=docs.r.ssl_vpn_client_cert.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `name` - (Optional, Computed, String, Deprecated since v2.9.0) `name` has been deprecated since provider version 2.9.0. Use `ssl_vpn_client_cert_name` instead. It is mutually exclusive with `ssl_vpn_client_cert_name`; only one of them may be specified. It must be 1 to 100 characters in length and cannot start with `http://` or `https://`. If it is not configured, the name returned by the API is stored in state; removing it from the configuration keeps the current name and updating it renames the certificate.
* `ssl_vpn_client_cert_name` - (Optional, Computed, String, Available since v2.9.0) The name of the client certificate. It must be 1 to 100 characters in length and cannot start with `http://` or `https://`. It is mutually exclusive with `name`. If it is not configured, the name returned by the API is stored in state; removing it from the configuration keeps the current name and updating it renames the certificate.
* `ssl_vpn_server_id` - (Required, ForceNew, String) The ID of the SSL-VPN server.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the SSL-VPN client certificate.
* `status` - (Computed, String) The status of the client certificate.
* `ca_cert` - (Computed, Sensitive, String) The client ca cert.
* `client_cert` - (Computed, Sensitive, String) The client cert.
* `client_key` - (Computed, Sensitive, String) The client key.
* `client_config` - (Computed, Sensitive, String) The vpn client config.

## Import

SSL-VPN client certificates can be imported using the id, e.g.

```shell
$ terraform import alicloud_ssl_vpn_client_cert.example vsc-abc123456
```
