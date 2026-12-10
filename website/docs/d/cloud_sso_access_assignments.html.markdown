---
subcategory: "Cloud SSO"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_sso_access_assignments"
sidebar_current: "docs-alicloud-datasource-cloud-sso-access-assignments"
description: |-
  Provides a list of Cloud Sso Access Assignments to the user.
---

# alicloud_cloud_sso_access_assignments

This data source provides the Cloud Sso Access Assignments of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.193.0.

-> **NOTE:** Cloud SSO Only Support `cn-shanghai` And `us-west-1` Region

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_sso_access_assignments" "ids" {
  directory_id = "example_value"
  ids          = ["example_value-1", "example_value-2"]
}
output "cloud_sso_access_assignment_id_1" {
  value = data.alicloud_cloud_sso_access_assignments.ids.assignments.0.id
}
```

## Argument Reference

The following arguments are supported:

* `access_configuration_id` - (Optional, String) Access configuration ID.
* `directory_id` - (Required, String) Directory ID.
* `ids` - (Optional, Computed, List)  A list of Access Assignment IDs.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `principal_type` - (Optional, String) Create the identity type of the access assignment, which can be a user or a user group. Valid values: `Group`, `User`.
* `target_id` - (Optional, String) The ID of the target to create the resource range.
* `target_type` - (Optional, String) The type of the resource range target to be accessed. Only a single RD primary account or member account can be specified in the first phase. Valid values: `RD-Account`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `assignments` - A list of Cloud Sso Access Assignments.

---

### `assignments`

The assignments supports the following attributes:

* `access_configuration_id` - (String) Access configuration ID.
* `access_configuration_name` - (String) The name of the access configuration.
* `directory_id` - (String) Directory ID.
* `id` - (String) The ID of the Access Assignment.
* `principal_id` - (String) The ID of the access assignment.
* `principal_name` - (String) Cloud SSO identity name.
* `principal_type` - (String) Create the identity type of the access assignment, which can be a user or a user group.
* `target_id` - (String) The ID of the target to create the resource range.
* `target_name` - (String) Task target name.
* `target_path_name` - (String) The path name of the task target in the resource directory.
* `target_type` - (String) The type of the resource range target to be accessed. Only a single RD primary account or member account can be specified in the first phase.
