---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_parameter_groups"
sidebar_current: "docs-alicloud-datasource-rds-parameter-groups"
description: |-
  Provides a list of Rds Parameter Groups to the user.
---

# alicloud_rds_parameter_groups

This data source provides the Rds Parameter Groups of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.119.0+.

## Example Usage

Basic Usage

```terraform
data "alicloud_rds_parameter_groups" "example" {
  ids        = ["example_value"]
  name_regex = "the_resource_name"
}

output "first_rds_parameter_group_id" {
  value = data.alicloud_rds_parameter_groups.example.groups.0.id
}
```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Parameter Group IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Parameter Group name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Parameter Group names.
* `groups` - A list of Rds Parameter Groups.

---

### `groups`

The groups supports the following attributes:

* `engine` - (String) The database engine.
* `engine_version` - (String) The version of the database engine.
* `force_restart` - (Int) Indicates whether applying the parameter template requires the instance to be restarted. Valid values: `0`: A restart is not required. `1`: A restart is required.
* `id` - (String) The ID of the Parameter Group.
* `param_counts` - (Int) The number of parameters in the parameter template.
* `param_detail` - Parameter list.
* `parameter_group_desc` - (String) The description of the parameter template.
* `parameter_group_id` - (String) The ParameterGroupId of the Parameter Group.
* `parameter_group_name` - (String) The name of the parameter template.
* `parameter_group_type` - (Int) The type of the parameter template. Valid values:
      `0`: indicates a default parameter template.
      `1`: indicates a custom parameter template.
      `2`: an automatic backup parameter template. After you apply this type of template to an RDS instance, the system automatically backs up the parameter settings of that instance and saves the data backup as a template.

---

### `groups-param_detail`

The param_detail supports the following attributes:

* `param_value` - (String) The name of a parameter.
* `param_name` - (String) The value of a parameter.
