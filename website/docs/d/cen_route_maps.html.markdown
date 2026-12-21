---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_route_maps"
description: |-
    Provides a list of CEN(Cloud Enterprise Network) Route Maps owned by an Alibaba Cloud account.
---

# alicloud_cen_route_maps

This data source provides CEN Route Maps available to the user.

-> **NOTE:** Available since v1.87.0+.

## Example Usage

```terraform
variable "child_region" {
  default = "cn-hangzhou"
}

provider "alicloud" {
  region = var.child_region
}

resource "alicloud_cen_instance" "example" {
  cen_instance_name = "tf_example"
}

resource "alicloud_cen_transit_router" "example" {
  cen_id = alicloud_cen_instance.example.id
}

resource "alicloud_cen_route_map" "example" {
  cen_id                 = alicloud_cen_instance.example.id
  cen_region_id          = alicloud_cen_transit_router.example.region_id
  map_result             = "Permit"
  priority               = 3
  transmit_direction     = "RegionIn"
  description            = "datasource_test"
  destination_region_ids = [var.child_region]
}

data "alicloud_cen_route_maps" "this" {
  cen_id             = alicloud_cen_instance.example.id
  ids                = [alicloud_cen_route_map.example.id]
  description_regex  = "datasource_test"
  cen_region_id      = var.child_region
  transmit_direction = "RegionIn"
  status             = "Active"
}

output "first_cen_route_map_id" {
  value = data.alicloud_cen_route_maps.this.maps.0.route_map_id
}
```

## Argument Reference

The following arguments are supported:

* `cen_id` - (Required, String) The ID of the CEN instance.
* `ids` - (Optional, Computed, List) A list of CEN route map IDs. Each item formats as `<cen_id>:<route_map_id>`.
* `status` - (Optional, String) The status of the route map, including `Creating`, `Active` and `Deleting`. Valid values: `Active`, `Creating`, `Deleting`.
* `description_regex` - (Optional, String) A regex string to filter CEN route map by description.
* `cen_region_id` - (Optional, String) The ID of the region to which the CEN instance belongs.
* `transmit_direction` - (Optional, String) The direction in which the route map is applied, including `RegionIn` and `RegionOut`. Valid values: `RegionIn`, `RegionOut`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of CEN route map IDs. Each item formats as `<cen_id>:<route_map_id>`. Before 1.161.0, its element is `route_map_id`.
* `maps` - A list of CEN instances.

---

### `maps`

The maps supports the following attributes:

* `id` - (String) The ID of the route map. It formats as `<cen_id>:<route_map_id>`. Before 1.161.0, it is `route_map_id`.
* `cen_id` - (String) The ID of the CEN instance.
* `description` - (String) The description of the route map.
* `status` - (String) The status of the route map.
* `cen_region_id` - (String) The ID of the region to which the CEN instance belongs.
* `as_path_match_mode` - (String) A match statement. It indicates the mode in which the as-path attribute is matched.
* `cidr_match_mode` - (String) A match statement. It indicates the mode in which the prefix attribute is matched.
* `community_match_mode` - (String) A match statement. It indicates the mode in which the community attribute is matched.
* `community_operate_mode` - (String) An action statement. It indicates the mode in which the community attribute is operated.
* `destination_child_instance_types` - (List) A match statement that indicates the list of IDs of the destination instances.
* `destination_cidr_blocks` - (List) A match statement that indicates the prefix list.
* `destination_instance_ids` - (List) A match statement that indicates the list of IDs of the destination instances.
* `destination_instance_ids_reverse_match` - (Bool) Indicates whether to enable the reverse match method of the DestinationInstanceIds match condition.
* `destination_region_ids` - (List) A match statement that indicates the list of IDs of the destination regions. (Available since v2.8.0)
* `destination_route_table_ids` - (List) A match statement that indicates the list of IDs of the destination route tables.
* `map_result` - (String) The action that is performed to a route if the route meets all the match conditions.
* `match_asns` - (List) A match statement that indicates the As path list.
* `match_community_set` - (List) A match statement that indicates the community set.
* `next_priority` - (Int) The priority of the next route map that is associated with the current route map.
* `operate_community_set` - (List) An action statement that operates the community attribute.
* `preference` - (Int) An action statement that modifies the preference of the route.
* `prepend_as_path` - (List) Indicates AS Path prepending when a regional gateway receives or publishes a route.
* `priority` - (Int) The priority of the route map.
* `route_map_id` - (String) The ID of the route map.
* `route_types` - (List) A match statement that indicates the list of route types.
* `source_child_instance_types` - (List) A match statement that indicates the list of IDs of the source instances.
* `source_instance_ids` - (List) A match statement that indicates the list of IDs of the source instances.
* `source_instance_ids_reverse_match` - (Bool) Indicates whether to enable the reverse match method of the SourceInstanceIds match condition.
* `source_region_ids` - (List) A match statement that indicates the list of IDs of the source regions.
* `source_route_table_ids` - (List) A match statement that indicates the list of IDs of the source route tables.
* `transmit_direction` - (String) The direction in which the route map is applied.
