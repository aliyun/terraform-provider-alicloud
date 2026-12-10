---
subcategory: "Cloud SSO"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_sso_directories"
sidebar_current: "docs-alicloud-datasource-cloud-sso-directories"
description: |-
  Provides a list of Cloud Sso Directories to the user.
---

# alicloud_cloud_sso_directories

This data source provides the Cloud Sso Directories of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.135.0.

-> **NOTE:** Cloud SSO Only Support `cn-shanghai` And `us-west-1` Region

## Example Usage

Basic Usage

```terraform
data "alicloud_cloud_sso_directories" "ids" {
  ids = ["example_id"]
}
output "cloud_sso_directory_id_1" {
  value = data.alicloud_cloud_sso_directories.ids.directories.0.id
}

data "alicloud_cloud_sso_directories" "nameRegex" {
  name_regex = "^my-Directory"
}
output "cloud_sso_directory_id_2" {
  value = data.alicloud_cloud_sso_directories.nameRegex.directories.0.id
}

```

## Argument Reference

The following arguments are supported:

* `enable_details` - (Optional, Bool) Default to `false`. Set it to `true` can output more details about resource attributes.
* `ids` - (Optional, Computed, List)  A list of Directory IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Directory name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Directory names.
* `directories` - A list of Cloud Sso Directories.

---

### `directories`

The directories supports the following attributes:

* `create_time` - (String) The CreateTime of the CloudSSO directory.
* `directory_id` - (String) The DirectoryId of the CloudSSO directory.
* `directory_name` - (String) The name of the CloudSSO directory.
* `id` - (String) The ID of the Directory.
* `mfa_authentication_status` - (String) The mfa authentication status. Valid values: `Enabled` or `Disabled`. Default to `Disabled`.
* `region` - (String) The Region of the CloudSSO directory.
* `saml_identity_provider_configuration` - The saml identity provider configuration.
* `scim_synchronization_status` - (String) The scim synchronization status. Valid values: `Enabled` or `Disabled`. Default to `Disabled`.
* `tasks` - Asynchronous Task Information Array.

---

### `directories-saml_identity_provider_configuration`

The saml_identity_provider_configuration supports the following attributes:

* `create_time` - (String) Saml identifies the creation time of the provider configuration.
* `encoded_metadata_document` - (String) Base64 encoded IdP metadata document.
* `entity_id` - (String) SAML IdPEntityID.
* `login_url` - (String) SAML IdP http-post Binding address.
* `sso_status` - (String) SAML SSO login enabled status. Valid values: `Enabled` or `Disabled`. Default to `Disabled`.

---

### `directories-tasks`

The tasks supports the following attributes:

* `end_time` - (String) The End Time of Task.
* `failure_reason` - (String) the Reason for the Failure of  the task.
* `principal_name` - (String) The Name of Cloud SSO Identity.
* `start_time` - (String) The Start Time of Task.
* `principal_id` - (String) The ID of Cloud SSO Identity.
* `target_path` - (String) The Path in RD of Deploy Target.
* `task_type` - (String) The Type of the Task.
* `principal_type` - (String) The Type of Cloud SSO Identity.
* `target_id` - (String) The Id of deploy target.
* `target_name` - (String) The Name of Deploy Target.
* `target_type` - (String) The Type of Deploy Target.
* `access_configuration_id` - (String) The ID of Access Configuration.
* `access_configuration_name` - (String) The Name of Access Configuration.
* `status` - (String) The Task Status.
* `task_id` - (String) The ID of the Task.
