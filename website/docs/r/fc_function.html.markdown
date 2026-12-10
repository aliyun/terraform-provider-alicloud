---
subcategory: "Function Compute Service (FC)"
layout: "alicloud"
page_title: "Alicloud: alicloud_fc_function"
sidebar_current: "docs-alicloud-resource-fc"
description: |-
  Provides a Alicloud Function Compute Function resource. Function allows you to trigger execution of code in response to events in Alibaba Cloud. The Function itself includes source code and runtime configuration.
---

# alicloud_fc_function

Provides a Alicloud Function Compute Function resource. Function allows you to trigger execution of code in response to events in Alibaba Cloud. The Function itself includes source code and runtime configuration.
 For information about Service and how to use it, see [What is Function Compute](https://www.alibabacloud.com/help/en/fc/developer-reference/api-createfunction).

-> **NOTE:** The resource requires a provider field `account_id`. [See account_id](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs).

-> **NOTE:** Available since v1.10.0.

-> **NOTE:** FCV3 is the latest version of Alibaba Cloud Function Compute service. It provides enhanced performance, more features, and better scalability compared to previous versions (FC and FCV2). We strongly recommend migrating to FCV3 for all new function compute deployments.

-> **DEPRECATED:** This resource (alicloud_fc_function) represents the legacy Function Compute API. For new deployments and advanced features, please use the `alicloud_fcv3_function` resource which provides access to the latest FCV3 capabilities. The legacy FC resource supports only basic functionality and does not include newer features such as CPU allocation, disk size configuration, custom DNS, GPU support, and many other FCV3-specific features. If your configuration includes FCV3-specific parameters, you must migrate to the `alicloud_fcv3_function` resource.

## Example Usage

Basic Usage

```terraform
provider "alicloud" {
  region = "cn-hangzhou"
}
resource "random_integer" "default" {
  max = 99999
  min = 10000
}

resource "alicloud_log_project" "default" {
  project_name = "example-value-${random_integer.default.result}"
}

resource "alicloud_log_store" "default" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "example-value"
}

resource "alicloud_ram_role" "default" {
  role_name                   = "fcservicerole-${random_integer.default.result}"
  assume_role_policy_document = <<EOF
  {
      "Statement": [
        {
          "Action": "sts:AssumeRole",
          "Effect": "Allow",
          "Principal": {
            "Service": [
              "fc.aliyuncs.com"
            ]
          }
        }
      ],
      "Version": "1"
  }
  EOF
  description                 = "this is a example"
  force                       = true
}

resource "alicloud_ram_role_policy_attachment" "default" {
  role_name   = alicloud_ram_role.default.role_name
  policy_name = "AliyunLogFullAccess"
  policy_type = "System"
}

resource "alicloud_fc_service" "default" {
  name        = "example-value-${random_integer.default.result}"
  description = "example-value"
  role        = alicloud_ram_role.default.arn
  log_config {
    project                 = alicloud_log_project.default.project_name
    logstore                = alicloud_log_store.default.logstore_name
    enable_instance_metrics = true
    enable_request_metrics  = true
  }
}

resource "local_file" "default" {
  content  = "import logging \ndef handler(event, context): \n  logger = logging.getLogger() \n  logger.info('hello world') \n  return 'hello world'"
  filename = "${path.module}/index.py"
}


data "archive_file" "code_package" {
  type        = "zip"
  source_file = local_file.default.filename
  output_path = "${path.module}/code.zip"
}

resource "alicloud_oss_bucket" "default" {
  bucket = "terraform-example-${random_integer.default.result}"
}
# If you upload the function by OSS Bucket, you need to specify path can't upload by content.
resource "alicloud_oss_bucket_object" "default" {
  bucket       = alicloud_oss_bucket.default.id
  key          = "index.zip"
  source       = data.archive_file.code_package.output_path
  content_type = "application/zip"
}

resource "alicloud_fc_function" "foo" {
  service     = alicloud_fc_service.default.name
  name        = "terraform-example"
  description = "example"
  oss_bucket  = alicloud_oss_bucket.default.id
  oss_key     = alicloud_oss_bucket_object.default.key
  memory_size = "512"
  runtime     = "python3.10"
  handler     = "index.handler"
  environment_variables = {
    prefix = "terraform"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_fc_function&spm=docs.r.fc_function.example&intl_lang=EN_US)

## Module Support

You can use to the existing [fc module](https://registry.terraform.io/modules/terraform-alicloud-modules/fc/alicloud)
to create a function quickly and set several triggers for it.

## Argument Reference

The following arguments are supported:

* `service` - (Required, ForceNew, String) The Function Compute service name.
* `name` - (Optional, ForceNew, Computed, String) The Function Compute function name. It is the only in one service and is conflict with "`name_prefix`".
* `name_prefix` - (Optional, ForceNew, String) Setting a prefix to get a only function name. It is conflict with "name".
* `description` - (Optional, String) The Function Compute function description.
* `filename` - (Optional, String) The path to the function's deployment package within the local filesystem. It is conflict with the `oss_`-prefixed options.
* `oss_bucket` - (Optional, String) The OSS bucket location containing the function's deployment package. Conflicts with `filename`. This bucket must reside in the same Alibaba Cloud region where you are creating the function.
* `oss_key` - (Optional, String) The OSS key of an object containing the function's deployment package. Conflicts with `filename`.
* `handler` - (Required, String) The function [entry point](https://www.alibabacloud.com/help/doc-detail/157704.htm) in your code.
* `memory_size` - (Optional, Int) Amount of memory in MB your function can use at runtime. Defaults to `128`. Limits to [128, 32768].
* `runtime` - (Required, String) See [Runtimes](https://www.alibabacloud.com/help/zh/function-compute/latest/manage-functions#multiTask3514) for valid values.
* `timeout` - (Optional, Int) The amount of time your function has to run in seconds. Default Value: `3`.
* `environment_variables` - (Optional, available in 1.36.0+, Map) A map that defines environment variables for the function.
* `code_checksum` - (Optional, Computed, available in 1.59.0+, String) The checksum (crc64) of the function code.Used to trigger updates.The value can be generated by data source [`alicloud_file_crc64_checksum`](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/data-sources/file_crc64_checksum).

  -> **NOTE:** For more information, see [Limits](https://www.alibabacloud.com/help/doc-detail/51907.htm).
* `initializer` - (Optional, available in 1.96.0+, String) The entry point of the function's [initialization](https://www.alibabacloud.com/help/doc-detail/157704.htm).
* `initialization_timeout` - (Optional, available in 1.96.0+, Int) The maximum length of time, in seconds, that the function's initialization should be run for. Default Value: `3`.
* `instance_type` - (Optional, available in 1.96.0+, String) The instance type of the function. Default Value: `e1`.
* `instance_concurrency` - (Optional, available in 1.96.0+, Int) The maximum number of requests can be executed concurrently within the single function instance. Default Value: `1`.
* `ca_port` - (Optional, available in 1.96.0+, Int) The port that the function listen to, only valid for [custom runtime](https://www.alibabacloud.com/help/doc-detail/132044.htm) and [custom container runtime](https://www.alibabacloud.com/help/doc-detail/179368.htm).
* `custom_container_config` - (Optional, available in 1.96.0+) The configuration for custom container runtime.See [`custom_container_config`](#custom_container_config) below.
* `layers` - (Optional, available in 1.187.0+, List) The configuration for layers.

---

### `custom_container_config`

The custom_container_config following arguments:

* `image` - (Required, String) The container image address.
* `command` - (Optional, String) The entry point of the container, which specifies the actual command run by the container.
* `args` - (Optional, String) The args field specifies the arguments passed to the command.

## Attributes Reference

The following arguments are exported:

* `id` - The ID of the function. It formats as `<service>:<name>`.
* `last_modified` - (String) The date this resource was last modified.
* `function_id` - (String) The Function Compute service function ID.
* `function_arn` - (String) The Function Compute service function arn. It formats as `acs:fc:<region>:<uid>:services/<serviceName>.LATEST/functions/<functionName>`.

## Import

Function Compute function can be imported using the id, e.g.

```shell
$ terraform import alicloud_fc_function.foo my-fc-service:hello-world
```
