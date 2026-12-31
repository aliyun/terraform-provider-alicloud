---
subcategory: "Network Load Balancer (NLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nlb_server_group"
description: |-
  Provides a Alicloud Network Load Balancer (NLB) Server Group resource.
---

# alicloud_nlb_server_group

Provides a Network Load Balancer (NLB) Server Group resource.

For information about Network Load Balancer (NLB) Server Group and how to use it, see [What is Server Group](https://www.alibabacloud.com/help/en/server-load-balancer/latest/createservergroup-nlb).

-> **NOTE:** Available since v1.186.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_nlb_server_group&exampleId=17064786-ee99-c7b2-1199-9e6b9966c75ef373983e&activeTab=example&spm=docs.r.nlb_server_group.0.17064786ee&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "tf-example"
}
data "alicloud_resource_manager_resource_groups" "default" {}
resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}
resource "alicloud_nlb_server_group" "default" {
  resource_group_id        = data.alicloud_resource_manager_resource_groups.default.ids.0
  server_group_name        = var.name
  server_group_type        = "Instance"
  vpc_id                   = alicloud_vpc.default.id
  scheduler                = "Wrr"
  protocol                 = "TCP"
  connection_drain_enabled = true
  connection_drain_timeout = 60
  address_ip_version       = "Ipv4"
  health_check {
    health_check_enabled         = true
    health_check_type            = "TCP"
    health_check_connect_port    = 0
    healthy_threshold            = 2
    unhealthy_threshold          = 2
    health_check_connect_timeout = 5
    health_check_interval        = 10
    http_check_method            = "GET"
    health_check_http_code       = ["http_2xx", "http_3xx", "http_4xx"]
  }
  tags = {
    Created = "TF",
    For     = "example",
  }
}
```

Add backend servers in batch

```terraform
variable "name" {
  default = "tf-example"
}
resource "alicloud_vpc" "example" {
  vpc_name   = var.name
  cidr_block = "172.16.0.0/12"
}
resource "alicloud_nlb_server_group" "example" {
  server_group_name        = var.name
  server_group_type        = "Ip"
  vpc_id                   = alicloud_vpc.example.id
  scheduler                = "Wrr"
  protocol                 = "TCP"
  connection_drain_enabled = true
  connection_drain_timeout = 10

  servers {
    server_id   = "172.16.0.1"
    server_type = "Ip"
    server_ip   = "172.16.0.1"
    port        = 80
    weight      = 100
  }

  servers {
    server_id   = "172.16.0.2"
    server_type = "Ip"
    server_ip   = "172.16.0.2"
    port        = 80
    description = "example"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_nlb_server_group&spm=docs.r.nlb_server_group.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `address_ip_version` - (Optional, ForceNew, Computed, String) The protocol version. Defaults to `Ipv4`. Valid values:

  - `Ipv4`: IPv4
  - `DualStack`: dual stack
* `ip_version_affinity_mode` - (Optional, Computed, String, Available since v1.295.0) The traffic scheduling policy for dual-stack server groups. Defaults to `NonAffinity`. Valid values:

  - `NonAffinity`: forwards requests to healthy backends regardless of IP version.
  - `Affinity`: IPv4 requests are forwarded only to IPv4 backends; IPv6 requests are forwarded only to IPv6 backends.

  -> **NOTE:** This parameter takes effect only when `address_ip_version` is set to `DualStack`.

* `any_port_enabled` - (Optional, ForceNew, Computed, Bool) Specifies whether to enable all-port forwarding. Defaults to `false`. Valid values:

  - `true`
  - `false`
* `connection_drain_enabled` - (Optional, Computed, Bool) Specifies whether to enable connection draining. This parameter conflicts with `connection_drain`. Defaults to `false`. Valid values:

  - `true`
  - `false`
* `connection_drain_timeout` - (Optional, Computed, Int) The timeout period of connection draining. Unit: seconds. Valid values: `10` to `3600`. For accounts not in the UID whitelist, the service accepts only the default range `0` to `900` seconds, so a value greater than `900` passes Provider validation but is rejected by the service at apply time; for accounts in the UID whitelist, the upper limit can be extended to `3600` seconds.
* `health_check` - (Optional, Computed, List) Health check configuration information. See [`health_check`](#health_check) below.
* `preserve_client_ip_enabled` - (Optional, Computed, Bool) Specifies whether to enable client IP preservation. Defaults to `false`. Valid values:

  - `true`
  - `false`
* `protocol` - (Optional, ForceNew, Computed, String) The protocol used to forward requests to the backend servers. Defaults to `TCP`. Valid values: `TCP`, `UDP`, `TCP_UDP`, `TCPSSL`.

  - `TCP`
  - `UDP`
  - `TCP_UDP`
* `resource_group_id` - (Optional, Computed, String) The ID of the new resource group.
You can log on to the [Resource Management console](https://resourcemanager.console.aliyun.com/resource-groups) to view resource group IDs.
* `scheduler` - (Optional, Computed, String) The scheduling algorithm. Valid values: `Wrr`, `Rr`, `Qch`, `Tch`, `Sch`, `Wlc`.

  - `Wrr`: The weighted round-robin algorithm is used. Backend servers with higher weights receive more requests than backend servers with lower weights. This is the default value.
  - `Rr`: The round-robin algorithm is used. Requests are forwarded to backend servers in sequence.
  - `Sch`: Source IP hashing is used. Requests from the same source IP address are forwarded to the same backend server.
  - `Tch`: Four-element hashing is used. It specifies consistent hashing that is based on four factors: source IP address, destination IP address, source port, and destination port. Requests that contain the same information based on the four factors are forwarded to the same backend server.
  - `Qch`: QUIC ID hashing. Requests that contain the same QUIC ID are forwarded to the same backend server.
* `server_group_name` - (Required, String) The new name of the server group.
The name must be 2 to 128 characters in length, and can contain letters, digits, periods (.), underscores (\_), and hyphens (-). The name must start with a letter.
* `server_group_type` - (Optional, ForceNew, Computed, String) The type of server group. Valid values:

  - `Instance`: allows you to add servers of the `Ecs`, `Eni`, or `Eci` type. This is the default value.
  - `Ip`: allows you to add servers by specifying IP addresses.
* `servers` - (Optional, Computed, Set, Available since v2.9.0) The backend servers that you want to add to the server group. See [`servers`](#servers) below.

  -> **NOTE:** Each `AddServersToServerGroup` call can add up to 200 servers. The provider automatically splits a larger set into multiple calls, and each update only adds, removes or updates the servers that differ from the current configuration.

  -> **NOTE:** `servers` is also Computed: when the configuration leaves the argument undeclared, the backend servers that already exist on the server group are kept and no removal is planned. The provider always reads the backend servers of the group with `ListServerGroupServers`, so using this resource requires the `nlb:ListServerGroupServers` permission. As soon as the argument is declared it takes full ownership of the backend servers: on the next apply, backend servers that exist on the group but are not present in the configuration are removed, and changes to `weight` or `description` are applied in place, without removing the backend server from the group. New backend servers are added before the old ones are removed, so a replacement that fails part-way (for example on a quota rejection) keeps the old backend servers attached. A `port` change (including a change to or from `0` when all-port forwarding is enabled) cannot be applied in place: the provider adds the backend server with the new port and then removes the old one. Clearing a `description` that is currently non-empty also cannot be applied in place: the provider removes and re-adds the backend server, so the old form is gone before the new one is added. Because `servers` is a block, an empty collection cannot be declared (`servers = []` is not valid HCL), so removing the last remaining `servers` block is equivalent to leaving the argument undeclared and keeps the existing backend servers; while at least one `servers` block is still declared, removing the other blocks removes those backend servers on the next apply, but an empty server group cannot be expressed with `servers` blocks. Destroying the resource directly deletes the server group: the backend servers it carries are deleted with it in one apply, and the provider does not unbind the backends first — the [DeleteServerGroup](https://www.alibabacloud.com/help/en/server-load-balancer/latest/deleteservergroup-nlb) API deletes a server group that still carries backend servers, as long as the group is not used by any listener. When the deletion fails with `ResourceInUse.ServerGroup`, the group is still referenced — most likely by a listener that forwards to it: the backend servers are kept, and the references to this server group (for example the `alicloud_nlb_listener` resources that use it as a target) must be removed before destroying it again. Do not manage the backend servers of the same server group with both `servers` and the `alicloud_nlb_server_group_server_attachment` resource, and use caution when the group also contains backend servers that are managed outside of Terraform.
* `tags` - (Optional, Map) Label.
* `vpc_id` - (Required, ForceNew, String) The ID of the virtual private cloud (VPC) to which the server group belongs.

  -> **NOTE:**  If `ServerGroupType` is set to `Instance`, only servers in the specified VPC can be added to the server group.

The following arguments will be discarded. Please use new fields as soon as possible:

* `connection_drain` - (Deprecated since v1.231.0, Bool). Field `connection_drain` has been deprecated from provider version 1.231.0. New field `connection_drain_enabled` instead.

---

### `health_check`

The health_check supports the following:

* `health_check_connect_port` - (Optional, Computed, Int) The port that you want to use for health checks on backend servers.
Valid values: `0` to `65535`.
Defaults to `0`. If you set the value to 0, the port of the backend server is used for health checks.
* `health_check_connect_timeout` - (Optional, Computed, Int) The maximum timeout period of a health check. Unit: seconds. Defaults to `5`. Valid values: `1` to `300`.
* `health_check_domain` - (Optional, Computed, String) The domain name that you want to use for health checks. Valid values:
  - `$SERVER_IP`: the private IP address of a backend server.
  - `domain`: a specified domain name. The domain name must be 1 to 80 characters in length, and can contain lowercase letters, digits, hyphens (-), and periods (.).

  -> **NOTE:**  This parameter takes effect only when `HealthCheckType` is set to `HTTP`.

* `health_check_enabled` - (Optional, Computed, Bool) Specifies whether to enable the health check feature. Defaults to `true`. Valid values:

  - `true`
  - `false`
* `health_check_exp` - (Optional, String, Available since v1.243.0) health check response character string. The value contains a maximum of 512 characters
* `health_check_http_code` - (Optional, Computed, List) The HTTP status codes to return for health checks. Separate multiple HTTP status codes with commas (,). Defaults to `http\_2xx`. Valid values: `http\_2xx`, `http\_3xx`, `http\_4xx`, and `http\_5xx`.

  -> **NOTE:**  This parameter takes effect only when `HealthCheckType` is set to `HTTP`.

* `health_check_interval` - (Optional, Computed, Int) The interval at which health checks are performed. Unit: seconds.
Valid values: `5` to `50`.
Defaults to `10`.
* `health_check_req` - (Optional, String, Available since v1.243.0) UDP healthy check request string, the value is a character string of 512 characters
* `health_check_type` - (Optional, Computed, String) The protocol that you want to use for health checks. Valid values: `HTTP`, `TCP`, `UDP`.
* `health_check_http_version` - (Optional, Computed, String, Available since v1.274.0) The HTTP protocol version for health checks. Defaults to `HTTP1.0`. Valid values: `HTTP1.0` and `HTTP1.1`.

  -> **NOTE:**  This parameter takes effect only when `HealthCheckType` is set to `HTTP`.

* `health_check_url` - (Optional, Computed, String) The path to which health check requests are sent.

The path must be 1 to 80 characters in length, and can contain only letters, digits, and the following special characters: `- / . % ? # & =`. It can also contain the following extended characters: `_ ; ~ ! ( ) * [ ] @ $ ^ : ' , +`. The path must start with a forward slash (/).

-> **NOTE:**  This parameter takes effect only when `HealthCheckType` is set to `HTTP`.

* `healthy_threshold` - (Optional, Computed, Int) The number of times that an unhealthy backend server must consecutively pass health checks before it is declared healthy. In this case, the health status changes from `fail` to `success`.
Valid values: `2` to `10`.
Defaults to `2`.
* `http_check_method` - (Optional, Computed, String) The HTTP method that is used for health checks. Defaults to `GET`. Valid values: `GET` and `HEAD`.

  -> **NOTE:**  This parameter takes effect only when `HealthCheckType` is set to `HTTP`.

* `unhealthy_threshold` - (Optional, Computed, Int) The number of times that a healthy backend server must consecutively fail health checks before it is declared unhealthy. In this case, the health status changes from `success` to `fail`.
Valid values: `2` to `10`.
Defaults to `2`.

---

### `servers`

The servers supports the following:

* `description` - (Optional, String) The description of the backend server.
The description must be 2 to 256 characters in length, and can contain letters, digits, Chinese characters, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (\_), and hyphens (-).
* `port` - (Optional, Computed, Int) The port used by the backend server. Valid values: `1` to `65535`, or `0` when the server group enables all-port forwarding.
If the server group does not enable all-port forwarding (`any_port_enabled` is not `true`), each `servers` entry must specify a port from `1` to `65535`. If `any_port_enabled` is `true`, each `servers` entry must leave the port unset or set it to `0`, and NLB forwards traffic to backend servers based on the ports of frontend requests.
* `server_id` - (Optional, String) The ID of the backend server. This parameter is required when the entry is used.

  - If `server_type` is set to `Ecs`, set this parameter to the ID of the ECS instance.
  - If `server_type` is set to `Eni`, set this parameter to the ID of the elastic network interface (ENI).
  - If `server_type` is set to `Eci`, set this parameter to the ID of the elastic container instance.
  - If `server_type` is set to `Ip`, set this parameter to an IP address within the CIDR block of the VPC specified by `vpc_id`.

* `server_ip` - (Optional, Computed, String) The IP address of the backend server. This parameter is required and must be within the CIDR block of the VPC if `server_type` is set to `Ip`. For `Ecs`, `Eni`, and `Eci` entries the value is derived from the server ID: the service resolves one of the resource's private IP addresses when the backend is added, and the provider only refreshes that value into the state.

  -> **NOTE:** For `Ecs`, `Eni`, and `Eci` entries, `server_ip` does not take part in the set identity of a `servers` entry: an entry that leaves `server_ip` unset keeps a stable plan even after the API returns the derived value, and changes limited to `server_ip` do not rebuild the entry. An `Eni` entry resolves to a single derived `server_ip`, so an ENI cannot be attached through several of its private IP addresses by declaring it more than once — to attach the ENI through another of its private IP addresses, declare that address as its own backend with `server_type = "Ip"` (only valid in an `Ip`-type server group), or manage the extra backend with the `alicloud_nlb_server_group_server_attachment` resource. For `Ip` entries, `server_ip` does take part in the set identity together with `server_id`, `server_type`, and `port`: two `Ip` entries that differ only in `server_ip` are two distinct backend servers, and a `server_ip` change rebuilds the backend server (it is removed and re-added). `port` also takes part in the identity for every entry, so a port change rebuilds the backend server (it is removed and re-added).
* `server_type` - (Optional, String) The type of the backend server. This parameter is required when the entry is used. Valid values: `Ecs`, `Eni`, `Eci`, and `Ip`.

  -> **NOTE:** If the server group is of the `Instance` type, only servers of the `Ecs`, `Eni`, or `Eci` type can be added. If the server group is of the `Ip` type, only servers of the `Ip` type can be added.

  -> **NOTE:** Each `servers` entry is validated before any API call is made: `server_id` and `server_type` are required, `server_ip` is required when `server_type` is `Ip`, `port` must be from `1` to `65535` when the server group does not enable all-port forwarding and unset (or `0`) when it does, and a non-empty `description` must be 2 to 256 characters in length. The entry must also match the `server_group_type`: an `Ip` server group only accepts `server_type = "Ip"` entries and an `Instance` server group only accepts `Ecs`, `Eni`, or `Eci` entries. The same backend server cannot be declared more than once: entries are identified by `server_id`, `server_type`, `server_ip` (for `Ip` entries), and `port`, and `weight` or `description` differences do not create a second backend. Invalid entries fail the plan instead of producing partial API changes. Values that are unknown at plan time (`(known after apply)`, for example an `any_port_enabled`, `port`, `server_id` or `server_type` resolved from another resource) do not take part in the plan-time validation: the same validation runs again at apply time with the final values, before any write call, so a configuration whose values are only known after apply is validated there.

* `status` - (Computed, String) The status of the backend server.
* `weight` - (Optional, Int) The weight of the backend server. Valid values: `0` to `100`.
Defaults to `100`. Backend servers with higher weights receive more requests than backend servers with lower weights.
* `zone_id` - (Computed, String) The ID of the zone where the backend server is deployed.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `region_id` - (String) The ID of the region where the NLB instance is deployed.
* `status` - (String) Server group status. Value:

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Server Group.
* `delete` - (Defaults to 5 mins) Used when delete the Server Group.
* `update` - (Defaults to 5 mins) Used when update the Server Group.

## Import

Network Load Balancer (NLB) Server Group can be imported using the id, e.g.

```shell
$ terraform import alicloud_nlb_server_group.example <id>
```
