---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_server_group_attachment"
description: |-
  Provides a Alicloud ALB Server Group Attachment resource.
---

# alicloud_alb_server_group_attachment

Provides a ALB Server Group Attachment resource. Attaches one backend server to an ALB server group and manages its weight and description in place.

For information about ALB Server Group Attachment and how to use it, see [AddServersToServerGroup](https://www.alibabacloud.com/help/en/slb/application-load-balancer/developer-reference/api-alb-2020-06-16-addserverstoservergroup), [UpdateServerGroupServersAttribute](https://www.alibabacloud.com/help/en/slb/application-load-balancer/developer-reference/api-alb-2020-06-16-updateservergroupserversattribute) and [RemoveServersFromServerGroup](https://www.alibabacloud.com/help/en/slb/application-load-balancer/developer-reference/api-alb-2020-06-16-removeserversfromservergroup).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** Each attachment manages exactly one backend server of one server group. The `servers` block of `alicloud_alb_server_group` manages the full set of backend servers of the group: on every update it removes the servers that dropped out of its configuration. Do not manage the same server group with both. Pick either the inline `servers` blocks of `alicloud_alb_server_group` or `alicloud_alb_server_group_attachment` resources, otherwise servers attached by the attachment resources are removed by the next `alicloud_alb_server_group` update, and servers described by the inline `servers` block are detached when the attachment is destroyed.

-> **NOTE:** When the server group is configured without inline `servers` blocks, its read still fills the attached servers into the `servers` attribute of the state, which makes the group show a diff on the next plan. When the group's backend servers are managed by `alicloud_alb_server_group_attachment` resources, add a `lifecycle` block with `ignore_changes = [servers]` to the `alicloud_alb_server_group` resource.

-> **NOTE:** The backend server identity — `server_group_id`, `server_id`, `server_type`, `server_ip`, `port` and `remote_ip_enabled` — cannot be changed in place. Changing any of them reattaches the server: the old backend server is detached and the new one is attached. Only `weight` and `description` update in place.

-> **NOTE:** When `server_type` is `Fc`, `server_ip`, `port` and `weight` must not be set: the server is attached by its ARN alone, `server_id` is the ARN of the function, and `server_ip` is read back from the server group, which reports no server IP for `Fc` backends. Configuring any of the three for `Fc` fails `terraform plan` with a validation error, before any write request can leave.

-> **NOTE:** `port` is required whenever `server_type` is not `Fc`. Leaving it out fails `terraform plan` with a validation error, before any write request can leave — in particular before an existing `Fc` binding switched to a non-`Fc` `server_type` without a `port` is detached.

-> **NOTE:** `remote_ip_enabled` takes effect only when `server_type` is `Ip`. For every other server type (`Ecs`, `Eni`, `Eci` and `Fc`) the server group always reports `remote_ip_enabled` as `false`, so setting it to `true` would never converge: every `terraform apply` would detach and reattach the backend server and every plan would ask for the replacement again. Setting `remote_ip_enabled` to `true` with a non-`Ip` `server_type` therefore fails `terraform plan` with a validation error, before any write request can leave. Leave it unset (or set it to `false`) for non-`Ip` backends.

-> **NOTE:** `description` cannot be cleared once set: the API rejects empty descriptions, so only non-empty updates are applied.

-> **NOTE:** Attaching a backend server requires the VPC of the server group to contain at least one available vSwitch: the add is rejected with `OperationDenied.NoAvailableVSwitch` otherwise, even for `Ip` backends whose address only needs to fall inside the VPC CIDR block.

## Example Usage

Basic Usage

Attach an IP address of a new VPC as a backend server of an IP-type server group:

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}

variable "name" {
  default = "tf_example"
}

data "alicloud_zones" "default" {
  available_resource_creation = "VSwitch"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "10.4.0.0/16"
}

resource "alicloud_vswitch" "default" {
  vswitch_name = var.name
  vpc_id       = alicloud_vpc.default.id
  cidr_block   = "10.4.0.0/24"
  zone_id      = data.alicloud_zones.default.zones.0.id
}

resource "alicloud_alb_server_group" "default" {
  server_group_name = var.name
  server_group_type = "Ip"
  vpc_id            = alicloud_vpc.default.id
  sticky_session_config {
    sticky_session_enabled = "false"
  }
  health_check_config {
    health_check_enabled = "false"
  }
  # The attachment below owns the group's backend servers.
  lifecycle {
    ignore_changes = [servers]
  }
}

resource "alicloud_alb_server_group_attachment" "default" {
  server_group_id = alicloud_alb_server_group.default.id
  server_type     = "Ip"
  # The add API requires the VPC to contain an available vSwitch, so the
  # backend IP is taken from the vSwitch's CIDR block. Referencing it also
  # orders the graph: the vSwitch is created before the attach and kept
  # alive until the detach.
  server_id         = cidrhost(alicloud_vswitch.default.cidr_block, 2)
  port              = 80
  weight            = 10
  description       = var.name
  remote_ip_enabled = false
}
```

## Argument Reference

The following arguments are supported:

* `server_group_id` - (Required, ForceNew, String) The ID of the ALB server group that the backend server is attached to.
* `server_id` - (Required, ForceNew, String) The ID of the backend server: an ECS instance ID, ENI ID, ECI instance ID, IP address or Function Compute ARN depending on `server_type`.
* `server_type` - (Required, ForceNew, String) The type of the backend server. Valid values: `Ecs`, `Eni`, `Eci`, `Ip` and `Fc`.
* `server_ip` - (Optional, ForceNew, String) The IP address of the backend server. Defaults to `server_id` when `server_type` is `Ip`. For the other types the value is read back from the server group after the server is attached. It must not be set when `server_type` is `Fc`: the server group reports no server IP for `Fc` backends, so a configured value could never be matched back and the attachment would drift out of management.
* `port` - (Optional, ForceNew, Int) The port that is used by the backend server. Valid values: `1` to `65535`. This argument is required when `server_type` is one of `Ecs`, `Eni`, `Eci` and `Ip` — leaving it out fails `terraform plan` — and must not be set when `server_type` is `Fc`.
* `weight` - (Optional, Computed, Int) The weight of the backend server. Valid values: `0` to `100`. Default value: `100`. If the value is set to `0`, no requests are forwarded to the server. It must not be set when `server_type` is `Fc`. Changing it updates the server in place, without detaching and reattaching.
* `description` - (Optional, Computed, String) The description of the backend server. The description must be 2 to 256 characters in length, and cannot start with `http://` or `https://`. Changing it updates the server in place, without detaching and reattaching. It cannot be cleared once set: removing it from the configuration keeps the current description.
* `remote_ip_enabled` - (Optional, ForceNew, Bool) Specifies whether remote IP preservation is enabled for the backend server. It takes effect only when `server_type` is `Ip`: for the other server types the server group always reports it as `false`, and setting it to `true` with a non-`Ip` `server_type` fails `terraform plan`. Changing it reattaches the server.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The resource ID in format `<server_group_id>_<server_id>_<server_ip>_<server_type>_<port>`. The `port` part is `0` for `Fc` backends.
* `status` - (String) The add state of the backend server: `Adding`, `Available`, `Configuring` or `Removing`. Create and update wait for the entry to settle before reporting, while a read reports the status the server group list returns at that moment.

## Timeouts

The [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) block allows you to specify timeouts for certain actions:

* `create` - (Defaults to 5 mins) Used when attach the server to the server group.
* `update` - (Defaults to 5 mins) Used when update the server in the server group.
* `delete` - (Defaults to 5 mins) Used when detach the server from the server group.

## Import

ALB Server Group Attachment can be imported using the id, e.g.

```shell
$ terraform import alicloud_alb_server_group_attachment.example <server_group_id>_<server_id>_<server_ip>_<server_type>_<port>
```

The `server_id` part may itself contain underscores — a Function Compute ARN names a function whose name is allowed to carry them. The ID is parsed anchored on the parts that cannot contain an underscore: the server group ID, and the trailing server IP, server type and port.
