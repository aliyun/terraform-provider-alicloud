---
subcategory: "IMS"
layout: "alicloud"
page_title: "Alicloud: alicloud_ims_external_application"
description: |-
  Provides an IMS External Application resource.
---

# alicloud_ims_external_application

Provides an IMS External Application resource. It installs an external application that was created by another Alibaba Cloud account into the current account and manages the delegated scopes granted to it.

For information about IMS External Application and how to use it, see [ProvisionExternalApplication](https://www.alibabacloud.com/help/en/ram/developer-reference/api-ims-2019-08-15-provisionexternalapplication).

-> **NOTE:** Available since v2.8.0.

## Example Usage

```terraform
resource "alicloud_ims_external_application" "example" {
  app_id = "4035506116466041234"
  scopes = ["openid", "aliuid"]
}
```

## Argument Reference

The following arguments are supported:

* `app_id` - (Required, ForceNew, String) The ID of the external application to install. The application must be created by another Alibaba Cloud account and be installable by the current account; the ID of an application owned by the current account does not apply. The resource account cannot discover an application that has not been installed yet: `ListApplications` only returns applications owned by the current account, and `ListExternalApplications` only returns installations that already exist, so obtain the `app_id` from the owner of the external application before configuring this resource. Changing this value creates a new resource and uninstalls the previous external application.
* `scopes` - (Optional, Computed, Set) The OAuth scopes granted to the external application, for example `openid` and `aliuid`. Each value must be one of the application's predefined scopes. The `openid` scope is always granted by the server and cannot be removed, so a configured `scopes` set must include `openid`; a set without it (including `scopes = []`) is rejected with an error. When `scopes` is omitted, the provider sends no `Scopes` parameter: the server applies its default grant (observed as `openid`, `aliuid` and `profile`) and the granted set is read back into state. Changing this value re-installs the external application with the new scopes. Removing the `scopes` argument keeps the currently installed scopes.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource. Same as `app_id`.
* `display_name` - (String) The display name of the external application. The application owner can change it outside Terraform, so it is refreshed from the API after each apply.
* `app_principal_name` - (String) The principal name of the external application.
* `tenant_id` - (String) The ID of the Alibaba Cloud account the external application is installed into.
* `create_date` - (String) The time when the external application was installed, in milliseconds since the epoch.
* `update_date` - (String) The time when the external application was last updated, in milliseconds since the epoch.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when installing the External Application.
* `read` - (Defaults to 2 mins) Used when reading the External Application.
* `update` - (Defaults to 5 mins) Used when updating the External Application and its delegated scopes.
* `delete` - (Defaults to 5 mins) Used when uninstalling the External Application.

## Import

IMS External Application can be imported using the id, e.g.

```shell
$ terraform import alicloud_ims_external_application.example <app_id>
```
