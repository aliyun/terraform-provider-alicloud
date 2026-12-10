---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_postgres_extensions"
description: |-
  Manages extensions in an RDS PostgreSQL database.
---

# alicloud_rds_postgres_extensions

Manages a set of extensions in one RDS PostgreSQL database. The resource can install a single extension or multiple extensions in the same database. Destroying the resource removes only the managed database extensions. No database password or SQL connection is required.

For information about the underlying extension APIs, see [DescribePostgresExtensions](https://api.aliyun.com/api/Rds/2014-08-15/DescribePostgresExtensions).

-> **NOTE:** Available since v2.6.0.

The target instance must be a `Running` RDS PostgreSQL instance. The resource installs extensions that are already supported by the instance; it does not modify the instance extension catalog.

~> **NOTE:** Updating extensions and then updating a database on the same instance can cause the update to fail and the instance to enter `InstanceMaintaining`. Apply extension and database changes in separate Terraform runs. After changing extensions, wait until the instance returns to `Running` before applying any database changes; resource dependency ordering alone does not guarantee this interval.

When `extensions` contains `pgaudit`, the following additional prerequisites are checked before installing new extensions:

* The instance must run PostgreSQL 10 or later.
* The minor engine version must be 20210531 or later. PostgreSQL 17 instances require minor engine version 20241030 or later.
* The primary instance's running `shared_preload_libraries` parameter must already include `pgaudit`.

These pgAudit-specific prerequisites do not apply to other extensions. Configure `shared_preload_libraries` separately and preserve every library already configured on the instance when appending `pgaudit`:

```terraform
resource "alicloud_db_instance" "example" {
  # Keep the existing instance arguments.

  parameters {
    name  = "shared_preload_libraries"
    value = "'pg_stat_statements,auth_delay,auto_explain,pgaudit'"
  }
  force_restart = true
}
```

~> **NOTE:** This resource does not modify `shared_preload_libraries`, `pgaudit.log`, or other instance parameters. Preloading `pgaudit` at the instance level and installing the extension in a database are independent states. Removing the preload does not uninstall an existing database extension, and destroying this resource does not clear the preload. Read and delete operations do not require the preload to remain configured.

~> **NOTE:** Installing `pgaudit` does not configure audit classes, and removing it does not guarantee that all audit logging stops. An existing non-`none` value for `pgaudit.log` may cause the service to reject reinstallation. To stop pgAudit logging completely, remove the database extension and separately set `pgaudit.log` to `none`; remove `pgaudit` from `shared_preload_libraries` as well if preloading is no longer required.

## Example Usage

This example installs `pgcrypto` in an existing database by using an existing privileged account:

```terraform
variable "db_instance_id" {
  type = string
}

variable "db_name" {
  type = string
}

variable "account_name" {
  type = string
}

resource "alicloud_rds_postgres_extensions" "example" {
  db_instance_id = var.db_instance_id
  db_name        = var.db_name
  extensions     = ["pgcrypto"]
  account_name   = var.account_name

  timeouts {
    create = "20m"
    read   = "5m"
    update = "20m"
    delete = "10m"
  }
}
```

To manage multiple extensions in the same database, add their names to the set, for example `extensions = ["pgcrypto", "pg_trgm"]`. Adding names installs only the new extensions, and removing names uninstalls only the removed extensions; other extensions in the set are not recreated. To manage `pgaudit`, include it in `extensions` and configure its instance prerequisites before applying the resource.

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, ForceNew, String) The RDS PostgreSQL instance ID.
* `db_name` - (Required, ForceNew, String) The name of an existing target database. Each resource manages one database only; comma-separated database lists are not accepted.
* `extensions` - (Required, List) One or more extensions to manage in the target database, such as `pgcrypto`, `pg_trgm`, or `pgaudit`. Extension names must be non-empty and cannot contain commas or colons.
* `account_name` - (Required, ForceNew, String) The privileged account used to install extensions. It is not sent when extensions are removed.
* `timeouts` - (Optional, Block) See [Timeouts](#timeouts) below.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Defaults to 20 mins) Used when installing extensions and waiting for them to appear.
* `read` - (Defaults to 5 mins) Used when reading extension status.
* `update` - (Defaults to 20 mins) Used when incrementally installing or removing extensions and waiting for completion.
* `delete` - (Defaults to 10 mins) Used when removing managed extensions and waiting for them to disappear.

## Import

PostgreSQL extensions can be imported using an ID in the format `<db_instance_id>:<db_name>:<extension>[,<extension>...]`, for example:

```shell
$ terraform import alicloud_rds_postgres_extensions.example pgm-bp1example:appdb:pgcrypto,pg_trgm
```

Terraform 1.12 and later also supports import blocks with resource identity. Only `db_instance_id` and `db_name` are required. This form adopts all user-managed extensions currently installed in the target database. The system extension `plpgsql` is excluded and is not deleted when the resource is destroyed; use the ID form above to import only a specific subset:

```terraform
import {
  to = alicloud_rds_postgres_extensions.example
  identity = {
    db_instance_id = "pgm-bp1example"
    db_name        = "appdb"
  }
}
```

When importing, set `account_name` in the resource configuration to the current extension owner to avoid an unnecessary replacement plan. If all imported extensions have the same owner, the read operation can populate a missing `account_name` from that owner.
