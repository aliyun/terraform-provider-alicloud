---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_listeners"
sidebar_current: "docs-alicloud-datasource-alb-listeners"
description: |-
    Provides a list of Application Load Balancer (ALB) Listeners to the user.
---

# alicloud_alb_listeners

This data source provides the Application Load Balancer (ALB) Listeners of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.133.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_alb_listeners" "ids" {
  ids = ["example_id"]
}
output "alb_listener_id_1" {
  value = data.alicloud_alb_listeners.ids.listeners.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Listener IDs.
* `listener_ids` - (Optional, List) The listener ids.
* `listener_protocol` - (Optional, String) Snooping Protocols. Valid Values: `HTTP`, `HTTPS` Or `QUIC`.
* `load_balancer_ids` - (Optional, List) The load balancer ids.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The state of the listener. Valid Values: `Configuring`, `Provisioning`, `Running`, `Stopped`. `Running`: The listener is running. `Stopped`: The listener is stopped.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `listeners` - A list of Alb Listeners.

---

### `listeners`

The listeners supports the following attributes:

* `access_log_record_customized_headers_enabled` - (Bool) Indicates whether the access log has a custom header field. Valid values: `true` and `false`. Default value: `false`.

  -> **NOTE:** Only Instances outside the Security Group to Access the Log Switch **accesslogenabled** Open, in Order to Set This Parameter to the **True**.
* `access_log_tracing_config` - Xtrace Configuration Information.
* `acl_config` - The configurations of the access control lists (ACLs).
* `certificates` - The Certificate List.
* `default_actions` - The Default Rule Action List.
* `gzip_enabled` - (Bool) Whether to Enable Gzip Compression, as a Specific File Type on a Compression. Valid Values: `True` Or `False`. Default Value: `True`.
* `http2_enabled` - (Bool) Whether to Enable HTTP/2 Features. Valid Values: `True` Or `False`. Default Value: `True`.

  -> **NOTE:** The attribute is valid when the attribute `ListenerProtocol` is `HTTPS`.
* `idle_timeout` - (Int) Specify the Connection Idle Timeout Value: `1` to `600`. Unit: Seconds.
* `listener_description` - (String) Set the IP Address of the Listened Description. Length Is from 2 to 256 Characters.
* `id` - (String) The ID of the Listener.
* `listener_id` - (String) on Behalf of the Resource Level Id of the Resources Property Fields.
* `listener_port` - (Int) The ALB Instance Front-End, and Those of the Ports Used. Value: `1~65535`.
* `listener_protocol` - (String) Snooping Protocols. Valid Values: `HTTP`, `HTTPS` Or `QUIC`.
* `load_balancer_id` - (String) The ALB Instance Id.
* `max_results` - This Request Returned by the Maximum Number of Records.
* `next_token` - (String) The Current Call Returns to the Position of the Set to Null Represents the Data Has Been Read to the End of.
* `quic_config` - Configuration Associated with the QuIC Listening.
* `request_timeout` - (Int) The Specified Request Timeout Time. Value: `1` to `180`. Unit: Seconds. Default Value: `60`. If the Timeout Time Within the Back-End Server Has Not Answered the ALB Will Give up Waiting, the Client Returns the HTTP 504 Error Code.
* `security_policy_id` - (String) Security Policy.

  -> **NOTE:** The attribute is valid when the attribute `ListenerProtocol` is `HTTPS`.
* `status` - (String) The status of the listener.
* `xforwarded_for_config` - xforwardfor Related Attribute Configuration.

---

### `listeners-access_log_tracing_config`

The access_log_tracing_config supports the following attributes:

* `tracing_enabled` - (Bool) Xtrace Function. Value: True Or False. Default Value: `False`.

  -> **NOTE:** Only Instances outside the Security Group to Access the Log Switch **accesslogenabled** Open, in Order to Set This Parameter to the **True**.
* `tracing_sample` - (Int) Xtrace Sampling Rate. Value: **1~10000**.

  -> **NOTE:** This attribute is valid when **tracingenabled** is **true**.
* `tracing_type` - (String) Xtrace Type Value Is **Zipkin**.

  -> **NOTE:** This attribute is valid when **tracingenabled** is **true**.

---

### `listeners-acl_config`

The acl_config supports the following attributes:

* `acl_relations` - The ACLs that are associated with the listener.
* `acl_type` - (String) The type of the ACL. Valid values: `White` Or `Black`. `White`: specifies the ACL as a whitelist. Only requests from the IP addresses or CIDR blocks in the ACL are forwarded. Whitelists apply to scenarios where only specific IP addresses are allowed to access an application. Risks may occur if the whitelist is improperly set. After you set a whitelist for an Application Load Balancer (ALB) listener, only requests from IP addresses that are added to the whitelist are distributed by the listener. If the whitelist is enabled without IP addresses specified, the ALB listener does not forward requests. `Black`: All requests from the IP addresses or CIDR blocks in the ACL are denied. The blacklist is used to prevent specified IP addresses from accessing an application. If the blacklist is enabled but the corresponding ACL does not contain IP addresses, the ALB listener forwards all requests.

---

### `listeners-acl_config-acl_relations`

The acl_relations supports the following attributes:

* `acl_id` - (String) Snooping Binding of the Access Policy Group ID List.
* `status` - (String) The association status between the ACL and the listener.  Valid values: `Associating`, `Associated` Or `Dissociating`. `Associating`: The ACL is being associated with the listener. `Associated`: The ACL is associated with the listener. `Dissociating`: The ACL is being disassociated from the listener.

---

### `listeners-certificates`

The certificates supports the following attributes:

* `certificate_id` - (String) The ID of the Certificate.

---

### `listeners-default_actions`

The default_actions supports the following attributes:

* `forward_group_config` - The configuration of the forwarding rule action. This parameter is required if the Type parameter is set to FowardGroup.
* `type` - (String) Action Type. The value is set to ForwardGroup. It indicates that requests are forwarded to multiple vServer groups.

---

### `listeners-default_actions-forward_group_config`

The forward_group_config supports the following attributes:

* `server_group_tuples` - The destination server group to which requests are forwarded.

---

### `listeners-default_actions-forward_group_config-server_group_tuples`

The server_group_tuples supports the following attributes:

* `server_group_id` - (String) The ID of the destination server group to which requests are forwarded.

---

### `listeners-quic_config`

The quic_config supports the following attributes:

* `quic_listener_id` - (String) The ID of the QUIC listener to be associated. If QuicUpgradeEnabled is set to true, this parameter is required. Only HTTPS listeners support this parameter.
* `quic_upgrade_enabled` - (Bool) Indicates whether quic upgrade is enabled. Valid values: `true` and `false`. Default value: `false`.

---

### `listeners-xforwarded_for_config`

The xforwarded_for_config supports the following attributes:

* `xforwardedforclientcert_issuerdnalias` - (String) The Custom Header Field Names Only When `xforwardedforclientcert_issuerdnenabled`, Which Evaluates to True When the Entry into Force of.
* `xforwardedforclientcert_issuerdnenabled` - (Bool) Indicates Whether the `X-Forwarded-Clientcert-issuerdn` Header Field Is Used to Obtain Access to the Server Load Balancer Instance of the Client Certificate after the Manifests Are Signed, the Publisher Information.
* `xforwardedforclientcertclientverifyalias` - (String) The Custom Header Field Names Only When `xforwardedforclientcertclientverifyenabled` Has a Value of True, this Value Will Not Take Effect until.The name must be 1 to 40 characters in length, and can contain letters, hyphens (-), underscores (_), and digits.
* `xforwardedforclientcertclientverifyenabled` - (Bool) Indicates Whether the `X-Forwarded-Clientcert-clientverify` Header Field Is Used to Obtain Access to the Server Load Balancer Instance of the Client Certificate to Verify the Results.
* `xforwardedforclientcertfingerprintalias` - (String) The Custom Header Field Names Only When `xforwardedforclientcertfingerprintenabled`, Which Evaluates to True When the Entry into Force of.The name must be 1 to 40 characters in length, and can contain letters, hyphens (-), underscores (_), and digits.
* `xforwardedforclientcertfingerprintenabled` - (Bool) Indicates Whether the `X-Forwarded-Clientcert-fingerprint` Header Field Is Used to Obtain Access to the Server Load Balancer Instance of the Client Certificate Fingerprint Value.
* `xforwardedforclientcertsubjectdnalias` - (String) The name of the custom header. This parameter is valid only if `xforwardedforclientcertsubjectdnenabled` is set to true. The name must be 1 to 40 characters in length, and can contain letters, hyphens (-), underscores (_), and digits.
* `xforwardedforclientcertsubjectdnenabled` - (Bool) Specifies whether to use the `X-Forwarded-Clientcert-subjectdn` header field to obtain information about the owner of the ALB client certificate. Valid values: `true` and `false`. Default value: `false`.
* `xforwardedforclientsrcportenabled` - (Bool) Indicates Whether the X-Forwarded-Client-Port Header Field Is Used to Obtain Access to Server Load Balancer Instances to the Client, and Those of the Ports.
* `xforwardedforenabled` - (Bool) Indicates whether the X-Forwarded-For header field is used to obtain the real IP address of tqhe client. Valid values: `true` and `false`. Default value: `true`.
* `xforwardedforprotoenabled` - (Bool) Indicates Whether the X-Forwarded-Proto Header Field Is Used to Obtain the Server Load Balancer Instance Snooping Protocols.
* `xforwardedforslbidenabled` - (Bool) Indicates whether the SLB-ID header field is used to obtain the ID of the ALB instance. Valid values: `true` and `false`. Default value: `false`.
* `xforwardedforslbportenabled` - (Bool) Indicates Whether the X-Forwarded-Port Header Field Is Used to Obtain the Server Load Balancer Instance Listening Port.
