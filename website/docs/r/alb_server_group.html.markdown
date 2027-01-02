---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_server_group"
description: |-
  Provides a Alicloud Application Load Balancer (ALB) Server Group resource.
---

# alicloud_alb_server_group

Provides a Application Load Balancer (ALB) Server Group resource.

For information about Application Load Balancer (ALB) Server Group and how to use it, see [What is Server Group](https://www.alibabacloud.com/help/en/slb/application-load-balancer/developer-reference/api-alb-2020-06-16-createservergroup).

-> **NOTE:** Available since v1.131.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_alb_server_group&exampleId=b90e8c32-455e-254a-a908-adb3d68538ff301b884c&activeTab=example&spm=docs.r.alb_server_group.0.b90e8c3245&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

data "alicloud_resource_manager_resource_groups" "example" {
}

resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_alb_server_group" "example" {
  protocol          = "HTTP"
  vpc_id            = alicloud_vpc.example.id
  server_group_name = var.name
  resource_group_id = data.alicloud_resource_manager_resource_groups.example.groups.0.id
  sticky_session_config {
    sticky_session_enabled = true
    cookie                 = "tf-example"
    sticky_session_type    = "Server"
  }
  health_check_config {
    health_check_connect_port = "46325"
    health_check_enabled      = true
    health_check_host         = "tf-example.com"
    health_check_codes        = ["http_2xx", "http_3xx", "http_4xx"]
    health_check_http_version = "HTTP1.1"
    health_check_interval     = "2"
    health_check_method       = "HEAD"
    health_check_path         = "/tf-example"
    health_check_protocol     = "HTTP"
    health_check_timeout      = 5
    healthy_threshold         = 3
    unhealthy_threshold       = 3
  }
  tags = {
    Created = "TF"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_alb_server_group&spm=docs.r.alb_server_group.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `connection_drain_config` - (Optional, Computed, List, Available since v1.242.0) Elegant interrupt configuration. See [`connection_drain_config`](#connection_drain_config) below.
* `cross_zone_enabled` - (Optional, Computed, Bool, Available since v1.242.0) Indicates whether cross-zone load balancing is enabled for the server group. Defaults to `true`. Valid values:
  - `true`
  - `false`

  -> **NOTE:**

  - Basic ALB instances do not support server groups that have cross-zone load balancing disabled. Only Standard and WAF-enabled ALB instances support server groups that have cross-zone load balancing.

  - Cross-zone load balancing can be disabled for server groups of the server and IP type, but not for server groups of the Function Compute type.

  - When cross-zone load balancing is disabled, session persistence cannot be enabled.
* `dry_run` - (Optional, Bool, Available since v1.243.0) Whether to PreCheck only this request. Defaults to `false`. Valid values:
  - `true`: Send a check request.
  - `false`: Send a normal request.
* `health_check_config` - (Required, List) The configuration of health checks See [`health_check_config`](#health_check_config) below.
* `health_check_template_id` - (Optional, String, Available since v1.242.0) The ID of the resource group to which you want to transfer the cloud resource.

  -> **NOTE:**   You can use resource groups to manage resources within your Alibaba Cloud account by group. This helps you resolve issues such as resource grouping and permission management for your Alibaba Cloud account. For more information, see [What is resource management?](https://www.alibabacloud.com/help/en/doc-detail/94475.html)

* `ip_version_affinity_mode` - (Optional, Computed, String, Available since v2.9.0) The IP version affinity mode for the server group. Defaults to `NonAffinity`. Valid values:
  - `NonAffinity`: No affinity.
  - `Affinity`: Affinity mode.

  -> **NOTE:** This parameter takes effect only when `ipv6_enabled` is set to `true`. When IPv6 is disabled, the configured affinity value is retained but inactive; it takes effect again when IPv6 is re-enabled. Creating a server group with `ip_version_affinity_mode` explicitly set while `ipv6_enabled` is not `true`, or changing `ip_version_affinity_mode` while `ipv6_enabled` is `false`, is rejected (`Mismatch.IpVersionAffinityModeAndIpv6Enabled`); the provider reports this error before sending the request. Keeping an already configured affinity value while disabling IPv6 is allowed, including when the value is explicitly configured. An `ipv6_enabled` expression that is unknown at plan time is verified during apply.

  -> **NOTE:** `NonAffinity` is the service-side default for a new server group. Because this attribute is `Computed`, removing `ip_version_affinity_mode` from an existing configuration retains the current value. To change the mode, configure the desired value while `ipv6_enabled` is `true`; explicitly setting it on a new server group whose `ipv6_enabled` is not `true` is rejected.

  -> **NOTE:** `vpc_id`, `protocol`, and `server_group_type` replace the server group. When one of these changes plans a replacement, configuring `ip_version_affinity_mode` requires `ipv6_enabled` to be explicitly set to `true` in the configuration (`Mismatch.IpVersionAffinityModeAndIpv6Enabled`), before the existing server group is destroyed; otherwise set `ipv6_enabled = true` before replacing or omit `ip_version_affinity_mode`. Because this attribute is `Computed`, omitting `ip_version_affinity_mode` is not treated as configured on replacement: the new server group is created with the service default `NonAffinity`, while retaining the current value applies to in-place updates only. A forced replacement such as `terraform apply -replace` or a tainted resource is planned without the prior state, so the same configuration rule applies; if `ipv6_enabled` is an unknown expression at plan time, set `ipv6_enabled = true` explicitly before replacing, because a forced replacement whose unknown `ipv6_enabled` resolves to `false` during apply is rejected during apply.
* `ipv6_enabled` - (Optional, Computed, Bool, Available since v1.243.0) Specifies whether the Application Load Balancer (ALB) instance supports IPv6 when it forwards requests to the backend server group. Defaults to `false`. Valid values:
  - `false`: IPv6 is not supported. An IPv4 server group supports only IPv4 backend servers.
  - `true`: Dual-stack. Both IPv4 and IPv6 backend servers can be added.

  -> **NOTE:** You can update `ipv6_enabled` on an existing server group. Setting it to `false` is rejected while the server group contains IPv6 backend servers; when the same configuration also removes those IPv6 backend servers and they can be identified as IPv6 from the current state, the provider removes them first and then disables IPv6. If the removed backends cannot be identified as IPv6, the attribute update is sent first and may be rejected by the service.

  -> **NOTE:** Because this attribute is `Computed`, removing `ipv6_enabled` from an existing configuration retains the current value (for example, an explicitly configured `ip_version_affinity_mode` remains valid while the retained value is `true`). To disable IPv6, explicitly set `ipv6_enabled` to `false`.
* `protocol` - (Optional, ForceNew, Computed, String) The backend protocol. Valid values:

  - `HTTP`: allows you to associate an HTTPS, HTTP, or QUIC listener with the server group. This is the default value.

  - `HTTPS`: allows you to associate HTTPS listeners with backend servers.

  - `GRPC`: allows you to associate an HTTPS or QUIC listener with the server group.

  -> **NOTE:**   You do not need to specify a backend protocol if you set `ServerGroupType` to `Fc`.

* `resource_group_id` - (Optional, Computed, String) Elegant interrupt configuration.
* `scheduler` - (Optional, Computed, String) The scheduling algorithm. Defaults to `Wrr`. Valid values: `Wrr`, `Wlc`, `Sch`, `Uch`.

  - `Wrr`: The weighted round-robin algorithm is used. Backend servers that have higher weights receive more requests than those that have lower weights.

  - `Wlc`: The weighted least connections algorithm is used. Requests are distributed based on the weights and the number of connections to backend servers. If two backend servers have the same weight, the backend server that has fewer connections is expected to receive more requests.

  - `Sch`: The consistent hashing algorithm is used. Requests from the same source IP address are distributed to the same backend server.

  -> **NOTE:**  This parameter takes effect when the `ServerGroupType` parameter is set to `Instance` or `Ip`.

* `server_group_name` - (Required, String) The name of the server group. The name must be 2 to 128 characters in length, and can contain letters, digits, periods (.), underscores (\_), and hyphens (-). The name must start with a letter.
* `server_group_type` - (Optional, ForceNew, Computed, String, Available since v1.193.0) The type of server group. Defaults to `Instance`. Valid values:

  - `Instance`: allows you to add servers by specifying `Ecs`, `Eni`, or `Eci`.
  - `Ip`: allows you to add servers by specifying IP addresses.
  - `Fc`: allows you to add servers by specifying functions of Function Compute.
* `servers` - (Optional, Set) List of servers. See [`servers`](#servers) below.
* `service_name` - (Optional, Computed, String, Available since v1.243.0) Only applicable to the ALB Ingress scenario, indicating the K8s Service name corresponding to the server group.

  -> **NOTE:** ALB ignores an empty `ServiceName` in `UpdateServerGroupAttribute`. Because this attribute is `Computed`, removing `service_name` from an existing configuration retains the current value; configure a new non-empty value to change it. An explicit `service_name = ""` is rejected during planning.
* `slow_start_config` - (Optional, Computed, List, Available since v1.242.0) Slow start configuration. See [`slow_start_config`](#slow_start_config) below.
* `sticky_session_config` - (Optional, Computed, List) The configuration of the session persistence. See [`sticky_session_config`](#sticky_session_config) below.

  -> **NOTE:**  This parameter takes effect when the `server_group_type` parameter is set to `Instance` or `Ip`. When the server group is created without this block, the Provider sends `StickySessionEnabled = false`. Because this attribute is `Computed`, removing the block from an existing configuration keeps the current value; set `sticky_session_enabled = false` to disable session persistence explicitly.
* `tags` - (Optional, Map) The creation time of the resource
* `uch_config` - (Optional, List, Available since v1.242.0) Url consistency hash parameter configuration See [`uch_config`](#uch_config) below.
* `upstream_keepalive_enabled` - (Optional, Bool, Available since v1.242.0) Specifies whether to enable persistent TCP connections.
* `vpc_id` - (Optional, ForceNew, String) The ID of the virtual private cloud (VPC). You can add only servers that are deployed in the specified VPC to the server group.

  -> **NOTE:**   This parameter takes effect when the `ServerGroupType` parameter is set to `Instance` or `Ip`.

---

### `connection_drain_config`

The connection_drain_config supports the following:

* `connection_drain_enabled` - (Optional, Computed, Bool, Available since v1.242.0) Specifies whether to enable connection draining. Defaults to `false`. Valid values:

  - `true`
  - `false`
* `connection_drain_timeout` - (Optional, Computed, Int, Available since v1.242.0) The timeout period of connection draining.

  Valid values: `0` to `900`.

  Defaults to `300`.

---

### `health_check_config`

The health_check_config supports the following:

* `health_check_codes` - (Optional, Computed, List) The status code for a successful health check
* `health_check_connect_port` - (Optional, Computed, Int) The backend port that is used for health checks.

  Valid values: `0` to `65535`.

  If you set the value to `0`, the backend port is used for health checks.

  -> **NOTE:**   This parameter takes effect only if you set `HealthCheckEnabled` to `true`.

* `health_check_enabled` - (Required, Bool) Specifies whether to enable the health check feature. Valid values:

  - `true`

  - `false`

  -> **NOTE:**   If the `ServerGroupType` parameter is set to `Instance` or `Ip`, the health check feature is enabled by default. If the `ServerGroupType` parameter is set to `Fc`, the health check feature is disabled by default.

* `health_check_host` - (Optional, Computed, String) The domain name that is used for health checks. Defaults to `Backend Server Internal IP`.

  - `Backend Server Internal IP`: Use the internal IP address of backend servers as the health check domain name.

  - `Custom Domain Name`: Enter a domain name.

    * The domain name must be 1 to 80 characters in length.
    * The domain name can contain lowercase letters, digits, hyphens (-), and periods (.).
    * The domain name must contain at least one period (.) but cannot start or end with a period (.).
    * The rightmost domain label of the domain name can contain only letters, and cannot contain digits or hyphens (-).
    * The domain name cannot start or end with a hyphen (-).

  -> **NOTE:**   This parameter takes effect only if `HealthCheckProtocol` is set to `HTTP`, `HTTPS`, or `gRPC`.

* `health_check_http_version` - (Optional, Computed, String) The HTTP version that is used for health checks. Valid values:

  - `HTTP1.0`

  - `HTTP1.1`

  -> **NOTE:**   This parameter takes effect only if you set `HealthCheckEnabled` to true and `HealthCheckProtocol` to `HTTP` or `HTTPS`.

* `health_check_interval` - (Optional, Computed, Int) The interval at which health checks are performed. Unit: seconds.

  Valid values: `1` to `50`.

  -> **NOTE:**   This parameter takes effect only if you set `HealthCheckEnabled` to `true`.

* `health_check_method` - (Optional, Computed, String) The HTTP method that is used for health checks. Valid values:

  - `GET`: If the length of a response exceeds 8 KB, the response is truncated. However, the health check result is not affected.

  - `POST`: gRPC health checks use the POST method by default.

  - `HEAD`: HTTP and HTTPS health checks use the HEAD method by default.

  -> **NOTE:**   This parameter takes effect only if you set `HealthCheckEnabled` to true and `HealthCheckProtocol` to `HTTP`, `HTTPS`, or `gRPC`.

* `health_check_path` - (Optional, Computed, String) The URL that is used for health checks.

  The URL must be 1 to 80 characters in length, and can contain letters, digits, and the following special characters: `- / . % ? # & =`. It can also contain the following extended characters: `_ ; ~ ! ( ) * [ ] @ $ ^ : ' , +`. The URL must start with a forward slash (`/`).

  -> **NOTE:**   This parameter takes effect only if you set `HealthCheckEnabled` to `true` and `HealthCheckProtocol` to `HTTP` or `HTTPS`.

* `health_check_protocol` - (Optional, Computed, String) The protocol that is used for health checks. Valid values:

  - `HTTP`: HTTP health checks simulate browser behaviors by sending HEAD or GET requests to probe the availability of backend servers.
  - `HTTPS`: HTTPS health checks simulate browser behaviors by sending HEAD or GET requests to probe the availability of backend servers. HTTPS provides higher security than HTTP because HTTPS supports data encryption.
  - `TCP`: TCP health checks send TCP SYN packets to a backend server to probe the availability of backend servers.
  - `gRPC`: gRPC health checks send POST or GET requests to a backend server to check whether the backend server is healthy.
* `health_check_timeout` - (Optional, Computed, Int) The timeout period of a health check response. If a backend ECS instance does not respond within the specified timeout period, the ECS instance fails the health check. Unit: seconds.

  Valid values: `1` to `300`.

  -> **NOTE:**   This parameter takes effect only if you set `HealthCheckEnabled` to `true`.

* `healthy_threshold` - (Optional, Computed, Int) The number of times that an unhealthy backend server must consecutively pass health checks before it is declared healthy. In this case, the health check status of the backend server changes from `fail` to `success`.

  Valid values: `2` to `10`.

  Defaults to `3`.
* `unhealthy_threshold` - (Optional, Computed, Int) The number of times that a healthy backend server must consecutively fail health checks before it is declared unhealthy. In this case, the health check status of the backend server changes from `success` to `fail`.

  Valid values: `2` to `10`.

  Defaults to `3`.

---

### `servers`

The servers supports the following:

* `description` - (Optional, String) The description of the backend server. The description must be 2 to 256 characters in length, and cannot start with http:// or https://.
* `port` - (Optional, Int) The port that is used by the backend server. Valid values: `1` to `65535`. You can specify at most 200 servers in each call.

  -> **NOTE:**   This parameter is required if you set `ServerType` to `Ecs`, `Eni`, `Eci`, or `Ip`. You do not need to set this parameter if `ServerType` is set to `Fc`.

* `remote_ip_enabled` - (Optional, Computed, Bool, Available since v1.194.0) Specifies whether to enable the remote IP feature. You can specify at most 200 servers in each call. Default values:

  - `true`: enables the feature.

  - `false`: disables the feature.

  -> **NOTE:**   This parameter takes effect only when `ServerType` is set to `Ip`.

* `server_id` - (Required, String) The ID of the backend server. You can specify at most 200 servers in each call.

  - If the server group is of the `Instance` type, set ServerId to the ID of a resource of the `Ecs`, `Eni`, or `Eci` type.

  - If the server group is of the `Ip` type, set ServerId to IP addresses.

  -> **NOTE:**   You cannot perform this operation on a server group of the Function Compute type. You can call the [ListServerGroups](https://www.alibabacloud.com/help/en/doc-detail/213627.html) operation to query the type of server groups.

* `server_ip` - (Optional, Computed, String) The IP address of the backend server. You can specify at most 200 servers in each call.

  -> **NOTE:**   You do not need to set this parameter if you set `ServerType` to `Fc`.

* `server_type` - (Required, String, Available since v1.194.0) The type of the backend server. You can specify at most 200 servers in each call. Default values:

  - `Ecs`: Elastic Compute Service (ECS) instance
  - `Eni`: elastic network interface (ENI)
  - `Eci`: elastic container instance
  - `Ip`: IP address
  - `Fc`: Function Compute
* `weight` - (Optional, Computed, Int) The weight of the backend server. Defaults to `0`. Valid values: `0` to `100`. If the value is set to `0`, no requests are forwarded to the server. You can specify at most 200 servers in each call.

  -> **NOTE:**   Defaults to `0`. We strongly recommend specifying this parameter.

  -> **NOTE:**   You do not need to set this parameter if you set `ServerType` to `Fc`.

---

### `slow_start_config`

The slow_start_config supports the following:

* `slow_start_duration` - (Optional, Computed, Int, Available since v1.242.0) The duration of a slow start.

  Valid values: `30` to `900`.

  Defaults to `30`.
* `slow_start_enabled` - (Optional, Computed, Bool, Available since v1.242.0) Indicates whether slow starts are enabled. Valid values:

  - `true`
  - `false`

  -> **NOTE:** When `slow_start_config` changes, `slow_start_enabled` can be `true` only when `scheduler` is `Wrr`. Other combinations are rejected before any backend server changes; unrelated updates do not revalidate existing settings.

---

### `sticky_session_config`

The sticky_session_config supports the following:

* `cookie` - (Optional, Computed, String) The cookie to be configured on the server.

  The cookie must be 1 to 200 characters in length and can contain only ASCII characters and digits. It cannot contain commas (,), semicolons (;), or space characters. It cannot start with a dollar sign ($).

  -> **NOTE:**  This parameter takes effect when the `StickySessionEnabled` parameter is set to `true` and the `StickySessionType` parameter is set to `Server`.

* `cookie_timeout` - (Optional, Computed, Int) The maximum amount of time to wait before the session cookie expires. Unit: seconds.

  Valid values: `1` to `86400`.

  Defaults to `1000`.

  -> **NOTE:**   This parameter takes effect only when `StickySessionEnabled` is set to `true` and `StickySessionType` is set to `Insert`.

* `sticky_session_enabled` - (Optional, Bool) Specifies whether to enable session persistence. Valid values:

  - `true`

  - `false`

  -> **NOTE:**   This parameter takes effect when the `ServerGroupType` parameter is set to `Instance` or `Ip`. When the server group is created without `sticky_session_config`, it defaults to `false`.

* `sticky_session_type` - (Optional, Computed, String) The method that is used to handle a cookie. Valid values:

  - `Insert`: inserts a cookie.

  ALB inserts a cookie (SERVERID) into the first HTTP or HTTPS response packet that is sent to a client. The next request from the client contains this cookie and the listener forwards this request to the recorded backend server.

  - `Server`: rewrites a cookie.

  When ALB detects a user-defined cookie, it overwrites the original cookie with the user-defined cookie. Subsequent requests to ALB carry this user-defined cookie, and ALB determines the destination servers of the requests based on the cookies.

  -> **NOTE:**  This parameter takes effect when the `StickySessionEnabled` parameter is set to `true` for the server group.

---

### `uch_config`

The uch_config supports the following:

* `type` - (Optional, String, Available since v1.242.0) The parameter type. Only QueryString can be filled. Valid values: `QueryString`.
* `value` - (Optional, String, Available since v1.242.0) Consistency hash parameter value

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource
* `servers` - List of servers.
* `status` - (String) The status of the resource

---

### `servers`

The servers supports the following attributes:

* `server_group_id` - (String) The ID of the server group.
* `status` - (String) The addition status of the backend server. Value:

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Server Group.
* `delete` - (Defaults to 5 mins) Used when delete the Server Group.
* `update` - (Defaults to 5 mins) Used when update the Server Group.

## Import

Application Load Balancer (ALB) Server Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_alb_server_group.example <id>
```
