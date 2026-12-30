---
subcategory: "Realtime Compute"
layout: "alicloud"
page_title: "Alicloud: alicloud_realtime_compute_sql_files"
description: |-
  Provides a list of Realtime Compute Sql File owned by an Alibaba Cloud account.
---

# alicloud_realtime_compute_sql_files

This data source provides Realtime Compute Sql File available to the user.[What is Sql File](https://next.api.alibabacloud.com/document/ververica/2022-07-18/CreateSqlFile)

-> **NOTE:** Available since v2.9.0.

## Example Usage

```terraform
terraform {
  required_providers {
    alicloud = {
      source = "aliyun/alicloud"
    }
  }
}

variable "name" {
  default = "tfexample-sql-file"
}

resource "alicloud_vpc" "default" {
  is_default = false
  cidr_block = "172.16.0.0/16"
  vpc_name   = var.name
}

resource "alicloud_vswitch" "default" {
  is_default   = false
  vpc_id       = alicloud_vpc.default.id
  zone_id      = "cn-beijing-g"
  cidr_block   = "172.16.0.0/24"
  vswitch_name = var.name
}

resource "alicloud_oss_bucket" "default" {
}

resource "alicloud_realtime_compute_vvp_instance" "default" {
  vvp_instance_name = var.name
  storage {
    oss {
      bucket = alicloud_oss_bucket.default.id
    }
  }
  vpc_id      = alicloud_vpc.default.id
  vswitch_ids = [alicloud_vswitch.default.id]
  resource_spec {
    cpu       = "4"
    memory_gb = "16"
  }
  payment_type = "PayAsYouGo"
}

resource "alicloud_realtime_compute_sql_file" "default" {
  workspace            = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace            = "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default"
  name                 = var.name
  sql_script           = "SELECT 1;"
  session_cluster_name = var.name
}

data "alicloud_realtime_compute_sql_files" "default" {
  workspace = alicloud_realtime_compute_vvp_instance.default.resource_id
  namespace = "${alicloud_realtime_compute_vvp_instance.default.vvp_instance_name}-default"
  ids       = [alicloud_realtime_compute_sql_file.default.id]
}

output "first_sql_file_id" {
  value = data.alicloud_realtime_compute_sql_files.default.files.0.id
}
```

## Argument Reference

The following arguments are supported:

* `namespace` - (Required, String) The name of the namespace.
* `workspace` - (Required, String) The ID of the workspace.
* `ids` - (Optional, Computed, List) A list of Sql File IDs. The value is formulated as `<workspace>:<namespace>:<sql_file_id>`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Sql File IDs.
* `files` - A list of Sql File Entries.

---

### `files`

The files supports the following attributes:

* `batch_mode` - (String) Whether the SQL query script runs in batch mode.
* `description` - (String) The description of the SQL file.
* `name` - (String) The name of the SQL file.
* `namespace` - (String) The name of the namespace.
* `parent_id` - (String) The ID of the parent folder of the SQL file.
* `session_cluster_name` - (String) The name of the session cluster that runs the SQL query script.
* `sql_file_id` - (String) The ID of the SQL file.
* `sql_script` - (String) The SQL script content.
* `workspace` - (String) The ID of the workspace.
* `id` - (String) The ID of the SQL file. The value is formulated as `<workspace>:<namespace>:<sql_file_id>`.
