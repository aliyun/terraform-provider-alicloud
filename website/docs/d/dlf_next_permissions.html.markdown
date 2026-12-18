---
subcategory: "Data Lake Formation (DLF)"
layout: "alicloud"
page_title: "Alicloud: alicloud_dlf_next_permissions"
sidebar_current: "docs-alicloud-datasource-dlf-next-permissions"
description: |-
  This data source provides the Dlf Next Permissions of the current Alicloud account.
---

# alicloud_dlf_next_permissions

This data source provides the DLF Next Permissions of the current Alicloud account: the authorization entries (`principal` + `resource_type` + qualifier + `access`) of one catalog.

For information about DLF Next and how to use it, see [What is DLF Next](https://www.alibabacloud.com/help/en/dlf/).

-> **NOTE:** Available since v2.7.0.

-> **NOTE:** `catalog_id` is the catalog ID (`clg-...`) returned by DLF, not the catalog name. `resource_type` must be set: the ListPermissions API requires this filter server-side. All other filters (`principal`, `access`, `database`, `table`, `function`, `view`, `ids`) are applied by the Provider on the returned list; an empty filter value means no filtering on that field.

-> **NOTE:** The provider does not auto-grant the RAM permissions listed below; the caller needs them to call the ListPermissions API.

-> **NOTE:** The examples grant permission to the current caller through `data.alicloud_caller_identity.current.arn`. Replace `principal` with the RAM user or role ARN that should receive the grant in real use.

## Example Usage

Basic Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_caller_identity" "current" {}

resource "alicloud_dlf_next_catalog" "default" {
  name = var.name
  type = "PAIMON"
}

resource "alicloud_dlf_next_permission" "default" {
  catalog_id    = alicloud_dlf_next_catalog.default.catalog_id
  principal     = data.alicloud_caller_identity.current.arn
  resource_type = "CATALOG"
  access        = "SELECT"
}

data "alicloud_dlf_next_permissions" "default" {
  catalog_id    = alicloud_dlf_next_permission.default.catalog_id
  resource_type = "CATALOG"
}

output "first_permission_id" {
  value = try(data.alicloud_dlf_next_permissions.default.permissions[0].id, "")
}
```

Filter by principal

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_caller_identity" "current" {}

resource "alicloud_dlf_next_catalog" "default" {
  name = var.name
  type = "PAIMON"
}

resource "alicloud_dlf_next_permission" "default" {
  catalog_id    = alicloud_dlf_next_catalog.default.catalog_id
  principal     = data.alicloud_caller_identity.current.arn
  resource_type = "CATALOG"
  access        = "SELECT"
}

data "alicloud_dlf_next_permissions" "grants" {
  catalog_id    = alicloud_dlf_next_permission.default.catalog_id
  resource_type = "CATALOG"
  principal     = alicloud_dlf_next_permission.default.principal
  access        = "SELECT"
}

output "filtered_permission_ids" {
  value = data.alicloud_dlf_next_permissions.grants.ids
}
```

## Argument Reference

The following arguments are supported:

* `catalog_id` - (Required, String) The ID of the catalog (`clg-...`) whose permissions are listed. Must be non-empty.
* `resource_type` - (Required, String) The resource type to list. Valid values: `CATALOG`, `DATABASE`, `TABLE`, `FUNCTION`, `VIEW`, `COLUMN_MASKING`.
* `principal` - (Optional, String) Filter the results by exact principal match, e.g. `acs:ram::<account-id>:user/<user-name>`. An empty value does not filter on this field.
* `access` - (Optional, String) Filter the results by exact access match, e.g. `SELECT`. An empty value does not filter on this field.
* `database` - (Optional, String) Filter the results by exact database match. An empty value does not filter on this field.
* `table` - (Optional, String) Filter the results by exact table match. An empty value does not filter on this field.
* `function` - (Optional, String) Filter the results by exact function match. An empty value does not filter on this field.
* `view` - (Optional, String) Filter the results by exact view match. An empty value does not filter on this field.
* `ids` - (Optional, List) A list of permission IDs (`catalog_id|principal|resource_type|database|table|function|view|access`) to filter by; the matched IDs are also returned.
* `output_file` - (Optional, String) File path where the Provider saves the permission list in JSON after filtering.

## Attributes Reference

The following attributes are exported in addition to the arguments above:

* `id` - (String) The data source id, a hash of the sorted matched permission IDs.
* `permissions` - (List) The matched permissions. Each element contains:
  * `id` - The permission id: `catalog_id|principal|resource_type|database|table|function|view|access`, with empty segments for the qualifiers that do not apply.
  * `catalog_id` - The ID of the catalog the permission belongs to.
  * `principal` - The principal the permission is granted to.
  * `resource_type` - The type of the resource: `CATALOG`, `DATABASE`, `TABLE`, `FUNCTION`, `VIEW` or `COLUMN_MASKING`.
  * `access` - The access granted.
  * `database` - The database of a `DATABASE`/`TABLE`/`FUNCTION`/`VIEW`/`COLUMN_MASKING` permission, empty for `CATALOG`.
  * `table` - The table of a `TABLE`/`COLUMN_MASKING` permission.
  * `function` - The function of a `FUNCTION` permission.
  * `view` - The view of a `VIEW` permission.
  * `expire_time` - The expiry time as returned by the API, empty when the permission does not expire.
  * `column_names` - The columns a `COLUMN` permission applies to; this resource does not model that type, so the field is empty on the permissions it manages.
  * `excluded_column_names` - The columns excluded from a `COLUMN` permission.
  * `row_filter_expression` - The row filter expression.
  * `row_filter_predicate` - The row filter predicate.
  * `column_masking` - The column masking rules, a set of rule objects with `column`, `expression` and `transform`; the API requires a non-empty `expression`, and `transform` carries the structured form of a built-in transform when present. The `output_file` JSON keeps the API shape, i.e. an object keyed by column name.

## RAM Permissions

The following RAM actions (operate level) are required to read this data source:

* `dlf:ListPermissions` - query the permissions of a catalog.
