---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_code_source"
description: |-
  Provides a Alicloud PAI Workspace Code Source resource.
---

# alicloud_pai_workspace_code_source

Provides a PAI Workspace Code Source resource.

For information about PAI Workspace Code Source and how to use it, see [What is Code Source](https://next.api.alibabacloud.com/document/AIWorkSpace/2021-02-04/CreateCodeSource).

-> **NOTE:** Available since v1.236.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_pai_workspace_code_source&exampleId=62aad8bd-6358-f432-661e-d5a176fd6fddd1d9d5cf&activeTab=example&spm=docs.r.pai_workspace_code_source.0.62aad8bd63&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform_example"
}

provider "alicloud" {
  region = "cn-shenzhen"
}

resource "alicloud_pai_workspace_workspace" "defaultgklBnM" {
  description    = "for-pop-example"
  display_name   = "CodeSourceTest_1732796227"
  workspace_name = var.name
  env_types      = ["prod"]
}


resource "alicloud_pai_workspace_code_source" "default" {
  mount_path             = "/mnt/code/dir_01/"
  code_repo              = "https://github.com/mattn/go-sqlite3.git"
  description            = "desc-01"
  code_repo_access_token = "token-01"
  accessibility          = "PRIVATE"
  display_name           = "codesource-example-01"
  workspace_id           = alicloud_pai_workspace_workspace.defaultgklBnM.id
  code_branch            = "master"
  code_repo_user_name    = "user-01"
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_pai_workspace_code_source&spm=docs.r.pai_workspace_code_source.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `accessibility` - (Required, String) Visibility of the code configuration, possible values:
  - `PRIVATE`: In this workspace, it is only visible to you and the administrator.
  - `PUBLIC`: In this workspace, it is visible to everyone.
* `clone_type` - (Optional, Int, Available since v2.8.0) The clone type of the code. Defaults to `0`. Valid values:
  - `0`: Creates a new subdirectory.
  - `1`: Flattens to the current directory.

  -> **NOTE:** When `clone_type` is omitted, the provider applies the default `0` on creation and sends `0` on updates. An existing code source whose current `CloneType` is `1` (for example, created in the console, changed out of band, or imported) is planned back to `0` unless `clone_type = 1` is set in the configuration. Set `clone_type = 1` in the configuration to keep flat cloning, or `clone_type = 0` to explicitly select a new subdirectory.
* `code_branch` - (Optional, String) Code repository branch.
* `code_commit` - (Optional, String) The code CommitId.
* `code_repo` - (Required, String) Code repository address.
* `code_repo_access_token` - (Optional, Computed, Sensitive, String) The Token used to access the code repository. The value is masked in Terraform plan and CLI output, but it is still stored as plaintext in the Terraform state: Sensitive does not encrypt the state value, so access to state files must be protected. When this argument is omitted from the configuration or set to an empty string, the token returned by the API is preserved; setting another non-empty value updates the token in place without recreating the code source.
* `code_repo_user_name` - (Optional, String) The user name of the code repository.
* `description` - (Optional, String) A detailed description of the code configuration.
* `display_name` - (Required, String) Code source configuration name.
* `mount_path` - (Required, String) The local Mount Directory of the code.
* `workspace_id` - (Required, ForceNew, String) The ID of the workspace.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) The creation time of the resource

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Code Source.
* `delete` - (Defaults to 5 mins) Used when delete the Code Source.
* `update` - (Defaults to 5 mins) Used when update the Code Source.

## Import

PAI Workspace Code Source can be imported using the id, e.g.

```shell
$ terraform import alicloud_pai_workspace_code_source.example <id>
```
