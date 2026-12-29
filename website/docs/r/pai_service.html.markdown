---
subcategory: "PAI"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_service"
description: |-
  Provides a Alicloud PAI Service resource.
---

# alicloud_pai_service

Provides a PAI Service resource.

Eas service instance.

For information about PAI Service and how to use it, see [What is Service](https://www.alibabacloud.com/help/en/pai/developer-reference/api-eas-2021-07-01-createservice).

-> **NOTE:** Field `labels` has been removed since version 1.245.0. Please use new field `tags`.

-> **NOTE:** Available since v1.238.0.

-> **NOTE:** EAS mirrors `tags` into `service_config.labels` when the service is read back. The provider tracks whether `labels` are treated as explicitly configured in `service_config_labels_origin` and ignores `labels` that match the state `tags` (allowing ignored system labels) in the `service_config` diff only when the origin is `derived`. Configurations that omit `labels` therefore converge after `tags` updates, while explicitly configured `labels` keep their own add, change and remove plans. State imported or written by an earlier provider version without an origin is resolved from the remote result: state without `labels` becomes `derived`, while state with `labels` is treated as `configured`; if the configuration omits `labels`, that state keeps a visible diff until the first apply records the origin.

## Example Usage

Basic Usage

<div style="display: block;margin-bottom: 40px;"><div class="oics-button" style="float: right;position: absolute;margin-bottom: 10px;">
  <a href="https://api.aliyun.com/terraform?resource=alicloud_pai_service&exampleId=caf7b11d-148a-9e8f-649f-42377d0e81610fcd8aba&activeTab=example&spm=docs.r.pai_service.0.caf7b11d14&intl_lang=EN_US" target="_blank">
    <img alt="Open in AliCloud" src="https://img.alicdn.com/imgextra/i1/O1CN01hjjqXv1uYUlY56FyX_!!6000000006049-55-tps-254-36.svg" style="max-height: 44px; max-width: 100%;">
  </a>
</div></div>

```terraform
variable "name" {
  default = "terraform-example"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "alicloud_pai_service" "default" {
  develop        = "false"
  service_config = jsonencode({ "metadata" : { "cpu" : 1, "gpu" : 0, "instance" : 1, "memory" : 2000, "name" : "tfexample", "rpc" : { "keepalive" : 70000 } }, "model_path" : "http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz", "processor_entry" : "libecho.so", "processor_path" : "http://eas-data.oss-cn-shanghai.aliyuncs.com/processors/echo_processor_release.tar.gz", "processor_type" : "cpp" })
}
```

📚 Need more examples? [VIEW MORE EXAMPLES](https://api.aliyun.com/terraform?activeTab=sample&source=Sample&sourcePath=OfficialSample:alicloud_pai_service&spm=docs.r.pai_service.example&intl_lang=EN_US)

## Argument Reference

The following arguments are supported:

* `develop` - (Optional, String) Specifies whether to enter development mode. Valid values: `true`, `false`.
* `service_config` - (Required, String) Service configuration information, as a JSON string. Please refer to [Parameters of Model Services](https://www.alibabacloud.com/help/en/pai/user-guide/parameters-of-model-services). Key fields include:
  - `name`: The service name, which must be globally unique within the same region.
  - `metadata`: Service metadata, including `instance`, `cpu`, `gpu`, `memory` (in MiB), `resource`, `rpc.keepalive`, `rpc.worker_threads` and `rpc.max_queue_size`.
  - `model_path` and `model_entry`: The model storage location (HTTP or OSS URL) and the model entry file.
  - `processor_type`, `processor_path` and `processor_entry`: The processor implementation language and package location.
  - `containers`: Custom container image configuration.
* `status` - (Optional, Computed, String) The service status. Supported values:
  - `Creating`: Creating.
  - `Deploying`: Waiting for deployment to complete.
  - `Stopped`: Stopped.
  - `Failed`: Deployment failed.
  - `Stopping`: Stopping.
  - `Updating`: Updating; the instance is updated.
  - `HotUpdate`: Hot updating; the instance is not updated.
  - `Waiting`: Waiting for the instance to start.
  - `DeleteFailed`: Deletion failed.
  - `Starting`: Starting.
  - `Running`: Running.
  - `Scaling`: Scaling.
  - `Deleting`: Deleting.
  - `Pending`: Waiting for processing.

  -> **NOTE:** When `status` is updated, `Running` starts the service and `Stopped` stops the service.
* `tags` - (Optional, Map, Available since v1.245.0) The custom label.
* `workspace_id` - (Optional, String) The workspace ID.

## Attributes Reference

The following attributes are exported:

* `id` - The ID of the resource supplied above.
* `create_time` - (String) Creation time of the service
* `region_id` - (String) The region ID of the resource
* `service_config_labels_origin` - (String, Available since v2.9.0) Whether `labels` in `service_config` are treated as explicitly configured or derived from `tags`. Valid values: `configured` and `derived`.
* `service_uid` - (String, Available since v2.1.0) Unique Service ID

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions:

* `create` - (Defaults to 5 mins) Used when create the Service.
* `delete` - (Defaults to 5 mins) Used when delete the Service.
* `update` - (Defaults to 16 mins) Used when update the Service.

## Import

PAI Service can be imported using the id, e.g.

```shell
$ terraform import alicloud_pai_service.example <id>
```
