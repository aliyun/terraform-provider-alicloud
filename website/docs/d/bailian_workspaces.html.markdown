---
subcategory: "Bailian (Model Studio)"
layout: "alicloud"
page_title: "Alicloud: alicloud_bailian_workspaces"
description: |-
  Provides a list of Bailian (Model Studio) workspaces.
---

# alicloud_bailian_workspaces

This data source provides a list of Bailian (Model Studio) workspaces in the current region.

-> **NOTE:** Available since v2.5.0. The Model Studio control-plane APIs are available in `cn-beijing` and `ap-southeast-1`.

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

data "alicloud_bailian_workspaces" "default" {
  workspace_name = "terraform-example"
}

output "workspace_ids" {
  value = data.alicloud_bailian_workspaces.default.ids
}
```

## Argument Reference

The following arguments are supported:

* `workspace_name` - (Optional, String) A fuzzy workspace name filter. Only workspaces whose name contains this substring are returned.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source.
* `ids` - A list of workspace ids.
* `names` - A list of workspace names.
* `workspaces` - A list of workspaces. Each element contains the following attributes:
  - `workspace_id` - The workspace id.
  - `workspace_name` - The name of the workspace.
  - `service_site` - The service site of the workspace.
  - `api_host` - The API host of the workspace.
  - `region` - The region of the workspace.
  - `gmt_create` - The creation time of the workspace (Unix timestamp in milliseconds).
