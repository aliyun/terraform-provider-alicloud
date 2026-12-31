---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_dataset_job_config"
description: |-
  Provides a Alicloud PAI Workspace Dataset Job Config resource.
---

# alicloud_pai_workspace_dataset_job_config

Provides a PAI Workspace Dataset Job Config resource. A dataset job config stores the configuration a dataset job uses, for example the API key used by multimodal intelligent tagging.

For information about PAI Workspace Dataset Job Config and how to use it, see [What is Dataset Job Config](https://next.api.alibabacloud.com/document/AIWorkSpace/2021-02-04/CreateDatasetJobConfig).

-> **NOTE:** Available since v2.8.0.

-> **NOTE:** The example reuses a public test OSS bucket and a placeholder `source_id`; replace them with resources in your own account before applying it.

-> **NOTE:** `dataset_version` is accepted only when the config is created. It is not returned by the Get API, so after `terraform import` it is empty until you set it again in the configuration; changing it replaces the config.

## Example Usage

Basic Usage

```terraform
variable "name" {
  default = "pai_djc"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "random_id" "example" {
  byte_length = 4
}

resource "alicloud_pai_workspace_workspace" "default" {
  description    = var.name
  display_name   = var.name
  workspace_name = "${var.name}_${random_id.example.hex}"
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_dataset" "default" {
  accessibility    = "PRIVATE"
  source_type      = "USER"
  data_type        = "PIC"
  workspace_id     = alicloud_pai_workspace_workspace.default.id
  options          = jsonencode({ "mountPath" : "/mnt/data/" })
  description      = var.name
  source_id        = "d-xxxxx_v1"
  uri              = "oss://ai4d-q9lgxlpwxzqluij66y.oss-cn-hangzhou.aliyuncs.com/"
  dataset_name     = "${var.name}_${random_id.example.hex}"
  data_source_type = "OSS"
  property         = "DIRECTORY"
}

resource "alicloud_pai_workspace_datasetversion" "default" {
  dataset_id       = alicloud_pai_workspace_dataset.default.id
  data_source_type = "OSS"
  source_type      = "USER"
  source_id        = "d-xxxxx_v1"
  uri              = "oss://ai4d-q9lgxlpwxzqluij66y.oss-cn-hangzhou.aliyuncs.com/"
  options          = jsonencode({ "mountPath" : "/mnt/data/" })
  description      = var.name
  property         = "DIRECTORY"
}

resource "alicloud_pai_workspace_dataset_job_config" "default" {
  workspace_id    = alicloud_pai_workspace_workspace.default.id
  dataset_id      = alicloud_pai_workspace_dataset.default.id
  dataset_version = alicloud_pai_workspace_datasetversion.default.version_name
  config_type     = "MultimodalIntelligentTag"
  config = {
    apiKey = "sk-xxxxxxxxxxxxxxxxxxxxx"
  }
}
```

## Argument Reference

The following arguments are supported:

* `workspace_id` - (Required, ForceNew, String) The ID of the workspace that owns the dataset. The value can be referenced from `alicloud_pai_workspace_workspace.id`.
* `dataset_id` - (Required, ForceNew, String) The ID of the dataset the config belongs to. The value can be referenced from `alicloud_pai_workspace_dataset.id`.
* `config_type` - (Required, ForceNew, String) The type of the config. Valid values:
  - `MultimodalIntelligentTag`: Multimodal intelligent tagging. `config` must contain the `apiKey` field.
  - `MultimodalSemanticIndex`: Multimodal semantic index. `config` must contain the `defaultModelId` and `defaultModelVersion` fields; the service may require additional vector database connection fields in the config payload.
* `config` - (Optional, Computed, Sensitive, Map) The config content as a map keyed by the API's JSON fields, formatted according to `config_type`. For `MultimodalIntelligentTag`, set `apiKey`; for `MultimodalSemanticIndex`, set `defaultModelId` and `defaultModelVersion`. The value is marked sensitive because the configuration can contain credentials. Creating a config requires the keys required by `config_type` with non-empty values; an empty map or an empty value is rejected. When importing an existing config, `config` may be omitted and the value is read from the existing configuration. On an existing resource, omitting `config` keeps the current value instead of clearing the remote configuration.
* `dataset_version` - (Optional, ForceNew, String) The dataset version name the config applies to. The value can be referenced from `alicloud_pai_workspace_datasetversion.version_name`. This argument is accepted only on creation and is not returned by the Get API.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource supplied above. The value is formulated as `<workspace_id>:<dataset_id>:<dataset_job_config_id>`.
* `dataset_job_config_id` - (String) The ID of the dataset job config.
* `create_time` - (String) The time when the config was created, in UTC.
* `modify_time` - (String) The time when the config was last modified, in UTC.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Each value uses the Go duration format, such as `30s`, `5m` or `1h`:

* `create` - (Defaults to 5 mins) Used when creating the config.
* `read` - (Defaults to 5 mins) Used when refreshing or importing the config.
* `update` - (Defaults to 5 mins) Used when updating the config.
* `delete` - (Defaults to 5 mins) Used when deleting the config.

## Import

PAI Workspace Dataset Job Config can be imported using the id, which consists of `workspace_id`, `dataset_id` and `dataset_job_config_id`, e.g.

```shell
$ terraform import alicloud_pai_workspace_dataset_job_config.example <workspace_id>:<dataset_id>:<dataset_job_config_id>
```
