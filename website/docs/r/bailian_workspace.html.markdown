---
subcategory: "Bailian (Model Studio)"
layout: "alicloud"
page_title: "Alicloud: alicloud_bailian_workspace"
description: |-
  Provides a Bailian (Model Studio) workspace resource.
---

# alicloud_bailian_workspace

Provides a Bailian (Model Studio) workspace resource. A workspace is the top-level isolation unit of Model Studio; API keys and model permissions are scoped to a workspace, while members are managed at the organization level: `alicloud_bailian_workspace_member` operates on organization members via the `/tokenplan/organization/*` APIs, so granting `ORG_ADMIN` or removing a member affects the whole organization and is not isolated to a single workspace, and the member lifecycle is independent of any workspace.

For information about Model Studio workspace and how to use it, see [Manage workspaces](https://www.alibabacloud.com/help/en/model-studio/developer-reference/api-modelstudio-2026-02-10-createworkspace).

-> **NOTE:** Available since v2.7.0. The Model Studio control-plane APIs are available in `cn-beijing` and `ap-southeast-1`.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-beijing"
}

variable "name" {
  default = "terraform-example"
}

resource "alicloud_bailian_workspace" "default" {
  workspace_name = var.name
  service_site   = "global"
}
```

## Argument Reference

The following arguments are supported:

* `workspace_name` - (Required, ForceNew, String) The name of the workspace. Changing this creates a new workspace.
* `service_site` - (Optional, ForceNew, String) The service deployment scope for GPU-reliant services. Use `global` for the global scope; region-specific scopes are not supported in the Beijing and Singapore regions. If omitted, the region default is assigned server-side and reported back in the state (`ap-southeast-1` assigns `international`; `cn-beijing` leaves it unset). Changing this creates a new workspace; removing it from the configuration keeps the assigned scope.

## Attributes Reference

The following attributes are exported:

* `id` - The resource ID in terraform of the workspace. It is the workspace id.
* `api_host` - The API host of the workspace.
* `region` - The region of the workspace.
* `gmt_create` - The creation time of the workspace (Unix timestamp in milliseconds).

## Import

Bailian workspace can be imported using the id, e.g.

```shell
terraform import alicloud_bailian_workspace.example <workspace_id>
```
