---
subcategory: "Private Zone"
layout: "alicloud"
page_title: "Alicloud: alicloud_pvtz_endpoints"
sidebar_current: "docs-alicloud-datasource-pvtz-endpoints"
description: |-
  Provides a list of Pvtz Endpoints to the user.
---

# alicloud_pvtz_endpoints

This data source provides the Pvtz Endpoints of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.143.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_pvtz_endpoints" "ids" {
  ids = ["example_id"]
}

output "pvtz_endpoint_id_1" {
  value = data.alicloud_pvtz_endpoints.ids.endpoints.0.id
}

data "alicloud_pvtz_endpoints" "nameRegex" {
  name_regex = "^my-Endpoint"
}

output "pvtz_endpoint_id_2" {
  value = data.alicloud_pvtz_endpoints.nameRegex.endpoints.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Endpoint IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Endpoint name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource. Valid values: `CHANGE_FAILED`, `EXCEPTION`, `FAILED`, `INIT`, `SUCCESS`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Endpoint names.
* `endpoints` - A list of Pvtz Endpoints.

---

### `endpoints`

The endpoints supports the following attributes:

* `create_time` - (String) The creation time of the resource.
* `endpoint_name` - (String) The name of the resource.
* `id` - (String) The ID of the Endpoint.
* `ip_configs` - The Ip Configs.
* `security_group_id` - (String) The ID of the Security Group.
* `status` - (String) The status of the resource. Valid values: `CHANGE_FAILED`, `CHANGE_INIT`, `EXCEPTION`, `FAILED`, `INIT`, `SUCCESS`.
* `vpc_id` - (String) The VPC ID.
* `vpc_name` - (String) The name of the VPC.
* `vpc_region_id` - (String) The Region of the VPC.

---

### `endpoints-ip_configs`

The ip_configs supports the following attributes:

* `ip` - (String) The IP address within the parameter range of the subnet mask.

  -> **NOTE:** It is recommended to use the IP address assigned by the system.
* `vswitch_id` - (String) The Vswitch id.
* `zone_id` - (String) The Zone ID.
* `cidr_block` - (String) The Subnet mask.
