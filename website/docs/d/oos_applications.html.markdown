---
subcategory: "Operation Orchestration Service (OOS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_oos_applications"
sidebar_current: "docs-alicloud-datasource-oos-applications"
description: |-
  Provides a list of Oos Applications to the user.
---

# alicloud_oos_applications

This data source provides the Oos Applications of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.145.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_oos_applications" "ids" {}
output "oos_application_id_1" {
  value = data.alicloud_oos_applications.ids.applications.0.id
}

data "alicloud_oos_applications" "nameRegex" {
  name_regex = "^my-Application"
}
output "oos_application_id_2" {
  value = data.alicloud_oos_applications.nameRegex.applications.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Application IDs. Its element value is same as Application Name.
* `name_regex` - (Optional, String) A regex string to filter results by Application name.
* `tags` - (Optional, Map) A mapping of tags to assign to the resource.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of oss application names.
* `applications` - A list of Oos Applications.

---

### `applications`

The applications supports the following attributes:

* `application_name` - (String) The name of the application.
* `create_time` - (String) The Created time of the application.
* `update_time` - (String) The Updated time of the application.
* `description` - (String) Application group description information.
* `id` - (String) The ID of the Application. The value is formate as `<application_name>`.
* `resource_group_id` - (String) The ID of the resource group.
* `tags` - (Map) The tag of the resource.
