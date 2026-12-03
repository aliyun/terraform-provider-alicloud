---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_pg_audit"
description: |-
  Enables or disables the pgAudit extension in a specified RDS PostgreSQL database.
---

# alicloud_rds_pg_audit

-> **NOTE:** Available since v2.5.0.

Enables or disables the pgAudit extension in a single RDS PostgreSQL database. With `enabled = true`, the action uses `CreatePostgresExtensions` to register the extension, corresponding to `CREATE EXTENSION pgaudit`. With `enabled = false`, it uses `DeletePostgresExtensions` to remove the extension, corresponding to `DROP EXTENSION pgaudit`. No database password or SQL connection is required.

For logging configuration and additional pgAudit details, see [Use the pgAudit extension to generate audit logs](https://www.alibabacloud.com/help/zh/rds/apsaradb-rds-for-postgresql/use-the-pgaudit-extension-to-generate-audit-logs).

-> **NOTE:** Requires Terraform 1.14 or later. Actions are one-shot operations: they do not maintain resource state, detect or correct drift, or automatically perform the inverse operation during `terraform destroy`. The action must be invoked explicitly or through a lifecycle trigger. Changing the action configuration alone does not invoke the API.

Before invoking the action in either direction, the primary instance's `shared_preload_libraries` parameter must already include `pgaudit`. Configure this prerequisite separately; the action does not manage the preload configuration and returns an error before any extension write when it is absent.

Before enabling the extension, the primary RDS PostgreSQL instance must also meet all of the following prerequisites:

* The instance must run PostgreSQL 10 or later.
* The minor engine version must be 20210531 or later. PostgreSQL 17 instances require minor engine version 20241030 or later.

Preloading `pgaudit` at the instance level is separate from installing the pgAudit extension in a target database. This action installs or removes only the database extension.

When the primary instance is managed by Terraform, add the following arguments to its `alicloud_db_instance` configuration:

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

The parameter value replaces the complete library list, so preserve every library already configured on the instance when appending `pgaudit`. The single quotes are part of the parameter value and must be retained. Reference `alicloud_db_instance.example.id` in the action's `db_instance_id` and add the instance to the trigger's `depends_on` so the parameter update completes before the action is invoked.

~> **NOTE:** This action does not set or clear `pgaudit.log` or manage other audit logging parameters. Enabling the extension does not configure audit classes, and disabling it does not guarantee that all audit logging stops. Removing the extension does not clear the instance preload configuration. An existing non-`none` value for `pgaudit.log` may cause the service to reject reinstallation. Follow the pgAudit documentation to handle this condition; the action returns the underlying error without automatically changing shared logging settings.

## Example Usage

This example uses an existing instance, privileged account, and database. It invokes the action on the initial apply. Changing `enabled`, the target instance, or the database replaces the trigger and invokes the action again. Change `invocation_revision` to repeat an invocation with the same direction.

```terraform
terraform {
  required_version = ">= 1.14.0"
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

provider "alicloud" {
  region = "cn-hangzhou"
}

variable "db_instance_id" {
  type = string
}

variable "db_name" {
  type = string
}

variable "account_name" {
  type    = string
  default = null
}

variable "enabled" {
  type    = bool
  default = true
}

variable "invocation_revision" {
  type    = string
  default = "1"
}

action "alicloud_rds_pg_audit" "default" {
  config {
    db_instance_id = var.db_instance_id
    db_name        = var.db_name
    enabled        = var.enabled
    account_name   = var.enabled ? var.account_name : null

    timeouts {
      invoke = "30m"
    }
  }
}

resource "terraform_data" "pg_audit" {
  triggers_replace = [
    var.db_instance_id,
    var.db_name,
    var.enabled,
    var.account_name,
    var.invocation_revision,
  ]

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.alicloud_rds_pg_audit.default]
    }
  }
}
```

To enable the extension, set `enabled = true` and provide a privileged `account_name`. To disable it, set `enabled = false`; an account is not required. If the same configuration creates the database and account, reference their resource attributes and make the trigger explicitly depend on those resources to ensure the correct execution order.

## Argument Reference

The following arguments are supported within the action's `config` block:

* `db_instance_id` - (Required, String) The RDS PostgreSQL instance ID.
* `db_name` - (Required, String) The name of an existing target database. Each invocation supports one database only; comma-separated lists are not accepted.
* `enabled` - (Required, Bool) The invocation direction: `true` enables the extension, and `false` disables it. This is not a continuously managed desired state.
* `account_name` - (Optional, String) The privileged account that owns the extension. Required when `enabled = true`; unused and not sent to the removal API when `enabled = false`.
* `timeouts` - (Optional, Block) Configures the invocation timeout.
  * `invoke` - (Optional, String) A Go duration string, such as `30m` or `2h45m`. It sets the total budget for one invocation, including prerequisite checks, API requests, retries, and post-write waiting. Defaults to `20m` when `enabled = true` and `10m` when `enabled = false`.

## Execution Behavior

* Before either direction, the action verifies that the primary instance's running `shared_preload_libraries` value includes `pgaudit`. Before enabling, it also verifies the PostgreSQL version and minor engine version. An unmet prerequisite returns a specific error before any extension write request.
* Each invocation reads the instance and target database extension status. If the status already matches the requested direction, the action succeeds without repeating the create or delete operation.
* After a write request is accepted, the action waits for the instance to be `Running` and the target database extension status to match the requested direction before reporting success.
* The invocation uses the total timeout budget configured by `timeouts.invoke`. Cancellation or a shorter caller deadline ends the invocation earlier.
* A timeout or cancellation does not roll back the server-side operation. Check the instance and extension status before invoking the action again. Permission errors, missing databases, and SQL execution errors are not treated as an absent extension.
* Every invocation requires `DescribeDBInstanceAttribute`, `DescribeParameters`, and `DescribePostgresExtensions`. Enabling also requires `CreatePostgresExtensions`; disabling requires `DeletePostgresExtensions`.
