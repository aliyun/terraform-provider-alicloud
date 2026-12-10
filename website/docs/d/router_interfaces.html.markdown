---
subcategory: "Express Connect"
layout: "alicloud"
page_title: "Alicloud: alicloud_router_interfaces"
sidebar_current: "docs-alicloud-datasource-router-interfaces"
description: |-
    Provides a list of router interfaces to the user.
---

# alicloud_router_interfaces

This data source provides information about [router interfaces](https://www.alibabacloud.com/help/en/express-connect/developer-reference/api-vpc-2016-04-28-describerouterinterfaces-efficiency-channels)
that connect VPCs together.

-> **DEPRECATED:**  This datasource has been deprecated from version `1.199.0`. Please use new data source [alicloud_express_connect_router_interfaces](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/express_connect_router_interfaces).

## Example Usage

```terraform
data "alicloud_router_interfaces" "router_interfaces_ds" {
  name_regex = "^testenv"
  status     = "Active"
}

output "first_router_interface_id" {
  value = "${data.alicloud_router_interfaces.router_interfaces_ds.interfaces.0.id}"
}
```

## Argument Reference

The following arguments are supported:

* `name_regex` - (Optional, String) A regex string used to filter by router interface name.
* `status` - (Optional, String) Expected status. Valid values are `Active`, `Inactive` and `Idle`.
* `specification` - (Optional, String) Specification of the link, such as `Small.1` (10Mb), `Middle.1` (100Mb), `Large.2` (2Gb), ...etc.
* `router_id` - (Optional, String) ID of the VRouter located in the local region.
* `router_type` - (Optional, String) Router type in the local region. Valid values are `VRouter` and `VBR` (physical connection).
* `role` - (Optional, String) Role of the router interface. Valid values are `InitiatingSide` (connection initiator) and
  `AcceptingSide` (connection receiver). The value of this parameter must be `InitiatingSide` if the `router_type` is set to `VBR`.
* `opposite_interface_id` - (Optional, String) ID of the peer router interface.
* `opposite_interface_owner_id` - (Optional, String) Account ID of the owner of the peer router interface.
* `ids` - (Optional, Computed, List, Available in 1.44.0+) A list of router interface IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of router interface IDs.
* `names` - (List) A list of router interface names.
* `interfaces` - A list of router interfaces.

---

### `interfaces`

The interfaces supports the following attributes:

* `id` - (String) Router interface ID.
* `status` - (String) Router interface status. Possible values: `Active`, `Inactive` and `Idle`.
* `name` - (String) Router interface name.
* `description` - (String) Router interface description.
* `role` - (String) Router interface role. Possible values: `InitiatingSide` and `AcceptingSide`.
* `specification` - (String) Router interface specification. Possible values: `Small.1`, `Middle.1`, `Large.2`, ...etc.
* `router_id` - (String) ID of the VRouter located in the local region.
* `router_type` - (String) Router type in the local region. Possible values: `VRouter` and `VBR`.
* `vpc_id` - (String) ID of the VPC that owns the router in the local region.
* `access_point_id` - (String) ID of the access point used by the VBR.
* `creation_time` - (String) Router interface creation time.
* `opposite_region_id` - (String) Peer router region ID.
* `opposite_interface_id` - (String) Peer router interface ID.
* `opposite_router_id` - (String) Peer router ID.
* `opposite_router_type` - (String) Router type in the peer region. Possible values: `VRouter` and `VBR`.
* `opposite_interface_owner_id` - (String) Account ID of the owner of the peer router interface.
* `health_check_source_ip` - (String) Source IP address used to perform health check on the physical connection.
* `health_check_target_ip` - (String) Destination IP address used to perform health check on the physical connection.
