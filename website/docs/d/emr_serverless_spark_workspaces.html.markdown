---
subcategory: "EMR Serverless Spark"
layout: "alicloud"
page_title: "Alicloud: alicloud_emr_serverless_spark_workspaces"
description: |-
  Provides a list of EMR Serverless Spark Workspaces to the user.
---

# alicloud_emr_serverless_spark_workspaces

This data source provides the EMR Serverless Spark Workspaces of the current Alibaba Cloud user.

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The workspaces are read through the server-side `nextToken` pagination and returned as a single list, so the `maxResults` page size is not exposed.

## Example Usage

Basic Usage

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_oss_bucket" "default" {
  bucket = "terraform-example-emr-spark-${random_integer.default.result}"
}

resource "alicloud_ram_role" "default" {
  role_name                   = "terraform-example-spark-role-ds-${random_integer.default.result}"
  description                 = "Role trusted by EMR Serverless Spark"
  assume_role_policy_document = <<EOF
{
  "Statement": [
    {
      "Action": "sts:AssumeRole",
      "Effect": "Allow",
      "Principal": {
        "Service": ["spark.emr-serverless.aliyuncs.com"]
      }
    }
  ],
  "Version": "1"
}
EOF
}

resource "alicloud_ram_role_policy_attachment" "default" {
  role_name   = alicloud_ram_role.default.role_name
  policy_name = "AliyunOSSFullAccess"
  policy_type = "System"
}

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name = "terraform-example-workspace-ds-${random_integer.default.result}"
  cu             = 10
  payment_type   = "PayAsYouGo"
  oss_bucket     = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name  = alicloud_ram_role.default.role_name
}

# Both queries reference the workspace created above, so they read it only
# after it exists and the apply-time and refresh-time results stay the same.
data "alicloud_emr_serverless_spark_workspaces" "ids" {
  ids = [alicloud_emr_serverless_spark_workspace.default.workspace_id]
}

output "workspace_ids" {
  value = data.alicloud_emr_serverless_spark_workspaces.ids.ids
}

data "alicloud_emr_serverless_spark_workspaces" "nameRegex" {
  name_regex = "^${alicloud_emr_serverless_spark_workspace.default.workspace_name}$"
}

output "workspace_names" {
  value = data.alicloud_emr_serverless_spark_workspaces.nameRegex.names
}
```

Filter by status, resource group and tags

```terraform
data "alicloud_emr_serverless_spark_workspaces" "filtered" {
  status            = "RUNNING"
  resource_group_id = "rg-acfmxxxxx"
  tags = {
    Created = "TF"
  }
}
```

## Argument Reference

The following arguments are supported:

* `ids` - (Optional, Computed, List of String) A list of workspace IDs to filter results. An explicitly empty list applies no ID restriction, keeps `ids` empty in state, and returns every workspace that matches the other filters. When omitted, every matching workspace is returned and this attribute lists the matched IDs.
* `name_regex` - (Optional, String) A regex string to filter results by workspace name. The filter is applied on the provider side after all pages are read.
* `name` - (Optional, String) The name of the workspace. The value is sent to the server as the `name` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `status` - (Optional, String) The workspace status that the server uses to filter workspaces, e.g. `STARTING`, `RUNNING`. The value is sent to the server as the `state` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `resource_group_id` - (Optional, String) The ID of the resource group that the workspaces belong to. The value is sent to the server as the `resourceGroupId` parameter and is also applied on the provider side, so a server that ignores the parameter cannot widen the result.
* `tags` - (Optional, Map) A map of tags assigned to the workspaces. A workspace must carry every configured tag to be returned. The values are sent to the server as the `tag` parameter and are also applied on the provider side, so a server that ignores the parameter cannot widen the result.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the data source, derived from the filters so that it stays stable across refreshes.
* `ids` - (Optional) A list of workspace IDs that match the filters.
* `names` - A list of workspace names that match the configured filters.
* `workspaces` - A list of workspaces that match the configured filters, sorted by workspace ID. Each element contains the following attributes:
  - `workspace_id` - The ID of the workspace, e.g. `w-01xxxxxx`.
  - `workspace_name` - The name of the workspace.
  - `status` - The status of the workspace. Valid values: `STARTING`, `RUNNING` and `TERMINATED`.
  - `payment_type` - The payment type of the workspace.
  - `region_id` - The region ID of the workspace.
  - `resource_group_id` - The ID of the resource group to which the workspace belongs.
  - `create_time` - The creation time of the workspace, in epoch milliseconds.
  - `cu` - The number of compute units (CUs) that are reserved for the workspace.
  - `dlf_type` - The metadata service type of the workspace.
  - `dlf_catalog_id` - The ID of the Data Lake Formation (DLF) catalog used by the workspace.
  - `oss_bucket` - The Object Storage Service (OSS) bucket used to store the data and logs of the workspace.
  - `tags` - A list of tags assigned to the workspace. Each element is an object whose `key` field is the tag key and whose `value` field is the tag value.
