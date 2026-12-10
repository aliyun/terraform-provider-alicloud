---
subcategory: "Database Gateway"
layout: "alicloud"
page_title: "Alicloud: alicloud_database_gateway_gateways"
sidebar_current: "docs-alicloud-datasource-database-gateway-gateways"
description: |-
  Provides a list of Database Gateway Gateways to the user.
---

# alicloud_database_gateway_gateways

This data source provides the Database Gateway Gateways of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_database_gateway_gateways" "ids" {
  ids = ["example_id"]
}
output "database_gateway_gateway_id_1" {
  value = data.alicloud_database_gateway_gateways.ids.gateways.0.id
}

data "alicloud_database_gateway_gateways" "nameRegex" {
  name_regex = "^my-Gateway"
}
output "database_gateway_gateway_id_2" {
  value = data.alicloud_database_gateway_gateways.nameRegex.gateways.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Gateway IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Gateway name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `search_key` - (Optional, String) The search key.
* `status` - (Optional, String) The status of gateway. Valid values: `EXCEPTION`, `NEW`, `RUNNING`, `STOPPED`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Gateway names.
* `gateways` - A list of Database Gateway Gateways. Each element contains the following attributes:

---

### `gateways`

The gateways supports the following attributes:

* `create_time` - (String) The creation time of Gateway.
* `gateway_desc` - (String) The description of Gateway.
* `gateway_instances` - Gateway instance List.
* `gateway_name` - (String) The name of the Gateway.
* `hosts` - (String) A host of information.
* `id` - (String) The ID of Gateway.
* `modified_time` - (String) The Modify time of Gateway.
* `parent_id` - (String) The parent node Id of Gateway.
* `status` - (String) The status of gateway. Valid values: `EXCEPTION`, `NEW`, `RUNNING`, `STOPPED`.
* `user_id` - (String) The user's id.

---

### `gateways-gateway_instances`

The gateway_instances supports the following attributes:

* `current_version` - (String) The version of Gateway instance.
* `local_ip` - (String) The Local IP ADDRESS of Gateway instance.
* `output_ip` - (String) The host of Gateway instance.
* `connect_endpoint_type` - (String) The connection type of Gateway instance.
* `current_daemon_version` - (String) The process of version number of Gateway instance.
* `end_point` - (String) The endpoint address of Gateway instance.
* `gateway_instance_id` - (String) The id of Gateway instance.
* `gateway_instance_status` - (String) The status of Gateway instance. Valid values: `EXCEPTION`, `NEW`, `RUNNING`, `STOPPED`.
* `last_update_time` - (String) The last Updated time stamp of Gateway instance.
* `message` - (String) The prompt information of Gateway instance.
