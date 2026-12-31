---
subcategory: "IMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ims_application_assignment"
sidebar_current: "docs-alicloud-resource-ims-application-assignment"
description: |-
  Grants a RAM user or role access to an IMS application.
---

# alicloud_ims_application_assignment

Grants a RAM user or role access to an IMS application. The application must already be configured for on-demand assignment (`OnDemand`). See [CreateApplicationAssignment](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-createapplicationassignment) for the application prerequisite and required permissions.

-> **NOTE:** Available since v2.7.0.

## Example Usage

```terraform
variable "application_id" {
  type = string
}

variable "ram_role_name" {
  type = string
}

resource "alicloud_ims_application_assignment" "example" {
  app_id         = var.application_id
  principal_type = "role"
  principal_name = var.ram_role_name
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, ForceNew, String) The ID of the IMS application.
* `principal_name` - (Required, ForceNew, String) The RAM role name for a role or the full RAM user principal name for a user. For a user managed by Terraform, use the `user_principal_name` attribute of `alicloud_ims_user`.
* `principal_type` - (Required, ForceNew, String) The RAM principal type. Valid values: `user` and `role`.

## Attributes Reference

The following attributes are exported:

* `id` - The assignment ID in the format `app_id:principal_type:principal_name`.

## Import

Import an existing assignment using its application ID, principal type, and principal name separated by colons.

```shell
terraform import alicloud_ims_application_assignment.example '<app_id>:role:<role_name>'
```
