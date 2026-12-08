---
subcategory: "Log Service (SLS)"
layout: "alicloud"
page_title: "Alicloud: alicloud_sls_etls"
sidebar_current: "docs-alicloud-datasource-sls-etls"
description: |-
  Provides a list of Sls Etl owned by an Alibaba Cloud account.
---

# alicloud_sls_etls

This data source provides Sls Etl available to the user.[What is Etl](https://next.api.alibabacloud.com/document/Sls/2020-12-30/CreateETL)

-> **NOTE:** Available since v1.258.0.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_log_project" "defaulthhAPo6" {
  description  = "terraform-etl-example-813"
  project_name = "terraform-etl-example-330"
}

resource "alicloud_log_store" "defaultzWKLkp" {
  hot_ttl          = "8"
  retention_period = "30"
  shard_count      = "2"
  project_name     = alicloud_log_project.defaulthhAPo6.id
  logstore_name    = "example"
}

resource "alicloud_sls_etl" "default" {
  project     = alicloud_log_project.defaulthhAPo6.id
  description = "etl-1740472705-185721"
  configuration {
    script   = "* | extend a=1"
    lang     = "SPL"
    role_arn = var.name
    sink {
      name     = "11111"
      endpoint = "cn-hangzhou-intranet.log.aliyuncs.com"
      project  = "gy-hangzhou-huolang-1"
      logstore = "gy-rm2"
      datasets = ["__UNNAMED__"]
      role_arn = var.name
    }
    logstore  = alicloud_log_store.defaultzWKLkp.logstore_name
    from_time = "1706771697"
    to_time   = "1738394097"
  }
  job_name     = "etl-1740472705-185721"
  display_name = "etl-1740472705-185721"
}

data "alicloud_sls_etls" "default" {
  logstore = alicloud_log_store.defaultzWKLkp.name
  project  = alicloud_log_project.defaulthhAPo6.id
}

output "alicloud_sls_etl_example_id" {
  value = data.alicloud_sls_etls.default.etls.0.id
}
```

## Argument Reference

The following arguments are supported:

* `project` - (Required, String) Project Name
* `logstore` - (Required, String) Source Logstore Name.
* `offset` - (Optional, Int) Query start row. The default value is 0.
* `size` - (Optional, Int) Specify the number of data processing tasks returned by the query
* `ids` - (Optional, Computed, List) A list of Etl IDs. The value is formulated as `<project>:<job_name>`.
* `output_file` - (Optional, String) File name where to save data source results (after running `terraform plan`).

## Attributes Reference

The following attributes are exported in addition to the arguments listed above:

* `ids` - (List) A list of Etl IDs.
* `etls` - A list of Etl Entries.

---

### `etls`

The etls supports the following attributes:

* `configuration` - Detailed configuration of data processing tasks
* `create_time` - (Int) Task creation time. Example value: 1718787534
* `description` - (String) Data Processing Task Description
* `display_name` - (String) Data processing task display name
* `job_name` - (String) Unique identification of data processing task
* `last_modified_time` - (Int) The time when the task was last modified. Example value: 1718787681
* `schedule_id` - (String) The task ID. Example values:
* `status` - (String) Task Status
* `id` - (String) The ID of the resource supplied above.

---

### `etls-configuration`

The configuration supports the following attributes:

* `from_time` - (Int) Processing time start timestamp (accurate to the second). Enter 0 when the first log received from the source Logstore is consumed.
* `lang` - (String) Data processing syntax type.
* `logstore` - (String) Source Logstore Name.
* `parameters` - (Map) Advanced parameter configuration.
* `role_arn` - (String) The ARN role that authorizes reading of the source Logstore.
* `script` - (String) Processing script.
* `sink` - Processing result output target list.
* `to_time` - (Int) Processing time end timestamp (accurate to seconds). When continuous consumption is stopped manually, fill in 0.

---

### `etls-configuration-sink`

The sink supports the following attributes:

* `datasets` - (List) Write Result Set.
* `endpoint` - (String) The endpoint of the region where the target Project is located.
* `logstore` - (String) Destination Logstore Name.
* `name` - (String) Output Destination Name.
* `project` - (String) Target Project name.
* `role_arn` - (String) The ARN role that authorizes writing to the target Logstore.
