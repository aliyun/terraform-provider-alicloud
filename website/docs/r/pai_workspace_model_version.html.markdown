---
subcategory: "PAI Workspace"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_workspace_model_version"
description: |-
  Provides a Alicloud PAI Workspace Model Version resource.
---

# alicloud_pai_workspace_model_version

Provides a PAI Workspace Model Version resource.

For information about PAI Workspace Model Version and how to use it, see [What is Model Version](https://next.api.alibabacloud.com/document/AIWorkSpace/2021-02-04/CreateModelVersion).

-> **NOTE:** Available since v1.248.0.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_pai_workspace_model_version&exampleId=18468a5f-4bba-2ce3-aa49-290adc9096bbdd8c9095&activeTab=example&spm=docs.r.pai_workspace_model_version.0.18468a5f4b&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform_example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_pai_workspace_workspace" "defaultDI9fsL" {
  description    = "802"
  display_name   = var.name
  workspace_name = "${var.name}_${random_integer.default.result}"
  env_types      = ["prod"]
}

resource "alicloud_pai_workspace_model" "defaultsHptEL" {
  model_name        = var.name
  workspace_id      = alicloud_pai_workspace_workspace.defaultDI9fsL.id
  origin            = "Civitai"
  task              = "text-to-image-synthesis"
  accessibility     = "PRIVATE"
  model_type        = "Checkpoint"
  order_number      = "1"
  model_description = "ModelDescription."
  model_doc         = "https://eas-***.oss-cn-hangzhou.aliyuncs.com/s**.safetensors"
  domain            = "aigc"
  labels {
    key   = "base_model"
    value = "SD 1.5"
  }
  extra_info = {
    test = "15"
  }
}

resource "alicloud_pai_workspace_model_version" "default" {
  version_description = "VersionDescription."
  source_type         = "TrainingService"
  source_id           = "region=$${region},workspaceId=$${workspace_id},kind=TrainingJob,id=job-id"
  extra_info = {
    test = "15"
  }
  training_spec = {
    test = "TrainingSpec"
  }
  uri = "oss://hz-example-0701.oss-cn-hangzhou-internal.aliyuncs.com/checkpoints/"
  inference_spec = {
    test = "InferenceSpec"
  }
  model_id        = alicloud_pai_workspace_model.defaultsHptEL.id
  format_type     = "SavedModel"
  approval_status = "Pending"
  framework_type  = "PyTorch"
  version_name    = "1.0.0"
  metrics = {
  }
  labels {
    key   = "k1"
    value = "vs1"
  }
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_pai_workspace_model_version&spm=docs.r.pai_workspace_model_version.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `approval_status` - (Optional, Computed, String) The approval status. Valid values:
  - `Pending`: To be determined.
  - `Approved`: Allow to go online.
  - `Rejected`: Online is not allowed.
* `distillation_spec` - (Optional, Computed, String, Available since v2.6.0) The distillation configuration, in JSON object format. If omitted, the value returned by the service is used.
* `extra_info` - (Optional, Map) Other information.
* `format_type` - (Optional, ForceNew, String) The format of the model. Valid values:
  - OfflineModel
  - SavedModel
  - Keras H5
  - Frozen Pb
  - Caffe Prototxt
  - TorchScript
  - XGBoost
  - PMML
  - AlinkModel
  - ONNX
* `framework_type` - (Optional, ForceNew, String) The framework of the model. Valid values:
  - Pytorch
  - XGBoost
  - Keras
  - Caffe
  - Alink
  - Xflow
  - TensorFlow
* `inference_spec` - (Optional, Map) Describes how to apply to downstream inference services.
* `labels` - (Optional, List) List of model version labels. See [`labels`](#labels) below.
* `metrics` - (Optional, Map) The metrics for the model. The serialized length is limited to 8192.
* `model_id` - (Required, ForceNew, String) The model ID.
* `options` - (Optional, String) The extended field, as a free-form JSON object string without fixed keys defined by the API, for example `{"test":"options"}`. The value is passed through to the API, and the `options` attribute is populated from the API response.
* `source_id` - (Optional, String) The source ID.
* `source_type` - (Optional, Computed, String) The type of the model source. Valid values:
  - `Custom`: Custom.
  - `PAIFlow`: PAI workflow.
  - `TrainingService`: PAI training service.
* `training_spec` - (Optional, Map) The training configurations. Used for fine-tuning and incremental training.
* `uri` - (Required, ForceNew, String) The URI of the model version.
* `version_description` - (Optional, String) The version descriptions.
* `version_name` - (Optional, ForceNew, Computed, String) The Model version.

---

### `labels`

The labels supports the following:

* `key` - (Optional, String) label key.
* `value` - (Optional, String) label value.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.The value is formulated as `<model_id>:<version_name>`.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Model Version.
* `delete` - (Defaults to 5 mins) Used when delete the Model Version.
* `update` - (Defaults to 5 mins) Used when update the Model Version.

## Import

PAI Workspace Model Version can be imported using the id, which consists of model_id and version_name, e.g.

```shell
$ terraform import alicloud_pai_workspace_model_version.example <model_id>:<version_name>
```
