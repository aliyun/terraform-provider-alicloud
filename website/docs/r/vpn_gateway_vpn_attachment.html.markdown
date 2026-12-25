---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpn_gateway_vpn_attachment"
description: |-
  Provides a Alicloud VPN Gateway Vpn Attachment resource.
---

# alicloud_vpn_gateway_vpn_attachment

Provides a VPN Gateway Vpn Attachment resource.

VpnAttachment has been upgraded to dual-tunnel mode. When you create a VpnAttachment in dual tunnel mode, you can configure the following request parameters in addition to the required parameters: vpn_attachment_name, network_type, effectImmediately, tags array, resource_group_id, tunnel_options_specification array, and enable_tunnels_bgp.

For information about VPN Gateway Vpn Attachment and how to use it, see [What is Vpn Attachment](https://www.alibabacloud.com/help/zh/virtual-private-cloud/latest/createvpnattachment).

-> **NOTE:** Available since v1.181.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpn_gateway_vpn_attachment&exampleId=e9116f53-c834-8535-0a94-c91e46fc98b7db567c3b&activeTab=example&spm=docs.r.vpn_gateway_vpn_attachment.0.e9116f53c8&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}

resource "alicloud_eip_address" "default" {
  address_name = var.name
  payment_type = "PayAsYouGo"
}

resource "alicloud_vpn_customer_gateway" "default" {
  customer_gateway_name = var.name
  ip_address            = alicloud_eip_address.default.ip_address
  asn                   = "45014"
  description           = var.name
}

resource "alicloud_vpn_gateway_vpn_attachment" "default" {
  vpn_attachment_name = var.name
  network_type        = "public"
  local_subnet        = "0.0.0.0/0"
  remote_subnet       = "0.0.0.0/0"
  effect_immediately  = false

  tunnel_options_specification {
    tunnel_index         = 1
    customer_gateway_id  = alicloud_vpn_customer_gateway.default.id
    enable_dpd           = true
    enable_nat_traversal = true
    tunnel_ike_config {
      ike_version  = "ikev2"
      ike_mode     = "main"
      ike_auth_alg = "sha256"
      ike_enc_alg  = "aes"
      ike_pfs      = "group2"
      ike_lifetime = 86400
      psk          = "tf-example-psk1"
      local_id     = alicloud_eip_address.default.ip_address
      remote_id    = alicloud_eip_address.default.ip_address
    }
    tunnel_ipsec_config {
      ipsec_auth_alg = "sha256"
      ipsec_enc_alg  = "aes"
      ipsec_pfs      = "group2"
      ipsec_lifetime = 86400
    }
  }

  tunnel_options_specification {
    tunnel_index         = 2
    customer_gateway_id  = alicloud_vpn_customer_gateway.default.id
    enable_dpd           = true
    enable_nat_traversal = true
    tunnel_ike_config {
      ike_version  = "ikev2"
      ike_mode     = "main"
      ike_auth_alg = "sha256"
      ike_enc_alg  = "aes"
      ike_pfs      = "group2"
      ike_lifetime = 86400
      psk          = "tf-example-psk2"
      local_id     = alicloud_eip_address.default.ip_address
      remote_id    = alicloud_eip_address.default.ip_address
    }
    tunnel_ipsec_config {
      ipsec_auth_alg = "sha256"
      ipsec_enc_alg  = "aes"
      ipsec_pfs      = "group2"
      ipsec_lifetime = 86400
    }
  }
}
```

Dual Tunnel Mode Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_vpn_gateway_vpn_attachment&exampleId=9bd08d02-4655-8291-c20f-f880c472ad395794a24a&activeTab=example&spm=docs.r.vpn_gateway_vpn_attachment.1.9bd08d0246&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf_example"
}

data "alicloud_resource_manager_resource_groups" "default" {}

resource "alicloud_vpn_customer_gateway" "cgw1" {
  ip_address = "2.2.2.2"
  asn        = "1219001"
}

resource "alicloud_vpn_customer_gateway" "cgw2" {
  ip_address            = "43.43.3.22"
  asn                   = "44331"
  customer_gateway_name = "example_amp"
}


resource "alicloud_vpn_gateway_vpn_attachment" "default" {
  local_subnet        = "0.0.0.0/0"
  enable_tunnels_bgp  = "true"
  vpn_attachment_name = "tfaccvpngateway25800"
  tunnel_options_specification {
    tunnel_ipsec_config {
      ipsec_lifetime = "86200"
      ipsec_pfs      = "group5"
      ipsec_auth_alg = "md5"
      ipsec_enc_alg  = "aes"
    }

    customer_gateway_id  = alicloud_vpn_customer_gateway.cgw1.id
    enable_dpd           = "true"
    enable_nat_traversal = "true"
    tunnel_index         = "1"
    tunnel_bgp_config {
      local_asn    = "1219001"
      local_bgp_ip = "169.254.10.1"
      tunnel_cidr  = "169.254.10.0/30"
    }

    tunnel_ike_config {
      ike_mode     = "main"
      ike_version  = "ikev1"
      psk          = "12345678"
      remote_id    = "2.2.2.2"
      ike_auth_alg = "md5"
      ike_enc_alg  = "aes"
      ike_lifetime = "86100"
      ike_pfs      = "group2"
      local_id     = "1.1.1.1"
    }

  }
  tunnel_options_specification {
    tunnel_ipsec_config {
      ipsec_enc_alg  = "aes"
      ipsec_lifetime = "86400"
      ipsec_pfs      = "group5"
      ipsec_auth_alg = "sha256"
    }

    customer_gateway_id  = alicloud_vpn_customer_gateway.cgw1.id
    enable_dpd           = "true"
    enable_nat_traversal = "true"
    tunnel_index         = "2"
    tunnel_bgp_config {
      local_asn    = "1219001"
      local_bgp_ip = "169.254.20.1"
      tunnel_cidr  = "169.254.20.0/30"
    }

    tunnel_ike_config {
      local_id     = "4.4.4.4"
      remote_id    = "5.5.5.5"
      ike_lifetime = "86400"
      ike_mode     = "main"
      ike_pfs      = "group5"
      ike_version  = "ikev2"
      ike_auth_alg = "md5"
      ike_enc_alg  = "aes"
      psk          = "32333442"
    }

  }

  remote_subnet     = "0.0.0.0/0"
  network_type      = "public"
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_vpn_gateway_vpn_attachment&spm=docs.r.vpn_gateway_vpn_attachment.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `bgp_config` - (Optional, Computed, List) Bgp configuration information.
  - This parameter is supported when you create an vpn attachment in single-tunnel mode. See [`bgp_config`](#bgp_config) below.
* `customer_gateway_id` - (Optional, String, Available since v1.196.0) Customer gateway ID.
  - This parameter is required when creating a single-tunnel mode vpn attachment.
* `effect_immediately` - (Optional, Computed, Bool) Specifies whether to immediately start IPsec negotiations after the configuration takes effect. Defaults to `false`. Valid values:
  - `true`: immediately starts IPsec negotiations after the configuration is complete.
  - `false`: starts IPsec negotiations when inbound traffic is received.
* `enable_dpd` - (Optional, Computed, Bool) This parameter is supported if you create an vpn attachment in single-tunnel mode.
Whether to enable the DPD (peer survival detection) function. Defaults to `true`.
  - `true`: enables DPD. The initiator of the IPsec-VPN connection sends DPD packets to check the existence and availability of the peer. If no feedback is received from the peer within the specified period of time, the connection fails. In this case, ISAKMP SA and IPsec SA are deleted along with the security tunnel.
  - `false`: disables DPD. The initiator of the IPsec-VPN connection does not send DPD packets.
* `enable_nat_traversal` - (Optional, Computed, Bool) This parameter is supported if you create an vpn attachment in single-tunnel mode.
Specifies whether to enable NAT traversal. Defaults to `true`. Valid values:
  - `true`: enables NAT traversal. After NAT traversal is enabled, the initiator does not check the UDP ports during IKE negotiations and can automatically discover NAT gateway devices along the vpn attachment tunnel.
  - `false`: disables NAT traversal.
* `enable_tunnels_bgp` - (Optional, Computed, Bool, Available since v1.246.0) You can configure this parameter when you create a vpn attachment in dual-tunnel mode. Whether to enable the BGP function for the tunnel. Defaults to `false`. Valid values: `true` or `false`. When enabling BGP in-place (`false` to `true`), the `tunnel_bgp_config` blocks in `tunnel_options_specification` are submitted together so the API receives the required BGP configuration.

  -> **NOTE:**  before adding BGP configuration, we recommend that you understand the working mechanism and usage restrictions of the BGP dynamic routing function.

* `tunnel_bandwidth` - (Optional, Computed, ForceNew, String) The bandwidth specification of a single VPN tunnel. Defaults to `Standard`. Valid values:
  - `Standard`: 1 Gbps.
  - `Large`: 3 Gbps.
* `health_check_config` - (Optional, Computed, List) This parameter is supported if you create an vpn attachment in single-tunnel mode.
Health check configuration information. See [`health_check_config`](#health_check_config) below.
* `ike_config` - (Optional, Computed, List) The configurations of Phase 1 negotiations.
  - This parameter is supported if you create an vpn attachment in single-tunnel mode. See [`ike_config`](#ike_config) below.
* `ipsec_config` - (Optional, Computed, List) Configuration negotiated in the second stage.
  - This parameter is supported if you create an vpn attachment in single-tunnel mode. See [`ipsec_config`](#ipsec_config) below.
* `local_subnet` - (Required, String) The CIDR block on the VPC side. The CIDR block is used in Phase 2 negotiations.Separate multiple CIDR blocks with commas (,). Example: 192.168.1.0/24,192.168.2.0/24.The following routing modes are supported:
  - If you set LocalSubnet and RemoteSubnet to 0.0.0.0/0, the routing mode of the IPsec-VPN connection is set to Destination Routing Mode.
  - If you set LocalSubnet and RemoteSubnet to specific CIDR blocks, the routing mode of the IPsec-VPN connection is set to Protected Data Flows.
* `network_type` - (Optional, ForceNew, Computed, String) network type. Defaults to `public`.
  - `public`
  - `private`
* `remote_subnet` - (Required, String) The CIDR block on the data center side. This CIDR block is used in Phase 2 negotiations.Separate multiple CIDR blocks with commas (,). Example: 192.168.3.0/24,192.168.4.0/24.The following routing modes are supported:
  - If you set LocalSubnet and RemoteSubnet to 0.0.0.0/0, the routing mode of the IPsec-VPN connection is set to Destination Routing Mode.
  - If you set LocalSubnet and RemoteSubnet to specific CIDR blocks, the routing mode of the IPsec-VPN connection is set to Protected Data Flows.
* `resource_group_id` - (Optional, Computed, String, Available since v1.246.0) The ID of the resource group
* `tags` - (Optional, Map, Available since v1.246.0) Tags
* `tunnel_options_specification` - (Optional, Computed, Set, Available since v1.246.0) Configure the tunnel.
  - You can configure parameters in the `tunnel_options_specification` array when you create a vpn attachment in dual-tunnel mode.
  - When creating a vpn attachment in dual-tunnel mode, you must add both tunnels for the vpn attachment to ensure that the vpn attachment has link redundancy. Only two tunnels can be added to a vpn attachment. See [`tunnel_options_specification`](#tunnel_options_specification) below.
* `vpn_attachment_name` - (Optional, String) vpn attachment name

---

### `bgp_config`

The bgp_config supports the following:

* `enable` - (Optional, Computed, Bool) Whether to enable the BGP function. Defaults to `false`. Valid values: `true` or `false`.
* `local_asn` - (Optional, Computed, Int) The autonomous system number on the Alibaba Cloud side. The value range of autonomous system number is 1~4294967295. Defaults to `45104`.
* `local_bgp_ip` - (Optional, Computed, String) The BGP address on the Alibaba Cloud side. This address is an IP address in the IPsec tunnel network segment.
  - Before adding the BGP configuration, we recommend that you understand the working mechanism and usage restrictions of the BGP dynamic routing function. For more information, see BGP Dynamic Routing Bulletin.
  - We recommend that you use the private number of the autonomous system number to establish a BGP connection with Alibaba Cloud. Please refer to the documentation for the private number range of the autonomous system number.
* `tunnel_cidr` - (Optional, Computed, String) IPsec tunnel network segment. This network segment must be a network segment with a mask length of 30 within 169.254.0.0/16

---

### `health_check_config`

The health_check_config supports the following:

* `dip` - (Optional, Computed, String) Target IP.
* `enable` - (Optional, Computed, Bool) Whether health check is enabled:-`false`: not enabled. - `true`: enabled.
* `interval` - (Optional, Computed, Int) The health check retry interval, in seconds.
* `policy` - (Optional, Computed, String) Whether to revoke the published route when the health check fails. Defaults to `revoke_route`.
  - `revoke_route`: withdraws published routes.
  - `reserve_route`: does not withdraw published routes.
* `retry` - (Optional, Computed, Int) Number of retries for health check.
* `sip` - (Optional, Computed, String) SOURCE IP.

---

### `ike_config`

The ike_config supports the following:

* `ike_auth_alg` - (Optional, Computed, String) The authentication algorithm negotiated in the first stage. Defaults to `md5`. Valid values: `md5`, `sha1`, `sha256`, `sha384`, `sha512`.
* `ike_enc_alg` - (Optional, Computed, String) The encryption algorithm that is used in Phase 1 negotiations. Defaults to `aes`. Valid values: `aes`, `aes192`, `aes256`, `des`, and `3des`.
* `ike_lifetime` - (Optional, Computed, Int) The SA lifetime as a result of Phase 1 negotiations. Unit: seconds. Defaults to `86400`. Valid values: `0` to `86400`.
* `ike_mode` - (Optional, Computed, String) IKE mode, the negotiation mode. Defaults to `main`. Valid values: `main` and `aggressive`.
* `ike_pfs` - (Optional, Computed, String) The Diffie-Hellman key exchange algorithm used in the first stage negotiation. Defaults to `group2`. Valid values: `group1`, `group2`, `group5`, or `group14`.
* `ike_version` - (Optional, Computed, String) The version of the IKE protocol. Defaults to `ikev1`. Valid values: `ikev1`, `ikev2`.
* `local_id` - (Optional, Computed, String) The identifier on the Alibaba Cloud side of the IPsec connection. The length is limited to 100 characters. The default value is leftId-not-exist
* `psk` - (Optional, Computed, String) A pre-shared key for authentication between the VPN gateway and the local data center. The key length is 1~100 characters.
  - If you do not specify a pre-shared key, the system randomly generates a 16-bit string as the pre-shared key.
  - The pre-shared key of the IPsec-VPN connection must be the same as the authentication key of the on-premises data center. Otherwise, connections between the on-premises data center and the VPN gateway cannot be established.
* `remote_id` - (Optional, Computed, String) The identifier of the IPsec connection to the local data center. The length is limited to 100 characters. The default value is the IP address of the user gateway.

---

### `ipsec_config`

The ipsec_config supports the following:

* `ipsec_auth_alg` - (Optional, Computed, String) The authentication algorithm negotiated in the second stage. Defaults to `MD5`. Valid values: `md5`, `sha1`, `sha256`, `sha384`, `sha512`.
* `ipsec_enc_alg` - (Optional, Computed, String) The encryption algorithm negotiated in the second stage. Defaults to `aes`. Valid values: `aes`, `aes192`, `aes256`, `des`, or `3des`.
* `ipsec_lifetime` - (Optional, Computed, Int) The life cycle of SA negotiated in the second stage. Unit: seconds. Defaults to `86400`. Value range: 0~86400.
* `ipsec_pfs` - (Optional, Computed, String) Diffie-Hellman Key Exchange Algorithm Used in Second Stage Negotiation. Valid values: `group2`, `disabled`, `group1`, `group5`, `group14`.

---

### `tunnel_options_specification`

-> **NOTE:** This argument is an unordered set. Each `tunnel_index` must be unique and identifies the tunnel to update; the order of configuration blocks has no effect. Changes to nested IKE, IPsec and BGP settings are applied to the tunnel with the corresponding index.

On an in-place update, existing tunnels cannot be removed and an empty nested BGP, IKE, or IPsec list cannot reset the remote configuration. Changing `tunnel_bandwidth` or `network_type` replaces the whole attachment, allowing the new resource to use a reduced configuration. Omit optional fields or nested blocks to retain the corresponding tunnel's current settings; use `enable_tunnels_bgp = false` to disable BGP. Updating an existing IKE block requires a PSK, either configured or retained in state. If the PSK is unavailable after import, configure it before updating IKE settings.

The API can omit the `psk` value in read responses. In that case the provider retains the PSK already in state instead of storing the empty value, so an omitted read does not produce a perpetual diff. Any non-empty value returned by the API is adopted into state, including a value consisting only of `*` characters: `*` is a legal PSK character and such a value may be the result of an external rotation, which then appears as a plan diff instead of staying hidden. When the PSK is empty in state (for example after an import), an update that submits an IKE block must set `psk` explicitly; the apply fails with an explicit error otherwise, because the API generates a random 16-character key when `psk` is absent. The same rule applies to the top-level `ike_config` block.

The tunnel_options_specification supports the following:

* `customer_gateway_id` - (Required, String, Available since v1.246.0) The ID of the user gateway associated with the tunnel.

  -> **NOTE:**  This parameter is required when creating a dual-tunnel mode IPsec-VPN connection.

* `enable_dpd` - (Optional, Computed, Bool, Available since v1.246.0) Whether the DPD (peer alive detection) function is enabled for the tunnel. Defaults to `true`. Valid values:
  - `true`: enable the DPD function. IPsec initiator will send DPD message to check whether the peer device is alive. If the peer device does not receive a correct response within the set time, it is considered that the peer has been disconnected. IPsec will delete ISAKMP SA and the corresponding IPsec SA, and the security tunnel will also be deleted.
  - `false`: If the DPD function is disabled, the IPsec initiator does not send DPD detection packets.
* `enable_nat_traversal` - (Optional, Computed, Bool, Available since v1.246.0) Whether the NAT crossing function is enabled for the tunnel. Defaults to `true`. Valid values:
  - `true`: Enables the NAT Traversal function. When enabled, the IKE negotiation process deletes the verification process of the UDP port number and realizes the discovery function of the NAT gateway device in the tunnel.
  - `false`: does not enable the NAT Traversal function.
* `role` - (Optional, Computed, String, Available since v1.276.0) The role reported by the service. The attachment create and update APIs do not accept this field. Configuration is accepted for backward compatibility but is ignored: it does not affect tunnel identity or trigger an update. State always reflects the role returned by the service.
* `tunnel_bgp_config` - (Optional, Computed, List, Available since v1.246.0) Add the BGP configuration for the tunnel.

  -> **NOTE:**  After you enable the BGP function for IPsec connections (that is, specify `EnableTunnelsBgp` as `true`), you must configure this parameter.
  See [`tunnel_bgp_config`](#tunnel_options_specification-tunnel_bgp_config) below.
* `tunnel_ike_config` - (Optional, Computed, List, Available since v1.246.0) Configuration information for the first phase negotiation. See [`tunnel_ike_config`](#tunnel_options_specification-tunnel_ike_config) below.
* `tunnel_index` - (Required, Int, Available since v1.246.0) The logical index identifying the tunnel. Each tunnel must have a unique index; configuration block order does not determine the index.
  - `1`: First tunnel.
  - `2`: The second tunnel.
* `tunnel_ipsec_config` - (Optional, Computed, List, Available since v1.246.0) Configuration information for the second-stage negotiation. See [`tunnel_ipsec_config`](#tunnel_options_specification-tunnel_ipsec_config) below.

---

### `tunnel_options_specification-tunnel_bgp_config`

The tunnel_options_specification-tunnel_bgp_config supports the following:

* `local_asn` - (Optional, Computed, Int, Available since v1.246.0) The number of the local (Alibaba Cloud) autonomous system of the tunnel. The value range of the autonomous system number is `1` to `4294967295`. Defaults to `45104`.

  -> **NOTE:**  We recommend that you use the private number of the autonomous system number to establish a BGP connection with Alibaba Cloud. The private number range of the autonomous system number please consult the document yourself.

* `local_bgp_ip` - (Optional, Computed, String, Available since v1.246.0) The local BGP address of the tunnel (on the Alibaba Cloud side). This address is an IP address in the BGP network segment.
* `tunnel_cidr` - (Optional, Computed, String, Available since v1.246.0) The BGP network segment of the tunnel. The network segment must be a network segment with a mask length of 30 in 169.254.0.0/16, and cannot be 169.254.0.0/30, 169.254.1.0/30, 169.254.2.0/30, 169.254.3.0/30, 169.254.4.0/30, 169.254.5.0/30, 169.254.6.0/30, and 169.254.169.252/30.

  -> **NOTE:**  the network segments of two tunnels under an IPsec connection cannot be the same.

---

### `tunnel_options_specification-tunnel_ike_config`

The tunnel_options_specification-tunnel_ike_config supports the following:

* `ike_auth_alg` - (Optional, Computed, String, Available since v1.246.0) The authentication algorithm negotiated in the first stage. Defaults to `sha1`. Valid values: `md5`, `sha1`, `sha256`, `sha384`, `sha512`.
* `ike_enc_alg` - (Optional, Computed, String, Available since v1.246.0) The encryption algorithm negotiated in the first stage. Defaults to `aes`. Valid values: `aes`, `aes192`, `aes256`, `des`, or `3des`.
* `ike_lifetime` - (Optional, Computed, Int, Available since v1.246.0) The life cycle of SA negotiated in the first stage. Unit: seconds.
Defaults to `86400`. Value range: `0` to `86400`.
* `ike_mode` - (Optional, Computed, String, Available since v1.246.0) IKE version of the negotiation mode. Defaults to `main`. Valid values: `main` or `aggressive`.
  - `main`: main mode, high security during negotiation.
  - `aggressive`: Savage mode, fast negotiation and high negotiation success rate.
* `ike_pfs` - (Optional, Computed, String, Available since v1.246.0) The first stage negotiates the Diffie-Hellman key exchange algorithm used. Defaults to `group2`.
Valid values: `group1`, `group2`, `group5`, `group14`.
* `ike_version` - (Optional, Computed, String, Available since v1.246.0) Version of the IKE protocol. Defaults to `ikev2`. Valid values: `ikev1` or `ikev2`.
Compared with IKEv1, IKEv2 simplifies the SA negotiation process and provides better support for multiple network segments.
* `local_id` - (Optional, Computed, String, Available since v1.246.0) The identifier of the local end of the tunnel (Alibaba Cloud side), which is used for the first phase of negotiation. The length is limited to 100 characters and cannot contain spaces. The default value is the IP address of the tunnel.

  - `LocalId` supports the FQDN format. If you use the FQDN format, we recommend that you select `aggressive` (barbaric mode) as the negotiation mode.
* `psk` - (Optional, Computed, String, Available since v1.246.0) The pre-shared key is used for identity authentication between the tunnel and the tunnel peer.
  - The key can be 1 to 100 characters in length. It supports numbers, upper and lower case English letters, and characters on the right. It cannot contain spaces. '''~! \'@#$%^& *()_-+ ={}[]|;:',./? '''
  - If you do not specify a pre-shared key, the system randomly generates a 16-bit string as the pre-shared key.

  -> **NOTE:**  The pre-shared key of the tunnel and the tunnel peer must be the same, otherwise the system cannot establish the tunnel normally.

* `remote_id` - (Optional, Computed, String, Available since v1.246.0) Identifier of the tunnel peer, which is used for the first-stage negotiation. The length is limited to 100 characters and cannot contain spaces. The default value is the IP address of the user gateway associated with the tunnel.
  - `RemoteId` supports the FQDN format. If you use the FQDN format, we recommend that you select `aggressive` (barbaric mode) as the negotiation mode.

---

### `tunnel_options_specification-tunnel_ipsec_config`

The tunnel_options_specification-tunnel_ipsec_config supports the following:

* `ipsec_auth_alg` - (Optional, Computed, String, Available since v1.246.0) The second stage negotiated authentication algorithm.
Defaults to `sha1`. Valid values: `md5`, `sha1`, `sha256`, `sha384`, `sha512`.
* `ipsec_enc_alg` - (Optional, Computed, String, Available since v1.246.0) The encryption algorithm negotiated in the second stage. Defaults to `aes`. Valid values: `aes`, `aes192`, `aes256`, `des`, or `3des`.
* `ipsec_lifetime` - (Optional, Computed, Int, Available since v1.246.0) The life cycle of SA negotiated in the second stage. Unit: seconds.
Defaults to `86400`. Value range: `0` to `86400`.
* `ipsec_pfs` - (Optional, Computed, String, Available since v1.246.0) The second stage negotiates the Diffie-Hellman key exchange algorithm used. Defaults to `group2`.
Valid values: `disabled`, `group1`, `group2`, `group5`, `group14`.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `bgp_config` - Bgp configuration information.
* `create_time` - (String) The creation time of the resource
* `health_check_config` - This parameter is supported if you create an vpn attachment in single-tunnel mode.
* `status` - (String) The status of the resource
* `tunnel_options_specification` - Configure the tunnel. When creating a vpn attachment in dual-tunnel mode, you must add both tunnels for the vpn attachment to ensure that the vpn attachment has link redundancy. Only two tunnels can be added to a vpn attachment.

---

### `bgp_config`

The bgp_config supports the following attributes:

* `status` - (String) The negotiation status of Bgp.

---

### `health_check_config`

The health_check_config supports the following attributes:

* `status` - (String) health check status

---

### `tunnel_options_specification`

The tunnel_options_specification supports the following attributes:

* `internet_ip` - (String) The local internet IP in Tunnel.
* `state` - (String) The state of Tunnel.
* `status` - (String) The negotiation status of Tunnel.
* `tunnel_bgp_config` - Add the BGP configuration for the tunnel.
* `tunnel_id` - (String) The tunnel ID of IPsec-VPN connection.
* `zone_no` - (String) The zoneNo of tunnel.

---

### `tunnel_options_specification-tunnel_bgp_config`

The tunnel_bgp_config supports the following attributes:

* `bgp_status` - (String) BGP status.
* `peer_asn` - (String) Peer asn.
* `peer_bgp_ip` - (String) Peer bgp ip.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Vpn Attachment.
* `delete` - (Defaults to 5 mins) Used when delete the Vpn Attachment.
* `update` - (Defaults to 5 mins) Used when update the Vpn Attachment.

## Import

VPN Gateway Vpn Attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_vpn_gateway_vpn_attachment.example <id>
```
