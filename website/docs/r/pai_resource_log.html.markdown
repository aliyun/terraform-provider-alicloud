---
subcategory: "PAI"
layout: "alicloud"
page_title: "Alicloud: alicloud_pai_resource_log"
description: |-
  Provides an Alicloud PAI Resource Log resource.
---

# alicloud_pai_resource_log

Provides a PAI Resource Log resource, which enables SLS log delivery for an EAS dedicated resource group.

-> **NOTE:** Available since v2.9.0.

-> **NOTE:** The EAS log delivery API has no update operation. Changing `cluster_id`, `resource_id`, `project_name` or `log_store` destroys the existing log delivery and enables it again with the new configuration.

-> **NOTE:** Each EAS resource group supports a single SLS log delivery. If the resource group already delivers logs to a different SLS project or Logstore, creating this resource fails; import the existing delivery or disable it before enabling a different target. The resource group referenced by `resource_id` must already exist.

## Example Usage

```terraform
variable "name" {
  default = "terraform-example"
}

variable "resource_id" {
  description = "The ID of an existing EAS dedicated resource group."
  default     = "eas-r-xxxxxxxx"
}

provider "alicloud" {
  region = "cn-hangzhou"
}

resource "random_integer" "default" {
  min = 10000
  max = 99999
}

resource "alicloud_log_project" "default" {
  project_name = "${var.name}-${random_integer.default.result}"
  description  = var.name
}

resource "alicloud_log_store" "default" {
  project_name  = alicloud_log_project.default.project_name
  logstore_name = "${var.name}-${random_integer.default.result}"
}

resource "alicloud_pai_resource_log" "default" {
  cluster_id   = "cn-hangzhou"
  resource_id  = var.resource_id
  project_name = alicloud_log_project.default.project_name
  log_store    = alicloud_log_store.default.logstore_name
}
```

## Argument Reference

The following arguments are supported:

* `cluster_id` - (Required, ForceNew, String) The ID of the region where the EAS resource group resides, for example `cn-hangzhou`. It must match the provider `region`, because the EAS log delivery endpoint is resolved from the provider region.
* `resource_id` - (Required, ForceNew, String) The ID of the EAS dedicated resource group, for example `eas-r-xxxxxxxx`. The resource group must already exist and be ready. You can obtain it with the EAS `ListResources` operation.
* `project_name` - (Required, ForceNew, String) The name of the SLS project that receives the resource group logs. The project must already exist; enabling log delivery does not create it.
* `log_store` - (Required, ForceNew, String) The name of the SLS Logstore that receives the resource group logs. The Logstore must already exist in `project_name`.
* `timeouts` - (Optional, Object) See [Timeouts](#timeouts) below.

## Attributes Reference

The following attributes are exported:

* `id` - (String) The ID of the resource, in the format `<cluster_id>:<resource_id>`.
* `status` - (Computed, String) The SLS log delivery status of the resource group. `Ready` means log delivery is enabled and `Inactive` means it is disabled.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://developer.hashicorp.com/terraform/language/resources/configure#define-operation-timeouts) for certain actions. Values use the Go duration syntax, for example `10m` or `1h`; an operation that is not set uses the default shown below:

* `create` - (String, Defaults to `5 mins`) Used when enabling log delivery.
* `delete` - (String, Defaults to `5 mins`) Used when disabling log delivery.

## Import

PAI Resource Log can be imported using the ID, e.g.

```shell
$ terraform import alicloud_pai_resource_log.example cn-hangzhou:eas-r-xxxxxxxx
```

The import ID is `<cluster_id>:<resource_id>`.
