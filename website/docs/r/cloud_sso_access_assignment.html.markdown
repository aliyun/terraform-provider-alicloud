---
subcategory: "Cloud SSO"
layout: "alicloud"
page_title: "Alicloud: alicloud_cloud_sso_access_assignment"
description: |-
  Provides a Alicloud Cloud SSO Access Assignment resource.
---

# alicloud_cloud_sso_access_assignment

Provides a Cloud SSO Access Assignment resource.

For information about Cloud SSO Access Assignment and how to use it, see [What is Access Assignment](https://www.alibabacloud.com/help/en/cloudsso/developer-reference/api-cloudsso-2021-05-15-createaccessassignment).

-> **NOTE:** When you configure access assignment for the first time, access configuration will be automatically deployed.

-> **NOTE:** Available since v1.145.0.

-> **NOTE:** Cloud SSO Only Support `cn-shanghai` And `us-west-1` Region

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_cloud_sso_access_assignment&exampleId=3f081423-375f-890b-0124-de63d9bbbf5701cbb570&activeTab=example&spm=docs.r.cloud_sso_access_assignment.0.3f08142337&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-shanghai"
}

data "alicloud_cloud_sso_directories" "default" {
  name_regex = "^${var.name}$"
}

data "alicloud_resource_manager_resource_directories" "default" {
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_cloud_sso_directory" "default" {
  count          = length(data.alicloud_cloud_sso_directories.default.ids) > 0 ? 0 : 1
  directory_name = "${var.name}-${random_integer.default.result}"
}

resource "alicloud_cloud_sso_user" "default" {
  directory_id = local.directory_id
  user_name    = "${var.name}-${random_integer.default.result}"
}

resource "alicloud_cloud_sso_access_configuration" "default" {
  directory_id              = local.directory_id
  access_configuration_name = "${var.name}-${random_integer.default.result}"
}

resource "alicloud_cloud_sso_access_assignment" "default" {
  directory_id            = local.directory_id
  access_configuration_id = alicloud_cloud_sso_access_configuration.default.access_configuration_id
  target_type             = "RD-Account"
  target_id               = data.alicloud_resource_manager_resource_directories.default.directories.0.master_account_id
  principal_type          = "User"
  principal_id            = alicloud_cloud_sso_user.default.user_id
  deprovision_strategy    = "DeprovisionForLastAccessAssignmentOnAccount"
}

locals {
  directory_id = length(data.alicloud_cloud_sso_directories.default.ids) > 0 ? data.alicloud_cloud_sso_directories.default.ids[0] : concat(alicloud_cloud_sso_directory.default.*.id, [""])[0]
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_cloud_sso_access_assignment&spm=docs.r.cloud_sso_access_assignment.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `access_configuration_id` - (Required, ForceNew, String) The ID of the access configuration.
* `directory_id` - (Required, ForceNew, String) The ID of the Directory.
* `origin_target_id` - (Optional, Computed, ForceNew, String, Available since v2.9.0) The ID of the cloud account to which the target belongs. When omitted, the value returned by the service is stored in the state; removing the argument keeps the value already stored. Changing the configured value forces a new resource to be created.
* `principal_id` - (Required, ForceNew, String) The ID of the CloudSSO identity.
* `principal_type` - (Required, ForceNew, String) The type of the CloudSSO identity. Valid values: `User`, `Group`.
* `target_id` - (Required, ForceNew, String) The ID of the task object.
* `target_type` - (Required, ForceNew, String) The type of the task object. Valid values: `RD-Account`.
* `deprovision_strategy` - (Optional, String) Specifies whether to de-provision the access configuration when you remove the access permissions from the CloudSSO identity. Defaults to `DeprovisionForLastAccessAssignmentOnAccount`. Valid values: `DeprovisionForLastAccessAssignmentOnAccount` and `None`.

  -> **NOTE:** When `deprovision_strategy` is `DeprovisionForLastAccessAssignmentOnAccount`, and the access assignment to be deleted is the last access assignment for the same account and the same AC, this option is used for the undeployment operation.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID of Access Assignment. It formats as `<directory_id>:<access_configuration_id>:<target_type>:<target_id>:<principal_type>:<principal_id>`.
* `create_time` - (String, Available since v1.254.0) The time when the access permissions were assigned.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Access Assignment.
* `delete` - (Defaults to 5 mins) Used when delete the Access Assignment.

## Import

Cloud SSO Access Assignment can be imported using the id, which consists of directory_id, access_configuration_id, target_type, target_id, principal_type and principal_id, e.g.

```shell
$ terraform import alicloud_cloud_sso_access_assignment.example <directory_id>:<access_configuration_id>:<target_type>:<target_id>:<principal_type>:<principal_id>
```
