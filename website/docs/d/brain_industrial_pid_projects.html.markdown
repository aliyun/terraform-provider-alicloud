---
subcategory: "Brain Industrial"
layout: "alicloud"
page_title: "Alicloud: alicloud_brain_industrial_pid_projects"
sidebar_current: "docs-alicloud-datasource-brain-industrial-pid-projects"
description: |-
  Provides a list of Brain Industrial Pid Projects to the user.
---

# alicloud_brain_industrial_pid_projects

This data source provides the Brain Industrial Pid Projects of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.113.0.

-> **DEPRECATED:**  This data source has been deprecated from version `1.229.1`.

## Example Usage

Basic Usage

```terraform
data "alicloud_brain_industrial_pid_projects" "example" {
  ids        = ["3e74e684-cbb5-xxxx"]
  name_regex = "tf-testAcc"
}

output "first_brain_industrial_pid_project_id" {
  value = data.alicloud_brain_industrial_pid_projects.example.projects.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Pid Project IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Pid Project name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `pid_organization_id` - (Optional, String) The ID of Pid Organization.
* `pid_project_name` - (Optional, String) The name of Pid Project.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Pid Project names.
* `projects` - A list of Brain Industrial Pid Projects.

---

### `projects`

The projects supports the following attributes:

* `id` - (String) The ID of the Pid Project.
* `pid_organization_id` - (String) The ID of Pid Organization.
* `pid_project_desc` - (String) The description of Pid Project.
* `pid_project_id` - (String) The ID of Pid Project.
* `pid_project_name` - (String) The name of Pid Project.
