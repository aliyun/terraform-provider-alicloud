---
subcategory: "EMR Serverless Spark"
layout: "alicloud"
page_title: "Alicloud: alicloud_emr_serverless_spark_workspace"
description: |-
  Provides an Alicloud EMR Serverless Spark Workspace resource.
---

# alicloud_emr_serverless_spark_workspace

Provides an EMR Serverless Spark Workspace resource.

For information about EMR Serverless Spark Workspace and how to use it, see [What is Workspace](https://www.alibabacloud.com/help/en/emr-on-ecs/developer-reference/api-emr-serverless-spark-2023-08-08-createworkspace).

-> **NOTE:** Available since v2.5.0.

-> **NOTE:** The EMR Serverless Spark workspace supports pay-as-you-go billing only (`payment_type = "PayAsYouGo"`). Prepaid fields such as `duration` or auto-renew settings are not managed by this resource.

-> **NOTE:** Deleting a workspace is asynchronous: the provider issues the delete call and waits until the workspace disappears (up to 10 minutes).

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
  role_name                   = "terraform-example-spark-role-${random_integer.default.result}"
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
  workspace_name = "terraform-example-workspace-${random_integer.default.result}"
  cu             = 10
  payment_type   = "PayAsYouGo"
  oss_bucket     = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name  = alicloud_ram_role.default.role_name
  tags = {
    Created = "TF"
    For     = "example"
  }
}
```

With storage, resource group and metadata configuration

```terraform
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_oss_bucket" "default" {
  bucket = "terraform-example-emr-spark-${random_integer.default.result}"
}

resource "alicloud_ram_role" "default" {
  role_name                   = "terraform-example-spark-role-2-${random_integer.default.result}"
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

data "alicloud_resource_manager_resource_groups" "default" {
  status = "OK"
}

resource "alicloud_emr_serverless_spark_workspace" "default" {
  workspace_name    = "terraform-example-workspace-2-${random_integer.default.result}"
  cu                = 10
  payment_type      = "PayAsYouGo"
  oss_bucket        = "oss://${alicloud_oss_bucket.default.bucket}/"
  ram_role_name     = alicloud_ram_role.default.role_name
  resource_group_id = data.alicloud_resource_manager_resource_groups.default.ids.0
  tags = {
    Created = "TF"
    For     = "example"
  }
}
```

## Argument Reference

The following arguments are supported:

* `workspace_name` - (Required, String) The name of the workspace. The name must be 1 to 64 characters in length and can contain letters, digits, hyphens (-) and underscores (_).
* `cu` - (Required, Int) The number of compute units (CUs) that are reserved for the workspace. The default quota upper limit is 5000 CUs; submit a ticket to raise the quota.
* `payment_type` - (Optional, Computed, String) The payment type of the workspace. Valid value: `PayAsYouGo`.
* `oss_bucket` - (Optional, ForceNew, Computed, String) The Object Storage Service (OSS) URI that stores the data and logs of the workspace, e.g. `oss://<bucket-name>/`. Modifying this field will trigger replacement of the workspace.

  -> **NOTE:** Although this field is optional in the API contract, the service currently rejects a create request that omits it with an HTTP 400 error. Set `oss_bucket` when you create the workspace; omitting it from the configuration is only supported on updates, where the workspace keeps the stored value. This is a product-side limitation of the create API.
* `dlf_catalog_id` - (Optional, ForceNew, Computed, String) The ID of the Data Lake Formation (DLF) catalog used by the workspace. Modifying this field will trigger replacement of the workspace.
* `dlf_type` - (Optional, ForceNew, Computed, String) The metadata service type of the workspace, e.g. `1.0`. Set it together with `dlf_catalog_id` when the workspace uses a DLF catalog. Modifying this field will trigger replacement of the workspace.
* `ram_role_name` - (Required, ForceNew, String) The name of the RAM role used by the workspace. The role must exist and its trust policy must allow the `spark.emr-serverless.aliyuncs.com` service to assume it, otherwise workspace creation fails. Modifying this field will trigger replacement of the workspace.
* `auto_start_session_cluster` - (Optional, ForceNew, Bool) Specifies whether to automatically start a session cluster when the workspace is created. The value is only sent on creation and is never returned by the API, so refresh keeps the configured value. Modifying this field will trigger replacement of the workspace.
* `resource_group_id` - (Optional, Computed, String) The ID of the resource group to which the workspace belongs.
* `client_token` - (Optional, String) The client token that is used to ensure the idempotency of the request. The token is only sent on creation and is never returned by the API, so refresh keeps the configured value.
* `tags` - (Optional, Computed, Map of String) A mapping of tags to assign to the workspace.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the workspace. Same value as `workspace_id`.
* `workspace_id` - (String) The ID of the workspace, e.g. `w-01xxxxxx`.
* `status` - (String) The status of the workspace. Valid values: `STARTING`, `RUNNING` and `TERMINATED`.
* `create_time` - (String) The creation time of the workspace, in epoch milliseconds.
* `region_id` - (String) The region ID of the workspace.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each timeout is a [Go duration](https://pkg.go.dev/time#ParseDuration) string, such as `30m` or `1h`:

* `create` - (Defaults to 10 mins) Used when create the EMR Serverless Spark Workspace. The budget covers the create request and the wait for the workspace to become `RUNNING` together: the wait runs on whatever budget the create request leaves.
* `update` - (Defaults to 5 mins) Used when update the EMR Serverless Spark Workspace.
* `delete` - (Defaults to 10 mins) Used when delete the EMR Serverless Spark Workspace. It bounds the wait for the workspace to disappear.

## Import

EMR Serverless Spark Workspace can be imported using the id, e.g.

```shell
$ terraform import alicloud_emr_serverless_spark_workspace.example w-01xxxxxx
```
