---
subcategory: "Intelligent Media Management (IMM)"
layout: "alicloud"
page_title: "Alicloud: alicloud_imm_projects"
sidebar_current: "docs-alicloud-datasource-imm-projects"
description: |-
  Provides a list of Intelligent Media Management Projects to the user.
---

# alicloud_imm_projects

This data source provides the Intelligent Media Management Projects of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.134.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_imm_projects" "ids" {
  ids = ["example_id"]
}
output "imm_project_id_1" {
  value = data.alicloud_imm_projects.ids.projects.0.id
}

```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Project IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `projects` - A list of Imm Projects.

---

### `projects`

The projects supports the following attributes:

* `create_time` - (String) The creation time of project.
* `id` - (String) The ID of project.
* `modify_time` - (String) The modification time of project.
* `type` - (String) The type of project.
* `project` -(String) The name of project.
* `service_role` - (String) The service role authorized to the Intelligent Media Management service to access other cloud resources.
* `endpoint` - (String) The service address of project.
* `billing_type` - (String) The billing type.

  -> **NOTE:** This parameter is deprecated from 2021-04-01.
* `compute_unit` - (Int) The maximum number of requests that can be processed per second.

  -> **NOTE:** This parameter is deprecated from 2021-04-01.
