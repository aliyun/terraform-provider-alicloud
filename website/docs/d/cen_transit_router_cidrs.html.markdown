---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_transit_router_cidrs"
sidebar_current: "docs-alicloud-datasource-cen-transit-router-cidrs"
description: |-
  Provides a list of Cen Transit Router Cidrs to the user.
---

# alicloud_cen_transit_router_cidrs

This data source provides the Cen Transit Router Cidrs of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.193.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cen_transit_router_cidrs" "ids" {
  ids               = ["example_id"]
  transit_router_id = "tr-6ehx7q2jze8ch5ji0****"
}

output "cen_transit_router_cidr_id_0" {
  value = data.alicloud_cen_transit_router_cidrs.ids.cidrs.0.id
}

data "alicloud_cen_transit_router_cidrs" "nameRegex" {
  name_regex        = "^my-name"
  transit_router_id = "tr-6ehx7q2jze8ch5ji0****"
}

output "cen_transit_router_cidr_id_1" {
  value = data.alicloud_cen_transit_router_cidrs.nameRegex.cidrs.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of Cen Transit Router Cidr IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Transit Router Cidr name.
* `transit_router_id` - (Required, String) The ID of the transit router.
* `transit_router_cidr_id` - (Optional, String) The ID of the transit router cidr.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Transit Router Cidr names.
* `cidrs` - A list of Cen Transit Router Cidrs.

---

### `cidrs`

The cidrs supports the following attributes:

* `id` - (String) The ID of the Cen Transit Router Cidr. It formats as `<transit_router_id>:<transit_router_cidr_id>`.
* `transit_router_id` - (String) The ID of the transit router.
* `transit_router_cidr_id` - (String) The ID of the transit router cidr.
* `cidr` - (String) The cidr of the transit router.
* `transit_router_cidr_name` - (String) The name of the transit router.
* `description` - (String) The description of the transit router.
* `publish_cidr_route` - (Bool) Whether to allow automatically adding Transit Router Cidr in Transit Router Route Table.
* `family` - (String) The type of the transit router cidr.
