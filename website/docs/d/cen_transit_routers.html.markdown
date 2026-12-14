---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_routers"
sidebar_current: "docs-alicloud-datasource-cen-transit-routers"
description: |-
  Provides a list of CEN Transit Routers owned by an Alibaba Cloud account.
---

# alicloud_cen_transit_routers

This data source provides CEN Transit Routers available to the user.[What is Cen Transit Routers](https://www.alibabacloud.com/help/doc-detail/261219.html)

-> **NOTE:** Available since v1.126.0+

## Example Usage

```terraform
data "alicloud_cen_transit_routers" "default" {
  cen_id = "cen-id1"
}

output "first_transit_routers_type" {
  value = try(data.alicloud_cen_transit_routers.default.transit_routers[0].type, null)
}
```

## Argument Reference

The following arguments are supported:

* `cen_id` - (Required, String) The ID of the CEN instance.
* `ids` - (Optional, List, Available in 1.151.0+) A list of resource id. The element value is same as `<cen_id>:<transit_router_id>`.
* `name_regex` - (Optional, String, Available in 1.151.0+) A regex string to filter CEN Transit Routers by name.
* `transit_router_id` - (Optional, String) The ID of the transit router.
* `status` - (Optional, String) The status of the resource. Valid values `Active`, `Creating`, `Deleting` and `Updating`.
* `transit_router_ids` - (Optional, List) A list of ID of the transit router.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of  CEN Transit Routers names.
* `transit_routers` - A list of CEN Transit Routers.

---

### `transit_routers`

The transit_routers supports the following attributes:

* `cen_id` - (String) The ID of the CEN instance.
* `ali_uid` - (String) The UID of the Aliyun.
* `transit_router_id` - (String) The ID of the transit router.
* `transit_router_name` - (String) The name of the transit router.
* `transit_router_description` - (String) The description of the transit router.
* `status` - (String) The status of the transit router attachment.
* `region_id` - (String, Available since v2.7.0) The ID of the region where the transit router is deployed.
* `type` - (String) The Type of the transit router.
* `xgw_vip` - (String) The vip of the XGW.
* `id` - (String) The ID of the resource, It is formatted to `<cen_id>:<transit_router_id>`.

  -> **NOTE:** Before 1.151.0, It is formatted to `<transit_router_id>`.
