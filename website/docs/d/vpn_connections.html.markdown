---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpn_connections"
sidebar_current: "docs-alicloud-datasource-vpn-connections"
description: |-
    Provides a list of VPN connections which owned by an Alicloud account.
---

# alicloud_vpn_connections

The VPN connections data source lists lots of VPN connections resource information owned by an Alicloud account.

-> **NOTE:** Available since v1.18.0.

## Example Usage

```terraform
data "alicloud_vpn_connections" "foo" {
  ids                 = ["fake-conn-id"]
  vpn_gateway_id      = "fake-vpn-id"
  customer_gateway_id = "fake-cgw-id"
  output_file         = "/tmp/vpnconn"
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) IDs of the VPN connections.
* `vpn_gateway_id` - (Optional, String) Use the VPN gateway ID as the search key.
* `customer_gateway_id` - (Optional, String)Use the VPN customer gateway ID as the search key.
* `name_regex` - (Optional, String) A regex string of VPN connection name.
* `output_file` - (Optional, String) Save the result to the file.

## Attributes Reference

The following attributes are exported:

* `ids` - (List) IDs of the VPN connections.
* `names` - (List) Names of the VPN connections.
* `connections` - A list of VPN connections.

---

### `connections`

The connections supports the following attributes:

* `id` - (String) ID of the VPN connection.
* `customer_gateway_id` - (String) ID of the VPN customer gateway.
* `vpn_gateway_id` - (String) ID of the VPN gateway.
* `name` - (String) The name of the VPN connection.
* `local_subnet` - (String) The local subnet of the VPN connection.
* `remote_subnet` - (String) The remote subnet of the VPN connection.
* `create_time` - (String) The creation time of the VPN connection.
* `effect_immediately` - (Bool) Whether the VPN connection takes effect immediately.
* `status` - (String) The status of the VPN connection, valid values: `ike_sa_not_established`, `ike_sa_established`, `ipsec_sa_not_established` and `ipsec_sa_established`.
* `enable_dpd` - (Bool) Specifies whether to enable the dead peer detection (DPD) feature.
* `enable_nat_traversal` - (Bool) Specifies whether to enable NAT traversal.
* `enable_tunnels_bgp` - (Bool) Enable tunnel bgp.
* `ike_config` - (Optional) The configurations of phase-one negotiation.
* `ipsec_config` - (Optional) The configurations of phase-two negotiation.
* `vco_health_check` - (Optional) The health check configuration information.
* `vpn_bgp_config` - (Optional) The configuration information for BGP.
* `tunnel_options_specification` - The `tunnel_options_specification`.

---

### `connections-ike_config`

The ike_config supports the following attributes:

* `psk` - (Optional, String) Used for authentication between the IPsec VPN gateway and the customer gateway.
* `ike_version` - (Optional, String) The version of the IKE protocol.
* `ike_mode` - (Optional, String) The negotiation mode of IKE phase-one.
* `ike_enc_alg` - (Optional, String) The encryption algorithm of phase-one negotiation.
* `ike_auth_alg` - (Optional, String) The authentication algorithm of phase-one negotiation.
* `ike_pfs` - (Optional, String) The Diffie-Hellman key exchange algorithm used by phase-one negotiation.
* `ike_lifetime` - (Optional, Int) The SA lifecycle as the result of phase-one negotiation.
* `ike_local_id` - (Optional, String) The identification of the VPN gateway.
* `ike_remote_id` - (Optional, String) The identification of the customer gateway.

---

### `connections-ipsec_config`

The ipsec_config supports the following attributes:

* `ipsec_enc_alg` - (Optional, String) The encryption algorithm of phase-two negotiation.
* `ipsec_auth_alg` - (Optional, String) The authentication algorithm of phase-two negotiation.
* `ipsec_pfs` - (Optional, String) The Diffie-Hellman key exchange algorithm used by phase-two negotiation.
* `ipsec_lifetime` - (Optional, Int) The SA lifecycle as the result of phase-two negotiation.

---

### `connections-vco_health_check`

The vco_health_check supports the following attributes:

* `status` - (Optional, String) The health check status. Valid values: `success`, `failed`.
* `dip` - (Optional, String) The destination ip address.
* `sip` - (Optional, String) The source ip address.
* `interval` - (Optional, Int) The time interval between health checks.
* `retry` - (Optional, Int) The number of retries for health checks issued.
* `enable` - (Optional, String) The health check on status. Valid values: `true`, `false`.

---

### `connections-vpn_bgp_config`

The vpn_bgp_config supports the following attributes:

* `status` - (Optional, String) The negotiation status of the BGP routing protocol. Valid values: `success`, `false`.
* `peer_bgp_ip` - (Optional, String) The BGP address on the other side.
* `peer_asn` - (Optional, Int) The counterpart autonomous system number.
* `local_asn` - (Optional, Int) The ali cloud side autonomous system.
* `auth_key` - (Optional, String) The authentication keys for BGP routing protocols.
* `tunnel_cidr` - (Optional, String) The ipsec tunnel segments.
* `local_bgp_ip` - (Optional, String) The ali cloud side BGP address.

---

### `connections-tunnel_options_specification`

The tunnel_options_specification supports the following attributes:

* `customer_gateway_id` - (String) The ID of the customer gateway in Tunnel.
* `enable_dpd` - (Bool) Wether enable Dpd detection.
* `enable_nat_traversal` - (Bool) enable nat traversal.
* `internet_ip` - (String) The internet IP of the tunnel.
* `role` - (String) The role of Tunnel.
* `state` - (String) The state of the tunnel.
* `status` - (String) The status of the tunnel.
* `tunnel_id` - (String) The ID of the tunnel.
* `zone_no` - (String) The zone of the tunnel.
* `tunnel_bgp_config` - The bgp config of Tunnel.
* `tunnel_ike_config` - The configuration of Phase 1 negotiations in Tunnel.
* `tunnel_ipsec_config` - IPsec configuration in Tunnel.

---

### `connections-tunnel_options_specification-tunnel_bgp_config`

The tunnel_bgp_config supports the following attributes:

* `local_asn` - (String) Local asn.
* `local_bgp_ip` - (String) Local bgp IP.
* `tunnel_cidr` - (String) BGP Tunnel CIDR.
* `bgp_status` - (String) The BGP status.
* `peer_bgp_ip` - (String) The peer BGP IP.
* `peer_asn` - (String) The peer ASN.

---

### `connections-tunnel_options_specification-tunnel_ike_config`

The tunnel_ike_config supports the following attributes:

* `ike_auth_alg` - (String) IKE auth Algorithm.
* `ike_enc_alg` - (String) IKE encript algorithm.
* `ike_lifetime` - (Int) IKE lifetime.
* `ike_mode` - (String) IKE Mode.
* `ike_pfs` - (String) DH Group.
* `ike_version` - (String) IKE Version.
* `local_id` - (String) The local Id.
* `psk` - (String) Preshared secret key.
* `remote_id` - (String) Remote ID.

---

### `connections-tunnel_options_specification-tunnel_ipsec_config`

The tunnel_ipsec_config supports the following attributes:

* `ipsec_auth_alg` - (String) IPsec Auth algorithm.
* `ipsec_enc_alg` - (String) IPsec Encript algorithm.
* `ipsec_lifetime` - (Int) IPsec lifetime.
* `ipsec_pfs` - (String) DH Group.
