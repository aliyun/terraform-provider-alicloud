---
subcategory: "Cloud Enterprise Network (CEN)"
layout: "alicloud"
page_title: "Alicloud: alicloud_cen_traffic_marking_policies"
sidebar_current: "docs-alicloud-datasource-cen-traffic-marking-policies"
description: |-
  Provides a list of Cen Traffic Marking Policies to the user.
---

# alicloud_cen_traffic_marking_policies

This data source provides the Cen Traffic Marking Policies of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.173.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_cen_traffic_marking_policies" "ids" {
  transit_router_id = "example_value"
  ids               = ["example_value-1", "example_value-2"]
}
output "cen_traffic_marking_policy_id_1" {
  value = data.alicloud_cen_traffic_marking_policies.ids.policies.0.id
}

data "alicloud_cen_traffic_marking_policies" "nameRegex" {
  transit_router_id = "example_value"
  name_regex        = "^my-TrafficMarkingPolicy"
}
output "cen_traffic_marking_policy_id_2" {
  value = data.alicloud_cen_traffic_marking_policies.nameRegex.policies.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Traffic Marking Policy IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Traffic Marking Policy name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The status of the resource.  Valid values: `Active`, `Creating`, `Deleting`, `Updating`.
* `description` - (Optional, String) The traffic marking policy description.
* `transit_router_id` - (Required, String) The ID of the transit router.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Traffic Marking Policy names.
* `policies` - A list of Cen Traffic Marking Policies.

---

### `policies`

The policies supports the following attributes:

* `description` - (String) The description of the Traffic Marking Policy.
* `id` - (String) The ID of the resource. The value is formatted `<transit_router_id>:<traffic_marking_policy_id>`.
* `marking_dscp` - (Int) The DSCP(Differentiated Services Code Point) of the Traffic Marking Policy.
* `priority` - (Int) The Priority of the Traffic Marking Policy.
* `transit_router_id` - (String) The ID of the transit router.
* `status` - (String) The status of the resource.
* `traffic_marking_policy_id` - (String) The ID of the Traffic Marking Policy.
* `traffic_marking_policy_name` - (String) The name of the Traffic Marking Policy.
