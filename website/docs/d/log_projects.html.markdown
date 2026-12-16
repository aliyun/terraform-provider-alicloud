---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_log_projects"
sidebar_current: "docs-alicloud-datasource-log-projects"
description: |-
  Provides a list of log projects to the user.
---

# alicloud_log_projects

This data source provides the Log Projects of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.126.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_log_projects" "example" {
  ids = ["the_project_name"]
}

output "first_log_project_id" {
  value = try(data.alicloud_log_projects.example.projects.0.id, null)
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List) A list of project IDs.
* `name_regex` - (Optional, String) A regex string to filter results by project name.
* `status` - (Optional, String) The status of log project. Valid values `Normal` and `Disable`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of project names.
* `projects` - A list of Log Project.

---

### `projects`

The projects supports the following attributes:

* `description` - (String) The description of the project.
* `id` - (String) The ID of the project.
* `project_name` - (String) The name of the project.
* `last_modify_time` - (String) The last modify time of project.
* `owner` - (String) The owner of project.
* `region` - (String) The region of project.
* `status` - (String) The status of project.
* `policy` - (String, Available in 1.198.0+) The policy of project.
