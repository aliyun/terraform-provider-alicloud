---
subcategory: "RDS"
layout: "alicloud"
page_title: "Alicloud: alicloud_rds_postgres_extensions"
description: |-
  Lists all extensions in an RDS PostgreSQL database.
---

# alicloud_rds_postgres_extensions

Lists all installed and uninstalled extensions in one RDS PostgreSQL database by using [DescribePostgresExtensions](https://api.aliyun.com/api/Rds/2014-08-15/DescribePostgresExtensions). This data source only reads database extension information and does not modify instance parameters.

-> **NOTE:** Available since v2.6.0.

The data source does not accept an extension name or other result filters. Use Terraform expressions or an external script to filter the returned lists.

## Example Usage

```terraform
variable "db_instance_id" {
  type = string
}

variable "db_name" {
  type = string
}

data "alicloud_rds_postgres_extensions" "example" {
  db_instance_id = var.db_instance_id
  db_name        = var.db_name
}

output "extension_names" {
  value = data.alicloud_rds_postgres_extensions.example.names
}

output "installed_extensions" {
  value = data.alicloud_rds_postgres_extensions.example.installed_extensions
}

output "pgcrypto" {
  value = one([
    for extension in data.alicloud_rds_postgres_extensions.example.installed_extensions : extension
    if extension.name == "pgcrypto"
  ])
}
```

## Argument Reference

The following arguments are supported:

* `db_instance_id` - (Required, String) The RDS PostgreSQL instance ID.
* `db_name` - (Required, String) The name of the target database.

## Attributes Reference

The following attributes are exported:

* `id` - (Computed, String) The data source ID, in the format `<db_instance_id>:<db_name>`.
* `names` - (Computed, List) The names of all installed and uninstalled extensions returned by the API.
* `installed_extensions` - (Computed, List) The extensions installed in the target database. See [`installed_extensions`](#installed_extensions) below.
* `uninstalled_extensions` - (Computed, List) The extensions not installed in the target database. See [`uninstalled_extensions`](#uninstalled_extensions) below.

---

### `installed_extensions`

Each `installed_extensions` element supports the following attributes:

* `name` - (String) The extension name.
* `category` - (String) The extension category.
* `comment` - (String) The extension description.
* `default_version` - (String) The default extension version.
* `installed_version` - (String) The currently installed extension version. It is null when the API does not return a value.
* `owner` - (String) The extension owner. It is null when the API does not return a value.
* `priority` - (String) The extension display priority returned by RDS.
* `requires` - (String) The extension dependencies returned by RDS.
* `uid` - (String) The Alibaba Cloud account ID for an account-specific extension. It is null for other extensions.

---

### `uninstalled_extensions`

Each `uninstalled_extensions` element supports the following attributes:

* `name` - (String) The extension name.
* `category` - (String) The extension category.
* `comment` - (String) The extension description.
* `default_version` - (String) The default extension version.
* `installed_version` - (String) The currently installed extension version. It is null when the API does not return a value.
* `owner` - (String) The extension owner. It is null when the API does not return a value.
* `priority` - (String) The extension display priority returned by RDS.
* `requires` - (String) The extension dependencies returned by RDS.
* `uid` - (String) The Alibaba Cloud account ID for an account-specific extension. It is null for other extensions.
