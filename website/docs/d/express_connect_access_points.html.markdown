---
subcategory: "Express Connect"
layout: "alicloud"
page_title: "Alicloud: alicloud_express_connect_access_points"
sidebar_current: "docs-alicloud-datasource-express-connect-access-points"
description: |-
  Provides a list of Express Connect Access Points to the user.
---

# alicloud_express_connect_access_points

This data source provides the Express Connect Access Points of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.132.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_express_connect_access_points" "ids" {
  ids = ["ap-cn-hangzhou-yh-C"]
}
output "express_connect_access_point_id_1" {
  value = data.alicloud_express_connect_access_points.ids.points.0.id
}

data "alicloud_express_connect_access_points" "nameRegex" {
  name_regex = "^杭州-"
}
output "express_connect_access_point_id_2" {
  value = data.alicloud_express_connect_access_points.nameRegex.points.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Access Point IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Access Point name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `status` - (Optional, String) The Physical Connection to Which the Access Point State. Valid values: `disabled`, `full`, `hot`, `recommended`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Access Point names.
* `points` - A list of Express Connect Access Points.

---

### `points`

The points supports the following attributes:

* `access_point_feature_models` - Query to the Access Point Feature Model.
* `access_point_id` - (String) The Access Point ID.
* `access_point_name` - (String) Access Point Name.
* `attached_region_no` - (String) The Access Point Is Located an ID.
* `description` - (String) The Access Point Description.
* `host_operator` - (String) The Access Point Belongs to the Operator.
* `id` - (String) The ID of the Access Point.
* `location` - (String) The Location of the Access Point.
* `status` - (String) The Physical Connection to Which the Access Point State.
* `type` - (String) The Physical Connection to Which the Network Type.

---

### `points-access_point_feature_models`

The access_point_feature_models supports the following attributes:

* `feature_key` - (String) The Access Point Properties.
* `feature_value` - (String) The Access Point Characteristic Value.
