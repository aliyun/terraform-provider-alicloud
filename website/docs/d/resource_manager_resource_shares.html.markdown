---
subcategory: "Resource Manager"
layout: "alicloud"
page_title: "Alicloud: alicloud_resource_manager_resource_shares"
sidebar_current: "docs-alicloud-datasource-resource-manager-resource-shares"
description: |-
  Provides a list of Resource Manager Resource Shares to the user.
---

# alicloud_resource_manager_resource_shares

This data source provides the Resource Manager Resource Shares of the current Alibaba Cloud user.

-> **NOTE:** Available since v1.111.0.

## Example Usage

Basic Usage

```terraform
data "alicloud_resource_manager_resource_shares" "example" {
  resource_share_owner = "Self"
  ids                  = ["example_value"]
  name_regex           = "the_resource_name"
}

output "first_resource_manager_resource_share_id" {
  value = data.alicloud_resource_manager_resource_shares.example.shares.0.id
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List)  A list of Resource Share IDs.
* `name_regex` - (Optional, String) A regex string to filter results by Resource Share name.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).
* `resource_share_name` - (Optional, String) The name of resource share.
* `resource_share_owner` - (Required, String) The owner of resource share, Valid values: `Self` and `OtherAccounts`.
* `status` - (Optional, String) The status of resource share. Valid values: `Active`,`Deleted` and `Deleting`.

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `names` - (List) A list of Resource Share names.
* `shares` - A list of Resource Manager Resource Shares.

---

### `shares`

The shares supports the following attributes:

* `id` - (String) The ID of the Resource Share.
* `resource_share_id` - (String) The ID of the resource share.
* `resource_share_name` - (String) The name of resource share.
* `resource_share_owner` - (String) The owner of resource share.
* `status` - (String) The status of resource share.
