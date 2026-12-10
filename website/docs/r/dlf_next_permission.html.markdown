---
subcategory: "dlf_next"
layout: "alicloud"
page_title: "Alicloud: alicloud_dlf_next_permission"
sidebar_current: "docs-alicloud-resource-dlf-next-permission"
description: |-
  Provides a DLF Next Permission resource.
---

# alicloud_dlf_next_permission

Provides a DLF Next Permission resource. A permission is an authorization entry of one catalog: it grants one `access` to one `principal` on one resource (the catalog itself, or a database, table, function or view inside it).

For information about DLF Next and how to use it, see [What is DLF Next](https://www.alibabacloud.com/help/en/dlf/).

-> **NOTE:** Available since v2.6.0.

-> **NOTE:** `catalog_id` is the catalog ID (`clg-...`) returned by DLF, not the catalog name. The catalog must be in the `RUNNING` status: granting or revoking on a catalog that is being created fails with a "not in a valid status" error until initialization finishes; the Provider retries such errors within the operation timeout, so a grant issued right after catalog creation waits for the catalog to become `RUNNING` instead of failing immediately.

-> **NOTE:** The DLF batch grant/revoke API keys permissions by identity: `principal`, `resource_type`, the resource qualifier (`database`/`table`/`function`/`view`) and `access`. Granting a different `access` to the same principal and resource creates a separate entry rather than replacing the old one; changing an identity field forces the resource to be recreated.

-> **NOTE:** The grant API reports per-permission failures in the response body with HTTP 200. The Provider inspects the body and fails the Terraform operation when the granted permission is reported as failed. Table-level grants require the table to exist, because the API validates the table schema; column-level fields are therefore only usable on existing tables.

-> **NOTE:** `expire_time` accepts either the `yyyy-MM-dd'T'HH:mm:ss'Z'` format (e.g. `2027-01-01T00:00:00Z`) or a millisecond Unix timestamp (e.g. `1762398431157`), the two forms the API contract leaves open. Omitting `expire_time` means the permission does not expire.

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

  expire_time = "2027-01-01T00:00:00Z"

  timeouts {
    create = "5m"
    read   = "1m"
    update = "5m"
    delete = "5m"
  }
}

output "permission_id" {
  value = alicloud_dlf_next_permission.default.id
}
```

Table-level usage with column restrictions

This example requires the first `RUNNING` catalog returned by `alicloud_dlf_next_catalogs` to contain an `analytics.events` table with `user_id`, `event`, `phone`, and `region` columns.

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

data "alicloud_caller_identity" "current" {}

data "alicloud_dlf_next_catalogs" "default" {}

locals {
  running_catalogs = [for catalog in data.alicloud_dlf_next_catalogs.default.catalogs : catalog if catalog.status == "RUNNING"]
}

resource "alicloud_dlf_next_permission" "table" {
  catalog_id    = local.running_catalogs[0].catalog_id
  principal     = data.alicloud_caller_identity.current.arn
  resource_type = "TABLE"
  database      = "analytics"
  table         = "events"
  access        = "SELECT"

  column_names          = ["user_id", "event"]
  excluded_column_names = ["phone"]

  row_filter_expression = "region = 'cn-hangzhou'"

  column_masking {
    column     = "phone"
    expression = "CONCAT('***-**-****')"
  }
}
```

## Argument Reference

The following arguments are supported:

* `catalog_id` - (Required, String, ForceNew) The ID of the catalog (`clg-...`) the permission is granted on. The catalog must exist and be in the `RUNNING` status.
* `principal` - (Required, String, ForceNew) The principal the permission is granted to, e.g. `acs:ram::<account-id>:user/<user-name>` or `acs:ram::<account-id>:role/<role-name>`.
* `resource_type` - (Required, String, ForceNew) The type of the resource the permission applies to. Valid values: `CATALOG`, `DATABASE`, `TABLE`, `FUNCTION`, `VIEW`.
* `access` - (Required, String, ForceNew) The access level granted, e.g. `ALL`, `SELECT`, `ALTER`, `CREATE`, `DROP`. The access is part of the permission identity: granting a different access to the same principal and resource creates a separate remote entry.
* `database` - (Optional, String, ForceNew) The database the permission applies to. Required for the `DATABASE`, `TABLE`, `FUNCTION` and `VIEW` resource types; must be empty for `CATALOG`.
* `table` - (Optional, String, ForceNew) The table the permission applies to. Required for (and only valid with) `resource_type = "TABLE"`. The API validates that the table exists.
* `function` - (Optional, String, ForceNew) The function the permission applies to. Required for (and only valid with) `resource_type = "FUNCTION"`.
* `view` - (Optional, String, ForceNew) The view the permission applies to. Required for (and only valid with) `resource_type = "VIEW"`.
* `expire_time` - (Optional, String) The time the permission expires, either in the `yyyy-MM-dd'T'HH:mm:ss'Z'` format (e.g. `2027-01-01T00:00:00Z`) or as a millisecond Unix timestamp (e.g. `1762398431157`). Omitting it means the permission does not expire. Updating this field re-grants the permission (an upsert) and refreshes the expiry of the existing entry.
* `column_names` - (Optional, List) The columns the table-level permission applies to. Empty or omitted means all columns.
* `excluded_column_names` - (Optional, List) The columns excluded from the table-level permission.
* `row_filter_expression` - (Optional, String) The row filter expression for table-level permissions.
* `row_filter_predicate` - (Optional, String) The row filter predicate for table-level permissions.
* `column_masking` - (Set) Column masking rules for table-level permissions. Each rule is a block with the fields below. See [`column_masking`](#column_masking) below.

---

### `column_masking`

The column_masking supports the following:

* `column` - (Required, String) The column the masking rule applies to. Each column may appear in at most one rule.
* `expression` - (Optional, String) The masking expression of the column rule, e.g. a UDF name with arguments.
* `transform` - (Optional, String) The built-in masking transform of the column rule, e.g. `MASK_ALL` or `MASK_SHOW_LAST_4`.

Either `expression` or `transform` identifies the masking algorithm, so a rule with a single field is valid.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The Terraform resource id: `catalog_id|principal|resource_type|database|table|function|view|access`, with empty segments for the qualifiers that do not apply.

## Timeouts

The `timeouts` block supports `create`, `read`, `update` and `delete`. Each value uses Go duration format, such as `30s`, `5m` or `2h45m`. Defaults are `5m` for create, update and delete, and `1m` for read. The configured budget covers the corresponding API retries. SDK grace handling and a trailing in-flight request can make elapsed wall time exceed the configured budget.

## Import

DLF Next Permission can be imported using the permission id (`catalog_id|principal|resource_type|database|table|function|view|access`), e.g.

```shell
$ terraform import alicloud_dlf_next_permission.default "$(terraform output -raw permission_id)"
```

The `permission_id` output from the basic example supplies the real permission id. Quote the id in shells that treat `|` specially. On import the Provider reads the remote permission and refreshes `expire_time` and the column-level fields from it.

## RAM Permissions

The following RAM actions (operate level) are required to manage this resource:

* `dlf:BatchGrantPermissions` - grant (upsert) a permission.
* `dlf:BatchRevokePermissions` - revoke a permission.
* `dlf:ListPermissions` - query the permissions of a catalog (also used to verify grant/revoke results).
