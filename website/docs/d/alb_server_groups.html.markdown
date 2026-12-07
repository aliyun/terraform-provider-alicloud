---
subcategory: "Application Load Balancer (ALB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_alb_server_groups"
sidebar_current: "docs-alicloud-datasource-alb-server-groups"
description: |-
  Provides a list of Alb Server Groups to the user.
---

# alicloud_alb_server_groups

This data source provides the Alb Server Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.131.0.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "terraform-example"
}

resource "alicloud_vpc" "default" {
  vpc_name   = var.name
  cidr_block = "192.168.0.0/16"
}

resource "alicloud_alb_server_group" "default" {
  protocol          = "HTTP"
  vpc_id            = alicloud_vpc.default.id
  server_group_name = var.name
  health_check_config {
    health_check_enabled = "false"
  }
  sticky_session_config {
    sticky_session_enabled = "false"
  }
}

data "alicloud_alb_server_groups" "ids" {
  ids = [alicloud_alb_server_group.default.id]
}

output "alb_server_group_id_0" {
  value = data.alicloud_alb_server_groups.ids.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Server Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Server Group name.
* `server_group_name` - (Optional, String) The names of the Server Group.
* `vpc_id` - (Optional, String) The ID of the virtual private cloud (VPC).
* `resource_group_id` - (Optional, String) The ID of the resource group.
* `status` - (Optional, String) The status of the Server Group. Valid values: `Available`, `Configuring`, `Provisioning`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `server_group_ids` - (Optional, List) The server group IDs.
* `enable_details` - (Optional, Bool) Whether to query the detailed list of resource attributes. Default value: `false`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Server Group names.
* `groups` - A list of Server Groups.

---

### `groups`

The groups supports the following attributes:

* `id` - (String) The ID of the Server Group.
* `server_group_id` - (String) The ID of the Server Group.
* `server_group_name` - (String) The name of the Server Group.
* `vpc_id` - (String) The ID of the VPC.
* `protocol` - (String) The backend protocol.
* `scheduler` - (String) The scheduling algorithm.
* `status` - (String) The status of the Server Group.
* `tags` - (Map) The tags of the resource.

  -> **NOTE:** `tags` takes effect only if `enable_details` is set to `true`.
* `sticky_session_config` - The configuration of the sticky session.

  -> **NOTE:** `sticky_session_config` takes effect only if `enable_details` is set to `true`.

* `servers` - The backend server.

  -> **NOTE:** `servers` takes effect only if `enable_details` is set to `true`.

* `health_check_config` - The configuration of health checks.

  -> **NOTE:** `health_check_config` takes effect only if `enable_details` is set to `true`.

---

### `groups-sticky_session_config`

The sticky_session_config supports the following attributes:

* `cookie` - (String) the cookie that is configured on the server.
* `cookie_timeout` - (Int) The timeout period of a cookie. The timeout period of a cookie.
* `sticky_session_enabled` - (Bool) Indicates whether sticky session is enabled.
* `sticky_session_type` - (String) The method that is used to handle a cookie.

---

### `groups-servers`

The servers supports the following attributes:

* `server_type` - (String) The type of the server. The type of the server.
* `status` - (String) The status of the server.
* `weight` - (Int) The weight of the server.
* `description` - (String) The description of the server.
* `port` - (Int) The port that is used by the server.
* `server_id` - (String) The ID of the ECS instance, ENI instance or ECI instance.
* `server_ip` - (String) The IP address of the ENI instance when it is in the inclusive ENI mode.

---

### `groups-health_check_config`

The health_check_config supports the following attributes:

* `unhealthy_threshold` - (Int) The number of consecutive health checks that a healthy backend server must consecutively fail before it is declared unhealthy. In this case, the health check state is changed from success to fail.
* `health_check_codes` - (List) The status code for a successful health check. Multiple status codes can be specified as a list.
* `health_check_path` - (String) The forwarding rule path of health checks.
* `healthy_threshold` - (Int) The number of health checks that an unhealthy backend server must pass consecutively before it is declared healthy. In this case, the health check state is changed from fail to success.
* `health_check_http_version` - (String) HTTP protocol version.
* `health_check_interval` - (Int) The time interval between two consecutive health checks.
* `health_check_method` - (String) Health check method.
* `health_check_protocol` - (String) Health check protocol.
* `health_check_timeout` - (Int) The timeout period of a health check response. If a backend Elastic Compute Service (ECS) instance does not send an expected response within the specified period of time, the ECS instance is considered unhealthy.
* `health_check_connect_port` - (Int) The port of the backend server that is used for health checks.
* `health_check_enabled` - (Bool) Indicates whether health checks are enabled.
* `health_check_host` - (String) The domain name that is used for health checks.
