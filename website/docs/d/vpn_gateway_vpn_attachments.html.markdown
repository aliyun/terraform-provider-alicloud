---
subcategory: "VPN Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_vpn_gateway_vpn_attachments"
description: |-
  Provides a list of Vpn Gateway Vpn Attachment owned by an Alibaba Cloud account.
---

# alicloud_vpn_gateway_vpn_attachments

This data source provides Vpn Gateway Vpn Attachment available to the user.[What is Vpn Attachment](https://next.api.alibabacloud.com/document/Vpc/2016-04-28/CreateVpnAttachment)

-> **NOTE:** Available since v1.245.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-huhehaote"
}

variable "region_id" {
  default = "cn-huhehaote"
}

variable "az2" {
  default = "cn-huhehaote-b"
}

variable "name" {
  default = "example_amp"
}

variable "az1" {
  default = "cn-huhehaote-a"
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
  enable_tunnels_bgp  = true
  vpn_attachment_name = var.name
  tunnel_options_specification {
    customer_gateway_id  = alicloud_vpn_customer_gateway.cgw1.id
    enable_dpd           = true
    enable_nat_traversal = true
    tunnel_index         = "1"
    tunnel_bgp_config {
      local_asn    = "1219001"
      local_bgp_ip = "169.254.10.1"
      tunnel_cidr  = "169.254.10.0/30"
    }
    tunnel_ike_config {
      ike_auth_alg = "md5"
      ike_enc_alg  = "aes"
      ike_lifetime = "86100"
      ike_mode     = "main"
      ike_pfs      = "group2"
      ike_version  = "ikev1"
      local_id     = "1.1.1.1"
      psk          = "12345678"
      remote_id    = "2.2.2.2"
    }
    tunnel_ipsec_config {
      ipsec_auth_alg = "md5"
      ipsec_enc_alg  = "aes"
      ipsec_lifetime = "86200"
      ipsec_pfs      = "group5"
    }
  }
  tunnel_options_specification {
    enable_dpd           = true
    enable_nat_traversal = true
    tunnel_index         = "2"
    tunnel_bgp_config {
      local_asn    = "1219001"
      local_bgp_ip = "169.254.20.1"
      tunnel_cidr  = "169.254.20.0/30"
    }
    tunnel_ike_config {
      ike_auth_alg = "md5"
      ike_enc_alg  = "aes"
      ike_lifetime = "86400"
      ike_mode     = "main"
      ike_pfs      = "group5"
      ike_version  = "ikev2"
      local_id     = "4.4.4.4"
      psk          = "32333442"
      remote_id    = "5.5.5.5"
    }
    tunnel_ipsec_config {
      ipsec_auth_alg = "sha256"
      ipsec_enc_alg  = "aes"
      ipsec_lifetime = "86400"
      ipsec_pfs      = "group5"
    }
    customer_gateway_id = alicloud_vpn_customer_gateway.cgw1.id
  }
  remote_subnet = "0.0.0.0/0"
  network_type  = "public"
}

data "alicloud_vpn_gateway_vpn_attachments" "default" {
  ids        = ["${alicloud_vpn_gateway_vpn_attachment.default.id}"]
  name_regex = alicloud_vpn_gateway_vpn_attachment.default.vpn_attachment_name
}

output "alicloud_vpn_gateway_vpn_attachment_example_id" {
  value = data.alicloud_vpn_gateway_vpn_attachments.default.attachments.0.id
}
```

## Argument Reference

The following arguments are supported:

* `page_number` - (Optional, Int) Current page number.
* `page_size` - (Optional, Int) Number of records per page.
* `ids` - (Optional, Computed, List) A list of Vpn Attachment IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Group Metric Rule name.
* `status` - (Optional, String) The status of the resource. Valid values: `init`, `active`, `attaching`, `attached`, `detaching`, `financialLocked`, `provisioning`, `updating`, `upgrading`, `deleted`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Vpn Attachment IDs.
* `names` - (List) A list of name of Vpn Attachments.
* `attachments` - A list of Vpn Attachment Entries.

---

### `attachments`

The attachments supports the following attributes:

* `attach_type` - (String) attach type- **CEN**: indicates that the IPsec-VPN connection is associated with a transit router of a Cloud Enterprise Network (CEN) instance.- **NO_ASSOCIATED**: indicates that the IPsec-VPN connection is not associated with any resource.
* `bgp_config` - Bgp configuration information.- This parameter is supported when you create an vpn attachment in single-tunnel mode.
* `connection_status` - (String) IPsec connection status- `ike_sa_not_established`: Phase 1 negotiations failed.- `ike_sa_established`: Phase 1 negotiations succeeded.- `ipsec_sa_not_established`: Phase 2 negotiations failed.- `ipsec_sa_established`: Phase 2 negotiations succeeded.
* `create_time` - (String) The creation time of the resource
* `customer_gateway_id` - (String) Customer gateway ID.- This parameter is required when creating a single-tunnel mode vpn attachment.
* `effect_immediately` - (Bool) Specifies whether to immediately start IPsec negotiations after the configuration takes effect. Defaults to `false`. Valid values: `true` (immediately starts IPsec negotiations after the configuration is complete) and `false` (starts IPsec negotiations when inbound traffic is received).
* `enable_dpd` - (Bool) This parameter is supported if you create an vpn attachment in single-tunnel mode. Whether to enable the DPD (peer survival detection) function. Defaults to `true`. Valid values: `true`: enables DPD. The initiator of the IPsec-VPN connection sends DPD packets to check the existence and availability of the peer. If no feedback is received from the peer within the specified period of time, the connection fails. In this case, ISAKMP SA and IPsec SA are deleted along with the security tunnel. `false`: disables DPD. The initiator of the IPsec-VPN connection does not send DPD packets.
* `enable_nat_traversal` - (Bool) This parameter is supported if you create an vpn attachment in single-tunnel mode. Specifies whether to enable NAT traversal. Defaults to `true`. Valid values: `true` (enables NAT traversal, after which the initiator does not check the UDP ports during IKE negotiations and can automatically discover NAT gateway devices along the vpn attachment tunnel) and `false` (disables NAT traversal).
* `enable_tunnels_bgp` - (Bool) You can configure this parameter when you create an vpn attachment in dual-tunnel mode. Whether to enable the BGP function for the tunnel. Defaults to `false`. Valid values: `true`, `false`. Before adding BGP configuration, we recommend that you understand the working mechanism and usage restrictions of the BGP dynamic routing function.
* `tunnel_bandwidth` - (String) The bandwidth specification of a single VPN tunnel. Defaults to `Standard`. Valid values: `Standard` (1 Gbps) and `Large` (3 Gbps).
* `health_check_config` - This parameter is supported if you create an vpn attachment in single-tunnel mode.Health check configuration information.
* `ike_config` - The configurations of Phase 1 negotiations. - This parameter is supported if you create an vpn attachment in single-tunnel mode.
* `internet_ip` - (String) VPN gateway IP
* `ipsec_config` - Configuration negotiated in the second stage. - This parameter is supported if you create an vpn attachment in single-tunnel mode.
* `local_subnet` - (String) The CIDR block on the VPC side. The CIDR block is used in Phase 2 negotiations.Separate multiple CIDR blocks with commas (,). Example: 192.168.1.0/24,192.168.2.0/24.The following routing modes are supported:- If you set LocalSubnet and RemoteSubnet to 0.0.0.0/0, the routing mode of the IPsec-VPN connection is set to Destination Routing Mode.- If you set LocalSubnet and RemoteSubnet to specific CIDR blocks, the routing mode of the IPsec-VPN connection is set to Protected Data Flows.
* `network_type` - (String) The network type. Defaults to `public`. Valid values: `public`, `private`.
* `remote_subnet` - (String) The CIDR block on the data center side. This CIDR block is used in Phase 2 negotiations.Separate multiple CIDR blocks with commas (,). Example: 192.168.3.0/24,192.168.4.0/24.The following routing modes are supported:- If you set LocalSubnet and RemoteSubnet to 0.0.0.0/0, the routing mode of the IPsec-VPN connection is set to Destination Routing Mode.- If you set LocalSubnet and RemoteSubnet to specific CIDR blocks, the routing mode of the IPsec-VPN connection is set to Protected Data Flows.
* `resource_group_id` - (String) The ID of the resource group
* `status` - (String) The status of the resource
* `tags` - (Map) Tags
* `tunnel_options_specification` - Configure the tunnel.-You can configure parameters in the `tunnel_options_specification` array when you create a vpn attachment in dual-tunnel mode.-When creating a vpn attachment in dual-tunnel mode, you must add both tunnels for the vpn attachment to ensure that the vpn attachment has link redundancy. Only two tunnels can be added to a vpn attachment.
* `vpn_attachment_name` - (String) vpn attachment name
* `vpn_connection_id` - (String) The first ID of the resource
* `id` - (String) The ID of the resource supplied above.

---

### `attachments-bgp_config`

The bgp_config supports the following attributes:

* `local_asn` - (Int) The autonomous system number on the Alibaba Cloud side. The value range of autonomous system number is 1~4294967295. Defaults to `45104`.
* `local_bgp_ip` - (String) The BGP address on the Alibaba Cloud side. This address is an IP address in the IPsec tunnel network segment.- Before adding the BGP configuration, we recommend that you understand the working mechanism and usage restrictions of the BGP dynamic routing function. For more information, see BGP Dynamic Routing Bulletin.- We recommend that you use the private number of the autonomous system number to establish a BGP connection with Alibaba Cloud. Please refer to the documentation for the private number range of the autonomous system number.
* `status` - (String) The negotiation status of Bgp.- success- failed .
* `tunnel_cidr` - (String) IPsec tunnel network segment. This network segment must be a network segment with a mask length of 30 within 169.254.0.0/16.

---

### `attachments-health_check_config`

The health_check_config supports the following attributes:

* `dip` - (String) Target IP.
* `enable` - (Bool) Whether health check is enabled:-**false**: not enabled. -**true**: enabled.
* `interval` - (Int) The health check retry interval, in seconds.
* `policy` - (String) Whether to revoke the published route when the health check fails. Defaults to `revoke_route`. Valid values: `revoke_route`: withdraws published routes. `reserve_route`: does not withdraw published routes.
* `retry` - (Int) Number of retries for health check.
* `sip` - (String) SOURCE IP.
* `status` - (String) health check status.

---

### `attachments-ike_config`

The ike_config supports the following attributes:

* `ike_auth_alg` - (String) The authentication algorithm negotiated in the first stage. Defaults to `md5`. Valid values: `md5`, `sha1`, `sha256`, `sha384`, `sha512`.
* `ike_enc_alg` - (String) The encryption algorithm that is used in Phase 1 negotiations. Defaults to `aes`. Valid values: `aes`, `aes192`, `aes256`, `des`, and `3des`.
* `ike_lifetime` - (Int) The SA lifetime as a result of Phase 1 negotiations. Unit: seconds. Defaults to `86400`. Valid values: `0` to `86400`.
* `ike_mode` - (String) IKE mode, the negotiation mode. Defaults to `main`. Valid values: `main` and `aggressive`.
* `ike_pfs` - (String) The Diffie-Hellman key exchange algorithm used in the first stage negotiation. Defaults to `group2`. Valid values: `group1`, `group2`, `group5`, or `group14`.
* `ike_version` - (String) The version of the IKE protocol. Value: ikev1 or ikev2. Defaults to `ikev1`.
* `local_id` - (String) The identifier on the Alibaba Cloud side of the IPsec connection. The length is limited to 100 characters. The default value is leftId-not-exist.
* `psk` - (String) A pre-shared key for authentication between the VPN gateway and the local data center. The key length is 1~100 characters.- If you do not specify a pre-shared key, the system randomly generates a 16-bit string as the pre-shared key. - The pre-shared key of the IPsec-VPN connection must be the same as the authentication key of the on-premises data center. Otherwise, connections between the on-premises data center and the VPN gateway cannot be established.
* `remote_id` - (String) The identifier of the IPsec connection to the local data center. The length is limited to 100 characters. The default value is the IP address of the user gateway.

---

### `attachments-ipsec_config`

The ipsec_config supports the following attributes:

* `ipsec_auth_alg` - (String) The authentication algorithm negotiated in the second stage. Defaults to `MD5`. Valid values: `md5`, `sha1`, `sha256`, `sha384`, `sha512`.
* `ipsec_enc_alg` - (String) The encryption algorithm negotiated in the second stage. Defaults to `aes`. Valid values: `aes`, `aes192`, `aes256`, `des`, or `3des`.
* `ipsec_lifetime` - (Int) The life cycle of SA negotiated in the second stage. Unit: seconds. Defaults to `86400`. Value range: 0~86400.
* `ipsec_pfs` - (String) Diffie-Hellman Key Exchange Algorithm Used in Second Stage Negotiation.

---

### `attachments-tunnel_options_specification`

The tunnel_options_specification supports the following attributes:

* `customer_gateway_id` - (String) The ID of the user gateway associated with the tunnel.> This parameter is required when creating a dual-tunnel mode IPsec-VPN connection.
* `enable_dpd` - (Bool) Whether the DPD (peer alive detection) function is enabled for the tunnel. Defaults to `true`. Valid values: `true`: enable the DPD function. IPsec initiator will send DPD message to check whether the peer device is alive. If the peer device does not receive a correct response within the set time, it is considered that the peer has been disconnected. IPsec will delete ISAKMP SA and the corresponding IPsec SA, and the security tunnel will also be deleted. `false`: If the DPD function is disabled, the IPsec initiator does not send DPD detection packets.
* `enable_nat_traversal` - (Bool) Whether the NAT crossing function is enabled for the tunnel. Defaults to `true`. Valid values: `true`: Enables the NAT Traversal function. When enabled, the IKE negotiation process deletes the verification process of the UDP port number and realizes the discovery function of the NAT gateway device in the tunnel. `false`: does not enable the NAT Traversal function.
* `internet_ip` - (String) The local internet IP in Tunnel.
* `role` - (String) The role of Tunnel.
* `state` - (String) The state of Tunnel.
* `status` - (String) The negotiation status of Tunnel. - `ike_sa_not_established`: Phase 1 negotiations failed.- `ike_sa_established`: Phase 1 negotiations succeeded.- `ipsec_sa_not_established`: Phase 2 negotiations failed.- `ipsec_sa_established`: Phase 2 negotiations succeeded.
* `tunnel_bgp_config` - Add the BGP configuration for the tunnel.> After you enable the BGP function for IPsec connections (that is, specify **EnableTunnelsBgp** as **true**), you must configure this parameter.
* `tunnel_id` - (String) The tunnel ID of IPsec-VPN connection.
* `tunnel_ike_config` - Configuration information for the first phase negotiation.
* `tunnel_index` - (Int) The order in which the tunnel was created.-**1**: First tunnel.-**2**: The second tunnel.
* `tunnel_ipsec_config` - Configuration information for the second-stage negotiation.
* `zone_no` - (String) The zoneNo of tunnel.

---

### `attachments-tunnel_options_specification-tunnel_bgp_config`

The tunnel_bgp_config supports the following attributes:

* `bgp_status` - (String) BGP status.
* `local_asn` - (Int) The number of the local (Alibaba Cloud) autonomous system of the tunnel. The value range of the autonomous system number is **1** to **4294967295**. Defaults to `45104`.

> We recommend that you use the private number of the autonomous system number to establish a BGP connection with Alibaba Cloud. The private number range of the autonomous system number please consult the document yourself.

* `local_bgp_ip` - (String) The local BGP address of the tunnel (on the Alibaba Cloud side). This address is an IP address in the BGP network segment.
* `peer_asn` - (String) Peer asn.
* `peer_bgp_ip` - (String) Peer bgp ip.
* `tunnel_cidr` - (String) The BGP network segment of the tunnel. The network segment must be a network segment with a mask length of 30 in 169.254.0.0/16, and cannot be 169.254.0.0/30, 169.254.1.0/30, 169.254.2.0/30, 169.254.3.0/30, 169.254.4.0/30, 169.254.5.0/30, 169.254.6.0/30, and 169.254.169.252/30.> the network segments of two tunnels under an IPsec connection cannot be the same.

---

### `attachments-tunnel_options_specification-tunnel_ike_config`

The tunnel_ike_config supports the following attributes:

* `ike_auth_alg` - (String) The authentication algorithm negotiated in the first stage. Values: **md5**, **sha1**, **sha256**, **sha384**, **sha512**. Defaults to `sha1`.
* `ike_enc_alg` - (String) The encryption algorithm negotiated in the first stage. Value: **aes**, **aes192**, **aes256**, **des**, or **3des**. Defaults to `aes`.
* `ike_lifetime` - (Int) The life cycle of SA negotiated in the first stage. Unit: seconds. Defaults to `86400`. Value range: **0** to **86400**.
* `ike_mode` - (String) IKE version of the negotiation mode. Defaults to `main`. Valid values: `main` and `aggressive`. `main` is the main mode, which gives high security during negotiation; `aggressive` is the aggressive mode, which negotiates fast and has a high negotiation success rate.
* `ike_pfs` - (String) The first stage negotiates the Diffie-Hellman key exchange algorithm used. Defaults to `group2`. Valid values: `group1`, `group2`, `group5` and `group14`.
* `ike_version` - (String) Version of the IKE protocol. Defaults to `ikev2`. Valid values: `ikev1` and `ikev2`. Compared with IKEv1, IKEv2 simplifies the SA negotiation process and provides better support for multiple network segments.
* `local_id` - (String) The identifier of the local end of the tunnel (Alibaba Cloud side), which is used for the first phase of negotiation. The length is limited to 100 characters and cannot contain spaces. The default value is the IP address of the tunnel.**LocalId** supports the FQDN format. If you use the FQDN format, we recommend that you select **aggressive** (barbaric mode) as the negotiation mode.
* `psk` - (String) The pre-shared key is used for identity authentication between the tunnel and the tunnel peer.-The key can be 1 to 100 characters in length. It supports numbers, upper and lower case English letters, and characters on the right. It cannot contain spaces. '''~! \'@#$%^& *()_-+ ={}[]|;:',./? '''-If you do not specify a pre-shared key, the system randomly generates a 16-bit string as the pre-shared key. > The pre-shared key of the tunnel and the tunnel peer must be the same, otherwise the system cannot establish the tunnel normally.
* `remote_id` - (String) Identifier of the tunnel peer, which is used for the first-stage negotiation. The length is limited to 100 characters and cannot contain spaces. The default value is the IP address of the user gateway associated with the tunnel.- **RemoteId** supports the FQDN format. If you use the FQDN format, we recommend that you select **aggressive** (barbaric mode) as the negotiation mode.

---

### `attachments-tunnel_options_specification-tunnel_ipsec_config`

The tunnel_ipsec_config supports the following attributes:

* `ipsec_auth_alg` - (String) The second stage negotiated authentication algorithm.Values: **md5**, **sha1**, **sha256**, **sha384**, **sha512**. Defaults to `sha1`.
* `ipsec_enc_alg` - (String) The encryption algorithm negotiated in the second stage. Value: **aes**, **aes192**, **aes256**, **des**, or **3des**. Defaults to `aes`.
* `ipsec_lifetime` - (Int) The life cycle of SA negotiated in the second stage. Unit: seconds. Defaults to `86400`. Value range: **0** to **86400**.
* `ipsec_pfs` - (String) The second stage negotiates the Diffie-Hellman key exchange algorithm used. Defaults to `group2`. Valid values: `disabled`, `group1`, `group2`, `group5` and `group14`.
