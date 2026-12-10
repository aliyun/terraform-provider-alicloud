---
subcategory: "Network Load Balancer (NLB)"
layout: "alicloud"
page_title: "Alicloud: alicloud_nlb_server_groups"
sidebar_current: "docs-alicloud-datasource-nlb-server-groups"
description: |-
  Provides a list of Nlb Server Groups to the user.
---

# alicloud_nlb_server_groups

This data source provides the Nlb Server Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.186.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_nlb_server_groups" "ids" {}
output "nlb_server_group_id_1" {
  value = data.alicloud_nlb_server_groups.ids.groups.0.id
}

data "alicloud_nlb_server_groups" "nameRegex" {
  name_regex = "^my-ServerGroup"
}
output "nlb_server_group_id_2" {
  value = data.alicloud_nlb_server_groups.nameRegex.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Server Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Server Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String) The ID of the resource group to which the security group belongs.
* `server_group_names` - (Optional, List) The names of the server groups to be queried.
* `server_group_type` - (Optional, String) The type of the server group. Valid values: `Instance`, `Ip`.
* `status` - (Optional, String) The status of the resource. Valid values: `Available`, `Configuring`, `Creating`.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Server Group names.
* `groups` - A list of Nlb Server Groups.

---

### `groups`

The groups supports the following attributes:

* `address_ip_version` - (String) The protocol version.
* `ip_version_affinity_mode` - (String, Available since v1.295.0) The traffic scheduling policy for dual-stack server groups.
* `connection_drain` - (Bool) Indicates whether connection draining is enabled.
* `connection_drain_timeout` - (Int) The timeout period of connection draining. Unit: seconds.
* `health_check` - The configurations of health checks.
* `protocol` - (String) The protocol used to forward requests to the backend servers.
* `related_load_balancer_ids` - (List) The NLB instance.
* `scheduler` - (String) The routing algorithm.
* `server_count` - (Int) The number of server groups associated with the NLB instance.
* `server_group_name` - (String) The name of the server group.
* `server_group_type` - (String) The type of the server group.
* `status` - (String) The status of the server group.
* `id` - (String) The ID of the Server Group.
* `vpc_id` - (String) The ID of the VPC to which the server group belongs.
* `preserve_client_ip_enabled` - (Bool) Indicates whether client address retention is enabled.
* `resource_group_id` - (String) The ID of the resource group to which the security group belongs.
* `tags` - (Map) A mapping of tags to assign to the resource.

---

### `groups-health_check`

The health_check supports the following attributes:

* `health_check_interval` - (Int) The interval between two consecutive health checks.
* `health_check_type` - (String) The protocol that is used for health checks.
* `health_check_http_version` - (String, Available since v1.274.0) The HTTP protocol version for health checks.
* `healthy_threshold` - (Int) The number of times that an unhealthy backend server must consecutively pass health checks before it is declared healthy.
* `unhealthy_threshold` - (Int) The number of times that a healthy backend server must consecutively fail health checks before it is declared unhealthy.
* `health_check_http_code` - (List) The HTTP status codes returned for health checks.
* `health_check_url` - (String) The path to which health check requests are sent.
* `health_check_connect_port` - (Int) The backend port that is used for health checks.
* `health_check_connect_timeout` - (Int) The maximum timeout period of a health check response.
* `health_check_domain` - (String) The domain name that is used for health checks.
* `health_check_enabled` - (Bool) Specifies whether to enable health checks.
* `http_check_method` - (String) The HTTP method that is used for health checks.
