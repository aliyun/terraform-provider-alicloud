---
subcategory: "VPC"
layout: "alicloud"
page_title: "Alicloud: alicloud_route_tables"
sidebar_current: "docs-alicloud-datasource-route-tables"
description: |-
    Provides a list of Route Tables owned by an Alibaba Cloud account.
---

# alicloud_route_tables

This data source provides a list of Route Tables owned by an Alibaba Cloud account.

-> **NOTE:** Available since v1.36.0.

## Example Usage

```terraform
variable "name" {
  default = "route-tables-datasource-example-name"
}

resource "alicloud_vpc" "foo" {
  cidr_block = "172.16.0.0/12"
  vpc_name   = var.name
}

resource "alicloud_route_table" "foo" {
  vpc_id           = alicloud_vpc.foo.id
  route_table_name = var.name
  description      = var.name
}

data "alicloud_route_tables" "foo" {
  ids              = ["${alicloud_route_table.foo.id}"]
  route_table_type = "Custom"
}

output "route_table_ids" {
  value = data.alicloud_route_tables.foo.ids
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Route Tables IDs.
* `name_regex` - (Optional, String) A regex string to filter route tables by name.
* `vpc_id` - (Optional, String) Vpc id of the route table.
* `tags` - (Optional, Map, Available in v1.55.3+) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_group_id` - (Optional, String, Available in 1.60.0+) The Id of resource group which route tables belongs.
* `route_table_name` - (Optional, String, Available in 1.119.1+) The route table name.
* `route_table_type` - (Optional, String, Available since v1.230.0) The route table type. Valid values: `System`, `Custom`.
* `router_id` - (Optional, String, Available in 1.119.1+) The router ID.
* `router_type` - (Optional, String, Available in 1.119.1+) The route type of route table. Valid values: `VRouter` and `VBR`.
* `status` - (Optional, String, Available in 1.119.1+) The status of resource. Valid values: `Available` and `Pending`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (Optional, List) A list of Route Tables IDs.
* `names` - (List) A list of Route Tables names.
* `tables` - A list of Route Tables.

---

### `tables`

The tables supports the following attributes:

* `id` - (String) ID of the Route Table.
* `router_id` - (String) Router Id of the route table.
* `route_table_type` - (String) The type of route table.
* `name` - (String) Name of the route table.
* `description` - (String) The description of the route table instance.
* `resource_group_id` - (String) The Id of resource group which route tables belongs.
* `route_table_id` - (String) The route table id.
* `route_table_name` - (String) The route table name.
* `router_type` - (String) The route type.
* `status` - (String) The status of route table.
* `vswitch_ids` - (List) A list of vswitch id.
* `vpc_id` - (String) The VPC ID.
* `tags` - (Map) A mapping of tags to assign to the resource.
